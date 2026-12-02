package syralp

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Pindai kolam panas + filter strategi (MODE BAYANGAN: hanya menilai dan
// melaporkan, tidak pernah membuka posisi).
//
// Bentuk data Pool diverifikasi terhadap respons nyata lpbot-hot (1 Des 2026).
// Rumus feeAprEstimate = fee24hUsd / tvlUsd * 365 juga terverifikasi.
//
// Aturan bersumber dari "Resep Portabel Syra LP" milik pemilik (26 Nov 2026)
// dan dokumentasi Syra. Angka yang BUKAN dari resep ditandai ASUMSI.

// callGap: jeda antar panggilan lpbot-hot dalam satu pindai (hindari batas laju).
var callGap = 1200 * time.Millisecond

// nowFn dapat diganti di tes.
var nowFn = time.Now

func hoursSince(ms int64) float64 {
	return nowFn().Sub(time.UnixMilli(ms)).Hours()
}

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
	MinTVLUsd        float64 // resep: ≈ $15 ribu
	MinFeeTVL24h     float64 // gerbang Syra lp_entry_gate:fee_tvl_low: 1%
	MinAPR1h         float64 // resep: ≥ 10% (dari fee jendela 1 jam, disetahunkan)
	MinTxPer5m       float64 // resep: ≥ 10 transaksi / 5 menit
	MinVolPerMinUsd  float64 // resep: ≥ $200 / menit
	SkipBinStepLTE   float64 // resep: binStep 1–2 dilewati
	SkipH1Below      float64 // resep: h1 < -5% (h6 tak tersedia → h1 saja)
	SkipPumpAbove    float64 // ASUMSI: lonjakan 1 jam > +10% "jangan dikejar"
	MinBuySellRatio  float64 // ASUMSI: beli tidak kalah jelas dari jual (≥ 0,8)
	MinMcapUsd       float64 // resep: kapitalisasi > $50 ribu
	SkipSOLDropBelow float64 // resep: SOL turun > 10% dalam 24 jam → jangan buka
	Wide             bool    // pencarian luas (profil percobaan berlabel "luas")
	// Penanda risiko pada kandidat (informasi, TIDAK menolak). Ambangnya ASUMSI
	// dan masih diuji terhadap hasil pelacak kandidat.
	FlagMicroTxUsd   float64 // rata-rata $/transaksi di bawah ini = transaksi mikro (curiga bot/wash)
	FlagNewPoolHours float64 // umur pool/token di bawah ini = baru
	FlagReboundH6    float64 // h6 <= nilai ini DAN h1 >= FlagReboundH1 = pantulan setelah dump
	FlagReboundH1    float64
	FlagPumpH6       float64 // h6 >= nilai ini = baru pump
	FlagAPRAbove     float64 // APR efektif 1 jam (rasio) di atas ini = tidak wajar
	TargetDepth      float64 // resep: ≈ -18,8% ke bawah
	MaxDepth         float64 // resep: tidak lebih dalam dari -30%
}

// DefaultConfig mengembalikan ambang bawaan.
func DefaultConfig() Config {
	return Config{
		MinTVLUsd: 15000, MinFeeTVL24h: 0.01, MinAPR1h: 0.10, MinTxPer5m: 10,
		MinVolPerMinUsd: 200, SkipBinStepLTE: 2, SkipH1Below: -5, SkipPumpAbove: 10,
		MinBuySellRatio: 0.8, MinMcapUsd: 50000, SkipSOLDropBelow: -10, Wide: true, FlagMicroTxUsd: 10, FlagNewPoolHours: 24, FlagReboundH6: -15, FlagReboundH1: 5, FlagPumpH6: 30, FlagAPRAbove: 50, TargetDepth: 0.188, MaxDepth: 0.30,
	}
}

