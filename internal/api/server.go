// Package api menyediakan HTTP server IDNBot (REST /api/v1, kontrak G2)
// dan dashboard P0 (FR-019).
package api

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/agungmyid-git/idnbot/internal/auth"
	"github.com/agungmyid-git/idnbot/internal/backup"
	"github.com/agungmyid-git/idnbot/internal/files"
	"github.com/agungmyid-git/idnbot/internal/i18n"
	"github.com/agungmyid-git/idnbot/internal/update"
	"github.com/agungmyid-git/idnbot/internal/vault"
	"github.com/agungmyid-git/idnbot/internal/version"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/channel"
	"github.com/agungmyid-git/idnbot/internal/eval"
	"github.com/agungmyid-git/idnbot/internal/evolve"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/mission"
	"github.com/agungmyid-git/idnbot/internal/scheduler"
	"github.com/agungmyid-git/idnbot/internal/skills"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tidy"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

//go:embed dashboard.html
var dashboardHTML []byte

var dashboardPage = version.BustAssets(dashboardHTML)

//go:embed usage.html
var usageHTML []byte

//go:embed chat.html
var chatHTML []byte

//go:embed skills.html
var skillsHTML []byte

//go:embed memory.html
var memoryHTML []byte

//go:embed tools.html
var toolsHTML []byte

//go:embed about.html
var aboutHTML []byte

//go:embed agent.html
var agentHTML []byte

//go:embed agents.html
var agentsHTML []byte

// page menyajikan halaman HTML statis (tanpa data; data lewat API ber-token).
func page(html []byte) http.HandlerFunc {
	html = version.BustAssets(html)
	return func(w http.ResponseWriter, r *http.Request) {
		noCache(w)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(html)
	}
}

// assetsFS berisi CSS/JS bersama semua halaman (dashboard, Model AI,
// Pengaturan): satu sistem desain, tema terang/gelap, sidebar.
//
//go:embed assets
var assetsFS embed.FS

// TelegramStatusProvider menyediakan status kanal Telegram
// (diimplementasikan oleh channel.Telegram).
type TelegramStatusProvider interface {
	Status() channel.TelegramStatus
}

// Server adalah HTTP server IDNBot.
type Server struct {
	store       *store.Store
	loop        *agent.Loop
	toolReg     *tools.Registry
	mem         *memory.Service
	authToken   string
	skills      atomic.Pointer[skillsState]
	unpriced    atomic.Pointer[[]string]
	skillMgr    *skillManager
	vault       *vault.Vault
	updater     *update.Updater
	codes       *auth.Codes
	oauth       *oauthSetup
	sys         *systemState
	backupPaths backup.Paths
	backupVer   string
	restart     func()
	relaunch    func()
	files       *files.Store
	missions    *mission.Runner
	tidier      *tidy.Tidier
	hookNotify  func(ctx context.Context, text string) error
	hookLimit   hookLimiter
	remote      remoteState
	waEnabled   bool
	tidyBusy    atomic.Bool
	mcp         []MCPStatus
	evals       *eval.Runner
	tg          TelegramStatusProvider
	drafter     *evolve.Drafter
	shutdown    func()
	backupDir   string
	startedAt   time.Time
	log         *slog.Logger
	mux         *http.ServeMux
	limiter     *rateLimiter
}

