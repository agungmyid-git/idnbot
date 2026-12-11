// Package oauth menangani masuk dashboard dengan akun Google atau GitHub
// (OAuth 2.0 authorization code + PKCE) tanpa pustaka tambahan.
//
// Siapa pun bisa punya akun Google/GitHub, jadi login hanya diterima untuk
// akun yang tercantum di daftar izin (email terverifikasi atau nama
// pengguna GitHub). Hasilnya sesi dashboard biasa (auth.NewSession).
package oauth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Identity adalah akun yang berhasil masuk. Emails hanya berisi email yang
// sudah diverifikasi penyedia.
type Identity struct {
	Provider string
	Login    string // nama pengguna GitHub (kosong untuk Google)
	Emails   []string
}

// String meringkas identitas untuk catatan audit.
func (id Identity) String() string {
	who := id.Login
	if who == "" && len(id.Emails) > 0 {
		who = id.Emails[0]
	}
	return id.Provider + ":" + who
}

// Provider adalah satu penyedia login.
type Provider struct {
	ID, Label              string
	ClientID, ClientSecret string
	AuthURL, TokenURL      string
	UserURL, EmailsURL     string
	Scopes                 []string
}

// Google mengembalikan penyedia Google (OpenID Connect, cakupan email).
func Google(clientID, secret string) *Provider {
	return &Provider{ID: "google", Label: "Google", ClientID: clientID, ClientSecret: secret,
		AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
		TokenURL: "https://oauth2.googleapis.com/token",
		UserURL:  "https://openidconnect.googleapis.com/v1/userinfo",
		Scopes:   []string{"openid", "email"}}
}

// GitHub mengembalikan penyedia GitHub (nama pengguna + email terverifikasi).
func GitHub(clientID, secret string) *Provider {
	return &Provider{ID: "github", Label: "GitHub", ClientID: clientID, ClientSecret: secret,
		AuthURL:   "https://github.com/login/oauth/authorize",
		TokenURL:  "https://github.com/login/oauth/access_token",
		UserURL:   "https://api.github.com/user",
		EmailsURL: "https://api.github.com/user/emails",
		Scopes:    []string{"read:user", "user:email"}}
}

// AuthCodeURL adalah alamat halaman izin penyedia.
func (p *Provider) AuthCodeURL(redirect, state, challenge string) string {
	q := url.Values{
		"client_id":             {p.ClientID},
		"redirect_uri":          {redirect},
		"response_type":         {"code"},
		"scope":                 {strings.Join(p.Scopes, " ")},
		"state":                 {state},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
	}
	if p.ID == "google" {
		q.Set("prompt", "select_account")
	}
	return p.AuthURL + "?" + q.Encode()
}

const maxBody = 1 << 20

// Exchange menukar kode dari penyedia dengan identitas akun.
func (p *Provider) Exchange(ctx context.Context, hc *http.Client, code, redirect, verifier string) (Identity, error) {
	id := Identity{Provider: p.ID}
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirect},
		"client_id":     {p.ClientID},
		"client_secret": {p.ClientSecret},
		"code_verifier": {verifier},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return id, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	var tok struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if err := doJSON(hc, req, &tok); err != nil && tok.Error == "" {
		return id, fmt.Errorf("menukar kode gagal: %w", err)
	}
	if tok.AccessToken == "" {
		msg := tok.Error
		if tok.Description != "" {
			msg += " (" + tok.Description + ")"
		}
		return id, fmt.Errorf("menukar kode gagal: %s", strings.TrimSpace(msg))
	}
	get := func(u string, v any) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
		req.Header.Set("Accept", "application/json")
		return doJSON(hc, req, v)
	}
	switch p.ID {
	case "github":
		var u struct {
			Login string `json:"login"`
		}
		if err := get(p.UserURL, &u); err != nil || u.Login == "" {
			return id, fmt.Errorf("membaca akun GitHub gagal: %v", err)
		}
		id.Login = u.Login
		var ems []struct {
			Email    string `json:"email"`
			Verified bool   `json:"verified"`
		}
		if err := get(p.EmailsURL, &ems); err == nil {
			for _, e := range ems {
				if e.Verified && e.Email != "" {
					id.Emails = append(id.Emails, e.Email)
				}
			}
		}
	default:
		var u struct {
			Email    string `json:"email"`
			Verified any    `json:"email_verified"` // bool, kadang string "true"
		}
		if err := get(p.UserURL, &u); err != nil {
			return id, fmt.Errorf("membaca akun %s gagal: %v", p.Label, err)
		}
		if u.Email != "" && (u.Verified == true || u.Verified == "true") {
			id.Emails = []string{u.Email}
		}
		if len(id.Emails) == 0 {
			return id, errors.New("email akun belum diverifikasi")
		}
	}
	return id, nil
}

