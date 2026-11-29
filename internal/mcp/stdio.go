package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Server MCP lewat stdio: IDNBot menjalankan programnya (mis. "npx -y
// @modelcontextprotocol/server-filesystem ~/Dokumen") dan bertukar pesan
// JSON-RPC per baris lewat stdin/stdout. Program dijalankan saat pertama
// dipakai, dihentikan bersama IDNBot, dan dinyalakan ulang otomatis bila mati.

// NewStdio membuat klien MCP untuk perintah lokal. ctx mengatur umur proses
// (IDNBot dimuat ulang → proses ikut berhenti).
func NewStdio(ctx context.Context, command string, env []string, version string) (*Client, error) {
	args, err := SplitCommand(command)
	if err != nil {
		return nil, err
	}
	if len(args) == 0 {
		return nil, errors.New("perintah server MCP kosong")
	}
	return &Client{URL: "stdio:" + args[0], Version: version, stdio: &stdioConn{ctx: ctx, args: args, env: env}}, nil
}

type stdioConn struct {
	ctx  context.Context
	args []string
	env  []string

	mu      sync.Mutex
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	pending map[string]chan rpcResp
	stderr  *tailBuffer
	done    chan struct{}
}

var errProcessExited = errors.New("program server MCP berhenti")

func (s *stdioConn) start() error {
	cmd := exec.CommandContext(s.ctx, s.args[0], s.args[1:]...)
	cmd.Env = append(os.Environ(), s.env...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	s.stderr = &tailBuffer{max: 2048}
	cmd.Stderr = s.stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("gagal menjalankan %q: %w", s.args[0], err)
	}
	s.cmd, s.stdin, s.pending, s.done = cmd, stdin, map[string]chan rpcResp{}, make(chan struct{})
	go s.read(stdout, s.done)
	return nil
}

func (s *stdioConn) read(r io.Reader, done chan struct{}) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	for sc.Scan() {
		line := sc.Bytes()
		var msg struct {
			rpcResp
			Method string `json:"method"`
		}
		if json.Unmarshal(line, &msg) != nil || msg.Method != "" || len(msg.ID) == 0 {
			continue // log/notifikasi/permintaan server: diabaikan
		}
		id := strings.Trim(string(msg.ID), `"`)
		s.mu.Lock()
		ch := s.pending[id]
		delete(s.pending, id)
		s.mu.Unlock()
		if ch != nil {
			ch <- msg.rpcResp
		}
	}
	s.cmd.Wait()
	s.mu.Lock()
	for id, ch := range s.pending {
		close(ch)
		delete(s.pending, id)
	}
	s.cmd, s.stdin = nil, nil
	s.mu.Unlock()
	close(done)
}

func (s *stdioConn) send(ctx context.Context, method string, params any, id int64) (json.RawMessage, error) {
	msg := map[string]any{"jsonrpc": "2.0", "method": method}
	if params != nil {
		msg["params"] = params
	}
	if id != 0 {
		msg["id"] = id
	}
	line, _ := json.Marshal(msg)
	s.mu.Lock()
	if s.cmd == nil {
		if method != "initialize" {
			s.mu.Unlock()
			return nil, errSessionExpired // proses mati → inisialisasi ulang (menyalakan lagi)
		}
		if err := s.start(); err != nil {
			s.mu.Unlock()
			return nil, err
		}
	}
	var ch chan rpcResp
	if id != 0 {
		ch = make(chan rpcResp, 1)
		s.pending[fmt.Sprint(id)] = ch
	}
	_, err := s.stdin.Write(append(line, '\n'))
	stderr := s.stderr
	s.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", errProcessExited, stderr.String())
	}
	if id == 0 {
		return nil, nil
	}
	select {
	case r, ok := <-ch:
		if !ok {
			return nil, fmt.Errorf("%w: %s", errProcessExited, stderr.String())
		}
		if r.Error != nil {
			return nil, fmt.Errorf("MCP %s: %s (kode %d)", method, r.Error.Message, r.Error.Code)
		}
		return r.Result, nil
	case <-ctx.Done():
		s.mu.Lock()
		delete(s.pending, fmt.Sprint(id))
		s.mu.Unlock()
		return nil, ctx.Err()
	case <-time.After(120 * time.Second):
		return nil, fmt.Errorf("server MCP tidak menjawab %s", method)
	}
}

// Close menghentikan program server.
func (c *Client) Close() {
	if c.stdio == nil {
		return
	}
	c.stdio.mu.Lock()
	cmd, stdin := c.stdio.cmd, c.stdio.stdin
	c.stdio.mu.Unlock()
	if stdin != nil {
		stdin.Close()
	}
	if cmd != nil && cmd.Process != nil {
		cmd.Process.Kill()
	}
}

// SplitCommand memecah baris perintah (tanda kutip "…" dan '…' didukung).
func SplitCommand(s string) ([]string, error) {
	var out []string
	var cur strings.Builder
	var quote rune
	has := false
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote, has = r, true
		case r == ' ' || r == '\t':
			if has || cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteRune(r)
		}
	}
	if quote != 0 {
		return nil, errors.New("tanda kutip pada perintah tidak ditutup")
	}
	if has || cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out, nil
}

// tailBuffer menyimpan bagian akhir keluaran stderr (untuk pesan galat).
type tailBuffer struct {
	mu  sync.Mutex
	b   []byte
	max int
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if len(t.b) > t.max {
		t.b = t.b[len(t.b)-t.max:]
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	if t == nil {
		return ""
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(string(t.b))
}
