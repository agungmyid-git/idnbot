package syralp

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/store"
)

type trackEnv struct {
	seen  map[string]bool
	added []NewCandidate
	due   []DueSnap
	snaps []struct {
		id         int64
		h          int
		price, liq float64
	}
	quotes     map[string]PairInfo
	quoteErr   error
	quoteCalls int
	quoted     []string
}

func (e *trackEnv) worker(now time.Time) *Worker {
	w := &Worker{Now: func() time.Time { return now }}
	e.seen = map[string]bool{}
	w.TrackSeen = func(pool string, _ time.Time) (bool, error) { return e.seen[pool], nil }
	w.TrackNew = func(c NewCandidate) error { e.added = append(e.added, c); e.seen[c.PoolAddress] = true; return nil }
	w.TrackDue = func(time.Time, []int, time.Duration) ([]DueSnap, error) { return e.due, nil }
	w.TrackSnap = func(id int64, h int, p, l float64) error {
		e.snaps = append(e.snaps, struct {
			id         int64
			h          int
			price, liq float64
		}{id, h, p, l})
		return nil
	}
	w.Quotes = func(_ context.Context, pools []string) (map[string]PairInfo, error) {
		e.quoteCalls++
		e.quoted = pools
		return e.quotes, e.quoteErr
	}
	return w
}

func pricedCand(addr string, price float64, flags ...string) Verdict {
	v := cand(addr, "dasar")
	v.PriceNative, v.LiquidUsd, v.Flags = price, 5000, flags
	return v
}

func TestTrackerRecordsNewCandidatesOnce(t *testing.T) {
	e := &trackEnv{}
	w := e.worker(testNow())
	unpriced := cand("CC333", "dasar") // tanpa harga masuk: tidak bisa dilacak
	vs := []Verdict{pricedCand("AA111", 0.5, "baru pump (h6 +40.0%)", "transaksi mikro"), unpriced, rejected()}
	w.track(context.Background(), testNow(), vs)
	if len(e.added) != 1 || e.added[0].PoolAddress != "AA111" || e.added[0].EntryPrice != 0.5 || e.added[0].Flags != "baru pump (h6 +40.0%); transaksi mikro" || e.added[0].Bins != 104 {
		t.Fatalf("hanya kandidat berharga yang dicatat: %+v", e.added)
	}
	w.track(context.Background(), testNow(), vs) // pindai berikutnya: pool sama tidak dicatat ganda
	if len(e.added) != 1 {
		t.Errorf("pool yang sama tidak boleh dilacak ganda: %d", len(e.added))
	}
}

func TestTrackerTakesDueSnapshots(t *testing.T) {
	e := &trackEnv{
		due: []DueSnap{
			{ID: 1, PoolAddress: "P1", BaseMint: "M1", HorizonMin: 60},
			{ID: 2, PoolAddress: "P2", BaseMint: "M2", HorizonMin: 60},
			{ID: 3, PoolAddress: "P1", BaseMint: "M1", HorizonMin: 360},
		},
		quotes: map[string]PairInfo{"P1": {PriceNative: 0.6, LiquidUsd: 900}}, // P2 tidak ditemukan
	}
	w := e.worker(testNow())
	w.track(context.Background(), testNow(), nil)
	if e.quoteCalls != 1 || len(e.quoted) != 2 {
		t.Errorf("harga harus diambil sekali untuk pool unik: panggilan=%d pool=%v", e.quoteCalls, e.quoted)
	}
	if len(e.snaps) != 2 || e.snaps[0].id != 1 || e.snaps[0].price != 0.6 || e.snaps[1].id != 3 || e.snaps[1].h != 360 {
		t.Errorf("foto yang tersimpan salah (P2 tanpa kuotasi harus dilewati): %+v", e.snaps)
	}
}

func TestTrackerQuoteFailureIsHarmless(t *testing.T) {
	e := &trackEnv{due: []DueSnap{{ID: 1, PoolAddress: "P1", BaseMint: "M1", HorizonMin: 60}}, quoteErr: errors.New("DexScreener membalas HTTP 503")}
	w := e.worker(testNow())
	w.track(context.Background(), testNow(), nil) // tidak boleh panik
	if len(e.snaps) != 0 {
		t.Errorf("tanpa harga tidak boleh ada foto: %+v", e.snaps)
	}
}

