// Package mission menjalankan misi: satu tujuan yang dikerjakan IDNBot
// sampai selesai di latar — disusun menjadi beberapa langkah, setiap
// langkah dikerjakan sebagai tugas agent biasa (tool, memori, persetujuan,
// plafon berlaku), lalu hasilnya dirangkum menjadi laporan akhir.
package mission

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
	"unicode/utf8"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// Batas bawaan agar misi tetap hemat dan tidak berjalan tanpa akhir.
const (
	DefaultCapIDR = 5000
	MaxCapIDR     = 100000
	MaxActive     = 2
	MinSteps      = 1
	MaxSteps      = 7
	stepResultMax = 3000
	waitPoll      = 3 * time.Second
	waitMax       = 24 * time.Hour
)

// Galat yang ditampilkan ke pemilik.
var (
	ErrTooMany   = fmt.Errorf("sudah ada %d misi yang berjalan — tunggu salah satu selesai", MaxActive)
	ErrGoal      = errors.New("tulis tujuan misi (10–2000 karakter)")
	ErrNotActive = errors.New("misi tidak sedang berjalan")
	ErrNotPaused = errors.New("hanya misi yang terjeda atau gagal yang bisa dilanjutkan")
)

// Runner menjalankan misi di latar.
type Runner struct {
	store *store.Store
	loop  *agent.Loop
	log   *slog.Logger
	// Notify mengirim kabar (mis. ke Telegram); nil = tanpa kabar.
	Notify func(ctx context.Context, text string) error

	mu      sync.Mutex
	cancels map[string]context.CancelFunc
	done    map[string]chan struct{} // ditutup saat pekerja misi selesai
	wg      sync.WaitGroup
}

// New membuat runner. Misi yang terputus saat IDNBot berhenti ditandai
// terjeda agar bisa dilanjutkan pemilik.
func New(st *store.Store, loop *agent.Loop, log *slog.Logger) *Runner {
	if n, err := st.PauseInterruptedMissions(); err == nil && n > 0 {
		log.Info("misi terputus ditandai terjeda", "jumlah", n)
	}
	return &Runner{store: st, loop: loop, log: log, cancels: map[string]context.CancelFunc{}, done: map[string]chan struct{}{}}
}

// Start membuat misi baru dan langsung mengerjakannya di latar.
func (r *Runner) Start(goal, agentID string, capIDR int) (*store.Mission, error) {
	goal = strings.TrimSpace(goal)
	if n := utf8.RuneCountInString(goal); n < 10 || n > 2000 {
		return nil, ErrGoal
	}
	if agentID == "" {
		agentID = store.DefaultAgentID
	}
	a, err := r.store.GetAgent(agentID)
	if err != nil || !a.Enabled {
		return nil, fmt.Errorf("agent %q tidak ditemukan atau nonaktif", agentID)
	}
	if capIDR <= 0 {
		capIDR = DefaultCapIDR
	}
	if capIDR > MaxCapIDR {
		capIDR = MaxCapIDR
	}
	m := &store.Mission{ID: "mis_" + newID(), Title: titleOf(goal), Goal: goal, AgentID: a.ID, State: store.MissionPlanning, CapIDR: capIDR}
	if err := r.store.CreateMissionLimited(m, MaxActive); err != nil {
		if errors.Is(err, store.ErrMissionLimit) {
			return nil, ErrTooMany
		}
		return nil, err
	}
	r.store.AddAuditEntry("mission", "mission:start", m.ID, m.Title, "")
	r.launch(m.ID)
	return m, nil
}

// Cancel menghentikan misi yang berjalan.
func (r *Runner) Cancel(id string) error {
	m, err := r.store.GetMission(id)
	if err != nil {
		return store.ErrMissionNotFound
	}
	if !store.MissionActive(m.State) {
		return ErrNotActive
	}
	r.mu.Lock()
	cancel := r.cancels[id]
	r.mu.Unlock()
	if cancel != nil {
		cancel()
		return nil
	}
	if err := r.store.CancelIdleMission(id, "dibatalkan pemilik"); err != nil {
		if errors.Is(err, store.ErrMissionNotActive) {
			return ErrNotActive
		}
		return err
	}
	return nil
}

