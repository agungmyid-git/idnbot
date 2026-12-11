package auth

import (
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// IDNBot hanya mendengarkan di 127.0.0.1. Akses dari luar (HP, laptop lain)
// lewat proxy di komputer yang sama — Tailscale Serve, Cloudflare Tunnel,
// Caddy — yang menambahkan header penerus. Header itu hanya dipercaya bila
// koneksinya memang dari loopback (proxy lokal).

var proxyHeaders = []string{"Tailscale-User-Login", "Cf-Connecting-Ip", "Cf-Ray", "X-Forwarded-For", "X-Forwarded-Host", "X-Real-Ip", "Forwarded"}

func fromLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// IsRemote: permintaan datang dari luar komputer ini (lewat proxy lokal,
// atau langsung dari alamat non-loopback).
func IsRemote(r *http.Request) bool {
	if !fromLoopback(r) {
		return true
	}
	for _, h := range proxyHeaders {
		if r.Header.Get(h) != "" {
			return true
		}
	}
	return false
}

// ClientIP mengembalikan IP klien sebenarnya (header proxy hanya dipercaya
// bila koneksi dari loopback).
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if !fromLoopback(r) {
		return host
	}
	if v := strings.TrimSpace(r.Header.Get("Cf-Connecting-Ip")); v != "" {
		return v
	}
	if v := r.Header.Get("X-Forwarded-For"); v != "" {
		// Ambil alamat paling kanan: itu yang ditambahkan proxy lokal kita.
		// Alamat di kiri bisa dikarang penyerang (proxy seperti nginx
		// menambahkan, bukan mengganti), sehingga dulu ia bisa mengelak
		// dari penguncian tebak-token dengan mengganti-ganti nilainya.
		parts := strings.Split(v, ",")
		if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
			return ip
		}
	}
	if v := strings.TrimSpace(r.Header.Get("X-Real-Ip")); v != "" {
		return v
	}
	return host
}

// Who menjelaskan siapa yang membuka dashboard (untuk kabar & audit):
// akun Tailscale bila ada, selain itu IP.
func Who(r *http.Request) string {
	if login := r.Header.Get("Tailscale-User-Login"); login != "" && fromLoopback(r) {
		if name := r.Header.Get("Tailscale-User-Name"); name != "" && name != login {
			return name + " <" + login + "> via Tailscale"
		}
		return login + " via Tailscale"
	}
	return ClientIP(r)
}

// Device meringkas User-Agent menjadi nama perangkat yang mudah dibaca.
func Device(ua string) string {
	l := strings.ToLower(ua)
	osName := "perangkat tidak dikenal"
	switch {
	case strings.Contains(l, "android"):
		osName = "Android"
	case strings.Contains(l, "iphone"), strings.Contains(l, "ipad"):
		osName = "iPhone/iPad"
	case strings.Contains(l, "windows"):
		osName = "Windows"
	case strings.Contains(l, "mac os"):
		osName = "Mac"
	case strings.Contains(l, "linux"):
		osName = "Linux"
	}
	browser := ""
	switch {
	case strings.Contains(l, "edg/"):
		browser = "Edge"
	case strings.Contains(l, "firefox"):
		browser = "Firefox"
	case strings.Contains(l, "chrome"):
		browser = "Chrome"
	case strings.Contains(l, "safari"):
		browser = "Safari"
	case strings.Contains(l, "curl"):
		browser = "curl"
	}
	if browser == "" {
		return osName
	}
	return browser + " · " + osName
}

// Lockout menahan sementara IP yang terlalu sering salah memasukkan token
// atau kode (mencegah tebak-tebakan dari internet).
type Lockout struct {
	mu    sync.Mutex
	fails map[string][]time.Time
	until map[string]time.Time
	now   func() time.Time
	// Max kegagalan dalam Window sebelum dikunci selama Block.
	Max    int
	Window time.Duration
	Block  time.Duration
}

