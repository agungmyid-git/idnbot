package channel

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

// WhatsApp adalah kanal WhatsApp resmi (Cloud API dari Meta) — cukup HTTP:
// Meta mengirim pesan masuk ke webhook IDNBot, balasan dikirim lewat Graph
// API. Butuh alamat HTTPS publik (mis. domain lewat Cloudflare Tunnel).
// Saat ini pesan teks saja.
type WhatsApp struct {
	token, phoneID, verify, appSecret string
	allow                             []string // urutan dijaga: nomor pertama = pemilik
	allowSet                          map[string]bool
	baseURL                           string
	client                            *http.Client
	log                               *slog.Logger
	// Handler menerima pesan masuk yang lolos verifikasi & allowlist.
	Handler func(ctx context.Context, msg Message)

	mu   sync.Mutex
	seen map[string]time.Time // ID pesan yang sudah diproses (Meta bisa mengirim ulang)
}

// WhatsAppConfig adalah pengaturan kanal WhatsApp.
type WhatsAppConfig struct {
	Token, PhoneID, VerifyToken, AppSecret string
	Allow                                  []string // nomor (format internasional, tanpa +)
}

// NewWhatsApp membuat kanal WhatsApp. AppSecret wajib: tanpa tanda tangan,
// siapa pun bisa mengirim pesan palsu atas nama nomormu.
func NewWhatsApp(c WhatsAppConfig, log *slog.Logger) (*WhatsApp, error) {
	if c.Token == "" || c.PhoneID == "" || c.AppSecret == "" || c.VerifyToken == "" {
		return nil, errors.New("WhatsApp butuh access token, phone number ID, app secret, dan verify token")
	}
	w := &WhatsApp{token: c.Token, phoneID: c.PhoneID, verify: c.VerifyToken, appSecret: c.AppSecret,
		allowSet: map[string]bool{}, baseURL: "https://graph.facebook.com/v21.0",
		client: &http.Client{Timeout: 30 * time.Second}, log: log, seen: map[string]time.Time{}}
	for _, n := range c.Allow {
		if n = NormalizePhone(n); n != "" && !w.allowSet[n] {
			w.allow = append(w.allow, n)
			w.allowSet[n] = true
		}
	}
	if len(w.allow) == 0 {
		return nil, errors.New("isi minimal satu nomor WhatsApp yang diizinkan (nomor pertama = pemilik)")
	}
	return w, nil
}

// NormalizePhone menyeragamkan nomor: hanya angka, awalan 0 → 62.
func NormalizePhone(n string) string {
	var b strings.Builder
	for _, r := range n {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	s := b.String()
	if strings.HasPrefix(s, "0") {
		s = "62" + s[1:]
	}
	return s
}

// SetAPIBase mengganti alamat Graph API (pengujian).
func (w *WhatsApp) SetAPIBase(u string) { w.baseURL = strings.TrimRight(u, "/") }

func (w *WhatsApp) Name() string   { return "whatsapp" }
func (w *WhatsApp) SelfID() string { return w.allow[0] }

// Send mengirim pesan teks (dipotong per 4.000 karakter).
func (w *WhatsApp) Send(ctx context.Context, to, text string) error {
	for _, part := range splitText(text, 4000) { // dari telegram.go
		body, _ := json.Marshal(map[string]any{"messaging_product": "whatsapp", "to": to, "type": "text",
			"text": map[string]any{"body": part, "preview_url": false}})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.baseURL+"/"+w.phoneID+"/messages", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+w.token)
		resp, err := w.client.Do(req)
		if err != nil {
			return err
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			var e struct {
				Error struct{ Message string } `json:"error"`
			}
			json.Unmarshal(raw, &e)
			return fmt.Errorf("WhatsApp HTTP %d: %s", resp.StatusCode, e.Error.Message)
		}
	}
	return nil
}

// ServeHTTP melayani webhook: GET = verifikasi pendaftaran, POST = pesan masuk.
func (w *WhatsApp) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		q := r.URL.Query()
		if q.Get("hub.mode") == "subscribe" && subtle.ConstantTimeCompare([]byte(q.Get("hub.verify_token")), []byte(w.verify)) == 1 {
			rw.Write([]byte(q.Get("hub.challenge")))
			return
		}
		http.Error(rw, "verifikasi gagal", http.StatusForbidden)
	case http.MethodPost:
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(rw, "isi tidak terbaca", http.StatusBadRequest)
			return
		}
		if !w.validSignature(body, r.Header.Get("X-Hub-Signature-256")) {
			w.log.Warn("webhook WhatsApp dengan tanda tangan tidak sah ditolak")
			http.Error(rw, "tanda tangan tidak sah", http.StatusUnauthorized)
			return
		}
		rw.WriteHeader(http.StatusOK) // balas cepat; Meta mengirim ulang bila lambat
		w.dispatch(body)
	default:
		http.Error(rw, "metode tidak didukung", http.StatusMethodNotAllowed)
	}
}

func (w *WhatsApp) validSignature(body []byte, header string) bool {
	sig, ok := strings.CutPrefix(header, "sha256=")
	if !ok {
		return false
	}
	m := hmac.New(sha256.New, []byte(w.appSecret))
	m.Write(body)
	return hmac.Equal([]byte(sig), []byte(hex.EncodeToString(m.Sum(nil))))
}

type waPayload struct {
	Entry []struct {
		Changes []struct {
			Value struct {
				Messages []struct {
					ID   string `json:"id"`
					From string `json:"from"`
					Type string `json:"type"`
					Text struct {
						Body string `json:"body"`
					} `json:"text"`
				} `json:"messages"`
			} `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

func (w *WhatsApp) dispatch(body []byte) {
	var p waPayload
	if json.Unmarshal(body, &p) != nil {
		return
	}
	for _, e := range p.Entry {
		for _, c := range e.Changes {
			for _, m := range c.Value.Messages {
				from := NormalizePhone(m.From)
				if !w.allowSet[from] {
					w.log.Info("pesan WhatsApp diabaikan (nomor tidak diizinkan)", "from", from)
					continue
				}
				if w.duplicate(m.ID) {
					continue
				}
				ctx := context.Background()
				if m.Type != "text" {
					go w.Send(ctx, from, "Saat ini IDNBot di WhatsApp baru menerima pesan teks. Untuk foto, suara, dan berkas, pakai Telegram atau dashboard.")
					continue
				}
				text := strings.TrimSpace(m.Text.Body)
				if text == "" || w.Handler == nil {
					continue
				}
				go w.Handler(ctx, Message{Channel: "whatsapp", From: from, Text: text, IsSelf: true})
			}
		}
	}
}

func (w *WhatsApp) duplicate(id string) bool {
	if id == "" {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.seen[id]; ok {
		return true
	}
	now := time.Now()
	if len(w.seen) > 1000 {
		for k, t := range w.seen {
			if now.Sub(t) > time.Hour {
				delete(w.seen, k)
			}
		}
	}
	w.seen[id] = now
	return false
}
