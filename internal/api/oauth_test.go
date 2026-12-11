package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/auth"
	"github.com/agungmyid-git/idnbot/internal/oauth"
)

// fakeGitHub meniru GitHub: setiap kode "kode-<login>" masuk sebagai <login>.
func fakeGitHub(t *testing.T) *oauth.Provider {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("code_verifier") == "" || !strings.HasSuffix(r.Form.Get("redirect_uri"), "/auth/github/callback") {
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid_request"})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"access_token": strings.TrimPrefix(r.Form.Get("code"), "kode-")})
	})
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"login": strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")})
	})
	mux.HandleFunc("GET /emails", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("[]")) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	p := oauth.GitHub("cid", "rahasia")
	p.AuthURL, p.TokenURL, p.UserURL, p.EmailsURL = srv.URL+"/authorize", srv.URL+"/token", srv.URL+"/user", srv.URL+"/emails"
	return p
}

func oauthReq(s *Server, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Host = "localhost:47200"
	if cookie != nil {
		req.AddCookie(cookie)
	}
	s.Handler().ServeHTTP(rec, req)
	return rec
}

// startLogin memulai login dan mengembalikan cookie flow serta state.
func startLogin(t *testing.T, s *Server, query string) (*http.Cookie, string) {
	t.Helper()
	rec := oauthReq(s, "/auth/github/start?"+query, nil)
	if rec.Code != http.StatusFound {
		t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
	}
	loc, _ := url.Parse(rec.Header().Get("Location"))
	q := loc.Query()
	if q.Get("redirect_uri") != "http://localhost:47200/auth/github/callback" || q.Get("code_challenge") == "" || q.Get("client_id") != "cid" {
		t.Fatalf("lokasi: %s", loc)
	}
	c := rec.Result().Cookies()
	if len(c) != 1 || !c[0].HttpOnly || c[0].SameSite != http.SameSiteLaxMode || c[0].Path != "/auth/" {
		t.Fatalf("cookie: %+v", c)
	}
	return c[0], q.Get("state")
}

func TestOAuthLogin(t *testing.T) {
	s, st := testServer(t)
	// Tanpa token dashboard dan tanpa penyedia: tidak aktif.
	if rec := oauthReq(s, "/auth/github/start", nil); rec.Code != 404 {
		t.Fatalf("tidak aktif: %d", rec.Code)
	}
	s.authToken = "tok-dashboard-oauth"
	s.SetOAuth([]*oauth.Provider{fakeGitHub(t)}, oauth.ParseAllow("octocat"), "")
	rec := doReq(t, s, http.MethodGet, "/api/v1/auth/methods", "")
	if !strings.Contains(rec.Body.String(), `"oauth":[{"id":"github","label":"GitHub"}]`) {
		t.Fatalf("methods: %s", rec.Body.String())
	}
	if rec := oauthReq(s, "/auth/google/start", nil); rec.Code != 404 {
		t.Fatalf("penyedia lain: %d", rec.Code)
	}

	// State salah dan tanpa cookie ditolak.
	c, state := startLogin(t, s, "")
	if rec := oauthReq(s, "/auth/github/callback?code=kode-octocat&state=salah", c); rec.Code != 400 {
		t.Fatalf("state salah: %d", rec.Code)
	}
	if rec := oauthReq(s, "/auth/github/callback?code=kode-octocat&state="+state, nil); rec.Code != 400 {
		t.Fatalf("tanpa cookie: %d", rec.Code)
	}
	// Dibatalkan di halaman penyedia.
	if rec := oauthReq(s, "/auth/github/callback?error=access_denied&state="+state, c); rec.Code != 401 || !strings.Contains(rec.Body.String(), "dibatalkan") {
		t.Fatalf("batal: %d", rec.Code)
	}
	// Akun yang tidak ada di daftar izin.
	c, state = startLogin(t, s, "")
	rec = oauthReq(s, "/auth/github/callback?code=kode-penyusup&state="+state, c)
	if rec.Code != 403 || strings.Contains(rec.Body.String(), "idnbot-token") {
		t.Fatalf("tidak diizinkan: %d %s", rec.Code, rec.Body.String())
	}
	// Akun yang diizinkan → sesi dashboard, diingat 30 hari, kembali ke /chat.
	c, state = startLogin(t, s, "remember=1&next=/chat%3Fx%3D1")
	rec = oauthReq(s, "/auth/github/callback?code=kode-octocat&state="+state, c)
	body := rec.Body.String()
	m := regexp.MustCompile(`var t="([^"]+)"`).FindStringSubmatch(body)
	if rec.Code != 200 || m == nil || !strings.Contains(body, `localStorage.setItem('idnbot-session', t)`) || !strings.Contains(body, `location.replace("/chat?x=1")`) {
		t.Fatalf("berhasil: %d %s", rec.Code, body)
	}
	if _, ok := auth.VerifySession(s.authToken, m[1]); !ok {
		t.Fatal("token sesi tidak valid")
	}
	if !auth.Check(s.authToken, "Bearer "+m[1]) {
		t.Fatal("token sesi tidak diterima API")
	}
	// Cookie flow dihapus setelah dipakai.
	if cs := rec.Result().Cookies(); len(cs) != 1 || cs[0].MaxAge >= 0 {
		t.Fatalf("cookie tidak dihapus: %+v", cs)
	}
	// next berbahaya diabaikan.
	c, state = startLogin(t, s, "next=//evil.com")
	if rec := oauthReq(s, "/auth/github/callback?code=kode-octocat&state="+state, c); !strings.Contains(rec.Body.String(), `location.replace("/")`) {
		t.Fatalf("next: %s", rec.Body.String())
	}
	entries, _ := st.ListAuditEntries(50)
	var ok, failed bool
	for _, e := range entries {
		ok = ok || (e.Action == "auth:login" && strings.HasPrefix(e.Result, "github:octocat"))
		failed = failed || (e.Action == "auth:login_failed" && strings.Contains(e.Result, "github:penyusup"))
	}
	if !ok || !failed {
		t.Fatalf("audit: %+v", entries)
	}
}