func doJSON(hc *http.Client, req *http.Request, v any) error {
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return err
	}
	jerr := json.Unmarshal(b, v)
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return jerr
}

// Allow adalah daftar izin: email atau nama pengguna GitHub (huruf besar/kecil
// diabaikan). Nama pengguna dapat ditulis "github:nama" agar tidak tertukar
// dengan email.
type Allow []string

// ParseAllow membaca daftar dipisah koma atau spasi.
func ParseAllow(s string) Allow {
	var out Allow
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == ';' || r == '\n' }) {
		out = append(out, strings.ToLower(strings.TrimPrefix(strings.TrimSpace(f), "@")))
	}
	return out
}

// Permits memeriksa apakah identitas boleh masuk.
func (a Allow) Permits(id Identity) bool {
	for _, x := range a {
		for _, e := range id.Emails {
			if strings.EqualFold(x, e) {
				return true
			}
		}
		if id.Provider == "github" && id.Login != "" {
			if x == strings.ToLower(id.Login) || x == "github:"+strings.ToLower(id.Login) {
				return true
			}
		}
	}
	return false
}

// NewVerifier membuat pasangan PKCE (verifier, challenge S256).
func NewVerifier() (verifier, challenge string) {
	verifier = randString(32)
	sum := sha256.Sum256([]byte(verifier))
	return verifier, base64.RawURLEncoding.EncodeToString(sum[:])
}

func randString(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// Flow adalah data sementara selama login berlangsung, disimpan di cookie
// bertanda tangan (HttpOnly) di peramban.
type Flow struct {
	Provider string `json:"p"`
	State    string `json:"s"`
	Verifier string `json:"v"`
	Remember bool   `json:"r,omitempty"`
	Next     string `json:"n,omitempty"`
	Expires  int64  `json:"e"`
}

// FlowTTL adalah batas waktu menyelesaikan login di halaman penyedia.
const FlowTTL = 10 * time.Minute

// NewFlow membuat flow baru beserta challenge PKCE-nya.
func NewFlow(provider string, remember bool, next string) (Flow, string) {
	v, ch := NewVerifier()
	return Flow{Provider: provider, State: randString(24), Verifier: v, Remember: remember,
		Next: SafeNext(next), Expires: time.Now().Add(FlowTTL).Unix()}, ch
}

// Seal mengemas flow menjadi nilai cookie bertanda tangan HMAC.
func (f Flow) Seal(key string) string {
	b, _ := json.Marshal(f)
	body := base64.RawURLEncoding.EncodeToString(b)
	return body + "." + mac(key, body)
}

// Open membuka nilai cookie; gagal bila tanda tangan salah atau kedaluwarsa.
func Open(key, v string) (Flow, error) {
	var f Flow
	body, sig, ok := strings.Cut(v, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(mac(key, body))) {
		return f, errors.New("Sesi login tidak valid — ulangi dari halaman masuk")
	}
	b, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil || json.Unmarshal(b, &f) != nil {
		return f, errors.New("Sesi login tidak valid — ulangi dari halaman masuk")
	}
	if time.Now().Unix() > f.Expires {
		return f, errors.New("Sesi login kedaluwarsa — ulangi dari halaman masuk")
	}
	return f, nil
}

func mac(key, msg string) string {
	h := hmac.New(sha256.New, []byte("idnbot-oauth:"+key))
	h.Write([]byte(msg))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

// SafeNext hanya menerima jalur lokal ("/…", bukan "//host" atau "/\host").
func SafeNext(next string) string {
	if next == "" || next[0] != '/' || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") ||
		strings.ContainsAny(next, "\r\n") || len(next) > 512 {
		return "/"
	}
	return next
}
