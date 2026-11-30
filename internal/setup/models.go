package setup

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/agungmyid-git/idnbot/internal/version"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/config"
	"github.com/agungmyid-git/idnbot/internal/gateway"
)

//go:embed models.html
var modelsHTML []byte

// reservedProviderIDs adalah ID penyedia bawaan (tidak dapat dipakai untuk
// penyedia tambahan).
var reservedProviderIDs = []string{"anthropic", "vikey", "direct", "ollama", "mock-local"}

// Preset adalah templat penyedia populer untuk formulir "Tambah penyedia".
type Preset struct {
	Name    string `json:"name"`
	ID      string `json:"id"`
	Type    string `json:"type"`
	BaseURL string `json:"base_url"`
	KeyURL  string `json:"key_url,omitempty"`
	// Saran untuk setup awal.
	Currency  string `json:"currency,omitempty"`
	ModelHint string `json:"model_hint,omitempty"`
	// Free: keterangan pilihan gratis penyedia ini (kosong = berbayar).
	Free string `json:"free,omitempty"`
}

var presets = []Preset{
	{Name: "OpenRouter", ID: "openrouter", Type: config.ProviderOpenAI, BaseURL: "https://openrouter.ai/api/v1", KeyURL: "https://openrouter.ai/keys"},
	{Name: "Kenari", ID: "kenari", Type: config.ProviderOpenAI, BaseURL: "https://kenari.id/v1", KeyURL: "https://kenari.id/code/KNR-YH9CE9"},
	{Name: "DeepSeek", ID: "deepseek", Type: config.ProviderOpenAI, BaseURL: "https://api.deepseek.com/v1", KeyURL: "https://platform.deepseek.com/api_keys"},
	{Name: "Groq", ID: "groq", Type: config.ProviderOpenAI, BaseURL: "https://api.groq.com/openai/v1", KeyURL: "https://console.groq.com/keys"},
	{Name: "OpenAI", ID: "openai", Type: config.ProviderOpenAI, BaseURL: "https://api.openai.com/v1", KeyURL: "https://platform.openai.com/api-keys"},
	{Name: "Google Gemini (OpenAI-compatible)", ID: "gemini", Type: config.ProviderOpenAI, BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai", KeyURL: "https://aistudio.google.com/apikey"},
	{Name: "Claude (akun lain)", ID: "claude-2", Type: config.ProviderAnthropic, KeyURL: "https://platform.claude.com"},
	{Name: "Ollama (komputer lain)", ID: "ollama-2", Type: config.ProviderOllama, BaseURL: "http://192.168.1.10:11434"},
	{Name: "Lainnya (OpenAI-compatible)", ID: "", Type: config.ProviderOpenAI, BaseURL: "https://"},
}

// setupPresets adalah pilihan penyedia di langkah "Model AI" setup awal.
// Semua kolom tetap bisa diubah pemilik.
var setupPresets = []Preset{
	{Name: "OpenRouter", ID: "openrouter", Type: config.ProviderOpenAI, BaseURL: "https://openrouter.ai/api/v1", KeyURL: "https://openrouter.ai/keys", Currency: "USD", ModelHint: "deepseek/deepseek-chat", Free: "ada model gratis (:free)"},
	{Name: "Vikey.ai", ID: "vikey-ai", Type: config.ProviderOpenAI, BaseURL: "https://api.vikey.ai/v1", KeyURL: "https://vikey.ai/?ref=agung", Currency: "IDR", ModelHint: "deepseek-flash"},
	{Name: "Kenari", ID: "kenari", Type: config.ProviderOpenAI, BaseURL: "https://kenari.id/v1", KeyURL: "https://kenari.id/code/KNR-YH9CE9", Currency: "IDR", ModelHint: "gpt-6-luna"},
	{Name: "Claude", ID: "claude", Type: config.ProviderAnthropic, KeyURL: "https://platform.claude.com", Currency: "USD", ModelHint: "claude-sonnet-5-5"},
	{Name: "OpenAI", ID: "openai", Type: config.ProviderOpenAI, BaseURL: "https://api.openai.com/v1", KeyURL: "https://platform.openai.com/api-keys", Currency: "USD"},
	{Name: "Google Gemini", ID: "gemini", Type: config.ProviderOpenAI, BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai", KeyURL: "https://aistudio.google.com/apikey", Currency: "USD", Free: "ada kuota gratis harian"},
	{Name: "DeepSeek", ID: "deepseek", Type: config.ProviderOpenAI, BaseURL: "https://api.deepseek.com/v1", KeyURL: "https://platform.deepseek.com/api_keys", Currency: "USD", ModelHint: "deepseek-chat"},
	{Name: "Groq", ID: "groq", Type: config.ProviderOpenAI, BaseURL: "https://api.groq.com/openai/v1", KeyURL: "https://console.groq.com/keys", Currency: "USD", Free: "kuota gratis harian · bisa pesan suara"},
	{Name: "Ollama", ID: "ollama-2", Type: config.ProviderOllama, BaseURL: "http://localhost:11434", Currency: "IDR", Free: "gratis, di komputer sendiri"},
	{Name: "", ID: "", Type: config.ProviderOpenAI, BaseURL: "https://", Currency: "USD"},
}

// providerView adalah penyedia untuk ditampilkan (rahasia tersamar).
type providerView struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	BaseURL string `json:"base_url"`
	Key     string `json:"key"`
	HasKey  bool   `json:"has_key"`
	Builtin bool   `json:"builtin"`
}

// builtinProviders mengembalikan penyedia bawaan yang aktif (kuncinya
// diatur di Pengaturan/env) beserta Ollama lokal (selalu tersedia).
func (s *Service) builtinProviders() []config.ProviderConf {
	c := s.cfg
	var out []config.ProviderConf
	if c.AnthropicAPIKey != "" {
		out = append(out, config.ProviderConf{ID: "anthropic", Name: "Claude", Type: config.ProviderAnthropic, APIKey: c.AnthropicAPIKey})
	}
	if c.VikeyAPIKey != "" {
		out = append(out, config.ProviderConf{ID: "vikey", Name: "Vikey.ai", Type: config.ProviderOpenAI, BaseURL: c.VikeyBaseURL, APIKey: c.VikeyAPIKey})
	}
	if c.DirectAPIKey != "" {
		out = append(out, config.ProviderConf{ID: "direct", Name: "API langsung", Type: config.ProviderOpenAI, BaseURL: c.DirectBaseURL, APIKey: c.DirectAPIKey})
	}
	out = append(out, config.ProviderConf{ID: "ollama", Name: "Ollama (komputer ini)", Type: config.ProviderOllama, BaseURL: c.OllamaBaseURL})
	return out
}

// findProvider mencari penyedia bawaan atau terdaftar berdasarkan ID.
func (s *Service) findProvider(id string) (config.ProviderConf, bool, bool) {
	for _, p := range s.builtinProviders() {
		if p.ID == id {
			return p, true, true
		}
	}
	for _, p := range s.cfg.Providers {
		if p.ID == id {
			return p, false, true
		}
	}
	return config.ProviderConf{}, false, false
}

// defaultModels menurunkan daftar model dari routing bawaan saat pemilik
// belum pernah menyimpan daftar model — titik awal untuk disunting.
func (s *Service) defaultModels() []config.ModelConf {
	var out []config.ModelConf
	prices := gateway.ClaudeUSDPrices()
	if s.cfg.LocalModel {
		out = append(out, config.ModelConf{Provider: "ollama", Model: s.cfg.OllamaModel, Tier: 0, Currency: "IDR", Enabled: true})
	}
	order := []string{"anthropic", "vikey", "direct"}
	if s.cfg.PrimaryProvider != "" {
		order = append([]string{s.cfg.PrimaryProvider}, slices.DeleteFunc(slices.Clone(order), func(x string) bool { return x == s.cfg.PrimaryProvider })...)
	}
	for _, pid := range order {
		if _, builtin, ok := s.findProvider(pid); !ok || !builtin {
			continue
		}
		for tier := 1; tier <= 4; tier++ {
			m := config.ModelConf{Provider: pid, Model: gateway.APIModels[pid][tier], Tier: tier, Currency: "IDR", Enabled: tier < 4}
			if p, ok := prices[m.Model]; ok {
				m.InputPrice, m.OutputPrice, m.Currency = p[0], p[1], "USD"
			}
			out = append(out, m)
		}
	}
	return out
}

func (s *Service) registerModelRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /models", s.handleModelsPage)
	mux.HandleFunc("GET /api/v1/models-config", s.guard(s.handleModelsGet))
	mux.HandleFunc("POST /api/v1/models-config/list", s.guard(s.handleModelsList))
	mux.HandleFunc("POST /api/v1/models-config/test", s.guard(s.handleModelsTest))
	mux.HandleFunc("POST /api/v1/models-config/save", s.guard(s.handleModelsSave))
}

