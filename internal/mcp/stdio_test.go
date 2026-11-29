package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestHelperStdioServer berperan sebagai server MCP stdio tiruan bila
// dijalankan dengan MCP_FAKE=1 (dipanggil oleh TestStdioClient).
func TestHelperStdioServer(t *testing.T) {
	if os.Getenv("MCP_FAKE") != "1" {
		t.Skip("hanya sebagai proses pembantu")
	}
	in := bufio.NewScanner(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	fmt.Fprintln(os.Stderr, "server tiruan siap")
	for in.Scan() {
		var m struct {
			ID     any            `json:"id"`
			Method string         `json:"method"`
			Params map[string]any `json:"params"`
		}
		json.Unmarshal(in.Bytes(), &m)
		var res any
		switch m.Method {
		case "initialize":
			res = map[string]any{"protocolVersion": ProtocolVersion, "serverInfo": map[string]any{"name": "tiruan"}}
		case "tools/list":
			res = map[string]any{"tools": []map[string]any{{"name": "gema", "description": "mengulang teks", "inputSchema": map[string]any{"type": "object"}}}}
		case "tools/call":
			args, _ := m.Params["arguments"].(map[string]any)
			if args["mati"] == true {
				os.Exit(3)
			}
			res = map[string]any{"content": []map[string]any{{"type": "text", "text": fmt.Sprint("gema: ", args["teks"])}}}
		default:
			continue // notifikasi
		}
		fmt.Fprintln(out, `{"jsonrpc":"2.0","method":"notifications/message","params":{}}`) // harus diabaikan
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": res})
		out.Write(append(b, '\n'))
		out.Flush()
	}
	os.Exit(0)
}

func TestStdioClient(t *testing.T) {
	t.Setenv("MCP_FAKE", "1")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c, err := NewStdio(ctx, `"`+os.Args[0]+`" -test.run=TestHelperStdioServer`, nil, "uji")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	list, err := c.ListTools(ctx)
	if err != nil || len(list) != 1 || list[0].Name != "gema" || c.ServerName != "tiruan" {
		t.Fatalf("daftar tool: %+v %v", list, err)
	}
	out, err := c.CallTool(ctx, "gema", map[string]any{"teks": "halo"})
	if err != nil || !strings.Contains(out, "gema: halo") {
		t.Fatalf("panggil: %q %v", out, err)
	}
	// Proses mati di tengah panggilan → galat jelas; panggilan berikutnya menyalakan ulang.
	if _, err := c.CallTool(ctx, "gema", map[string]any{"mati": true}); err == nil {
		t.Fatal("proses mati harus galat")
	}
	out, err = c.CallTool(ctx, "gema", map[string]any{"teks": "lagi"})
	if err != nil || !strings.Contains(out, "gema: lagi") {
		t.Fatalf("setelah menyala ulang: %q %v", out, err)
	}
}

func TestSplitCommand(t *testing.T) {
	got, err := SplitCommand(`npx -y @modelcontextprotocol/server-filesystem "/home/saya/Dokumen Kerja" '/tmp'`)
	want := []string{"npx", "-y", "@modelcontextprotocol/server-filesystem", "/home/saya/Dokumen Kerja", "/tmp"}
	if err != nil || strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := SplitCommand(`npx "tidak ditutup`); err == nil {
		t.Fatal("kutip tidak ditutup harus galat")
	}
}
