package setup

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/agungmyid-git/idnbot/internal/ghub"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/config"
	"github.com/agungmyid-git/idnbot/internal/scheduler"
)

// advancedSettings adalah pengaturan lanjutan di menu Tools (sebelumnya
// hanya lewat environment variable).
type advancedSettings struct {
	MaxSteps       int    `json:"max_steps"`
	WebFetch       bool   `json:"web_fetch"`
	Embed          bool   `json:"embed"`
	EmbedModel     string `json:"embed_model"`
	EvalCron       string `json:"eval_cron"`
	SkillDraftCron string `json:"skill_draft_cron"`
	SkillDraftTier int    `json:"skill_draft_tier"`
	SkillLearn     string `json:"skill_learn"`
	WeatherCity    string `json:"weather_city"`
	GitHub         bool   `json:"github"`
	GitHubToken    string `json:"github_token"` // kosong = tetap; "-" = hapus
	VaultDir       string `json:"vault_dir"`
	VaultWrite     string `json:"vault_write_folder"`
	WebSearch      bool   `json:"web_search"`
	SearchProvider string `json:"search_provider"`
	SearchKey      string `json:"search_key"` // kosong = tetap; "-" = hapus
	SearchURL      string `json:"search_url"`
	GuestCap       int    `json:"guest_cap_idr"`
	WAPhoneID      string `json:"wa_phone_id"`
	WAToken        string `json:"wa_token"`      // kosong = tetap; "-" = hapus
	WAAppSecret    string `json:"wa_app_secret"` // kosong = tetap; "-" = hapus
	WAAllow        string `json:"wa_allow"`
}

func (s *Service) registerAdvancedRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/settings/advanced", s.guard(s.handleAdvancedGet))
	mux.HandleFunc("POST /api/v1/settings/advanced", s.guard(s.handleAdvancedSave))
	mux.HandleFunc("POST /api/v1/settings/github/test", s.guard(s.handleGitHubTest))
}

func (s *Service) handleAdvancedGet(w http.ResponseWriter, r *http.Request) {
	c := s.cfg
	locked := config.EnvLocked()
	if locked == nil {
		locked = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"settings": advancedSettings{
			MaxSteps: c.MaxSteps, WebFetch: c.WebFetchEnabled, Embed: c.EmbedEnabled, EmbedModel: c.EmbedModel,
			EvalCron: c.EvalCron, SkillDraftCron: c.SkillDraftCron, SkillDraftTier: c.SkillDraftTier, SkillLearn: c.SkillLearn, WeatherCity: c.WeatherCity,
			VaultDir: c.VaultDir, VaultWrite: c.VaultWriteFolder, GitHub: c.GitHubEnabled,
			WebSearch: c.WebSearch, SearchProvider: c.SearchProvider, SearchURL: c.SearchURL, GuestCap: guestCapOr(c.GuestCapIDR), WAPhoneID: c.WAPhoneID, WAAllow: c.WAAllow,
		},
		"search_key": Mask(c.SearchKey), "search_has_key": c.SearchKey != "",
		"wa_token": Mask(c.WAToken), "wa_has_token": c.WAToken != "", "wa_has_secret": c.WAAppSecret != "",
		"wa_verify_token": c.WAVerifyToken,
		"github_token":    Mask(c.GitHubToken), "github_has_token": c.GitHubToken != "",
		"env_locked": locked, "ollama_url": c.OllamaBaseURL, "local_model": c.LocalModel,
	})
}

