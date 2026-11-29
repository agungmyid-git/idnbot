package agent

import (
	"context"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tee"
)

// Pengaturan riwayat percakapan yang dikirim ke model.
const (
	historyWindow   = 10   // pesan terakhir yang dikirim utuh
	historyMaxChars = 1500 // pesan riwayat yang lebih panjang dipotong
	summaryMinNew   = 8    // ringkas ulang bila ada ≥ 8 pesan lama baru
	summaryMaxChars = 2000
	summaryTier     = 1 // model murah
)

var summarizing sync.Map // sesi yang sedang diringkas

// trimHistory memotong pesan riwayat yang sangat panjang (awal + akhir tetap
// ada) agar tidak boros token; pesan pengguna yang sedang dijawab tidak dipotong.
func trimHistory(s string) string {
	if utf8.RuneCountInString(s) <= historyMaxChars {
		return s
	}
	r := []rune(s)
	return string(r[:1100]) + "\n…[dipotong — pesan asli lebih panjang]…\n" + string(r[len(r)-250:])
}

// summaryMessage membungkus ringkasan percakapan lama untuk model.
func summaryMessage(sum string) gateway.Message {
	return gateway.Message{Role: gateway.RoleSystem, Content: "Ringkasan percakapan sebelumnya di obrolan ini (pesan lama yang tidak ditampilkan utuh):\n" + sum}
}

// scheduleSummary memperbarui ringkasan sesi di latar setelah tugas selesai
// (balasan sudah tersimpan), tanpa memperlambat jawaban.
func (l *Loop) scheduleSummary(sessionID string) {
	if sessionID == "" || l.noSummary {
		return
	}
	time.AfterFunc(3*time.Second, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		l.summarize(ctx, sessionID)
	})
}

// summarize meringkas pesan yang sudah keluar dari jendela riwayat. Hanya
// berjalan bila ada cukup pesan lama baru; biaya tercatat dan tunduk plafon.
func (l *Loop) summarize(ctx context.Context, sessionID string) bool {
	if _, busy := summarizing.LoadOrStore(sessionID, true); busy {
		return false
	}
	defer summarizing.Delete(sessionID)
	hist, err := l.store.Messages(sessionID)
	if err != nil || len(hist) <= historyWindow {
		return false
	}
	old := hist[:len(hist)-historyWindow]
	prev, upto := l.store.SessionSummary(sessionID)
	var fresh []store.Message
	for _, m := range old {
		if m.Seq > upto {
			fresh = append(fresh, m)
		}
	}
	if len(fresh) < summaryMinNew {
		return false
	}
	if _, err := tee.CheckMonthlyBudget(l.store, l.monthlyCap); err != nil {
		return false
	}
	names := l.agentNames()
	var b strings.Builder
	for _, m := range fresh {
		who := "Pengguna"
		if m.Role == "assistant" {
			who = "IDNBot"
			if a, ok := names[m.AgentID]; ok && m.AgentID != "" {
				who = a.Name
			}
		}
		c := []rune(m.Content)
		if len(c) > 800 {
			c = append(c[:800], []rune("…")...)
		}
		b.WriteString(who + ": " + string(c) + "\n")
	}
	conv := b.String()
	if r := []rune(conv); len(r) > 14000 {
		conv = "…" + string(r[len(r)-14000:])
	}
	prompt := "Perbarui ringkasan percakapan berikut agar asisten tetap ingat konteksnya. " +
		"Tulis dalam bahasa percakapannya, maksimal 12 poin singkat: fakta penting, keputusan, " +
		"permintaan yang belum selesai, nama/angka/tanggal yang disebut. Jangan menambah hal yang tidak ada. " +
		"Balas hanya dengan ringkasannya.\n\n"
	if prev != "" {
		prompt += "Ringkasan sebelumnya:\n" + prev + "\n\n"
	}
	prompt += "Pesan baru:\n" + conv
	comp, err := l.gateway.Complete(ctx, "summary:"+sessionID, summaryTier, gateway.Request{
		Messages: []gateway.Message{{Role: gateway.RoleUser, Content: prompt}},
	})
	if err != nil || strings.TrimSpace(comp.Reply) == "" {
		if l.log != nil {
			l.log.Warn("gagal meringkas percakapan", "session", sessionID, "error", err)
		}
		return false
	}
	sum := strings.TrimSpace(comp.Reply)
	if r := []rune(sum); len(r) > summaryMaxChars {
		sum = string(r[:summaryMaxChars]) + "…"
	}
	if err := l.store.SetSessionSummary(sessionID, sum, fresh[len(fresh)-1].Seq); err != nil {
		return false
	}
	if l.log != nil {
		l.log.Info("percakapan diringkas", "session", sessionID, "pesan", len(fresh))
	}
	return true
}
