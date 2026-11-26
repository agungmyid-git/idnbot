package setup

import (
	"encoding/json"
	"fmt"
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
	VaultDir       string `json:"vault_dir"`
	VaultWrite     string `json:"vault_write_folder"`
}

func (s *Service) registerAdvancedRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/settings/advanced", s.guard(s.handleAdvancedGet))
	mux.HandleFunc("POST /api/v1/settings/advanced", s.guard(s.handleAdvancedSave))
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
			EvalCron: c.EvalCron, SkillDraftCron: c.SkillDraftCron, SkillDraftTier: c.SkillDraftTier,
			VaultDir: c.VaultDir, VaultWrite: c.VaultWriteFolder,
		},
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
