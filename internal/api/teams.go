package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/agungmyid-git/idnbot/internal/agentmd"
	"github.com/agungmyid-git/idnbot/internal/store"
)

func (s *Server) registerTeamRoutes() {
	s.mux.HandleFunc("GET /api/v1/agents/{id}/export", s.limit(s.auth(s.handleExportAgent)))
	s.mux.HandleFunc("POST /api/v1/agents/import", s.limit(s.auth(s.handleImportAgent)))
	s.mux.HandleFunc("GET /api/v1/teams/templates", s.limit(s.auth(s.handleTeamTemplates)))
	s.mux.HandleFunc("POST /api/v1/teams/templates/{id}", s.limit(s.auth(s.handleUseTeam)))
}

// handleExportAgent mengunduh satu agent sebagai berkas Markdown.
func (s *Server) handleExportAgent(w http.ResponseWriter, r *http.Request) {
	a, err := s.store.GetAgent(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "agent tidak ditemukan", "")
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+a.ID+`.md"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(agentmd.Format(*a)))
}

// handleImportAgent membuat agent baru dari berkas Markdown. Agent yang
// sudah ada tidak pernah ditimpa: bila ID-nya terpakai, dipakai ID lain.
func (s *Server) handleImportAgent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Markdown string `json:"markdown"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4*agentmd.MaxSize)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	a, err := agentmd.Parse(req.Markdown)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error(), "")
		return
	}
	if msg := s.cleanAgent(&a); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", msg, "")
		return
	}
	base := a.ID
	if !agentIDRe.MatchString(base) || base == store.DefaultAgentID {
		base = agentSlug(a.Name)
	}
	a.ID, a.Enabled = s.freeAgentID(base), true
	if err := s.store.SaveAgentFrom(a, store.RevSourceImport); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal menyimpan agent", "")
		return
	}
	s.store.AddAuditEntry("owner", "agent:import", a.ID, "saved", "")
	saved, _ := s.store.GetAgent(a.ID)
	writeJSON(w, http.StatusOK, map[string]any{"agent": saved})
}

type teamView struct {
	agentmd.Team
	Have []string `json:"have"` // ID agent templat yang sudah ada
}

func (s *Server) handleTeamTemplates(w http.ResponseWriter, r *http.Request) {
	out := []teamView{}
	for _, t := range agentmd.Teams() {
		v := teamView{Team: t, Have: []string{}}
		for _, a := range t.Agents {
			if _, err := s.store.GetAgent(a.ID); err == nil {
				v.Have = append(v.Have, a.ID)
			}
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, map[string]any{"teams": out})
}

// handleUseTeam memasang templat tim sekali klik: membuat agent yang belum
// ada (agent dengan ID sama dipakai ulang apa adanya, diaktifkan bila mati),
// lalu membuat grup chat dengan pemimpinnya.
func (s *Server) handleUseTeam(w http.ResponseWriter, r *http.Request) {
	t, ok := agentmd.TeamByID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "templat tim tidak ditemukan", "")
		return
	}
	created, reused := []string{}, []string{}
	var members []string
	for _, a := range t.Agents {
		cur, err := s.store.GetAgent(a.ID)
		switch {
		case err == nil:
			if !cur.Enabled {
				cur.Enabled = true
				if err := s.store.SaveAgentFrom(*cur, store.RevSourceTeam); err != nil {
					writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal menyimpan agent", "")
					return
				}
			}
			reused = append(reused, a.ID)
		case errors.Is(err, sql.ErrNoRows):
			if msg := s.cleanAgent(&a); msg != "" {
				writeError(w, http.StatusInternalServerError, "INTERNAL", msg, "")
				return
			}
			if err := s.store.SaveAgentFrom(a, store.RevSourceTeam); err != nil {
				writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal menyimpan agent", "")
				return
			}
			s.store.AddAuditEntry("owner", "agent:create", a.ID, "team:"+t.ID, "")
			created = append(created, a.ID)
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal menyimpan agent", "")
			return
		}
		members = append(members, a.ID)
	}
	info := store.SessionInfo{ID: "grp_" + newID(), Kind: "group", AgentID: t.Lead, Members: members, Title: t.Title, Lead: t.Lead}
	if err := s.store.ConfigureSession(info, "dashboard"); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal menyimpan grup", "")
		return
	}
	s.store.AddAuditEntry("owner", "team:create", info.ID, t.ID, "")
	writeJSON(w, http.StatusOK, map[string]any{"session": info, "created": created, "reused": reused})
}