func (s *Service) handleModelsPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Write(version.BustAssets(modelsHTML))
}

func (s *Service) handleModelsGet(w http.ResponseWriter, r *http.Request) {
	var providers []providerView
	for _, p := range s.builtinProviders() {
		providers = append(providers, providerView{ID: p.ID, Name: p.Name, Type: p.Type, BaseURL: p.BaseURL, Key: Mask(p.APIKey), HasKey: p.APIKey != "", Builtin: true})
	}
	for _, p := range s.cfg.Providers {
		providers = append(providers, providerView{ID: p.ID, Name: p.Name, Type: p.Type, BaseURL: p.BaseURL, Key: Mask(p.APIKey), HasKey: p.APIKey != ""})
	}
	models := s.cfg.Models
	usingDefaults := len(models) == 0
	if usingDefaults {
		models = s.defaultModels()
	}
	if models == nil {
		models = []config.ModelConf{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"providers": providers, "models": models, "using_defaults": usingDefaults,
		"usd_idr": s.cfg.USDToIDR, "known_prices": gateway.ClaudeUSDPrices(), "presets": presets,
	})
}

type providerInput struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	BaseURL string `json:"base_url"`
	APIKey  string `json:"api_key"`
}

// resolve menggabungkan input dengan penyedia tersimpan: penyedia bawaan
// selalu memakai konfigurasi tersimpan; kunci kosong = kunci tersimpan.
func (s *Service) resolve(in providerInput) (config.ProviderConf, error) {
	if stored, builtin, ok := s.findProvider(in.ID); ok && builtin {
		return stored, nil
	} else if ok && strings.TrimSpace(in.APIKey) == "" {
		in.APIKey = stored.APIKey
	}
	p := config.ProviderConf{ID: in.ID, Name: in.Name, Type: in.Type, BaseURL: strings.TrimRight(strings.TrimSpace(in.BaseURL), "/"), APIKey: strings.TrimSpace(in.APIKey)}
	if p.ID == "" {
		p.ID = "uji"
	}
	switch p.Type {
	case config.ProviderAnthropic:
	case config.ProviderOpenAI, config.ProviderOllama:
		if err := checkURL(p.BaseURL); err != nil {
			return p, err
		}
	default:
		return p, fmt.Errorf("jenis penyedia %q tidak dikenal", p.Type)
	}
	return p, nil
}

func checkURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("base URL harus diawali http:// atau https:// (mis. https://openrouter.ai/api/v1)")
	}
	return nil
}

// ClientFor membuat klien gateway untuk satu penyedia (dapat diganti untuk
// pengujian).
func defaultClientFor(p config.ProviderConf) gateway.Provider {
	switch p.Type {
	case config.ProviderAnthropic:
		return gateway.NewAnthropicClientNamed(p.ID, p.APIKey)
	case config.ProviderOllama:
		return gateway.NewOllamaClientNamed(p.ID, p.BaseURL)
	default:
		return gateway.NewOpenAICompatibleClient(p.ID, p.BaseURL, p.APIKey)
	}
}

func (s *Service) handleModelsList(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider providerInput `json:"provider"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "Permintaan tidak valid.")
		return
	}
	p, err := s.resolve(req.Provider)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	client := s.ClientFor(p)
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	var ids []string
	prices := map[string][2]float64{}
	switch c := client.(type) {
	case gateway.ModelPricer:
		var pr map[string][2]float64
		ids, pr, err = c.ListModelsPriced(ctx)
		if pr != nil {
			prices = pr
		}
	case gateway.ModelLister:
		ids, err = c.ListModels(ctx)
	default:
		writeErr(w, http.StatusUnprocessableEntity, "Penyedia ini tidak menyediakan daftar model — isi ID model secara manual.")
		return
	}
	if p.Type == config.ProviderAnthropic {
		for id, kp := range gateway.ClaudeUSDPrices() {
			prices[id] = kp
		}
	}
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, "Gagal mengambil daftar model: "+err.Error())
		return
	}
	sort.Strings(ids)
	if ids == nil {
		ids = []string{}
	}
	// prices: USD per 1 juta token, bila penyedia mencantumkannya.
	writeJSON(w, http.StatusOK, map[string]any{"models": ids, "prices": prices, "free": freeModels(ids, prices, p.Type == config.ProviderOllama)})
}

func (s *Service) handleModelsTest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider providerInput `json:"provider"`
		Model    string        `json:"model"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "Permintaan tidak valid.")
		return
	}
	if strings.TrimSpace(req.Model) == "" {
		writeErr(w, http.StatusUnprocessableEntity, "Isi ID model dulu.")
		return
	}
	p, err := s.resolve(req.Provider)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	start := time.Now()
	c, err := s.ClientFor(p).Complete(ctx, gateway.Request{Model: strings.TrimSpace(req.Model), Prompt: "Uji koneksi IDNBot. Balas hanya dengan: OK"})
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, "Model tidak menjawab: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reply": trimText(c.Reply), "latency_ms": time.Since(start).Milliseconds(),
		"input_tokens": c.Usage.InputTokens, "output_tokens": c.Usage.OutputTokens})
}

var providerIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,31}$`)

func (s *Service) handleModelsSave(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Providers []providerInput    `json:"providers"`
		Models    []config.ModelConf `json:"models"`
	}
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

	// Penyedia tambahan.
	known := map[string]string{} // id → jenis
	for _, p := range s.builtinProviders() {
		known[p.ID] = p.Type
	}
	var providers []config.ProviderConf
	for _, in := range req.Providers {
		in.ID = strings.TrimSpace(in.ID)
		if !providerIDRe.MatchString(in.ID) {
			writeErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("ID penyedia %q tidak valid (huruf kecil, angka, tanda hubung; 2–32 karakter).", in.ID))
			return
		}
		if slices.Contains(reservedProviderIDs, in.ID) {
			writeErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("ID %q dipakai penyedia bawaan — pilih ID lain.", in.ID))
			return
		}
		if _, dup := known[in.ID]; dup {
			writeErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("ID penyedia %q ganda.", in.ID))
			return
		}
		p, err := s.resolve(in)
		if err != nil {
			writeErr(w, http.StatusUnprocessableEntity, in.ID+": "+err.Error())
			return
		}
		if p.Type == config.ProviderAnthropic && p.APIKey == "" {
			writeErr(w, http.StatusUnprocessableEntity, in.ID+": API key wajib diisi.")
			return
		}
		if strings.TrimSpace(p.Name) == "" {
			p.Name = p.ID
		}
		known[p.ID] = p.Type
		providers = append(providers, p)
	}

	// Model.
	seen := map[string]bool{}
	enabled := 0
	for i, m := range req.Models {
		m.Provider, m.Model = strings.TrimSpace(m.Provider), strings.TrimSpace(m.Model)
		label := fmt.Sprintf("Model #%d (%s)", i+1, m.Model)
		_, ok := known[m.Provider]
		switch {
		case !ok:
			writeErr(w, http.StatusUnprocessableEntity, label+": penyedia "+m.Provider+" tidak terdaftar.")
			return
		case m.Model == "" || len(m.Model) > 200 || strings.ContainsAny(m.Model, "\t\r\n"):
			// Spasi di tengah diizinkan: sebagian gateway (mis. Vikey) memakai
			// nama model berspasi. Baris baru/tab tetap ditolak.
			writeErr(w, http.StatusUnprocessableEntity, label+": ID model wajib diisi (satu baris, maks. 200 karakter).")
			return
		case m.Tier < 0 || m.Tier > 4:
			writeErr(w, http.StatusUnprocessableEntity, label+": tier harus 0–4.")
			return
		case m.Currency != "USD" && m.Currency != "IDR":
			writeErr(w, http.StatusUnprocessableEntity, label+": mata uang harus USD atau IDR.")
			return
		case m.InputPrice < 0 || m.OutputPrice < 0 || m.InputPrice > 1e7 || m.OutputPrice > 1e7:
			writeErr(w, http.StatusUnprocessableEntity, label+": harga tidak wajar.")
			return
		case seen[m.Provider+"/"+m.Model]:
			writeErr(w, http.StatusUnprocessableEntity, label+": model yang sama terdaftar dua kali.")
			return
		}
		seen[m.Provider+"/"+m.Model] = true
		if m.Enabled {
			enabled++
			if m.Currency == "USD" && s.cfg.USDToIDR <= 0 && (m.InputPrice > 0 || m.OutputPrice > 0) {
				writeErr(w, http.StatusUnprocessableEntity, label+": harga dalam USD butuh kurs — isi kurs di ⚙ Pengaturan dulu, atau tulis harga dalam Rupiah.")
				return
			}
		}
		req.Models[i] = m
	}
	if enabled == 0 {
		writeErr(w, http.StatusUnprocessableEntity, "Aktifkan minimal satu model.")
		return
	}

	f, _, err := config.ReadFile(s.cfg.ConfigPath)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	f.Providers, f.Models = providers, req.Models
	if err := config.WriteFile(s.cfg.ConfigPath, f); err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal menyimpan: "+err.Error())
		return
	}
	s.mu.Lock()
	s.saved = true
	s.mu.Unlock()
	if s.log != nil {
		s.log.Info("daftar model disimpan; memuat ulang", "penyedia", len(providers), "model", len(req.Models), "aktif", enabled)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	if fl, ok := w.(http.Flusher); ok {
		fl.Flush()
	}
	go func() {
		time.Sleep(700 * time.Millisecond)
		s.restart()
	}()
}
