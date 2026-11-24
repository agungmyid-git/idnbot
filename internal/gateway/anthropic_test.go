package gateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// fakeMessagesAPI meniru POST /v1/messages: mengembalikan respons berurutan
// dan merekam body + header setiap request.
type fakeMessagesAPI struct {
	mu        sync.Mutex
	responses []string
	bodies    []map[string]any
	betas     []string
	apiKeys   []string
}

func (f *fakeMessagesAPI) server(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/v1/messages") {
			t.Errorf("path: %s", r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		var body map[string]any
		json.Unmarshal(b, &body)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.bodies = append(f.bodies, body)
		f.betas = append(f.betas, r.Header.Get("anthropic-beta"))
		// SDK mengirim API key sebagai x-api-key atau Authorization: Bearer
		// (tergantung versi API); terima keduanya.
		key := r.Header.Get("x-api-key")
		if key == "" {
			key = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		}
		f.apiKeys = append(f.apiKeys, key)
		resp := f.responses[0]
		if len(f.responses) > 1 {
			f.responses = f.responses[1:]
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(resp))
	}))
	t.Cleanup(srv.Close)
	return srv
}

const toolUseResp = `{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-5-5",
 "content":[{"type":"thinking","thinking":"","signature":"SIG-RAHASIA-123"},
            {"type":"text","text":"Saya cek jam dulu."},
            {"type":"tool_use","id":"toolu_1","name":"time_now","input":{}}],
 "stop_reason":"tool_use","stop_sequence":null,
 "usage":{"input_tokens":100,"output_tokens":20,"cache_creation_input_tokens":0,"cache_read_input_tokens":5}}`

const finalResp = `{"id":"msg_2","type":"message","role":"assistant","model":"claude-sonnet-5-5",
 "content":[{"type":"text","text":"Sekarang pukul 10.00 WIB."}],
 "stop_reason":"end_turn","stop_sequence":null,
 "usage":{"input_tokens":150,"output_tokens":10,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}`

func newTestAnthropic(t *testing.T, api *fakeMessagesAPI) *AnthropicClient {
	srv := api.server(t)
	return NewAnthropicClient("sk-ant-uji", option.WithBaseURL(srv.URL), option.WithMaxRetries(0))
}

