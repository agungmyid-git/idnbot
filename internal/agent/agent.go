// Package agent adalah agent loop IDNBot (Thread 05): menjalankan task
// multi-langkah memakai provider model + tools, dengan state kanonis,
// pemeriksaan budget sebelum setiap pemanggilan, dan approval yang tidak
// dapat dilewati untuk aksi berisiko.
package agent

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/skills"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tee"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// ErrWaitingApproval berarti task berhenti menunggu keputusan approval.
var ErrWaitingApproval = errors.New("task menunggu approval")

// Loop menjalankan task agen end-to-end.
type Loop struct {
	store      *store.Store
	gateway    *gateway.Gateway
	executor   *tools.Executor
	toolReg    *tools.Registry
	mem        *memory.Service
	vault      VaultContext
	monthlyCap int
	taskCap    int
	// complexTaskCap adalah plafon biaya tugas kompleks (O-04).
	// Di atas taskCap dan ≤ plafon ini task jalan dengan catatan audit;
	// di atasnya task meminta approval pemilik (plafon yang disetujui
	// berlaku per task via LatestApprovedBudgetApproval).
	complexTaskCap int
	maxSteps       int
	// maxToolErrors adalah batas kegagalan tool per task: error tool
	// dikembalikan ke model agar dapat memperbaiki diri, tetapi bila
	// gagal berulang task dihentikan.
	maxToolErrors int
	// skills dapat diganti saat berjalan (skill baru disetujui pemilik).
	skills atomic.Pointer[skills.Set]
	log    *slog.Logger
	// noSummary mematikan ringkasan percakapan di latar (dipakai uji).
	noSummary bool

	mu      sync.Mutex
	cancels map[string]context.CancelFunc
	// asks menghitung pertanyaan ask_agent per tugas induk.
	asks map[string]int
	// delegs menghitung bagian delegasi (tool delegate) per tugas induk.
	delegs map[string]int
	// teamSem membatasi agent yang bekerja bersamaan untuk delegasi.
	teamSem chan struct{}
	// mails menghitung pesan message_agent per tugas induk; mailWG
	// menunggu pesan yang dikerjakan di latar.
	mails  map[string]int
	mailWG sync.WaitGroup
	// Notify (opsional) mengabari pemilik lewat kanal chat (mis. Telegram),
	// dipakai untuk balasan pesan antar agent di luar dashboard.
	Notify func(ctx context.Context, text string) error
	// images membaca gambar lampiran (nil = tanpa dukungan gambar).
	images ImageLoader
	// guestCap adalah batas biaya bulanan per tamu (Rp).
	guestCap int
	// OnComplete (opsional) dipanggil di latar setelah tugas selesai
	// dengan sukses — mis. untuk belajar dari pengalaman.
	OnComplete func(taskID string)
}

// NewLoop membuat agent loop.
func NewLoop(st *store.Store, gw *gateway.Gateway, ex *tools.Executor, reg *tools.Registry, mem *memory.Service, monthlyCap, taskCap, complexTaskCap int, log *slog.Logger) *Loop {
	return &Loop{
		store: st, gateway: gw, executor: ex, toolReg: reg, mem: mem,
		monthlyCap: monthlyCap, taskCap: taskCap, complexTaskCap: complexTaskCap, maxSteps: 10, maxToolErrors: 3,
		log: log, cancels: map[string]context.CancelFunc{},
		teamSem: make(chan struct{}, DefaultTeamParallel),
	}
}

// SetMaxSteps mengatur batas langkah (pemanggilan model) per task,
// termasuk langkah sebelum dan sesudah Resume. Nilai ≤0 diabaikan.
func (l *Loop) SetMaxSteps(n int) {
	if n > 0 {
		l.maxSteps = n
	}
}

// SetSkills memasang kumpulan skill Markdown (FR-011). nil = tanpa skill.
// Aman dipanggil saat loop berjalan (hot-reload).
func (l *Loop) SetSkills(set *skills.Set) { l.skills.Store(set) }

