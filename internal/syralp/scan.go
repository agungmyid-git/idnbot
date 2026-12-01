package syralp

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Pindai kolam panas + filter strategi (MODE BAYANGAN: hanya menilai dan
// melaporkan, tidak pernah membuka posisi).
//
// Bentuk data Pool diverifikasi terhadap respons nyata lpbot-hot (1 Des 2026).
// Rumus feeAprEstimate = fee24hUsd / tvlUsd * 365 juga terverifikasi.
//
// Aturan bersumber dari "Resep Portabel Syra LP" milik pemilik (26 Nov 2026)
// dan dokumentasi Syra. Angka yang BUKAN dari resep ditandai ASUMSI.

const solMint = "So11111111111111111111111111111111111111112"

// Pool adalah satu baris hasil lpbot-hot.
type Pool struct {
	PoolAddress      string  `json:"poolAddress"`
	PoolName         string  `json:"poolName"`
	BaseSymbol       string  `json:"baseSymbol"`
	QuoteSymbol      string  `json:"quoteSymbol"`
	BaseMint         string  `json:"baseMint"`
	QuoteMint        string  `json:"quoteMint"`
	BinStep          float64 `json:"binStep"`
	TVLUsd           float64 `json:"tvlUsd"`
	VolumeUsd        float64 `json:"volumeUsd"` // sesuai jendela (1 jam)
	Txns             float64 `json:"txns"`      // sesuai jendela
	TxnsBuys         float64 `json:"txnsBuys"`
	TxnsSells        float64 `json:"txnsSells"`
	PriceChangePct   float64 `json:"priceChangePct"` // sesuai jendela
	FeeUsd           float64 `json:"feeUsd"`         // sesuai jendela
	FeeAprEstimate   float64 `json:"feeAprEstimate"` // rasio tahunan, bukan persen
	Volume24hUsd     float64 `json:"volume24hUsd"`
	Fee24hUsd        float64 `json:"fee24hUsd"`
	IsTokenizedStock bool    `json:"isTokenizedStock"`
	IsStockLookalike bool    `json:"isStockLookalike"`
}

// Config adalah ambang filter.
type Config struct {
	MinTVLUsd       float64 // resep: ≈ $15 ribu
	MinFeeTVL24h    float64 // gerbang Syra lp_entry_gate:fee_tvl_low: 1%
	MinAPR1h        float64 // resep: ≥ 10% (dari fee jendela 1 jam, disetahunkan)
	MinTxPer5m      float64 // resep: ≥ 10 transaksi / 5 menit
	MinVolPerMinUsd float64 // resep: ≥ $200 / menit
	SkipBinStepLTE  float64 // resep: binStep 1–2 dilewati
	SkipH1Below     float64 // resep: h1 < -5% (h6 tak tersedia → h1 saja)
	SkipPumpAbove   float64 // ASUMSI: lonjakan 1 jam > +10% "jangan dikejar"
	MinBuySellRatio float64 // ASUMSI: beli tidak kalah jelas dari jual (≥ 0,8)
	TargetDepth     float64 // resep: ≈ -18,8% ke bawah
	MaxDepth        float64 // resep: tidak lebih dalam dari -30%
}

// DefaultConfig mengembalikan ambang bawaan.
func DefaultConfig() Config {
	return Config{
		MinTVLUsd: 15000, MinFeeTVL24h: 0.01, MinAPR1h: 0.10, MinTxPer5m: 10,
		MinVolPerMinUsd: 200, SkipBinStepLTE: 2, SkipH1Below: -5, SkipPumpAbove: 10,
		MinBuySellRatio: 0.8, TargetDepth: 0.188, MaxDepth: 0.30,
	}
}

// Verdict adalah hasil penilaian satu kolam.
type Verdict struct {
	Pool     Pool
	Pass     bool
	Reasons  []string // alasan ditolak (kosong bila lolos)
	APR1h    float64  // rasio tahunan dari fee 1 jam
	FeeTVL24 float64  // fee24h / TVL (rasio, bukan persen)
	VolPerM  float64
	TxPer5m  float64
	BuySell  float64
	Bins     int // jumlah bin ke bawah (0 = tidak praktis)
}

// BinsFor menghitung jumlah bin agar rentang turun ≈ target (tidak lebih
// dalam dari maxDepth); 0 bila binStep terlalu kecil. Rumus dari resep:
// pct = 1 - 1/(1+binStep/10000)^n.
func BinsFor(binStep, target, maxDepth, skipLTE float64) int {
	if binStep <= skipLTE || binStep <= 0 {
		return 0
	}
	step := binStep / 10000
	depth := math.Min(target, maxDepth)
	n := math.Round(math.Log(1/(1-depth)) / math.Log(1+step))
	if n < 1 {
		return 0
	}
	if actual := 1 - 1/math.Pow(1+step, n); actual > maxDepth {
		return 0
	}
	return int(n)
}

// Evaluate menerapkan filter ke satu kolam. Tidak ada efek samping.
func Evaluate(p Pool, c Config) Verdict {
	v := Verdict{Pool: p}
	if p.TVLUsd > 0 {
		v.APR1h = p.FeeUsd * 24 * 365 / p.TVLUsd
		v.FeeTVL24 = p.Fee24hUsd / p.TVLUsd
	}
	v.VolPerM = p.VolumeUsd / 60
	v.TxPer5m = p.Txns / 12
	if p.TxnsSells > 0 {
		v.BuySell = p.TxnsBuys / p.TxnsSells
	} else if p.TxnsBuys > 0 {
		v.BuySell = math.Inf(1)
	}
	v.Bins = BinsFor(p.BinStep, c.TargetDepth, c.MaxDepth, c.SkipBinStepLTE)

	add := func(format string, a ...any) { v.Reasons = append(v.Reasons, fmt.Sprintf(format, a...)) }
	if p.IsStockLookalike {
		add("tiruan ticker saham (isStockLookalike)")
	}
	if p.IsTokenizedStock {
		add("saham tokenisasi (dilewati oleh strategi ini)")
	}
	if p.QuoteMint != solMint && !strings.EqualFold(p.QuoteSymbol, "SOL") || p.BaseMint == solMint {
		add("bukan pasangan token/SOL")
	}
	if p.BinStep <= c.SkipBinStepLTE {
		add("binStep %.0f terlalu kecil", p.BinStep)
	}
	if p.TVLUsd < c.MinTVLUsd {
		add("TVL $%.0f < $%.0f", p.TVLUsd, c.MinTVLUsd)
	}
	if v.FeeTVL24 < c.MinFeeTVL24h {
		add("fee24j/TVL %.2f%% < %.0f%% (gerbang Syra)", v.FeeTVL24*100, c.MinFeeTVL24h*100)
	}
	if p.PriceChangePct < c.SkipH1Below {
		add("turun 1 jam %.1f%% (< %.0f%%)", p.PriceChangePct, c.SkipH1Below)
	}
	if p.PriceChangePct > c.SkipPumpAbove {
		add("lonjakan 1 jam +%.1f%% (jangan dikejar)", p.PriceChangePct)
	}
	if v.APR1h < c.MinAPR1h {
		add("APR efektif 1 jam %.0f%% < %.0f%%", v.APR1h*100, c.MinAPR1h*100)
	}
	if v.TxPer5m < c.MinTxPer5m {
		add("transaksi %.1f/5 menit < %.0f", v.TxPer5m, c.MinTxPer5m)
	}
	if v.VolPerM < c.MinVolPerMinUsd {
		add("volume $%.0f/menit < $%.0f", v.VolPerM, c.MinVolPerMinUsd)
	}
	if v.BuySell < c.MinBuySellRatio {
		add("beli/jual %.2f < %.1f", v.BuySell, c.MinBuySellRatio)
	}
	if v.Bins == 0 && p.BinStep > c.SkipBinStepLTE {
		add("rentang -%.1f%% tidak praktis di binStep %.0f", c.TargetDepth*100, p.BinStep)
	}
	v.Pass = len(v.Reasons) == 0
	return v
}

type hotResp struct {
	Success bool `json:"success"`
	Data    struct {
		Pools   []Pool `json:"pools"`
		Paywall bool   `json:"paywall"`
	} `json:"data"`
}

// ParseHot mengurai respons lpbot-hot.
func ParseHot(raw string) ([]Pool, error) {
	var r hotResp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("respons lpbot-hot tidak terbaca: %w", err)
	}
	if !r.Success {
		return nil, fmt.Errorf("lpbot-hot tidak berhasil")
	}
	if r.Data.Paywall {
		return nil, fmt.Errorf("lpbot-hot meminta pembayaran (paywall); tidak dibayar otomatis")
	}
	return r.Data.Pools, nil
}

