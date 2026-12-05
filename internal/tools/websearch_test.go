package tools

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebSearchProviders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/html/":
			r.ParseForm()
			if r.Form.Get("q") != "harga cabai" {
				t.Errorf("query ddg: %q", r.Form.Get("q"))
			}
			w.Write([]byte(`<div><a rel="nofollow" class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fcontoh.id%2Fcabai&amp;rut=x">Harga <b>Cabai</b> Hari Ini</a>
<a class="result__snippet" href="x">Cabai rawit naik &amp; turun…</a></div>
<div><a class="result__a" href="https://duckduckgo.com/y.js?ad=1">Iklan</a><a class="result__snippet">iklan</a></div>`))
		case r.URL.Path == "/res/v1/web/search":
			if r.Header.Get("X-Subscription-Token") != "k-brave" {
				w.WriteHeader(401)
				return
			}
			w.Write([]byte(`{"web":{"results":[{"title":"Brave hit","url":"https://b.id","description":"desc b"}]}}`))
		case r.URL.Path == "/search" && r.Method == http.MethodPost:
			w.Write([]byte(`{"results":[{"title":"Tavily hit","url":"https://t.id","content":"isi t"}]}`))
		case r.URL.Path == "/search":
			if r.URL.Query().Get("format") != "json" {
				t.Error("searxng harus format json")
			}
			w.Write([]byte(`{"results":[{"title":"Searx hit","url":"https://s.id","content":"isi s"}]}`))
		}
	}))
	defer srv.Close()
	cases := []struct {
		cfg  SearchConfig
		want []string
	}{
		{SearchConfig{BaseURL: srv.URL}, []string{"1. Harga Cabai Hari Ini", "https://contoh.id/cabai", "Cabai rawit naik & turun"}},
		{SearchConfig{Provider: "brave", Key: "k-brave", BaseURL: srv.URL}, []string{"Brave hit", "https://b.id", "desc b"}},
		{SearchConfig{Provider: "tavily", Key: "k", BaseURL: srv.URL}, []string{"Tavily hit"}},
		{SearchConfig{Provider: "searxng", URL: srv.URL}, []string{"Searx hit", "isi s"}},
	}
	for _, c := range cases {
		out, err := NewWebSearchTool(c.cfg).Execute(context.Background(), map[string]any{"query": "harga cabai"})
		if err != nil {
			t.Fatalf("%s: %v", c.cfg.Provider, err)
		}
		for _, w := range c.want {
			if !strings.Contains(out, w) {
				t.Errorf("%s: tidak memuat %q:\n%s", c.cfg.Provider, w, out)
			}
		}
		if strings.Contains(out, "Iklan") {
			t.Error("iklan ikut")
		}
	}
	if _, err := NewWebSearchTool(SearchConfig{Provider: "brave", Key: "salah", BaseURL: srv.URL}).Execute(context.Background(), map[string]any{"query": "x"}); err == nil {
		t.Error("key salah harus galat")
	}
	if (&WebSearchTool{}).Risk() == 0 {
		t.Error("pencarian web harus minta persetujuan (risiko menengah)")
	}
}

// Kunci Brave tidak ikut terkirim bila server mengalihkan ke host lain.
func TestBraveKeyNotLeakedOnRedirect(t *testing.T) {
	var leaked string
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked = r.Header.Get("X-Subscription-Token")
		w.Write([]byte(`{"web":{"results":[]}}`))
	}))
	defer evil.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, evil.URL+r.URL.RequestURI(), http.StatusFound)
	}))
	defer srv.Close()
	tool := NewWebSearchTool(SearchConfig{Provider: "brave", Key: "kunci-rahasia", BaseURL: srv.URL})
	tool.Execute(context.Background(), map[string]any{"query": "uji"})
	if leaked != "" {
		t.Fatalf("kunci Brave bocor ke host lain: %q", leaked)
	}
}
