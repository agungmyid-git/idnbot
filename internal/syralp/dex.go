package syralp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Sumber data tambahan: DexScreener (publik, tanpa kunci). Dipakai untuk
// kapitalisasi pasar, perubahan harga 6 jam, dan harga SOL 24 jam — data yang
// tidak ada di lpbot-hot. Skill resmi Syra menyebut gerbang kapitalisasinya
// juga berasal dari DexScreener. Bentuk respons diverifikasi 1 Des 2026.

// DexBase adalah alamat API DexScreener.
const DexBase = "https://api.dexscreener.com"

// TokenStats adalah ringkasan satu token dari pasangan dengan likuiditas tertinggi.
type TokenStats struct {
	Found      bool
	HasMcap    bool
	MarketCap  float64
	HasH6      bool
	H1, H6     float64
	H24        float64
	LiquidUsd  float64
	PairSymbol string
	// Pairs berisi semua pasangan token ini menurut alamat pasangan (alamat
	// pool Meteora sama dengan alamat pasangan di DexScreener bila terdaftar).
	Pairs map[string]PairInfo
	// OldestMs: waktu pembuatan pasangan tertua token (ms), 0 = tidak diketahui.
	OldestMs int64
}

// PairInfo adalah satu pasangan perdagangan di DexScreener.
type PairInfo struct {
	PriceNative float64 // harga token dalam mata uang kuotasi (SOL untuk pasangan token/SOL)
	LiquidUsd   float64
	CreatedMs   int64
	Quote       string
}

// Dex adalah klien baca-saja DexScreener.
type Dex struct {
	base string
	http *http.Client
}

// NewDex membuat klien dengan alamat bawaan.
func NewDex() *Dex { return &Dex{base: DexBase, http: &http.Client{Timeout: 20 * time.Second}} }

// NewDexWithBase hanya untuk pengujian.
func NewDexWithBase(base string, h *http.Client) *Dex {
	if h == nil {
		h = &http.Client{Timeout: 20 * time.Second}
	}
	return &Dex{base: strings.TrimRight(base, "/"), http: h}
}

type dexPair struct {
	PairAddress string `json:"pairAddress"`
	BaseToken   struct {
		Address string `json:"address"`
		Symbol  string `json:"symbol"`
	} `json:"baseToken"`
	QuoteToken struct {
		Symbol string `json:"symbol"`
	} `json:"quoteToken"`
	PriceNative   string `json:"priceNative"`   // DexScreener mengirim string
	PairCreatedAt int64  `json:"pairCreatedAt"` // ms sejak epoch
	PriceChange   struct {
		H1  *float64 `json:"h1"`
		H6  *float64 `json:"h6"`
		H24 *float64 `json:"h24"`
	} `json:"priceChange"`
	Liquidity struct {
		Usd float64 `json:"usd"`
	} `json:"liquidity"`
	MarketCap *float64 `json:"marketCap"`
}

// fetchPairs mengambil semua pasangan untuk daftar mint (maks 30 per
// permintaan, dipecah otomatis).
func (d *Dex) fetchPairs(ctx context.Context, mints []string) ([]dexPair, error) {
	var all []dexPair
	for i := 0; i < len(mints); i += 30 {
		end := i + 30
		if end > len(mints) {
			end = len(mints)
		}
		url := d.base + "/tokens/v1/solana/" + strings.Join(mints[i:end], ",")
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		resp, err := d.http.Do(req)
		if err != nil {
			return nil, fmt.Errorf("DexScreener tidak terhubung: %w", err)
		}
		raw, rerr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if rerr != nil {
			return nil, rerr
		}
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("DexScreener membalas HTTP %d", resp.StatusCode)
		}
		var pairs []dexPair
		if err := json.Unmarshal(raw, &pairs); err != nil {
			return nil, fmt.Errorf("respons DexScreener tidak terbaca: %w", err)
		}
		all = append(all, pairs...)
	}
	return all, nil
}

func pairInfoOf(p dexPair) PairInfo {
	pi := PairInfo{LiquidUsd: p.Liquidity.Usd, CreatedMs: p.PairCreatedAt, Quote: p.QuoteToken.Symbol}
	if p.PriceNative != "" {
		fmt.Sscan(p.PriceNative, &pi.PriceNative)
	}
	return pi
}

