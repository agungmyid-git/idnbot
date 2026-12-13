package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/agungmyid-git/idnbot/internal/store"
)

// handleAgentRevisions mengembalikan riwayat revisi konfigurasi agent,
// terbaru lebih dulu.
func (s *Server) handleAgentRevisions(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.store.GetAgent(id); err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "agent tidak ditemukan", "")
		return
	}
	list, err := s.store.ListAgentRevisions(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca riwayat agent", "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"revisions": list})
}

// handleRestoreAgentRevision mengembalikan konfigurasi agent ke revisi
// tertentu. Pemulihan dicatat sebagai revisi baru, jadi bisa dibatalkan lagi.
func (s *Server) handleRestoreAgentRevision(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	revID, err := strconv.ParseInt(r.PathValue("rev"), 10, 64)
	if err != nil || revID <= 0 {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "nomor revisi tidak valid", "")
		return
	}
	if _, err := s.store.GetAgent(id); err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "agent tidak ditemukan", "")
		return
	}
	rev, err := s.store.GetAgentRevision(id, revID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "revisi tidak ditemukan", "")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca revisi", "")
		return
	}
	a := rev.Agent
	// Periksa ulang: tool atau batas isian bisa berubah sejak revisi dibuat.
	if msg := s.cleanAgent(&a); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "revisi ini tidak bisa dipulihkan: "+msg, "")
		return
	}
	if a.ID == store.DefaultAgentID {
		a.Enabled = true // agent utama selalu aktif
	}
	if err := s.store.RestoreAgentRevision(a, revID); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal memulihkan agent", "")
		return
	}
	s.store.AddAuditEntry("owner", "agent:restore", id, "revision:"+strconv.FormatInt(revID, 10), "")
	saved, _ := s.store.GetAgent(id)
	writeJSON(w, http.StatusOK, map[string]any{"agent": saved})
}
