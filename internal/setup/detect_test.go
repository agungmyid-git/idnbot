package setup

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestDetectOllama(t *testing.T) {
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"models":[{"name":"qwen3:4b"},{"name":"gemma3:1b"}]}`))
	}))
	defer ollama.Close()
	f, auth := configured(t)
	f.svc.cfg.OllamaBaseURL = ollama.URL
	w := f.do(t, "GET", "/api/v1/setup/detect", "", auth)
	var d detectResult
	json.Unmarshal(w.Body.Bytes(), &d)
	if w.Code != 200 || !d.Ollama.Found || d.Ollama.URL != ollama.URL || !slices.Equal(d.Ollama.Models, []string{"gemma3:1b", "qwen3:4b"}) || d.Recommend == "" {
		t.Fatalf("deteksi: %d %s", w.Code, w.Body.String())
	}
	if w := f.do(t, "GET", "/api/v1/setup/detect", "", nil); w.Code != 401 {
		t.Fatalf("tanpa token: %d", w.Code)
	}
}

func TestFreeModelsAndRecommend(t *testing.T) {
	ids := []string{"a:free", "b", "c", "d"}
	prices := map[string][2]float64{"b": {0, 0}, "c": {0.1, 0.2}}
	if got := freeModels(ids, prices, false); !slices.Equal(got, []string{"a:free", "b"}) {
		t.Fatalf("gratis: %v", got)
	}
	if got := freeModels(ids, nil, true); len(got) != 4 {
		t.Fatalf("ollama semua gratis: %v", got)
	}
	const gb = 1 << 30
	if recommendOllama(2*gb) != "qwen3:1.7b" || recommendOllama(8*gb) != "qwen3:4b" || recommendOllama(32*gb) != "qwen3:8b" {
		t.Fatal("rekomendasi model menurut RAM salah")
	}
}

func TestDirectLoopbackRejectsProxies(t *testing.T) {
	for _, h := range []string{"Cf-Connecting-Ip", "Tailscale-User-Login", "X-Forwarded-For", "X-Real-Ip", "Forwarded"} {
		r := httptest.NewRequest("GET", "/setup", nil)
		r.RemoteAddr = "127.0.0.1:5555"
		r.Header.Set(h, "203.0.113.9")
		if isDirectLoopback(r) {
			t.Errorf("lewat %s dianggap lokal", h)
		}
	}
	r := httptest.NewRequest("GET", "/setup", nil)
	r.RemoteAddr = "127.0.0.1:5555"
	if !isDirectLoopback(r) {
		t.Error("akses lokal langsung ditolak")
	}
}
