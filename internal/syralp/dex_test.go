package syralp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	jupMint = "JUPyiwrYJFskUPiHa7hkeR8VUtAeFoSYbKedZNsDvCN"
	zecMint = "A7bdiYdS5GjqGFtxf17ppRHtDKPkkRqbKtR27dxvQXaS"
)

// Fixture berbentuk respons nyata DexScreener /tokens/v1/solana (1 Des 2026):
// angka JUP, ZEC, dan SOL dari respons asli; satu pasangan JUP berlikuiditas
// rendah ditambahkan untuk menguji pemilihan pasangan terbaik.
func dexFixture(solH24 string) string {
	return `[
{"chainId":"solana","dexId":"meteora","baseToken":{"address":"` + jupMint + `","symbol":"JUP"},"priceChange":{"h1":9.9,"h6":9.9,"h24":9.9},"liquidity":{"usd":1200},"marketCap":111},
{"chainId":"solana","dexId":"orca","baseToken":{"address":"` + jupMint + `","symbol":"JUP"},"priceChange":{"m5":-0.13,"h1":0.26,"h6":0.05,"h24":1.72},"liquidity":{"usd":505780.67},"fdv":1732643820,"marketCap":821614604},
{"chainId":"solana","dexId":"orca","baseToken":{"address":"` + zecMint + `","symbol":"ZEC"},"priceChange":{"h1":0.59,"h6":-0.67,"h24":12.21},"liquidity":{"usd":2224020.99},"fdv":20781,"marketCap":20781},
{"chainId":"solana","dexId":"orca","baseToken":{"address":"` + solMint + `","symbol":"SOL"},"priceChange":{"h1":0.51,"h6":-0.31,"h24":` + solH24 + `},"liquidity":{"usd":18267874.21}}
]`
}

func dexServer(t *testing.T, body string, status int) *Dex {
	return dexServerPools(t, body, status, `{"schemaVersion":"1.0.0","pairs":[]}`)
}

// dexServerPools melayani endpoint token (/tokens/v1/solana/…) dan endpoint
// per-alamat pool (/latest/dex/pairs/solana/…) dengan badan berbeda.
func dexServerPools(t *testing.T, tokensBody string, status int, poolsBody string) *Dex {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/tokens/v1/solana/"):
			w.WriteHeader(status)
			w.Write([]byte(tokensBody))
		case strings.HasPrefix(r.URL.Path, "/latest/dex/pairs/solana/"):
			w.WriteHeader(status)
			w.Write([]byte(poolsBody))
		default:
			t.Errorf("path tak terduga: %s", r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)
	return NewDexWithBase(srv.URL, nil)
}

// Respons nyata /latest/dex/pairs/solana/{alamat pool} (2 Des 2026) untuk empat
// pool Meteora. Endpoint token TIDAK mengembalikan pool ini (hanya pasangan
// terbaik per token), itu sebabnya endpoint per-alamat dipakai.
const realPools = `{"schemaVersion":"1.0.0","pairs":[
{"chainId":"solana","dexId":"meteora","pairAddress":"C8Gr6AUuq9hEdSYJzoEpNcdjpojPZwqG5MtQbeouNNwg","baseToken":{"address":"` + jupMint + `","symbol":"JUP"},"quoteToken":{"symbol":"SOL"},"priceNative":"0.003309","liquidity":{"usd":1643254.72},"pairCreatedAt":1706713193000,"priceChange":{"h1":-0.04,"h6":-4.15}},
{"chainId":"solana","dexId":"meteora","pairAddress":"Hz1EtXTGaFEtAWRgRNpDMFV6vnSZtQUY9UqmdM6vfKSS","baseToken":{"address":"cbbtcf3aa214zXHbiAZQwf4122FBYbraNdFqgw4iMij","symbol":"cbBTC"},"quoteToken":{"symbol":"SOL"},"priceNative":"826.2661","liquidity":{"usd":175430.26},"pairCreatedAt":1749212868000},
{"chainId":"solana","dexId":"meteora","pairAddress":"zxTpi4BtaWX3mgdAPoezkMD1hxx8CdeCfrqXMWvSCLX","baseToken":{"address":"6GmAFSYs4gk3FDao5FzzySQpPZaWsa4rUJHacpMpUNgx","symbol":"STONK"},"quoteToken":{"symbol":"SOL"},"priceNative":"0.0005489","liquidity":{"usd":407599.35},"pairCreatedAt":1786531900000}
]}`