// Verdict adalah hasil penilaian satu kolam.
type Verdict struct {
	Pool        Pool
	Pass        bool
	Profile     string   // "dasar" atau "luas" (hanya muncul di pencarian luas)
	Flags       []string // penanda risiko (informasi); kosong = bersih
	PoolAgeH    float64  // umur pool/token dalam jam; -1 = tidak diketahui
	AgeIsPool   bool     // true bila umur berasal dari pool itu sendiri (bukan pasangan tertua token)
	PriceNative float64  // harga token dalam SOL di pool ini (DexScreener); 0 = tidak diketahui
	LiquidUsd   float64  // likuiditas pool menurut DexScreener
	Reasons     []string // alasan ditolak (kosong bila lolos)
	Notes       []string // catatan yang tidak menolak (mis. kapitalisasi tidak andal)
	Mcap        float64  // 0 = tidak tersedia
	H6          float64
	HasH6       bool
	APR1h       float64 // rasio tahunan dari fee 1 jam
	FeeTVL24    float64 // fee24h / TVL (rasio, bukan persen)
	VolPerM     float64
	TxPer5m     float64
	BuySell     float64
	Bins        int // jumlah bin ke bawah (0 = tidak praktis)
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

// Evaluate menerapkan filter ke satu kolam tanpa data eksternal.
func Evaluate(p Pool, c Config) Verdict { return EvaluateWith(p, c, nil) }

// EvaluateWith menerapkan filter dengan data eksternal opsional (DexScreener).
// Tidak ada efek samping.
func EvaluateWith(p Pool, c Config, ext *Ext) Verdict {
	v := Verdict{Pool: p}
	var st TokenStats
	haveStats := false
	if ext != nil && ext.Stats != nil {
		st, haveStats = ext.Stats[p.BaseMint]
		haveStats = haveStats && st.Found
	}
	if haveStats {
		v.Mcap, v.H6, v.HasH6 = st.MarketCap, st.H6, st.HasH6
	}
	v.PoolAgeH = -1
	if ext != nil && ext.Pools != nil {
		if pi, ok := ext.Pools[p.PoolAddress]; ok {
			v.PriceNative, v.LiquidUsd = pi.PriceNative, pi.LiquidUsd
			if pi.CreatedMs > 0 {
				v.PoolAgeH, v.AgeIsPool = hoursSince(pi.CreatedMs), true
			}
		}
	}
	if v.PoolAgeH < 0 && haveStats && st.OldestMs > 0 {
		v.PoolAgeH = hoursSince(st.OldestMs)
	}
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
		switch {
		case v.HasH6 && v.H6 >= 0:
			// resep: skip hanya bila h1 < -5% DAN h6 juga negatif; h6 positif = pantulan, tidak ditolak
			v.Notes = append(v.Notes, fmt.Sprintf("turun 1 jam %.1f%% tetapi 6 jam %+.1f%% (tidak ditolak)", p.PriceChangePct, v.H6))
		case v.HasH6:
			add("turun 1 jam %.1f%% dan 6 jam %.1f%%", p.PriceChangePct, v.H6)
		default:
			add("turun 1 jam %.1f%% (< %.0f%%; tren 6 jam tidak tersedia)", p.PriceChangePct, c.SkipH1Below)
		}
	}
	if haveStats && st.HasMcap && st.MarketCap <= c.MinMcapUsd {
		if st.MarketCap < p.TVLUsd {
			// Kapitalisasi lebih kecil dari TVL kolam = data pasokan tak andal
			// (aset bungkus, mis. ZEC di Solana). Dicatat, tidak menolak.
			v.Notes = append(v.Notes, fmt.Sprintf("kapitalisasi $%.0f lebih kecil dari TVL (data tidak andal)", st.MarketCap))
		} else {
			add("kapitalisasi $%.0f ≤ $%.0f", st.MarketCap, c.MinMcapUsd)
		}
	}
	if ext != nil && ext.Stats != nil && !haveStats {
		v.Notes = append(v.Notes, "token tidak ditemukan di DexScreener (kapitalisasi dan h6 tidak diperiksa)")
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
	v.Flags = flagsOf(v, c)
	return v
}

// flagsOf menghitung penanda risiko kandidat (informasi). Menjawab kategori
// resep yang tidak bisa jadi aturan pasti: transaksi mikro/wash, pool baru,
// pantulan setelah dump, dan baru pump.
func flagsOf(v Verdict, c Config) []string {
	var f []string
	p := v.Pool
	if p.Txns > 0 {
		if avg := p.VolumeUsd / p.Txns; avg < c.FlagMicroTxUsd {
			f = append(f, fmt.Sprintf("transaksi mikro (≈ $%.0f per transaksi; curiga bot/wash)", avg))
		}
	}
	if v.PoolAgeH >= 0 && v.PoolAgeH < c.FlagNewPoolHours {
		kind := "token baru (pasangan tertua)"
		if v.AgeIsPool {
			kind = "pool baru"
		}
		f = append(f, fmt.Sprintf("%s (%.0f jam)", kind, v.PoolAgeH))
	}
	if v.HasH6 && v.H6 <= c.FlagReboundH6 && p.PriceChangePct >= c.FlagReboundH1 {
		f = append(f, fmt.Sprintf("pantulan setelah dump (h6 %+.1f%%, h1 %+.1f%%)", v.H6, p.PriceChangePct))
	}
	if v.HasH6 && v.H6 >= c.FlagPumpH6 {
		f = append(f, fmt.Sprintf("baru pump (h6 %+.1f%%)", v.H6))
	}
	if v.APR1h > c.FlagAPRAbove {
		f = append(f, fmt.Sprintf("APR tidak wajar (%.0f%%)", v.APR1h*100))
	}
	return f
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

// Scan memindai daftar panas (jendela 1 jam) dan menilai tiap kolam.
//
// Profil "dasar" = dua pindai (sort volume dan tvl_fee, 10 teratas) dan TIDAK
// pernah diubah, supaya datanya tetap bisa dibandingkan dari waktu ke waktu.
// Profil "luas" (cfg.Wide) menambah pindai 20 teratas dan pindai tanpa sort;
// kolam yang hanya muncul di sana diberi label "luas". Aturan filternya sama.
// Pindai luas bersifat best-effort: kegagalannya hanya dicatat di notes.
func Scan(ctx context.Context, c *Client, cfg Config) ([]Verdict, []string, error) {
	return ScanWith(ctx, c, nil, cfg)
}

// ScanWith sama seperti Scan, dengan data eksternal DexScreener (dex boleh nil).
// Kegagalan DexScreener tidak menggagalkan pindai: hanya dicatat, dan
// pemeriksaan kapitalisasi/h6/SOL dilewati.
func ScanWith(ctx context.Context, c *Client, dex *Dex, cfg Config) (verdicts []Verdict, notes []string, err error) {
	type spec struct {
		sort  string
		limit int
		wide  bool
	}
	specs := []spec{{"volume", 10, false}, {"tvl_fee", 10, false}}
	if cfg.Wide {
		specs = append(specs, spec{"volume", 20, true}, spec{"tvl_fee", 20, true}, spec{"", 20, true})
	}
	profile := map[string]string{}
	var pools []Pool
	for i, sp := range specs {
		if i > 0 && callGap > 0 {
			select {
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			case <-time.After(callGap):
			}
		}
		params := map[string]any{"limit": float64(sp.limit), "window": "1h"}
		if sp.sort != "" {
			params["sort"] = sp.sort
		}
		raw, cerr := c.Call(ctx, "lpbot-hot", params)
		var got []Pool
		if cerr == nil {
			got, cerr = ParseHot(raw)
		}
		if cerr != nil {
			switch {
			case i == 0:
				return nil, nil, cerr
			case sp.wide:
				name := sp.sort
				if name == "" {
					name = "bawaan"
				}
				notes = append(notes, fmt.Sprintf("pindai luas (sort=%s, %d teratas) gagal: %v", name, sp.limit, cerr))
			default:
				notes = append(notes, fmt.Sprintf("pindai sort=%s gagal: %v", sp.sort, cerr))
			}
			continue
		}
		for _, p := range got {
			if p.PoolAddress == "" || profile[p.PoolAddress] != "" {
				continue
			}
			if sp.wide {
				profile[p.PoolAddress] = "luas"
			} else {
				profile[p.PoolAddress] = "dasar"
			}
			pools = append(pools, p)
		}
	}
	var ext *Ext
	if dex != nil {
		mints := []string{solMint}
		for _, p := range pools {
			if p.BaseMint != "" && p.BaseMint != solMint {
				mints = append(mints, p.BaseMint)
			}
		}
		stats, derr := dex.Tokens(ctx, mints)
		if derr != nil {
			notes = append(notes, fmt.Sprintf("%v → kapitalisasi, tren 6 jam, dan gerbang SOL tidak diperiksa", derr))
		} else {
			ext = &Ext{Stats: stats}
			if sol, ok := stats[solMint]; ok && sol.Found {
				s := sol
				ext.SOL = &s
			}
		}
		addrs := make([]string, 0, len(pools))
		for _, p := range pools {
			addrs = append(addrs, p.PoolAddress)
		}
		pp, perr := dex.PoolPairs(ctx, addrs)
		switch {
		case perr != nil:
			notes = append(notes, fmt.Sprintf("%v → harga dan umur pool tidak tersedia; pelacak kandidat tidak mencatat", perr))
		default:
			if ext == nil {
				ext = &Ext{}
			}
			ext.Pools = pp
		}
	}
	solDrop := ""
	if ext != nil && ext.Stats != nil {
		if ext.SOL == nil {
			notes = append(notes, "harga SOL 24 jam tidak ditemukan (gerbang SOL tidak diperiksa)")
		} else {
			state := "aman"
			if ext.SOL.H24 < cfg.SkipSOLDropBelow {
				state = "TERLAMPAUI, tidak ada posisi yang layak dibuka"
				solDrop = fmt.Sprintf("SOL turun 24 jam %.1f%% (< %.0f%%)", ext.SOL.H24, cfg.SkipSOLDropBelow)
			}
			notes = append(notes, fmt.Sprintf("SOL 24 jam %+.1f%% (gerbang %.0f%%: %s)", ext.SOL.H24, cfg.SkipSOLDropBelow, state))
		}
	}
	for _, p := range pools {
		v := EvaluateWith(p, cfg, ext)
		v.Profile = profile[p.PoolAddress]
		if solDrop != "" {
			v.Reasons = append(v.Reasons, solDrop)
			v.Pass = false
		}
		verdicts = append(verdicts, v)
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
	pass, passBase, passWide, flagged := 0, 0, 0, 0
	for _, v := range vs {
		if v.Pass {
			pass++
			if len(v.Flags) > 0 {
				flagged++
			}
			if v.Profile == "luas" {
				passWide++
			} else {
				passBase++
			}
		}
	}
	fmt.Fprintf(&b, "Pindai Syra LP (jendela 1 jam): %d kolam unik, %d lolos filter (dasar %d, luas %d; bersih %d, berflag %d).\n", len(vs), pass, passBase, passWide, pass-flagged, flagged)
	for _, v := range vs {
		if v.Profile == "luas" {
			b.WriteString("Keterangan: \"(luas)\" = kolam yang hanya ditemukan pencarian lebih luas (20 teratas / tanpa sort), profil percobaan terpisah; angka profil dasar tetap tidak berubah.\n")
			break
		}
	}
	if flagged > 0 {
		b.WriteString("Keterangan: \"⚠\" = penanda risiko pada kandidat (informasi, bukan penolakan); ambangnya asumsi dan masih diuji.\n")
	}
	if pass > 0 {
		b.WriteString("\nKANDIDAT (hanya informasi; tidak ada posisi dibuka):\n")
		for _, v := range vs {
			if !v.Pass {
				continue
			}
			p := v.Pool
			label := p.PoolName + profileSuffix(v)
			extra := ""
			if v.Mcap > 0 {
				extra += fmt.Sprintf(", mcap $%.0f", v.Mcap)
			}
			if v.HasH6 {
				extra += fmt.Sprintf(", h6 %+.1f%%", v.H6)
			}
			fmt.Fprintf(&b, "- %s: TVL $%.0f, vol $%.0f/menit, %.0f tx/5m, APR efektif 1j %.0f%%, fee24j/TVL %.2f%%, beli/jual %.2f, h1 %+.1f%%%s, binStep %.0f, ±%d bin (≈-%.1f%%)\n",
				label, p.TVLUsd, v.VolPerM, v.TxPer5m, v.APR1h*100, v.FeeTVL24*100, v.BuySell, p.PriceChangePct, extra, p.BinStep, v.Bins, 18.8)
			for _, n := range v.Notes {
				fmt.Fprintf(&b, "  catatan: %s\n", n)
			}
			if len(v.Flags) > 0 {
				fmt.Fprintf(&b, "  ⚠ %s\n", strings.Join(v.Flags, "; "))
			}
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
		fmt.Fprintf(&b, "- %s: %s\n", v.Pool.PoolName+profileSuffix(v), strings.Join(v.Reasons, "; "))
		shown++
	}
	for _, n := range notes {
		fmt.Fprintf(&b, "Catatan: %s\n", n)
	}
	b.WriteString("Tidak diperiksa: pasca-dump/dekat puncak, wash trading, jeda 24 jam setelah stop-loss (butuh penilaian atau status posisi).\n")
	return b.String()
}

// profileSuffix memberi label " (luas)" pada kolam yang hanya ditemukan oleh
// pencarian luas; kolam profil dasar tidak diberi label.
func profileSuffix(v Verdict) string {
	if v.Profile == "luas" {
		return " (luas)"
	}
	return ""
}
