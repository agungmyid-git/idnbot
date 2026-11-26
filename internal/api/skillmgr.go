package api

import (
	"context"
	"encoding/json"
	"github.com/agungmyid-git/idnbot/internal/store"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/agungmyid-git/idnbot/internal/skills"
)

// skillManager menghubungkan menu Skill dengan direktori skill: pasang dari
// tautan/teks, aktif/mati, hapus, lalu muat ulang tanpa restart.
type skillManager struct {
	mu      sync.Mutex
	dir     string
	reload  func() error
	fetcher *skills.Fetcher
}

// SetSkillManager mengaktifkan pengelolaan skill di menu Skill. dir adalah
// direktori skill terpasang; reload memuat ulang skill (dan memanggil
// SetSkills) setelah perubahan.
func (s *Server) SetSkillManager(dir string, reload func() error) {
	s.skillMgr = &skillManager{dir: dir, reload: reload, fetcher: skills.NewFetcher()}
}

func (s *Server) registerSkillRoutes() {
	s.mux.HandleFunc("GET /skills", s.limit(page(skillsHTML)))
	s.mux.HandleFunc("GET /api/v1/skills/history", s.limit(s.auth(s.handleSkillHistory)))
	s.mux.HandleFunc("GET /api/v1/skills/{name}", s.limit(s.auth(s.handleGetSkill)))
	s.mux.HandleFunc("POST /api/v1/skills/fetch", s.limit(s.auth(s.handleFetchSkill)))
	s.mux.HandleFunc("POST /api/v1/skills/preview", s.limit(s.auth(s.handlePreviewSkill)))
	s.mux.HandleFunc("POST /api/v1/skills/install", s.limit(s.auth(s.handleInstallSkill)))
	s.mux.HandleFunc("POST /api/v1/skills/{name}/enabled", s.limit(s.auth(s.handleEnableSkill)))
	s.mux.HandleFunc("DELETE /api/v1/skills/{name}", s.limit(s.auth(s.handleDeleteSkill)))
}

func (s *Server) knownTool(name string) bool {
	_, err := s.toolReg.Get(name)
	return err == nil
}

func (s *Server) currentSkill(name string) *skills.Skill {
	if cur := s.skills.Load(); cur != nil {
		return cur.set.Lookup(name)
	}
	return nil
}

func (s *Server) mgr(w http.ResponseWriter) *skillManager {
	if s.skillMgr == nil || s.skillMgr.dir == "" {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "pengelolaan skill tidak aktif (IDNBOT_SKILLS_DIR kosong)", "")
		return nil
	}
	return s.skillMgr
}

// handleGetSkill mengembalikan detail skill beserta isi instruksinya.
func (s *Server) handleGetSkill(w http.ResponseWriter, r *http.Request) {
	sk := s.currentSkill(r.PathValue("name"))
	if sk == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "skill tidak ditemukan", "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"skill": sk, "body": sk.Body})
}

