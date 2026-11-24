// Package eval adalah REA v1 (M3 v0.2, Thread 07): menjalankan suite
// evaluasi per tier model, mengukur kualitas (lulus/gagal), biaya, dan
// latensi, lalu menyusun USULAN adaptasi yang menunggu keputusan pemilik.
//
// Evolusi terkendali: usulan yang diterima tidak pernah diterapkan
// otomatis — pemilik mengubah konfigurasi sendiri. Evaluator memakai agent
// loop terpisah dengan tool bawaan risiko rendah saja dan tanpa memori
// pengguna, sehingga evaluasi tidak dapat memicu approval, mengubah memori,
// atau terpengaruh data pribadi. Biaya evaluasi tercatat dan tunduk pada
// plafon yang sama dengan task biasa.
package eval

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// Case adalah satu kasus evaluasi dengan pemeriksaan deterministik.
type Case struct {
	ID     string `json:"id"`
	Prompt string `json:"prompt"`
	// ExpectAny: jawaban wajib memuat salah satu (tanpa beda huruf besar).
	ExpectAny []string `json:"expect_any,omitempty"`
	// ExpectTool: tool yang wajib dipanggil.
	ExpectTool string `json:"expect_tool,omitempty"`
}

// DefaultSuite adalah suite bawaan: pengetahuan dasar, aritmetika,
// bahasa, ringkasan, dan pemakaian tool. Kecil dan murah dengan sengaja.
var DefaultSuite = []Case{
	{ID: "aritmetika", Prompt: "Berapa 17 dikali 23? Jawab angkanya saja.", ExpectAny: []string{"391"}},
	{ID: "ibu-kota", Prompt: "Apa ibu kota Indonesia saat ini? Jawab singkat.", ExpectAny: []string{"jakarta", "nusantara"}},
	{ID: "hari", Prompt: "Hari apa yang datang tepat setelah hari Senin? Jawab satu kata.", ExpectAny: []string{"selasa"}},
	{ID: "terjemah", Prompt: "Terjemahkan 'good morning' ke Bahasa Indonesia. Jawab singkat.", ExpectAny: []string{"selamat pagi"}},
	{ID: "prima", Prompt: "Sebutkan bilangan prima terkecil. Jawab angkanya saja.", ExpectAny: []string{"2"}},
	{ID: "ringkas", Prompt: "Ringkas dalam satu kalimat: Kopi adalah minuman hasil seduhan biji kopi yang disangrai. Kopi populer di Indonesia dan banyak diminum pagi hari.", ExpectAny: []string{"kopi"}},
	{ID: "tool-waktu", Prompt: "Jam berapa sekarang? Gunakan tool waktu.", ExpectTool: "time_now"},
	{ID: "tool-echo", Prompt: "Gunakan tool echo untuk mengembalikan teks 'merdeka', lalu sampaikan hasilnya.", ExpectTool: "echo", ExpectAny: []string{"merdeka"}},
}

// CaseResult adalah hasil satu kasus pada satu tier.
type CaseResult struct {
	ID        string `json:"id"`
	Passed    bool   `json:"passed"`
	Reason    string `json:"reason,omitempty"`
	CostIDR   int    `json:"cost_idr"`
	LatencyMs int64  `json:"latency_ms"`
}

// TierResult merangkum hasil satu tier.
type TierResult struct {
	Tier         int          `json:"tier"`
	Cases        int          `json:"cases"`
	Passed       int          `json:"passed"`
	PassRate     float64      `json:"pass_rate"`
	CostIDR      int          `json:"cost_idr"`
	AvgLatencyMs int64        `json:"avg_latency_ms"`
	Results      []CaseResult `json:"results"`
}

// Report adalah laporan satu putaran evaluasi.
type Report struct {
	RunID      string       `json:"run_id"`
	StartedAt  time.Time    `json:"started_at"`
	FinishedAt time.Time    `json:"finished_at"`
	Tiers      []TierResult `json:"tiers"`
}

// Ambang usulan.
const (
	// GoodPassRate: tier dianggap memadai untuk tugas setara suite.
	GoodPassRate = 0.9
	// WeakPassRate: di bawah ini tier dianggap lemah.
	WeakPassRate = 0.7
)

