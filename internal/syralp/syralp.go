// Package syralp adalah klien baca-saja untuk API LP bot Syra
// (https://api.syraa.fun/lpbot/mcp/call).
//
// Keselamatan dijaga di KODE, bukan di prompt:
//   - hanya tool dalam daftar izin (allowlist) di bawah yang bisa dipanggil;
//     payout, withdraw, cashout, send-token, revoke, prepaid, bridge, swap,
//     open/close, dan semua tool yang menggerakkan dana TIDAK ada di daftar;
//   - parameter dibatasi per tool (kunci yang diizinkan, rentang nilai);
//   - token tidak pernah diterima dari model dan tidak pernah dikembalikan
//     ke model: token dibaca dari berkas/ENV milik pemilik dan disamarkan
//     dari semua keluaran dan galat.
package syralp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

// BaseURL bawaan API Syra.
const BaseURL = "https://api.syraa.fun"

const maxResponseBytes = 256 << 10

// ErrNotAllowed dikembalikan untuk tool di luar daftar izin.
var ErrNotAllowed = errors.New("tool Syra LP ini tidak diizinkan (hanya tool baca)")

// spec mendeskripsikan parameter yang diizinkan untuk satu tool baca.
type spec struct {
	// allowed: kunci parameter yang boleh dikirim.
	allowed map[string]validator
}

type validator func(v any) error

func intRange(min, max int) validator {
	return func(v any) error {
		f, ok := v.(float64)
		if !ok || f != float64(int(f)) || int(f) < min || int(f) > max {
			return fmt.Errorf("harus bilangan bulat %d–%d", min, max)
		}
		return nil
	}
}

func oneOf(vals ...string) validator {
	return func(v any) error {
		s, ok := v.(string)
		if ok {
			for _, x := range vals {
				if s == x {
					return nil
				}
			}
		}
		return fmt.Errorf("harus salah satu dari: %s", strings.Join(vals, ", "))
	}
}

func pubkey(v any) error {
	s, ok := v.(string)
	if !ok || len(s) < 32 || len(s) > 44 {
		return errors.New("harus alamat posisi (base58, 32–44 karakter)")
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return errors.New("alamat posisi hanya boleh huruf dan angka")
		}
	}
	return nil
}

// readOnly adalah SATU-SATUNYA daftar tool yang bisa dipanggil. Menambah
// tool yang menggerakkan dana harus lewat tool terpisah berisiko tinggi
// (selalu minta persetujuan), bukan dengan memperluas daftar ini.
//
// Catatan: lpbot-hot dengan sort "smart" bisa terkena paywall, jadi "smart"
// sengaja tidak diizinkan; nilai sort "volume"/"tvl_fee" terbukti di jurnal
// tetapi belum ada di dokumentasi resmi.
var readOnly = map[string]spec{
	"lpbot-status":      {allowed: map[string]validator{}},
	"lpbot-wallet":      {allowed: map[string]validator{}},
	"lpbot-link-status": {allowed: map[string]validator{}},
	"lpbot-autopilot":   {allowed: map[string]validator{}},
	"lpbot-positions": {allowed: map[string]validator{
		"status":         oneOf("open", "closed", "all"),
		"page":           intRange(1, 50),
		"pageSize":       intRange(1, 50),
		"positionPubkey": pubkey,
	}},
	"lpbot-hot": {allowed: map[string]validator{
		"limit":  intRange(1, 20),
		"window": oneOf("5m", "15m", "30m", "1h", "4h"),
		"sort":   oneOf("volume", "tvl_fee"),
		"quote":  oneOf("sol"),
	}},
	"lpbot-pnl": {allowed: map[string]validator{
		"period": oneOf("today", "week", "month", "all"),
	}},
}

// AllowedTools mengembalikan nama tool yang diizinkan (terurut).
func AllowedTools() []string {
	out := make([]string, 0, len(readOnly))
	for k := range readOnly {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// checkParams memeriksa params untuk tool; mengembalikan salinan aman.
func checkParams(tool string, params map[string]any) (map[string]any, error) {
	sp, ok := readOnly[tool]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrNotAllowed, tool)
	}
	out := map[string]any{}
	for k, v := range params {
		val, ok := sp.allowed[k]
		if !ok {
			return nil, fmt.Errorf("parameter %q tidak diizinkan untuk %s", k, tool)
		}
		if err := val(v); err != nil {
			return nil, fmt.Errorf("parameter %q: %w", k, err)
		}
		out[k] = v
	}
	return out, nil
}

