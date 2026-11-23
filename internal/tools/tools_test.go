package tools

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/store"
)

func testExecutor(t *testing.T) (*Executor, *store.Store) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	reg := NewRegistry()
	if err := RegisterBuiltins(reg); err != nil {
		t.Fatal(err)
	}
	return NewExecutor(st, reg, slog.Default()), st
}

func TestExecuteEcho(t *testing.T) {
	ex, _ := testExecutor(t)
	out, err := ex.Execute(context.Background(), "t1", "echo", map[string]any{"text": "halo"}, "key-1")
	if err != nil {
		t.Fatal(err)
	}
	if out != "halo" {
		t.Fatalf("echo: %q", out)
	}
}

func TestExecuteTimeNow(t *testing.T) {
	ex, _ := testExecutor(t)
	out, err := ex.Execute(context.Background(), "t1", "time_now", map[string]any{}, "key-1")
	if err != nil {
		t.Fatal(err)
	}
	if out == "" {
		t.Fatal("time_now kosong")
	}
}

func TestIdempotency(t *testing.T) {
	ex, st := testExecutor(t)
	out1, err := ex.Execute(context.Background(), "t1", "echo", map[string]any{"text": "satu"}, "key-dup")
	if err != nil {
		t.Fatal(err)
	}
	// Key sama, argumen berbeda — harus mengembalikan hasil rekaman pertama.
	out2, err := ex.Execute(context.Background(), "t1", "echo", map[string]any{"text": "dua"}, "key-dup")
	if err != nil {
		t.Fatal(err)
	}
	if out1 != out2 || out2 != "satu" {
		t.Fatalf("idempotency gagal: %q vs %q", out1, out2)
	}
	// Hanya satu rekaman tersimpan.
	if _, err := st.GetToolCallByKey("key-dup"); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownTool(t *testing.T) {
	ex, _ := testExecutor(t)
	if _, err := ex.Execute(context.Background(), "t1", "tidak-ada", map[string]any{}, "key-1"); err == nil {
		t.Fatal("tool tak dikenal seharusnya error")
	}
}

// slowTool mensimulasikan tool yang melebihi timeout.
type slowTool struct{}

func (slowTool) Name() string           { return "slow" }
func (slowTool) Description() string    { return "tool lambat" }
func (slowTool) Risk() policy.Risk      { return policy.RiskLow }
func (slowTool) Timeout() time.Duration { return 50 * time.Millisecond }
func (slowTool) MaxOutputBytes() int    { return 1024 }
func (slowTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	select {
	case <-time.After(2 * time.Second):
		return "terlambat", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func TestTimeout(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	reg := NewRegistry()
	reg.Register(slowTool{})
	ex := NewExecutor(st, reg, slog.Default())
	if _, err := ex.Execute(context.Background(), "t1", "slow", map[string]any{}, "key-1"); err == nil {
		t.Fatal("tool yang timeout seharusnya error")
	}
}

// riskyTool mensimulasikan tool risiko tinggi (wajib approval).
type riskyTool struct{}

func (riskyTool) Name() string           { return "risky" }
func (riskyTool) Description() string    { return "tool berisiko" }
func (riskyTool) Risk() policy.Risk      { return policy.RiskHigh }
func (riskyTool) Timeout() time.Duration { return 5 * time.Second }
func (riskyTool) MaxOutputBytes() int    { return 1024 }
func (riskyTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	return "tidak boleh jalan", nil
}

func TestApprovalRequired(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	reg := NewRegistry()
	reg.Register(riskyTool{})
	ex := NewExecutor(st, reg, slog.Default())
	_, err = ex.Execute(context.Background(), "t1", "risky", map[string]any{}, "key-1")
	if !errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("tool risiko tinggi harus ErrApprovalRequired, dapat: %v", err)
	}
}
