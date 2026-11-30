// Package setup menyediakan halaman Setup/Pengaturan IDNBot di dashboard:
// pemilik mengisi token bot Telegram, API key model, kurs, dan plafon lewat
// browser — tanpa menyunting berkas env. Hasilnya ditulis ke berkas
// konfigurasi (0600) lalu IDNBot memuat ulang dirinya sendiri.
//
// Keamanan:
//   - Mode setup (belum pernah dikonfigurasi): hanya dapat diakses dari
//     komputer yang sama (loopback) dan bukan lewat reverse proxy.
//   - Setelah dikonfigurasi: halaman berubah menjadi Pengaturan dan wajib
//     token dashboard (Bearer), yang dibuat otomatis saat setup.
//   - Rahasia tidak pernah dikirim balik utuh ke browser (hanya tersamar);
//     kolom rahasia yang dikosongkan berarti "pakai nilai lama".
//   - Nilai yang diatur lewat environment variable ditandai terkunci.
package setup

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/agungmyid-git/idnbot/internal/auth"
	"github.com/agungmyid-git/idnbot/internal/i18n"
	"github.com/agungmyid-git/idnbot/internal/version"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agungmyid-git/idnbot/internal/channel"
	"github.com/agungmyid-git/idnbot/internal/config"
	"github.com/agungmyid-git/idnbot/internal/gateway"
)

//go:embed setup.html
var setupHTML []byte

// Candidate adalah pengirim pesan ke bot yang dapat dijadikan pemilik.
type Candidate struct {
	ID   string    `json:"id"`
	Name string    `json:"name"`
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

// Service melayani halaman dan API setup.
type Service struct {
	cfg     config.Config
	restart func()
	log     *slog.Logger
	ctx     context.Context

	// MCPEnv: lingkungan tambahan untuk menguji server MCP lokal (sama
	// dengan saat berjalan, mis. folder cache npx yang bisa ditulisi).
	MCPEnv []string

	// TestModel menguji API key dengan satu panggilan kecil. Dapat diganti
	// untuk pengujian.
	TestModel func(ctx context.Context, provider, apiKey string) (string, error)
	// NewTelegram membuat adaptor Telegram (dapat diganti untuk pengujian).
	NewTelegram func(token string) (*channel.Telegram, error)
	// ClientFor membuat klien model untuk satu penyedia (menu Model; dapat
	// diganti untuk pengujian).
	ClientFor func(p config.ProviderConf) gateway.Provider

	mu         sync.Mutex
	capToken   string
	capCancel  context.CancelFunc
	candidates []Candidate
	saved      bool
}

// New membuat layanan setup. cfg adalah konfigurasi yang sedang berjalan;
// restart dipanggil setelah konfigurasi disimpan (IDNBot memuat ulang
// dirinya); ctx membatasi umur goroutine deteksi pemilik.
func New(ctx context.Context, cfg config.Config, restart func(), log *slog.Logger) *Service {
	s := &Service{cfg: cfg, restart: restart, log: log, ctx: ctx}
	s.TestModel = defaultTestModel
	s.ClientFor = defaultClientFor
	s.NewTelegram = func(token string) (*channel.Telegram, error) {
		return channel.NewTelegram(token, nil, log)
	}
	return s
}

// SetupMode melaporkan apakah IDNBot belum pernah dikonfigurasi.
func (s *Service) SetupMode() bool { return s.cfg.NeedsSetup() }

// Register memasang rute setup ke mux.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /setup", s.handlePage)
	mux.HandleFunc("GET /api/v1/setup/status", s.guard(s.handleStatus))
	mux.HandleFunc("POST /api/v1/setup/telegram", s.guard(s.handleTelegram))
	mux.HandleFunc("GET /api/v1/setup/telegram/senders", s.guard(s.handleSenders))
	mux.HandleFunc("POST /api/v1/setup/test-model", s.guard(s.handleTestModel))
	mux.HandleFunc("GET /api/v1/setup/detect", s.guard(s.handleDetect))
	mux.HandleFunc("POST /api/v1/settings/rotate-token", s.guard(s.handleRotateToken))
	mux.HandleFunc("POST /api/v1/setup/save", s.guard(s.handleSave))
	s.registerModelRoutes(mux)
	s.registerAdvancedRoutes(mux)
	s.registerBackupRoutes(mux)
	s.registerMCPRoutes(mux)
}

