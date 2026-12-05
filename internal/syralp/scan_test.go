package syralp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Fixture: 4 kolam pertama dari respons nyata lpbot-hot (window 1h, sort
// volume) yang ditempel pemilik pada 1 Des 2026. Data kolam publik.
const realHot = `{"success":true,"data":{"count":4,"page":0,"quote":"sol","window":"1h","sort":"volume","pools":[
{"index":1,"poolAddress":"C8Gr6AUuq9hEdSYJzoEpNcdjpojPZwqG5MtQbeouNNwg","poolName":"JUP-SOL","baseSymbol":"JUP","quoteSymbol":"SOL","baseMint":"JUPyiwrYJFskUPiHa7hkeR8VUtAeFoSYbKedZNsDvCN","quoteMint":"So11111111111111111111111111111111111111112","binStep":80,"tvlUsd":1676051.437098594,"volumeUsd":83253.12487867595,"txns":608,"txnsBuys":313,"txnsSells":295,"priceChangePct":1.36,"feeUsd":113.71952271464892,"feeAprEstimate":0.37921164051420514,"volume24hUsd":1263818.165192516,"fee24hUsd":1741.3101782146546,"isTokenizedStock":false,"isStockLookalike":false},
{"index":2,"poolAddress":"Hz1EtXTGaFEtAWRgRNpDMFV6vnSZtQUY9UqmdM6vfKSS","poolName":"cbBTC-SOL","baseSymbol":"cbBTC","quoteSymbol":"SOL","baseMint":"cbbtcf3aa214zXHbiAZQwf4122FBYbraNdFqgw4iMij","quoteMint":"So11111111111111111111111111111111111111112","binStep":1,"tvlUsd":161790.76341619832,"volumeUsd":187177.28561026143,"txns":789,"txnsBuys":403,"txnsSells":386,"priceChangePct":0.59,"feeUsd":18.866451364398714,"feeAprEstimate":1.4815351375908061,"volume24hUsd":5758919.152872765,"fee24hUsd":656.7087696951751,"isTokenizedStock":false,"isStockLookalike":false},
{"index":3,"poolAddress":"ForWDAgkpGS5CnvDN8YBuEcDFtKtuhiu7CDm4bpn15TZ","poolName":"ZEC-SOL","baseSymbol":"ZEC","quoteSymbol":"SOL","baseMint":"A7bdiYdS5GjqGFtxf17ppRHtDKPkkRqbKtR27dxvQXaS","quoteMint":"So11111111111111111111111111111111111111112","binStep":10,"tvlUsd":113732.58570933352,"volumeUsd":52721.72348709759,"txns":349,"txnsBuys":173,"txnsSells":176,"priceChangePct":0.83,"feeUsd":82.0733836132268,"feeAprEstimate":2.3299140408541184,"volume24hUsd":741299.869122243,"fee24hUsd":725.9921872515633,"isTokenizedStock":false,"isStockLookalike":false},
{"index":4,"poolAddress":"zxTpi4BtaWX3mgdAPoezkMD1hxx8CdeCfrqXMWvSCLX","poolName":"STONK-SOL","baseSymbol":"STONK","quoteSymbol":"SOL","baseMint":"6GmAFSYs4gk3FDao5FzzySQpPZaWsa4rUJHacpMpUNgx","quoteMint":"So11111111111111111111111111111111111111112","binStep":20,"tvlUsd":895186.6259347447,"volumeUsd":54636.042072988836,"txns":154,"txnsBuys":57,"txnsSells":97,"priceChangePct":0.75,"feeUsd":100.79388678248016,"feeAprEstimate":1.0940338673566263,"volume24hUsd":1227655.2783272737,"fee24hUsd":2683.190373636489,"isTokenizedStock":false,"isStockLookalike":false}]}}`

func approx(a, b, tol float64) bool { d := a - b; return d < tol && d > -tol }

func TestFeeAprFormulaMatchesRealData(t *testing.T) {
	pools, err := ParseHot(realHot)
	if err != nil || len(pools) != 4 {
		t.Fatalf("ParseHot: %v (%d)", err, len(pools))
	}
	for _, p := range pools {
		if got := p.Fee24hUsd / p.TVLUsd * 365; !approx(got, p.FeeAprEstimate, 1e-9) {
			t.Errorf("%s: fee24h/TVL*365 = %v, API = %v", p.PoolName, got, p.FeeAprEstimate)
		}
	}
}

func TestRealPoolsAllRejectedByFeeTVLGate(t *testing.T) {
	pools, _ := ParseHot(realHot)
	for _, p := range pools {
		v := Evaluate(p, DefaultConfig())
		if v.Pass {
			t.Errorf("%s seharusnya ditolak (fee24j/TVL < 1%%)", p.PoolName)
		}
		if !strings.Contains(strings.Join(v.Reasons, ";"), "gerbang Syra") {
			t.Errorf("%s: alasan gerbang Syra tidak ada: %v", p.PoolName, v.Reasons)
		}
	}
	// cbBTC (binStep 1) juga harus ditolak karena binStep kecil.
	v := Evaluate(pools[1], DefaultConfig())
	if !strings.Contains(strings.Join(v.Reasons, ";"), "binStep") {
		t.Errorf("cbBTC: alasan binStep tidak ada: %v", v.Reasons)
	}
}

func TestBinsFor(t *testing.T) {
	cases := []struct {
		step float64
		want int
	}{{20, 104}, {80, 26}, {10, 208}, {1, 0}, {2, 0}, {0, 0}}
	for _, c := range cases {
		if got := BinsFor(c.step, 0.188, 0.30, 2); got != c.want {
			t.Errorf("BinsFor(%v) = %d, ingin %d", c.step, got, c.want)
		}
	}
}

func goodPool() Pool {
	return Pool{PoolAddress: "GoodPool1111111111111111111111111111111111", PoolName: "GOOD-SOL", BaseSymbol: "GOOD", QuoteSymbol: "SOL",
		BaseMint: "GOODmint", QuoteMint: solMint, BinStep: 20, TVLUsd: 120000, VolumeUsd: 20000, Txns: 200, TxnsBuys: 100, TxnsSells: 100,
		PriceChangePct: 0.5, FeeUsd: 40, Fee24hUsd: 2500}
}

func TestGoodPoolPassesAndEachRuleRejects(t *testing.T) {
	cfg := DefaultConfig()
	v := Evaluate(goodPool(), cfg)
	if !v.Pass || v.Bins != 104 {
		t.Fatalf("kolam bagus harus lolos dengan 104 bin: %+v", v)
	}
	mut := map[string]func(*Pool){
		"tiruan ticker": func(p *Pool) { p.IsStockLookalike = true },
		"saham tokeni":  func(p *Pool) { p.IsTokenizedStock = true },
		"token/SOL":     func(p *Pool) { p.QuoteSymbol, p.QuoteMint = "USDC", "usdc" },
		"binStep":       func(p *Pool) { p.BinStep = 2 },
		"TVL":           func(p *Pool) { p.TVLUsd = 10000; p.Fee24hUsd = 500 },
		"gerbang Syra":  func(p *Pool) { p.Fee24hUsd = 500 },
		"turun 1 jam":   func(p *Pool) { p.PriceChangePct = -6 },
		"lonjakan":      func(p *Pool) { p.PriceChangePct = 15 },
		"APR efektif":   func(p *Pool) { p.FeeUsd = 1 },
		"transaksi":     func(p *Pool) { p.Txns = 60; p.TxnsBuys = 30; p.TxnsSells = 30 },
		"volume":        func(p *Pool) { p.VolumeUsd = 6000 },
		"beli/jual":     func(p *Pool) { p.TxnsBuys = 60; p.TxnsSells = 140 },
	}
	for name, f := range mut {
		p := goodPool()
		f(&p)
		v := Evaluate(p, cfg)
		if v.Pass || !strings.Contains(strings.Join(v.Reasons, ";"), name) {
			t.Errorf("%s: harus ditolak dengan alasan itu, dapat Pass=%v %v", name, v.Pass, v.Reasons)
		}
	}
}

func TestParseHotPaywallAndFailure(t *testing.T) {
	if _, err := ParseHot(`{"success":true,"data":{"paywall":true,"pools":[]}}`); err == nil || !strings.Contains(err.Error(), "paywall") {
		t.Errorf("paywall harus galat: %v", err)
	}
	if _, err := ParseHot(`{"success":false}`); err == nil {
		t.Error("success=false harus galat")
	}
	if _, err := ParseHot(`bukan json`); err == nil {
		t.Error("JSON rusak harus galat")
	}
}

func TestScanMergesDedupesAndSurvivesSecondFailure(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 2 {
			w.WriteHeader(500)
			w.Write([]byte(`{"error":"x"}`))
			return
		}
		w.Write([]byte(realHot))
	}))
	defer srv.Close()
	c := NewWithBase(srv.URL, tokenFile(t, 0o600), "", nil)
	vs, notes, err := Scan(context.Background(), c, DefaultConfig())
	if err != nil || len(vs) != 4 {
		t.Fatalf("Scan: %v (%d kolam)", err, len(vs))
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "tvl_fee") {
		t.Errorf("catatan kegagalan pindai kedua tidak ada: %v", notes)
	}
	rep := Report(vs, notes, 3)
	for _, want := range []string{"4 kolam unik, 0 lolos", "DITOLAK", "JUP-SOL", "… dan 1 kolam lain", "Tidak diperiksa"} {
		if !strings.Contains(rep, want) {
			t.Errorf("laporan tanpa %q:\n%s", want, rep)
		}
	}
	if strings.Contains(rep, testToken) {
		t.Error("token bocor di laporan")
	}
}

func TestScanFirstFailureIsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer srv.Close()
	c := NewWithBase(srv.URL, tokenFile(t, 0o600), "", nil)
	if _, _, err := Scan(context.Background(), c, DefaultConfig()); err == nil {
		t.Error("kegagalan pindai pertama harus galat")
	}
}

func TestReportListsCandidate(t *testing.T) {
	v := Evaluate(goodPool(), DefaultConfig())
	rep := Report([]Verdict{v}, nil, 5)
	if !strings.Contains(rep, "1 lolos") || !strings.Contains(rep, "KANDIDAT") || !strings.Contains(rep, "GOOD-SOL") || !strings.Contains(rep, "104 bin") {
		t.Errorf("laporan kandidat tidak sesuai:\n%s", rep)
	}
}

func init() { callGap = 0 } // tes tidak perlu menunggu jeda antar panggilan
