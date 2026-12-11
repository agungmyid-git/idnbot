package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/auth"
	"github.com/agungmyid-git/idnbot/internal/oauth"
)

const oauthCookie = "idnbot_oauth"

type oauthSetup struct {
	providers []*oauth.Provider
	allow     oauth.Allow
	publicURL string
	client    *http.Client
}

// SetOAuth mengaktifkan masuk dengan Google/GitHub. Hanya berlaku bila
// dashboard memakai token (sesi masuk ditandatangani dengan token itu).
func (s *Server) SetOAuth(providers []*oauth.Provider, allow oauth.Allow, publicURL string) {
	if len(providers) == 0 {
		s.oauth = nil
		return
	}
	s.oauth = &oauthSetup{providers: providers, allow: allow, publicURL: strings.TrimRight(publicURL, "/"),
		client: &http.Client{Timeout: 20 * time.Second}}
}

func (s *Server) registerOAuthRoutes() {
	s.mux.HandleFunc("GET /auth/{provider}/start", s.limit(s.handleOAuthStart))
	s.mux.HandleFunc("GET /auth/{provider}/callback", s.limit(s.handleOAuthCallback))
}

// oauthMethods mengembalikan penyedia login yang aktif untuk halaman masuk.
func (s *Server) oauthMethods() []map[string]string {
	out := []map[string]string{}
	if s.oauth == nil || s.authToken == "" {
		return out
	}
	for _, p := range s.oauth.providers {
		out = append(out, map[string]string{"id": p.ID, "label": p.Label})
	}
	return out
}