// New membuat server baru. authToken kosong berarti tanpa autentikasi
// (hanya untuk pengembangan lokal).
func New(st *store.Store, loop *agent.Loop, toolReg *tools.Registry, mem *memory.Service, authToken, backupDir string, log *slog.Logger) *Server {
	s := &Server{store: st, loop: loop, toolReg: toolReg, mem: mem, authToken: authToken, backupDir: backupDir, startedAt: time.Now(), log: log, mux: http.NewServeMux(), limiter: newRateLimiter(defaultRatePerSecond, defaultBurst), codes: auth.NewCodes()}
	// Halaman dashboard sendiri tidak berisi data (semua data lewat API yang
	// wajib token), jadi disajikan tanpa token agar layar login di dalamnya
	// tampil — sebelumnya browser hanya menerima JSON 401.
	s.mux.HandleFunc("GET /{$}", s.limit(s.handleDashboard))
	// Halaman Chat (tanpa data; data diambil lewat API ber-token).
	s.mux.HandleFunc("GET /chat", s.limit(page(chatHTML)))
	s.mux.HandleFunc("GET /usage", s.limit(page(usageHTML)))
	s.mux.HandleFunc("GET /memory", s.limit(page(memoryHTML)))
	s.mux.HandleFunc("GET /tools", s.limit(page(toolsHTML)))
	s.mux.HandleFunc("GET /about", s.limit(page(aboutHTML)))
	s.mux.HandleFunc("GET /system", s.limit(page(systemHTML)))
	s.mux.HandleFunc("GET /api/v1/system", s.limit(s.auth(s.handleSystem)))
	s.mux.HandleFunc("GET /api/v1/system/history", s.limit(s.auth(s.handleSystemHistory)))
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.Handle("GET /assets/", assetHandler())
	s.mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/assets/favicon.ico"
		assetHandler().ServeHTTP(w, r2)
	})
	// PWA: manifest & service worker di akar agar cakupannya seluruh dashboard.
	s.mux.HandleFunc("GET /manifest.webmanifest", serveAsset("manifest.webmanifest", "application/manifest+json"))
	s.mux.HandleFunc("GET /sw.js", serveAsset("sw.js", "text/javascript; charset=utf-8"))
	s.mux.HandleFunc("POST /api/v1/shutdown", s.limit(s.auth(s.handleShutdown)))
	s.mux.HandleFunc("GET /metrics", s.limit(s.auth(s.handleMetrics)))
	s.mux.HandleFunc("POST /api/v1/chat", s.limit(s.auth(s.handleChat)))
	s.mux.HandleFunc("GET /api/v1/tasks", s.limit(s.auth(s.handleListTasks)))
	s.mux.HandleFunc("GET /api/v1/tasks/{id}", s.limit(s.auth(s.handleGetTask)))
	s.mux.HandleFunc("POST /api/v1/tasks/{id}/cancel", s.limit(s.auth(s.handleCancelTask)))
	s.mux.HandleFunc("GET /api/v1/approvals", s.limit(s.auth(s.handleListApprovals)))
	s.mux.HandleFunc("POST /api/v1/approvals/{id}/decide", s.limit(s.auth(s.handleDecideApproval)))
	s.mux.HandleFunc("GET /api/v1/costs", s.limit(s.auth(s.handleCosts)))
	s.mux.HandleFunc("GET /api/v1/tools", s.limit(s.auth(s.handleListTools)))
	s.mux.HandleFunc("POST /api/v1/tools/{name}/rule", s.limit(s.auth(s.handleToolRule)))
	s.mux.HandleFunc("GET /api/v1/skills", s.limit(s.auth(s.handleListSkills)))
	s.registerSkillRoutes()
	s.registerAgentRoutes()
	s.registerMissionRoutes()
	s.registerWebhookRoutes()
	s.registerReportRoutes()
	s.mux.HandleFunc("GET /api/v1/remote", s.limit(s.auth(s.handleRemoteStatus)))
	s.mux.HandleFunc("GET /api/v1/mcp/status", s.limit(s.auth(func(w http.ResponseWriter, r *http.Request) {
		list := s.mcp
		if list == nil {
			list = []MCPStatus{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"servers": list})
	})))
	s.mux.HandleFunc("POST /api/v1/files", s.limit(s.auth(s.handleUploadFile)))
	s.mux.HandleFunc("GET /api/v1/vault/status", s.limit(s.auth(s.handleVaultStatus)))
	s.mux.HandleFunc("POST /api/v1/vault/reindex", s.limit(s.auth(s.handleVaultReindex)))
	s.mux.HandleFunc("GET /api/v1/vault/search", s.limit(s.auth(s.handleVaultSearch)))
	s.mux.HandleFunc("POST /api/v1/vault/test-write", s.limit(s.auth(s.handleVaultTestWrite)))
	s.mux.HandleFunc("GET /api/v1/auth/methods", s.limit(s.handleAuthMethods))
	s.mux.HandleFunc("POST /api/v1/auth/code", s.limit(s.handleAuthCode))
	s.mux.HandleFunc("POST /api/v1/auth/verify", s.limit(s.handleAuthVerify))
	s.registerOAuthRoutes()
	s.mux.HandleFunc("GET /api/v1/messages/search", s.limit(s.auth(s.handleSearchMessages)))
	s.mux.HandleFunc("GET /api/v1/usage", s.limit(s.auth(s.handleUsage)))
	s.mux.HandleFunc("GET /api/v1/update", s.limit(s.auth(s.handleUpdateStatus)))
	s.mux.HandleFunc("POST /api/v1/update/check", s.limit(s.auth(s.handleUpdateCheck)))
	s.mux.HandleFunc("POST /api/v1/update/apply", s.limit(s.auth(s.handleUpdateApply)))
	s.mux.HandleFunc("GET /api/v1/skill-proposals", s.limit(s.auth(s.handleListSkillProposals)))
	s.mux.HandleFunc("POST /api/v1/skill-proposals/draft", s.limit(s.auth(s.handleDraftSkill)))
	s.mux.HandleFunc("POST /api/v1/skill-proposals/{id}/decide", s.limit(s.auth(s.handleDecideSkillProposal)))
	s.mux.HandleFunc("POST /api/v1/skill-proposals/{id}/revert", s.limit(s.auth(s.handleRevertSkillProposal)))
	s.mux.HandleFunc("GET /api/v1/evals", s.limit(s.auth(s.handleListEvals)))
	s.mux.HandleFunc("GET /api/v1/evals/{id}", s.limit(s.auth(s.handleGetEval)))
	s.mux.HandleFunc("POST /api/v1/evals/run", s.limit(s.auth(s.handleRunEval)))
	s.mux.HandleFunc("POST /api/v1/evals/{id}/decide", s.limit(s.auth(s.handleDecideEval)))
	s.mux.HandleFunc("GET /api/v1/schedules", s.limit(s.auth(s.handleListSchedules)))
	s.mux.HandleFunc("POST /api/v1/schedules", s.limit(s.auth(s.handleCreateSchedule)))
	s.mux.HandleFunc("POST /api/v1/schedules/parse", s.limit(s.auth(s.handleParseSchedule)))
	s.mux.HandleFunc("DELETE /api/v1/schedules/{id}", s.limit(s.auth(s.handleDeleteSchedule)))
	s.mux.HandleFunc("POST /api/v1/schedules/{id}/enabled", s.limit(s.auth(s.handleToggleSchedule)))
	s.mux.HandleFunc("GET /api/v1/sessions", s.limit(s.auth(s.handleListSessions)))
	s.mux.HandleFunc("GET /api/v1/sessions/{id}/messages", s.limit(s.auth(s.handleSessionMessages)))
	s.mux.HandleFunc("GET /api/v1/memory", s.limit(s.auth(s.handleListMemory)))
	s.mux.HandleFunc("POST /api/v1/memory", s.limit(s.auth(s.handleCreateMemory)))
	s.mux.HandleFunc("PUT /api/v1/memory/{id}", s.limit(s.auth(s.handleUpdateMemory)))
	s.mux.HandleFunc("DELETE /api/v1/memory/{id}", s.limit(s.auth(s.handleDeleteMemory)))
	s.mux.HandleFunc("GET /api/v1/export", s.limit(s.auth(s.handleExport)))
	s.mux.HandleFunc("GET /api/v1/audit", s.limit(s.auth(s.handleAudit)))
	s.mux.HandleFunc("GET /api/v1/telegram/status", s.limit(s.auth(s.handleTelegramStatus)))
	s.mux.HandleFunc("POST /api/v1/backup", s.limit(s.auth(s.handleBackup)))
	s.mux.HandleFunc("GET /api/v1/backups", s.limit(s.auth(s.handleListBackups)))
	s.mux.HandleFunc("POST /api/v1/backups/upload", s.auth(s.handleUploadBackup))
	s.mux.HandleFunc("GET /api/v1/backups/{name}", s.limit(s.auth(s.handleDownloadBackup)))
	s.mux.HandleFunc("DELETE /api/v1/backups/{name}", s.limit(s.auth(s.handleDeleteBackup)))
	s.mux.HandleFunc("GET /api/v1/backups/{name}/info", s.limit(s.auth(s.handleInspectBackup)))
	s.mux.HandleFunc("POST /api/v1/backups/{name}/restore", s.limit(s.auth(s.handleRestoreBackup)))
	return s
}

// auth memeriksa token Bearer bila autentikasi dikonfigurasi.
// /healthz dan /metrics sengaja tidak dilindungi (untuk monitoring).
func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.authToken == "" {
			// Tanpa token dashboard hanya boleh dari komputer ini sendiri.
			if auth.IsRemote(r) {
				writeError(w, http.StatusForbidden, "REMOTE_NEEDS_AUTH", "akses dari luar butuh token dashboard — selesaikan setup di komputer IDNBot dulu", "")
				return
			}
			next(w, r)
			return
		}
		ip := auth.ClientIP(r)
		if auth.Guard.Blocked(ip) {
			writeError(w, http.StatusTooManyRequests, "LOCKED", "terlalu banyak percobaan masuk yang salah — coba lagi 15 menit lagi", "")
			return
		}
		hdr := r.Header.Get("Authorization")
		if !auth.Check(s.authToken, hdr) {
			// Hanya token yang SALAH yang dihitung (halaman tanpa token = belum masuk).
			if strings.TrimSpace(strings.TrimPrefix(hdr, "Bearer ")) != "" {
				s.authFailed(r, "token")
			}
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "token autentikasi tidak valid", "")
			return
		}
		if auth.IsRemote(r) {
			s.seenRemote(r)
		}
		next(w, r)
	}
}

// Handler mengembalikan http.Handler server.
func (s *Server) Handler() http.Handler { return s.mux }

// assetHandler menyajikan aset bersama (publik — tanpa data). Tanpa cache:
// berkasnya kecil dan lokal, dan tampilan baru langsung terlihat setelah
// IDNBot diperbarui (tanpa perlu Ctrl+F5).
func assetHandler() http.Handler {
	fs := http.FileServerFS(assetsFS)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		fs.ServeHTTP(w, r)
	})
}

// serveAsset menyajikan satu berkas aset di jalur lain (mis. /sw.js).
func serveAsset(name, ctype string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := assetsFS.ReadFile("assets/" + name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		noCache(w)
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write(b)
	}
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	noCache(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(dashboardPage)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DB.PingContext(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "database tidak dapat dijangkau", "")
		return
	}
	// "app" dipakai IDNBot yang baru dijalankan untuk mengenali instance yang
	// sudah berjalan (cegah dua bot dengan token yang sama).
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "app": "idnbot", "version": version.String(), "commit": version.Commit()})
}

// noCache meminta browser selalu memeriksa ulang halaman HTML, agar
// tampilan baru langsung terlihat setelah IDNBot diperbarui.
func noCache(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-cache")
}

// SetShutdown memasang fungsi untuk menghentikan IDNBot dari dashboard
// (berguna saat berjalan tanpa terminal).
func (s *Server) SetShutdown(fn func()) { s.shutdown = fn }