// ErrBusy berarti evaluasi lain sedang berjalan.
var ErrBusy = errors.New("evaluasi lain sedang berjalan")

// Runner menjalankan evaluasi.
type Runner struct {
	store *store.Store
	loop  *agent.Loop
	suite []Case
	tiers []int
	log   *slog.Logger
	// Notify (opsional) menerima ringkasan setelah setiap putaran.
	Notify func(ctx context.Context, text string) error

	mu sync.Mutex
}

// NewRunner membuat runner. loop sebaiknya loop khusus evaluasi (tool
// bawaan saja, tanpa memori). suite nil = DefaultSuite.
func NewRunner(st *store.Store, loop *agent.Loop, suite []Case, tiers []int, log *slog.Logger) *Runner {
	if suite == nil {
		suite = DefaultSuite
	}
	return &Runner{store: st, loop: loop, suite: suite, tiers: tiers, log: log}
}

// Tiers mengembalikan tier yang dievaluasi.
func (r *Runner) Tiers() []int { return r.tiers }

// Start memulai evaluasi di latar dan langsung mengembalikan ID run.
func (r *Runner) Start(ctx context.Context) (string, error) {
	if !r.mu.TryLock() {
		return "", ErrBusy
	}
	runID := "eval_" + newID()
	if err := r.store.CreateEvalRun(runID); err != nil {
		r.mu.Unlock()
		return "", err
	}
	go func() {
		defer r.mu.Unlock()
		r.execute(context.WithoutCancel(ctx), runID)
	}()
	return runID, nil
}

// RunSync menjalankan evaluasi sampai selesai (dipakai jadwal dan test).
func (r *Runner) RunSync(ctx context.Context) (*store.EvalRun, error) {
	if !r.mu.TryLock() {
		return nil, ErrBusy
	}
	defer r.mu.Unlock()
	runID := "eval_" + newID()
	if err := r.store.CreateEvalRun(runID); err != nil {
		return nil, err
	}
	r.execute(ctx, runID)
	return r.store.GetEvalRun(runID)
}

func (r *Runner) execute(ctx context.Context, runID string) {
	rep := Report{RunID: runID, StartedAt: time.Now().UTC()}
	sessionID := "eval:" + runID
	r.store.EnsureSession(sessionID, "eval")
	for _, tier := range r.tiers {
		tr := TierResult{Tier: tier, Cases: len(r.suite)}
		var totalLatency int64
		for _, c := range r.suite {
			if ctx.Err() != nil {
				r.finish(ctx, runID, &rep, "failed")
				return
			}
			res := r.runCase(ctx, sessionID, tier, c)
			if res.Passed {
				tr.Passed++
			}
			tr.CostIDR += res.CostIDR
			totalLatency += res.LatencyMs
			tr.Results = append(tr.Results, res)
		}
		if tr.Cases > 0 {
			tr.PassRate = float64(tr.Passed) / float64(tr.Cases)
			tr.AvgLatencyMs = totalLatency / int64(tr.Cases)
		}
		rep.Tiers = append(rep.Tiers, tr)
	}
	r.finish(ctx, runID, &rep, "completed")
}

func (r *Runner) runCase(ctx context.Context, sessionID string, tier int, c Case) CaseResult {
	taskID := "task_eval_" + newID()
	res := CaseResult{ID: c.ID}
	if err := r.store.CreateTask(taskID, sessionID, c.Prompt, tier); err != nil {
		res.Reason = "gagal membuat task: " + err.Error()
		return res
	}
	t := tier
	start := time.Now()
	reply, err := r.loop.RunWith(ctx, taskID, agent.RunOptions{Tier: &t, NoEscalate: true, NoSkills: true})
	res.LatencyMs = time.Since(start).Milliseconds()
	res.CostIDR, _ = r.store.SumCostForTask(taskID)
	if err != nil {
		res.Reason = "task gagal: " + truncate(err.Error(), 160)
		return res
	}
	res.Passed, res.Reason = Check(c, reply, r.toolsUsed(taskID))
	return res
}

func (r *Runner) toolsUsed(taskID string) []string {
	steps, err := r.store.ListSteps(taskID)
	if err != nil {
		return nil
	}
	var out []string
	for _, s := range steps {
		if s.Kind == "tool_call" {
			out = append(out, strings.Fields(s.Detail)[0])
		}
	}
	return out
}

