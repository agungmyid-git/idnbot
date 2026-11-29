package channel

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func waSign(secret, body string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(m.Sum(nil))
}

func TestWhatsApp(t *testing.T) {
	var mu sync.Mutex
	var sent []string
	graph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/PHONE1/messages" || r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(401)
			return
		}
		mu.Lock()
		sent = append(sent, string(b))
		mu.Unlock()
		w.Write([]byte(`{"messages":[{"id":"x"}]}`))
	}))
	defer graph.Close()
	if _, err := NewWhatsApp(WhatsAppConfig{Token: "tok", PhoneID: "PHONE1", VerifyToken: "v"}, slog.Default()); err == nil {
		t.Fatal("tanpa app secret harus ditolak")
	}
	wa, err := NewWhatsApp(WhatsAppConfig{Token: "tok", PhoneID: "PHONE1", VerifyToken: "verif", AppSecret: "rahasia", Allow: []string{"0812-3456-7890", "6289900000000"}}, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	wa.SetAPIBase(graph.URL)
	if wa.SelfID() != "6281234567890" {
		t.Fatalf("pemilik: %s", wa.SelfID())
	}
	var got []Message
	done := make(chan struct{}, 4)
	wa.Handler = func(ctx context.Context, m Message) { mu.Lock(); got = append(got, m); mu.Unlock(); done <- struct{}{} }

	// Verifikasi webhook.
	rec := httptest.NewRecorder()
	wa.ServeHTTP(rec, httptest.NewRequest("GET", "/wa/webhook?hub.mode=subscribe&hub.verify_token=verif&hub.challenge=12345", nil))
	if rec.Body.String() != "12345" {
		t.Fatalf("verifikasi: %d %q", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	wa.ServeHTTP(rec, httptest.NewRequest("GET", "/wa/webhook?hub.mode=subscribe&hub.verify_token=salah&hub.challenge=1", nil))
	if rec.Code != 403 {
		t.Fatalf("verify token salah: %d", rec.Code)
	}
	post := func(body, sig string) int {
		r := httptest.NewRequest("POST", "/wa/webhook", strings.NewReader(body))
		r.Header.Set("X-Hub-Signature-256", sig)
		rec := httptest.NewRecorder()
		wa.ServeHTTP(rec, r)
		return rec.Code
	}
	msg := `{"entry":[{"changes":[{"value":{"messages":[{"id":"wamid.1","from":"6281234567890","type":"text","text":{"body":"halo IDNBot"}},{"id":"wamid.2","from":"6280000000000","type":"text","text":{"body":"saya orang asing"}}]}}]}]}`
	if c := post(msg, waSign("salah", msg)); c != 401 {
		t.Fatalf("tanda tangan palsu: %d", c)
	}
	if c := post(msg, waSign("rahasia", msg)); c != 200 {
		t.Fatalf("pesan sah: %d", c)
	}
	post(msg, waSign("rahasia", msg)) // dikirim ulang oleh Meta → diabaikan
	<-done
	mu.Lock()
	if len(got) != 1 || got[0].From != "6281234567890" || got[0].Text != "halo IDNBot" || got[0].Channel != "whatsapp" {
		t.Fatalf("pesan masuk: %+v", got)
	}
	mu.Unlock()
	if err := wa.Send(context.Background(), "6281234567890", "jawaban"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(sent) != 1 || !strings.Contains(sent[0], `"body":"jawaban"`) || !strings.Contains(sent[0], `"messaging_product":"whatsapp"`) {
		t.Fatalf("kirim: %v", sent)
	}
}
