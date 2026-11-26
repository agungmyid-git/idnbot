package tools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/vault"
)

// Tool vault Obsidian: cari & baca (otomatis), tulis di folder IDNBot
// (otomatis), tambah ke catatan milik pemilik (butuh persetujuan).

type vaultSearchTool struct{ v *vault.Vault }
type vaultReadTool struct{ v *vault.Vault }
type vaultWriteTool struct{ v *vault.Vault }
type vaultAppendTool struct{ v *vault.Vault }

// RegisterVaultTools mendaftarkan vault_search, vault_read, vault_write, dan
// vault_append.
func RegisterVaultTools(reg *Registry, v *vault.Vault) error {
	for _, t := range []Tool{vaultSearchTool{v}, vaultReadTool{v}, vaultWriteTool{v}, vaultAppendTool{v}} {
		if err := reg.Register(t); err != nil {
			return err
		}
	}
	return nil
}

func (vaultSearchTool) Name() string { return "vault_search" }
func (vaultSearchTool) Description() string {
	return "Cari catatan di vault Obsidian pemilik (judul, alias, isi, tag). Mengembalikan judul, path, dan cuplikan."
}
func (vaultSearchTool) Risk() policy.Risk      { return policy.RiskLow }
func (vaultSearchTool) Timeout() time.Duration { return 15 * time.Second }
func (vaultSearchTool) MaxOutputBytes() int    { return 6000 }
func (vaultSearchTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{"query": {"string", "Kata kunci pencarian"}}, "query")
}
func (t vaultSearchTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	q, _ := args["query"].(string)
	if strings.TrimSpace(q) == "" {
		return "", fmt.Errorf("argumen 'query' wajib diisi")
	}
	hits, err := t.v.Search(q, 10)
	if err != nil {
		return "", err
	}
	if len(hits) == 0 {
		return "tidak ada catatan yang cocok", nil
	}
	var b strings.Builder
	for _, h := range hits {
		fmt.Fprintf(&b, "- [[%s]] (%s): %s\n", h.Title, h.Path, h.Snippet)
	}
	return b.String(), nil
}

func (vaultReadTool) Name() string { return "vault_read" }
func (vaultReadTool) Description() string {
	return "Baca satu catatan Obsidian (judul, alias, atau path) beserta tag, catatan yang ditautkannya, dan backlink-nya — untuk menelusuri konteks yang saling terkait."
}
func (vaultReadTool) Risk() policy.Risk      { return policy.RiskLow }
func (vaultReadTool) Timeout() time.Duration { return 15 * time.Second }
func (vaultReadTool) MaxOutputBytes() int    { return 14000 }
func (vaultReadTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{"note": {"string", "Judul catatan (seperti di [[...]]), alias, atau path"}}, "note")
}
func (t vaultReadTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	ref, _ := args["note"].(string)
	n, err := t.v.Read(ref)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Catatan [[%s]] (%s)\n", n.Title, n.Path)
	if len(n.Tags) > 0 {
		fmt.Fprintf(&b, "Tag: #%s\n", strings.Join(n.Tags, " #"))
	}
	if len(n.Links) > 0 {
		fmt.Fprintf(&b, "Menautkan ke: [[%s]]\n", strings.Join(n.Links, "]], [["))
	}
	if len(n.Backlinks) > 0 {
		fmt.Fprintf(&b, "Ditautkan dari: [[%s]]\n", strings.Join(n.Backlinks, "]], [["))
	}
	if len(n.Missing) > 0 {
		fmt.Fprintf(&b, "Tautan ke catatan yang belum ada: %s\n", strings.Join(n.Missing, ", "))
	}
	b.WriteString("---\n" + n.Content)
	if n.Truncated {
		b.WriteString("\n[isi dipotong — catatan sangat panjang]")
	}
	return b.String(), nil
}

func (vaultWriteTool) Name() string { return "vault_write" }
func (t vaultWriteTool) Description() string {
	return "Tulis catatan Obsidian baru (atau tambah/ganti catatan buatan IDNBot) di folder " + t.v.WriteFolder() +
		"/ vault. Gunakan [[wikilink]] ke catatan terkait dan #tag agar terhubung di graf Obsidian."
}
func (vaultWriteTool) Risk() policy.Risk      { return policy.RiskLow }
func (vaultWriteTool) Timeout() time.Duration { return 15 * time.Second }
func (vaultWriteTool) MaxOutputBytes() int    { return 512 }
func (vaultWriteTool) Parameters() map[string]any {
	s := ObjectSchema(map[string][2]string{
		"title":   {"string", "Judul catatan (jadi nama berkas)"},
		"content": {"string", "Isi catatan dalam Markdown Obsidian"},
		"mode":    {"string", "create (bawaan), append, atau overwrite"},
	}, "title", "content")
	s["properties"].(map[string]any)["mode"].(map[string]any)["enum"] = []string{"create", "append", "overwrite"}
	return s
}
func (t vaultWriteTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	title, _ := args["title"].(string)
	content, _ := args["content"].(string)
	mode, _ := args["mode"].(string)
	rel, err := t.v.Write(title, content, mode)
	if err != nil {
		return "", err
	}
	return "tersimpan di " + rel, nil
}

func (vaultAppendTool) Name() string { return "vault_append" }
func (vaultAppendTool) Description() string {
	return "Tambahkan teks di akhir catatan Obsidian milik pemilik (di luar folder IDNBot). Selalu meminta persetujuan pemilik."
}
func (vaultAppendTool) Risk() policy.Risk      { return policy.RiskMedium }
func (vaultAppendTool) Timeout() time.Duration { return 15 * time.Second }
func (vaultAppendTool) MaxOutputBytes() int    { return 512 }
func (vaultAppendTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{
		"note":    {"string", "Judul, alias, atau path catatan tujuan"},
		"content": {"string", "Teks yang ditambahkan di akhir catatan"},
	}, "note", "content")
}
func (t vaultAppendTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	ref, _ := args["note"].(string)
	content, _ := args["content"].(string)
	if strings.TrimSpace(content) == "" {
		return "", fmt.Errorf("argumen 'content' wajib diisi")
	}
	rel, err := t.v.Append(ref, content)
	if err != nil {
		return "", err
	}
	return "ditambahkan ke " + rel, nil
}
