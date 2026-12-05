package agent

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// riskyTool untuk menguji jalur approval.
type riskyTool struct{}

func (riskyTool) Name() string           { return "risky" }
func (riskyTool) Description() string    { return "tool berisiko" }
func (riskyTool) Risk() policy.Risk      { return policy.RiskHigh }
func (riskyTool) Timeout() time.Duration { return 5 * time.Second }
func (riskyTool) MaxOutputBytes() int    { return 1024 }
func (riskyTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	return "risky selesai", nil
}

func testLoop(t *testing.T) (*Loop, *store.Store) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	reg := gateway.NewRegistry()
	reg.Register(gateway.MockProvider{})
	routes := map[int]gateway.TierRoute{
		0: {Provider: "mock-local", Model: "mock"},
		1: {Provider: "mock-local", Model: "mock"},
		2: {Provider: "mock-local", Model: "mock"},
		3: {Provider: "mock-local", Model: "mock"},
	}
	gw := gateway.NewGateway(reg, routes, gateway.RateTable{}, st, slog.Default())
	toolReg := tools.NewRegistry()
	tools.RegisterBuiltins(toolReg)
	toolReg.Register(riskyTool{})
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	mem := memory.New(st)
	l := NewLoop(st, gw, ex, toolReg, mem, 100000, 500, 1500, slog.Default())
	l.noSummary = true // ringkasan di latar diuji terpisah (TestSummarize)
	return l, st
}

func TestLoopSimple(t *testing.T) {
	loop, st := testLoop(t)
	if err := st.CreateTask("t1", "s1", "halo", 1); err != nil {
		t.Fatal(err)
	}
	reply, err := loop.Run(context.Background(), "t1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, "gema") {
		t.Fatalf("balasan: %s", reply)
	}
	task, _ := st.GetTask("t1")
	if task.State != store.StateCompleted {
		t.Fatalf("state: %s", task.State)
	}
	// Biaya tercatat.
	total, _ := st.SumCostForTask("t1")
	if total != 0 {
		t.Fatalf("biaya mock harus 0, dapat %d", total)
	}
	steps, _ := st.ListSteps("t1")
	if len(steps) < 2 {
		t.Fatalf("langkah tercatat: %d", len(steps))
	}
}