// Resume melanjutkan misi yang terjeda atau gagal mulai dari langkah pertama
// yang belum berhasil. capIDR > batas sekarang menaikkan batas biaya misi.
func (r *Runner) Resume(id string, capIDR int) error {
	// Klaim atomik: hanya satu permintaan "lanjutkan" yang menang, walau
	// tombolnya ditekan dua kali atau datang dari dashboard dan Telegram
	// bersamaan — misi tidak pernah dikerjakan dua pekerja sekaligus.
	switch err := r.store.ClaimMissionResume(id, MaxActive); {
	case errors.Is(err, store.ErrMissionNotFound):
		return store.ErrMissionNotFound
	case errors.Is(err, store.ErrMissionNotResumable):
		return ErrNotPaused
	case errors.Is(err, store.ErrMissionLimit):
		return ErrTooMany
	case err != nil:
		return err
	}
	m, err := r.store.GetMission(id)
	if err != nil {
		return store.ErrMissionNotFound
	}
	if capIDR > m.CapIDR {
		m.CapIDR = min(capIDR, MaxCapIDR)
	}
	for i, st := range m.Plan {
		if st.State != "done" {
			m.Step = i
			for j := i; j < len(m.Plan); j++ {
				m.Plan[j].State, m.Plan[j].Result, m.Plan[j].TaskID = "pending", "", ""
			}
			break
		}
	}
	if err := r.store.ResetMissionPlan(m); err != nil {
		return err
	}
	r.launch(id)
	return nil
}

// Wait menunggu semua misi di latar berhenti (dipakai uji & saat berhenti).
func (r *Runner) Wait() { r.wg.Wait() }

func (r *Runner) launch(id string) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	r.mu.Lock()
	// Pekerja lama untuk misi ini mungkin masih menutup diri (status sudah
	// diubah, goroutine belum selesai): pekerja baru menunggunya dulu, jadi
	// tidak pernah ada dua pekerja yang berjalan bersamaan.
	prev := r.done[id]
	r.cancels[id], r.done[id] = cancel, done
	r.mu.Unlock()
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		defer close(done)
		defer func() {
			r.mu.Lock()
			if r.done[id] == done {
				delete(r.cancels, id)
				delete(r.done, id)
			}
			r.mu.Unlock()
			cancel()
		}()
		if prev != nil {
			select {
			case <-prev:
			case <-ctx.Done():
				r.store.CancelIdleMission(id, "dibatalkan pemilik")
				return
			}
		}
		r.run(ctx, id)
	}()
}