// Client memanggil API Syra LP dengan token dari berkas/ENV pemilik.
type Client struct {
	base      string
	tokenFile string
	envToken  string
	http      *http.Client
}

// New membuat klien. tokenFile adalah berkas JSON {"lpMcpToken":"…"} (izin
// 600); envToken (opsional) menggantikan berkas bila terisi.
func New(tokenFile, envToken string) *Client {
	return &Client{base: BaseURL, tokenFile: tokenFile, envToken: envToken,
		http: noRedirect(&http.Client{Timeout: 40 * time.Second})}
}

// NewWithBase hanya untuk pengujian (server palsu).
func NewWithBase(base, tokenFile, envToken string, h *http.Client) *Client {
	if h == nil {
		h = &http.Client{Timeout: 40 * time.Second}
	}
	return &Client{base: strings.TrimRight(base, "/"), tokenFile: tokenFile, envToken: envToken, http: noRedirect(h)}
}

// errRedirect: Syra LP tidak pernah dialihkan. Go hanya membuang header
// bawaan (Authorization, Cookie) saat dialihkan ke domain lain — header
// X-Syra-Lp-Mcp-Token tetap ikut — jadi semua pengalihan ditolak agar token
// tidak bocor ke host lain.
var errRedirect = errors.New("pengalihan Syra LP tidak diizinkan")

func noRedirect(h *http.Client) *http.Client {
	c := *h
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return errRedirect }
	return &c
}

func (c *Client) token() (string, error) {
	if t := strings.TrimSpace(c.envToken); t != "" {
		return t, nil
	}
	if c.tokenFile == "" {
		return "", errors.New("token Syra LP belum diatur (berkas token atau IDNBOT_SYRA_LP_TOKEN)")
	}
	if st, err := os.Stat(c.tokenFile); err == nil && st.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("izin berkas token terlalu longgar (%o); jalankan: chmod 600 %s", st.Mode().Perm(), c.tokenFile)
	}
	data, err := os.ReadFile(c.tokenFile)
	if err != nil {
		return "", fmt.Errorf("berkas token tidak terbaca: %w", err)
	}
	var f struct {
		Token string `json:"lpMcpToken"`
	}
	if err := json.Unmarshal(data, &f); err != nil || strings.TrimSpace(f.Token) == "" {
		return "", errors.New("berkas token tidak valid (butuh JSON dengan kunci lpMcpToken)")
	}
	return strings.TrimSpace(f.Token), nil
}

// Call memanggil satu tool baca. Satu kali ulang bila gagal jaringan.
// Hasil berupa JSON ringkas dengan token disamarkan.
func (c *Client) Call(ctx context.Context, tool string, params map[string]any) (string, error) {
	safe, err := checkParams(tool, params)
	if err != nil {
		return "", err
	}
	tok, err := c.token()
	if err != nil {
		return "", err
	}
	body, _ := json.Marshal(map[string]any{"toolId": tool, "params": safe})

	var raw []byte
	var status int
	for attempt := 0; attempt < 2; attempt++ {
		raw, status, err = c.do(ctx, tok, body)
		if err == nil {
			break
		}
		if ctx.Err() != nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return "", errors.New(redact(err.Error(), tok))
	}
	out := redact(string(raw), tok)
	if status >= 400 {
		return "", fmt.Errorf("Syra LP membalas HTTP %d: %s", status, clip(out, 400))
	}
	var pretty bytes.Buffer
	if json.Indent(&pretty, []byte(out), "", " ") == nil {
		return pretty.String(), nil
	}
	return out, nil
}

func (c *Client) do(ctx context.Context, tok string, body []byte) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/lpbot/mcp/call", bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Syra-Lp-Mcp-Token", tok)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	return raw, resp.StatusCode, err
}

// redact menghapus token (dan nilai lpMcpToken apa pun) dari teks.
func redact(s, tok string) string {
	if tok != "" {
		s = strings.ReplaceAll(s, tok, "[token]")
	}
	return s
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
