package syralp

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Ringkasan harian dari riwayat pindai (keluaran syra_lp_scan yang sudah
// tercatat tiap jam). Dihitung di kode dari teks laporan yang formatnya kita
// kendalikan sendiri (lihat Report), bukan ditebak oleh model.

// Run adalah satu pemanggilan syra_lp_scan yang tercatat.
type Run struct {
	At     time.Time
	Output string
	Failed bool
}

// minScansForTrend: di bawah jumlah ini ringkasan tidak boleh dipakai untuk
// menyimpulkan tren (dua hari pertama jadwal tiap jam = 24 pindai).
const minScansForTrend = 24

// minSpanForTrend: selain jumlah pindai, rentang waktu data juga harus cukup
// (pindai tiap 30 menit membuat 24 pindai hanya ±12 jam).
const minSpanForTrend = 24 * time.Hour

var summaryRe = regexp.MustCompile(`(\d+) kolam unik, (\d+) lolos filter`)

// reasonCategories memetakan potongan teks alasan ke label ringkas. Urutan
// penting: yang lebih spesifik lebih dulu.
var reasonCategories = []struct{ contains, label string }{
	{"gerbang Syra", "fee24j/TVL < 1% (gerbang Syra)"},
	{"tiruan ticker", "tiruan ticker saham"},
	{"saham tokenisasi", "saham tokenisasi"},
	{"bukan pasangan", "bukan pasangan token/SOL"},
	{"binStep", "binStep terlalu kecil"},
	{"rentang", "rentang -18,8% tidak praktis"},
	{"TVL $", "TVL terlalu kecil"},
	{"SOL turun", "SOL turun >10%/24 jam (gerbang SOL)"},
	{"kapitalisasi", "kapitalisasi terlalu kecil"},
	{"turun 1 jam", "turun 1 jam"},
	{"lonjakan", "lonjakan 1 jam"},
	{"APR efektif", "APR efektif 1 jam rendah"},
	{"transaksi", "transaksi sedikit"},
	{"volume $", "volume rendah"},
	{"beli/jual", "beli/jual timpang"},
}

func categorize(reason string) string {
	for _, c := range reasonCategories {
		if strings.Contains(reason, c.contains) {
			return c.label
		}
	}
	return "lainnya"
}

type parsed struct {
	pools, passed int
	ok            bool
	flaggedCands  int               // kemunculan kandidat yang berpenanda ⚠
	candFlags     map[string]string // nama → teks penanda terakhir
	baseCands     int               // kandidat profil dasar
	wideCands     int               // kandidat yang hanya ditemukan pencarian luas
	candidates    []string          // baris kandidat penuh
	rejectedCats  map[string]int    // kategori → jumlah kolam
	candNames     map[string]string // nama → baris
}

func parseReport(out string) parsed {
	p := parsed{rejectedCats: map[string]int{}, candNames: map[string]string{}, candFlags: map[string]string{}}
	lastCand := ""
	if m := summaryRe.FindStringSubmatch(out); m != nil {
		fmt.Sscan(m[1], &p.pools)
		fmt.Sscan(m[2], &p.passed)
		p.ok = true
	}
	section := ""
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "KANDIDAT"):
			section = "cand"
			continue
		case strings.HasPrefix(line, "DITOLAK"):
			section = "rej"
			continue
		case line == "":
			section = ""
			continue
		}
		if section == "cand" && strings.HasPrefix(line, "⚠") && lastCand != "" {
			p.flaggedCands++
			p.candFlags[lastCand] = strings.TrimSpace(strings.TrimPrefix(line, "⚠"))
			continue
		}
		if !strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "- …") {
			continue
		}
		body := strings.TrimPrefix(line, "- ")
		name, rest, found := strings.Cut(body, ": ")
		if !found {
			continue
		}
		switch section {
		case "cand":
			p.candidates = append(p.candidates, name)
			p.candNames[name] = rest
			lastCand = name
			if strings.HasSuffix(name, " (luas)") {
				p.wideCands++
			} else {
				p.baseCands++
			}
		case "rej":
			if strings.HasSuffix(name, " (luas)") {
				continue // kategori penolakan hanya dari profil dasar (tetap bisa dibandingkan)
			}
			seen := map[string]bool{}
			for _, r := range strings.Split(rest, "; ") {
				seen[categorize(r)] = true
			}
			for cat := range seen {
				p.rejectedCats[cat]++
			}
		}
	}
	return p
}