// VaultContext menyusun konteks catatan (mis. vault Obsidian) untuk pesan.
type VaultContext interface {
	Context(prompt string, maxNotes, budget int) string
}

// SetVault memasang vault Obsidian sebagai memori terstruktur: catatan
// relevan + catatan terhubung ikut masuk konteks setiap tugas.
func (l *Loop) SetVault(v VaultContext) { l.vault = v }

// Run menjalankan task (sudah dibuat di DB, state queued) sampai terminal.
// Mengembalikan jawaban akhir task.
func (l *Loop) Run(ctx context.Context, taskID string) (string, error) {
	return l.RunWith(ctx, taskID, RunOptions{})
}

// RunOptions mengatur satu eksekusi task. Nilai nol = perilaku normal.
type RunOptions struct {
	// Tier memaksa tier (mis. evaluasi per tier, M3); nil = klasifikasi TEE.
	Tier *int
	// NoEscalate mematikan eskalasi tier otomatis (pengukuran per tier).
	NoEscalate bool
	// NoSkills mematikan pemilihan skill.
	NoSkills bool
	// Delegate: tugas ini menjawab pertanyaan agent lain (ask_agent) —
	// hanya tool berisiko rendah, tanpa bertanya balik, tanpa persetujuan.
	Delegate bool
}

// runOpts adalah opsi yang berlaku di dalam runLoop.
type runOpts struct {
	skill      *skills.Skill
	noEscalate bool
	agent      *store.Agent
	delegate   bool
	// guest: tugas milik pengguna lain (lihat guest.go).
	guest string
}

// RunWith menjalankan task dengan opsi.
func (l *Loop) RunWith(ctx context.Context, taskID string, opts RunOptions) (string, error) {
	task, err := l.store.GetTask(taskID)
	if err != nil {
		return "", err
	}
	if store.IsTerminal(task.State) {
		return task.Result, nil
	}
	if task.State == store.StateRunning {
		return "", fmt.Errorf("task %s sedang berjalan", taskID)
	}
	ctx, cancel := context.WithCancel(ctx)
	l.mu.Lock()
	l.cancels[taskID] = cancel
	l.mu.Unlock()
	defer func() {
		l.mu.Lock()
		delete(l.cancels, taskID)
		l.mu.Unlock()
		cancel()
	}()

	if err := l.store.UpdateTaskState(taskID, store.StateRunning); err != nil {
		return "", err
	}
	tier, reason := tee.Classify(task.Prompt)
	if opts.Tier != nil {
		tier, reason = *opts.Tier, "tier dipaksa"
	}
	if err := l.store.UpdateTaskTier(taskID, tier); err != nil {
		l.log.Error("gagal menyimpan tier", "error", err)
	}
	if err := l.store.AddStep(taskID, 0, "classify", fmt.Sprintf("tier %d (%s)", tier, reason)); err != nil {
		l.log.Error("gagal mencatat langkah", "error", err)
	}
	prof := l.profileFor(taskID)
	if prof.ID != store.DefaultAgentID {
		l.store.AddStep(taskID, 0, "agent", prof.Name)
	}
	var skill *skills.Skill
	if !opts.NoSkills {
		var why string
		skill, why = l.skills.Load().SelectAllowed(task.Prompt, agentAllowsSkill(prof))
		if skill != nil {
			l.store.AddStep(taskID, 0, "skill", fmt.Sprintf("%s (%s)", skill.Name, why))
		}
	}
	noEsc := opts.NoEscalate || pinFor(prof) != nil
	if !opts.Delegate {
		defer l.forgetAsks(taskID)
		defer l.forgetDelegs(taskID)
		defer l.forgetMails(taskID)
	}
	scoped := withAgentScope(ctx, prof)
	guest := l.store.TaskUser(taskID)
	if guest != "" {
		scoped = guestScope(ctx, guest)
	}
	return l.runLoop(scoped, task, l.buildMessages(task, skill, prof), tier, 1, runOpts{skill: skill, noEscalate: noEsc, agent: prof, delegate: opts.Delegate, guest: guest})
}