// NewLockout: 10 kegagalan dalam 10 menit → dikunci 15 menit.
func NewLockout() *Lockout {
	return &Lockout{fails: map[string][]time.Time{}, until: map[string]time.Time{}, now: time.Now, Max: 10, Window: 10 * time.Minute, Block: 15 * time.Minute}
}

// Guard dipakai bersama dashboard & halaman pengaturan.
var Guard = NewLockout()

// Blocked: IP sedang dikunci.
func (l *Lockout) Blocked(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	u, ok := l.until[ip]
	if ok && l.now().After(u) {
		delete(l.until, ip)
		return false
	}
	return ok
}

// Fail mencatat satu kegagalan; true bila IP baru saja dikunci.
func (l *Lockout) Fail(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	kept := l.fails[ip][:0]
	for _, t := range l.fails[ip] {
		if now.Sub(t) < l.Window {
			kept = append(kept, t)
		}
	}
	kept = append(kept, now)
	if len(kept) >= l.Max {
		delete(l.fails, ip)
		l.until[ip] = now.Add(l.Block)
		return true
	}
	l.fails[ip] = kept
	if len(l.fails) > 5000 { // batas memori
		l.fails = map[string][]time.Time{}
	}
	return false
}

// Success menghapus catatan kegagalan IP.
func (l *Lockout) Success(ip string) {
	l.mu.Lock()
	delete(l.fails, ip)
	l.mu.Unlock()
}

// SecurityHeaders menambahkan header keamanan untuk semua halaman.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if fromLoopback(r) && (r.Header.Get("X-Forwarded-Proto") == "https" || r.Header.Get("Tailscale-User-Login") != "") {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

// isLocalHost: nama host (tanpa port) yang hanya bisa berarti komputer ini.
func isLocalHost(hostport string) bool {
	h := hostport
	if host, _, err := net.SplitHostPort(hostport); err == nil {
		h = host
	}
	h = strings.ToLower(strings.Trim(h, "[]"))
	if h == "localhost" || strings.HasSuffix(h, ".localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// LocalOnly menolak dua serangan dari situs web jahat yang dibuka di browser
// komputer yang sama. Keduanya penting karena permintaan "langsung dari
// komputer ini" boleh membuka halaman setup tanpa token:
//
//   - DNS rebinding: nama domain penyerang diarahkan ke 127.0.0.1, sehingga
//     browser mengirim permintaan ke IDNBot dengan Host milik penyerang.
//     Permintaan langsung (tanpa header proxy) wajib ber-Host localhost /
//     127.0.0.1 / [::1].
//   - Permintaan lintas situs (CSRF): halaman lain mengirim POST ke
//     http://127.0.0.1:47200. Permintaan yang mengubah sesuatu ditolak bila
//     browser melaporkan asalnya situs lain (Origin / Sec-Fetch-Site).
//
// Permintaan lewat proxy (Tailscale, Cloudflare Tunnel, Caddy) tidak diubah:
// selalu dianggap dari luar dan wajib token dashboard.
func LocalOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fromLoopback(r) && !IsRemote(r) {
			if !isLocalHost(r.Host) {
				http.Error(w, "IDNBot hanya melayani http://localhost. Bila memakai reverse proxy, pastikan proxy mengirim header X-Forwarded-For.", http.StatusMisdirectedRequest)
				return
			}
			if !safeMethod(r.Method) && crossSite(r) {
				http.Error(w, "permintaan dari situs lain ditolak", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func safeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}

// crossSite: browser menyatakan permintaan ini dikirim oleh situs lain.
// Klien non-browser (curl, skrip) tidak mengirim kedua header ini.
func crossSite(r *http.Request) bool {
	switch r.Header.Get("Sec-Fetch-Site") {
	case "cross-site", "same-site":
		return true
	}
	o := r.Header.Get("Origin")
	if o == "" {
		return false
	}
	if o == "null" {
		return true
	}
	u, err := url.Parse(o)
	return err != nil || !isLocalHost(u.Host)
}