func (s *Server) handleShutdown(w http.ResponseWriter, r *http.Request) {
	if s.shutdown == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "penghentian dari dashboard tidak aktif", "")
		return
	}
	s.store.AddAuditEntry("owner", "system:shutdown", "idnbot", "dari dashboard", "")
	writeJSON(w, http.StatusAccepted, map[string]any{"ok": true, "message": "IDNBot dihentikan"})
	if fl, ok := w.(http.Flusher); ok {
		fl.Flush()
	}
	go func() {
		time.Sleep(500 * time.Millisecond)
		s.shutdown()
	}()
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	// Metrik Prometheus (ADR-006). Dilindungi token seperti API lainnya;
	// alat monitoring memakai header Authorization Bearer.
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	var b strings.Builder
	b.WriteString("# HELP idnbot_up Apakah Core berjalan\n# TYPE idnbot_up gauge\nidnbot_up 1\n")
	b.WriteString("# HELP idnbot_uptime_seconds Waktu berjalan Core dalam detik\n# TYPE idnbot_uptime_seconds counter\n")
	fmt.Fprintf(&b, "idnbot_uptime_seconds %d\n", int(time.Since(s.startedAt).Seconds()))
	states, _ := s.store.CountTasksByState()
	b.WriteString("# HELP idnbot_tasks_total Jumlah task per state\n# TYPE idnbot_tasks_total gauge\n")
	for _, state := range []string{"queued", "running", "waiting_approval", "completed", "failed", "cancelled", "expired", "rejected"} {
		fmt.Fprintf(&b, "idnbot_tasks_total{state=%q} %d\n", state, states[state])
	}
	monthCost, _ := s.store.SumCostSince(store.MonthStart(time.Now()))
	b.WriteString("# HELP idnbot_cost_month_idr Total biaya API bulan ini (Rp)\n# TYPE idnbot_cost_month_idr gauge\n")
	fmt.Fprintf(&b, "idnbot_cost_month_idr %d\n", monthCost)
	calls, _ := s.store.CountCostRecords()
	b.WriteString("# HELP idnbot_provider_calls_total Jumlah panggilan provider\n# TYPE idnbot_provider_calls_total counter\n")
	fmt.Fprintf(&b, "idnbot_provider_calls_total %d\n", calls)
	pending, _ := s.store.CountPendingApprovals()
	b.WriteString("# HELP idnbot_pending_approvals Jumlah approval menunggu\n# TYPE idnbot_pending_approvals gauge\n")
	fmt.Fprintf(&b, "idnbot_pending_approvals %d\n", pending)
	mems, _ := s.store.CountMemories()
	b.WriteString("# HELP idnbot_memories_total Jumlah memori tersimpan\n# TYPE idnbot_memories_total gauge\n")
	fmt.Fprintf(&b, "idnbot_memories_total %d\n", mems)
	w.Write([]byte(b.String()))
}

type chatRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
	Channel   string `json:"channel"`
	// AgentID memilih agent untuk percakapan baru (langsung).
	AgentID string `json:"agent_id,omitempty"`
}

type chatResponse struct {
	SessionID  string `json:"session_id"`
	TaskID     string `json:"task_id"`
	State      string `json:"state"`
	Reply      string `json:"reply"`
	CostIDR    int    `json:"cost_idr"`
	ApprovalID string `json:"approval_id,omitempty"`
	// Untuk grup / @sebutan: satu task per agent yang menjawab (berurutan).
	TaskIDs []string `json:"task_ids,omitempty"`
	Agents  []string `json:"agents,omitempty"`
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	if req.Message == "" {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "message wajib diisi", "")
		return
	}
	if req.SessionID == "" {
		req.SessionID = "sess_" + newID()
	}
	if req.Channel == "" {
		req.Channel = "dashboard"
	}
	if err := s.store.EnsureSession(req.SessionID, req.Channel); err != nil {
		s.log.Error("gagal membuat sesi", "error", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal menyimpan sesi", "")
		return
	}
	if req.AgentID != "" {
		// Percakapan langsung baru dengan agent pilihan.
		if info := s.store.GetSessionInfo(req.SessionID); info.Kind == "direct" && info.AgentID != req.AgentID {
			if msgs, _ := s.store.Messages(req.SessionID); len(msgs) == 0 {
				if _, err := s.store.GetAgent(req.AgentID); err == nil {
					info.AgentID = req.AgentID
					s.store.ConfigureSession(info, req.Channel)
				}
			}
		}
	}
	if err := s.store.AddMessage("msg_"+newID(), req.SessionID, "user", req.Message); err != nil {
		s.log.Error("gagal menyimpan pesan pengguna", "error", err)
	}
	// Perintah ingat: simpan sebagai memori tanpa menjalankan loop.
	if content, ok := memory.ParseRemember(req.Message); ok {
		m, err := s.mem.Save("fact", content)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal menyimpan memori", "")
			return
		}
		s.store.AddAuditEntry("owner", "memory:create", m.ID, "created", req.SessionID)
		reply := "Dicatat: " + content
		s.store.AddMessage("msg_"+newID(), req.SessionID, "assistant", reply)
		writeJSON(w, http.StatusOK, chatResponse{SessionID: req.SessionID, State: "completed", Reply: reply})
		return
	}
	// Agent yang menjawab: yang disebut (@nama), semua anggota grup, atau
	// agent percakapan ini. Dijalankan berurutan agar agent berikutnya
	// melihat jawaban agent sebelumnya.
	responders, err := s.responders(req.SessionID, req.Message)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "AGENT_UNAVAILABLE", err.Error(), "")
		return
	}
	var taskIDs, agentIDs []string
	for _, a := range responders {
		taskID := "task_" + newID()
		if err := s.store.CreateTask(taskID, req.SessionID, req.Message, 1); err != nil {
			writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membuat task", "")
			return
		}
		s.store.SetTaskAgent(taskID, a.ID)
		taskIDs, agentIDs = append(taskIDs, taskID), append(agentIDs, a.ID)
	}
	// Async (G5): loop berjalan di latar; klien memantau via GET /tasks/{id}.
	sessionID := req.SessionID
	go func() {
		for i, taskID := range taskIDs {
			_, _ = s.loop.Run(context.Background(), taskID)
			if task, err := s.store.GetTask(taskID); err == nil && task.State == store.StateCompleted {
				s.store.AddAgentMessage("msg_"+newID(), sessionID, agentIDs[i], task.Result)
			}
			s.runHandoff(sessionID, taskID)
		}
	}()
	writeJSON(w, http.StatusAccepted, chatResponse{SessionID: req.SessionID, TaskID: taskIDs[0], State: "queued", TaskIDs: taskIDs, Agents: agentIDs})
}

// runHandoff menjalankan serah-terima (bila agent menyerahkan percakapan)
// dan menyimpan jawaban agent penerima di percakapan.
func (s *Server) runHandoff(sessionID, taskID string) {
	next, agentID, _ := s.loop.RunHandoff(context.Background(), taskID)
	if next == "" {
		return
	}
	if t, err := s.store.GetTask(next); err == nil && t.State == store.StateCompleted {
		s.store.AddAgentMessage("msg_"+newID(), sessionID, agentID, t.Result)
	}
}