func (r *Runner) run(ctx context.Context, id string) {
	m, err := r.store.GetMission(id)
	if err != nil || !store.MissionActive(m.State) {
		return // mis. dibatalkan sebelum pekerja sempat mulai
	}
	a, err := r.store.GetAgent(m.AgentID)
	if err != nil {
		a = &store.Agent{ID: store.DefaultAgentID, Name: "IDNBot"}
	}
	fail := func(msg string) {
		m.State, m.Error = store.MissionFailed, msg
		r.store.SaveMission(m)
		r.notify(fmt.Sprintf("⚠️ Misi \"%s\" berhenti: %s", m.Title, msg))
	}
	cancelled := func() {
		m.State, m.Error = store.MissionCancelled, "dibatalkan pemilik"
		r.store.SaveMission(m)
	}

	// 1. Rencana.
	if len(m.Plan) == 0 {
		steps, err := r.plan(ctx, m, a)
		if ctx.Err() != nil {
			cancelled()
			return
		}
		if err != nil {
			fail("gagal menyusun rencana: " + short(err.Error()))
			return
		}
		for _, s := range steps {
			m.Plan = append(m.Plan, store.MissionStep{Title: s, State: "pending"})
		}
		m.State, m.Step = store.MissionRunning, 0
		r.store.SaveMission(m)
	}

	// 2. Langkah demi langkah.
	for m.Step < len(m.Plan) {
		if ctx.Err() != nil {
			cancelled()
			return
		}
		if spent := r.store.MissionCost(m.ID); spent >= m.CapIDR {
			fail(fmt.Sprintf("batas biaya misi tercapai (Rp%d dari Rp%d) — naikkan batasnya lewat tombol Lanjutkan", spent, m.CapIDR))
			return
		}
		i := m.Step
		taskID := "task_" + newID()
		if err := r.store.CreateTask(taskID, store.MissionSession(m.ID), r.stepPrompt(m, i), 1); err != nil {
			fail("gagal membuat tugas: " + short(err.Error()))
			return
		}
		r.store.SetTaskAgent(taskID, m.AgentID)
		m.Plan[i].State, m.Plan[i].TaskID, m.State = "running", taskID, store.MissionRunning
		r.store.SaveMission(m)

		res, err := r.loop.Run(ctx, taskID)
		if errors.Is(err, agent.ErrWaitingApproval) {
			m.State = store.MissionWaiting
			r.store.SaveMission(m)
			r.notify(fmt.Sprintf("⏸️ Misi \"%s\" menunggu persetujuanmu di langkah %d: %s", m.Title, i+1, m.Plan[i].Title))
			res, err = r.waitTask(ctx, taskID)
			m.State = store.MissionRunning
		}
		if ctx.Err() != nil {
			cancelled()
			return
		}
		if err != nil {
			m.Plan[i].State, m.Plan[i].Result = "failed", short(err.Error())
		} else {
			m.Plan[i].State, m.Plan[i].Result = "done", clip(res, stepResultMax)
		}
		m.Step = i + 1
		r.store.SaveMission(m)
	}

	// 3. Laporan akhir.
	done := 0
	for _, s := range m.Plan {
		if s.State == "done" {
			done++
		}
	}
	if done == 0 {
		fail("tidak ada langkah yang berhasil dikerjakan")
		return
	}
	report, err := r.report(ctx, m, a)
	if ctx.Err() != nil {
		cancelled()
		return
	}
	if err != nil || report == "" {
		report = m.Plan[len(m.Plan)-1].Result // cadangan: hasil langkah terakhir
	}
	m.State, m.Result, m.Error = store.MissionDone, report, ""
	r.store.SaveMission(m)
	r.store.AddAuditEntry("mission", "mission:done", m.ID, fmt.Sprintf("%d/%d langkah, Rp%d", done, len(m.Plan), r.store.MissionCost(m.ID)), "")
	r.notify(fmt.Sprintf("🎯 Misi selesai: %s\n\n%s", m.Title, clip(report, 3500)))
}

// waitTask menunggu tugas yang tertahan persetujuan sampai selesai.
func (r *Runner) waitTask(ctx context.Context, taskID string) (string, error) {
	deadline := time.Now().Add(waitMax)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			r.loop.Cancel(taskID)
			return "", ctx.Err()
		case <-time.After(waitPoll):
		}
		t, err := r.store.GetTask(taskID)
		if err != nil {
			return "", err
		}
		if store.IsTerminal(t.State) {
			if t.State == store.StateCompleted {
				return t.Result, nil
			}
			msg := t.Error
			if msg == "" {
				msg = "langkah " + t.State
			}
			return "", errors.New(msg)
		}
	}
	return "", errors.New("persetujuan tidak diputuskan dalam 24 jam")
}

func (r *Runner) plan(ctx context.Context, m *store.Mission, a *store.Agent) ([]string, error) {
	prompt := fmt.Sprintf(`Kamu %s%s. Pecah TUJUAN di bawah menjadi %d–%d langkah kerja berurutan yang konkret dan bisa dikerjakan satu per satu (riset, menulis, menghitung, memeriksa, dst.). Langkah terakhir menyiapkan hasil akhir untuk pemilik. Jangan menambah langkah yang tidak perlu — tujuan sederhana cukup 1–2 langkah.
Balas HANYA dengan JSON array berisi judul langkah (string, maks 120 karakter), dalam bahasa yang sama dengan tujuan.
TUJUAN:
%s`, a.Name, roleSuffix(a), MinSteps, MaxSteps, m.Goal)
	out, err := r.loop.Ask(ctx, m.ID, 2, "", prompt)
	if err != nil {
		return nil, err
	}
	steps := parsePlan(out)
	if len(steps) == 0 {
		steps = []string{clip(m.Goal, 120)} // cadangan: kerjakan tujuan sebagai satu langkah
	}
	return steps, nil
}

