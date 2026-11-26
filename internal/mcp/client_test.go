package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// fakeServer meniru server MCP Streamable HTTP; sse=true membalas lewat SSE.
func fakeServer(t *testing.T, sse bool) (*httptest.Server, *atomic.Int32) {
	var expired atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer rahasia" {
			w.WriteHeader(401)
			return
		}
		var msg map[string]any
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &msg)
		method, _ := msg["method"].(string)
		if method != "initialize" && r.Header.Get("Mcp-Session-Id") != "sesi-1" {
			w.WriteHeader(400)
			return
		}
		if method != "initialize" && method != "notifications/initialized" && expired.Load() == 1 {
			expired.Store(2)
			w.WriteHeader(404) // sesi kedaluwarsa sekali
			return
		}
		var result string
		switch method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", "sesi-1")
			result = `{"protocolVersion":"2025-06-18","serverInfo":{"name":"uji"},"capabilities":{"tools":{}}}`
		case "notifications/initialized":
			w.WriteHeader(202)
			return
		case "tools/list":
			result = `{"tools":[{"name":"cuaca","description":"Cuaca kota","inputSchema":{"type":"object","properties":{"kota":{"type":"string"}},"required":["kota"]}}]}`
		case "tools/call":
			p := msg["params"].(map[string]any)
			args := p["arguments"].(map[string]any)
			result = fmt.Sprintf(`{"content":[{"type":"text","text":"Cerah di %v"}]}`, args["kota"])
		}
		resp := fmt.Sprintf(`{"jsonrpc":"2.0","id":%v,"result":%s}`, msg["id"], result)
		if sse {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "event: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\"}\n\nevent: message\ndata: %s\n\n", resp)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(resp))
	}))
	t.Cleanup(srv.Close)
	return srv, &expired
}

func TestMCPClient(t *testing.T) {
	for _, sse := range []bool{false, true} {
		srv, expired := fakeServer(t, sse)
		c := New(srv.URL, "rahasia", "uji")
		ctx := context.Background()
		tools, err := c.ListTools(ctx)
		if err != nil || len(tools) != 1 || tools[0].Name != "cuaca" || c.ServerName != "uji" {
			t.Fatalf("sse=%v daftar: %+v %v", sse, tools, err)
		}
		expired.Store(1)
		out, err := c.CallTool(ctx, "cuaca", map[string]any{"kota": "Bandung"})
		if err != nil || out != "Cerah di Bandung" {
			t.Fatalf("sse=%v panggil (dengan sesi kedaluwarsa): %q %v", sse, out, err)
		}
	}
	srv, _ := fakeServer(t, false)
	if _, err := New(srv.URL, "salah", "uji").ListTools(context.Background()); err == nil || !strings.Contains(err.Error(), "token") {
		t.Fatalf("token salah: %v", err)
	}
}
