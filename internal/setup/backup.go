package setup

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/config"
)

// backupSettings adalah pengaturan cadangan otomatis (Beranda → Data).
type backupSettings struct {
	Daily      bool   `json:"daily"`
	CopyDir    string `json:"copy_dir"`
	WithConfig bool   `json:"with_config"`
}

func (s *Service) registerBackupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/settings/backup", s.guard(s.handleBackupGet))
	mux.HandleFunc("POST /api/v1/settings/backup", s.guard(s.handleBackupSave))
	mux.HandleFunc("GET /api/v1/settings/monitor", s.guard(s.handleMonitorGet))
	mux.HandleFunc("POST /api/v1/settings/monitor", s.guard(s.handleMonitorSave))
}

func (s *Service) handleMonitorGet(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"alerts": s.cfg.MonitorAlerts, "weekly": s.cfg.WeeklyReport,
		"locked": slices.Contains(config.EnvLocked(), "monitor_alerts"), "weekly_locked": slices.Contains(config.EnvLocked(), "weekly_report"),
		"telegram": s.cfg.TelegramToken != ""})
}

// handleMonitorSave menyalakan/mematikan peringatan Telegram dari halaman Sistem.
func (s *Service) handleMonitorSave(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Alerts *bool `json:"alerts"`
		Weekly *bool `json:"weekly"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "Permintaan tidak valid.")
		return
	}
	if in.Alerts != nil && slices.Contains(config.EnvLocked(), "monitor_alerts") {
		writeErr(w, http.StatusConflict, "Diatur lewat environment (IDNBOT_MONITOR_ALERTS).")
		return
	}
	if in.Weekly != nil && slices.Contains(config.EnvLocked(), "weekly_report") {
		writeErr(w, http.StatusConflict, "Diatur lewat environment (IDNBOT_WEEKLY_REPORT).")
		return
	}
	f, _, err := config.ReadFile(s.cfg.ConfigPath)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if in.Alerts != nil {
		f.MonitorAlerts = in.Alerts
	}
	if in.Weekly != nil {
		f.WeeklyReport = in.Weekly
	}
	if err := config.WriteFile(s.cfg.ConfigPath, f); err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal menyimpan: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	if fl, ok := w.(http.Flusher); ok {
		fl.Flush()
	}
	go func() {
		time.Sleep(500 * time.Millisecond)
		s.restart()
	}()
}

func (s *Service) handleBackupGet(w http.ResponseWriter, r *http.Request) {
	c := s.cfg
	locked := config.EnvLocked()
	if locked == nil {
		locked = []string{}
	}
	dir, _ := filepath.Abs(c.BackupDir)
	writeJSON(w, http.StatusOK, map[string]any{
		"settings":   backupSettings{Daily: c.BackupDaily, CopyDir: c.BackupCopyDir, WithConfig: c.BackupWithConfig},
		"backup_dir": dir, "env_locked": locked,
	})
}

// handleBackupSave menyimpan pengaturan cadangan lalu memuat ulang IDNBot.
func (s *Service) handleBackupSave(w http.ResponseWriter, r *http.Request) {
	var in backupSettings
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "Permintaan tidak valid.")
		return
	}
	in.CopyDir = strings.Trim(strings.TrimSpace(in.CopyDir), `"`)
	if in.CopyDir != "" {
		if !filepath.IsAbs(in.CopyDir) {
			writeErr(w, http.StatusUnprocessableEntity, "Tulis path lengkap folder salinan, mis. C:\\Users\\Nama\\My Drive\\Cadangan IDNBot.")
			return
		}
		if err := os.MkdirAll(in.CopyDir, 0o750); err != nil {
			writeErr(w, http.StatusUnprocessableEntity, "Folder salinan tidak bisa dibuat: "+err.Error())
			return
		}
		probe := filepath.Join(in.CopyDir, ".idnbot-probe")
		if err := os.WriteFile(probe, nil, 0o600); err != nil {
			writeErr(w, http.StatusUnprocessableEntity, "Folder salinan tidak bisa ditulisi: "+err.Error())
			return
		}
		os.Remove(probe)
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
	if !slices.Contains(locked, "backup_daily") {
		f.BackupDaily = &in.Daily
	}
	if !slices.Contains(locked, "backup_copy_dir") {
		f.BackupCopyDir = &in.CopyDir
	}
	f.BackupWithConfig = &in.WithConfig
	if err := config.WriteFile(s.cfg.ConfigPath, f); err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal menyimpan: "+err.Error())
		return
	}
	s.mu.Lock()
	s.saved = true
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	if fl, ok := w.(http.Flusher); ok {
		fl.Flush()
	}
	go func() {
		time.Sleep(700 * time.Millisecond)
		s.restart()
	}()
}