func (r *Runner) stepPrompt(m *store.Mission, i int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Kamu sedang mengerjakan MISI dari pemilik.\nTujuan: %s\n\nRencana:\n", m.Goal)
	for j, s := range m.Plan {
		mark := "  "
		switch {
		case j == i:
			mark = "→ "
		case s.State == "done":
			mark = "✓ "
		case s.State == "failed":
			mark = "✗ "
		}
		fmt.Fprintf(&b, "%s%d. %s\n", mark, j+1, s.Title)
	}
	budget := 6000
	var prev []string
	for j := i - 1; j >= 0 && budget > 0; j-- {
		s := m.Plan[j]
		if s.State != "done" || s.Result == "" {
			continue
		}
		res := clip(s.Result, min(1500, budget))
		budget -= utf8.RuneCountInString(res)
		prev = append([]string{fmt.Sprintf("[Langkah %d — %s]\n%s", j+1, s.Title, res)}, prev...)
	}
	if len(prev) > 0 {
		b.WriteString("\nHasil langkah sebelumnya:\n" + strings.Join(prev, "\n\n") + "\n")
	}
	fmt.Fprintf(&b, "\nKerjakan SEKARANG hanya langkah %d: %s\nBerikan hasil yang lengkap dan siap dipakai langkah berikutnya. Jangan bertanya balik ke pemilik — bila ada yang kurang jelas, ambil asumsi yang wajar dan sebutkan.", i+1, m.Plan[i].Title)
	return b.String()
}

func (r *Runner) report(ctx context.Context, m *store.Mission, a *store.Agent) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "Tujuan misi: %s\n\nHasil setiap langkah:\n", m.Goal)
	budget := 9000
	for j, s := range m.Plan {
		res := s.Result
		if s.State != "done" {
			res = "(gagal: " + s.Result + ")"
		}
		res = clip(res, max(300, min(2500, budget)))
		budget -= utf8.RuneCountInString(res)
		fmt.Fprintf(&b, "\n[%d. %s]\n%s\n", j+1, s.Title, res)
	}
	b.WriteString("\nSusun LAPORAN AKHIR untuk pemilik dalam bahasa yang sama dengan tujuan: mulai dengan hasil utama yang menjawab tujuan, lalu poin-poin penting, dan sebutkan bila ada langkah yang gagal. Ringkas dan langsung bisa dipakai.")
	return r.loop.Ask(ctx, m.ID, 2, fmt.Sprintf("Kamu %s%s, menyusun laporan hasil misi.", a.Name, roleSuffix(a)), b.String())
}

func (r *Runner) notify(text string) {
	if r.Notify == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := r.Notify(ctx, text); err != nil {
		r.log.Warn("gagal mengirim kabar misi", "error", err)
	}
}

// parsePlan mengambil daftar langkah dari balasan model (JSON array, atau
// daftar bernomor sebagai cadangan).
func parsePlan(out string) []string {
	var steps []string
	if i, j := strings.Index(out, "["), strings.LastIndex(out, "]"); i >= 0 && j > i {
		var arr []any
		if json.Unmarshal([]byte(out[i:j+1]), &arr) == nil {
			for _, v := range arr {
				switch x := v.(type) {
				case string:
					steps = append(steps, x)
				case map[string]any:
					if t, ok := x["title"].(string); ok {
						steps = append(steps, t)
					}
				}
			}
		}
	}
	if len(steps) == 0 {
		for _, line := range strings.Split(out, "\n") {
			line = strings.TrimSpace(line)
			t := strings.TrimLeft(line, "0123456789.)-* ")
			if t != line && t != "" {
				steps = append(steps, t)
			}
		}
	}
	var clean []string
	for _, s := range steps {
		if s = clip(strings.TrimSpace(s), 120); s != "" && len(clean) < MaxSteps {
			clean = append(clean, s)
		}
	}
	return clean
}

func roleSuffix(a *store.Agent) string {
	if a.Role == "" {
		return ""
	}
	return " (" + a.Role + ")"
}

func titleOf(goal string) string {
	t := strings.TrimSpace(strings.SplitN(goal, "\n", 2)[0])
	return clip(t, 80)
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func short(s string) string { return clip(s, 300) }

func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprint(time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
