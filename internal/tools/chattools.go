package tools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// chatSearchTool mencari di semua obrolan lama pemilik (dashboard &
// Telegram), mis. "apa yang kita bahas minggu lalu soal X?". Risiko rendah:
// hanya membaca percakapan pemilik sendiri.
type chatSearchTool struct{ st *store.Store }

// RegisterChatTools mendaftarkan tool pencarian obrolan.
func RegisterChatTools(reg *Registry, st *store.Store) error {
	return reg.Register(chatSearchTool{st})
}

func (chatSearchTool) Name() string { return "chat_search" }
func (chatSearchTool) Description() string {
	return "Cari di semua percakapan lama dengan pemilik (dashboard & Telegram) — untuk mengingat hal yang pernah dibahas, " +
		"diputuskan, atau dikirim sebelumnya. Mengembalikan cuplikan beserta tanggal dan siapa yang menulis."
}
func (chatSearchTool) Risk() policy.Risk      { return policy.RiskLow }
func (chatSearchTool) Timeout() time.Duration { return 10 * time.Second }
func (chatSearchTool) MaxOutputBytes() int    { return 6000 }
func (chatSearchTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{"query": {"string", "Kata kunci yang dicari, mis. nama, topik, atau istilah"}}, "query")
}
func (t chatSearchTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	q, _ := args["query"].(string)
	if strings.TrimSpace(q) == "" {
		return "", fmt.Errorf("argumen 'query' wajib diisi")
	}
	hits, err := t.st.SearchMessages(q, 12)
	if err != nil {
		return "", err
	}
	if len(hits) == 0 {
		return "tidak ada percakapan lama yang cocok", nil
	}
	var b strings.Builder
	for _, h := range hits {
		who := "pemilik"
		if h.Role == "assistant" {
			who = "asisten"
			if h.AgentID != "" {
				who = "agent " + h.AgentID
			}
		}
		date := h.CreatedAt
		if len(date) >= 16 {
			date = date[:16]
		}
		snip := strings.NewReplacer("[[", "", "]]", "").Replace(h.Snippet)
		fmt.Fprintf(&b, "- %s UTC · %s (%s): %s\n", date, who, h.Channel, snip)
	}
	return b.String(), nil
}
