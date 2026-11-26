package gateway

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/store"
)

func sampleConversation() []Message {
	return []Message{
		{Role: RoleUser, Content: "echo pong"},
		{Role: RoleAssistant, ToolCalls: []ToolCall{{ID: "c1", Name: "echo", Arguments: `{"text":"pong"}`}}},
		{Role: RoleTool, ToolCallID: "c1", Name: "echo", Content: "pong"},
	}
}

var echoDef = ToolDef{Name: "echo", Description: "gema", Parameters: map[string]any{
	"type": "object", "properties": map[string]any{"text": map[string]any{"type": "string"}}, "required": []string{"text"},
}}

// Klien OpenAI-compatible mengirim percakapan terstruktur: assistant dengan
// tool_calls, pesan tool dengan tool_call_id, dan schema argumen tool.
func TestOpenAISendsStructuredMessages(t *testing.T) {
	var got openAIChatRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Errorf("body tidak valid: %v", err)
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))
	}))
	defer srv.Close()
	c := NewOpenAICompatibleClient("t", srv.URL, "k")
	if _, err := c.Complete(context.Background(), Request{Model: "m", Messages: sampleConversation(), Tools: []ToolDef{echoDef, {Name: "time_now"}}}); err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 4 || got.Messages[0].Role != "system" {
		t.Fatalf("pesan: %+v", got.Messages)
	}
	asst, tool := got.Messages[2], got.Messages[3]
	if asst.Role != "assistant" || len(asst.ToolCalls) != 1 || asst.ToolCalls[0].ID != "c1" ||
		asst.ToolCalls[0].Type != "function" || asst.ToolCalls[0].Function.Arguments != `{"text":"pong"}` {
		t.Fatalf("assistant: %+v", asst)
	}
	if tool.Role != "tool" || tool.ToolCallID != "c1" || tool.Content != "pong" {
		t.Fatalf("tool: %+v", tool)
	}
	if len(got.Tools) != 2 || got.Tools[0].Function.Parameters["required"] == nil {
		t.Fatalf("tools: %+v", got.Tools)
	}
	if got.Tools[1].Function.Parameters["type"] != "object" {
		t.Fatalf("tool tanpa argumen harus diberi schema objek kosong: %+v", got.Tools[1])
	}
}

// Klien Ollama mengirim daftar tool (sebelumnya tidak pernah dikirim) dan
// percakapan terstruktur; tool call tanpa ID diberi ID unik.
func TestOllamaSendsToolsAndAssignsIDs(t *testing.T) {
	var raw map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &raw)
		w.Write([]byte(`{"message":{"content":"","tool_calls":[{"function":{"name":"echo","arguments":{"text":"a"}}},{"function":{"name":"time_now"}}]}}`))
	}))
	defer srv.Close()
	c := NewOllamaClient(srv.URL)
	comp, err := c.Complete(context.Background(), Request{Model: "m", Messages: sampleConversation(), Tools: []ToolDef{echoDef}})
	if err != nil {
		t.Fatal(err)
	}
	tools, _ := raw["tools"].([]any)
	if len(tools) != 1 {
		t.Fatalf("tools tidak dikirim ke Ollama: %v", raw["tools"])
	}
	msgs, _ := raw["messages"].([]any)
	if len(msgs) != 4 {
		t.Fatalf("pesan: %v", msgs)
	}
	asst := msgs[2].(map[string]any)
	tcs, _ := asst["tool_calls"].([]any)
	if len(tcs) != 1 {
		t.Fatalf("tool_calls assistant: %v", asst)
	}
	args := tcs[0].(map[string]any)["function"].(map[string]any)["arguments"]
	if m, ok := args.(map[string]any); !ok || m["text"] != "pong" {
		t.Fatalf("argumen Ollama harus objek: %v", args)
	}
	if msgs[3].(map[string]any)["tool_name"] != "echo" {
		t.Fatalf("pesan tool tanpa tool_name: %v", msgs[3])
	}
	if len(comp.ToolCalls) != 2 || comp.ToolCalls[0].ID == "" || comp.ToolCalls[0].ID == comp.ToolCalls[1].ID {
		t.Fatalf("ID tool call harus unik dan terisi: %+v", comp.ToolCalls)
	}
	if comp.ToolCalls[1].Arguments != "{}" {
		t.Fatalf("argumen kosong harus {}: %q", comp.ToolCalls[1].Arguments)
	}
}

// Redaksi PII berlaku untuk semua pesan percakapan ke provider non-lokal.
func TestGatewayRedactsMessages(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))
	}))
	defer srv.Close()
	reg := NewRegistry()
	reg.Register(NewOpenAICompatibleClient("vikey", srv.URL, "k"))
	gw := NewGateway(reg, map[int]TierRoute{1: {Provider: "vikey", Model: "m"}}, RateTable{"m": {}}, st, slog.Default())
	msgs := []Message{
		{Role: RoleUser, Content: "email saya budi@contoh.id"},
		{Role: RoleAssistant, ToolCalls: []ToolCall{{ID: "c1", Name: "echo", Arguments: `{"text":"0812345678901"}`}}},
		{Role: RoleTool, ToolCallID: "c1", Name: "echo", Content: "nomor 0812345678901"},
	}
	if _, err := gw.Complete(context.Background(), "t1", 1, Request{Messages: msgs}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body, "budi@contoh.id") || strings.Contains(body, "0812345678901") {
		t.Fatalf("PII bocor ke provider: %s", body)
	}
	if msgs[0].Content != "email saya budi@contoh.id" {
		t.Fatal("redaksi tidak boleh mengubah percakapan asli")
	}
}

func TestFlatten(t *testing.T) {
	got := Flatten(sampleConversation())
	want := "echo pong\n[memanggil tool echo]\nhasil tool echo: pong"
	if got != want {
		t.Fatalf("Flatten:\n%q\nwant\n%q", got, want)
	}
}

func TestOllamaEmbedder(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embed" {
			t.Errorf("path: %s", r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &got)
		w.Write([]byte(`{"model":"e","embeddings":[[0.1,0.2,0.3]]}`))
	}))
	defer srv.Close()
	e := NewOllamaEmbedder(srv.URL, "qwen3-embedding:0.6b")
	v, err := e.Embed(context.Background(), "halo")
	if err != nil || len(v) != 3 || v[2] != 0.3 {
		t.Fatalf("v=%v err=%v", v, err)
	}
	if got["model"] != "qwen3-embedding:0.6b" || got["input"] != "halo" {
		t.Fatalf("request: %v", got)
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Write([]byte(`{"error":"model not found"}`))
	}))
	defer bad.Close()
	if _, err := NewOllamaEmbedder(bad.URL, "x").Embed(context.Background(), "halo"); err == nil {
		t.Fatal("HTTP 404 harus error")
	}
}