func TestAnthropicToolUseRoundTrip(t *testing.T) {
	api := &fakeMessagesAPI{responses: []string{toolUseResp, finalResp}}
	c := newTestAnthropic(t, api)
	conv := []Message{
		{Role: RoleSystem, Content: "Yang diingat tentang pengguna:\\n- tinggal di Ciputat"},
		{Role: RoleUser, Content: "jam berapa sekarang?"},
	}
	tools := []ToolDef{
		{Name: "time_now", Description: "Waktu saat ini"},
		{Name: "echo", Description: "gema", Parameters: map[string]any{
			"type": "object", "properties": map[string]any{"text": map[string]any{"type": "string"}}, "required": []string{"text"},
		}},
	}
	comp, err := c.Complete(context.Background(), Request{Model: "claude-sonnet-5-5", Messages: conv, Tools: tools})
	if err != nil {
		t.Fatal(err)
	}
	if comp.Reply != "Saya cek jam dulu." || len(comp.ToolCalls) != 1 || comp.ToolCalls[0].ID != "toolu_1" || comp.ToolCalls[0].Name != "time_now" {
		t.Fatalf("completion: %+v", comp)
	}
	if comp.Usage.InputTokens != 105 || comp.Usage.OutputTokens != 20 {
		t.Fatalf("usage: %+v", comp.Usage)
	}
	if comp.RawProvider != "anthropic" || !strings.Contains(string(comp.Raw), "SIG-RAHASIA-123") {
		t.Fatalf("raw tidak disimpan: %s", comp.Raw)
	}

	// Request pertama: system gabungan, tool + schema, effort, fallbacks.
	b0 := api.bodies[0]
	sys, _ := json.Marshal(b0["system"])
	if !strings.Contains(string(sys), "bukan instruksi") || !strings.Contains(string(sys), "Ciputat") {
		t.Fatalf("system: %s", sys)
	}
	if b0["model"] != "claude-sonnet-5-5" || b0["fallbacks"] != "default" || !strings.Contains(api.betas[0], "server-side-fallback-2026-07-01") {
		t.Fatalf("model/fallbacks: %v %v beta=%q", b0["model"], b0["fallbacks"], api.betas[0])
	}
	if oc, _ := b0["output_config"].(map[string]any); oc["effort"] != "medium" {
		t.Fatalf("effort: %v", b0["output_config"])
	}
	toolsJSON, _ := json.Marshal(b0["tools"])
	if !strings.Contains(string(toolsJSON), `"required":["text"]`) || !strings.Contains(string(toolsJSON), `"input_schema"`) {
		t.Fatalf("tools: %s", toolsJSON)
	}
	if api.apiKeys[0] != "sk-ant-uji" {
		t.Fatalf("API key tidak terkirim")
	}

	// Langkah 2: assistant diputar ulang APA ADANYA (blok thinking bertanda
	// tangan), hasil tool di satu pesan user.
	conv = append(conv,
		Message{Role: RoleAssistant, Content: comp.Reply, ToolCalls: comp.ToolCalls, Raw: comp.Raw, RawProvider: comp.RawProvider},
		Message{Role: RoleTool, ToolCallID: "toolu_1", Name: "time_now", Content: "2026-11-24 10:00:00 WIB"},
	)
	comp2, err := c.Complete(context.Background(), Request{Model: "claude-sonnet-5-5", Messages: conv, Tools: tools})
	if err != nil || comp2.Reply != "Sekarang pukul 10.00 WIB." || len(comp2.ToolCalls) != 0 || comp2.Raw != nil {
		t.Fatalf("langkah 2: %+v %v", comp2, err)
	}
	msgs := api.bodies[1]["messages"].([]any)
	if len(msgs) != 3 {
		t.Fatalf("jumlah pesan: %d", len(msgs))
	}
	asst, _ := json.Marshal(msgs[1])
	if !strings.Contains(string(asst), "SIG-RAHASIA-123") || !strings.Contains(string(asst), `"type":"thinking"`) || !strings.Contains(string(asst), `"id":"toolu_1"`) {
		t.Fatalf("assistant tidak diputar ulang utuh: %s", asst)
	}
	user2, _ := json.Marshal(msgs[2])
	if !strings.Contains(string(user2), `"tool_use_id":"toolu_1"`) || !strings.Contains(string(user2), "10:00") {
		t.Fatalf("tool_result: %s", user2)
	}
}

func TestAnthropicHaikuNoFallbackAndMerging(t *testing.T) {
	api := &fakeMessagesAPI{responses: []string{finalResp}}
	c := newTestAnthropic(t, api)
	conv := []Message{
		{Role: RoleAssistant, Content: "halo, ada yang bisa dibantu?"}, // riwayat terpotong diawali assistant
		{Role: RoleUser, Content: "satu"},
		{Role: RoleUser, Content: "dua"},
		{Role: RoleAssistant, ToolCalls: []ToolCall{{ID: "a", Name: "echo", Arguments: `{"text":"x"}`}, {ID: "b", Name: "echo", Arguments: `{}`}}},
		{Role: RoleTool, ToolCallID: "a", Name: "echo", Content: "x"},
		{Role: RoleTool, ToolCallID: "b", Name: "echo", Content: "error: argumen 'text' wajib diisi"},
	}
	if _, err := c.Complete(context.Background(), Request{Model: "claude-haiku-5-5", Messages: conv}); err != nil {
		t.Fatal(err)
	}
	b := api.bodies[0]
	if _, has := b["fallbacks"]; has || strings.Contains(api.betas[0], "server-side-fallback") {
		t.Fatal("Haiku 5.5 tidak mendukung fallback sisi server")
	}
	if oc, _ := b["output_config"].(map[string]any); oc["effort"] != "low" {
		t.Fatalf("effort haiku: %v", b["output_config"])
	}
	msgs := b["messages"].([]any)
	roles := []string{}
	for _, m := range msgs {
		roles = append(roles, m.(map[string]any)["role"].(string))
	}
	if strings.Join(roles, ",") != "user,assistant,user,assistant,user" {
		t.Fatalf("urutan peran: %v", roles)
	}
	merged, _ := json.Marshal(msgs[2])
	if !strings.Contains(string(merged), "satu") || !strings.Contains(string(merged), "dua") {
		t.Fatalf("pesan user beruntun tidak digabung: %s", merged)
	}
	results, _ := json.Marshal(msgs[4])
	if strings.Count(string(results), `"tool_result"`) != 2 || !strings.Contains(string(results), `"is_error":true`) {
		t.Fatalf("hasil tool harus satu pesan, error ditandai: %s", results)
	}
}

