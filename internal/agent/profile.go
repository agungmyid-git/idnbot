package agent

import (
	"context"
	"fmt"
	"github.com/agungmyid-git/idnbot/internal/skills"
	"slices"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// memoryTools adalah tool yang ikut mati bila memori agent dimatikan.
var memoryTools = []string{"memory_save", "memory_search", "vault_search", "vault_read", "vault_write", "vault_append"}

// profileFor mengambil profil agent pengerja task. Agent tak dikenal (mis.
// sudah dihapus) → agent utama dengan pengaturan bawaan.
func (l *Loop) profileFor(taskID string) *store.Agent {
	id := l.store.TaskAgent(taskID)
	if a, err := l.store.GetAgent(id); err == nil {
		return a
	}
	if a, err := l.store.GetAgent(store.DefaultAgentID); err == nil {
		return a
	}
	return &store.Agent{ID: store.DefaultAgentID, Name: "IDNBot", MemoryMode: store.MemoryShared, Enabled: true}
}

// withAgentScope memasang lingkup memori agent pada context tool.
func withAgentScope(ctx context.Context, a *store.Agent) context.Context {
	read, write, off := a.MemoryScope()
	return memory.WithScope(ctx, memory.Scope{Read: read, Write: write, Off: off})
}

// allowsTool: daftar tool agent (kosong = semua) dan memori mati.
func agentAllowsTool(a *store.Agent, name string) bool {
	if a == nil {
		return true
	}
	if a.MemoryMode == store.MemoryOff && slices.Contains(memoryTools, name) {
		return false
	}
	return len(a.Tools) == 0 || slices.Contains(a.Tools, name) || name == skills.ReadToolName
}

func agentAllowsSkill(a *store.Agent) func(string) bool {
	if a == nil || len(a.Skills) == 0 {
		return nil
	}
	return func(name string) bool { return slices.Contains(a.Skills, name) }
}

// pinFor mengembalikan model yang dipatok agent ("penyedia/model"), atau nil.
func pinFor(a *store.Agent) *gateway.TierRoute {
	if a == nil || a.Model == "" {
		return nil
	}
	prov, model, ok := strings.Cut(a.Model, "/")
	if !ok || prov == "" || model == "" {
		return nil
	}
	return &gateway.TierRoute{Provider: prov, Model: model}
}

// checkAgentBudget menolak bila biaya agent bulan ini sudah mencapai
// plafonnya sendiri (plafon global tetap berlaku terpisah).
func (l *Loop) checkAgentBudget(a *store.Agent) error {
	if a == nil || a.MonthlyCapIDR <= 0 {
		return nil
	}
	spent, err := l.store.AgentCostSince(a.ID, store.MonthStart(time.Now()))
	if err != nil {
		return err
	}
	if spent >= a.MonthlyCapIDR {
		return fmt.Errorf("plafon bulanan agent %s tercapai (Rp%d dari Rp%d) — naikkan di menu Agent", a.Name, spent, a.MonthlyCapIDR)
	}
	return nil
}

// personaMessage menyusun instruksi persona agent (dan anggota grup).
func (l *Loop) personaMessage(a *store.Agent, sess store.SessionInfo, names map[string]store.Agent) string {
	var b strings.Builder
	custom := a.ID != store.DefaultAgentID || a.Role != "" && a.Role != "Asisten utama serba bisa" || a.Instructions != ""
	if custom {
		fmt.Fprintf(&b, "Dalam percakapan ini kamu adalah agent bernama %s", a.Name)
		if a.Role != "" {
			fmt.Fprintf(&b, ", dengan peran: %s", a.Role)
		}
		b.WriteString(". Tetap jawab dalam Bahasa Indonesia kecuali diminta lain.")
		if strings.TrimSpace(a.Instructions) != "" {
			b.WriteString("\nInstruksi khusus untukmu:\n" + strings.TrimSpace(a.Instructions))
		}
	}
	if sess.Kind == "group" && len(sess.Members) > 1 {
		var others []string
		for _, id := range sess.Members {
			if id == a.ID {
				continue
			}
			if o, ok := names[id]; ok {
				s := o.Name
				if o.Role != "" {
					s += " (" + o.Role + ")"
				}
				others = append(others, s)
			}
		}
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		fmt.Fprintf(&b, "Kamu berada di grup %q bersama pemilik dan agent lain: %s. Pesan agent lain ditandai [Nama]. "+
			"Jawab sesuai peranmu, ringkas, lengkapi — jangan mengulang — jawaban agent lain.", sess.Title, strings.Join(others, ", "))
		if sess.Lead == a.ID {
			var ids []string
			for _, id := range sess.Members {
				if id != a.ID {
					ids = append(ids, id)
				}
			}
			fmt.Fprintf(&b, "\nKamu PEMIMPIN grup ini: pesan pemilik tanpa @sebutan datang kepadamu saja. Jawab sendiri bila sederhana. "+
				"Bila butuh keahlian anggota, bagi kerjanya dengan tool delegate (anggota: %s), lalu gabungkan hasilnya menjadi satu jawaban "+
				"yang menyebut siapa mengerjakan apa.", strings.Join(ids, ", "))
		} else if lead, ok := names[sess.Lead]; ok && sess.Lead != "" {
			fmt.Fprintf(&b, "\nPemimpin grup ini: %s.", lead.Name)
		}
	}
	return b.String()
}

// agentNames memetakan ID agent ke profilnya (untuk label pesan grup).
func (l *Loop) agentNames() map[string]store.Agent {
	out := map[string]store.Agent{}
	if list, err := l.store.ListAgents(); err == nil {
		for _, a := range list {
			out[a.ID] = a
		}
	}
	return out
}

// historyMessages mengubah riwayat sesi menjadi pesan model dari sudut
// pandang agent me: balasan sendiri = assistant; pesan agent lain = user
// bertanda [Nama]. Pesan sesudah prompt (balasan agent lain di ronde yang
// sama, dalam grup) diletakkan setelah prompt. Peran berurutan yang sama
// digabung agar valid untuk semua penyedia.
func historyMessages(hist []store.Message, prompt, me string, names map[string]store.Agent) []gateway.Message {
	idx := -1
	for i := len(hist) - 1; i >= 0; i-- {
		if hist[i].Role == "user" && hist[i].Content == prompt {
			idx = i
			break
		}
	}
	before, after := hist, []store.Message(nil)
	if idx >= 0 {
		before, after = hist[:idx], hist[idx+1:]
	}
	if len(before) > historyWindow {
		before = before[len(before)-historyWindow:]
	}
	conv := func(m store.Message) gateway.Message {
		m.Content = trimHistory(m.Content)
		if m.Role != "assistant" {
			return gateway.Message{Role: gateway.RoleUser, Content: m.Content}
		}
		author := m.AgentID
		if author == "" {
			author = store.DefaultAgentID
		}
		if author == me {
			return gateway.Message{Role: gateway.RoleAssistant, Content: m.Content}
		}
		name := author
		if a, ok := names[author]; ok {
			name = a.Name
		}
		return gateway.Message{Role: gateway.RoleUser, Content: "[" + name + "] " + m.Content}
	}
	var out []gateway.Message
	for _, m := range before {
		out = append(out, conv(m))
	}
	out = append(out, gateway.Message{Role: gateway.RoleUser, Content: prompt})
	for _, m := range after {
		out = append(out, conv(m))
	}
	// Gabung peran berurutan yang sama.
	merged := out[:0:0]
	for _, m := range out {
		if n := len(merged); n > 0 && merged[n-1].Role == m.Role && m.Role == gateway.RoleUser {
			merged[n-1].Content += "\n\n" + m.Content
			continue
		}
		merged = append(merged, m)
	}
	return merged
}