// Resume melanjutkan task yang menunggu approval setelah keputusan dibuat.
// Bila approval ditolak, task berakhir dengan state rejected.
func (l *Loop) Resume(ctx context.Context, taskID string) (string, error) {
	task, err := l.store.GetTask(taskID)
	if err != nil {
		return "", err
	}
	if task.State != store.StateWaitingApproval {
		return "", fmt.Errorf("task %s tidak menunggu approval (state: %s)", taskID, task.State)
	}
	appr, err := l.store.LatestApprovalForTask(taskID)
	if err != nil {
		return "", err
	}
	if appr.Status == "pending" {
		return "", fmt.Errorf("approval %s belum diputuskan", appr.ID)
	}
	if appr.Status == "rejected" || appr.Status == "expired" {
		if err := l.store.FinishTask(taskID, store.StateRejected, "", "approval ditolak: "+appr.Action); err != nil {
			return "", err
		}
		return "", fmt.Errorf("task ditolak pada approval %s", appr.ID)
	}
	// Approved: jalankan tool yang disetujui (idempotency key = approval ID),
	// lalu lanjutkan loop dengan percakapan penuh yang tersimpan di task.
	// Pengecualian: approval budget:continue tidak menjalankan tool —
	// plafon naik via approval yang disetujui (dibaca runLoop dari
	// LatestApprovedBudgetApproval); loop langsung dilanjutkan.
	saved := decodeContext(task.Context, task.Prompt)
	msgs := saved.Messages
	skill := l.skills.Load().Get(saved.Skill)
	prof := l.profileFor(taskID)
	guest := l.store.TaskUser(taskID)
	if guest != "" {
		ctx = withTask(guestScope(ctx, guest), taskID)
	} else {
		ctx = withTask(withAgentScope(ctx, prof), taskID)
	}
	if appr.Action != "budget:continue" {
		toolName := strings.TrimPrefix(appr.Action, "tool:")
		var args map[string]any
		if appr.Params != "" {
			json.Unmarshal([]byte(appr.Params), &args)
		}
		output, err := l.executor.ExecuteApproved(ctx, taskID, toolName, args, "approval:"+appr.ID, appr.ID)
		if err != nil {
			if saved.PendingCallID == "" {
				l.store.FinishTask(taskID, store.StateFailed, "", "tool gagal setelah approval: "+err.Error())
				return "", err
			}
			// Seperti kegagalan tool biasa: galat diserahkan ke model agar ia
			// menjelaskan ke pemilik (mis. "repositori privat butuh token")
			// atau mencoba cara lain, bukan tugas berhenti dengan pesan mentah.
			l.store.AddStep(taskID, l.nextStep(taskID), "tool_error", toolName+": "+truncate(err.Error(), 200))
			output = "GAGAL: " + err.Error()
		}
		if saved.PendingCallID != "" {
			msgs = append(msgs, gateway.Message{Role: gateway.RoleTool, ToolCallID: saved.PendingCallID, Name: toolName, Content: output})
		} else {
			// Task lama (sebelum M0): tidak ada ID tool call; tempel sebagai teks.
			msgs = append(msgs, gateway.Message{Role: gateway.RoleUser, Content: "hasil tool " + toolName + ": " + output})
		}
		l.store.AddStep(taskID, l.nextStep(taskID)-1, "tool_call", toolName+" (disetujui)")
	}
	if err := l.store.UpdateTaskState(taskID, store.StateRunning); err != nil {
		return "", err
	}
	return l.runLoop(ctx, task, msgs, task.Tier, l.nextStep(taskID), runOpts{skill: skill, agent: prof, noEscalate: pinFor(prof) != nil, guest: guest})
}

// nextStep mengembalikan nomor langkah berikutnya berdasarkan langkah yang
// sudah tercatat, sehingga batas langkah berlaku total lintas Resume.
func (l *Loop) nextStep(taskID string) int {
	steps, err := l.store.ListSteps(taskID)
	if err != nil {
		return 1
	}
	maxNo := 0
	for _, st := range steps {
		if st.StepNo > maxNo {
			maxNo = st.StepNo
		}
	}
	return maxNo + 1
}

