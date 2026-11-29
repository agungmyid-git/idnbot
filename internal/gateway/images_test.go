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

func TestOpenAIImagesAndFallback(t *testing.T) {
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		if strings.Contains(string(b), "image_url") {
			w.WriteHeader(400)
			w.Write([]byte(`{"error":{"message":"model ini tidak mendukung gambar"}}`))
			return
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))
	}))
	defer srv.Close()
	st, _ := store.Open(":memory:")
	defer st.Close()
	reg := NewRegistry()
	reg.Register(NewOpenAICompatibleClient("or", srv.URL, "k"))
	gw := NewGateway(reg, map[int]TierRoute{1: {Provider: "or", Model: "m"}}, RateTable{"m": {}}, st, slog.Default())
	img := Image{MIME: "image/jpeg", Data: []byte{0xFF, 0xD8, 0xFF}}
	comp, err := gw.Complete(context.Background(), "t1", 1, Request{Messages: []Message{{Role: RoleUser, Content: "apa ini?", Images: []Image{img}}}})
	if err != nil || comp.Reply != "ok" || len(bodies) != 2 {
		t.Fatalf("cadangan tanpa gambar: %v %+v %d", err, comp, len(bodies))
	}
	var first struct {
		Messages []struct {
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	json.Unmarshal([]byte(bodies[0]), &first)
	if !strings.Contains(string(first.Messages[1].Content), `"type":"image_url"`) || !strings.Contains(string(first.Messages[1].Content), "data:image/jpeg;base64,/9j/") {
		t.Fatalf("format gambar OpenAI: %s", first.Messages[1].Content)
	}
	if !strings.Contains(bodies[1], "tidak bisa dibaca model ini") || strings.Contains(bodies[1], "image_url") {
		t.Fatalf("percobaan kedua: %s", bodies[1])
	}
}

func TestAnthropicAndOllamaImages(t *testing.T) {
	img := Image{MIME: "image/png", Data: []byte{0x89, 'P', 'N', 'G'}}
	out, err := toAnthropicMessages([]Message{{Role: RoleUser, Content: "apa ini?", Images: []Image{img}}})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(out)
	if !strings.Contains(string(b), `"type":"image"`) || !strings.Contains(string(b), `"media_type":"image/png"`) || !strings.Contains(string(b), "apa ini?") {
		t.Fatalf("anthropic: %s", b)
	}
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = string(b)
		w.Write([]byte(`{"message":{"content":"ok"},"done":true}`))
	}))
	defer srv.Close()
	if _, err := NewOllamaClient(srv.URL).Complete(context.Background(), Request{Model: "gemma3", Messages: []Message{{Role: RoleUser, Content: "x", Images: []Image{img}}}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"images":["iVBORw=="]`) {
		t.Fatalf("ollama: %s", got)
	}
}

func TestPDFAttachmentFormats(t *testing.T) {
	doc := Image{MIME: "application/pdf", Data: []byte("%PDF-1.4")}
	out, err := toAnthropicMessages([]Message{{Role: RoleUser, Content: "ringkas", Images: []Image{doc}}})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(out)
	if !strings.Contains(string(b), `"type":"document"`) || !strings.Contains(string(b), `"media_type":"application/pdf"`) {
		t.Fatalf("anthropic pdf: %s", b)
	}
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bb, _ := io.ReadAll(r.Body)
		got = string(bb)
		w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer srv.Close()
	if _, err := NewOpenAICompatibleClient("or", srv.URL, "k").Complete(context.Background(), Request{Model: "m", Messages: []Message{{Role: RoleUser, Content: "x", Images: []Image{doc}}}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"type":"file"`) || !strings.Contains(got, `data:application/pdf;base64,`) {
		t.Fatalf("openai pdf: %s", got)
	}
}