// responders menentukan agent yang menjawab pesan di sebuah sesi.
func (s *Server) responders(sessionID, message string) ([]store.Agent, error) {
	list, err := s.store.ListAgents()
	if err != nil {
		return nil, err
	}
	if m := store.MentionedAgents(message, list); len(m) > 0 {
		return m, nil
	}
	byID := map[string]store.Agent{}
	for _, a := range list {
		byID[a.ID] = a
	}
	info := s.store.GetSessionInfo(sessionID)
	ids := []string{info.AgentID}
	if info.Kind == "group" {
		ids = info.Members
		// Grup berpemimpin: tanpa @sebutan hanya pemimpin yang menjawab (ia
		// boleh membagi kerja ke anggota); @semua memanggil semua anggota.
		if info.Lead != "" && !store.MentionsEveryone(message) {
			if a, ok := byID[info.Lead]; ok && a.Enabled {
				ids = []string{info.Lead}
			}
		}
	}
	var out []store.Agent
	for _, id := range ids {
		if a, ok := byID[id]; ok && a.Enabled {
			out = append(out, a)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("agent percakapan ini nonaktif atau sudah dihapus — aktifkan di menu Agent atau mulai chat baru")
	}
	return out, nil
}

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 && n <= 200 {
		limit = n
	}
	tasks, err := s.store.ListTaskDetails(limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca task", "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": tasks})
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	task, err := s.store.GetTask(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "task tidak ditemukan", "")
		return
	}
	steps, _ := s.store.ListSteps(task.ID)
	cost, _ := s.store.SumCostForTask(task.ID)
	costs, _ := s.store.ListCostDetails(200, task.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"task": task, "steps": steps, "cost_idr": cost, "costs": costs,
		"source": store.TaskSource(task.SessionID, s.store.TaskUser(task.ID)), "agent_id": s.store.TaskAgent(task.ID),
		"handoff": handoffView(s.store, task.ID),
	})
}

// handoffView menunjuk tugas lanjutan serah-terima (nil bila tidak ada),
// agar Chat bisa menampilkan jawaban agent penerima.
func handoffView(st *store.Store, taskID string) map[string]string {
	next, agentID := st.HandoffOf(taskID)
	if next == "" {
		return nil
	}
	return map[string]string{"task_id": next, "agent_id": agentID}
}

func (s *Server) handleCancelTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !s.loop.Cancel(id) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "task tidak ditemukan atau sudah terminal", "")
		return
	}
	task, _ := s.store.GetTask(id)
	writeJSON(w, http.StatusOK, map[string]any{"task": task})
}

func (s *Server) handleListApprovals(w http.ResponseWriter, r *http.Request) {
	apprs, err := s.store.ListPendingApprovals()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca approval", "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"approvals": apprs})
}

type decideRequest struct {
	Decision string `json:"decision"` // "approved" atau "rejected"
}

func (s *Server) handleDecideApproval(w http.ResponseWriter, r *http.Request) {
	var req decideRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	always := req.Decision == "always"
	if always {
		req.Decision = "approved"
	}
	if req.Decision != "approved" && req.Decision != "rejected" {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "decision harus 'approved' atau 'rejected'", "")
		return
	}
	id := r.PathValue("id")
	appr, err := s.store.GetApproval(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "approval tidak ditemukan", "")
		return
	}
	if always {
		// "Setujui selalu": tool ini berikutnya jalan tanpa bertanya.
		name, isTool := strings.CutPrefix(appr.Action, "tool:")
		t, terr := s.toolReg.Get(name)
		if !isTool || terr != nil || !tools.CanAutoApprove(t.Risk()) {
			writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "persetujuan ini tidak bisa dijadikan otomatis", "")
			return
		}
		if appr.Status == "pending" {
			s.store.SetToolRule(name, store.ToolAuto)
			s.store.AddAuditEntry("owner", "tool:rule", name, store.ToolAuto, appr.TaskID)
		}
	}
	ok, err := s.store.DecideApproval(id, req.Decision, "owner")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal memutuskan approval", "")
		return
	}
	if !ok {
		writeError(w, http.StatusConflict, "ALREADY_DECIDED", "approval sudah diputuskan", "")
		return
	}
	s.store.AddAuditEntry("owner", "approval:decide", id, req.Decision, appr.TaskID)
	// Async (G5): resume berjalan di latar.
	taskID := appr.TaskID
	go func() {
		_, _ = s.loop.Resume(context.Background(), taskID)
		if next, _ := s.store.HandoffOf(taskID); next != "" {
			t, err := s.store.GetTask(taskID)
			if err == nil && t.State == store.StateCompleted {
				s.store.AddAgentMessage("msg_"+newID(), t.SessionID, s.store.TaskAgent(taskID), t.Result)
				s.runHandoff(t.SessionID, taskID)
			}
		}
	}()
	task, _ := s.store.GetTask(taskID)
	writeJSON(w, http.StatusAccepted, map[string]any{"approval_id": id, "decision": req.Decision, "task": task})
}

// SetUnpriced mencatat model berbayar yang belum diberi harga (biayanya
// tercatat Rp0 dan tidak terkena plafon) untuk ditampilkan di dashboard.
func (s *Server) SetUnpriced(models []string) {
	if models == nil {
		models = []string{}
	}
	s.unpriced.Store(&models)
}

func (s *Server) handleCosts(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	monthTotal, _ := s.store.SumCostSince(monthStart)
	limit := 50
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 && n <= 200 {
		limit = n
	}
	records, _ := s.store.ListCostDetails(limit, "")
	unpriced := []string{}
	if p := s.unpriced.Load(); p != nil {
		unpriced = *p
	}
	writeJSON(w, http.StatusOK, map[string]any{"month_total_idr": monthTotal, "records": records, "unpriced_models": unpriced})
}

// handleToolRule mengatur persetujuan satu tool: "" (bawaan), ask, auto, off.
func (s *Server) handleToolRule(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	t, err := s.toolReg.Get(name)
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "tool tidak ditemukan", "")
		return
	}
	var body struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	switch {
	case tools.AlwaysAuto[name]:
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "tool internal ini selalu otomatis", "")
		return
	case body.Mode == store.ToolAuto && !tools.CanAutoApprove(t.Risk()):
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "tool berisiko tinggi selalu meminta persetujuan", "")
		return
	}
	if err := s.store.SetToolRule(name, body.Mode); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "mode harus kosong, ask, auto, atau off", "")
		return
	}
	s.store.AddAuditEntry("owner", "tool:rule", name, body.Mode, "")
	writeJSON(w, http.StatusOK, map[string]string{"tool": name, "rule": body.Mode})
}

func (s *Server) handleListTools(w http.ResponseWriter, r *http.Request) {
	type toolInfo struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Risk        int    `json:"risk"`
		// Rule: aturan pemilik ("" bawaan, ask, auto, off).
		Rule string `json:"rule"`
		// Locked: aturan tidak bisa diubah (tool internal).
		Locked bool `json:"locked,omitempty"`
	}
	var out []toolInfo
	rules := s.store.ToolRules()
	for _, t := range s.toolReg.List() {
		out = append(out, toolInfo{Name: t.Name(), Description: t.Description(), Risk: int(t.Risk()), Rule: rules[t.Name()], Locked: tools.AlwaysAuto[t.Name()]})
	}
	writeJSON(w, http.StatusOK, map[string]any{"tools": out})
}

type skillsState struct {
	set      *skills.Set
	rejected []skills.Rejected
}

// SetSkills memasang daftar skill (dan skill yang ditolak) untuk endpoint
// GET /api/v1/skills.
func (s *Server) SetSkills(set *skills.Set, rejected []skills.Rejected) {
	s.skills.Store(&skillsState{set: set, rejected: rejected})
}

func (s *Server) handleListSkills(w http.ResponseWriter, r *http.Request) {
	cur := s.skills.Load()
	if cur == nil {
		cur = &skillsState{}
	}
	list := cur.set.List()
	if list == nil {
		list = []*skills.Skill{}
	}
	rejected := cur.rejected
	if rejected == nil {
		rejected = []skills.Rejected{}
	}
	tools := []string{}
	for _, t := range s.toolReg.List() {
		tools = append(tools, t.Name())
	}
	writeJSON(w, http.StatusOK, map[string]any{"skills": list, "rejected": rejected,
		"manageable": s.skillMgr != nil && s.skillMgr.dir != "", "tools": tools})
}

