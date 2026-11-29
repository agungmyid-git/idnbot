// Package mcp adalah klien Model Context Protocol (transport Streamable
// HTTP): inisialisasi sesi, daftar tool, dan memanggil tool server MCP.
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ProtocolVersion yang diminta saat inisialisasi.
const ProtocolVersion = "2025-06-18"

// Tool adalah satu tool yang ditawarkan server MCP.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// Client terhubung ke satu server MCP.
type Client struct {
	URL     string
	Token   string // dikirim sebagai Authorization: Bearer (opsional)
	Version string // versi IDNBot untuk clientInfo
	HTTP    *http.Client

	mu         sync.Mutex
	session    string
	protocol   string
	ready      bool
	nextID     atomic.Int64
	ServerName string
	// stdio: server dijalankan sebagai program lokal (nil = HTTP).
	stdio *stdioConn
}

// New membuat klien MCP.
func New(url, token, version string) *Client {
	return &Client{URL: strings.TrimSpace(url), Token: strings.TrimSpace(token), Version: version,
		HTTP: &http.Client{Timeout: 90 * time.Second}}
}

type rpcResp struct {
	ID     json.RawMessage `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

var errSessionExpired = errors.New("sesi MCP kedaluwarsa")

// post mengirim satu pesan JSON-RPC. Untuk request (id != 0) membaca
// balasan JSON atau aliran SSE hingga respons ber-id sama ditemukan.
func (c *Client) post(ctx context.Context, method string, params any, id int64) (json.RawMessage, error) {
	if c.stdio != nil {
		return c.stdio.send(ctx, method, params, id)
	}
	msg := map[string]any{"jsonrpc": "2.0", "method": method}
	if params != nil {
		msg["params"] = params
	}
	if id != 0 {
		msg["id"] = id
	}
	body, _ := json.Marshal(msg)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	c.mu.Lock()
	if c.session != "" {
		req.Header.Set("Mcp-Session-Id", c.session)
	}
	if c.protocol != "" {
		req.Header.Set("MCP-Protocol-Version", c.protocol)
	}
	c.mu.Unlock()
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if s := resp.Header.Get("Mcp-Session-Id"); s != "" {
		c.mu.Lock()
		c.session = s
		c.mu.Unlock()
	}
	switch {
	case resp.StatusCode == http.StatusNotFound && c.session != "":
		return nil, errSessionExpired
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return nil, fmt.Errorf("server MCP menolak akses (HTTP %d) — periksa token", resp.StatusCode)
	case resp.StatusCode == http.StatusAccepted:
		return nil, nil
	case resp.StatusCode >= 300:
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return nil, fmt.Errorf("server MCP HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	if id == 0 {
		return nil, nil
	}
	want := fmt.Sprint(id)
	match := func(data []byte) (json.RawMessage, bool, error) {
		var r rpcResp
		if json.Unmarshal(data, &r) != nil || strings.Trim(string(r.ID), `"`) != want {
			return nil, false, nil
		}
		if r.Error != nil {
			return nil, true, fmt.Errorf("MCP %s: %s (kode %d)", method, r.Error.Message, r.Error.Code)
		}
		return r.Result, true, nil
	}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		sc := bufio.NewScanner(io.LimitReader(resp.Body, 16<<20))
		sc.Buffer(make([]byte, 64<<10), 8<<20)
		var data bytes.Buffer
		for sc.Scan() {
			line := sc.Text()
			switch {
			case strings.HasPrefix(line, "data:"):
				data.WriteString(strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " "))
			case line == "":
				if data.Len() > 0 {
					if res, ok, err := match(data.Bytes()); ok {
						return res, err
					}
					data.Reset()
				}
			}
		}
		if data.Len() > 0 {
			if res, ok, err := match(data.Bytes()); ok {
				return res, err
			}
		}
		return nil, fmt.Errorf("MCP %s: tidak ada balasan dari server", method)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	if res, ok, err := match(raw); ok {
		return res, err
	}
	return nil, fmt.Errorf("MCP %s: balasan tidak dikenali", method)
}