// guard menegakkan aturan akses: mode setup → loopback langsung saja;
// sudah dikonfigurasi → token dashboard wajib.
func (s *Service) guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.SetupMode() {
			if !isDirectLoopback(r) {
				writeErr(w, http.StatusForbidden, "Halaman setup hanya dapat dibuka dari komputer yang menjalankan IDNBot (http://localhost).")
				return
			}
		} else {
			ip := auth.ClientIP(r)
			if auth.Guard.Blocked(ip) {
				writeErr(w, http.StatusTooManyRequests, "Terlalu banyak percobaan masuk yang salah — coba lagi 15 menit lagi.")
				return
			}
			hdr := r.Header.Get("Authorization")
			if s.cfg.AuthToken == "" || !auth.Check(s.cfg.AuthToken, hdr) {
				if strings.TrimSpace(strings.TrimPrefix(hdr, "Bearer ")) != "" {
					auth.Guard.Fail(ip)
				}
				writeErr(w, http.StatusUnauthorized, "Masuk ke dashboard dulu (token tidak valid).")
				return
			}
		}
		next(w, r)
	}
}

// isDirectLoopback: koneksi dari loopback dan tidak diteruskan proxy.
func isDirectLoopback(r *http.Request) bool {
	// Sama dengan deteksi dashboard: lewat proxy apa pun (Tailscale,
	// Cloudflare Tunnel, Caddy/nginx) dianggap dari luar.
	return !auth.IsRemote(r)
}

func (s *Service) handlePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Write(version.BustAssets(setupHTML))
}

// botTokenRe adalah format token bot Telegram: <id bot>:<35 karakter>.
var botTokenRe = regexp.MustCompile(`^[0-9]{5,15}:[A-Za-z0-9_-]{30,50}$`)

// CleanBotToken membersihkan kesalahan tempel yang umum: spasi/baris baru
// (termasuk di tengah), tanda kutip, dan awalan "bot" dari URL API.
func CleanBotToken(raw string) string {
	t := strings.Join(strings.Fields(raw), "")
	t = strings.Trim(t, "\"'`“”‘’")
	t = strings.TrimPrefix(t, "bot")
	return t
}

// Mask menyamarkan rahasia: "sk-ant-api03-abcd…wxyz" → "sk-ant…wxyz".
func Mask(secret string) string {
	if secret == "" {
		return ""
	}
	if len(secret) <= 10 {
		return "••••"
	}
	return secret[:6] + "…" + secret[len(secret)-4:]
}

type statusResponse struct {
	SetupMode     bool     `json:"setup_mode"`
	TelegramToken string   `json:"telegram_token"`
	TelegramAllow string   `json:"telegram_allow"`
	Provider      string   `json:"provider"`
	AnthropicKey  string   `json:"anthropic_key"`
	VikeyKey      string   `json:"vikey_key"`
	USDToIDR      int      `json:"usd_idr"`
	MonthlyCapIDR int      `json:"monthly_cap_idr"`
	LocalModel    bool     `json:"local_model"`
	EnvLocked     []string `json:"env_locked"`
	ConfigPath    string   `json:"config_path"`
	HasAuthToken  bool     `json:"has_auth_token"`
	// Untuk langkah "Model AI": pilihan penyedia, harga Claude yang
	// diketahui, dan model yang sedang dipakai (mode Pengaturan).
	Presets     []Preset              `json:"presets"`
	KnownPrices map[string][2]float64 `json:"known_prices"`
	Models      []string              `json:"models"`
}

func (s *Service) handleStatus(w http.ResponseWriter, r *http.Request) {
	c := s.cfg
	provider := c.PrimaryProvider
	if provider == "" {
		switch {
		case c.AnthropicAPIKey != "":
			provider = "anthropic"
		case c.VikeyAPIKey != "":
			provider = "vikey"
		}
	}
	locked := config.EnvLocked()
	if locked == nil {
		locked = []string{}
	}
	writeJSON(w, http.StatusOK, statusResponse{
		SetupMode: s.SetupMode(), TelegramToken: Mask(c.TelegramToken), TelegramAllow: c.TelegramAllow,
		Provider: provider, AnthropicKey: Mask(c.AnthropicAPIKey), VikeyKey: Mask(c.VikeyAPIKey),
		USDToIDR: c.USDToIDR, MonthlyCapIDR: c.MonthlyCapIDR, LocalModel: c.LocalModel,
		EnvLocked: locked, ConfigPath: c.ConfigPath, HasAuthToken: c.AuthToken != "",
		Presets: setupPresets, KnownPrices: gateway.ClaudeUSDPrices(), Models: s.modelSummary(),
	})
}

