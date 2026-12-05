package syralp

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"
)

// Pekerja pindai tanpa LLM: menjalankan Scan berkala di kode, mencatat tiap
// pindai, dan hanya mengirim pesan bila ada kandidat baru atau galat
// berulang. Biaya run senyap = nol token. MODE BAYANGAN: tidak pernah
// membuka posisi.

const (
	minEvery        = 10 * time.Minute // batas bawah interval (hormati batas laju Syra)
	notifyCooldown  = 6 * time.Hour    // kandidat yang sama tidak diulang sebelum ini
	notifyMinGap    = time.Hour        // jarak minimum antar pesan kandidat berbeda (cegah spam)
	failNotifyAfter = 3                // galat berturut-turut sebelum memberi tahu
	scanTimeout     = 3 * time.Minute
	scanRetention   = 30 * 24 * time.Hour
)

// ScanRecord adalah satu pindai untuk disimpan.
type ScanRecord struct {
	OK         bool
	Pools      int
	PassedBase int
	PassedWide int
	Report     string
}

// Worker menjalankan pindai berkala. Notify, Record, dan Prune boleh nil.
type Worker struct {
	Every  time.Duration
	Notify func(ctx context.Context, text string) error
	Record func(ScanRecord) error
	Prune  func(before time.Time) error
	// Pelacak kandidat (opsional; semua nil = mati).
	TrackSeen  func(pool string, since time.Time) (bool, error)
	TrackNew   func(NewCandidate) error
	TrackDue   func(now time.Time, horizonsMin []int, lateness time.Duration) ([]DueSnap, error)
	TrackSnap  func(id int64, horizonMin int, price, liquid float64) error
	Quotes     func(ctx context.Context, poolAddrs []string) (map[string]PairInfo, error)
	PruneTrack func(before time.Time) error
	Log        *slog.Logger
	Now        func() time.Time

	scan func(ctx context.Context) ([]Verdict, []string, error)

	lastKey       string
	lastNotify    time.Time
	failStreak    int
	lastErrNotify time.Time
	lastPrune     time.Time
}

// NewWorker membuat pekerja yang memindai lewat client (dan dex, boleh nil).
func NewWorker(c *Client, dex *Dex, cfg Config, every time.Duration) *Worker {
	return &Worker{
		Every: every,
		Now:   time.Now,
		scan: func(ctx context.Context) ([]Verdict, []string, error) {
			return ScanWith(ctx, c, dex, cfg)
		},
	}
}

func (w *Worker) log() *slog.Logger {
	if w.Log != nil {
		return w.Log
	}
	return slog.Default()
}

// Run berjalan sampai ctx dibatalkan. Pindai pertama 30 detik setelah mulai.
func (w *Worker) Run(ctx context.Context) {
	every := w.Every
	if every < minEvery {
		every = minEvery
	}
	t := time.NewTimer(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			w.RunOnce(ctx)
			t.Reset(every)
		}
	}
}

func (w *Worker) send(ctx context.Context, text string) {
	if w.Notify == nil {
		return
	}
	if len(text) > 3500 {
		text = text[:3500] + "\n[dipotong]"
	}
	if err := w.Notify(ctx, text); err != nil {
		w.log().Warn("gagal mengirim laporan Syra LP", "error", err)
	}
}

// RunOnce menjalankan satu pindai lengkap dengan pencatatan dan keputusan notifikasi.
func (w *Worker) RunOnce(ctx context.Context) {
	now := w.Now()
	sctx, cancel := context.WithTimeout(ctx, scanTimeout)
	defer cancel()
	vs, notes, err := w.scan(sctx)
	if err != nil {
		w.failStreak++
		w.log().Warn("pindai Syra LP gagal", "error", err, "berturut", w.failStreak)
		if w.Record != nil {
			if rerr := w.Record(ScanRecord{OK: false, Report: "error: " + err.Error()}); rerr != nil {
				w.log().Warn("gagal mencatat pindai Syra LP", "error", rerr)
			}
		}
		if w.failStreak >= failNotifyAfter && now.Sub(w.lastErrNotify) >= notifyCooldown {
			w.lastErrNotify = now
			w.send(ctx, fmt.Sprintf("⚠️ Pindai Syra LP gagal %d kali berturut-turut: %v\nMode bayangan; tidak ada posisi dibuka.", w.failStreak, err))
		}
		return
	}
	w.failStreak = 0
	report := Report(vs, notes, 8)
	var addrs []string
	passBase, passWide := 0, 0
	for _, v := range vs {
		if !v.Pass {
			continue
		}
		addrs = append(addrs, v.Pool.PoolAddress)
		if v.Profile == "luas" {
			passWide++
		} else {
			passBase++
		}
	}
	if w.Record != nil {
		if rerr := w.Record(ScanRecord{OK: true, Pools: len(vs), PassedBase: passBase, PassedWide: passWide, Report: report}); rerr != nil {
			w.log().Warn("gagal mencatat pindai Syra LP", "error", rerr)
		}
	}

	if len(addrs) == 0 {
		w.lastKey = "" // kandidat yang muncul lagi nanti diberitahukan lagi
	} else {
		sort.Strings(addrs)
		key := strings.Join(addrs, ",")
		sinceLast := now.Sub(w.lastNotify)
		if (key != w.lastKey && sinceLast >= notifyMinGap) || sinceLast >= notifyCooldown {
			w.lastKey, w.lastNotify = key, now
			w.send(ctx, "🔎 Syra LP (mode bayangan) — ada kandidat lolos filter:\n\n"+report+
				"\nTidak ada posisi dibuka. LP bisa merugikan; tidak ada jaminan hasil.")
		}
	}

	w.track(ctx, now, vs)

	if now.Sub(w.lastPrune) >= 24*time.Hour {
		w.lastPrune = now
		if w.Prune != nil {
			if perr := w.Prune(now.Add(-scanRetention)); perr != nil {
				w.log().Warn("gagal membersihkan riwayat pindai Syra LP", "error", perr)
			}
		}
		if w.PruneTrack != nil {
			if perr := w.PruneTrack(now.Add(-trackRetain)); perr != nil {
				w.log().Warn("gagal membersihkan riwayat pelacak Syra LP", "error", perr)
			}
		}
	}
}