// SetSkillDrafter memasang penyusun draf skill untuk /api/v1/skill-proposals.
func (s *Server) SetSkillDrafter(d *evolve.Drafter) { s.drafter = d }

func (s *Server) handleListSkillProposals(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListSkillProposals(50)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca draf skill", "")
		return
	}
	if list == nil {
		list = []store.SkillProposal{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"proposals": list})
}

func (s *Server) handleDraftSkill(w http.ResponseWriter, r *http.Request) {
	if s.drafter == nil {
		writeError(w, http.StatusServiceUnavailable, "DRAFTER_DISABLED", "penyusun draf skill tidak aktif", "")
		return
	}
	p, err := s.drafter.Draft(r.Context())
	switch {
	case errors.Is(err, evolve.ErrBusy):
		writeError(w, http.StatusConflict, "DRAFT_BUSY", err.Error(), "")
	case errors.Is(err, evolve.ErrNotEnoughData), errors.Is(err, evolve.ErrNoPattern):
		writeJSON(w, http.StatusOK, map[string]any{"proposal": nil, "reason": err.Error()})
	case err != nil:
		writeError(w, http.StatusUnprocessableEntity, "DRAFT_FAILED", err.Error(), "")
	default:
		writeJSON(w, http.StatusCreated, map[string]any{"proposal": p})
	}
}

func (s *Server) handleDecideSkillProposal(w http.ResponseWriter, r *http.Request) {
	if s.drafter == nil {
		writeError(w, http.StatusServiceUnavailable, "DRAFTER_DISABLED", "penyusun draf skill tidak aktif", "")
		return
	}
	var req struct {
		Decision string `json:"decision"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	var (
		p   *store.SkillProposal
		err error
	)
	switch req.Decision {
	case "approved":
		p, err = s.drafter.Approve(r.PathValue("id"), "owner:api")
	case "rejected":
		p, err = s.drafter.Reject(r.PathValue("id"), "owner:api")
	default:
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "decision harus 'approved' atau 'rejected'", "")
		return
	}
	if err != nil {
		writeError(w, http.StatusConflict, "DECIDE_FAILED", err.Error(), "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"proposal": p})
}

func (s *Server) handleRevertSkillProposal(w http.ResponseWriter, r *http.Request) {
	if s.drafter == nil {
		writeError(w, http.StatusServiceUnavailable, "DRAFTER_DISABLED", "penyusun draf skill tidak aktif", "")
		return
	}
	p, err := s.drafter.Revert(r.PathValue("id"), "owner:api")
	if err != nil {
		writeError(w, http.StatusConflict, "REVERT_FAILED", err.Error(), "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"proposal": p})
}

// SetEvaluator memasang runner evaluasi (M3) untuk endpoint /api/v1/evals.
func (s *Server) SetEvaluator(r *eval.Runner) { s.evals = r }

func (s *Server) handleListEvals(w http.ResponseWriter, r *http.Request) {
	runs, err := s.store.ListEvalRuns(20)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca evaluasi", "")
		return
	}
	if runs == nil {
		runs = []store.EvalRun{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"evals": runs})
}

func (s *Server) handleGetEval(w http.ResponseWriter, r *http.Request) {
	run, err := s.store.GetEvalRun(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "evaluasi tidak ditemukan", "")
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (s *Server) handleRunEval(w http.ResponseWriter, r *http.Request) {
	if s.evals == nil {
		writeError(w, http.StatusServiceUnavailable, "EVAL_DISABLED", "evaluator tidak aktif", "")
		return
	}
	id, err := s.evals.Start(context.Background())
	if errors.Is(err, eval.ErrBusy) {
		writeError(w, http.StatusConflict, "EVAL_BUSY", "evaluasi lain sedang berjalan", "")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal memulai evaluasi", "")
		return
	}
	s.store.AddAuditEntry("owner", "eval:start", id, "manual", "")
	writeJSON(w, http.StatusAccepted, map[string]any{"eval_id": id, "status": "running"})
}

func (s *Server) handleDecideEval(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Decision string `json:"decision"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	if req.Decision != "accepted" && req.Decision != "rejected" {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "decision harus 'accepted' atau 'rejected'", "")
		return
	}
	id := r.PathValue("id")
	if _, err := s.store.GetEvalRun(id); err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "evaluasi tidak ditemukan", "")
		return
	}
	ok, err := s.store.DecideEvalProposal(id, req.Decision, "owner")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal memutuskan usulan", "")
		return
	}
	if !ok {
		writeError(w, http.StatusConflict, "ALREADY_DECIDED", "tidak ada usulan yang menunggu keputusan", "")
		return
	}
	s.store.AddAuditEntry("owner", "eval:decide", id, req.Decision, "")
	run, _ := s.store.GetEvalRun(id)
	writeJSON(w, http.StatusOK, map[string]any{"eval": run,
		"note": "usulan tidak diterapkan otomatis; ubah konfigurasi secara manual bila diterima"})
}

// scheduleView adalah jadwal beserta penjelasan yang mudah dibaca.
type scheduleView struct {
	store.ScheduledTask
	Description string `json:"description"`
	NextRun     string `json:"next_run"` // RFC3339 di zona jadwal
}

func langOf(r *http.Request) string {
	if strings.HasPrefix(strings.ToLower(r.Header.Get(i18n.Header)), "en") {
		return "en"
	}
	return "id"
}

func (s *Server) handleListSchedules(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListScheduledTasks()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca jadwal", "")
		return
	}
	out := make([]scheduleView, 0, len(list))
	for _, t := range list {
		v := scheduleView{ScheduledTask: t, Description: scheduler.Describe(t.CronExpr, langOf(r))}
		if nt, err := time.Parse(time.RFC3339, t.NextRunAt); err == nil {
			v.NextRun = nt.In(scheduler.Location).Format(time.RFC3339)
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, map[string]any{"schedules": out, "timezone": scheduler.Location.String()})
}

type createScheduleRequest struct {
	Name     string `json:"name"`
	CronExpr string `json:"cron_expr"`
	When     string `json:"when"` // bahasa biasa, mis. "setiap Senin jam 7"
	Prompt   string `json:"prompt"`
}

// maxSchedules membatasi jumlah jadwal (biaya & kerapian).
const maxSchedules = 50

// resolveCron mengubah "when" (bahasa biasa) atau cron_expr menjadi cron yang valid.
func resolveCron(when, expr string) (string, time.Time, error) {
	if strings.TrimSpace(when) != "" {
		c, err := scheduler.ParseNatural(when)
		if err != nil {
			return "", time.Time{}, err
		}
		expr = c
	}
	expr = strings.Join(strings.Fields(expr), " ")
	next, err := scheduler.NextRun(expr, scheduler.Now())
	if err != nil {
		return "", time.Time{}, fmt.Errorf("cron_expr tidak valid: %s", err.Error())
	}
	return expr, next, nil
}

// handleParseSchedule mengubah jadwal bahasa biasa menjadi cron + pratinjau.
func (s *Server) handleParseSchedule(w http.ResponseWriter, r *http.Request) {
	var req createScheduleRequest
	json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req)
	expr, next, err := resolveCron(req.When, req.CronExpr)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error(), "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cron_expr": expr, "description": scheduler.Describe(expr, langOf(r)),
		"next_run": next.Format(time.RFC3339), "timezone": scheduler.Location.String()})
}

