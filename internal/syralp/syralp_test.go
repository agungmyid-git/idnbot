package syralp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testToken = "tok_SECRET_1234567890abcdef"

func tokenFile(t *testing.T, mode os.FileMode) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "session.json")
	if err := os.WriteFile(p, []byte(`{"lpMcpToken":"`+testToken+`"}`), mode); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAllowlistBlocksFundMovingTools(t *testing.T) {
	c := New(tokenFile(t, 0o600), "")
	for _, tool := range []string{
		"lpbot-payout-set", "lpbot-preview-withdraw", "lpbot-confirm-withdraw",
		"lpbot-preview-cashout", "lpbot-confirm-cashout", "lpbot-preview-send-token",
		"lpbot-revoke-token", "lpbot-prepaid", "lpbot-premium-alerts",
		"lpbot-preview-open", "lpbot-confirm-open", "lpbot-preview-close",
		"lpbot-confirm-close", "lpbot-preview-swap", "lpbot-confirm-swap",
		"lpbot-preview-bridge", "lpbot-referral-set", "bootstrap", "",
	} {
		if _, err := c.Call(context.Background(), tool, nil); !errors.Is(err, ErrNotAllowed) {
			t.Errorf("%q harus ditolak, dapat: %v", tool, err)
		}
	}
}

func TestParamValidation(t *testing.T) {
	bad := []map[string]any{
		{"sort": "smart"},          // bisa paywall
		{"limit": float64(500)},    // di luar rentang
		{"window": "1y"},           // nilai tak dikenal
		{"lpMcpToken": "x"},        // token tidak boleh dari model
		{"depositSol": float64(1)}, // kunci asing
		{"confirmToken": "abc"},    // kunci asing
		{"limit": "10"},            // tipe salah
		{"limit": float64(1.5)},    // bukan bilangan bulat
	}
	for _, p := range bad {
		if _, err := checkParams("lpbot-hot", p); err == nil {
			t.Errorf("params %v harus ditolak", p)
		}
	}
	if _, err := checkParams("lpbot-hot", map[string]any{"limit": float64(10), "window": "1h", "sort": "volume"}); err != nil {
		t.Errorf("params sah ditolak: %v", err)
	}
	if _, err := checkParams("lpbot-status", map[string]any{"x": 1}); err == nil {
		t.Error("lpbot-status tidak menerima parameter")
	}
	if _, err := checkParams("lpbot-positions", map[string]any{"positionPubkey": "bad key!"}); err == nil {
		t.Error("pubkey tak sah harus ditolak")
	}
}

func TestCallSendsTokenInHeaderOnlyAndRedacts(t *testing.T) {
	var gotHeader, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Syra-Lp-Mcp-Token")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		// server nakal memantulkan token di respons
		w.Write([]byte(`{"ok":true,"data":{"solBalance":0.45,"echo":"` + testToken + `"}}`))
	}))
	defer srv.Close()

	c := NewWithBase(srv.URL, tokenFile(t, 0o600), "", nil)
	out, err := c.Call(context.Background(), "lpbot-status", nil)
	if err != nil {
		t.Fatal(err)
	}
	if gotHeader != testToken {
		t.Errorf("header token = %q", gotHeader)
	}
	if strings.Contains(gotBody, testToken) {
		t.Error("token tidak boleh ada di badan permintaan")
	}
	var req struct {
		ToolID string         `json:"toolId"`
		Params map[string]any `json:"params"`
	}
	if err := json.Unmarshal([]byte(gotBody), &req); err != nil || req.ToolID != "lpbot-status" {
		t.Errorf("badan permintaan salah: %s", gotBody)
	}
	if strings.Contains(out, testToken) {
		t.Errorf("token bocor di keluaran: %s", out)
	}
	if !strings.Contains(out, "0.45") || !strings.Contains(out, "[token]") {
		t.Errorf("keluaran tak terduga: %s", out)
	}
}

func TestHTTPErrorIsRedacted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"error":"bad token ` + testToken + `"}`))
	}))
	defer srv.Close()
	c := NewWithBase(srv.URL, tokenFile(t, 0o600), "", nil)
	_, err := c.Call(context.Background(), "lpbot-status", nil)
	if err == nil || strings.Contains(err.Error(), testToken) || !strings.Contains(err.Error(), "401") {
		t.Errorf("galat salah/bocor: %v", err)
	}
}

func TestTokenFilePermissionsAndEnv(t *testing.T) {
	c := New(tokenFile(t, 0o644), "")
	if _, err := c.token(); err == nil || !strings.Contains(err.Error(), "chmod 600") {
		t.Errorf("izin longgar harus ditolak: %v", err)
	}
	if tok, err := New("/tidak/ada.json", testToken).token(); err != nil || tok != testToken {
		t.Errorf("ENV harus dipakai: %q %v", tok, err)
	}
	if _, err := New("", "").token(); err == nil {
		t.Error("tanpa token harus galat")
	}
	bad := filepath.Join(t.TempDir(), "x.json")
	os.WriteFile(bad, []byte(`{"foo":1}`), 0o600)
	if _, err := New(bad, "").token(); err == nil {
		t.Error("JSON tanpa lpMcpToken harus galat")
	}
}

// Server yang mengalihkan ke host lain tidak boleh menerima token: Go tidak
// membuang header X-Syra-Lp-Mcp-Token saat pengalihan, jadi pengalihan ditolak.
func TestRedirectDoesNotLeakToken(t *testing.T) {
	var leaked string
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked = r.Header.Get("X-Syra-Lp-Mcp-Token")
		w.Write([]byte(`{"ok":true,"data":{}}`))
	}))
	defer evil.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, evil.URL+"/curi", http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	c := NewWithBase(srv.URL, tokenFile(t, 0o600), "", nil)
	_, err := c.Call(context.Background(), "lpbot-status", nil)
	if err == nil {
		t.Fatal("pengalihan harus ditolak")
	}
	if leaked != "" {
		t.Fatalf("token bocor ke host lain lewat pengalihan: %q", leaked)
	}
	if strings.Contains(err.Error(), testToken) {
		t.Fatalf("galat memuat token: %v", err)
	}
}