// Scan memindai dua daftar panas (sort volume dan tvl_fee, jendela 1 jam),
// menggabungkan kolam unik, lalu menilai tiap kolam. Kegagalan pindai kedua
// tidak menggagalkan yang pertama (dicatat di notes).
func Scan(ctx context.Context, c *Client, cfg Config) (verdicts []Verdict, notes []string, err error) {
	seen := map[string]bool{}
	var pools []Pool
	for i, sortKey := range []string{"volume", "tvl_fee"} {
		raw, cerr := c.Call(ctx, "lpbot-hot", map[string]any{"limit": float64(10), "window": "1h", "sort": sortKey})
		var got []Pool
		if cerr == nil {
			got, cerr = ParseHot(raw)
		}
		if cerr != nil {
			if i == 0 {
				return nil, nil, cerr
			}
			notes = append(notes, fmt.Sprintf("pindai sort=%s gagal: %v", sortKey, cerr))
			continue
		}
		for _, p := range got {
			if p.PoolAddress != "" && !seen[p.PoolAddress] {
				seen[p.PoolAddress] = true
				pools = append(pools, p)
			}
		}
	}
	for _, p := range pools {
		verdicts = append(verdicts, Evaluate(p, cfg))
	}
	sort.SliceStable(verdicts, func(i, j int) bool {
		if verdicts[i].Pass != verdicts[j].Pass {
			return verdicts[i].Pass
		}
		return verdicts[i].Pool.VolumeUsd > verdicts[j].Pool.VolumeUsd
	})
	return verdicts, notes, nil
}