// TestComplexBudgetContinues: biaya 600 (di atas plafon standar 500, di bawah
// plafon kompleks 1500) — task tetap jalan sampai selesai + ada catatan audit.
func TestComplexBudgetContinues(t *testing.T) {
	loop, st := testLoop(t)
	if err := st.CreateTask("t1", "s1", "halo", 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddCostRecord("c1", "t1", "vikey", 1, "gpt-5.6-luna", 1000, 500, 600); err != nil {
		t.Fatal(err)
	}
	if _, err := loop.Run(context.Background(), "t1"); err != nil {
		t.Fatalf("task kompleks seharusnya jalan: %v", err)
	}
	task, _ := st.GetTask("t1")
	if task.State != store.StateCompleted {
		t.Fatalf("state: %s", task.State)
	}
	flagged, err := st.HasAuditEntry("budget:complex_task", "t1")
	if err != nil || !flagged {
		t.Fatal("catatan audit budget:complex_task tidak ada")
	}
}

// TestComplexBudgetApproval: biaya 1600 (di atas plafon kompleks 1500) — task
// berhenti menunggu approval budget:continue; setelah disetujui, loop lanjut
// dan selesai.
func TestComplexBudgetApproval(t *testing.T) {
	loop, st := testLoop(t)
	if err := st.CreateTask("t1", "s1", "halo", 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddCostRecord("c1", "t1", "vikey", 1, "gpt-5.6-luna", 1000, 500, 1600); err != nil {
		t.Fatal(err)
	}
	_, err := loop.Run(context.Background(), "t1")
	if !errors.Is(err, ErrWaitingApproval) {
		t.Fatalf("seharusnya menunggu approval, dapat err=%v", err)
	}
	task, _ := st.GetTask("t1")
	if task.State != store.StateWaitingApproval {
		t.Fatalf("state: %s", task.State)
	}
	appr, err := st.LatestApprovalForTask("t1")
	if err != nil {
		t.Fatal(err)
	}
	if appr.Action != "budget:continue" {
		t.Fatalf("action approval: %s", appr.Action)
	}
	if appr.Status != "pending" {
		t.Fatalf("status approval: %s", appr.Status)
	}
	// Setujui → resume → selesai.
	if ok, err := st.DecideApproval(appr.ID, "approved", "owner"); err != nil || !ok {
		t.Fatalf("gagal menyetujui: ok=%v err=%v", ok, err)
	}
	if _, err := loop.Resume(context.Background(), "t1"); err != nil {
		t.Fatalf("resume setelah approval budget: %v", err)
	}
	task, _ = st.GetTask("t1")
	if task.State != store.StateCompleted {
		t.Fatalf("state setelah resume: %s", task.State)
	}
}

func TestLoopWithTool(t *testing.T) {
	loop, st := testLoop(t)
	if err := st.CreateTask("t1", "s1", "jam berapa sekarang?", 1); err != nil {
		t.Fatal(err)
	}
	reply, err := loop.Run(context.Background(), "t1")
	if err != nil {
		t.Fatal(err)
	}
	task, _ := st.GetTask("t1")
	if task.State != store.StateCompleted {
		t.Fatalf("state: %s (err: %s)", task.State, task.Error)
	}
	if !strings.Contains(reply, "hasil tool") {
		t.Fatalf("balasan seharusnya memuat hasil tool: %s", reply)
	}
	// Tool call terekam sebagai langkah task.
	steps, _ := st.ListSteps("t1")
	found := false
	for _, s := range steps {
		if s.Kind == "tool_call" {
			found = true
		}
	}
	if !found {
		t.Fatal("langkah tool_call tidak tercatat")
	}
}

func TestLoopApprovalFlow(t *testing.T) {
	loop, st := testLoop(t)
	if err := st.CreateTask("t1", "s1", "panggil risky", 1); err != nil {
		t.Fatal(err)
	}
	_, err := loop.Run(context.Background(), "t1")
	if !errors.Is(err, ErrWaitingApproval) {
		t.Fatalf("seharusnya menunggu approval, dapat: %v", err)
	}
	task, _ := st.GetTask("t1")
	if task.State != store.StateWaitingApproval {
		t.Fatalf("state: %s", task.State)
	}
	appr, err := st.PendingApprovalForTask("t1")
	if err != nil {
		t.Fatal("approval seharusnya dibuat:", err)
	}
	// Tool TIDAK boleh berjalan sebelum approval.
	if _, err := st.GetToolCallByKey("approval:" + appr.ID); err == nil {
		t.Fatal("tool berjalan sebelum approval — pelanggaran FR-017")
	}
	// Setujui, lalu resume.
	ok, err := st.DecideApproval(appr.ID, "approved", "owner")
	if err != nil || !ok {
		t.Fatal("decide gagal:", err, ok)
	}
	reply, err := loop.Resume(context.Background(), "t1")
	if err != nil {
		t.Fatal("resume:", err)
	}
	task, _ = st.GetTask("t1")
	if task.State != store.StateCompleted {
		t.Fatalf("state setelah resume: %s", task.State)
	}
	if !strings.Contains(reply, "risky selesai") {
		t.Fatalf("balasan setelah resume: %s", reply)
	}
}

func TestLoopApprovalRejected(t *testing.T) {
	loop, st := testLoop(t)
	if err := st.CreateTask("t1", "s1", "panggil risky", 1); err != nil {
		t.Fatal(err)
	}
	loop.Run(context.Background(), "t1")
	appr, _ := st.PendingApprovalForTask("t1")
	st.DecideApproval(appr.ID, "rejected", "owner")
	_, err := loop.Resume(context.Background(), "t1")
	if err == nil {
		t.Fatal("resume setelah penolakan seharusnya error")
	}
	task, _ := st.GetTask("t1")
	if task.State != store.StateRejected {
		t.Fatalf("state: %s", task.State)
	}
}

func TestLoopBudgetExceeded(t *testing.T) {
	loop, st := testLoop(t)
	// Habiskan plafon bulanan.
	st.AddCostRecord("c1", "t0", "vikey", 1, "m", 100, 100, 100000)
	if err := st.CreateTask("t1", "s1", "halo", 1); err != nil {
		t.Fatal(err)
	}
	_, err := loop.Run(context.Background(), "t1")
	if err == nil || !strings.Contains(err.Error(), "plafon") {
		t.Fatalf("plafon habis seharusnya menghentikan task: %v", err)
	}
	task, _ := st.GetTask("t1")
	if task.State != store.StateFailed {
		t.Fatalf("state: %s", task.State)
	}
}

func TestLoopCancel(t *testing.T) {
	loop, st := testLoop(t)
	if err := st.CreateTask("t1", "s1", "halo", 1); err != nil {
		t.Fatal(err)
	}
	if !loop.Cancel("t1") {
		t.Fatal("cancel seharusnya berhasil")
	}
	task, _ := st.GetTask("t1")
	if task.State != store.StateCancelled {
		t.Fatalf("state: %s", task.State)
	}
}

func TestLoopSessionHistory(t *testing.T) {
	loop, st := testLoop(t)
	// Sesi dengan riwayat: pesan sebelumnya harus masuk konteks.
	st.EnsureSession("s1", "dashboard")
	st.AddMessage("m1", "s1", "user", "nama saya Agung")
	st.AddMessage("m2", "s1", "assistant", "halo Agung")
	st.AddMessage("m3", "s1", "user", "siapa nama saya?")
	if err := st.CreateTask("t1", "s1", "siapa nama saya?", 1); err != nil {
		t.Fatal(err)
	}
	reply, err := loop.Run(context.Background(), "t1")
	if err != nil {
		t.Fatal(err)
	}
	// Mock menggemakan riwayat — balasan harus memuat pesan sebelumnya.
	if !strings.Contains(reply, "nama saya Agung") {
		t.Fatalf("riwayat sesi tidak masuk konteks: %s", reply)
	}
}

func TestLoopMemoryContext(t *testing.T) {
	loop, st := testLoop(t)
	mem := memory.New(st)
	if _, err := mem.Save("fact", "pengguna alergi kacang tanah"); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateTask("t1", "s1", "apa alergi saya?", 1); err != nil {
		t.Fatal(err)
	}
	reply, err := loop.Run(context.Background(), "t1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, "alergi kacang tanah") {
		t.Fatalf("memori tidak masuk konteks: %s", reply)
	}
}

func TestLoopDoubleRun(t *testing.T) {
	loop, st := testLoop(t)
	if err := st.CreateTask("t1", "s1", "halo", 1); err != nil {
		t.Fatal(err)
	}
	st.UpdateTaskState("t1", store.StateRunning)
	if _, err := loop.Run(context.Background(), "t1"); err == nil {
		t.Fatal("task yang sedang berjalan seharusnya ditolak")
	}
}

// brokenRisky adalah tool berisiko yang selalu gagal (mis. repo privat tanpa token).
type brokenRisky struct{ riskyTool }

func (brokenRisky) Execute(ctx context.Context, args map[string]any) (string, error) {
	return "", errors.New("tidak ditemukan (404) — repositori privat butuh token")
}

// Tool yang gagal SETELAH disetujui tidak menggagalkan tugas: galatnya
// diserahkan ke model agar dijelaskan ke pemilik.
func TestLoopApprovedToolFailureExplained(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	reg := gateway.NewRegistry()
	reg.Register(gateway.MockProvider{})
	routes := map[int]gateway.TierRoute{}
	for i := 0; i <= 3; i++ {
		routes[i] = gateway.TierRoute{Provider: "mock-local", Model: "mock"}
	}
	gw := gateway.NewGateway(reg, routes, gateway.RateTable{}, st, slog.Default())
	toolReg := tools.NewRegistry()
	tools.RegisterBuiltins(toolReg)
	toolReg.Register(brokenRisky{})
	loop := NewLoop(st, gw, tools.NewExecutor(st, toolReg, slog.Default()), toolReg, memory.New(st), 100000, 500, 1500, slog.Default())
	loop.noSummary = true
	st.CreateTask("t1", "s1", "panggil risky", 1)
	if _, err := loop.Run(context.Background(), "t1"); !errors.Is(err, ErrWaitingApproval) {
		t.Fatalf("seharusnya menunggu approval: %v", err)
	}
	appr, _ := st.PendingApprovalForTask("t1")
	st.DecideApproval(appr.ID, "approved", "owner")
	reply, err := loop.Resume(context.Background(), "t1")
	if err != nil {
		t.Fatal("resume:", err)
	}
	task, _ := st.GetTask("t1")
	if task.State != store.StateCompleted || !strings.Contains(reply, "butuh token") {
		t.Fatalf("tugas harus selesai dengan penjelasan galat: state=%s reply=%s", task.State, reply)
	}
}
