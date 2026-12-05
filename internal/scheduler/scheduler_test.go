package scheduler

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

func TestNextRun(t *testing.T) {
	base := time.Date(2026, 11, 23, 8, 0, 0, 0, time.UTC)
	cases := []struct {
		expr string
		want time.Time
	}{
		{"0 9 * * *", time.Date(2026, 11, 23, 9, 0, 0, 0, time.UTC)},
		{"*/15 * * * *", time.Date(2026, 11, 23, 8, 15, 0, 0, time.UTC)},
		{"30 8 * * *", time.Date(2026, 11, 23, 8, 30, 0, 0, time.UTC)},
		{"0 8 * * *", time.Date(2026, 11, 24, 8, 0, 0, 0, time.UTC)}, // sudah lewat hari ini
		{"0 0 1 * *", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)},
	}
	for _, c := range cases {
		got, err := NextRun(c.expr, base)
		if err != nil {
			t.Errorf("NextRun(%q): %v", c.expr, err)
			continue
		}
		if !got.Equal(c.want) {
			t.Errorf("NextRun(%q) = %v, mau %v", c.expr, got, c.want)
		}
	}
	if _, err := NextRun("tidak valid", base); err == nil {
		t.Error("ekspresi tidak valid seharusnya error")
	}
	if _, err := NextRun("61 * * * *", base); err == nil {
		t.Error("menit 61 seharusnya error")
	}
}

func TestRunOnce(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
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
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	mem := memory.New(st)
	loop := agent.NewLoop(st, gw, ex, toolReg, mem, 100000, 500, 1500, slog.Default())
	sch := New(st, loop, time.Minute, slog.Default())

	// Tugas yang sudah waktunya jalan.
	past := time.Now().Add(-time.Minute)
	if err := st.CreateScheduledTask("sched_1", "tes", "* * * * *", "halo terjadwal", past); err != nil {
		t.Fatal(err)
	}
	sch.RunOnce(context.Background())
	// Task terjadwal harus selesai.
	tasks, err := st.ListTasks(10)
	if err != nil || len(tasks) != 1 {
		t.Fatalf("task terjadwal tidak jalan: %d err=%v", len(tasks), err)
	}
	if tasks[0].State != store.StateCompleted {
		t.Fatalf("state task terjadwal: %s", tasks[0].State)
	}
	// next_run_at harus maju ke depan (driver mengembalikan RFC3339).
	list, _ := st.ListScheduledTasks()
	next, err := time.Parse(time.RFC3339, list[0].NextRunAt)
	if err != nil {
		t.Fatalf("next_run_at tidak dapat di-parsing: %q (%v)", list[0].NextRunAt, err)
	}
	if !next.After(time.Now()) {
		t.Fatalf("next_run_at tidak maju: %s", list[0].NextRunAt)
	}
}

func TestShouldNotify(t *testing.T) {
	cases := []struct {
		status, result string
		want           bool
	}{
		{"completed", "Ada kandidat: X-SOL", true},
		{"completed", "[SENYAP]", false},
		{"completed", "  [SENYAP]\n", false},
		{"completed", "[SENYAP] tapi ada teks lain", true}, // harus persis
		{"completed", "", true},
		{"failed", "[SENYAP]", true}, // kegagalan selalu dilaporkan
	}
	for _, c := range cases {
		if got := shouldNotify(c.status, c.result); got != c.want {
			t.Errorf("shouldNotify(%q, %q) = %v, ingin %v", c.status, c.result, got, c.want)
		}
	}
}