// Tokens mengambil statistik token (pasangan dengan likuiditas tertinggi
// untuk kapitalisasi dan perubahan harga, ditambah semua pasangan untuk
// umur dan harga per pool). Token yang tidak ditemukan tidak ada di hasil.
func (d *Dex) Tokens(ctx context.Context, mints []string) (map[string]TokenStats, error) {
	pairs, err := d.fetchPairs(ctx, mints)
	if err != nil {
		return nil, err
	}
	out := map[string]TokenStats{}
	for _, p := range pairs {
		a := p.BaseToken.Address
		if a == "" {
			continue
		}
		cur, seen := out[a]
		if !seen {
			cur = TokenStats{Pairs: map[string]PairInfo{}}
		}
		if p.PairAddress != "" {
			cur.Pairs[p.PairAddress] = pairInfoOf(p)
		}
		if p.PairCreatedAt > 0 && (cur.OldestMs == 0 || p.PairCreatedAt < cur.OldestMs) {
			cur.OldestMs = p.PairCreatedAt
		}
		if !seen || p.Liquidity.Usd > cur.LiquidUsd {
			cur.Found, cur.LiquidUsd, cur.PairSymbol = true, p.Liquidity.Usd, p.BaseToken.Symbol
			cur.HasMcap, cur.MarketCap, cur.HasH6, cur.H1, cur.H6, cur.H24 = false, 0, false, 0, 0, 0
			if p.MarketCap != nil && *p.MarketCap > 0 {
				cur.HasMcap, cur.MarketCap = true, *p.MarketCap
			}
			if p.PriceChange.H1 != nil {
				cur.H1 = *p.PriceChange.H1
			}
			if p.PriceChange.H6 != nil {
				cur.HasH6, cur.H6 = true, *p.PriceChange.H6
			}
			if p.PriceChange.H24 != nil {
				cur.H24 = *p.PriceChange.H24
			}
		}
		out[a] = cur
	}
	return out, nil
}

// PoolPairs mengambil harga, likuiditas, dan umur per alamat pool (maks 30
// alamat per permintaan, dipecah otomatis) lewat endpoint per-alamat.
// Dipakai untuk harga masuk kandidat dan foto lanjutan pelacak.
func (d *Dex) PoolPairs(ctx context.Context, poolAddrs []string) (map[string]PairInfo, error) {
	out := map[string]PairInfo{}
	for i := 0; i < len(poolAddrs); i += 30 {
		end := i + 30
		if end > len(poolAddrs) {
			end = len(poolAddrs)
		}
		url := d.base + "/latest/dex/pairs/solana/" + strings.Join(poolAddrs[i:end], ",")
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		resp, err := d.http.Do(req)
		if err != nil {
			return nil, fmt.Errorf("DexScreener tidak terhubung: %w", err)
		}
		raw, rerr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if rerr != nil {
			return nil, rerr
		}
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("DexScreener membalas HTTP %d", resp.StatusCode)
		}
		var wrap struct {
			Pairs []dexPair `json:"pairs"`
		}
		if err := json.Unmarshal(raw, &wrap); err != nil {
			var bare []dexPair // toleransi bila bentuknya larik langsung
			if err2 := json.Unmarshal(raw, &bare); err2 != nil {
				return nil, fmt.Errorf("respons DexScreener tidak terbaca: %w", err)
			}
			wrap.Pairs = bare
		}
		for _, p := range wrap.Pairs {
			if p.PairAddress != "" {
				out[p.PairAddress] = pairInfoOf(p)
			}
		}
	}
	return out, nil
}

// Ext adalah data eksternal untuk penilaian; nil berarti tidak tersedia.
type Ext struct {
	Stats map[string]TokenStats
	SOL   *TokenStats // statistik SOL (untuk gerbang SOL 24 jam)
	// Pools: harga, likuiditas, dan umur per alamat pool (pasangan Meteora),
	// dari endpoint per-alamat DexScreener. Endpoint token hanya memberi satu
	// pasangan terbaik per token, jadi tidak cukup untuk harga pool.
	Pools map[string]PairInfo
}
