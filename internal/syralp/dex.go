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
	BaseToken struct {
		Address string `json:"address"`
		Symbol  string `json:"symbol"`
	} `json:"baseToken"`
	PriceChange struct {
		H1  *float64 `json:"h1"`
		H6  *float64 `json:"h6"`
		H24 *float64 `json:"h24"`
	} `json:"priceChange"`
	Liquidity struct {
		Usd float64 `json:"usd"`
	} `json:"liquidity"`
	MarketCap *float64 `json:"marketCap"`
}

// Tokens mengambil statistik token (maks 30 mint per permintaan, dipecah
// otomatis). Token yang tidak ditemukan tidak ada di hasil.
func (d *Dex) Tokens(ctx context.Context, mints []string) (map[string]TokenStats, error) {
	out := map[string]TokenStats{}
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
		raw, rerr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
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
		for _, p := range pairs {
			a := p.BaseToken.Address
			if a == "" {
				continue
			}
			if cur, ok := out[a]; ok && cur.LiquidUsd >= p.Liquidity.Usd {
				continue
			}
			st := TokenStats{Found: true, LiquidUsd: p.Liquidity.Usd, PairSymbol: p.BaseToken.Symbol}
			if p.MarketCap != nil && *p.MarketCap > 0 {
				st.HasMcap, st.MarketCap = true, *p.MarketCap
			}
			if p.PriceChange.H1 != nil {
				st.H1 = *p.PriceChange.H1
			}
			if p.PriceChange.H6 != nil {
				st.HasH6, st.H6 = true, *p.PriceChange.H6
			}
			if p.PriceChange.H24 != nil {
				st.H24 = *p.PriceChange.H24
			}
			out[a] = st
		}
	}
	return out, nil
}

// Ext adalah data eksternal untuk penilaian; nil berarti tidak tersedia.
type Ext struct {
	Stats map[string]TokenStats
	SOL   *TokenStats // statistik SOL (untuk gerbang SOL 24 jam)
}
