package syralp

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Pelacak kandidat (mode bayangan): tiap kandidat baru dicatat dengan harga
// masuknya, lalu diikuti +1/+6/+24 jam. Yang diukur adalah PERUBAHAN HARGA
// token dalam SOL — bukan untung-rugi LP. Fee yang terkumpul dan impermanent
// loss tidak dihitung, jadi angka ini hanya cara kasar membandingkan
// kandidat bersih dan berpenanda ⚠ sampai ada posisi mikro sungguhan.

var trackHorizons = []int{60, 360, 1440} // menit

const (
	trackLateness = 90 * time.Minute // foto yang lebih terlambat dari ini dilewati
	trackDedupe   = 24 * time.Hour   // pool yang sama tidak dilacak ganda
	trackRetain   = 60 * 24 * time.Hour
)

// NewCandidate adalah kandidat baru untuk dilacak.
type NewCandidate struct {
	PoolAddress string
	PoolName    string
	BaseMint    string
	Profile     string
	Flags       string
	EntryPrice  float64
	EntryLiquid float64
	Bins        int
}

// DueSnap adalah foto lanjutan yang sudah waktunya diambil.
type DueSnap struct {
	ID          int64
	PoolAddress string
	BaseMint    string
	HorizonMin  int
}

// TrackSnap adalah satu foto lanjutan.
type TrackSnap struct {
	HorizonMin int
	Price      float64
	Liquid     float64
}

// TrackRow adalah kandidat beserta fotonya.
type TrackRow struct {
	ID         int64
	PoolName   string
	Profile    string
	Flagged    bool
	FirstSeen  time.Time
	EntryPrice float64
	Bins       int
	Snaps      []TrackSnap
}

// track mencatat kandidat baru dan mengambil foto yang jatuh tempo. Semua
// galat hanya dicatat; pelacakan tidak boleh mengganggu pindai.
func (w *Worker) track(ctx context.Context, now time.Time, vs []Verdict) {
	if w.TrackNew == nil {
		return
	}
	for _, v := range vs {
		if !v.Pass || v.PriceNative <= 0 {
			continue // tanpa harga masuk tidak bisa dilacak
		}
		if w.TrackSeen != nil {
			seen, err := w.TrackSeen(v.Pool.PoolAddress, now.Add(-trackDedupe))
			if err != nil {
				w.log().Warn("pelacak: gagal memeriksa kandidat", "error", err)
				continue
			}
			if seen {
				continue
			}
		}
		if err := w.TrackNew(NewCandidate{
			PoolAddress: v.Pool.PoolAddress, PoolName: v.Pool.PoolName, BaseMint: v.Pool.BaseMint,
			Profile: v.Profile, Flags: strings.Join(v.Flags, "; "),
			EntryPrice: v.PriceNative, EntryLiquid: v.LiquidUsd, Bins: v.Bins,
		}); err != nil {
			w.log().Warn("pelacak: gagal mencatat kandidat", "error", err)
		}
	}
	if w.TrackDue == nil || w.TrackSnap == nil || w.Quotes == nil {
		return
	}
	due, err := w.TrackDue(now, trackHorizons, trackLateness)
	if err != nil {
		w.log().Warn("pelacak: gagal membaca foto jatuh tempo", "error", err)
		return
	}
	if len(due) == 0 {
		return
	}
	seen := map[string]bool{}
	var pools []string
	for _, d := range due {
		if d.PoolAddress != "" && !seen[d.PoolAddress] {
			seen[d.PoolAddress] = true
			pools = append(pools, d.PoolAddress)
		}
	}
	quotes, err := w.Quotes(ctx, pools)
	if err != nil {
		w.log().Warn("pelacak: gagal mengambil harga", "error", err)
		return
	}
	for _, d := range due {
		q, ok := quotes[d.PoolAddress]
		if !ok || q.PriceNative <= 0 {
			continue // dicoba lagi di pindai berikutnya selama belum terlambat
		}
		if err := w.TrackSnap(d.ID, d.HorizonMin, q.PriceNative, q.LiquidUsd); err != nil {
			w.log().Warn("pelacak: gagal menyimpan foto", "error", err)
		}
	}
}

// outcome mengelompokkan perubahan harga (persen) terhadap rentang LP sisi
// bawah (SOL saja, 0 bin di atas harga aktif).
func outcome(changePct, rangeDownPct float64) string {
	switch {
	case changePct > 0:
		return "naik"
	case changePct >= -rangeDownPct:
		return "dalam"
	default:
		return "lewat"
	}
}

// SummarizeTracker menyusun ringkasan hasil hipotetis pelacak.
func SummarizeTracker(rows []TrackRow, rangeDownPct float64) string {
	var b strings.Builder
	if len(rows) == 0 {
		return "Pelacak kandidat: belum ada kandidat yang dilacak.\n"
	}
	flagged := 0
	for _, r := range rows {
		if r.Flagged {
			flagged++
		}
	}
	b.WriteString("Pelacak kandidat (HIPOTETIS: perubahan harga token dalam SOL sejak kandidat pertama terlihat; BUKAN untung-rugi LP, fee dan impermanent loss tidak dihitung):\n")
	fmt.Fprintf(&b, "Dilacak: %d kandidat (bersih %d, berflag ⚠ %d).\n", len(rows), len(rows)-flagged, flagged)

	type agg struct {
		n, up, in, beyond int
		sumClean, sumFlag float64
		nClean, nFlag     int
	}
	byH := map[int]*agg{}
	total := 0
	for _, r := range rows {
		if r.EntryPrice <= 0 {
			continue
		}
		for _, s := range r.Snaps {
			if s.Price <= 0 {
				continue
			}
			a := byH[s.HorizonMin]
			if a == nil {
				a = &agg{}
				byH[s.HorizonMin] = a
			}
			ch := (s.Price/r.EntryPrice - 1) * 100
			a.n++
			total++
			switch outcome(ch, rangeDownPct) {
			case "naik":
				a.up++
			case "dalam":
				a.in++
			default:
				a.beyond++
			}
			if r.Flagged {
				a.sumFlag += ch
				a.nFlag++
			} else {
				a.sumClean += ch
				a.nClean++
			}
		}
	}
	avg := func(sum float64, n int) string {
		if n == 0 {
			return "belum ada"
		}
		return fmt.Sprintf("%+.1f%% (n=%d)", sum/float64(n), n)
	}
	for _, h := range trackHorizons {
		a := byH[h]
		if a == nil {
			continue
		}
		label := fmt.Sprintf("+%d jam", h/60)
		fmt.Fprintf(&b, "%s (n=%d): naik %d (keluar range atas), turun dalam range %d, turun melewati range -%.1f%% %d; rata-rata perubahan: bersih %s, berflag %s.\n",
			label, a.n, a.up, a.in, rangeDownPct, a.beyond, avg(a.sumClean, a.nClean), avg(a.sumFlag, a.nFlag))
	}
	if total == 0 {
		b.WriteString("Belum ada hasil lanjutan (foto +1 jam muncul 1 jam setelah kandidat pertama terlihat).\n")
	} else if total < 10 {
		fmt.Fprintf(&b, "Peringatan: baru %d hasil lanjutan; sampel sangat kecil, jangan disimpulkan.\n", total)
	}
	return b.String()
}