// handleTelegram memeriksa token bot dan (bila token berbeda dari bot yang
// sedang berjalan) mulai mendengarkan pesan masuk untuk mendeteksi pemilik.
func (s *Service) handleTelegram(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "Permintaan tidak valid.")
		return
	}
	token := CleanBotToken(req.Token)
	if token == "" {
		token = s.cfg.TelegramToken // kosong = pakai token yang tersimpan
	} else if !botTokenRe.MatchString(token) {
		writeErr(w, http.StatusUnprocessableEntity, fmt.Sprintf(
			"Format token tidak dikenali (panjang %d karakter). Token yang benar berbentuk 1234567890:AAH… (±46 karakter, tanpa spasi/tanda kutip). "+
				"Salin ulang lewat @BotFather → /mybots → pilih bot → API Token.", len(token)))
		return
	}
	if token == "" {
		writeErr(w, http.StatusUnprocessableEntity, "Tempel token bot dari @BotFather.")
		return
	}
	tg, err := s.NewTelegram(token)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	bot, err := tg.Verify(ctx)
	if err != nil {
		var apiErr *channel.APIError
		if errors.As(err, &apiErr) {
			hint := "periksa lagi token dari @BotFather"
			switch apiErr.Description {
			case "Not Found":
				hint = "Telegram tidak mengenali token ini — biasanya token terpotong atau ada karakter lain ikut tersalin. Salin ulang lewat @BotFather → /mybots → pilih bot → API Token"
			case "Unauthorized":
				hint = "token sudah tidak berlaku (mungkin sudah di-/revoke) — pakai token terbaru dari @BotFather"
			}
			writeErr(w, http.StatusUnprocessableEntity, "Token ditolak Telegram: "+hint+". ("+apiErr.Description+")")
		} else {
			writeErr(w, http.StatusBadGateway, "Komputer ini tidak bisa menghubungi server Telegram (api.telegram.org) — token belum diperiksa. "+
				"Kemungkinan jaringan kantor/publik memblokir Telegram, butuh proxy (jalankan dengan $env:HTTPS_PROXY), atau firewall/antivirus menahan idnbot. "+
				"Coba jaringan lain (mis. hotspot HP). ("+err.Error()+")")
		}
		return
	}
	listening := false
	if token != s.cfg.TelegramToken || s.SetupMode() {
		// Bot yang sedang berjalan memakai token lain (atau belum ada):
		// aman mendengarkan dengan token ini untuk mendeteksi pemilik.
		s.startCapture(token, tg)
		listening = true
	}
	writeJSON(w, http.StatusOK, map[string]any{"bot": bot, "listening": listening})
}

func (s *Service) startCapture(token string, tg *channel.Telegram) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.capToken == token && s.capCancel != nil {
		return
	}
	if s.capCancel != nil {
		s.capCancel()
	}
	s.candidates = nil
	ctx, cancel := context.WithTimeout(s.ctx, 30*time.Minute)
	s.capToken, s.capCancel = token, cancel
	tg.OnStranger = func(id, name, text string) {
		s.mu.Lock()
		defer s.mu.Unlock()
		for i, c := range s.candidates {
			if c.ID == id {
				s.candidates[i].Text, s.candidates[i].At = trimText(text), time.Now()
				return
			}
		}
		if len(s.candidates) < 10 {
			s.candidates = append(s.candidates, Candidate{ID: id, Name: name, Text: trimText(text), At: time.Now()})
		}
	}
	go func() {
		if err := tg.Start(ctx, func(context.Context, channel.Message) {}); err != nil && s.log != nil {
			s.log.Warn("deteksi pemilik Telegram berhenti", "error", err)
		}
	}()
}

func (s *Service) stopCapture() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.capCancel != nil {
		s.capCancel()
		s.capCancel, s.capToken = nil, ""
	}
}

func trimText(t string) string {
	if r := []rune(t); len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return t
}

func (s *Service) handleSenders(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	list := append([]Candidate{}, s.candidates...)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"senders": list})
}

