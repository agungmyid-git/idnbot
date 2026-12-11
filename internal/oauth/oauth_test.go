package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestAllow(t *testing.T) {
	a := ParseAllow(" Saya@Contoh.id, @OctoCat;github:hubot ")
	cases := []struct {
		id   Identity
		want bool
	}{
		{Identity{Provider: "google", Emails: []string{"saya@contoh.ID"}}, true},
		{Identity{Provider: "google", Emails: []string{"orang@lain.id"}}, false},
		{Identity{Provider: "github", Login: "octocat"}, true},
		{Identity{Provider: "github", Login: "Hubot"}, true},
		{Identity{Provider: "google", Login: "octocat"}, false}, // nama pengguna hanya untuk GitHub
		{Identity{Provider: "github", Login: "lain", Emails: []string{"saya@contoh.id"}}, true},
		{Identity{Provider: "github", Login: "lain"}, false},
	}
	for _, c := range cases {
		if got := a.Permits(c.id); got != c.want {
			t.Errorf("%+v: %v", c.id, got)
		}
	}
	if (Allow{}).Permits(Identity{Provider: "google", Emails: []string{""}}) {
		t.Fatal("daftar kosong tidak boleh mengizinkan")
	}
}

func TestSafeNext(t *testing.T) {
	for in, want := range map[string]string{"": "/", "/chat?x=1": "/chat?x=1", "//evil.com": "/", "/\\evil.com": "/",
		"https://evil.com": "/", "chat": "/", "/a\r\nb": "/"} {
		if got := SafeNext(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestFlowSeal(t *testing.T) {
	f, ch := NewFlow("github", true, "/agents")
	if ch == "" || f.State == "" || f.Verifier == "" || f.Next != "/agents" {
		t.Fatalf("%+v", f)
	}
	v := f.Seal("kunci")
	g, err := Open("kunci", v)
	if err != nil || g != f {
		t.Fatalf("%v %+v", err, g)
	}
	if _, err := Open("kunci-lain", v); err == nil {
		t.Fatal("kunci lain harus ditolak")
	}
	if _, err := Open("kunci", strings.Replace(v, ".", "x.", 1)); err == nil {
		t.Fatal("isi diubah harus ditolak")
	}
	f.Expires = time.Now().Add(-time.Second).Unix()
	if _, err := Open("kunci", f.Seal("kunci")); err == nil || !strings.Contains(err.Error(), "kedaluwarsa") {
		t.Fatalf("kedaluwarsa: %v", err)
	}
}

// fakeIdP meniru penyedia: token, akun, dan email.
func fakeIdP(t *testing.T, user, emails any) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("code") != "kode-benar" || r.Form.Get("code_verifier") == "" || r.Form.Get("client_secret") != "rahasia" {
			json.NewEncoder(w).Encode(map[string]string{"error": "bad_verification_code"})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"access_token": "akses"})
	})
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer akses" {
				w.WriteHeader(401)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET /user", auth(func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(user) }))
	mux.HandleFunc("GET /emails", auth(func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(emails) }))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func point(p *Provider, base string) *Provider {
	p.AuthURL, p.TokenURL, p.UserURL, p.EmailsURL = base+"/auth", base+"/token", base+"/user", base+"/emails"
	return p
}

func TestExchange(t *testing.T) {
	ctx := context.Background()
	gh := point(GitHub("id", "rahasia"), fakeIdP(t, map[string]string{"login": "octocat"},
		[]map[string]any{{"email": "a@x.id", "verified": true}, {"email": "b@x.id", "verified": false}}).URL)
	id, err := gh.Exchange(ctx, http.DefaultClient, "kode-benar", "http://cb", "v")
	if err != nil || id.Login != "octocat" || len(id.Emails) != 1 || id.Emails[0] != "a@x.id" || id.String() != "github:octocat" {
		t.Fatalf("github: %v %+v", err, id)
	}
	if _, err := gh.Exchange(ctx, http.DefaultClient, "kode-salah", "http://cb", "v"); err == nil || !strings.Contains(err.Error(), "bad_verification_code") {
		t.Fatalf("kode salah: %v", err)
	}
	g := point(Google("id", "rahasia"), fakeIdP(t, map[string]any{"email": "saya@contoh.id", "email_verified": true}, nil).URL)
	if id, err := g.Exchange(ctx, http.DefaultClient, "kode-benar", "http://cb", "v"); err != nil || id.String() != "google:saya@contoh.id" {
		t.Fatalf("google: %v %+v", err, id)
	}
	g = point(Google("id", "rahasia"), fakeIdP(t, map[string]any{"email": "saya@contoh.id", "email_verified": false}, nil).URL)
	if _, err := g.Exchange(ctx, http.DefaultClient, "kode-benar", "http://cb", "v"); err == nil {
		t.Fatal("email belum diverifikasi harus ditolak")
	}
	u, _ := url.Parse(Google("cid", "s").AuthCodeURL("https://bot/cb", "st", "ch"))
	q := u.Query()
	if q.Get("client_id") != "cid" || q.Get("state") != "st" || q.Get("code_challenge_method") != "S256" || q.Get("scope") != "openid email" || q.Get("client_secret") != "" {
		t.Fatal(u)
	}
}
