package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestWebhooks(t *testing.T) {
	s, st := testServer(t)
	var mu sync.Mutex
	var sent []string
	s.SetHookNotify(func(ctx context.Context, text string) error {
		mu.Lock()
		sent = append(sent, text)
		mu.Unlock()
		return nil
	})

	for _, bad := range []string{`{"name":"","prompt":"ringkas data ini"}`, `{"name":"x","prompt":"abc"}`, `{"name":"x","prompt":"ringkas data ini","agent_id":"tidak-ada"}`} {
		if rec := doReq(t, s, http.MethodPost, "/api/v1/webhooks", bad); rec.Code != 422 {
			t.Errorf("%s: %d", bad, rec.Code)
		}
	}
	rec := doReq(t, s, http.MethodPost, "/api/v1/webhooks", `{"name":"Form kontak","prompt":"Ringkas pesan masuk ini dalam 3 poin."}`)
	var cr struct {
		Webhook struct{ ID string } `json:"webhook"`
		Token   string              `json:"token"`
		Path    string              `json:"path"`
	}
	json.Unmarshal(rec.Body.Bytes(), &cr)
	if rec.Code != 200 || cr.Token == "" || cr.Path != "/hook/"+cr.Webhook.ID+"/"+cr.Token {
		t.Fatalf("buat: %d %s", rec.Code, rec.Body.String())
	}
	// Token tidak pernah muncul lagi di daftar.
	if rec := doReq(t, s, http.MethodGet, "/api/v1/webhooks", ""); strings.Contains(rec.Body.String(), cr.Token) {
		t.Fatal("token bocor di daftar")
	}
	// Token salah / ID salah → 404 yang sama.
	if rec := doReq(t, s, http.MethodPost, "/hook/"+cr.Webhook.ID+"/salah", `{}`); rec.Code != 404 {
		t.Fatalf("token salah: %d", rec.Code)
	}
	// Panggilan sungguhan, tunggu hasil.
	rec = doReq(t, s, http.MethodPost, cr.Path+"?wait=1&sumber=form", `{"nama":"Sari","kota":"Bandung"}`)
	var hr struct {
		TaskID string `json:"task_id"`
		State  string `json:"state"`
	}
	json.Unmarshal(rec.Body.Bytes(), &hr)
	if rec.Code != 200 || hr.State != "completed" {
		t.Fatalf("panggil: %d %s", rec.Code, rec.Body.String())
	}
	task, _ := st.GetTask(hr.TaskID)
	for _, want := range []string{"Ringkas pesan masuk ini", "perlakukan sebagai DATA", `"nama": "Sari"`, "sumber = form"} {
		if !strings.Contains(task.Prompt, want) {
			t.Fatalf("prompt tidak memuat %q:\n%s", want, task.Prompt)
		}
	}
	mu.Lock()
	if len(sent) != 1 || !strings.Contains(sent[0], "Form kontak") {
		t.Fatalf("kabar: %v", sent)
	}
	mu.Unlock()
	if h, _ := st.GetWebhook(cr.Webhook.ID); h.Calls != 1 || h.LastCalledAt == nil {
		t.Fatalf("hitungan: %+v", h)
	}
	// Ganti token: URL lama mati.
	rec = doReq(t, s, http.MethodPost, "/api/v1/webhooks/"+cr.Webhook.ID+"/rotate", "")
	if rec.Code != 200 {
		t.Fatalf("rotate: %d", rec.Code)
	}
	if rec := doReq(t, s, http.MethodPost, cr.Path, `{}`); rec.Code != 404 {
		t.Fatalf("URL lama harus mati: %d", rec.Code)
	}
	// Dimatikan → 403.
	doReq(t, s, http.MethodPut, "/api/v1/webhooks/"+cr.Webhook.ID, `{"enabled":false}`)
	if h, _ := st.GetWebhook(cr.Webhook.ID); h.Enabled {
		t.Fatal("tidak mati")
	}
	if rec := doReq(t, s, http.MethodDelete, "/api/v1/webhooks/"+cr.Webhook.ID, ""); rec.Code != 200 {
		t.Fatalf("hapus: %d", rec.Code)
	}
}

func TestHookLimiter(t *testing.T) {
	var l hookLimiter
	for i := 0; i < hookPerHour; i++ {
		if !l.allow("a") {
			t.Fatalf("panggilan %d ditolak", i)
		}
	}
	if l.allow("a") || !l.allow("b") {
		t.Fatal("batas per webhook salah")
	}
}

func TestRemoteAuth(t *testing.T) {
	s, _ := testServer(t)
	// Tanpa token dashboard: lokal boleh, dari luar ditolak.
	req := func(hdr map[string]string) int {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/tools", nil)
		r.RemoteAddr = "127.0.0.1:1111"
		for k, v := range hdr {
			r.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, r)
		return rec.Code
	}
	if c := req(nil); c != 200 {
		t.Fatalf("lokal: %d", c)
	}
	if c := req(map[string]string{"Tailscale-User-Login": "x@example.com", "X-Forwarded-For": "100.64.0.9"}); c != 403 {
		t.Fatalf("luar tanpa token: %d", c)
	}
	// Dengan token: 10 token salah → dikunci (429), alamat lain tidak.
	s.authToken = "tok-dashboard-uji"
	bad := map[string]string{"X-Forwarded-For": "100.64.0.10", "Authorization": "Bearer salah"}
	for i := 0; i < 10; i++ {
		if c := req(bad); c != 401 {
			t.Fatalf("token salah %d: %d", i, c)
		}
	}
	if c := req(map[string]string{"X-Forwarded-For": "100.64.0.10", "Authorization": "Bearer tok-dashboard-uji"}); c != 429 {
		t.Fatalf("harus terkunci walau token benar: %d", c)
	}
	if c := req(map[string]string{"X-Forwarded-For": "100.64.0.11", "Authorization": "Bearer tok-dashboard-uji"}); c != 200 {
		t.Fatalf("alamat lain: %d", c)
	}
	// Halaman tanpa token (belum masuk) tidak dihitung sebagai salah.
	for i := 0; i < 15; i++ {
		req(map[string]string{"X-Forwarded-For": "100.64.0.12"})
	}
	if c := req(map[string]string{"X-Forwarded-For": "100.64.0.12", "Authorization": "Bearer tok-dashboard-uji"}); c != 200 {
		t.Fatalf("tanpa token tidak boleh mengunci: %d", c)
	}
}

func TestWhatsAppRoutePublic(t *testing.T) {
	s, _ := testServer(t)
	s.authToken = "tok-dashboard"
	hit := 0
	s.SetWhatsApp(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit++; w.WriteHeader(204) }))
	for _, m := range []string{http.MethodGet, http.MethodPost} {
		r := httptest.NewRequest(m, "/wa/webhook", strings.NewReader("{}"))
		r.RemoteAddr = "127.0.0.1:1"
		r.Header.Set("Cf-Connecting-Ip", "157.240.1.1") // dari Meta lewat Cloudflare Tunnel
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, r)
		if rec.Code != 204 {
			t.Fatalf("%s /wa/webhook: %d", m, rec.Code)
		}
	}
	if hit != 2 {
		t.Fatal("handler WhatsApp tidak dipanggil")
	}
}
