// Package ghub adalah klien kecil GitHub REST API untuk tool agen:
// membaca issue/PR/berkas dan membuat issue/komentar.
package ghub

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Client memanggil GitHub API; token opsional (tanpa token: hanya repositori
// publik, batas 60 permintaan/jam).
type Client struct {
	Token string
	Base  string
	HTTP  *http.Client
}

// New membuat klien GitHub.
func New(token string) *Client {
	return &Client{Token: strings.TrimSpace(token), Base: "https://api.github.com", HTTP: &http.Client{Timeout: 30 * time.Second}}
}

var repoRe = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)

// Repo memeriksa dan merapikan "pemilik/repo" (juga menerima URL GitHub).
func Repo(s string) (string, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "http://")
	s = strings.TrimPrefix(s, "github.com/")
	s = strings.TrimSuffix(strings.Trim(s, "/"), ".git")
	if parts := strings.Split(s, "/"); len(parts) > 2 {
		s = parts[0] + "/" + parts[1]
	}
	if !repoRe.MatchString(s) {
		return "", fmt.Errorf("repositori %q tidak valid — tulis pemilik/repo", s)
	}
	return s, nil
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "IDNBot")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		var e struct {
			Message string `json:"message"`
		}
		json.Unmarshal(data, &e)
		switch resp.StatusCode {
		case 401:
			return errors.New("token GitHub ditolak (401) — periksa token di menu Tools")
		case 403, 429:
			return fmt.Errorf("ditolak GitHub (%d): %s — mungkin batas permintaan atau izin token kurang", resp.StatusCode, e.Message)
		case 404:
			if c.Token == "" {
				return errors.New("tidak ditemukan (404) — periksa nama repositori/nomor; repositori privat butuh token: isi token GitHub di menu Tools → GitHub")
			}
			return errors.New("tidak ditemukan (404) — periksa nama repositori/nomor; bila repositori privat, pastikan token GitHub diberi akses ke repositori itu (Repository access) dengan izin Contents: Read")
		}
		return fmt.Errorf("GitHub HTTP %d: %s", resp.StatusCode, e.Message)
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

// Issue adalah issue atau pull request.
type Issue struct {
	Number    int    `json:"number"`
	Title     string `json:"title"`
	State     string `json:"state"`
	Body      string `json:"body"`
	HTMLURL   string `json:"html_url"`
	Comments  int    `json:"comments"`
	CreatedAt string `json:"created_at"`
	User      struct {
		Login string `json:"login"`
	} `json:"user"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
	PullRequest *struct{} `json:"pull_request"`
}

// List mengambil issue atau PR (kind "issues"/"pulls"), state open/closed/all.
func (c *Client) List(ctx context.Context, repo, kind, state string) ([]Issue, error) {
	if state != "closed" && state != "all" {
		state = "open"
	}
	var out []Issue
	if err := c.do(ctx, "GET", "/repos/"+repo+"/issues?per_page=30&state="+state, nil, &out); err != nil {
		return nil, err
	}
	var res []Issue
	for _, it := range out {
		isPR := it.PullRequest != nil
		if (kind == "pulls") == isPR {
			res = append(res, it)
		}
	}
	return res, nil
}

// Comment adalah satu komentar.
type Comment struct {
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	User      struct {
		Login string `json:"login"`
	} `json:"user"`
}

// Get mengambil satu issue/PR beserta hingga 10 komentar terakhir.
func (c *Client) Get(ctx context.Context, repo string, number int) (*Issue, []Comment, error) {
	var it Issue
	if err := c.do(ctx, "GET", fmt.Sprintf("/repos/%s/issues/%d", repo, number), nil, &it); err != nil {
		return nil, nil, err
	}
	var cs []Comment
	if it.Comments > 0 {
		page := (it.Comments-1)/30 + 1
		c.do(ctx, "GET", fmt.Sprintf("/repos/%s/issues/%d/comments?per_page=30&page=%d", repo, number, page), nil, &cs)
		if len(cs) > 10 {
			cs = cs[len(cs)-10:]
		}
	}
	return &it, cs, nil
}

// CreateIssue membuat issue baru.
func (c *Client) CreateIssue(ctx context.Context, repo, title, body string, labels []string) (*Issue, error) {
	payload := map[string]any{"title": title, "body": body}
	if len(labels) > 0 {
		payload["labels"] = labels
	}
	var it Issue
	return &it, c.do(ctx, "POST", "/repos/"+repo+"/issues", payload, &it)
}

// AddComment menambah komentar ke issue/PR.
func (c *Client) AddComment(ctx context.Context, repo string, number int, body string) (string, error) {
	var out struct {
		HTMLURL string `json:"html_url"`
	}
	err := c.do(ctx, "POST", fmt.Sprintf("/repos/%s/issues/%d/comments", repo, number), map[string]any{"body": body}, &out)
	return out.HTMLURL, err
}

// ReadFile membaca isi berkas di repositori (ref opsional: cabang/tag/commit).
func (c *Client) ReadFile(ctx context.Context, repo, path, ref string) (string, error) {
	p := "/repos/" + repo + "/contents/" + strings.TrimLeft(path, "/")
	if ref != "" {
		p += "?ref=" + url.QueryEscape(ref)
	}
	var f struct {
		Type     string `json:"type"`
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
		Size     int    `json:"size"`
	}
	var raw json.RawMessage
	if err := c.do(ctx, "GET", p, nil, &raw); err != nil {
		return "", err
	}
	if len(raw) > 0 && raw[0] == '[' {
		var entries []struct {
			Name string `json:"name"`
			Type string `json:"type"`
		}
		json.Unmarshal(raw, &entries)
		var b strings.Builder
		b.WriteString("Isi folder:\n")
		for _, e := range entries {
			fmt.Fprintf(&b, "- %s (%s)\n", e.Name, e.Type)
		}
		return b.String(), nil
	}
	json.Unmarshal(raw, &f)
	if f.Encoding != "base64" {
		return "", fmt.Errorf("berkas terlalu besar atau bukan teks (%d byte)", f.Size)
	}
	data, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(f.Content, "\n", ""))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Whoami memeriksa token (login pengguna); untuk uji koneksi.
func (c *Client) Whoami(ctx context.Context) (string, error) {
	if c.Token == "" {
		return "", errors.New("token belum diisi")
	}
	var u struct {
		Login string `json:"login"`
	}
	return u.Login, c.do(ctx, "GET", "/user", nil, &u)
}

// RepoAccess memeriksa apakah token bisa membuka repositori (mis. repo
// privat IDNBot sendiri) dan izin apa yang dimilikinya. ok=false berarti
// repositori tidak terlihat oleh token (404) — token fine-grained bawaan
// hanya membuka repositori publik.
func (c *Client) RepoAccess(ctx context.Context, repo string) (ok, private, push bool, err error) {
	var r struct {
		Private     bool `json:"private"`
		Permissions struct {
			Push bool `json:"push"`
			Pull bool `json:"pull"`
		} `json:"permissions"`
	}
	if err := c.do(ctx, "GET", "/repos/"+repo, nil, &r); err != nil {
		if strings.Contains(err.Error(), "(404)") {
			return false, false, false, nil
		}
		return false, false, false, err
	}
	return true, r.Private, r.Permissions.Push, nil
}