func (s *Server) handleCreateSchedule(w http.ResponseWriter, r *http.Request) {
	var req createScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	req.Name, req.Prompt = strings.TrimSpace(req.Name), strings.TrimSpace(req.Prompt)
	if req.Prompt == "" || (req.CronExpr == "" && req.When == "") {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "isi kapan jadwal berjalan dan perintahnya", "")
		return
	}
	if s.store.CountScheduledTasks() >= maxSchedules {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "jumlah jadwal sudah maksimal (50) — hapus yang tidak dipakai", "")
		return
	}
	expr, next, err := resolveCron(req.When, req.CronExpr)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error(), "")
		return
	}
	if req.Name == "" {
		req.Name = req.Prompt
		if r := []rune(req.Name); len(r) > 40 {
			req.Name = string(r[:40]) + "…"
		}
	}
	id := "sched_" + newID()
	if err := s.store.CreateScheduledTask(id, req.Name, expr, req.Prompt, next); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membuat jadwal", "")
		return
	}
	s.store.AddAuditEntry("owner", "schedule:create", id, expr, "")
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "cron_expr": expr, "description": scheduler.Describe(expr, langOf(r)),
		"next_run": next.Format(time.RFC3339), "next_run_at": next.UTC().Format("2006-01-02 15:04:05")})
}

func (s *Server) handleDeleteSchedule(w http.ResponseWriter, r *http.Request) {
	ok, err := s.store.DeleteScheduledTask(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal menghapus jadwal", "")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "jadwal tidak ditemukan", "")
		return
	}
	s.store.AddAuditEntry("owner", "schedule:delete", r.PathValue("id"), "deleted", "")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleToggleSchedule(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Enabled bool `json:"enabled"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&in)
	list, _ := s.store.ListScheduledTasks()
	for _, t := range list {
		if t.ID != r.PathValue("id") {
			continue
		}
		next, err := scheduler.NextRun(t.CronExpr, scheduler.Now())
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "cron_expr tidak valid: "+err.Error(), "")
			return
		}
		s.store.SetScheduledTaskEnabled(t.ID, in.Enabled, next)
		writeJSON(w, http.StatusOK, map[string]any{"enabled": in.Enabled})
		return
	}
	writeError(w, http.StatusNotFound, "NOT_FOUND", "jadwal tidak ditemukan", "")
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	// Percakapan dengan ringkasan (judul, pesan terakhir) untuk menu Chat.
	sessions, err := s.store.ListSessionSummaries(100)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca sesi", "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": sessions})
}

func (s *Server) handleSessionMessages(w http.ResponseWriter, r *http.Request) {
	msgs, err := s.store.Messages(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca pesan", "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": msgs})
}

func (s *Server) handleListMemory(w http.ResponseWriter, r *http.Request) {
	// ?q= mencari (kata kunci, plus vektor bila aktif); tanpa q = daftar
	// terbaru (sampai 1000) untuk menu Memori.
	var mems []store.Memory
	var err error
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		mems, err = s.mem.Search(q, 50)
	} else {
		mems, err = s.mem.List(1000)
	}
	if mems == nil {
		mems = []store.Memory{}
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca memori", "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"memories": mems})
}

type createMemoryRequest struct {
	Kind    string `json:"kind"`
	Content string `json:"content"`
}

func (s *Server) handleCreateMemory(w http.ResponseWriter, r *http.Request) {
	var req createMemoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	if req.Content == "" {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "content wajib diisi", "")
		return
	}
	m, err := s.mem.Save(req.Kind, req.Content)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal menyimpan memori", "")
		return
	}
	s.store.AddAuditEntry("owner", "memory:create", m.ID, "created", "")
	writeJSON(w, http.StatusCreated, map[string]any{"memory": m})
}

type updateMemoryRequest struct {
	Content string `json:"content"`
}

func (s *Server) handleUpdateMemory(w http.ResponseWriter, r *http.Request) {
	var req updateMemoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "badan JSON tidak valid", "")
		return
	}
	if req.Content == "" {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "content wajib diisi", "")
		return
	}
	id := r.PathValue("id")
	ok, err := s.mem.Update(id, req.Content)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal mengubah memori", "")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "memori tidak ditemukan", "")
		return
	}
	s.store.AddAuditEntry("owner", "memory:update", id, "updated", "")
	m, _ := s.store.GetMemory(id)
	writeJSON(w, http.StatusOK, map[string]any{"memory": m})
}

func (s *Server) handleDeleteMemory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ok, err := s.mem.Delete(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal menghapus memori", "")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "memori tidak ditemukan", "")
		return
	}
	s.store.AddAuditEntry("owner", "memory:delete", id, "deleted", "")
	writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	mems, _ := s.mem.List(1000)
	sessions, _ := s.store.ListSessions(100)
	messages := map[string][]store.Message{}
	for _, sess := range sessions {
		msgs, _ := s.store.Messages(sess.ID)
		messages[sess.ID] = msgs
	}
	tasks, _ := s.store.ListTasks(1000)
	costs, _ := s.store.ListCostRecords(1000)
	schedules, _ := s.store.ListScheduledTasks()
	approvals, _ := s.store.ListApprovals(1000)
	audit, _ := s.store.ListAuditEntries(1000)
	s.store.AddAuditEntry("owner", "data:export", "", "exported", "")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=idnbot-export.json")
	writeJSON(w, http.StatusOK, map[string]any{
		"exported_at":  time.Now().UTC().Format(time.RFC3339),
		"memories":     mems,
		"sessions":     sessions,
		"messages":     messages,
		"tasks":        tasks,
		"cost_records": costs,
		"schedules":    schedules,
		"approvals":    approvals,
		"audit":        audit,
	})
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	entries, err := s.store.ListAuditEntries(100)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca audit", "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

// SetTelegram memasang status kanal Telegram untuk dashboard/API.
func (s *Server) SetTelegram(tg TelegramStatusProvider) { s.tg = tg }

func (s *Server) handleTelegramStatus(w http.ResponseWriter, r *http.Request) {
	if s.tg == nil {
		writeJSON(w, http.StatusOK, channel.TelegramStatus{Status: "not_configured"})
		return
	}
	writeJSON(w, http.StatusOK, s.tg.Status())
}

// SetBackup memasang lokasi data untuk cadangan & pemulihan. restart
// memuat ulang IDNBot agar pemulihan yang disiapkan dipasang.
func (s *Server) SetBackup(p backup.Paths, ver string, restart func()) {
	s.backupPaths, s.backupVer, s.restart = p, ver, restart
	s.backupDir = p.Backups
}

func (s *Server) backupPathsOrDefault() backup.Paths {
	p := s.backupPaths
	if p.Backups == "" {
		p.Backups = s.backupDir
	}
	if p.Backups == "" {
		p.Backups = "backups"
	}
	return p
}

func (s *Server) handleBackup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		WithConfig bool `json:"with_config"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in)
	info, err := backup.Create(s.store, s.backupPathsOrDefault(), s.backupVer, in.WithConfig, "manual")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membuat cadangan: "+err.Error(), "")
		return
	}
	s.store.AddAuditEntry("owner", "data:backup", info.Name, "created", "")
	writeJSON(w, http.StatusCreated, map[string]any{"name": info.Name, "size_bytes": info.SizeBytes})
}

func (s *Server) handleListBackups(w http.ResponseWriter, r *http.Request) {
	p := s.backupPathsOrDefault()
	dir, _ := filepath.Abs(p.Backups)
	writeJSON(w, http.StatusOK, map[string]any{"backups": backup.List(p.Backups), "dir": dir, "copy_dir": p.CopyDir})
}

func (s *Server) backupFile(w http.ResponseWriter, r *http.Request) (string, bool) {
	name := r.PathValue("name")
	if !backup.ValidName(name) {
		writeError(w, http.StatusBadRequest, "INVALID", "nama cadangan tidak valid", "")
		return "", false
	}
	path := filepath.Join(s.backupPathsOrDefault().Backups, name)
	if _, err := os.Stat(path); err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "cadangan tidak ditemukan", "")
		return "", false
	}
	return path, true
}