// Initialize membuka sesi MCP.
func (c *Client) Initialize(ctx context.Context) error {
	c.mu.Lock()
	c.session, c.protocol, c.ready = "", "", false
	c.mu.Unlock()
	res, err := c.post(ctx, "initialize", map[string]any{
		"protocolVersion": ProtocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "IDNBot", "version": c.Version},
	}, c.nextID.Add(1))
	if err != nil {
		return err
	}
	var init struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name string `json:"name"`
		} `json:"serverInfo"`
	}
	json.Unmarshal(res, &init)
	c.mu.Lock()
	c.protocol = init.ProtocolVersion
	if c.protocol == "" {
		c.protocol = ProtocolVersion
	}
	c.ServerName = init.ServerInfo.Name
	c.mu.Unlock()
	if _, err := c.post(ctx, "notifications/initialized", nil, 0); err != nil {
		return err
	}
	c.mu.Lock()
	c.ready = true
	c.mu.Unlock()
	return nil
}

// call memanggil method; sesi dibuka (ulang) bila perlu.
func (c *Client) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	ready := c.ready
	c.mu.Unlock()
	if !ready {
		if err := c.Initialize(ctx); err != nil {
			return nil, err
		}
	}
	res, err := c.post(ctx, method, params, c.nextID.Add(1))
	if errors.Is(err, errSessionExpired) {
		if err := c.Initialize(ctx); err != nil {
			return nil, err
		}
		res, err = c.post(ctx, method, params, c.nextID.Add(1))
	}
	return res, err
}

// ListTools mengambil semua tool server (mengikuti halaman/cursor).
func (c *Client) ListTools(ctx context.Context) ([]Tool, error) {
	var all []Tool
	cursor := ""
	for page := 0; page < 20; page++ {
		var params any
		if cursor != "" {
			params = map[string]any{"cursor": cursor}
		}
		res, err := c.call(ctx, "tools/list", params)
		if err != nil {
			return nil, err
		}
		var out struct {
			Tools      []Tool `json:"tools"`
			NextCursor string `json:"nextCursor"`
		}
		if err := json.Unmarshal(res, &out); err != nil {
			return nil, fmt.Errorf("daftar tool MCP tidak valid: %w", err)
		}
		all = append(all, out.Tools...)
		if out.NextCursor == "" {
			break
		}
		cursor = out.NextCursor
	}
	return all, nil
}

// CallTool menjalankan tool dan mengembalikan teks hasilnya.
func (c *Client) CallTool(ctx context.Context, name string, args map[string]any) (string, error) {
	if args == nil {
		args = map[string]any{}
	}
	res, err := c.call(ctx, "tools/call", map[string]any{"name": name, "arguments": args})
	if err != nil {
		return "", err
	}
	var out struct {
		Content []struct {
			Type     string `json:"type"`
			Text     string `json:"text"`
			MimeType string `json:"mimeType"`
			Resource *struct {
				URI  string `json:"uri"`
				Text string `json:"text"`
			} `json:"resource"`
		} `json:"content"`
		StructuredContent json.RawMessage `json:"structuredContent"`
		IsError           bool            `json:"isError"`
	}
	if err := json.Unmarshal(res, &out); err != nil {
		return "", fmt.Errorf("hasil tool MCP tidak valid: %w", err)
	}
	var b strings.Builder
	for _, c := range out.Content {
		switch c.Type {
		case "text":
			b.WriteString(c.Text + "\n")
		case "resource":
			if c.Resource != nil {
				fmt.Fprintf(&b, "[resource %s]\n%s\n", c.Resource.URI, c.Resource.Text)
			}
		default:
			fmt.Fprintf(&b, "[konten %s %s tidak ditampilkan]\n", c.Type, c.MimeType)
		}
	}
	if b.Len() == 0 && len(out.StructuredContent) > 0 {
		b.Write(out.StructuredContent)
	}
	text := strings.TrimSpace(b.String())
	if out.IsError {
		return "", fmt.Errorf("tool MCP gagal: %s", text)
	}
	return text, nil
}