// Summarize menyusun laporan harian dari riwayat pindai. hours adalah
// panjang jendela (jam), dipakai untuk menunjukkan berapa pindai yang
// seharusnya ada.
func Summarize(runs []Run, loc *time.Location, now time.Time, hours int) string {
	if loc == nil {
		loc = time.UTC
	}
	now = now.In(loc)
	var b strings.Builder
	fmt.Fprintf(&b, "Laporan harian Syra LP (MODE BAYANGAN, tidak ada posisi dibuka) — %d jam terakhir sampai %s.\n", hours, now.Format("02/01 15:04 MST"))
	if len(runs) == 0 {
		b.WriteString("Tidak ada pindai tercatat dalam periode ini. Jadwal tiap jam mungkin tidak berjalan; periksa dashboard → Jadwal.\n")
		return b.String()
	}

	ok, failed := 0, 0
	var errs []string
	scansWithCand, scansWithWide, totalPools := 0, 0, 0
	candAppearances, flaggedAppearances := 0, 0
	candFlagText := map[string]string{}
	candCount := map[string]int{}
	candLast := map[string]string{}
	cats := map[string]int{}
	for _, r := range runs {
		if r.Failed || strings.HasPrefix(strings.TrimSpace(r.Output), "error:") {
			failed++
			e := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(r.Output), "error:"))
			if len(e) > 140 {
				e = e[:140] + "…"
			}
			dup := false
			for _, x := range errs {
				if x == e {
					dup = true
				}
			}
			if !dup && len(errs) < 3 {
				errs = append(errs, e)
			}
			continue
		}
		p := parseReport(r.Output)
		if !p.ok {
			failed++
			if len(errs) < 3 {
				errs = append(errs, "keluaran pindai tidak dikenali")
			}
			continue
		}
		ok++
		totalPools += p.pools
		if p.baseCands > 0 || (p.passed > 0 && p.wideCands == 0) {
			scansWithCand++
		}
		if p.wideCands > 0 {
			scansWithWide++
		}
		candAppearances += len(p.candidates)
		flaggedAppearances += p.flaggedCands
		for n, f := range p.candFlags {
			candFlagText[n] = f
		}
		for _, n := range p.candidates {
			candCount[n]++
			candLast[n] = p.candNames[n]
		}
		for c, n := range p.rejectedCats {
			cats[c] += n
		}
	}

	first, last := runs[0].At.In(loc), runs[len(runs)-1].At.In(loc)
	span := last.Sub(first)
	fmt.Fprintf(&b, "Pindai tercatat: %d dalam %d jam terakhir (berhasil %d, galat %d); pertama %s, terakhir %s; rentang data %.1f jam.\n",
		len(runs), hours, ok, failed, first.Format("02/01 15:04"), last.Format("02/01 15:04"), span.Hours())
	if ok > 0 {
		fmt.Fprintf(&b, "Rata-rata kolam unik per pindai: %.1f.\n", float64(totalPools)/float64(ok))
		fmt.Fprintf(&b, "Pindai dengan kandidat lolos filter: %d dari %d (profil dasar).\n", scansWithCand, ok)
		if scansWithWide > 0 {
			fmt.Fprintf(&b, "Tambahan dari pencarian luas (kolam di luar 10 teratas): ada kandidat di %d pindai.\n", scansWithWide)
		}
	}
	if candAppearances > 0 {
		fmt.Fprintf(&b, "Kemunculan kandidat: %d (bersih %d, berflag ⚠ %d).\n", candAppearances, candAppearances-flaggedAppearances, flaggedAppearances)
	}
	if len(candCount) > 0 {
		type kv struct {
			k string
			v int
		}
		var l []kv
		for k, v := range candCount {
			l = append(l, kv{k, v})
		}
		sort.Slice(l, func(i, j int) bool {
			if l[i].v != l[j].v {
				return l[i].v > l[j].v
			}
			return l[i].k < l[j].k
		})
		b.WriteString("Kolam yang pernah lolos (jumlah pindai):\n")
		for i, e := range l {
			if i >= 5 {
				break
			}
			fmt.Fprintf(&b, "- %s: %d× (terakhir: %s)\n", e.k, e.v, candLast[e.k])
			if f := candFlagText[e.k]; f != "" {
				fmt.Fprintf(&b, "  ⚠ %s\n", f)
			}
		}
	} else if ok > 0 {
		b.WriteString("Tidak ada kolam yang lolos filter pada periode ini (diam di SOL).\n")
	}
	if len(cats) > 0 {
		type kv struct {
			k string
			v int
		}
		var l []kv
		for k, v := range cats {
			l = append(l, kv{k, v})
		}
		sort.Slice(l, func(i, j int) bool {
			if l[i].v != l[j].v {
				return l[i].v > l[j].v
			}
			return l[i].k < l[j].k
		})
		b.WriteString("Alasan penolakan terbanyak (jumlah kolam × pindai; angka dalam kurung = rata-rata per pindai, gunakan ini untuk membandingkan periode):\n")
		for i, e := range l {
			if i >= 5 {
				break
			}
			fmt.Fprintf(&b, "- %s: %d (%.1f per pindai)\n", e.k, e.v, float64(e.v)/float64(ok))
		}
	}
	for _, e := range errs {
		fmt.Fprintf(&b, "Galat: %s\n", e)
	}
	if ok < minScansForTrend || span < minSpanForTrend {
		fmt.Fprintf(&b, "Peringatan: data baru %d pindai berhasil dalam rentang %.1f jam; terlalu sedikit untuk menyimpulkan tren atau perubahan kondisi pasar (perlu minimal %d pindai DAN %d jam). Jangan menafsirkan selisih antar periode.\n", ok, span.Hours(), minScansForTrend, int(minSpanForTrend.Hours()))
	}
	b.WriteString("Catatan: pasca-dump/dekat puncak, wash trading, dan jeda setelah stop-loss tidak diperiksa.\n")
	return b.String()
}
