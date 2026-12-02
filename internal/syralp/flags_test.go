package syralp

import (
	"strings"
	"testing"
	"time"
)

// Lima kandidat nyata dari laporan harian 2 Des 2026 (28 pindai). Pool dibentuk
// ulang dari angka laporan: vol/menit, tx/5 menit, APR efektif, h1, h6, TVL.
type realCand struct {
	name           string
	tvl, volPerMin float64
	tx5m, buySell  float64
	h1, h6         float64
	fee24Tvl       float64 // rasio (0,0254 = 2,54%)
	apr            float64 // rasio (6,66 = 666%)
	binStep        float64
	mcap           float64
	ageH           float64 // 0 = tidak diketahui
	wantFlags      []string
}

func (r realCand) build(fixed time.Time) (Pool, *Ext) {
	p := goodPool()
	p.PoolName, p.PoolAddress, p.BaseMint = r.name, "ADDR-"+r.name, "MINT-"+r.name
	p.TVLUsd, p.VolumeUsd = r.tvl, r.volPerMin*60
	p.Txns = r.tx5m * 12
	p.TxnsSells = p.Txns / (1 + r.buySell)
	p.TxnsBuys = p.Txns - p.TxnsSells
	p.PriceChangePct = r.h1
	p.FeeUsd = r.apr * r.tvl / 8760
	p.Fee24hUsd = r.fee24Tvl * r.tvl
	p.BinStep = r.binStep
	st := TokenStats{Found: true, HasMcap: true, MarketCap: r.mcap, HasH6: true, H6: r.h6}
	ext := &Ext{Stats: map[string]TokenStats{p.BaseMint: st}, Pools: map[string]PairInfo{}}
	if r.ageH > 0 {
		ext.Pools[p.PoolAddress] = PairInfo{CreatedMs: fixed.Add(-time.Duration(r.ageH * float64(time.Hour))).UnixMilli(), PriceNative: 0.5, LiquidUsd: r.tvl}
	}
	return p, ext
}

var realCands = []realCand{
	{"ANT-SOL", 31484, 218, 268, 0.81, 3.4, 6.1, 0.0254, 6.66, 20, 1681186, 0, []string{"transaksi mikro"}},
	{"CLAUDIA-SOL", 394411, 1500, 135, 1.10, 2.4, 77.7, 0.0741, 14.21, 50, 12789081, 0, []string{"baru pump"}},
	{"INFINITE-SOL", 16291, 290, 225, 1.16, 8.5, -20.0, 0.4148, 226.29, 100, 412740, 13, []string{"transaksi mikro", "pool baru (13 jam)", "pantulan setelah dump", "APR tidak wajar"}},
	{"SI-SOL", 51250, 469, 15, 1.21, 4.9, 34.7, 0.0260, 14.67, 30, 14851926, 0, []string{"baru pump"}},
	{"mihao-SOL", 20354, 209, 48, 0.81, 3.9, 1.1, 0.0175, 12.77, 20, 5204697, 0, nil},
}

func TestFlagsOnFiveRealCandidates(t *testing.T) {
	fixed := time.Date(2026, 12, 2, 1, 0, 0, 0, time.UTC)
	nowFn = func() time.Time { return fixed }
	defer func() { nowFn = time.Now }()

	var vs []Verdict
	for _, rc := range realCands {
		p, ext := rc.build(fixed)
		v := EvaluateWith(p, DefaultConfig(), ext)
		v.Profile = "dasar"
		if !v.Pass {
			t.Errorf("%s harus lolos filter (data dari laporan): %v", rc.name, v.Reasons)
		}
		joined := strings.Join(v.Flags, " | ")
		if len(rc.wantFlags) == 0 && len(v.Flags) != 0 {
			t.Errorf("%s harus bersih, dapat: %v", rc.name, v.Flags)
		}
		for _, want := range rc.wantFlags {
			if !strings.Contains(joined, want) {
				t.Errorf("%s tanpa penanda %q: %v", rc.name, want, v.Flags)
			}
		}
		if len(rc.wantFlags) > 0 && len(v.Flags) != len(rc.wantFlags) {
			t.Errorf("%s jumlah penanda %d, ingin %d: %v", rc.name, len(v.Flags), len(rc.wantFlags), v.Flags)
		}
		vs = append(vs, v)
	}
	rep := Report(vs, nil, 5)
	for _, want := range []string{"5 lolos filter (dasar 5, luas 0; bersih 1, berflag 4)", "⚠ transaksi mikro", "Keterangan: \"⚠\""} {
		if !strings.Contains(rep, want) {
			t.Errorf("laporan tanpa %q:\n%s", want, rep)
		}
	}
	// baris mihao-SOL tidak boleh diikuti baris ⚠
	i := strings.Index(rep, "- mihao-SOL:")
	if i < 0 {
		t.Fatalf("mihao-SOL tidak ada di laporan:\n%s", rep)
	}
	tail := rep[i:]
	if nl := strings.Index(tail, "\n"); nl >= 0 && strings.HasPrefix(strings.TrimSpace(tail[nl+1:]), "⚠") {
		t.Errorf("mihao-SOL harus bersih, tetapi diikuti baris ⚠:\n%s", rep)
	}
}

func TestTokenAgeFallbackLabel(t *testing.T) {
	fixed := time.Date(2026, 12, 2, 1, 0, 0, 0, time.UTC)
	nowFn = func() time.Time { return fixed }
	defer func() { nowFn = time.Now }()
	p := goodPool()
	st := TokenStats{Found: true, HasH6: true, H6: 0, OldestMs: fixed.Add(-5 * time.Hour).UnixMilli()}
	v := EvaluateWith(p, DefaultConfig(), &Ext{Stats: map[string]TokenStats{p.BaseMint: st}})
	if !strings.Contains(strings.Join(v.Flags, ";"), "token baru (pasangan tertua) (5 jam)") {
		t.Errorf("tanpa pasangan pool, umur token (pasangan tertua) harus dipakai: %v", v.Flags)
	}
	// tanpa data eksternal: tidak ada penanda umur, dan umur tak diketahui
	if v2 := Evaluate(goodPool(), DefaultConfig()); v2.PoolAgeH != -1 || len(v2.Flags) != 0 {
		t.Errorf("tanpa data eksternal umur harus -1 dan tanpa penanda: %+v", v2)
	}
}