// handleFetchSkill mengambil SKILL.md dari tautan lalu menormalkannya untuk
// pratinjau. Belum ada yang dipasang.
func (s *Server) handleFetchSkill(w http.ResponseWriter, r *http.Request) {
	m := s.mgr(w)
	if m == nil {
		return
	}
	var req struct {
		URL      string `json:"url"`
		Triggers string `json:"triggers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.URL) == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "tempel tautan skill dulu", "")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 40*time.Second)
	defer cancel()
	got, err := m.fetcher.Fetch(ctx, req.URL)
	if err != nil {
		s.store.AddAuditEntry("owner", "skill:install_failed", req.URL, "gagal mengambil: "+err.Error(), "")
		writeError(w, http.StatusUnprocessableEntity, "FETCH_FAILED", err.Error(), "")
		return
	}
	if len(got.Candidates) > 0 {
		writeJSON(w, http.StatusOK, map[string]any{"candidates": got.Candidates})
		return
	}
	s.writePreview(w, got.Content, req.Triggers, got.SourceURL)
}

// handlePreviewSkill menormalkan skill yang ditulis/ditempel pemilik.
func (s *Server) handlePreviewSkill(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content   string `json:"content"`
		Triggers  string `json:"triggers"`
		SourceURL string `json:"source_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	s.writePreview(w, req.Content, req.Triggers, req.SourceURL)
}

func (s *Server) writePreview(w http.ResponseWriter, content, triggers, source string) {
	d, err := skills.Normalize(content, triggers, source, s.knownTool)
	if err != nil {
		if source != "" {
			s.store.AddAuditEntry("owner", "skill:install_failed", source, "ditolak: "+err.Error(), "")
		}
		writeError(w, http.StatusUnprocessableEntity, "INVALID_SKILL", err.Error(), "")
		return
	}
	if d.Warnings == nil {
		d.Warnings = []string{}
	}
	existing := s.currentSkill(d.Skill.Name)
	writeJSON(w, http.StatusOK, map[string]any{
		"preview": d, "source_url": source,
		"exists": existing != nil, "exists_builtin": existing != nil && existing.Builtin,
	})
}

// handleInstallSkill memasang skill (isi hasil pratinjau) lalu memuat ulang.
func (s *Server) handleInstallSkill(w http.ResponseWriter, r *http.Request) {
	m := s.mgr(w)
	if m == nil {
		return
	}
	var req struct {
		Content   string `json:"content"`
		Triggers  string `json:"triggers"`
		SourceURL string `json:"source_url"`
		Replace   bool   `json:"replace"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	d, err := skills.Normalize(req.Content, req.Triggers, req.SourceURL, s.knownTool)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "INVALID_SKILL", err.Error(), "")
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if ex := s.currentSkill(d.Skill.Name); ex != nil && !ex.Builtin && !req.Replace {
		writeError(w, http.StatusConflict, "EXISTS", "skill \""+d.Skill.Name+"\" sudah terpasang", "")
		return
	}
	sk, err := skills.Install(m.dir, d.Content, req.Replace)
	if err != nil {
		s.store.AddAuditEntry("owner", "skill:install_failed", d.Skill.Name, "gagal memasang: "+err.Error(), req.SourceURL)
		writeError(w, http.StatusUnprocessableEntity, "INSTALL_FAILED", err.Error(), "")
		return
	}
	_ = skills.SetEnabled(m.dir, sk.Name, true)
	if err := m.reload(); err != nil {
		writeError(w, http.StatusInternalServerError, "RELOAD_FAILED", err.Error(), "")
		return
	}
	s.store.AddAuditEntry("owner", "skill:install", sk.Name, "installed", req.SourceURL)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": sk.Name})
}

func (s *Server) handleEnableSkill(w http.ResponseWriter, r *http.Request) {
	m := s.mgr(w)
	if m == nil {
		return
	}
	name := r.PathValue("name")
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	if s.currentSkill(name) == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "skill tidak ditemukan", "")
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := skills.SetEnabled(m.dir, name, req.Enabled); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", err.Error(), "")
		return
	}
	if err := m.reload(); err != nil {
		writeError(w, http.StatusInternalServerError, "RELOAD_FAILED", err.Error(), "")
		return
	}
	state := "disabled"
	if req.Enabled {
		state = "enabled"
	}
	s.store.AddAuditEntry("owner", "skill:"+state, name, state, "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDeleteSkill(w http.ResponseWriter, r *http.Request) {
	m := s.mgr(w)
	if m == nil {
		return
	}
	sk := s.currentSkill(r.PathValue("name"))
	if sk == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "skill tidak ditemukan", "")
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := skills.Remove(m.dir, sk); err != nil {
		code := http.StatusUnprocessableEntity
		if os.IsNotExist(err) {
			code = http.StatusNotFound
		}
		writeError(w, code, "DELETE_FAILED", err.Error(), "")
		return
	}
	if err := m.reload(); err != nil {
		writeError(w, http.StatusInternalServerError, "RELOAD_FAILED", err.Error(), "")
		return
	}
	s.store.AddAuditEntry("owner", "skill:delete", sk.Name, "deleted", "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// handleSkillHistory mengembalikan riwayat pasang/hapus/aktif/mati skill —
// termasuk percobaan pasang yang gagal beserta alasannya.
func (s *Server) handleSkillHistory(w http.ResponseWriter, r *http.Request) {
	entries, err := s.store.ListAuditEntries(2000)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca riwayat", "")
		return
	}
	out := []store.AuditEntry{}
	for _, e := range entries {
		if strings.HasPrefix(e.Action, "skill:") && len(out) < 100 {
			out = append(out, e)
		}
	}
	dir := ""
	if s.skillMgr != nil {
		dir, _ = filepath.Abs(s.skillMgr.dir)
	}
	writeJSON(w, http.StatusOK, map[string]any{"history": out, "dir": dir})
}
