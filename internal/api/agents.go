package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/store"
)

var agentIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,30}$`)
var slugAgentRe = regexp.MustCompile(`[^a-z0-9]+`)

func agentSlug(name string) string {
	s := strings.Trim(slugAgentRe.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if len(s) > 30 {
		s = strings.Trim(s[:30], "-")
	}
	if len(s) < 2 {
		s = "agent-" + s
	}
	return strings.Trim(s, "-")
}

func (s *Server) registerAgentRoutes() {
	s.mux.HandleFunc("GET /agents", s.limit(page(agentsHTML)))
	s.mux.HandleFunc("GET /api/v1/agents", s.limit(s.auth(s.handleListAgents)))
	s.mux.HandleFunc("POST /api/v1/agents", s.limit(s.auth(s.handleSaveAgent)))
	s.mux.HandleFunc("POST /api/v1/agents/draft", s.limit(s.auth(s.handleDraftAgent)))
	s.mux.HandleFunc("DELETE /api/v1/agents/{id}", s.limit(s.auth(s.handleDeleteAgent)))
	s.mux.HandleFunc("GET /api/v1/agents/{id}/detail", s.limit(s.auth(s.handleAgentDetail)))
	s.mux.HandleFunc("GET /api/v1/agents/{id}/revisions", s.limit(s.auth(s.handleAgentRevisions)))
	s.mux.HandleFunc("POST /api/v1/agents/{id}/revisions/{rev}/restore", s.limit(s.auth(s.handleRestoreAgentRevision)))
	s.mux.HandleFunc("GET /agents/{id}", s.limit(page(agentHTML)))
	s.mux.HandleFunc("POST /api/v1/groups", s.limit(s.auth(s.handleSaveGroup)))
	s.mux.HandleFunc("GET /api/v1/sessions/{id}/info", s.limit(s.auth(s.handleSessionInfo)))
	s.mux.HandleFunc("GET /api/v1/team/board", s.limit(s.auth(s.handleTeamBoard)))
	s.registerTeamRoutes()
}

// handleTeamBoard menampilkan papan tim: pekerjaan yang dibagikan antar
// agent (ask_agent/delegate) beserta status tiap bagian.
func (s *Server) handleTeamBoard(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.TeamBoard(20)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca papan tim", "")
		return
	}
	active := 0
	for _, wk := range list {
		for _, p := range wk.Parts {
			if !store.IsTerminal(p.State) {
				active++
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"work": list, "active": active})
}

// handleSaveGroup membuat (id kosong) atau mengubah grup chat: judul dan
// anggota (minimal 2 agent).
func (s *Server) handleSaveGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID      string   `json:"id"`
		Title   string   `json:"title"`
		Members []string `json:"members"`
		Lead    string   `json:"lead"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || utf8.RuneCountInString(req.Title) > 60 {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "beri nama grup (maks 60 karakter)", "")
		return
	}
	var members []string
	for _, id := range req.Members {
		if _, err := s.store.GetAgent(id); err == nil && !containsStr(members, id) {
			members = append(members, id)
		}
	}
	if len(members) < 2 {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "pilih minimal 2 agent untuk grup", "")
		return
	}
	if req.ID == "" {
		req.ID = "grp_" + newID()
	} else if info := s.store.GetSessionInfo(req.ID); info.Kind != "group" {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "grup tidak ditemukan", "")
		return
	}
	if req.Lead != "" && !containsStr(members, req.Lead) {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "pemimpin grup harus salah satu anggota", "")
		return
	}
	info := store.SessionInfo{ID: req.ID, Kind: "group", AgentID: members[0], Members: members, Title: req.Title, Lead: req.Lead}
	if err := s.store.ConfigureSession(info, "dashboard"); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal menyimpan grup", "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"session": info})
}

func (s *Server) handleSessionInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"session": s.store.GetSessionInfo(r.PathValue("id"))})
}

func containsStr(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

type agentView struct {
	store.Agent
	Usage    store.AgentUsage    `json:"usage"`
	Activity store.AgentActivity `json:"activity"`
}

// activityOf melengkapi status kerja agent (agent nonaktif = "off").
func activityOf(a store.Agent, acts map[string]store.AgentActivity) store.AgentActivity {
	act, ok := acts[a.ID]
	if !ok {
		act = store.AgentActivity{Status: "idle"}
	}
	if !a.Enabled {
		act.Status = "off"
	}
	return act
}

func (s *Server) handleListAgents(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListAgents()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca agent", "")
		return
	}
	usage, _ := s.store.AgentUsageSince(store.MonthStart(time.Now()))
	acts, _ := s.store.AgentActivities()
	out := make([]agentView, 0, len(list))
	for _, a := range list {
		out = append(out, agentView{Agent: a, Usage: usage[a.ID], Activity: activityOf(a, acts)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"agents": out})
}

func cleanNames(in []string) []string {
	out := []string{}
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v != "" && len(v) <= 64 && len(out) < 100 {
			out = append(out, v)
		}
	}
	return out
}

// handleSaveAgent membuat agent baru (id kosong) atau memperbarui agent.
func (s *Server) handleSaveAgent(w http.ResponseWriter, r *http.Request) {
	var a store.Agent
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	bad := func(msg string) { writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", msg, "") }
	if msg := s.cleanAgent(&a); msg != "" {
		bad(msg)
		return
	}
	isNew := a.ID == ""
	if isNew {
		a.ID = s.freeAgentID(agentSlug(a.Name))
	} else if !agentIDRe.MatchString(a.ID) {
		bad("ID agent tidak valid")
		return
	} else if _, err := s.store.GetAgent(a.ID); err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "agent tidak ditemukan", "")
		return
	}
	if a.ID == store.DefaultAgentID {
		a.Enabled = true // agent utama selalu aktif
	}
	if err := s.store.SaveAgent(a); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal menyimpan agent", "")
		return
	}
	action := "agent:update"
	if isNew {
		action = "agent:create"
	}
	s.store.AddAuditEntry("owner", action, a.ID, "saved", "")
	saved, _ := s.store.GetAgent(a.ID)
	writeJSON(w, http.StatusOK, map[string]any{"agent": saved})
}