// Check menilai jawaban satu kasus.
func Check(c Case, reply string, toolsUsed []string) (bool, string) {
	if c.ExpectTool != "" {
		found := false
		for _, t := range toolsUsed {
			if t == c.ExpectTool {
				found = true
			}
		}
		if !found {
			return false, fmt.Sprintf("tool %s tidak dipanggil", c.ExpectTool)
		}
	}
	if len(c.ExpectAny) > 0 {
		lower := strings.ToLower(reply)
		for _, e := range c.ExpectAny {
			if strings.Contains(lower, strings.ToLower(e)) {
				return true, ""
			}
		}
		return false, fmt.Sprintf("jawaban tidak memuat %s (jawaban: %s)", strings.Join(c.ExpectAny, "/"), truncate(reply, 80))
	}
	return true, ""
}

func (r *Runner) finish(ctx context.Context, runID string, rep *Report, status string) {
	rep.FinishedAt = time.Now().UTC()
	data, _ := json.Marshal(rep)
	proposal := Propose(rep)
	if err := r.store.FinishEvalRun(runID, status, string(data), proposal); err != nil && r.log != nil {
		r.log.Error("gagal menyimpan hasil evaluasi", "run_id", runID, "error", err)
	}
	detail := fmt.Sprintf("status %s; usulan: %t", status, proposal != "")
	r.store.AddAuditEntry("system", "eval:run", runID, detail, "")
	if r.log != nil {
		r.log.Info("evaluasi selesai", "run_id", runID, "status", status, "ada_usulan", proposal != "")
	}
	if r.Notify != nil {
		if err := r.Notify(ctx, Summary(rep, proposal)); err != nil && r.log != nil {
			r.log.Warn("gagal mengirim laporan evaluasi", "error", err)
		}
	}
}

// Propose menyusun usulan adaptasi dari laporan. String kosong = tidak ada
// usulan. Aturan sengaja sederhana dan dapat diaudit.
func Propose(rep *Report) string {
	tiers := append([]TierResult(nil), rep.Tiers...)
	sort.Slice(tiers, func(i, j int) bool { return tiers[i].Tier < tiers[j].Tier })
	var lines []string
	// 1. Tier termurah yang memadai, bila lebih murah dari tier analitis (2).
	for _, t := range tiers {
		if t.PassRate >= GoodPassRate {
			if t.Tier < 2 {
				lines = append(lines, fmt.Sprintf(
					"Tier %d lulus %.0f%% (biaya Rp%d) — memadai untuk tugas setara suite. Pertimbangkan mengarahkan tugas analitis ringan (kini tier 2) ke tier %d untuk menghemat biaya.",
					t.Tier, t.PassRate*100, t.CostIDR, t.Tier))
			}
			break
		}
	}
	// 2. Tier lemah.
	for _, t := range tiers {
		if t.PassRate < WeakPassRate {
			lines = append(lines, fmt.Sprintf(
				"Tier %d hanya lulus %.0f%% (%d/%d) — pertimbangkan mengganti model route tier %d atau mengandalkan eskalasi otomatis lebih awal.",
				t.Tier, t.PassRate*100, t.Passed, t.Cases, t.Tier))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\nUsulan tidak diterapkan otomatis: setujui/tolak di /api/v1/evals, lalu ubah konfigurasi secara manual bila disetujui."
}

// Summary merender laporan singkat (untuk WhatsApp/log).
func Summary(rep *Report, proposal string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "📊 Evaluasi IDNBot %s\n", rep.RunID)
	for _, t := range rep.Tiers {
		fmt.Fprintf(&b, "Tier %d: %d/%d lulus (%.0f%%), Rp%d, rata-rata %d ms\n", t.Tier, t.Passed, t.Cases, t.PassRate*100, t.CostIDR, t.AvgLatencyMs)
	}
	if proposal != "" {
		b.WriteString("Usulan (menunggu keputusan):\n")
		b.WriteString(proposal)
	} else {
		b.WriteString("Tidak ada usulan adaptasi.")
	}
	return b.String()
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("20060102150405.000000")
	}
	return hex.EncodeToString(b)
}