// effectiveComplexCap mengembalikan plafon kompleks yang berlaku untuk satu
// task: plafon konfigurasi, atau plafon yang disetujui pemilik lewat approval
// budget:continue (bila lebih besar).
func (l *Loop) effectiveComplexCap(taskID string) int {
	cap := l.complexTaskCap
	appr, err := l.store.LatestApprovedBudgetApproval(taskID)
	if err != nil || appr == nil {
		return cap
	}
	var p struct {
		ProposedCap int `json:"proposed_cap_idr"`
	}
	if json.Unmarshal([]byte(appr.Params), &p) == nil && p.ProposedCap > cap {
		return p.ProposedCap
	}
	return cap
}

// Cancel membatalkan task yang berjalan (FR-003: ≤5 detik).
func (l *Loop) Cancel(taskID string) bool {
	l.mu.Lock()
	cancel, running := l.cancels[taskID]
	l.mu.Unlock()
	if running {
		cancel()
	}
	task, err := l.store.GetTask(taskID)
	if err != nil || store.IsTerminal(task.State) {
		return running
	}
	if err := l.store.UpdateTaskState(taskID, store.StateCancelled); err != nil {
		l.log.Error("gagal membatalkan task", "error", err)
		return false
	}
	return true
}

// runLoop adalah badan loop: panggil provider dengan percakapan
// terstruktur, eksekusi tool bila diminta (hasil/error dikembalikan ke model
// sebagai pesan tool), ulangi sampai jawaban akhir atau batas langkah.
func (l *Loop) runLoop(ctx context.Context, task *store.Task, msgs []gateway.Message, tier, startStep int, ro runOpts) (string, error) {
	taskID := task.ID
	ctx = withTask(ctx, taskID)
	skill := ro.skill
	toolDefs := l.toolDefs(skill, ro.agent)
	if ro.delegate {
		toolDefs = l.delegateTools(toolDefs)
	}
	if ro.guest != "" {
		toolDefs = guestFilter(toolDefs)
	}
	inMission := strings.HasPrefix(task.SessionID, "mission:")
	if inMission {
		toolDefs = withoutTool(toolDefs, MissionStartTool)
	}
	pin := pinFor(ro.agent)
	skillName := ""
	if skill != nil {
		skillName = skill.Name
	}
	toolErrors := 0
	for step := startStep; step <= l.maxSteps; step++ {
		select {
		case <-ctx.Done():
			l.store.FinishTask(taskID, store.StateCancelled, "", "task dibatalkan")
			return "", context.Canceled
		default:
		}
		if _, err := tee.CheckMonthlyBudget(l.store, l.monthlyCap); err != nil {
			l.store.FinishTask(taskID, store.StateFailed, "", err.Error())
			return "", err
		}
		if err := l.checkAgentBudget(ro.agent); err != nil {
			l.store.FinishTask(taskID, store.StateFailed, "", err.Error())
			return "", err
		}
		if ro.guest != "" {
			if err := l.checkGuestBudget(ro.guest); err != nil {
				l.store.FinishTask(taskID, store.StateFailed, "", err.Error())
				return "", err
			}
		}
		// Dua target biaya (O-04): standar jalan senyap; kompleks jalan
		// dengan catatan audit sekali per task; di atas plafon kompleks
		// task berhenti dan meminta approval pemilik.
		effCap := l.effectiveComplexCap(taskID)
		level, spent, err := tee.TaskBudgetLevel(l.store, taskID, l.taskCap, effCap)
		if err != nil {
			l.store.FinishTask(taskID, store.StateFailed, "", "gagal memeriksa budget: "+err.Error())
			return "", err
		}
		if level == tee.BudgetComplex {
			flagged, _ := l.store.HasAuditEntry("budget:complex_task", taskID)
			if !flagged {
				l.store.AddAuditEntry("agent", "budget:complex_task", taskID,
					fmt.Sprintf("terpakai Rp%d dari plafon standar Rp%d; lanjut sampai plafon kompleks Rp%d", spent, l.taskCap, effCap), taskID)
				l.log.Warn("task memasuki zona kompleks", "task_id", taskID, "terpakai_idr", spent, "plafon_kompleks_idr", effCap)
			}
		}
		if level == tee.BudgetExceeded {
			// Minta approval: plafon yang diusulkan = 2× plafon berlaku.
			// Setiap kelipatan berikutnya butuh approval lagi.
			proposed := effCap * 2
			paramsJSON, _ := json.Marshal(map[string]any{
				"spent_idr": spent, "current_cap_idr": effCap, "proposed_cap_idr": proposed,
			})
			apprID := "appr_" + newID()
			if err := l.store.CreateApproval(apprID, taskID, "budget:continue", "task:"+taskID, string(paramsJSON), spent); err != nil {
				l.store.FinishTask(taskID, store.StateFailed, "", "gagal membuat approval budget: "+err.Error())
				return "", err
			}
			l.store.AddStep(taskID, step, "approval_requested", "budget:continue")
			l.store.SetTaskContext(taskID, encodeContext(savedContext{Messages: msgs, Skill: skillName}))
			l.store.UpdateTaskState(taskID, store.StateWaitingApproval)
			l.log.Warn("task menunggu approval budget", "task_id", taskID, "terpakai_idr", spent, "plafon_idr", effCap, "diusulkan_idr", proposed)
			return "", ErrWaitingApproval
		}
		msgs = closeDanglingToolCalls(msgs)
		comp, err := l.gateway.Complete(ctx, taskID, tier, gateway.Request{Messages: msgs, Tools: toolDefs, Pin: pin})
		if err != nil {
			if ctx.Err() != nil {
				l.store.FinishTask(taskID, store.StateCancelled, "", "task dibatalkan")
				return "", context.Canceled
			}
			if next, ok := l.escalate(taskID, step, tier, "provider gagal: "+truncate(err.Error(), 150), ro.noEscalate); ok {
				tier = next
				continue
			}
			l.store.FinishTask(taskID, store.StateFailed, "", "provider gagal: "+err.Error())
			return "", err
		}
		l.store.AddStep(taskID, step, "model_call", fmt.Sprintf("provider %s tier %d", comp.Usage.Provider, tier))
		if len(comp.ToolCalls) == 0 && strings.TrimSpace(comp.Reply) == "" {
			if next, ok := l.escalate(taskID, step, tier, "balasan kosong", ro.noEscalate); ok {
				tier = next
				continue
			}
		}
		if len(comp.ToolCalls) == 0 {
			if err := l.store.FinishTask(taskID, store.StateCompleted, comp.Reply, ""); err != nil {
				return "", err
			}
			l.store.AddAuditEntry("agent", "task:complete", taskID, "completed", taskID)
			if t, err := l.store.GetTask(taskID); err == nil && t != nil {
				l.scheduleSummary(t.SessionID)
			}
			if l.OnComplete != nil {
				go l.OnComplete(taskID)
			}
			return comp.Reply, nil
		}
		// Pastikan setiap tool call punya ID unik (sebagian provider, mis.
		// Ollama versi lama, tidak memberi ID) — ID dipakai sebagai
		// idempotency key dan pengikat hasil tool.
		for i := range comp.ToolCalls {
			if comp.ToolCalls[i].ID == "" {
				comp.ToolCalls[i].ID = "call_" + newID()
			}
		}
		msgs = append(msgs, gateway.Message{Role: gateway.RoleAssistant, Content: comp.Reply, ToolCalls: comp.ToolCalls,
			Raw: comp.Raw, RawProvider: comp.RawProvider})
		for _, tc := range comp.ToolCalls {
			args := map[string]any{}
			if strings.TrimSpace(tc.Arguments) != "" {
				if err := json.Unmarshal([]byte(tc.Arguments), &args); err != nil {
					msgs = append(msgs, toolMessage(tc, "error: argumen bukan JSON objek yang valid: "+err.Error()))
					l.store.AddStep(taskID, step, "tool_error", tc.Name+": argumen tidak valid")
					toolErrors++
					if toolErrors >= l.maxToolErrors {
						return l.failTooManyToolErrors(taskID)
					}
					tier = l.maybeEscalateOnToolErrors(taskID, step, tier, toolErrors, ro.noEscalate)
					continue
				}
			}
			var output string
			switch {
			case !skill.AllowsTool(tc.Name):
				err = fmt.Errorf("tool %q tidak diizinkan oleh skill %s", tc.Name, skill.Name)
			case !agentAllowsTool(ro.agent, tc.Name):
				err = fmt.Errorf("tool %q tidak diizinkan untuk agent %s", tc.Name, ro.agent.Name)
			case ro.guest != "" && !GuestTools[tc.Name]:
				err = fmt.Errorf("tool %q tidak tersedia untuk pengguna ini", tc.Name)
			case (inMission || ro.delegate) && tc.Name == MissionStartTool:
				err = fmt.Errorf("tidak bisa memulai misi baru dari dalam misi atau saat menjawab agent lain")
			case ro.delegate && !l.delegateAllows(tc.Name):
				err = fmt.Errorf("tool %q tidak tersedia saat menjawab agent lain — jawab dengan informasi yang ada", tc.Name)
			default:
				output, err = l.executor.Execute(ctx, taskID, tc.Name, args, taskID+":"+tc.ID)
			}
			if errors.Is(err, tools.ErrApprovalRequired) {
				// Buat approval dan hentikan loop — task menunggu manusia.
				// Simpan percakapan penuh + ID tool call yang tertunda agar
				// Resume dapat melanjutkan utuh.
				paramsJSON, _ := json.Marshal(args)
				apprID := "appr_" + newID()
				if err := l.store.CreateApproval(apprID, taskID, "tool:"+tc.Name, tc.Name, string(paramsJSON), 0); err != nil {
					l.store.FinishTask(taskID, store.StateFailed, "", "gagal membuat approval: "+err.Error())
					return "", err
				}
				l.store.AddStep(taskID, step, "approval_requested", tc.Name)
				l.store.SetTaskContext(taskID, encodeContext(savedContext{Messages: msgs, PendingCallID: tc.ID, PendingTool: tc.Name, Skill: skillName}))
				l.store.UpdateTaskState(taskID, store.StateWaitingApproval)
				return "", ErrWaitingApproval
			}
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				l.store.FinishTask(taskID, store.StateCancelled, "", "task dibatalkan")
				return "", context.Canceled
			}
			if err != nil {
				// Error dikembalikan ke model sebagai DATA agar model dapat
				// memperbaiki argumen atau memilih cara lain.
				msg := err.Error()
				if !strings.HasPrefix(msg, "error:") {
					msg = "error: " + msg
				}
				msgs = append(msgs, toolMessage(tc, msg))
				l.store.AddStep(taskID, step, "tool_error", tc.Name+": "+truncate(msg, 200))
				toolErrors++
				if toolErrors >= l.maxToolErrors {
					return l.failTooManyToolErrors(taskID)
				}
				tier = l.maybeEscalateOnToolErrors(taskID, step, tier, toolErrors, ro.noEscalate)
				continue
			}
			l.store.AddStep(taskID, step, "tool_call", tc.Name)
			msgs = append(msgs, toolMessage(tc, output))
		}
	}
	l.store.FinishTask(taskID, store.StateFailed, "", "batas langkah tercapai")
	return "", fmt.Errorf("batas langkah tercapai (%d)", l.maxSteps)
}