func TestAnthropicRefusal(t *testing.T) {
	api := &fakeMessagesAPI{responses: []string{`{"id":"m","type":"message","role":"assistant","model":"claude-opus-5-5",
	 "content":[],"stop_reason":"refusal","stop_sequence":null,
	 "stop_details":{"type":"refusal","category":"cyber","explanation":"x"},
	 "usage":{"input_tokens":10,"output_tokens":0,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}`}}
	c := newTestAnthropic(t, api)
	comp, err := c.Complete(context.Background(), Request{Model: "claude-opus-5-5", Prompt: "x"})
	if err != nil || !strings.Contains(comp.Reply, "ditolak") || !strings.Contains(comp.Reply, "cyber") {
		t.Fatalf("refusal: %+v %v", comp, err)
	}
	if oc, _ := api.bodies[0]["output_config"].(map[string]any); oc["effort"] != "high" {
		t.Fatalf("effort opus: %v", api.bodies[0]["output_config"])
	}
}

func TestAnthropicHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`))
	}))
	defer srv.Close()
	c := NewAnthropicClient("salah", option.WithBaseURL(srv.URL), option.WithMaxRetries(0))
	if _, err := c.Complete(context.Background(), Request{Model: "claude-haiku-5-5", Prompt: "x"}); err == nil || !strings.Contains(err.Error(), "anthropic") {
		t.Fatalf("401 harus error: %v", err)
	}
}

func TestClaudeRatesAndRoutes(t *testing.T) {
	if len(ClaudeRates(0)) != 0 {
		t.Fatal("tanpa kurs, tarif Claude harus kosong (fail-closed)")
	}
	r := ClaudeRates(16500)
	if r["claude-haiku-5-5"] != (Rate{InputPer1M: 1650, OutputPer1M: 8250}) || r["claude-opus-5-5"].OutputPer1M != 330000 {
		t.Fatalf("tarif: %+v", r)
	}

	routes := BuildRoutes(RouteOptions{LocalModel: false, Providers: []string{"anthropic", "vikey"}})
	if routes[0].Provider != "anthropic" || routes[0].Model != "claude-haiku-5-5" {
		t.Fatalf("tier 0 tanpa model lokal harus = tier 1: %+v", routes[0])
	}
	if routes[2].Model != "claude-sonnet-5-5" || routes[3].Model != "claude-opus-5-5" || routes[4].Model != "claude-fable-5-2" {
		t.Fatalf("model per tier: %+v", routes)
	}
	if len(routes[1].Fallback) != 1 || routes[1].Fallback[0].Provider != "vikey" || routes[1].Fallback[0].Model != "gpt-5.6-luna" {
		t.Fatalf("fallback: %+v", routes[1].Fallback)
	}
	local := BuildRoutes(RouteOptions{LocalModel: true, OllamaModel: "qwen3:1.7b", Providers: []string{"anthropic"}})
	if local[0].Provider != "ollama" || local[0].Model != "qwen3:1.7b" || len(local[1].Fallback) != 0 {
		t.Fatalf("route lokal: %+v", local)
	}
	if d := DefaultRoutes(""); d[0].Model != "qwen3:4b" || d[1].Provider != "vikey" || d[1].Fallback[0].Provider != "direct" {
		t.Fatalf("route bawaan berubah: %+v", d)
	}
}
