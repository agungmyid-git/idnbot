package syralp

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeEnv struct {
	now     time.Time
	verdict []Verdict
	err     error
	sent    []string
	records []ScanRecord
	pruned  int
}

func (f *fakeEnv) worker() *Worker {
	w := &Worker{
		Now:    func() time.Time { return f.now },
		Notify: func(_ context.Context, text string) error { f.sent = append(f.sent, text); return nil },
		Record: func(r ScanRecord) error { f.records = append(f.records, r); return nil },
		Prune:  func(time.Time) error { f.pruned++; return nil },
	}
	w.scan = func(context.Context) ([]Verdict, []string, error) { return f.verdict, nil, f.err }
	return w
}

func cand(addr, profile string) Verdict {
	p := goodPool()
	p.PoolAddress, p.PoolName = addr, "C"+addr[:2]
	v := Evaluate(p, DefaultConfig())
	v.Profile = profile
	return v
}

func rejected() Verdict {
	return Evaluate(wideBad("R-SOL", "R111111111111111111111111111111111111111"), DefaultConfig())
}

func TestWorkerSilentWhenNoCandidates(t *testing.T) {
	f := &fakeEnv{now: testNow(), verdict: []Verdict{rejected()}}
	w := f.worker()
	w.RunOnce(context.Background())
	if len(f.sent) != 0 {
		t.Errorf("tanpa kandidat tidak boleh mengirim pesan: %v", f.sent)
	}
	if len(f.records) != 1 || !f.records[0].OK || f.records[0].Pools != 1 || f.records[0].PassedBase != 0 {
		t.Errorf("pindai harus tetap tercatat: %+v", f.records)
	}
}

func TestWorkerNotifyDedupAndCooldown(t *testing.T) {
	f := &fakeEnv{now: testNow(), verdict: []Verdict{cand("AA111", "dasar"), rejected()}}
	w := f.worker()
	w.RunOnce(context.Background())
	if len(f.sent) != 1 || !strings.Contains(f.sent[0], "ada kandidat") || !strings.Contains(f.sent[0], "tidak ada posisi dibuka") && !strings.Contains(f.sent[0], "Tidak ada posisi dibuka") {
		t.Fatalf("kandidat baru harus diberitahukan sekali: %v", f.sent)
	}
	// kandidat sama 30 menit kemudian: tidak diulang
	f.now = f.now.Add(30 * time.Minute)
	w.RunOnce(context.Background())
	if len(f.sent) != 1 {
		t.Errorf("kandidat yang sama tidak boleh diulang: %d pesan", len(f.sent))
	}
	// kandidat berbeda dalam 1 jam sejak pesan terakhir: ditahan
	f.verdict = []Verdict{cand("BB222", "luas")}
	w.RunOnce(context.Background())
	if len(f.sent) != 1 {
		t.Errorf("kandidat berbeda < 1 jam harus ditahan: %d pesan", len(f.sent))
	}
	// lewat 1 jam: kandidat berbeda diberitahukan
	f.now = f.now.Add(45 * time.Minute)
	w.RunOnce(context.Background())
	if len(f.sent) != 2 {
		t.Errorf("kandidat berbeda setelah 1 jam harus diberitahukan: %d pesan", len(f.sent))
	}
	// kandidat sama tetap ada: diulang setelah 6 jam
	f.now = f.now.Add(6 * time.Hour)
	w.RunOnce(context.Background())
	if len(f.sent) != 3 {
		t.Errorf("kandidat yang sama diulang setelah 6 jam: %d pesan", len(f.sent))
	}
	// pencatatan memuat jumlah profil
	last := f.records[len(f.records)-1]
	if last.PassedWide != 1 || last.PassedBase != 0 {
		t.Errorf("jumlah lolos per profil salah: %+v", last)
	}
}

func TestWorkerCandidateReappearsAfterGapNotifiesAgain(t *testing.T) {
	f := &fakeEnv{now: testNow(), verdict: []Verdict{cand("AA111", "dasar")}}
	w := f.worker()
	w.RunOnce(context.Background())
	f.now = f.now.Add(70 * time.Minute)
	f.verdict = []Verdict{rejected()}
	w.RunOnce(context.Background()) // menghilang
	f.now = f.now.Add(30 * time.Minute)
	f.verdict = []Verdict{cand("AA111", "dasar")}
	w.RunOnce(context.Background()) // muncul lagi, > 1 jam sejak pesan terakhir
	if len(f.sent) != 2 {
		t.Errorf("kandidat yang muncul kembali harus diberitahukan lagi: %d pesan", len(f.sent))
	}
}

func TestWorkerFailureStreak(t *testing.T) {
	f := &fakeEnv{now: testNow(), err: errors.New("Syra LP membalas HTTP 500")}
	w := f.worker()
	for i := 0; i < 2; i++ {
		w.RunOnce(context.Background())
		f.now = f.now.Add(30 * time.Minute)
	}
	if len(f.sent) != 0 {
		t.Fatalf("2 galat belum boleh memberi tahu: %v", f.sent)
	}
	w.RunOnce(context.Background()) // galat ke-3
	if len(f.sent) != 1 || !strings.Contains(f.sent[0], "3 kali berturut-turut") {
		t.Fatalf("galat ke-3 harus memberi tahu: %v", f.sent)
	}
	f.now = f.now.Add(30 * time.Minute)
	w.RunOnce(context.Background())
	if len(f.sent) != 1 {
		t.Errorf("galat lanjutan < 6 jam tidak boleh mengulang: %d pesan", len(f.sent))
	}
	for _, r := range f.records {
		if r.OK || !strings.HasPrefix(r.Report, "error:") {
			t.Errorf("pindai gagal harus tercatat sebagai error: %+v", r)
		}
	}
	// pulih: hitungan berturut-turut direset
	f.err, f.verdict = nil, []Verdict{rejected()}
	w.RunOnce(context.Background())
	if w.failStreak != 0 {
		t.Errorf("failStreak harus direset setelah berhasil: %d", w.failStreak)
	}
}

func TestWorkerPrunesOncePerDay(t *testing.T) {
	f := &fakeEnv{now: testNow(), verdict: []Verdict{rejected()}}
	w := f.worker()
	w.RunOnce(context.Background())
	f.now = f.now.Add(30 * time.Minute)
	w.RunOnce(context.Background())
	if f.pruned != 1 {
		t.Errorf("retensi harus jalan sekali per hari, dapat %d", f.pruned)
	}
	f.now = f.now.Add(25 * time.Hour)
	w.RunOnce(context.Background())
	if f.pruned != 2 {
		t.Errorf("retensi harus jalan lagi setelah 24 jam, dapat %d", f.pruned)
	}
}