// maxAutoTier adalah tier tertinggi yang boleh dicapai lewat eskalasi
// otomatis. Tier 4 (flagship) hanya atas permintaan eksplisit (ADR-003).
const maxAutoTier = tee.TierStrong

// escalate menaikkan tier task satu tingkat (maks maxAutoTier) bila model
// pada tier sekarang tidak memadai: provider gagal, balasan kosong, atau
// tool gagal berulang. Plafon biaya tetap berlaku. Mengembalikan tier baru
// dan true bila eskalasi terjadi.
func (l *Loop) escalate(taskID string, step, tier int, reason string, disabled bool) (int, bool) {
	if disabled || tier >= maxAutoTier {
		return tier, false
	}
	next := tier + 1
	if err := l.store.UpdateTaskTier(taskID, next); err != nil {
		l.log.Error("gagal menyimpan tier eskalasi", "error", err)
	}
	detail := fmt.Sprintf("tier %d → %d (%s)", tier, next, reason)
	l.store.AddStep(taskID, step, "escalate", detail)
	l.store.AddAuditEntry("agent", "task:escalate", taskID, detail, taskID)
	l.log.Info("eskalasi tier", "task_id", taskID, "dari", tier, "ke", next, "alasan", reason)
	return next, true
}

// maybeEscalateOnToolErrors menaikkan tier satu kali saat kegagalan tool
// mendekati batas (satu sebelum task dihentikan): model yang lebih kuat
// mendapat kesempatan terakhir memperbaiki pemanggilan tool.
func (l *Loop) maybeEscalateOnToolErrors(taskID string, step, tier, toolErrors int, disabled bool) int {
	if toolErrors != l.maxToolErrors-1 {
		return tier
	}
	if next, ok := l.escalate(taskID, step, tier, fmt.Sprintf("%d kegagalan tool", toolErrors), disabled); ok {
		return next
	}
	return tier
}

