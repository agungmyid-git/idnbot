package api

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/agungmyid-git/idnbot/internal/mission"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tidy"
)

//go:embed missions.html
var missionsHTML []byte

// SetMissions memasang penjalan misi.
func (s *Server) SetMissions(r *mission.Runner) { s.missions = r }

func (s *Server) registerMissionRoutes() {
	s.mux.HandleFunc("GET /missions", s.limit(page(missionsHTML)))
	s.mux.HandleFunc("GET /api/v1/missions", s.limit(s.auth(s.handleListMissions)))
	s.mux.HandleFunc("POST /api/v1/missions", s.limit(s.auth(s.handleStartMission)))
	s.mux.HandleFunc("GET /api/v1/missions/{id}", s.limit(s.auth(s.handleGetMission)))
	s.mux.HandleFunc("POST /api/v1/missions/{id}/cancel", s.limit(s.auth(s.handleCancelMission)))
	s.mux.HandleFunc("POST /api/v1/missions/{id}/resume", s.limit(s.auth(s.handleResumeMission)))
	s.mux.HandleFunc("DELETE /api/v1/missions/{id}", s.limit(s.auth(s.handleDeleteMission)))
}

type missionView struct {
	store.Mission
	CostIDR int `json:"cost_idr"`
	Done    int `json:"done"`
}

func (s *Server) missionView(m store.Mission) missionView {
	v := missionView{Mission: m, CostIDR: s.store.MissionCost(m.ID)}
	for _, st := range m.Plan {
		if st.State == "done" {
			v.Done++
		}
	}
	return v
}

func (s *Server) missionsOff(w http.ResponseWriter) bool {
	if s.missions == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "fitur misi tidak aktif", "")
		return true
	}
	return false
}

func (s *Server) handleListMissions(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListMissions(50)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca misi", "")
		return
	}
	out := make([]missionView, 0, len(list))
	for _, m := range list {
		// Daftar cukup ringkas: hasil langkah tidak dikirim.
		for i := range m.Plan {
			m.Plan[i].Result = ""
		}
		v := s.missionView(m)
		v.Result = ""
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"missions": out, "default_cap_idr": mission.DefaultCapIDR, "max_cap_idr": mission.MaxCapIDR, "max_active": mission.MaxActive,
	})
}

func (s *Server) handleStartMission(w http.ResponseWriter, r *http.Request) {
	if s.missionsOff(w) {
		return
	}
	var body struct {
		Goal    string `json:"goal"`
		AgentID string `json:"agent_id"`
		CapIDR  int    `json:"cap_idr"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	if body.CapIDR < 0 || body.CapIDR > mission.MaxCapIDR {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "batas biaya misi harus 0–100000", "")
		return
	}
	m, err := s.missions.Start(body.Goal, body.AgentID, body.CapIDR)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, s.missionView(*m))
	case errors.Is(err, mission.ErrGoal):
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "tulis tujuan misi (10–2000 karakter)", "")
	case errors.Is(err, mission.ErrTooMany):
		writeError(w, http.StatusConflict, "CONFLICT", "sudah ada 2 misi yang berjalan — tunggu salah satu selesai", "")
	default:
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "agent tidak ditemukan atau nonaktif", "")
	}
}

func (s *Server) handleGetMission(w http.ResponseWriter, r *http.Request) {
	m, err := s.store.GetMission(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "misi tidak ditemukan", "")
		return
	}
	writeJSON(w, http.StatusOK, s.missionView(*m))
}

func (s *Server) handleCancelMission(w http.ResponseWriter, r *http.Request) {
	if s.missionsOff(w) {
		return
	}
	s.missionResult(w, s.missions.Cancel(r.PathValue("id")))
}

func (s *Server) handleResumeMission(w http.ResponseWriter, r *http.Request) {
	if s.missionsOff(w) {
		return
	}
	var body struct {
		CapIDR int `json:"cap_idr"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	s.missionResult(w, s.missions.Resume(r.PathValue("id"), body.CapIDR))
}

func (s *Server) handleDeleteMission(w http.ResponseWriter, r *http.Request) {
	err := s.store.DeleteMission(r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusConflict, "CONFLICT", "misi tidak ditemukan atau masih berjalan", "")
		return
	}
	s.missionResult(w, err)
}

func (s *Server) missionResult(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case errors.Is(err, store.ErrMissionNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "misi tidak ditemukan", "")
	case errors.Is(err, mission.ErrNotActive):
		writeError(w, http.StatusConflict, "CONFLICT", "misi tidak sedang berjalan", "")
	case errors.Is(err, mission.ErrNotPaused):
		writeError(w, http.StatusConflict, "CONFLICT", "hanya misi yang terjeda atau gagal yang bisa dilanjutkan", "")
	case errors.Is(err, mission.ErrTooMany):
		writeError(w, http.StatusConflict, "CONFLICT", "sudah ada 2 misi yang berjalan — tunggu salah satu selesai", "")
	default:
		s.log.Error("misi", "error", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal memproses misi", "")
	}
}

// SetTidier memasang perapian memori (tombol "Rapikan sekarang").
func (s *Server) SetTidier(t *tidy.Tidier) {
	s.tidier = t
	s.mux.HandleFunc("GET /api/v1/memory/tidy", s.limit(s.auth(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"last": t.Last()})
	})))
	s.mux.HandleFunc("POST /api/v1/memory/tidy", s.limit(s.auth(func(w http.ResponseWriter, r *http.Request) {
		if !s.tidyBusy.CompareAndSwap(false, true) {
			writeError(w, http.StatusConflict, "CONFLICT", "perapian memori sedang berjalan", "")
			return
		}
		defer s.tidyBusy.Store(false)
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
		defer cancel()
		rep := t.Run(ctx, 7*24*time.Hour)
		writeJSON(w, http.StatusOK, rep)
	})))
}
