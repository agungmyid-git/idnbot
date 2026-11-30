package tools

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/agungmyid-git/idnbot/internal/ghub"
	"github.com/agungmyid-git/idnbot/internal/policy"
)

// Tool GitHub: membaca (otomatis) dan menulis issue/komentar (persetujuan).

type ghListTool struct{ c *ghub.Client }
type ghGetTool struct{ c *ghub.Client }
type ghFileTool struct{ c *ghub.Client }
type ghIssueTool struct{ c *ghub.Client }
type ghCommentTool struct{ c *ghub.Client }

// RegisterGitHubTools mendaftarkan tool GitHub.
// homeRepo adalah repositori IDNBot sendiri (sumber pembaruan): dipakai
// bila model tidak menyebut repositori, dan disebut di deskripsi parameter
// agar model tidak menebak namanya.
var homeRepo string

// SetGitHubHomeRepo memasang repositori IDNBot sendiri (pemilik/repo).
func SetGitHubHomeRepo(repo string) {
	homeRepo = strings.TrimSpace(repo)
	if homeRepo != "" {
		repoParam = [2]string{"string", "Repositori pemilik/nama. Repositori IDNBot sendiri (kode & issue IDNBot): " + homeRepo + " — dipakai bila dikosongkan."}
	}
}

// req menyusun daftar parameter wajib: repo wajib bila repositori IDNBot
// sendiri tidak diketahui.
func req(more ...string) []string {
	if homeRepo == "" {
		return append([]string{"repo"}, more...)
	}
	return more
}

// repoArg mengambil argumen repo, atau repositori IDNBot sendiri bila kosong.
func repoArg(args map[string]any) (string, error) {
	r := argStr(args, "repo")
	if r == "" && homeRepo != "" {
		r = homeRepo
	}
	return ghub.Repo(r)
}

func RegisterGitHubTools(reg *Registry, c *ghub.Client) error {
	for _, t := range []Tool{ghListTool{c}, ghGetTool{c}, ghFileTool{c}, ghIssueTool{c}, ghCommentTool{c}} {
		if err := reg.Register(t); err != nil {
			return err
		}
	}
	return nil
}

func argStr(args map[string]any, k string) string {
	s, _ := args[k].(string)
	return strings.TrimSpace(s)
}
func argInt(args map[string]any, k string) int {
	switch v := args[k].(type) {
	case float64:
		return int(v)
	case string:
		var n int
		fmt.Sscan(v, &n)
		return n
	}
	return 0
}
func clipText(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "\n[dipotong]"
}

var repoParam = [2]string{"string", "Repositori pemilik/nama, mis. obsidianmd/obsidian-skills"}

func (ghListTool) Name() string { return "github_list" }
func (ghListTool) Description() string {
	return "Daftar issue atau pull request di repositori GitHub (judul, nomor, status, label)."
}
func (ghListTool) Risk() policy.Risk      { return policy.RiskLow }
func (ghListTool) Timeout() time.Duration { return 30 * time.Second }
func (ghListTool) MaxOutputBytes() int    { return 6000 }
func (ghListTool) Parameters() map[string]any {
	s := ObjectSchema(map[string][2]string{"repo": repoParam, "kind": {"string", "issues (bawaan) atau pulls"}, "state": {"string", "open (bawaan), closed, atau all"}}, req()...)
	p := s["properties"].(map[string]any)
	p["kind"].(map[string]any)["enum"] = []string{"issues", "pulls"}
	p["state"].(map[string]any)["enum"] = []string{"open", "closed", "all"}
	return s
}
func (t ghListTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	repo, err := repoArg(args)
	if err != nil {
		return "", err
	}
	kind := argStr(args, "kind")
	items, err := t.c.List(ctx, repo, kind, argStr(args, "state"))
	if err != nil {
		return "", err
	}
	if len(items) == 0 {
		return "tidak ada", nil
	}
	var b strings.Builder
	for _, it := range items {
		var labels []string
		for _, l := range it.Labels {
			labels = append(labels, l.Name)
		}
		fmt.Fprintf(&b, "#%d [%s] %s — @%s", it.Number, it.State, it.Title, it.User.Login)
		if len(labels) > 0 {
			fmt.Fprintf(&b, " (%s)", strings.Join(labels, ", "))
		}
		b.WriteString("\n")
	}
	return b.String(), nil
}