// handleTestModel menguji API key dengan satu pesan kecil.
func (s *Service) handleTestModel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider string `json:"provider"`
		APIKey   string `json:"api_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "Permintaan tidak valid.")
		return
	}
	key := strings.TrimSpace(req.APIKey)
	if key == "" {
		key = s.existingKey(req.Provider)
	}
	if key == "" {
		writeErr(w, http.StatusUnprocessableEntity, "Tempel API key dulu.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	reply, err := s.TestModel(ctx, req.Provider, key)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, "Uji koneksi gagal: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "reply": trimText(reply)})
}

func (s *Service) existingKey(provider string) string {
	switch provider {
	case "anthropic":
		return s.cfg.AnthropicAPIKey
	case "vikey":
		return s.cfg.VikeyAPIKey
	}
	return ""
}

func defaultTestModel(ctx context.Context, provider, key string) (string, error) {
	var p gateway.Provider
	var model string
	switch provider {
	case "anthropic":
		p, model = gateway.NewAnthropicClient(key), gateway.APIModels["anthropic"][1]
	case "vikey":
		p, model = gateway.NewOpenAICompatibleClient("vikey", "https://api.vikey.ai/v1", key), gateway.APIModels["vikey"][1]
	default:
		return "", fmt.Errorf("provider %q tidak dikenal", provider)
	}
	c, err := p.Complete(ctx, gateway.Request{Model: model, Prompt: "Uji koneksi IDNBot. Balas hanya dengan: OK"})
	if err != nil {
		return "", err
	}
	return c.Reply, nil
}

// setupAI adalah penyedia + model pilihan pemilik di setup awal: nama,
// jenis, endpoint, API key, dan ID model bebas (tidak terikat Claude/Vikey).
type setupAI struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	BaseURL     string  `json:"base_url"`
	APIKey      string  `json:"api_key"`
	Model       string  `json:"model"`
	InputPrice  float64 `json:"input_price"`
	OutputPrice float64 `json:"output_price"`
	Currency    string  `json:"currency"`
}

type saveRequest struct {
	AI            *setupAI `json:"ai,omitempty"`
	TelegramToken string   `json:"telegram_token"`
	OwnerID       string   `json:"owner_id"`
	ExtraIDs      string   `json:"extra_ids"`
	Provider      string   `json:"provider"`
	APIKey        string   `json:"api_key"`
	USDToIDR      int      `json:"usd_idr"`
	MonthlyCapIDR int      `json:"monthly_cap_idr"`
	LocalModel    bool     `json:"local_model"`
}

// handleSave memvalidasi, menulis berkas konfigurasi, lalu memicu muat
// ulang. Token dashboard dibuat sekali (saat belum ada) dan dikembalikan
// satu kali ini saja.
func (s *Service) handleSave(w http.ResponseWriter, r *http.Request) {
	var req saveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "Permintaan tidak valid.")
		return
	}
	s.mu.Lock()
	if s.saved {
		s.mu.Unlock()
		writeErr(w, http.StatusConflict, "Konfigurasi sudah disimpan — IDNBot sedang memuat ulang.")
		return
	}
	s.mu.Unlock()

	f, _, err := config.ReadFile(s.cfg.ConfigPath)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	// Telegram.
	if t := CleanBotToken(req.TelegramToken); t != "" {
		if !botTokenRe.MatchString(t) {
			writeErr(w, http.StatusUnprocessableEntity, "Format token bot Telegram tidak dikenali — salin ulang dari @BotFather.")
			return
		}
		f.TelegramToken = t
	} else if f.TelegramToken == "" {
		f.TelegramToken = s.cfg.TelegramToken
	}
	if f.TelegramToken == "" && !slices.Contains(config.EnvLocked(), "telegram_token") {
		writeErr(w, http.StatusUnprocessableEntity, "Token bot Telegram wajib diisi.")
		return
	}
	ids, err := parseIDs(req.OwnerID, req.ExtraIDs)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if len(ids) == 0 && !slices.Contains(config.EnvLocked(), "telegram_allow") {
		writeErr(w, http.StatusUnprocessableEntity, "Pilih pemilik bot (kirim pesan ke bot, lalu klik namamu) atau isi user ID.")
		return
	}
	if len(ids) > 0 {
		f.TelegramAllow = strings.Join(ids, ",")
	}
	// Model: penyedia bebas (setup baru) atau Claude/Vikey bawaan (lama).
	switch {
	case req.AI != nil:
		if msg := s.applySetupAI(&f, *req.AI, req.USDToIDR); msg != "" {
			writeErr(w, http.StatusUnprocessableEntity, msg)
			return
		}
	case req.Provider == "anthropic" || req.Provider == "vikey":
		if msg := s.applyBuiltinProvider(&f, req); msg != "" {
			writeErr(w, http.StatusUnprocessableEntity, msg)
			return
		}
	case s.SetupMode() && len(f.Models) == 0:
		writeErr(w, http.StatusUnprocessableEntity, "Pilih penyedia model AI dan uji koneksinya dulu.")
		return
	}
	if req.USDToIDR > 0 {
		f.USDToIDR = req.USDToIDR
	}
	if req.MonthlyCapIDR < 1000 {
		writeErr(w, http.StatusUnprocessableEntity, "Plafon biaya bulanan minimal Rp1.000.")
		return
	}
	f.MonthlyCapIDR = req.MonthlyCapIDR
	local := req.LocalModel
	f.LocalModel = &local
	// Token dashboard: dibuat sekali, dikembalikan sekali.
	newToken := ""
	if f.AuthToken == "" && s.cfg.AuthToken == "" {
		b := make([]byte, 24)
		if _, err := rand.Read(b); err != nil {
			writeErr(w, http.StatusInternalServerError, "Gagal membuat token dashboard.")
			return
		}
		newToken = hex.EncodeToString(b)
		f.AuthToken = newToken
	}
	f.SetupDone = true
	if err := config.WriteFile(s.cfg.ConfigPath, f); err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal menyimpan konfigurasi: "+err.Error())
		return
	}
	s.mu.Lock()
	s.saved = true
	s.mu.Unlock()
	s.stopCapture()
	if s.log != nil {
		s.log.Info("konfigurasi disimpan lewat halaman setup; memuat ulang", "path", s.cfg.ConfigPath)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "auth_token": newToken})
	if fl, ok := w.(http.Flusher); ok {
		fl.Flush()
	}
	go func() {
		// Beri waktu respons terkirim sebelum server dimuat ulang.
		time.Sleep(700 * time.Millisecond)
		s.restart()
	}()
}

// applyBuiltinProvider menerapkan penyedia bawaan Claude/Vikey (alur lama,
// tetap didukung untuk konfigurasi yang sudah ada).
func (s *Service) applyBuiltinProvider(f *config.File, req saveRequest) string {
	f.PrimaryProvider = req.Provider
	key := strings.TrimSpace(req.APIKey)
	switch req.Provider {
	case "anthropic":
		if key != "" {
			f.AnthropicAPIKey = key
		} else if f.AnthropicAPIKey == "" {
			f.AnthropicAPIKey = s.cfg.AnthropicAPIKey
		}
		if f.AnthropicAPIKey == "" && !slices.Contains(config.EnvLocked(), "anthropic_api_key") {
			return "API key Claude wajib diisi."
		}
		if req.USDToIDR < 1000 || req.USDToIDR > 1000000 {
			return "Isi kurs Rp per 1 USD (mis. 16500) — dipakai menghitung biaya Claude."
		}
	case "vikey":
		if key != "" {
			f.VikeyAPIKey = key
		} else if f.VikeyAPIKey == "" {
			f.VikeyAPIKey = s.cfg.VikeyAPIKey
		}
		if f.VikeyAPIKey == "" && !slices.Contains(config.EnvLocked(), "vikey_api_key") {
			return "API key Vikey wajib diisi."
		}
	}
	return ""
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

// providerSlug membuat ID penyedia dari nama tampilan (mis. "Vikey.ai" →
// "vikey-ai"), menghindari ID bawaan.
func providerSlug(name string) string {
	id := strings.Trim(slugRe.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if len(id) > 28 {
		id = strings.Trim(id[:28], "-")
	}
	if len(id) < 2 {
		id = "ai-" + id
		id = strings.Trim(id, "-")
	}
	if slices.Contains(reservedProviderIDs, id) {
		id += "-2"
	}
	return id
}

// applySetupAI memvalidasi penyedia + model pilihan pemilik lalu menjadikannya
// satu-satunya model aktif (melayani semua tier). Model tambahan dan cadangan
// diatur kemudian di menu Model AI.
func (s *Service) applySetupAI(f *config.File, ai setupAI, usdIDR int) string {
	name := strings.TrimSpace(ai.Name)
	if name == "" || len(name) > 60 {
		return "Beri nama penyedia (mis. OpenRouter)."
	}
	p, err := s.resolve(providerInput{ID: providerSlug(name), Name: name, Type: ai.Type, BaseURL: ai.BaseURL, APIKey: ai.APIKey})
	if err != nil {
		return err.Error()
	}
	if p.Type != config.ProviderOllama && p.APIKey == "" {
		return "API key wajib diisi."
	}
	model := strings.TrimSpace(ai.Model)
	if model == "" || len(model) > 200 || strings.ContainsAny(model, "\t\r\n") {
		return "Isi ID model (satu baris, mis. deepseek/deepseek-chat)."
	}
	// Harga opsional: tanpa harga, biaya model ini tercatat Rp0 dan tidak
	// terkena plafon bulanan (ditandai di dashboard).
	cur := ai.Currency
	if cur == "" {
		cur = "USD"
	}
	if cur != "USD" && cur != "IDR" {
		return "Mata uang harga harus USD atau IDR."
	}
	if ai.InputPrice < 0 || ai.OutputPrice < 0 || ai.InputPrice > 1e7 || ai.OutputPrice > 1e7 {
		return "Harga tidak wajar."
	}
	if cur == "USD" && (ai.InputPrice > 0 || ai.OutputPrice > 0) && (usdIDR < 1000 || usdIDR > 1000000) && f.USDToIDR == 0 && s.cfg.USDToIDR == 0 {
		return "Harga dalam USD butuh kurs — isi kurs Rp per 1 USD (mis. 16500)."
	}
	f.Providers = slices.DeleteFunc(f.Providers, func(x config.ProviderConf) bool { return x.ID == p.ID })
	f.Providers = append(f.Providers, p)
	f.Models = []config.ModelConf{{Provider: p.ID, Model: model, Tier: 1, InputPrice: ai.InputPrice, OutputPrice: ai.OutputPrice, Currency: cur, Enabled: true}}
	f.PrimaryProvider = ""
	return ""
}

// modelSummary meringkas model aktif untuk ditampilkan di Pengaturan.
func (s *Service) modelSummary() []string {
	out := []string{}
	for _, m := range s.cfg.Models {
		if m.Enabled {
			out = append(out, fmt.Sprintf("%s · %s (tier %d)", m.Provider, m.Model, m.Tier))
		}
	}
	return out
}

func parseIDs(owner, extra string) ([]string, error) {
	var out []string
	for _, part := range append([]string{owner}, strings.Split(extra, ",")...) {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if _, err := strconv.ParseInt(p, 10, 64); err != nil {
			return nil, fmt.Errorf("user ID Telegram %q harus berupa angka", p)
		}
		if !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": i18n.Translate(w, msg)})
}

// ErrRestart menandai bahwa IDNBot perlu dimuat ulang (konfigurasi baru).
var ErrRestart = errors.New("konfigurasi berubah — memuat ulang")

// handleRotateToken membuat token dashboard baru: semua sesi masuk (HP,
// laptop lain) langsung batal karena ditandatangani token lama. Token baru
// dikembalikan sekali agar browser yang meminta tetap masuk.
func (s *Service) handleRotateToken(w http.ResponseWriter, r *http.Request) {
	if locked(config.EnvLocked(), "auth_token") {
		writeErr(w, http.StatusConflict, "Token dashboard diatur lewat environment (IDNBOT_AUTH_TOKEN) — ganti nilainya di sana.")
		return
	}
	f, _, err := config.ReadFile(s.cfg.ConfigPath)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal membaca pengaturan: "+err.Error())
		return
	}
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal membuat token dashboard.")
		return
	}
	f.AuthToken = hex.EncodeToString(b)
	if err := config.WriteFile(s.cfg.ConfigPath, f); err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal menyimpan konfigurasi: "+err.Error())
		return
	}
	if s.log != nil {
		s.log.Warn("token dashboard diganti: semua sesi dikeluarkan", "oleh", auth.Who(r))
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "auth_token": f.AuthToken})
	if fl, ok := w.(http.Flusher); ok {
		fl.Flush()
	}
	go func() {
		time.Sleep(700 * time.Millisecond)
		s.restart()
	}()
}

func locked(list []string, field string) bool {
	for _, f := range list {
		if f == field {
			return true
		}
	}
	return false
}
