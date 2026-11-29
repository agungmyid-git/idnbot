// Package report menyusun laporan mingguan ke Telegram dari data yang sudah
// tercatat — tanpa memanggil model AI (gratis, Rp0).
package report

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/store"
)

// Build menyusun laporan untuk 7 hari yang berakhir pada end.
func Build(st *store.Store, end time.Time, loc *time.Location) string {
	end = end.In(loc)
	start := end.AddDate(0, 0, -7)
	prevStart := start.AddDate(0, 0, -7)
	w := st.WeekStatsBetween(start, end)
	var b strings.Builder
	fmt.Fprintf(&b, "📊 Laporan mingguan IDNBot\n%s – %s\n", start.Format("2 Jan"), end.AddDate(0, 0, -1).Format("2 Jan 2006"))

	// Biaya: minggu ini vs minggu lalu, model termahal.
	cur, _ := st.Usage(start, end.AddDate(0, 0, -1), "model")
	prev, _ := st.Usage(prevStart, start.AddDate(0, 0, -1), "model")
	if cur != nil {
		line := fmt.Sprintf("\n💰 Biaya: Rp%s (%d permintaan, %s token)", rupiah(cur.Totals.CostIDR), cur.Totals.Requests,
			thousands(cur.Totals.InputTokens+cur.Totals.OutputTokens))
		if prev != nil && prev.Totals.CostIDR > 0 {
			diff := cur.Totals.CostIDR - prev.Totals.CostIDR
			pct := diff * 100 / prev.Totals.CostIDR
			sign := "+"
			if diff < 0 {
				sign = ""
			}
			line += fmt.Sprintf(" · %s%d%% dari minggu lalu", sign, pct)
		}
		b.WriteString(line + "\n")
		n := 0
		for _, r := range cur.Rows {
			if n == 3 || r.CostIDR == 0 && r.Requests == 0 {
				break
			}
			fmt.Fprintf(&b, "   • %s: Rp%s\n", r.Key, rupiah(r.CostIDR))
			n++
		}
	}
	fmt.Fprintf(&b, "\n✅ Tugas selesai: %d", w.TasksDone)
	if w.TasksFailed > 0 {
		fmt.Fprintf(&b, " · gagal: %d", w.TasksFailed)
	}
	b.WriteString("\n")
	var extra []string
	if w.MissionsDone > 0 {
		extra = append(extra, fmt.Sprintf("🎯 Misi selesai: %d", w.MissionsDone))
	}
	if w.ScheduleRuns > 0 {
		extra = append(extra, fmt.Sprintf("⏰ Jadwal berjalan: %d×", w.ScheduleRuns))
	}
	if w.WebhookCalls > 0 {
		extra = append(extra, fmt.Sprintf("🔔 Panggilan webhook: %d", w.WebhookCalls))
	}
	if w.NewMemories+w.NewPeople > 0 {
		extra = append(extra, fmt.Sprintf("🗂️ Memori baru: %d · profil orang baru: %d", w.NewMemories, w.NewPeople))
	}
	for _, e := range extra {
		b.WriteString(e + "\n")
	}
	if gu := st.GuestUsageBetween(start, end); len(gu) > 0 {
		var parts []string
		for i, g := range gu {
			if i == 3 {
				parts = append(parts, fmt.Sprintf("+%d lainnya", len(gu)-3))
				break
			}
			parts = append(parts, fmt.Sprintf("%s: %d tugas, Rp%s", strings.TrimPrefix(g.User, "tg:"), g.Tasks, rupiah(g.CostIDR)))
		}
		b.WriteString("👥 Pengguna lain: " + strings.Join(parts, " · ") + "\n")
	}
	if w.Pending > 0 {
		fmt.Fprintf(&b, "\n⏸️ %d persetujuan masih menunggu keputusanmu di dashboard.\n", w.Pending)
	}
	return strings.TrimRight(b.String(), "\n")
}

// Start mengirim laporan setiap Senin pada jam lokal hour:minute.
func Start(ctx context.Context, st *store.Store, loc *time.Location, hour, minute int, notify func(context.Context, string) error, log *slog.Logger) {
	go func() {
		for {
			now := time.Now().In(loc)
			next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, loc)
			for next.Weekday() != time.Monday || !next.After(now) {
				next = next.AddDate(0, 0, 1)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Until(next)):
			}
			today := time.Date(next.Year(), next.Month(), next.Day(), 0, 0, 0, 0, loc)
			if err := notify(ctx, Build(st, today, loc)); err != nil {
				log.Warn("gagal mengirim laporan mingguan", "error", err)
			}
		}
	}()
}

func rupiah(n int) string { return thousands(n) }

func thousands(n int) string {
	s := fmt.Sprint(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var out []string
	for len(s) > 3 {
		out = append([]string{s[len(s)-3:]}, out...)
		s = s[:len(s)-3]
	}
	out = append([]string{s}, out...)
	r := strings.Join(out, ".")
	if neg {
		r = "-" + r
	}
	return r
}