// handleAdvancedSave memvalidasi, menyimpan ke berkas konfigurasi, lalu
// memuat ulang IDNBot (tool didaftarkan saat mulai).
func (s *Service) handleAdvancedSave(w http.ResponseWriter, r *http.Request) {
	var in advancedSettings
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "Permintaan tidak valid.")
		return
	}
	in.EmbedModel = strings.TrimSpace(in.EmbedModel)
	in.EvalCron = strings.Join(strings.Fields(in.EvalCron), " ")
	in.SkillDraftCron = strings.Join(strings.Fields(in.SkillDraftCron), " ")
	switch {
	case in.MaxSteps < 1 || in.MaxSteps > 100:
		writeErr(w, http.StatusUnprocessableEntity, "Batas langkah agen harus 1–100.")
		return
	case in.Embed && in.EmbedModel == "":
		writeErr(w, http.StatusUnprocessableEntity, "Isi nama model embedding Ollama (mis. qwen3-embedding:0.6b).")
		return
	case in.SkillDraftTier < 0 || in.SkillDraftTier > 3:
		writeErr(w, http.StatusUnprocessableEntity, "Tier penyusun draf skill harus 0–3.")
		return
	}
	in.WeatherCity = strings.Join(strings.Fields(in.WeatherCity), " ")
	if in.WeatherCity == "" {
		in.WeatherCity = "Jakarta"
	}
	if len(in.WeatherCity) > 80 {
		writeErr(w, http.StatusUnprocessableEntity, "Nama kota cuaca terlalu panjang.")
		return
	}
	if in.SkillLearn == "" {
		in.SkillLearn = "ask"
	}
	if in.SkillLearn != "off" && in.SkillLearn != "ask" && in.SkillLearn != "auto" {
		writeErr(w, http.StatusUnprocessableEntity, "Mode belajar dari pengalaman harus Mati, Tanya dulu, atau Otomatis.")
		return
	}
	in.WAPhoneID = strings.TrimSpace(in.WAPhoneID)
	in.WAAllow = strings.Join(strings.FieldsFunc(in.WAAllow, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }), ",")
	if in.WAPhoneID != "" && in.WAAllow == "" {
		writeErr(w, http.StatusUnprocessableEntity, "Isi minimal satu nomor WhatsApp yang diizinkan (nomor pertama = pemilik).")
		return
	}
	if in.GuestCap < 0 || in.GuestCap > 1_000_000 {
		writeErr(w, http.StatusUnprocessableEntity, "Batas biaya pengguna lain harus 0–1.000.000.")
		return
	}
	in.SearchURL = strings.TrimRight(strings.TrimSpace(in.SearchURL), "/")
	if in.SearchProvider == "" {
		in.SearchProvider = "duckduckgo"
	}
	switch in.SearchProvider {
	case "duckduckgo", "brave", "tavily":
	case "searxng":
		if !strings.HasPrefix(in.SearchURL, "http://") && !strings.HasPrefix(in.SearchURL, "https://") {
			writeErr(w, http.StatusUnprocessableEntity, "Isi alamat SearXNG (mis. http://localhost:8888).")
			return
		}
	default:
		writeErr(w, http.StatusUnprocessableEntity, "Mesin pencari tidak dikenal.")
		return
	}
	in.VaultDir = strings.Trim(strings.TrimSpace(in.VaultDir), `"`)
	in.VaultWrite = strings.Trim(strings.TrimSpace(filepath.ToSlash(in.VaultWrite)), "/")
	if in.VaultWrite == "" {
		in.VaultWrite = "IDNBot"
	}
	if strings.Contains(in.VaultWrite, "..") || filepath.IsAbs(in.VaultWrite) {
		writeErr(w, http.StatusUnprocessableEntity, "Folder tulis harus subfolder di dalam vault (mis. IDNBot).")
		return
	}
	if in.VaultDir != "" {
		if st, err := os.Stat(in.VaultDir); err != nil || !st.IsDir() {
			writeErr(w, http.StatusUnprocessableEntity, "Folder vault tidak ditemukan: "+in.VaultDir+" — salin path folder vault dari File Explorer.")
			return
		}
	}
	for label, expr := range map[string]string{"Jadwal evaluasi": in.EvalCron, "Jadwal draf skill": in.SkillDraftCron} {
		if expr == "" {
			continue
		}
		if _, err := scheduler.NextRun(expr, time.Now()); err != nil {
			writeErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("%s tidak valid: %v (contoh: 0 2 * * 0 = Minggu 02.00).", label, err))
			return
		}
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
	locked := config.EnvLocked()
	set := func(field string, apply func()) {
		if !slices.Contains(locked, field) {
			apply()
		}
	}
	set("max_steps", func() { f.MaxSteps = in.MaxSteps })
	set("web_fetch", func() { f.WebFetch = &in.WebFetch })
	set("embed", func() { f.Embed = &in.Embed })
	set("embed_model", func() { f.EmbedModel = in.EmbedModel })
	set("eval_cron", func() { f.EvalCron = &in.EvalCron })
	set("skill_draft_cron", func() { f.SkillDraftCron = &in.SkillDraftCron })
	set("skill_draft_tier", func() { f.SkillDraftTier = &in.SkillDraftTier })
	set("skill_learn", func() { f.SkillLearn = in.SkillLearn })
	set("weather_city", func() { f.WeatherCity = in.WeatherCity })
	set("github", func() { f.GitHub = &in.GitHub })
	set("github_token", func() {
		switch t := strings.TrimSpace(in.GitHubToken); t {
		case "":
		case "-":
			f.GitHubToken = ""
		default:
			f.GitHubToken = t
		}
	})
	set("guest_cap_idr", func() { f.GuestCapIDR = in.GuestCap })
	set("wa_phone_id", func() { f.WAPhoneID = in.WAPhoneID })
	set("wa_allow", func() { f.WAAllow = in.WAAllow })
	keep := func(dst *string, v string) {
		switch v = strings.TrimSpace(v); v {
		case "":
		case "-":
			*dst = ""
		default:
			*dst = v
		}
	}
	set("wa_token", func() { keep(&f.WAToken, in.WAToken) })
	set("wa_app_secret", func() { keep(&f.WAAppSecret, in.WAAppSecret) })
	if f.WAToken != "" && f.WAVerifyToken == "" && !slices.Contains(locked, "wa_verify_token") {
		b := make([]byte, 16)
		rand.Read(b)
		f.WAVerifyToken = hex.EncodeToString(b) // ditempel di Meta saat mendaftarkan webhook
	}
	set("web_search", func() { f.WebSearch = &in.WebSearch })
	set("search_provider", func() { f.SearchProvider = in.SearchProvider })
	set("search_url", func() { f.SearchURL = in.SearchURL })
	set("search_key", func() {
		switch k := strings.TrimSpace(in.SearchKey); k {
		case "":
		case "-":
			f.SearchKey = ""
		default:
			f.SearchKey = k
		}
	})
	set("vault_dir", func() { f.VaultDir = &in.VaultDir })
	set("vault_write_folder", func() { f.VaultWriteFolder = in.VaultWrite })
	if err := config.WriteFile(s.cfg.ConfigPath, f); err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal menyimpan: "+err.Error())
		return
	}
	s.mu.Lock()
	s.saved = true
	s.mu.Unlock()
	if s.log != nil {
		s.log.Info("pengaturan lanjutan disimpan; memuat ulang")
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

// handleGitHubTest memeriksa token GitHub (token baru, atau yang tersimpan).
func (s *Service) handleGitHubTest(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	json.NewDecoder(r.Body).Decode(&in)
	tok := strings.TrimSpace(in.Token)
	if tok == "" {
		tok = s.cfg.GitHubToken
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	c := ghub.New(tok)
	login, err := c.Whoami(ctx)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	// Periksa juga akses ke repositori IDNBot sendiri: token fine-grained
	// bawaan hanya membuka repositori publik, sehingga repo privat 404.
	out := map[string]any{"login": login}
	if repo := s.cfg.UpdateRepo; repo != "" {
		ok, private, push, err := c.RepoAccess(ctx, repo)
		out["repo"] = repo
		out["repo_ok"] = ok
		out["repo_private"] = private
		out["repo_push"] = push
		if err != nil {
			out["repo_error"] = err.Error()
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// guestCapOr menampilkan batas tamu bawaan (Rp10.000) bila belum diatur.
func guestCapOr(n int) int {
	if n <= 0 {
		return 10000
	}
	return n
}
