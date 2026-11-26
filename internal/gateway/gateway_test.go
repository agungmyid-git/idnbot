package gateway

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/store"
)

func TestMockProvider(t *testing.T) {
	var p Provider = MockProvider{}
	if p.Name() != "mock-local" {
		t.Fatalf("nama: %s", p.Name())
	}
	c, err := p.Complete(context.Background(), Request{Model: "mock", Prompt: "halo dunia"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Reply == "" {
		t.Fatal("balasan kosong")
	}
	if c.Usage.CostIDR != 0 || c.Usage.Tier != 0 {
		t.Fatalf("mock harus tier 0 biaya Rp0: %+v", c.Usage)
	}
	if c.Usage.InputTokens < 1 {
		t.Fatal("input_tokens harus >= 1")
	}
}

func TestMockToolCall(t *testing.T) {
	c, err := (MockProvider{}).Complete(context.Background(), Request{
		Model:  "mock",
		Prompt: "jam berapa sekarang?",
		Tools:  []ToolDef{{Name: "time_now"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.ToolCalls) != 1 || c.ToolCalls[0].Name != "time_now" {
		t.Fatalf("mock seharusnya mengembalikan tool call time_now: %+v", c)
	}
}

func TestMockEmptyPrompt(t *testing.T) {
	if _, err := (MockProvider{}).Complete(context.Background(), Request{Model: "mock"}); err == nil {
		t.Fatal("prompt kosong seharusnya error")
	}
}

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(MockProvider{}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(MockProvider{}); err == nil {
		t.Fatal("registrasi ganda seharusnya error")
	}
	if _, err := r.Get("mock-local"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get("tidak-ada"); err == nil {
		t.Fatal("provider tak dikenal seharusnya error")
	}
}

func TestRedact(t *testing.T) {
	in := "email saya agung@example.com, telepon 081234567890, api_key=abcdefghijklmnop1234"
	out := Redact(in)
	if strings.Contains(out, "agung@example.com") || strings.Contains(out, "081234567890") || strings.Contains(out, "abcdefghijklmnop1234") {
		t.Fatalf("redaksi gagal: %s", out)
	}
}

func TestOpenAIClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("header Authorization tidak sesuai")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"halo","tool_calls":[{"id":"call_1","function":{"name":"time_now","arguments":"{}"}}]}}],"usage":{"prompt_tokens":10,"completion_tokens":24}}`))
	}))
	defer srv.Close()
	c := NewOpenAICompatibleClient("vikey", srv.URL, "test-key")
	comp, err := c.Complete(context.Background(), Request{Model: "gpt-5.6-luna", Prompt: "halo"})
	if err != nil {
		t.Fatal(err)
	}
	if comp.Reply != "halo" || len(comp.ToolCalls) != 1 || comp.ToolCalls[0].Name != "time_now" {
		t.Fatalf("respons tidak sesuai: %+v", comp)
	}
	if comp.Usage.InputTokens != 10 || comp.Usage.OutputTokens != 24 {
		t.Fatalf("usage tidak sesuai: %+v", comp.Usage)
	}
}

func TestOpenAIClientError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"message":"model tidak ditemukan"}}`))
	}))
	defer srv.Close()
	c := NewOpenAICompatibleClient("vikey", srv.URL, "test-key")
	if _, err := c.Complete(context.Background(), Request{Model: "salah", Prompt: "halo"}); err == nil {
		t.Fatal("HTTP 400 seharusnya error")
	}
}

func TestOllamaClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"message":{"content":"halo dari ollama"},"prompt_eval_count":5,"eval_count":12}`))
	}))
	defer srv.Close()
	c := NewOllamaClient(srv.URL)
	comp, err := c.Complete(context.Background(), Request{Model: "qwen3:4b", Prompt: "halo"})
	if err != nil {
		t.Fatal(err)
	}
	if comp.Reply != "halo dari ollama" || comp.Usage.CostIDR != 0 {
		t.Fatalf("respons ollama tidak sesuai: %+v", comp)
	}
}

func TestGatewayFailover(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	// Provider utama gagal, fallback berhasil.
	fail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":{"message":"down"}}`))
	}))
	defer fail.Close()
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"dari fallback"}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`))
	}))
	defer ok.Close()
	reg := NewRegistry()
	reg.Register(NewOpenAICompatibleClient("vikey", fail.URL, "k"))
	reg.Register(NewOpenAICompatibleClient("direct", ok.URL, "k"))
	routes := map[int]TierRoute{
		1: {Provider: "vikey", Model: "m1", Fallback: []TierRoute{{Provider: "direct", Model: "m2"}}},
	}
	rates := RateTable{"m1": {InputPer1M: 1000, OutputPer1M: 5000}, "m2": {InputPer1M: 1000, OutputPer1M: 5000}}
	gw := NewGateway(reg, routes, rates, st, slog.Default())
	comp, err := gw.Complete(context.Background(), "t1", 1, Request{Prompt: "halo"})
	if err != nil {
		t.Fatal(err)
	}
	if comp.Reply != "dari fallback" || comp.Usage.Provider != "direct" {
		t.Fatalf("failover tidak berjalan: %+v", comp)
	}
	// Biaya tercatat di database — dibulatkan ke atas (Rp0,035 → Rp1).
	total, err := st.SumCostForTask("t1")
	if err != nil || total != 1 {
		t.Fatalf("biaya tercatat: %d err=%v", total, err)
	}
}

func TestGatewayNoRate(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"x"}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`))
	}))
	defer srv.Close()
	reg := NewRegistry()
	reg.Register(NewOpenAICompatibleClient("vikey", srv.URL, "k"))
	routes := map[int]TierRoute{1: {Provider: "vikey", Model: "model-tanpa-tarif"}}
	gw := NewGateway(reg, routes, RateTable{}, st, slog.Default())
	if _, err := gw.Complete(context.Background(), "t1", 1, Request{Prompt: "halo"}); err == nil {
		t.Fatal("model tanpa tarif seharusnya ditolak (fail-closed)")
	}
}

func TestGatewayMockTier0(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	reg := NewRegistry()
	reg.Register(MockProvider{})
	routes := map[int]TierRoute{0: {Provider: "mock-local", Model: "mock"}}
	gw := NewGateway(reg, routes, RateTable{}, st, slog.Default())
	comp, err := gw.Complete(context.Background(), "t1", 0, Request{Prompt: "halo"})
	if err != nil {
		t.Fatal(err)
	}
	if comp.Usage.CostIDR != 0 {
		t.Fatalf("tier 0 harus Rp0: %+v", comp.Usage)
	}
	// Pastikan JSON respons chat tetap valid.
	if _, err := json.Marshal(comp); err != nil {
		t.Fatal(err)
	}
}

func TestGatewayDegradedMode(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	// Hanya mock yang terdaftar; tier 1 merujuk ke provider berbayar.
	reg := NewRegistry()
	reg.Register(MockProvider{})
	routes := map[int]TierRoute{
		1: {Provider: "vikey", Model: "gpt-5.6-luna", Fallback: []TierRoute{{Provider: "direct", Model: "gpt-6-luna"}}},
	}
	gw := NewGateway(reg, routes, RateTable{}, st, slog.Default())
	comp, err := gw.Complete(context.Background(), "t1", 1, Request{Prompt: "halo"})
	if err != nil {
		t.Fatal("mode terdegradasi seharusnya memakai mock:", err)
	}
	if comp.Usage.Provider != "mock-local" {
		t.Fatalf("provider: %s", comp.Usage.Provider)
	}
	if !strings.Contains(comp.Reply, "[mock-local]") {
		t.Fatalf("balasan mock harus ditandai: %s", comp.Reply)
	}
}

// TestBudgetAlert: alert 80% dipanggil sekali per bulan saat plafon tercapai.
func TestBudgetAlert(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":1000,"completion_tokens":500}}`))
	}))
	defer srv.Close()
	reg := NewRegistry()
	reg.Register(NewOpenAICompatibleClient("vikey", srv.URL, "k"))
	routes := map[int]TierRoute{1: {Provider: "vikey", Model: "m1"}}
	rates := RateTable{"m1": {InputPer1M: 100000, OutputPer1M: 100000}}
	gw := NewGateway(reg, routes, rates, st, slog.Default())
	gw.MonthlyCapIDR = 100 // 80% = Rp80; satu panggilan = Rp150
	alerts := 0
	gw.OnBudgetAlert = func(total, cap int) { alerts++ }
	if _, err := gw.Complete(context.Background(), "t1", 1, Request{Prompt: "halo"}); err != nil {
		t.Fatal(err)
	}
	if alerts != 1 {
		t.Fatalf("alert seharusnya 1x, dapat %d", alerts)
	}
	// Panggilan kedua bulan yang sama: tidak ada alert lagi.
	if _, err := gw.Complete(context.Background(), "t2", 1, Request{Prompt: "halo"}); err != nil {
		t.Fatal(err)
	}
	if alerts != 1 {
		t.Fatalf("alert seharusnya tetap 1x, dapat %d", alerts)
	}
}