func TestSummarizeTrackerClassifiesOutcomes(t *testing.T) {
	rows := []TrackRow{
		{PoolName: "A", EntryPrice: 1, Snaps: []TrackSnap{{60, 1.05, 1}, {360, 0.90, 1}}},
		{PoolName: "B", Flagged: true, EntryPrice: 1, Snaps: []TrackSnap{{60, 0.70, 1}}},
	}
	out := SummarizeTracker(rows, 18.8)
	for _, want := range []string{
		"HIPOTETIS", "BUKAN untung-rugi LP",
		"Dilacak: 2 kandidat (bersih 1, berflag ⚠ 1)",
		"+1 jam (n=2): naik 1 (keluar range atas), turun dalam range 0, turun melewati range -18.8% 1; rata-rata perubahan: bersih +5.0% (n=1), berflag -30.0% (n=1)",
		"+6 jam (n=1): naik 0 (keluar range atas), turun dalam range 1",
		"Peringatan: baru 3 hasil lanjutan",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("ringkasan pelacak tanpa %q:\n%s", want, out)
		}
	}
	if got := SummarizeTracker(nil, 18.8); !strings.Contains(got, "belum ada kandidat yang dilacak") {
		t.Errorf("kosong: %q", got)
	}
	noSnaps := SummarizeTracker([]TrackRow{{PoolName: "A", EntryPrice: 1}}, 18.8)
	if !strings.Contains(noSnaps, "Belum ada hasil lanjutan") {
		t.Errorf("tanpa foto: %q", noSnaps)
	}
}

// Pekerja → database sungguhan → pelacak → ringkasan, dengan jam yang dimajukan.
func TestTrackerEndToEndWithStore(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	now := time.Now()
	pool := goodPool()
	v := Evaluate(pool, DefaultConfig())
	v.Profile = "dasar"
	v.PriceNative, v.LiquidUsd = 0.50, 8000
	v.Flags = []string{"baru pump (h6 +35.0%)"}

	w := &Worker{Now: func() time.Time { return now }}
	w.scan = func(context.Context) ([]Verdict, []string, error) { return []Verdict{v}, nil, nil }
	w.TrackSeen = st.SyraLPCandidateSeen
	w.TrackNew = func(c NewCandidate) error {
		_, err := st.AddSyraLPCandidate(store.SyraLPCandidate{PoolAddress: c.PoolAddress, PoolName: c.PoolName, BaseMint: c.BaseMint,
			Profile: c.Profile, Flags: c.Flags, EntryPrice: c.EntryPrice, EntryLiquid: c.EntryLiquid, Bins: c.Bins})
		return err
	}
	w.TrackDue = func(n time.Time, hs []int, late time.Duration) ([]DueSnap, error) {
		ds, err := st.DueSyraLPSnaps(n, hs, late)
		var out []DueSnap
		for _, d := range ds {
			out = append(out, DueSnap{ID: d.ID, PoolAddress: d.PoolAddress, BaseMint: d.BaseMint, HorizonMin: d.HorizonMin})
		}
		return out, err
	}
	w.TrackSnap = st.AddSyraLPSnap
	w.Quotes = func(context.Context, []string) (map[string]PairInfo, error) {
		return map[string]PairInfo{pool.PoolAddress: {PriceNative: 0.55, LiquidUsd: 8100}}, nil
	}

	w.RunOnce(context.Background()) // mencatat kandidat
	now = now.Add(65 * time.Minute)
	// memajukan first_seen karena database memakai jam sungguhan
	if _, err := st.DB.Exec(`UPDATE syra_lp_candidates SET first_seen = datetime('now', '-65 minutes')`); err != nil {
		t.Fatal(err)
	}
	w.RunOnce(context.Background()) // foto +1 jam

	rows, err := st.SyraLPTrackRows(time.Now().Add(-24 * time.Hour))
	if err != nil || len(rows) != 1 || len(rows[0].Snaps) != 1 {
		t.Fatalf("harus ada 1 kandidat dengan 1 foto: %+v %v", rows, err)
	}
	var tr []TrackRow
	for _, r := range rows {
		x := TrackRow{ID: r.ID, PoolName: r.PoolName, Profile: r.Profile, Flagged: r.Flags != "", FirstSeen: r.FirstSeen, EntryPrice: r.EntryPrice, Bins: r.Bins}
		for _, s := range r.Snaps {
			x.Snaps = append(x.Snaps, TrackSnap{HorizonMin: s.HorizonMin, Price: s.Price, Liquid: s.Liquid})
		}
		tr = append(tr, x)
	}
	out := SummarizeTracker(tr, 18.8)
	if !strings.Contains(out, "+1 jam (n=1): naik 1 (keluar range atas)") || !strings.Contains(out, "berflag +10.0% (n=1)") {
		t.Errorf("ringkasan ujung-ke-ujung salah:\n%s", out)
	}
}