func TestDexTokensPicksBestPairAndHandlesMissingMcap(t *testing.T) {
	d := dexServer(t, dexFixture("3.04"), 200)
	got, err := d.Tokens(context.Background(), []string{jupMint, zecMint, solMint})
	if err != nil {
		t.Fatal(err)
	}
	jup := got[jupMint]
	if !jup.HasMcap || jup.MarketCap != 821614604 || !jup.HasH6 || jup.H6 != 0.05 || jup.H24 != 1.72 {
		t.Errorf("JUP harus memakai pasangan likuiditas tertinggi: %+v", jup)
	}
	if zec := got[zecMint]; !zec.HasMcap || zec.MarketCap != 20781 || zec.H6 != -0.67 {
		t.Errorf("ZEC salah: %+v", zec)
	}
	if sol := got[solMint]; !sol.Found || sol.HasMcap || sol.H24 != 3.04 {
		t.Errorf("SOL tanpa mcap harus Found && !HasMcap: %+v", sol)
	}
}

func TestDexTokensErrors(t *testing.T) {
	if _, err := dexServer(t, `{}`, 500).Tokens(context.Background(), []string{jupMint}); err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("HTTP 500 harus galat: %v", err)
	}
	if _, err := dexServer(t, `bukan json`, 200).Tokens(context.Background(), []string{jupMint}); err == nil {
		t.Error("JSON rusak harus galat")
	}
}

func extFor(m ...struct {
	mint string
	st   TokenStats
}) *Ext {
	e := &Ext{Stats: map[string]TokenStats{}}
	for _, x := range m {
		e.Stats[x.mint] = x.st
	}
	return e
}

func TestMcapRule(t *testing.T) {
	cfg := DefaultConfig()
	mk := func(mcap float64, has bool, tvl float64) Verdict {
		p := goodPool()
		p.TVLUsd, p.Fee24hUsd = tvl, tvl*0.02
		p.FeeUsd = tvl * 0.001
		p.VolumeUsd = 20000
		ext := extFor(struct {
			mint string
			st   TokenStats
		}{p.BaseMint, TokenStats{Found: true, HasMcap: has, MarketCap: mcap, HasH6: true, H6: 1}})
		return EvaluateWith(p, cfg, ext)
	}
	if v := mk(30000, true, 20000); v.Pass || !strings.Contains(strings.Join(v.Reasons, ";"), "kapitalisasi") {
		t.Errorf("mcap $30k > TVL $20k harus ditolak: %+v", v.Reasons)
	}
	if v := mk(20781, true, 113000); !v.Pass || !strings.Contains(strings.Join(v.Notes, ";"), "tidak andal") {
		t.Errorf("mcap < TVL (kasus ZEC) harus lolos dengan catatan: pass=%v %v %v", v.Pass, v.Reasons, v.Notes)
	}
	if v := mk(0, false, 120000); !v.Pass {
		t.Errorf("mcap tidak tersedia tidak boleh menolak: %v", v.Reasons)
	}
	if v := mk(5e8, true, 120000); !v.Pass {
		t.Errorf("mcap besar harus lolos: %v", v.Reasons)
	}
}

