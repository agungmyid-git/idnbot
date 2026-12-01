package syralp

import (
	"strings"
	"testing"
	"time"
)

func reportFor(t *testing.T, pools ...Pool) string {
	t.Helper()
	var vs []Verdict
	for _, p := range pools {
		vs = append(vs, Evaluate(p, DefaultConfig()))
	}
	return Report(vs, nil, 8)
}

func TestSummarizeAggregates(t *testing.T) {
	real, _ := ParseHot(realHot)
	rejectOnly := reportFor(t, real...)                   // 4 kolam, semua ditolak
	withCand := reportFor(t, append(real, goodPool())...) // 5 kolam, 1 lolos
	loc := time.FixedZone("WIB", 7*3600)
	now := time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC) // 21:00 WIB
	runs := []Run{
		{At: now.Add(-3 * time.Hour), Output: rejectOnly},
		{At: now.Add(-2 * time.Hour), Output: withCand},
		{At: now.Add(-1 * time.Hour), Output: withCand},
		{At: now.Add(-30 * time.Minute), Output: "error: Syra LP membalas HTTP 500: x", Failed: true},
	}
	out := Summarize(runs, loc, now, 24)
	for _, want := range []string{
		"MODE BAYANGAN", "01/12 21:00 WIB",
		"4 dari 24 jam (berhasil 3, galat 1)",
		"Pindai dengan kandidat lolos filter: 2 dari 3",
		"GOOD-SOL: 2×",
		"Galat: Syra LP membalas HTTP 500",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("ringkasan tanpa %q:\n%s", want, out)
		}
	}
	// 3 pindai sukses × 4 kolam nyata, semuanya gagal di gerbang Syra = 12.
	if !strings.Contains(out, "fee24j/TVL < 1% (gerbang Syra): 12") {
		t.Errorf("hitungan gerbang Syra salah:\n%s", out)
	}
	if !strings.Contains(out, "binStep terlalu kecil: 3") { // cbBTC di tiap pindai sukses
		t.Errorf("hitungan binStep salah:\n%s", out)
	}
}

func TestSummarizeEmptyAndAllRejected(t *testing.T) {
	loc := time.UTC
	now := time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC)
	if out := Summarize(nil, loc, now, 24); !strings.Contains(out, "Tidak ada pindai tercatat") {
		t.Errorf("kosong harus memperingatkan jadwal: %s", out)
	}
	real, _ := ParseHot(realHot)
	rej := reportFor(t, real...)
	out := Summarize([]Run{{At: now, Output: rej}}, loc, now, 24)
	if !strings.Contains(out, "diam di SOL") || strings.Contains(out, "Kolam yang pernah lolos") {
		t.Errorf("semua ditolak harus 'diam di SOL':\n%s", out)
	}
}

func TestSummarizeUnrecognizedOutputCountsAsError(t *testing.T) {
	now := time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC)
	out := Summarize([]Run{{At: now, Output: "teks aneh"}}, time.UTC, now, 24)
	if !strings.Contains(out, "galat 1") || !strings.Contains(out, "tidak dikenali") {
		t.Errorf("keluaran tak dikenal harus dihitung galat:\n%s", out)
	}
}

func TestCategorizeCoversAllReasons(t *testing.T) {
	cfg := DefaultConfig()
	bad := goodPool()
	bad.IsStockLookalike, bad.QuoteSymbol, bad.QuoteMint = true, "USDC", "usdc"
	bad.BinStep, bad.TVLUsd, bad.Fee24hUsd, bad.PriceChangePct = 2, 1000, 1, -9
	bad.FeeUsd, bad.Txns, bad.VolumeUsd, bad.TxnsBuys, bad.TxnsSells = 0.1, 10, 100, 1, 9
	for _, r := range Evaluate(bad, cfg).Reasons {
		if categorize(r) == "lainnya" {
			t.Errorf("alasan %q tidak punya kategori", r)
		}
	}
}

func TestSummarizePerScanAveragesAndSmallSampleWarning(t *testing.T) {
	real, _ := ParseHot(realHot)
	rej := reportFor(t, real...) // 4 kolam, semua gagal gerbang Syra
	now := time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC)
	var runs []Run
	for i := 0; i < 3; i++ {
		runs = append(runs, Run{At: now.Add(time.Duration(-i) * time.Hour), Output: rej})
	}
	out := Summarize(runs, time.UTC, now, 24)
	if !strings.Contains(out, "gerbang Syra): 12 (4.0 per pindai)") {
		t.Errorf("rata-rata per pindai tidak ada:\n%s", out)
	}
	if !strings.Contains(out, "Peringatan: baru 3 pindai berhasil") || !strings.Contains(out, "Jangan menafsirkan selisih") {
		t.Errorf("peringatan sampel kecil tidak ada:\n%s", out)
	}
	// 24 pindai atau lebih: tanpa peringatan
	for len(runs) < 24 {
		runs = append(runs, Run{At: now, Output: rej})
	}
	if out := Summarize(runs, time.UTC, now, 24); strings.Contains(out, "Peringatan: baru") {
		t.Errorf("24 pindai tidak boleh diberi peringatan:\n%s", out)
	}
}

func testNow() time.Time { return time.Date(2026, 12, 2, 14, 0, 0, 0, time.UTC) }