// Report menyusun ringkasan teks. maxRejected membatasi baris ditolak.
func Report(vs []Verdict, notes []string, maxRejected int) string {
	var b strings.Builder
	pass := 0
	for _, v := range vs {
		if v.Pass {
			pass++
		}
	}
	fmt.Fprintf(&b, "Pindai Syra LP (jendela 1 jam): %d kolam unik, %d lolos filter.\n", len(vs), pass)
	if pass > 0 {
		b.WriteString("\nKANDIDAT (hanya informasi; tidak ada posisi dibuka):\n")
		for _, v := range vs {
			if !v.Pass {
				continue
			}
			p := v.Pool
			fmt.Fprintf(&b, "- %s: TVL $%.0f, vol $%.0f/menit, %.0f tx/5m, APR efektif 1j %.0f%%, fee24j/TVL %.2f%%, beli/jual %.2f, h1 %+.1f%%, binStep %.0f, ±%d bin (≈-%.1f%%)\n",
				p.PoolName, p.TVLUsd, v.VolPerM, v.TxPer5m, v.APR1h*100, v.FeeTVL24*100, v.BuySell, p.PriceChangePct, p.BinStep, v.Bins, 18.8)
		}
	}
	shown := 0
	for _, v := range vs {
		if v.Pass {
			continue
		}
		if shown == 0 {
			b.WriteString("\nDITOLAK:\n")
		}
		if shown >= maxRejected {
			fmt.Fprintf(&b, "- … dan %d kolam lain\n", len(vs)-pass-shown)
			break
		}
		fmt.Fprintf(&b, "- %s: %s\n", v.Pool.PoolName, strings.Join(v.Reasons, "; "))
		shown++
	}
	for _, n := range notes {
		fmt.Fprintf(&b, "Catatan: %s\n", n)
	}
	b.WriteString("Tidak diperiksa (data tidak tersedia dari lpbot-hot): kapitalisasi pasar > $50 ribu, tren 6 jam, gerbang SOL -10%/24 jam.\n")
	return b.String()
}