func TestH6Rule(t *testing.T) {
	cfg := DefaultConfig()
	mk := func(h1, h6 float64, hasH6 bool) Verdict {
		p := goodPool()
		p.PriceChangePct = h1
		ext := extFor(struct {
			mint string
			st   TokenStats
		}{p.BaseMint, TokenStats{Found: true, HasH6: hasH6, H6: h6}})
		return EvaluateWith(p, cfg, ext)
	}
	if v := mk(-6, 1, true); !v.Pass || !strings.Contains(strings.Join(v.Notes, ";"), "tidak ditolak") {
		t.Errorf("h1 -6%% tapi h6 positif tidak ditolak (resep): %v %v", v.Reasons, v.Notes)
	}
	if v := mk(-6, -1, true); v.Pass || !strings.Contains(strings.Join(v.Reasons, ";"), "6 jam") {
		t.Errorf("h1 -6%% dan h6 negatif harus ditolak: %v", v.Reasons)
	}
	if v := mk(-6, 0, false); v.Pass || !strings.Contains(strings.Join(v.Reasons, ";"), "tren 6 jam tidak tersedia") {
		t.Errorf("tanpa h6, h1 -6%% ditolak (fallback ketat): %v", v.Reasons)
	}
	// tanpa data eksternal sama sekali: perilaku lama
	p := goodPool()
	p.PriceChangePct = -6
	if v := Evaluate(p, cfg); v.Pass {
		t.Error("Evaluate tanpa ext harus menolak h1 -6%")
	}
}

func scanServers(t *testing.T, dex *Dex) ([]Verdict, []string, error) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(realHot)) }))
	t.Cleanup(srv.Close)
	c := NewWithBase(srv.URL, tokenFile(t, 0o600), "", nil)
	return ScanWith(context.Background(), c, dex, DefaultConfig())
}

func TestScanWithDexAddsNotesAndSOLGate(t *testing.T) {
	vs, notes, err := scanServers(t, dexServer(t, dexFixture("3.04"), 200))
	if err != nil || len(vs) != 4 {
		t.Fatalf("ScanWith: %v (%d)", err, len(vs))
	}
	if !strings.Contains(strings.Join(notes, ";"), "SOL 24 jam +3.0% (gerbang -10%: aman)") {
		t.Errorf("catatan SOL salah: %v", notes)
	}
	for _, v := range vs {
		if v.Pool.PoolName == "ZEC-SOL" {
			if !strings.Contains(strings.Join(v.Notes, ";"), "tidak andal") {
				t.Errorf("ZEC harus bercatatan mcap tidak andal: %v", v.Notes)
			}
		}
	}
	// SOL anjlok: semua ditolak dengan alasan gerbang SOL
	vs, notes, err = scanServers(t, dexServer(t, dexFixture("-12.5"), 200))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vs {
		if v.Pass || !strings.Contains(strings.Join(v.Reasons, ";"), "SOL turun 24 jam -12.5%") {
			t.Errorf("%s harus ditolak gerbang SOL: %v", v.Pool.PoolName, v.Reasons)
		}
	}
	if !strings.Contains(strings.Join(notes, ";"), "TERLAMPAUI") {
		t.Errorf("catatan gerbang SOL terlampaui tidak ada: %v", notes)
	}
}

func TestScanWithDexFailureDoesNotBreakScan(t *testing.T) {
	vs, notes, err := scanServers(t, dexServer(t, `{}`, 503))
	if err != nil || len(vs) != 4 {
		t.Fatalf("kegagalan DexScreener tidak boleh menggagalkan pindai: %v (%d)", err, len(vs))
	}
	if !strings.Contains(strings.Join(notes, ";"), "tidak diperiksa") || !strings.Contains(strings.Join(notes, ";"), "503") {
		t.Errorf("catatan kegagalan DexScreener tidak ada: %v", notes)
	}
}

func TestReportShowsMcapAndH6ForCandidate(t *testing.T) {
	p := goodPool()
	ext := extFor(struct {
		mint string
		st   TokenStats
	}{p.BaseMint, TokenStats{Found: true, HasMcap: true, MarketCap: 2.5e6, HasH6: true, H6: 1.2}})
	rep := Report([]Verdict{EvaluateWith(p, DefaultConfig(), ext)}, nil, 5)
	if !strings.Contains(rep, "mcap $2500000") || !strings.Contains(rep, "h6 +1.2%") {
		t.Errorf("laporan kandidat tanpa mcap/h6:\n%s", rep)
	}
}