func (s *Server) oauthProvider(id string) *oauth.Provider {
	if s.oauth == nil || s.authToken == "" {
		return nil
	}
	for _, p := range s.oauth.providers {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// oauthRedirect adalah alamat callback yang harus didaftarkan di penyedia.
func (s *Server) oauthRedirect(r *http.Request, p *oauth.Provider) string {
	base := s.oauth.publicURL
	if base == "" {
		scheme := "http"
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			scheme = "https"
		}
		base = scheme + "://" + r.Host
	}
	return base + "/auth/" + p.ID + "/callback"
}

func (s *Server) handleOAuthStart(w http.ResponseWriter, r *http.Request) {
	p := s.oauthProvider(r.PathValue("provider"))
	if p == nil {
		oauthPage(w, http.StatusNotFound, "Login ini tidak aktif", "Pemilik belum mengatur login dengan penyedia ini.", "")
		return
	}
	if auth.Guard.Blocked(auth.ClientIP(r)) {
		oauthPage(w, http.StatusTooManyRequests, "Coba lagi nanti", "Terlalu banyak percobaan masuk yang salah — coba lagi 15 menit lagi.", "")
		return
	}
	q := r.URL.Query()
	flow, challenge := oauth.NewFlow(p.ID, q.Get("remember") == "1", q.Get("next"))
	redirect := s.oauthRedirect(r, p)
	http.SetCookie(w, &http.Cookie{Name: oauthCookie, Value: flow.Seal(s.authToken), Path: "/auth/",
		MaxAge: int(oauth.FlowTTL.Seconds()), HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: strings.HasPrefix(redirect, "https://")})
	noCache(w)
	http.Redirect(w, r, p.AuthCodeURL(redirect, flow.State, challenge), http.StatusFound)
}

func (s *Server) handleOAuthCallback(w http.ResponseWriter, r *http.Request) {
	p := s.oauthProvider(r.PathValue("provider"))
	if p == nil {
		oauthPage(w, http.StatusNotFound, "Login ini tidak aktif", "Pemilik belum mengatur login dengan penyedia ini.", "")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: oauthCookie, Value: "", Path: "/auth/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	ip := auth.ClientIP(r)
	if auth.Guard.Blocked(ip) {
		oauthPage(w, http.StatusTooManyRequests, "Coba lagi nanti", "Terlalu banyak percobaan masuk yang salah — coba lagi 15 menit lagi.", "")
		return
	}
	q := r.URL.Query()
	if e := q.Get("error"); e != "" {
		oauthPage(w, http.StatusUnauthorized, "Login dibatalkan", "Masuk dengan "+p.Label+" dibatalkan atau ditolak.", "")
		return
	}
	c, err := r.Cookie(oauthCookie)
	if err != nil {
		oauthPage(w, http.StatusBadRequest, "Login gagal", "Sesi login tidak ditemukan — ulangi dari halaman masuk (cookie harus aktif).", "")
		return
	}
	flow, err := oauth.Open(s.authToken, c.Value)
	if err == nil && (flow.Provider != p.ID || subtle.ConstantTimeCompare([]byte(flow.State), []byte(q.Get("state"))) != 1) {
		err = errors.New("Sesi login tidak cocok — ulangi dari halaman masuk")
	}
	if err != nil {
		oauthPage(w, http.StatusBadRequest, "Login gagal", err.Error(), "")
		return
	}
	code := q.Get("code")
	if code == "" || len(code) > 2048 {
		oauthPage(w, http.StatusBadRequest, "Login gagal", "Kode dari "+p.Label+" tidak ada.", "")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	id, err := p.Exchange(ctx, s.oauth.client, code, s.oauthRedirect(r, p), flow.Verifier)
	if err != nil {
		s.log.Warn("login OAuth gagal", "penyedia", p.ID, "err", err)
		oauthPage(w, http.StatusBadGateway, "Login gagal", "Tidak dapat memastikan akun "+p.Label+": "+err.Error(), "")
		return
	}
	if !s.oauth.allow.Permits(id) {
		s.store.AddAuditEntry("dashboard", "auth:login_failed", p.ID, "akun tidak diizinkan: "+id.String(), auth.Who(r))
		s.authFailed(r, p.ID)
		oauthPage(w, http.StatusForbidden, "Akun tidak diizinkan", "Akun "+id.String()+" tidak ada di daftar yang boleh masuk. Minta pemilik menambahkannya ke IDNBOT_LOGIN_ALLOW.", "")
		return
	}
	ttl := 12 * time.Hour
	if flow.Remember {
		ttl = 30 * 24 * time.Hour
	}
	tok, _ := auth.NewSession(s.authToken, ttl)
	auth.Guard.Success(ip)
	s.store.AddAuditEntry("dashboard", "auth:login", p.ID, id.String()+" · "+auth.Device(r.UserAgent()), auth.Who(r))
	if auth.IsRemote(r) {
		s.seenRemote(r)
		s.tellOwner(fmt.Sprintf("🔐 Dashboard IDNBot dibuka dari luar\n• Akun: %s\n• Oleh: %s\n• Perangkat: %s\n• Waktu: %s\n\nBila bukan kamu: buka halaman Sistem → \"Keluarkan semua perangkat\" (semua sesi langsung batal).",
			id.String(), auth.Who(r), auth.Device(r.UserAgent()), time.Now().Format("02 Jan 2006 15:04")))
	}
	tj, _ := json.Marshal(tok)
	nj, _ := json.Marshal(oauth.SafeNext(flow.Next))
	rem := "localStorage.removeItem('idnbot-session')"
	if flow.Remember {
		rem = "localStorage.setItem('idnbot-session', t)"
	}
	script := "<script>(function(){var t=" + string(tj) + ";try{sessionStorage.setItem('idnbot-token',t);" + rem + "}catch(e){}location.replace(" + string(nj) + ");})();</script>"
	oauthPage(w, http.StatusOK, "Berhasil masuk", "Membuka dashboard…", script)
}

// oauthPage menampilkan halaman singkat hasil login (galat atau berhasil).
func oauthPage(w http.ResponseWriter, code int, title, msg, script string) {
	back := `<a class="btn" href="/">Kembali ke halaman masuk</a>`
	if script != "" {
		back = ""
	}
	noCache(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	fmt.Fprintf(w, `<!DOCTYPE html><html lang="id"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>IDNBot</title><link rel="icon" href="/assets/favicon.ico"><link rel="stylesheet" href="/assets/app.css"><script src="/assets/app.js" defer></script></head>
<body><div class="login-overlay"><div class="card"><img class="logo" src="/assets/logo.png" alt="" style="width:56px;height:56px;margin:0 auto 12px">
<h2>%s</h2><p class="lead">%s</p>%s</div></div>%s</body></html>`,
		html.EscapeString(title), html.EscapeString(msg), back, script)
}