// cleanAgent merapikan isian agent dan mengembalikan pesan galat bila tidak
// valid ("" = valid). Dipakai saat menyimpan dan mengimpor agent.
func (s *Server) cleanAgent(a *store.Agent) string {
	a.Name, a.Emoji, a.Role = strings.TrimSpace(a.Name), strings.TrimSpace(a.Emoji), strings.TrimSpace(a.Role)
	a.Instructions, a.Model = strings.TrimSpace(a.Instructions), strings.TrimSpace(a.Model)
	a.Skills, a.Tools = cleanNames(a.Skills), cleanNames(a.Tools)
	switch {
	case a.Name == "" || utf8.RuneCountInString(a.Name) > 40:
		return "nama agent wajib diisi (maks 40 karakter)"
	case utf8.RuneCountInString(a.Emoji) > 4:
		return "ikon cukup satu emoji"
	case utf8.RuneCountInString(a.Role) > 200:
		return "peran maksimal 200 karakter"
	case utf8.RuneCountInString(a.Instructions) > 4000:
		return "instruksi maksimal 4000 karakter"
	case a.MemoryMode != store.MemoryShared && a.MemoryMode != store.MemoryPrivate && a.MemoryMode != store.MemoryOff:
		return "mode memori tidak dikenal"
	case a.MonthlyCapIDR < 0 || a.MonthlyCapIDR > 100_000_000:
		return "plafon bulanan tidak wajar"
	case a.Model != "" && !strings.Contains(a.Model, "/"):
		return "model harus berbentuk penyedia/model"
	}
	for _, t := range a.Tools {
		if !s.knownTool(t) {
			return "tool tidak dikenal: " + t
		}
	}
	return ""
}

// freeAgentID mengembalikan base, atau base-2, base-3, … yang belum dipakai.
func (s *Server) freeAgentID(base string) string {
	id := base
	for i := 2; ; i++ {
		if _, err := s.store.GetAgent(id); errors.Is(err, sql.ErrNoRows) {
			return id
		}
		id = base + "-" + itoa(i)
	}
}

func itoa(i int) string {
	b, _ := json.Marshal(i)
	return string(b)
}

func (s *Server) handleDeleteAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteAgent(id); err != nil {
		code := http.StatusUnprocessableEntity
		if errors.Is(err, sql.ErrNoRows) {
			code = http.StatusNotFound
		}
		writeError(w, code, "DELETE_FAILED", err.Error(), "")
		return
	}
	s.store.AddAuditEntry("owner", "agent:delete", id, "deleted", "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// handleAgentDetail mengembalikan rincian satu agent: status, pemakaian 30
// hari (per hari & per model), tugas terbaru, percakapan, dan memori pribadi.
func (s *Server) handleAgentDetail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.store.GetAgent(id)
	if err != nil || a == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "agent tidak ditemukan", "")
		return
	}
	loc, lerr := time.LoadLocation("Asia/Jakarta")
	if lerr != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	now := time.Now().In(loc)
	usage, _ := s.store.AgentUsageSince(store.MonthStart(now))
	acts, _ := s.store.AgentActivities()
	daily, models, totals, err := s.store.AgentUsage(a.ID, now.AddDate(0, 0, -29), now)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca agent", "")
		return
	}
	tasks, _ := s.store.AgentTasks(a.ID, 30)
	sessions, _ := s.store.ListSessionSummaries(300)
	mine := []store.SessionSummary{}
	for _, ss := range sessions {
		in := ss.AgentID == a.ID
		for _, m := range ss.Members {
			in = in || m == a.ID
		}
		if in && len(mine) < 20 {
			mine = append(mine, ss)
		}
	}
	var mems []store.Memory
	if a.MemoryMode == store.MemoryPrivate {
		mems, _ = s.store.ListMemoriesOf("agent:"+a.ID, 100)
	}
	if mems == nil {
		mems = []store.Memory{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"agent":     agentView{Agent: *a, Usage: usage[a.ID], Activity: activityOf(*a, acts)},
		"usage_30d": map[string]any{"totals": totals, "daily": daily, "models": models},
		"tasks":     tasks, "sessions": mine, "memories": mems,
	})
}

// handleDraftAgent menyusun usulan agent dari satu kalimat. Tidak menyimpan
// apa pun: dashboard mengisi formulir agar pemilik meninjau dulu.
func (s *Server) handleDraftAgent(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	n := utf8.RuneCountInString(strings.TrimSpace(body.Description))
	if n < 5 || n > 1000 {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "jelaskan agent yang diinginkan dalam satu kalimat (5–1000 karakter)", "")
		return
	}
	if s.loop == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "penyusun agent tidak aktif", "")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	d, err := s.loop.DraftAgent(ctx, body.Description, langOf(r))
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, d)
	case errors.Is(err, agent.ErrDraftUnclear):
		writeError(w, http.StatusUnprocessableEntity, "DRAFT_UNCLEAR", agent.ErrDraftUnclear.Error(), "")
	case errors.Is(err, agent.ErrDraftBudget):
		writeError(w, http.StatusPaymentRequired, "BUDGET_EXCEEDED", agent.ErrDraftBudget.Error(), "")
	default:
		s.log.Warn("draft agent gagal", "err", err)
		writeError(w, http.StatusBadGateway, "PROVIDER_ERROR", "model gagal menyusun agent, coba lagi", "")
	}
}