func TestDexPoolPairsParsesRealMeteoraPools(t *testing.T) {
	d := dexServerPools(t, `[]`, 200, realPools)
	got, err := d.PoolPairs(context.Background(), []string{"C8Gr6AUuq9hEdSYJzoEpNcdjpojPZwqG5MtQbeouNNwg", "Hz1EtXTGaFEtAWRgRNpDMFV6vnSZtQUY9UqmdM6vfKSS", "zxTpi4BtaWX3mgdAPoezkMD1hxx8CdeCfrqXMWvSCLX"})
	if err != nil || len(got) != 3 {
		t.Fatalf("PoolPairs: %v (%d)", err, len(got))
	}
	jup := got["C8Gr6AUuq9hEdSYJzoEpNcdjpojPZwqG5MtQbeouNNwg"]
	if jup.PriceNative != 0.003309 || jup.LiquidUsd != 1643254.72 || jup.CreatedMs != 1706713193000 || jup.Quote != "SOL" {
		t.Errorf("JUP salah: %+v", jup)
	}
	if got["Hz1EtXTGaFEtAWRgRNpDMFV6vnSZtQUY9UqmdM6vfKSS"].PriceNative != 826.2661 {
		t.Errorf("priceNative berupa string harus terbaca: %+v", got)
	}
}

func TestDexPoolPairsAcceptsBareArrayAndErrors(t *testing.T) {
	bare := `[{"pairAddress":"X","priceNative":"2.5","liquidity":{"usd":10},"baseToken":{"address":"M"}}]`
	got, err := dexServerPools(t, `[]`, 200, bare).PoolPairs(context.Background(), []string{"X"})
	if err != nil || got["X"].PriceNative != 2.5 {
		t.Errorf("larik langsung harus diterima: %v %+v", err, got)
	}
	if _, err := dexServerPools(t, `[]`, 500, `{}`).PoolPairs(context.Background(), []string{"X"}); err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("HTTP 500 harus galat: %v", err)
	}
	if _, err := dexServerPools(t, `[]`, 200, `bukan json`).PoolPairs(context.Background(), []string{"X"}); err == nil {
		t.Error("JSON rusak harus galat")
	}
}

func TestScanFillsPoolPriceAndAgeFromPoolEndpoint(t *testing.T) {
	// hot-list nyata (4 pool); endpoint pool memberi 3 di antaranya (cbBTC, JUP, STONK)
	vs, notes, err := scanServers(t, dexServerPools(t, dexFixture("3.04"), 200, realPools))
	if err != nil || len(vs) != 4 {
		t.Fatalf("ScanWith: %v (%d) %v", err, len(vs), notes)
	}
	byName := map[string]Verdict{}
	for _, v := range vs {
		byName[v.Pool.PoolName] = v
	}
	if v := byName["JUP-SOL"]; v.PriceNative != 0.003309 || v.LiquidUsd != 1643254.72 || !v.AgeIsPool || v.PoolAgeH < 0 {
		t.Errorf("JUP-SOL harus berharga dan berumur dari pool: %+v", v)
	}
	if v := byName["ZEC-SOL"]; v.PriceNative != 0 {
		t.Errorf("pool yang tidak ada di DexScreener tidak boleh berharga: %+v", v)
	}
	// kegagalan endpoint pool: pindai tetap jalan, ada catatan
	vs, notes, err = scanServers(t, dexServerPools(t, dexFixture("3.04"), 200, `bukan json`))
	if err != nil || len(vs) != 4 || !strings.Contains(strings.Join(notes, ";"), "pelacak kandidat tidak mencatat") {
		t.Errorf("kegagalan endpoint pool harus hanya jadi catatan: %v %d %v", err, len(vs), notes)
	}
}