func (s *Server) handleDownloadBackup(w http.ResponseWriter, r *http.Request) {
	path, ok := s.backupFile(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filepath.Base(path)+`"`)
	http.ServeFile(w, r, path)
}

func (s *Server) handleDeleteBackup(w http.ResponseWriter, r *http.Request) {
	path, ok := s.backupFile(w, r)
	if !ok {
		return
	}
	if err := os.Remove(path); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", err.Error(), "")
		return
	}
	s.store.AddAuditEntry("owner", "data:backup_delete", filepath.Base(path), "deleted", "")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleInspectBackup(w http.ResponseWriter, r *http.Request) {
	path, ok := s.backupFile(w, r)
	if !ok {
		return
	}
	sum, err := backup.Inspect(path)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "INVALID_BACKUP", err.Error(), "")
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

// handleRestoreBackup menyiapkan pemulihan lalu memuat ulang IDNBot;
// pemulihan dipasang saat database tertutup, setelah cadangan pengaman dibuat.
func (s *Server) handleRestoreBackup(w http.ResponseWriter, r *http.Request) {
	path, ok := s.backupFile(w, r)
	if !ok {
		return
	}
	if s.restart == nil || s.backupPaths.DB == "" {
		writeError(w, http.StatusUnprocessableEntity, "NOT_CONFIGURED", "pemulihan tidak tersedia", "")
		return
	}
	var in struct {
		WithConfig bool `json:"with_config"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in)
	sum, err := backup.Stage(path, s.backupPaths, in.WithConfig)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "INVALID_BACKUP", err.Error(), "")
		return
	}
	s.store.AddAuditEntry("owner", "data:restore_staged", sum.Name, "restarting", "")
	writeJSON(w, http.StatusOK, map[string]any{"staged": sum, "restarting": true})
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	go func() { time.Sleep(700 * time.Millisecond); s.restart() }()
}

// maxUpload adalah batas ukuran cadangan yang diunggah.
const maxUpload = 1 << 30

// handleUploadBackup menerima berkas cadangan (.zip/.db), menyimpannya di
// folder cadangan, lalu memeriksanya. Berkas yang tidak valid dihapus.
func (s *Server) handleUploadBackup(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID", "unggah berkas lewat formulir (multipart)", "")
		return
	}
	for {
		part, err := mr.NextPart()
		if err != nil {
			writeError(w, http.StatusBadRequest, "INVALID", "berkas tidak ditemukan dalam unggahan", "")
			return
		}
		if part.FormName() != "file" {
			continue
		}
		ext := strings.ToLower(filepath.Ext(part.FileName()))
		if ext != ".zip" && ext != ".db" {
			writeError(w, http.StatusUnprocessableEntity, "INVALID_BACKUP", "pilih berkas cadangan IDNBot (.zip atau .db)", "")
			return
		}
		dir := s.backupPathsOrDefault().Backups
		os.MkdirAll(dir, 0o750)
		name := "idnbot-backup-" + time.Now().Format("20060102-150405") + "-unggahan" + ext
		path := filepath.Join(dir, name)
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "INTERNAL", err.Error(), "")
			return
		}
		_, err = io.Copy(f, part)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			os.Remove(path)
			writeError(w, http.StatusRequestEntityTooLarge, "UPLOAD_FAILED", "gagal mengunggah: "+err.Error(), "")
			return
		}
		sum, err := backup.Inspect(path)
		if err != nil {
			os.Remove(path)
			writeError(w, http.StatusUnprocessableEntity, "INVALID_BACKUP", err.Error(), "")
			return
		}
		s.store.AddAuditEntry("owner", "data:backup_upload", name, "ok", "")
		writeJSON(w, http.StatusCreated, sum)
		return
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError menulis error dengan format kanonis kontrak G2.
func writeError(w http.ResponseWriter, status int, code, message, corr string) {
	if corr == "" {
		corr = "corr_" + newID()
	}
	writeJSON(w, status, map[string]any{
		"error": map[string]any{
			"code":           code,
			"message":        i18n.Translate(w, message),
			"correlation_id": corr,
			"retryable":      false,
		},
	})
}

func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("20060102150405.000000")
	}
	return hex.EncodeToString(b)
}

func (s *Server) handleVaultTestWrite(w http.ResponseWriter, r *http.Request) {
	if s.vault == nil {
		writeError(w, http.StatusUnprocessableEntity, "NOT_CONFIGURED", "vault Obsidian belum diatur", "")
		return
	}
	res, err := s.vault.TestWrite()
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "WRITE_FAILED", err.Error(), "")
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// loginSender adalah kanal yang bisa mengirim kode masuk ke pemilik.
type loginSender interface {
	SelfID() string
	Send(ctx context.Context, to, text string) error
}

func (s *Server) telegramLogin() (loginSender, string, bool) {
	ls, ok := s.tg.(loginSender)
	if !ok || s.authToken == "" {
		return nil, "", false
	}
	st := s.tg.Status()
	if st.Status != "connected" || ls.SelfID() == "" {
		return nil, "", false
	}
	return ls, st.Bot, true
}

// handleAuthMethods memberi tahu halaman masuk cara masuk yang tersedia.
func (s *Server) handleAuthMethods(w http.ResponseWriter, r *http.Request) {
	_, bot, ok := s.telegramLogin()
	writeJSON(w, http.StatusOK, map[string]any{"telegram": ok, "bot": bot, "auth": s.authToken != "", "oauth": s.oauthMethods()})
}

// handleAuthCode mengirim kode masuk 6 angka ke Telegram pemilik.
func (s *Server) handleAuthCode(w http.ResponseWriter, r *http.Request) {
	ls, bot, ok := s.telegramLogin()
	if !ok {
		writeError(w, http.StatusConflict, "TELEGRAM_UNAVAILABLE", "Telegram belum terhubung — masuk dengan token dashboard", "")
		return
	}
	if auth.Guard.Blocked(auth.ClientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "LOCKED", "terlalu banyak percobaan masuk yang salah — coba lagi 15 menit lagi", "")
		return
	}
	code, err := s.codes.Issue()
	if err != nil {
		writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", err.Error(), "")
		return
	}
	msg := fmt.Sprintf("🔐 Kode masuk dashboard IDNBot: **%s**\nBerlaku %d menit. Bila bukan kamu yang meminta, abaikan pesan ini.", code, int(auth.CodeTTL.Minutes()))
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := ls.Send(ctx, ls.SelfID(), msg); err != nil {
		writeError(w, http.StatusBadGateway, "SEND_FAILED", "gagal mengirim kode ke Telegram: "+err.Error(), "")
		return
	}
	s.store.AddAuditEntry("dashboard", "auth:code_sent", "telegram", "ok", "")
	writeJSON(w, http.StatusOK, map[string]any{"sent": true, "bot": bot, "ttl_seconds": int(auth.CodeTTL.Seconds())})
}

// handleAuthVerify menukar kode yang benar dengan sesi masuk.
func (s *Server) handleAuthVerify(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code     string `json:"code"`
		Remember bool   `json:"remember"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID", "badan JSON tidak valid", "")
		return
	}
	if s.authToken == "" {
		writeError(w, http.StatusConflict, "AUTH_DISABLED", "autentikasi dashboard tidak aktif", "")
		return
	}
	if auth.Guard.Blocked(auth.ClientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "LOCKED", "terlalu banyak percobaan masuk yang salah — coba lagi 15 menit lagi", "")
		return
	}
	if err := s.codes.Verify(in.Code); err != nil {
		s.store.AddAuditEntry("dashboard", "auth:login_failed", "telegram", err.Error(), auth.Who(r))
		s.authFailed(r, "kode")
		writeError(w, http.StatusUnauthorized, "INVALID_CODE", err.Error(), "")
		return
	}
	ttl := 12 * time.Hour
	if in.Remember {
		ttl = 30 * 24 * time.Hour
	}
	tok, exp := auth.NewSession(s.authToken, ttl)
	auth.Guard.Success(auth.ClientIP(r))
	s.store.AddAuditEntry("dashboard", "auth:login", "telegram", auth.Device(r.UserAgent()), auth.Who(r))
	if auth.IsRemote(r) {
		s.seenRemote(r)
		s.tellOwner(fmt.Sprintf("🔐 Dashboard IDNBot dibuka dari luar\n• Oleh: %s\n• Perangkat: %s\n• Waktu: %s\n\nBila bukan kamu: buka halaman Sistem → \"Keluarkan semua perangkat\" (semua sesi langsung batal).",
			auth.Who(r), auth.Device(r.UserAgent()), time.Now().Format("02 Jan 2006 15:04")))
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": tok, "expires_at": exp.UTC().Format(time.RFC3339), "remember": in.Remember})
}