func (l *Loop) failTooManyToolErrors(taskID string) (string, error) {
	err := fmt.Errorf("terlalu banyak kegagalan tool (%d)", l.maxToolErrors)
	l.store.FinishTask(taskID, store.StateFailed, "", err.Error())
	return "", err
}

func toolMessage(tc gateway.ToolCall, content string) gateway.Message {
	return gateway.Message{Role: gateway.RoleTool, ToolCallID: tc.ID, Name: tc.Name, Content: content}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// toolDefs mengembalikan definisi tool untuk provider; saat skill aktif
// hanya tool yang diizinkan skill yang ditawarkan.
func (l *Loop) toolDefs(skill *skills.Skill, a *store.Agent) []gateway.ToolDef {
	var out []gateway.ToolDef
	rules := l.store.ToolRules()
	for _, t := range l.toolReg.List() {
		if rules[t.Name()] == store.ToolOff {
			continue
		}
		if !skill.AllowsTool(t.Name()) || !agentAllowsTool(a, t.Name()) || (skill == nil && t.Name() == skills.ReadToolName) {
			continue
		}
		out = append(out, gateway.ToolDef{Name: t.Name(), Description: t.Description(), Parameters: tools.ParamsOf(t)})
	}
	return out
}

// MissionStartTool adalah nama tool memulai misi (paket mission); tidak
// ditawarkan di dalam misi atau saat menjawab agent lain.
const MissionStartTool = "mission_start"

func withoutTool(defs []gateway.ToolDef, name string) []gateway.ToolDef {
	out := defs[:0:0]
	for _, d := range defs {
		if d.Name != name {
			out = append(out, d)
		}
	}
	return out
}

// delegateAllows: saat menjawab agent lain hanya tool berisiko rendah, dan
// tidak boleh bertanya balik (mencegah putaran tanpa akhir).
func (l *Loop) delegateAllows(name string) bool {
	if name == AskAgentTool || name == DelegateTool || name == HandoffTool || name == MessageAgentTool || name == MissionStartTool {
		return false
	}
	t, err := l.toolReg.Get(name)
	if err != nil || t.Risk() != policy.RiskLow {
		return false
	}
	rule := l.store.ToolRule(name)
	return rule != store.ToolAsk && rule != store.ToolOff
}

func (l *Loop) delegateTools(defs []gateway.ToolDef) []gateway.ToolDef {
	out := defs[:0:0]
	for _, d := range defs {
		if l.delegateAllows(d.Name) {
			out = append(out, d)
		}
	}
	return out
}

func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("20060102150405.000000")
	}
	return hex.EncodeToString(b)
}
