package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tee"
)

// AgentDraft adalah usulan agent yang disusun dari satu kalimat; pemilik
// meninjau dan menyimpannya sendiri.
type AgentDraft struct {
	Name         string `json:"name"`
	Emoji        string `json:"emoji"`
	Role         string `json:"role"`
	Instructions string `json:"instructions"`
	MemoryMode   string `json:"memory_mode"`
}

// Galat penyusunan agent.
var (
	ErrDraftUnclear = errors.New("belum bisa menyusun agent dari keterangan itu — coba jelaskan tugasnya lebih spesifik")
	ErrDraftBudget  = errors.New("plafon bulanan sudah habis")
)

// DraftAgent menyusun usulan agent dari keterangan bebas, mis. "agent yang
// membantu menyusun jadwal piket dan mengingatkan tenggat".
func (l *Loop) DraftAgent(ctx context.Context, description, lang string) (AgentDraft, error) {
	description = strings.TrimSpace(description)
	if utf8.RuneCountInString(description) < 5 {
		return AgentDraft{}, errors.New("jelaskan agent yang diinginkan dalam satu kalimat")
	}
	if utf8.RuneCountInString(description) > 1000 {
		return AgentDraft{}, errors.New("keterangan terlalu panjang (maks 1000 karakter)")
	}
	if _, err := tee.CheckMonthlyBudget(l.store, l.monthlyCap); err != nil {
		return AgentDraft{}, fmt.Errorf("%w: %v", ErrDraftBudget, err)
	}
	language := "Bahasa Indonesia"
	if lang == "en" {
		language = "English"
	}
	var existing []string
	for _, a := range l.agentNames() {
		existing = append(existing, a.Name)
	}
	prompt := fmt.Sprintf(`Rancang satu "agent" (asisten AI dengan peran khusus) untuk aplikasi asisten pribadi berdasarkan keterangan pemilik di bawah.
Balas HANYA dengan JSON valid tanpa teks lain, berbentuk:
{"name": "...", "emoji": "...", "role": "...", "instructions": "...", "memory_mode": "shared|private|off"}
Aturan:
- name: 1–2 kata, mudah dipanggil dengan @nama, tidak sama dengan: %s
- emoji: satu emoji yang cocok
- role: satu kalimat singkat (maks 80 karakter) tentang tugasnya
- instructions: 4–8 poin cara kerja yang konkret (gaya bahasa, langkah, hal yang harus/tidak boleh), dipisah baris baru, maks 900 karakter
- memory_mode: "private" bila menyangkut hal sensitif/pribadi, "off" bila tugasnya netral & sekali jalan, selain itu "shared"
- tulis name, role, instructions dalam %s
Keterangan pemilik:
%s`, strings.Join(existing, ", "), language, description)
	comp, err := l.gateway.Complete(ctx, "agent-draft", 2, gateway.Request{
		Messages: []gateway.Message{{Role: gateway.RoleUser, Content: prompt}},
	})
	if err != nil {
		return AgentDraft{}, fmt.Errorf("model gagal menyusun agent: %w", err)
	}
	d, ok := parseDraft(comp.Reply)
	if !ok {
		return AgentDraft{}, ErrDraftUnclear
	}
	return d, nil
}

// parseDraft mengambil JSON usulan dari balasan model dan merapikannya.
func parseDraft(reply string) (AgentDraft, bool) {
	start, end := strings.Index(reply, "{"), strings.LastIndex(reply, "}")
	if start < 0 || end <= start {
		return AgentDraft{}, false
	}
	var d AgentDraft
	if err := json.Unmarshal([]byte(reply[start:end+1]), &d); err != nil {
		return AgentDraft{}, false
	}
	clip := func(s string, n int) string {
		s = strings.TrimSpace(s)
		if r := []rune(s); len(r) > n {
			s = string(r[:n])
		}
		return s
	}
	d.Name = clip(d.Name, 40)
	d.Emoji = clip(d.Emoji, 4)
	d.Role = clip(d.Role, 120)
	d.Instructions = clip(d.Instructions, 2000)
	switch d.MemoryMode {
	case store.MemoryShared, store.MemoryPrivate, store.MemoryOff:
	default:
		d.MemoryMode = store.MemoryShared
	}
	if d.Name == "" || d.Role == "" {
		return AgentDraft{}, false
	}
	return d, true
}

// Ask memanggil model sekali tanpa tool (mis. menyusun rencana atau laporan
// misi). Biaya dicatat atas costKey; plafon bulanan tetap diperiksa.
func (l *Loop) Ask(ctx context.Context, costKey string, tier int, system, prompt string) (string, error) {
	if _, err := tee.CheckMonthlyBudget(l.store, l.monthlyCap); err != nil {
		return "", err
	}
	var msgs []gateway.Message
	if system != "" {
		msgs = append(msgs, gateway.Message{Role: gateway.RoleSystem, Content: system})
	}
	msgs = append(msgs, gateway.Message{Role: gateway.RoleUser, Content: prompt})
	comp, err := l.gateway.Complete(ctx, costKey, tier, gateway.Request{Messages: msgs})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(comp.Reply), nil
}