// handleSearchMessages mencari di semua obrolan (?q=…).
func (s *Server) handleSearchMessages(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, http.StatusOK, map[string]any{"hits": []any{}})
		return
	}
	hits, err := s.store.SearchMessages(q, 30)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membaca pesan", "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"hits": hits})
}

// handleUsage merinci pemakaian token & biaya untuk rentang tanggal
// (?from=YYYY-MM-DD&to=YYYY-MM-DD&group=date|model|provider|agent|tier).
// Bawaan: awal bulan ini sampai hari ini (zona Asia/Jakarta).
func (s *Server) handleUsage(w http.ResponseWriter, r *http.Request) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	now := time.Now().In(loc)
	from, to := store.MonthStart(now).In(loc), now
	parse := func(key string, dst *time.Time) bool {
		v := r.URL.Query().Get(key)
		if v == "" {
			return true
		}
		t, err := time.ParseInLocation("2006-01-02", v, loc)
		if err != nil {
			writeError(w, http.StatusBadRequest, "INVALID", key+" harus berformat YYYY-MM-DD", "")
			return false
		}
		*dst = t
		return true
	}
	if !parse("from", &from) || !parse("to", &to) {
		return
	}
	rep, err := s.store.Usage(from, to, r.URL.Query().Get("group"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID", err.Error(), "")
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

// SetUpdater memasang pemeriksa pembaruan; relaunch dipanggil setelah
// program baru terpasang (IDNBot berhenti lalu menjalankan versi baru).
func (s *Server) SetUpdater(u *update.Updater, relaunch func()) { s.updater, s.relaunch = u, relaunch }

func (s *Server) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	if s.updater == nil {
		writeError(w, http.StatusUnprocessableEntity, "NOT_CONFIGURED", "pembaruan otomatis tidak aktif", "")
		return
	}
	writeJSON(w, http.StatusOK, localizeUpdate(w, s.updater.Status()))
}

// localizeUpdate menerjemahkan pesan status pembaruan sesuai bahasa antarmuka.
func localizeUpdate(w http.ResponseWriter, st update.Status) update.Status {
	st.Error, st.Reason = i18n.Translate(w, st.Error), i18n.Translate(w, st.Reason)
	return st
}

func (s *Server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	if s.updater == nil {
		writeError(w, http.StatusUnprocessableEntity, "NOT_CONFIGURED", "pembaruan otomatis tidak aktif", "")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	st, _ := s.updater.Check(ctx) // galat ikut di st.Error
	writeJSON(w, http.StatusOK, localizeUpdate(w, st))
}

func (s *Server) handleUpdateApply(w http.ResponseWriter, r *http.Request) {
	if s.updater == nil {
		writeError(w, http.StatusUnprocessableEntity, "NOT_CONFIGURED", "pembaruan otomatis tidak aktif", "")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	// Cadangan pengaman sebelum mengganti program (data bisa dikembalikan
	// bila versi baru bermasalah).
	if st := s.updater.Status(); st.Available && s.backupPaths.DB != "" {
		if _, err := backup.Create(s.store, s.backupPathsOrDefault(), s.backupVer, true, "pengaman"); err != nil {
			writeError(w, http.StatusInternalServerError, "INTERNAL", "gagal membuat cadangan: "+err.Error(), "")
			return
		}
	}
	ver, err := s.updater.Apply(ctx)
	if err != nil {
		s.store.AddAuditEntry("owner", "update:failed", "", err.Error(), "")
		writeError(w, http.StatusUnprocessableEntity, "UPDATE_FAILED", err.Error(), "")
		return
	}
	s.store.AddAuditEntry("owner", "update:applied", "v"+ver, "ok", "")
	writeJSON(w, http.StatusOK, map[string]any{"installed": ver, "restarting": s.relaunch != nil})
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	if s.relaunch != nil {
		go func() { time.Sleep(700 * time.Millisecond); s.relaunch() }()
	}
}

// SetVault memasang vault Obsidian untuk endpoint status/indeks/cari.
func (s *Server) SetVault(v *vault.Vault) { s.vault = v }

func (s *Server) handleVaultStatus(w http.ResponseWriter, r *http.Request) {
	if s.vault == nil {
		writeJSON(w, http.StatusOK, map[string]any{"configured": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"configured": true, "status": s.vault.Status()})
}

func (s *Server) handleVaultReindex(w http.ResponseWriter, r *http.Request) {
	if s.vault == nil {
		writeError(w, http.StatusUnprocessableEntity, "NOT_CONFIGURED", "vault Obsidian belum diatur", "")
		return
	}
	start := time.Now()
	n, err := s.vault.Scan()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "SCAN_FAILED", err.Error(), "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"changed": n, "ms": time.Since(start).Milliseconds(), "status": s.vault.Status()})
}

func (s *Server) handleVaultSearch(w http.ResponseWriter, r *http.Request) {
	if s.vault == nil {
		writeError(w, http.StatusUnprocessableEntity, "NOT_CONFIGURED", "vault Obsidian belum diatur", "")
		return
	}
	q := r.URL.Query().Get("q")
	hits, err := s.vault.Search(q, 8)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "SEARCH_FAILED", err.Error(), "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"hits": hits, "context": s.vault.Context(q, 3, 2500)})
}

// SetFiles memasang penyimpanan berkas untuk unggahan dari dashboard.
func (s *Server) SetFiles(f *files.Store) { s.files = f }

// handleUploadFile menerima berkas dari Chat (multipart "file"); balasan
// berisi rujukan file:f_… untuk disebut di pesan.
func (s *Server) handleUploadFile(w http.ResponseWriter, r *http.Request) {
	if s.files == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "penyimpanan berkas tidak aktif", "")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, files.MaxBytes+1<<20)
	f, hdr, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "pilih berkas (maks 20 MB)", "")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, files.MaxBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "gagal membaca berkas", "")
		return
	}
	m, err := s.files.Save(hdr.Filename, data, "dashboard")
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "INVALID_FILE", err.Error(), "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"file": m, "ref": "file:" + m.ID})
}

// MCPStatus adalah status satu server MCP untuk menu Tools.
type MCPStatus struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	URL       string   `json:"url"`
	Trusted   bool     `json:"trusted"`
	Enabled   bool     `json:"enabled"`
	Connected bool     `json:"connected"`
	Tools     []string `json:"tools"`
	Error     string   `json:"error,omitempty"`
}

// SetMCPStatus memasang status server MCP hasil penyambungan saat mulai.
func (s *Server) SetMCPStatus(list []MCPStatus) { s.mcp = list }
