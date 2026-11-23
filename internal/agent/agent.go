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
	"time"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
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
	monthlyCap int
	taskCap    int
	// complexTaskCap adalah plafon biaya tugas kompleks (O-04).
	// Di atas taskCap dan ≤ plafon ini task jalan dengan catatan audit;
	// di atasnya task meminta approval pemilik (plafon yang disetujui
	// berlaku per task via LatestApprovedBudgetApproval).
	complexTaskCap int
	maxSteps       int
	log            *slog.Logger

	mu      sync.Mutex
	cancels map[string]context.CancelFunc
}

// NewLoop membuat agent loop.
func NewLoop(st *store.Store, gw *gateway.Gateway, ex *tools.Executor, reg *tools.Registry, mem *memory.Service, monthlyCap, taskCap, complexTaskCap int, log *slog.Logger) *Loop {
	return &Loop{
		store: st, gateway: gw, executor: ex, toolReg: reg, mem: mem,
		monthlyCap: monthlyCap, taskCap: taskCap, complexTaskCap: complexTaskCap, maxSteps: 10,
		log: log, cancels: map[string]context.CancelFunc{},
	}
}

// Run menjalankan task (sudah dibuat di DB, state queued) sampai terminal.
// Mengembalikan jawaban akhir task.
func (l *Loop) Run(ctx context.Context, taskID string) (string, error) {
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
	if err := l.store.UpdateTaskTier(taskID, tier); err != nil {
		l.log.Error("gagal menyimpan tier", "error", err)
	}
	if err := l.store.AddStep(taskID, 0, "classify", fmt.Sprintf("tier %d (%s)", tier, reason)); err != nil {
		l.log.Error("gagal mencatat langkah", "error", err)
	}
	return l.runLoop(ctx, task, l.buildHistory(task), tier, 1)
}

// buildHistory menyusun konteks awal task: memori relevan (FR-013) +
// riwayat sesi (FR-012) + prompt saat ini.
func (l *Loop) buildHistory(task *store.Task) string {
	var b strings.Builder
	if l.mem != nil {
		if mems, err := l.mem.Search(task.Prompt, 5); err == nil && len(mems) > 0 {
			b.WriteString(memory.FormatContext(mems))
			b.WriteString("\n")
		}
	}
	if msgs, err := l.store.Messages(task.SessionID); err == nil && len(msgs) > 1 {
		// Pesan terakhir adalah prompt saat ini (sudah disimpan handler);
		// ambil hingga 10 pesan sebelumnya sebagai konteks.
		start := len(msgs) - 11
		if start < 0 {
			start = 0
		}
		for _, m := range msgs[start : len(msgs)-1] {
			b.WriteString(m.Role)
			b.WriteString(": ")
			b.WriteString(m.Content)
			b.WriteString("\n")
		}
	}
	b.WriteString(task.Prompt)
	return b.String()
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
	// lalu lanjutkan loop dengan riwayat penuh yang tersimpan di task.
	// Pengecualian: approval budget:continue tidak menjalankan tool —
	// plafon naik via approval yang disetujui (dibaca runLoop dari
	// LatestApprovedBudgetApproval); loop langsung dilanjutkan.
	if appr.Action == "budget:continue" {
		history := task.Context
		if history == "" {
			history = task.Prompt
		}
		if err := l.store.UpdateTaskState(taskID, store.StateRunning); err != nil {
			return "", err
		}
		return l.runLoop(ctx, task, history, task.Tier, 2)
	}
	toolName := strings.TrimPrefix(appr.Action, "tool:")
	var args map[string]any
	if appr.Params != "" {
		json.Unmarshal([]byte(appr.Params), &args)
	}
	output, err := l.executor.ExecuteApproved(ctx, taskID, toolName, args, "approval:"+appr.ID, appr.ID)
	if err != nil {
		l.store.FinishTask(taskID, store.StateFailed, "", "tool gagal setelah approval: "+err.Error())
		return "", err
	}
	history := task.Context
	if history == "" {
		// Fallback untuk task lama (sebelum G5): rekonstruksi minimal.
		history = task.Prompt
	}
	history += "\nhasil tool " + toolName + ": " + output
	if err := l.store.UpdateTaskState(taskID, store.StateRunning); err != nil {
		return "", err
	}
	return l.runLoop(ctx, task, history, task.Tier, 2)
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

// runLoop adalah badan loop: panggil provider, eksekusi tool bila diminta,
// ulangi sampai jawaban akhir atau batas langkah.
func (l *Loop) runLoop(ctx context.Context, task *store.Task, history string, tier, startStep int) (string, error) {
	taskID := task.ID
	toolDefs := l.toolDefs()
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
			l.store.SetTaskContext(taskID, history)
			l.store.UpdateTaskState(taskID, store.StateWaitingApproval)
			l.log.Warn("task menunggu approval budget", "task_id", taskID, "terpakai_idr", spent, "plafon_idr", effCap, "diusulkan_idr", proposed)
			return "", ErrWaitingApproval
		}
		comp, err := l.gateway.Complete(ctx, taskID, tier, gateway.Request{Prompt: history, Tools: toolDefs})
		if err != nil {
			l.store.FinishTask(taskID, store.StateFailed, "", "provider gagal: "+err.Error())
			return "", err
		}
		l.store.AddStep(taskID, step, "model_call", fmt.Sprintf("provider %s tier %d", comp.Usage.Provider, tier))
		if len(comp.ToolCalls) == 0 {
			if err := l.store.FinishTask(taskID, store.StateCompleted, comp.Reply, ""); err != nil {
				return "", err
			}
			l.store.AddAuditEntry("agent", "task:complete", taskID, "completed", taskID)
			return comp.Reply, nil
		}
		for _, tc := range comp.ToolCalls {
			var args map[string]any
			if tc.Arguments != "" {
				json.Unmarshal([]byte(tc.Arguments), &args)
			}
			output, err := l.executor.Execute(ctx, taskID, tc.Name, args, taskID+":"+tc.ID)
			if errors.Is(err, tools.ErrApprovalRequired) {
				// Buat approval dan hentikan loop — task menunggu manusia.
				// Simpan riwayat penuh agar Resume dapat melanjutkan utuh.
				paramsJSON, _ := json.Marshal(args)
				apprID := "appr_" + newID()
				if err := l.store.CreateApproval(apprID, taskID, "tool:"+tc.Name, tc.Name, string(paramsJSON), 0); err != nil {
					l.store.FinishTask(taskID, store.StateFailed, "", "gagal membuat approval: "+err.Error())
					return "", err
				}
				l.store.AddStep(taskID, step, "approval_requested", tc.Name)
				l.store.SetTaskContext(taskID, history)
				l.store.UpdateTaskState(taskID, store.StateWaitingApproval)
				return "", ErrWaitingApproval
			}
			if err != nil {
				l.store.FinishTask(taskID, store.StateFailed, "", "tool gagal: "+err.Error())
				return "", err
			}
			l.store.AddStep(taskID, step, "tool_call", tc.Name)
			history += "\nhasil tool " + tc.Name + ": " + output
		}
	}
	l.store.FinishTask(taskID, store.StateFailed, "", "batas langkah tercapai")
	return "", fmt.Errorf("batas langkah tercapai (%d)", l.maxSteps)
}

func (l *Loop) toolDefs() []gateway.ToolDef {
	var out []gateway.ToolDef
	for _, t := range l.toolReg.List() {
		out = append(out, gateway.ToolDef{Name: t.Name(), Description: t.Description()})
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
