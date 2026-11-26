package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

func TestBuildRoutesFromModels(t *testing.T) {
	if r, s := BuildRoutesFromModels(nil); r != nil || s != nil {
		t.Fatal("daftar kosong harus nil")
	}
	routes, src := BuildRoutesFromModels([]ModelEntry{
		{Provider: "openrouter", Model: "murah-a", Tier: 1},
		{Provider: "anthropic", Model: "claude-haiku-5-5", Tier: 1},
		{Provider: "anthropic", Model: "claude-opus-5-5", Tier: 3},
		{Provider: "x", Model: "tier-salah", Tier: 9},
	})
	if routes[1].Provider != "openrouter" || routes[1].Fallback[0].Model != "claude-haiku-5-5" {
		t.Fatalf("tier 1: %+v", routes[1])
	}
	if routes[0].Model != "murah-a" || src[0].From != 1 {
		t.Fatalf("tier 0 harus mewarisi tier 1 (terdekat di atas): %+v %+v", routes[0], src[0])
	}
	if routes[2].Model != "murah-a" || src[2].From != 1 {
		t.Fatalf("tier 2 harus mewarisi tier 1 (terdekat di bawah): %+v", routes[2])
	}
	if routes[3].Model != "claude-opus-5-5" || len(routes[3].Fallback) != 0 || routes[4].Model != "claude-opus-5-5" {
		t.Fatalf("tier 3/4: %+v %+v", routes[3], routes[4])
	}
	if src[1].Fallback != "anthropic/claude-haiku-5-5" || len(src) != 5 {
		t.Fatalf("sumber: %+v", src)
	}
}

func TestModelRates(t *testing.T) {
	r := ModelRates([]PricedModel{
		{Model: "usd", InputPrice: 0.10, OutputPrice: 0.50, Currency: "USD"},
		{Model: "idr", InputPrice: 1500, OutputPrice: 6000, Currency: "IDR"},
		{Model: "gratis", Currency: "IDR"},
	}, 16500)
	if r["usd"] != (Rate{1650, 8250}) || r["idr"] != (Rate{1500, 6000}) || r["gratis"] != (Rate{}) {
		t.Fatalf("tarif: %+v", r)
	}
	if _, ok := ModelRates([]PricedModel{{Model: "usd", InputPrice: 1, Currency: "USD"}}, 0)["usd"]; ok {
		t.Fatal("harga USD tanpa kurs harus dilewati (fail-closed)")
	}
}

func TestListModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/v1/models" && r.Header.Get("Authorization") == "Bearer k":
			w.Write([]byte(`{"data":[{"id":"model-a"},{"id":"model-b"}],"has_more":false,"first_id":"model-a","last_id":"model-b"}`))
		case r.URL.Path == "/api/tags":
			w.Write([]byte(`{"models":[{"name":"qwen3:4b"},{"name":"qwen3-embedding:0.6b"}]}`))
		default:
			w.WriteHeader(401)
			w.Write([]byte(`{"error":{"message":"unauthorized"}}`))
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	ids, err := NewOpenAICompatibleClient("or", srv.URL+"/v1", "k").ListModels(ctx)
	if err != nil || strings.Join(ids, ",") != "model-a,model-b" {
		t.Fatalf("openai: %v %v", ids, err)
	}
	if _, err := NewOpenAICompatibleClient("or", srv.URL+"/v1", "salah").ListModels(ctx); err == nil {
		t.Fatal("kunci salah harus error")
	}
	ids, err = NewOllamaClientNamed("ollama-rumah", srv.URL).ListModels(ctx)
	if err != nil || len(ids) != 2 || ids[0] != "qwen3:4b" {
		t.Fatalf("ollama: %v %v", ids, err)
	}
	ids, err = NewAnthropicClientNamed("claude-kantor", "k", option.WithBaseURL(srv.URL), option.WithMaxRetries(0)).ListModels(ctx)
	if err != nil || strings.Join(ids, ",") != "model-a,model-b" {
		t.Fatalf("anthropic: %v %v", ids, err)
	}
}

func TestMarkLocal(t *testing.T) {
	g := NewGateway(NewRegistry(), nil, RateTable{}, nil, nil)
	if c, err := g.cost("ollama-rumah", "qwen3:4b", 1000, 1000); err == nil || c != 0 {
		t.Fatalf("provider tak dikenal tanpa tarif harus ditolak: %d %v", c, err)
	}
	g.MarkLocal("ollama-rumah")
	if c, err := g.cost("ollama-rumah", "qwen3:4b", 1000, 1000); err != nil || c != 0 {
		t.Fatalf("provider lokal harus Rp0: %d %v", c, err)
	}
}

// Biaya dibulatkan ke atas: chat pendek pada model murah tidak boleh
// tercatat Rp0 (plafon tidak akan pernah tercapai).
func TestCostRoundsUp(t *testing.T) {
	g := NewGateway(NewRegistry(), nil, RateTable{"murah": {InputPer1M: 5500, OutputPer1M: 22000}, "gratis": {}}, nil, nil)
	if c, _ := g.cost("vikey", "murah", 650, 80); c != 6 { // 5,335 → 6
		t.Fatalf("650+80 token: Rp%d, seharusnya Rp6", c)
	}
	if c, _ := g.cost("vikey", "murah", 10, 1); c != 1 { // 0,077 → 1
		t.Fatalf("chat sangat pendek: Rp%d, seharusnya Rp1", c)
	}
	if c, _ := g.cost("vikey", "murah", 0, 0); c != 0 {
		t.Fatalf("tanpa token: Rp%d", c)
	}
	if c, _ := g.cost("openrouter", "gratis", 5000, 500); c != 0 {
		t.Fatalf("model gratis: Rp%d", c)
	}
}

func TestListModelsPriced(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[
			{"id":"a/murah","pricing":{"prompt":"0.0000003","completion":"0.0000012"}},
			{"id":"b/gratis:free","pricing":{"prompt":"0","completion":"0"}},
			{"id":"c/variabel","pricing":{"prompt":"-1","completion":"-1"}},
			{"id":"d/tanpa-harga"}]}`))
	}))
	defer srv.Close()
	ids, prices, err := NewOpenAICompatibleClient("or", srv.URL, "k").ListModelsPriced(context.Background())
	if err != nil || len(ids) != 4 {
		t.Fatalf("%v %v", ids, err)
	}
	if p := prices["a/murah"]; p != [2]float64{0.3, 1.2} {
		t.Fatalf("harga a: %v", p)
	}
	if _, ok := prices["b/gratis:free"]; !ok {
		t.Fatal("harga 0 tetap tercatat")
	}
	if _, ok := prices["c/variabel"]; ok {
		t.Fatal("harga negatif harus diabaikan")
	}
	if _, ok := prices["d/tanpa-harga"]; ok {
		t.Fatal("model tanpa harga tidak boleh punya harga")
	}
}

func TestModelRatesUnpriced(t *testing.T) {
	r := ModelRates([]PricedModel{{Model: "tanpa-harga", Currency: "USD"}, {Model: "usd", InputPrice: 1, OutputPrice: 2, Currency: "USD"}}, 0)
	if rate, ok := r["tanpa-harga"]; !ok || rate != (Rate{}) {
		t.Fatalf("model tanpa harga harus bertarif 0: %v %v", rate, ok)
	}
	if _, ok := r["usd"]; ok {
		t.Fatal("harga USD tanpa kurs tetap tidak boleh dikarang")
	}
}
