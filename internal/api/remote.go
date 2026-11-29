package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/agungmyid-git/idnbot/internal/auth"
)

// remoteState mengingat akses dari luar terakhir (untuk kartu "Akses dari luar").
type remoteState struct {
	mu       sync.Mutex
	lastHost string
	lastWho  string
	lastAt   time.Time
	port     int
}

// SetListenPort memberi tahu port dashboard (untuk perintah Tailscale Serve).
func (s *Server) SetListenPort(p int) {
	s.remote.mu.Lock()
	s.remote.port = p
	s.remote.mu.Unlock()
}

func (s *Server) seenRemote(r *http.Request) {
	s.remote.mu.Lock()
	defer s.remote.mu.Unlock()
	if h := r.Host; h != "" && !strings.HasPrefix(h, "127.0.0.1") && !strings.HasPrefix(h, "localhost") {
		s.remote.lastHost = h
	}
	s.remote.lastWho, s.remote.lastAt = auth.Who(r), time.Now()
}

// tellOwner mengirim pesan keamanan ke Telegram pemilik (bila terhubung).
func (s *Server) tellOwner(text string) {
	ls, _, ok := s.telegramLogin()
	if !ok {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := ls.Send(ctx, ls.SelfID(), text); err != nil {
			s.log.Warn("gagal mengirim kabar keamanan", "error", err)
		}
	}()
}

// authFailed mencatat login gagal; mengabari pemilik saat IP dikunci.
func (s *Server) authFailed(r *http.Request, what string) {
	ip := auth.ClientIP(r)
	if auth.Guard.Fail(ip) {
		s.store.AddAuditEntry("dashboard", "auth:locked", ip, what, auth.Who(r))
		s.log.Warn("percobaan masuk berulang dikunci", "ip", ip, "via", what)
		s.tellOwner(fmt.Sprintf("⚠️ Ada %d percobaan masuk dashboard yang salah dari %s (%s). Alamat itu dikunci 15 menit.\nBila bukan kamu, tidak perlu melakukan apa-apa — tetapi jangan bagikan token dashboard.",
			auth.Guard.Max, auth.Who(r), auth.Device(r.UserAgent())))
	}
}

type tailscaleInfo struct {
	Installed bool   `json:"installed"`
	Running   bool   `json:"running"`
	DNSName   string `json:"dns_name,omitempty"`
	URL       string `json:"url,omitempty"`
	Error     string `json:"error,omitempty"`
}

// detectTailscale membaca status Tailscale lewat CLI-nya (bila terpasang).
func detectTailscale(ctx context.Context) tailscaleInfo {
	var ti tailscaleInfo
	bin, err := exec.LookPath("tailscale")
	if err != nil {
		return ti
	}
	ti.Installed = true
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "status", "--json").Output()
	if err != nil {
		ti.Error = "tidak bisa membaca status Tailscale"
		return ti
	}
	var st struct {
		BackendState string
		Self         struct{ DNSName string }
	}
	if json.Unmarshal(out, &st) == nil {
		ti.Running = st.BackendState == "Running"
		ti.DNSName = strings.TrimSuffix(st.Self.DNSName, ".")
		if ti.DNSName != "" {
			ti.URL = "https://" + ti.DNSName
		}
	}
	return ti
}

// handleRemoteStatus: kartu "Akses dari luar" di halaman Sistem.
func (s *Server) handleRemoteStatus(w http.ResponseWriter, r *http.Request) {
	s.remote.mu.Lock()
	host, who, at, port := s.remote.lastHost, s.remote.lastWho, s.remote.lastAt, s.remote.port
	s.remote.mu.Unlock()
	res := map[string]any{
		"this_remote":  auth.IsRemote(r),
		"auth_enabled": s.authToken != "",
		"port":         port,
		"tailscale":    detectTailscale(r.Context()),
	}
	if !at.IsZero() {
		res["last"] = map[string]any{"host": host, "who": who, "at": at.UTC().Format(time.RFC3339)}
	}
	writeJSON(w, http.StatusOK, res)
}

// SetWhatsApp memasang webhook WhatsApp Cloud API di /wa/webhook (publik;
// keabsahan dijaga tanda tangan HMAC Meta & verify token).
func (s *Server) SetWhatsApp(h http.Handler) {
	s.waEnabled = true
	s.mux.Handle("GET /wa/webhook", s.limit(h.ServeHTTP))
	s.mux.Handle("POST /wa/webhook", s.limit(h.ServeHTTP))
}
