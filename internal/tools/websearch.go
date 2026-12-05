package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/policy"
)

// SearchConfig memilih mesin pencari web.
//   - duckduckgo (bawaan): tanpa API key
//   - brave: Brave Search API (Key)
//   - tavily: Tavily (Key)
//   - searxng: SearXNG milik sendiri (URL, format json harus aktif)
type SearchConfig struct {
	Provider string
	Key      string
	URL      string
	// BaseURL hanya untuk pengujian (mengganti alamat DuckDuckGo/Brave/Tavily).
	BaseURL string
}

const searchResults = 5

// WebSearchTool mencari di web dan mengembalikan judul, alamat, dan cuplikan.
type WebSearchTool struct {
	cfg    SearchConfig
	client *http.Client
}

// NewWebSearchTool membuat tool web_search.
func NewWebSearchTool(c SearchConfig) *WebSearchTool {
	if c.Provider == "" {
		c.Provider = "duckduckgo"
	}
	return &WebSearchTool{cfg: c, client: &http.Client{Timeout: 20 * time.Second, CheckRedirect: stripKeyOnRedirect}}
}

func (*WebSearchTool) Name() string { return "web_search" }
func (*WebSearchTool) Description() string {
	return "Cari informasi terbaru di internet (berita, harga, jadwal, dokumentasi, dll.). Mengembalikan 5 hasil teratas: judul, alamat, cuplikan. " +
		"Untuk membaca isi lengkap sebuah halaman, lanjutkan dengan web_fetch. Tulis kata kunci yang ringkas dan spesifik."
}
func (*WebSearchTool) Risk() policy.Risk      { return policy.RiskMedium }
func (*WebSearchTool) Timeout() time.Duration { return 25 * time.Second }
func (*WebSearchTool) MaxOutputBytes() int    { return 6000 }
func (*WebSearchTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{"query": {"string", "Kata kunci pencarian"}}, "query")
}

type searchHit struct{ Title, URL, Snippet string }

func (t *WebSearchTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	q, _ := args["query"].(string)
	q = strings.TrimSpace(q)
	if q == "" {
		return "", fmt.Errorf("argumen 'query' wajib diisi")
	}
	if len([]rune(q)) > 300 {
		q = string([]rune(q)[:300])
	}
	var hits []searchHit
	var err error
	switch t.cfg.Provider {
	case "brave":
		hits, err = t.brave(ctx, q)
	case "tavily":
		hits, err = t.tavily(ctx, q)
	case "searxng":
		hits, err = t.searxng(ctx, q)
	default:
		hits, err = t.duckduckgo(ctx, q)
	}
	if err != nil {
		return "", fmt.Errorf("pencarian gagal (%s): %w", t.cfg.Provider, err)
	}
	if len(hits) == 0 {
		return "Tidak ada hasil untuk \"" + q + "\". Coba kata kunci lain.", nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Hasil pencarian \"%s\":\n", q)
	for i, h := range hits {
		if i >= searchResults {
			break
		}
		fmt.Fprintf(&b, "\n%d. %s\n   %s\n", i+1, clean(h.Title), h.URL)
		if s := clean(h.Snippet); s != "" {
			fmt.Fprintf(&b, "   %s\n", s)
		}
	}
	return b.String(), nil
}

func clean(s string) string {
	s = html.UnescapeString(tagRe.ReplaceAllString(s, ""))
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 300 {
		s = string(r[:300]) + "…"
	}
	return s
}

func (t *WebSearchTool) base(def string) string {
	if t.cfg.BaseURL != "" {
		return t.cfg.BaseURL
	}
	return def
}

func (t *WebSearchTool) do(req *http.Request, out any) ([]byte, error) {
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36")
	}
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			return nil, fmt.Errorf("balasan tidak terbaca")
		}
	}
	return body, nil
}

var (
	ddgLinkRe    = regexp.MustCompile(`(?s)<a[^>]+class="result__a"[^>]+href="([^"]+)"[^>]*>(.*?)</a>`)
	ddgSnippetRe = regexp.MustCompile(`(?s)class="result__snippet"[^>]*>(.*?)</a>`)
)

// duckduckgo memakai versi HTML DuckDuckGo (tanpa API key).
func (t *WebSearchTool) duckduckgo(ctx context.Context, q string) ([]searchHit, error) {
	form := url.Values{"q": {q}, "kl": {"wt-wt"}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, t.base("https://html.duckduckgo.com")+"/html/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	body, err := t.do(req, nil)
	if err != nil {
		return nil, err
	}
	links := ddgLinkRe.FindAllSubmatch(body, -1)
	snips := ddgSnippetRe.FindAllSubmatch(body, -1)
	var hits []searchHit
	for i, m := range links {
		href := html.UnescapeString(string(m[1]))
		if u, err := url.Parse(href); err == nil {
			if real := u.Query().Get("uddg"); real != "" {
				href = real
			} else if strings.HasPrefix(href, "//") {
				href = "https:" + href
			}
		}
		if strings.Contains(href, "duckduckgo.com/y.js") { // iklan
			continue
		}
		h := searchHit{Title: string(m[2]), URL: href}
		if i < len(snips) {
			h.Snippet = string(snips[i][1])
		}
		hits = append(hits, h)
	}
	return hits, nil
}

func (t *WebSearchTool) brave(ctx context.Context, q string) ([]searchHit, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, t.base("https://api.search.brave.com")+"/res/v1/web/search?count=5&q="+url.QueryEscape(q), nil)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Subscription-Token", t.cfg.Key)
	var out struct {
		Web struct {
			Results []struct{ Title, URL, Description string }
		}
	}
	if _, err := t.do(req, &out); err != nil {
		return nil, err
	}
	var hits []searchHit
	for _, r := range out.Web.Results {
		hits = append(hits, searchHit{r.Title, r.URL, r.Description})
	}
	return hits, nil
}

func (t *WebSearchTool) tavily(ctx context.Context, q string) ([]searchHit, error) {
	payload, _ := json.Marshal(map[string]any{"api_key": t.cfg.Key, "query": q, "max_results": searchResults})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, t.base("https://api.tavily.com")+"/search", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	var out struct {
		Results []struct{ Title, URL, Content string }
	}
	if _, err := t.do(req, &out); err != nil {
		return nil, err
	}
	var hits []searchHit
	for _, r := range out.Results {
		hits = append(hits, searchHit{r.Title, r.URL, r.Content})
	}
	return hits, nil
}

func (t *WebSearchTool) searxng(ctx context.Context, q string) ([]searchHit, error) {
	base := strings.TrimRight(t.cfg.URL, "/")
	if base == "" {
		return nil, fmt.Errorf("alamat SearXNG belum diisi")
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/search?format=json&q="+url.QueryEscape(q), nil)
	var out struct {
		Results []struct{ Title, URL, Content string }
	}
	if _, err := t.do(req, &out); err != nil {
		return nil, err
	}
	var hits []searchHit
	for _, r := range out.Results {
		hits = append(hits, searchHit{r.Title, r.URL, r.Content})
	}
	return hits, nil
}

// stripKeyOnRedirect membuang kunci API Brave bila pengalihan menuju host
// lain: Go hanya membuang header bawaan (Authorization, Cookie), sedangkan
// X-Subscription-Token akan ikut terkirim.
func stripKeyOnRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return fmt.Errorf("terlalu banyak pengalihan")
	}
	if len(via) > 0 && req.URL.Host != via[0].URL.Host {
		req.Header.Del("X-Subscription-Token")
	}
	return nil
}