func (ghGetTool) Name() string { return "github_get" }
func (ghGetTool) Description() string {
	return "Baca satu issue atau pull request GitHub (isi + 10 komentar terakhir)."
}
func (ghGetTool) Risk() policy.Risk      { return policy.RiskLow }
func (ghGetTool) Timeout() time.Duration { return 30 * time.Second }
func (ghGetTool) MaxOutputBytes() int    { return 12000 }
func (ghGetTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{"repo": repoParam, "number": {"integer", "Nomor issue/PR"}}, req("number")...)
}
func (t ghGetTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	repo, err := repoArg(args)
	if err != nil {
		return "", err
	}
	it, comments, err := t.c.Get(ctx, repo, argInt(args, "number"))
	if err != nil {
		return "", err
	}
	kind := "Issue"
	if it.PullRequest != nil {
		kind = "Pull request"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s #%d [%s] %s — @%s\n%s\n\n%s\n", kind, it.Number, it.State, it.Title, it.User.Login, it.HTMLURL, clipText(it.Body, 6000))
	for _, c := range comments {
		fmt.Fprintf(&b, "\n--- @%s (%s):\n%s\n", c.User.Login, c.CreatedAt, clipText(c.Body, 1500))
	}
	return b.String(), nil
}

func (ghFileTool) Name() string { return "github_read_file" }
func (ghFileTool) Description() string {
	return "Baca berkas (atau daftar isi folder) di repositori GitHub."
}
func (ghFileTool) Risk() policy.Risk      { return policy.RiskLow }
func (ghFileTool) Timeout() time.Duration { return 30 * time.Second }
func (ghFileTool) MaxOutputBytes() int    { return 14000 }
func (ghFileTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{"repo": repoParam, "path": {"string", "Path berkas/folder, mis. README.md"}, "ref": {"string", "Cabang/tag (opsional)"}}, req()...)
}
func (t ghFileTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	repo, err := repoArg(args)
	if err != nil {
		return "", err
	}
	out, err := t.c.ReadFile(ctx, repo, argStr(args, "path"), argStr(args, "ref"))
	if err != nil {
		return "", err
	}
	return clipText(out, 13000), nil
}

func (ghIssueTool) Name() string { return "github_create_issue" }
func (ghIssueTool) Description() string {
	return "Buat issue baru di repositori GitHub (butuh token; selalu minta persetujuan pemilik)."
}
func (ghIssueTool) Risk() policy.Risk      { return policy.RiskMedium }
func (ghIssueTool) Timeout() time.Duration { return 30 * time.Second }
func (ghIssueTool) MaxOutputBytes() int    { return 512 }
func (ghIssueTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{"repo": repoParam, "title": {"string", "Judul issue"}, "body": {"string", "Isi issue (Markdown)"}}, req("title")...)
}
func (t ghIssueTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	repo, err := repoArg(args)
	if err != nil {
		return "", err
	}
	title := argStr(args, "title")
	if title == "" {
		return "", fmt.Errorf("judul wajib diisi")
	}
	it, err := t.c.CreateIssue(ctx, repo, title, argStr(args, "body"), nil)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("issue #%d dibuat: %s", it.Number, it.HTMLURL), nil
}

func (ghCommentTool) Name() string { return "github_comment" }
func (ghCommentTool) Description() string {
	return "Tambahkan komentar ke issue atau pull request GitHub (butuh token; selalu minta persetujuan pemilik)."
}
func (ghCommentTool) Risk() policy.Risk      { return policy.RiskMedium }
func (ghCommentTool) Timeout() time.Duration { return 30 * time.Second }
func (ghCommentTool) MaxOutputBytes() int    { return 512 }
func (ghCommentTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{"repo": repoParam, "number": {"integer", "Nomor issue/PR"}, "body": {"string", "Isi komentar (Markdown)"}}, req("number", "body")...)
}
func (t ghCommentTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	repo, err := repoArg(args)
	if err != nil {
		return "", err
	}
	u, err := t.c.AddComment(ctx, repo, argInt(args, "number"), argStr(args, "body"))
	if err != nil {
		return "", err
	}
	return "komentar terkirim: " + u, nil
}
