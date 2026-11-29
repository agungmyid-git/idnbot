package agent

import (
	"encoding/json"
	"strings"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/skills"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// savedContext adalah konteks task yang dipersist saat task berhenti
// (menunggu approval) agar Resume dapat melanjutkan percakapan utuh.
type savedContext struct {
	// V adalah versi format (2 = percakapan terstruktur). Konteks lama
	// (sebelum M0) berupa teks datar tanpa versi.
	V        int               `json:"v"`
	Messages []gateway.Message `json:"messages"`
	// PendingCallID dan PendingTool menunjuk tool call yang menunggu
	// approval; hasilnya ditempelkan dengan ID ini saat Resume.
	PendingCallID string `json:"pending_call_id,omitempty"`
	PendingTool   string `json:"pending_tool,omitempty"`
	// Skill adalah nama skill aktif (dipilih ulang dari Set saat Resume).
	Skill string `json:"skill,omitempty"`
}

func encodeContext(c savedContext) string {
	c.V = 2
	data, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	return string(data)
}

// decodeContext membaca konteks task. Konteks lama (teks datar) diubah
// menjadi satu pesan user agar task lama tetap dapat dilanjutkan.
func decodeContext(raw, prompt string) savedContext {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "{") {
		var c savedContext
		if json.Unmarshal([]byte(raw), &c) == nil && c.V >= 2 && len(c.Messages) > 0 {
			return c
		}
	}
	if raw == "" {
		raw = prompt
	}
	return savedContext{Messages: []gateway.Message{{Role: gateway.RoleUser, Content: raw}}}
}

// buildMessages menyusun percakapan awal task: memori relevan (FR-013)
// sebagai pesan system, riwayat sesi (FR-012) sebagai pesan user/assistant,
// lalu prompt saat ini.
func (l *Loop) buildMessages(task *store.Task, skill *skills.Skill, prof *store.Agent) []gateway.Message {
	var msgs []gateway.Message
	names := l.agentNames()
	me := store.DefaultAgentID
	if prof != nil {
		me = prof.ID
		if p := l.personaMessage(prof, l.store.GetSessionInfo(task.SessionID), names); p != "" {
			msgs = append(msgs, gateway.Message{Role: gateway.RoleSystem, Content: p})
		}
	}
	if skill != nil {
		msgs = append(msgs, gateway.Message{Role: gateway.RoleSystem, Content: skill.Instructions()})
	}
	guest := l.store.TaskUser(task.ID)
	if guest != "" {
		// Tamu: tanpa memori/vault/profil orang milik pemilik.
		msgs = append(msgs, gateway.Message{Role: gateway.RoleSystem, Content: guestNote})
		if l.mem != nil {
			if mems, err := l.mem.SearchIn(task.Prompt, 5, []string{store.GuestMemoryOwner(guest)}); err == nil && len(mems) > 0 {
				msgs = append(msgs, gateway.Message{Role: gateway.RoleSystem, Content: memory.FormatContext(mems)})
			}
		}
	} else if l.mem != nil {
		var mems []store.Memory
		var err error
		if prof == nil {
			mems, err = l.mem.Search(task.Prompt, 5)
		} else if read, _, off := prof.MemoryScope(); !off {
			mems, err = l.mem.SearchIn(task.Prompt, 5, read)
		}
		// Profil orang yang disebut di pesan selalu ikut (mis. "jadwalkan
		// rapat dengan Rina" → siapa Rina).
		if err == nil && (prof == nil || prof.MemoryMode != store.MemoryOff) {
			seen := map[string]bool{}
			for _, m := range mems {
				seen[m.ID] = true
			}
			for _, p := range l.mem.PeopleIn(task.Prompt, 3) {
				if !seen[p.ID] {
					mems = append(mems, p)
				}
			}
		}
		if err == nil && len(mems) > 0 {
			msgs = append(msgs, gateway.Message{Role: gateway.RoleSystem, Content: memory.FormatContext(mems)})
		}
	}
	// Vault Obsidian: catatan relevan + tautannya (dibatasi ±3 catatan /
	// 2.500 karakter agar biaya tetap kecil). Ikut mati bila memori agent mati.
	if l.vault != nil && guest == "" && (prof == nil || prof.MemoryMode != store.MemoryOff) {
		if vc := l.vault.Context(task.Prompt, 3, 2500); vc != "" {
			msgs = append(msgs, gateway.Message{Role: gateway.RoleSystem, Content: vc})
		}
	}
	hist, err := l.store.Messages(task.SessionID)
	if err != nil {
		hist = nil
	}
	// Percakapan panjang: pesan lama diwakili ringkasannya (lihat summary.go).
	if len(hist) > historyWindow+1 {
		if sum, _ := l.store.SessionSummary(task.SessionID); sum != "" {
			msgs = append(msgs, summaryMessage(sum))
		}
	}
	msgs = append(msgs, historyMessages(hist, task.Prompt, me, names)...)
	return l.attachImages(msgs, task.Prompt)
}

// closeDanglingToolCalls memastikan setiap tool call pada pesan assistant
// dijawab pesan tool (syarat API OpenAI-compatible). Tool call yang tidak
// dijalankan — mis. karena tool sebelumnya dalam batch yang sama berhenti
// menunggu approval — diberi jawaban penjelas agar model dapat memanggil
// ulang bila masih perlu.
func closeDanglingToolCalls(msgs []gateway.Message) []gateway.Message {
	out := make([]gateway.Message, 0, len(msgs))
	for i := 0; i < len(msgs); i++ {
		m := msgs[i]
		out = append(out, m)
		if m.Role != gateway.RoleAssistant || len(m.ToolCalls) == 0 {
			continue
		}
		answered := map[string]bool{}
		for i+1 < len(msgs) && msgs[i+1].Role == gateway.RoleTool {
			i++
			answered[msgs[i].ToolCallID] = true
			out = append(out, msgs[i])
		}
		for _, tc := range m.ToolCalls {
			if !answered[tc.ID] {
				out = append(out, gateway.Message{
					Role: gateway.RoleTool, ToolCallID: tc.ID, Name: tc.Name,
					Content: "tidak dijalankan: eksekusi dihentikan sebelum tool ini (menunggu approval). Panggil ulang bila masih diperlukan.",
				})
			}
		}
	}
	return out
}
