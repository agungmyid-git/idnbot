package tools

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/store"
)

type mediumTool struct{}

func (mediumTool) Name() string           { return "medium" }
func (mediumTool) Description() string    { return "tool risiko menengah" }
func (mediumTool) Risk() policy.Risk      { return policy.RiskMedium }
func (mediumTool) Timeout() time.Duration { return time.Second }
func (mediumTool) MaxOutputBytes() int    { return 100 }
func (mediumTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	return "jalan", nil
}

func TestToolRules(t *testing.T) {
	ex, st := testExecutor(t)
	ex.registry.Register(mediumTool{})
	ex.registry.Register(riskyTool{})
	ctx := context.Background()

	// Bawaan: menengah bertanya; "auto" → jalan tanpa bertanya.
	if _, err := ex.Execute(ctx, "t1", "medium", nil, "k1"); !errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("bawaan menengah: %v", err)
	}
	st.SetToolRule("medium", store.ToolAuto)
	if out, err := ex.Execute(ctx, "t1", "medium", nil, "k2"); err != nil || out != "jalan" {
		t.Fatalf("auto: %q %v", out, err)
	}
	// Risiko tinggi tetap bertanya walau diberi auto.
	st.SetToolRule("risky", store.ToolAuto)
	if _, err := ex.Execute(ctx, "t1", "risky", nil, "k3"); !errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("tinggi harus tetap bertanya: %v", err)
	}
	// Tool aman bisa diminta bertanya dulu, atau dimatikan.
	st.SetToolRule("echo", store.ToolAsk)
	if _, err := ex.Execute(ctx, "t1", "echo", map[string]any{"text": "x"}, "k4"); !errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("ask: %v", err)
	}
	st.SetToolRule("echo", store.ToolOff)
	if _, err := ex.Execute(ctx, "t1", "echo", map[string]any{"text": "x"}, "k5"); err == nil || errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("off: %v", err)
	}
	st.SetToolRule("echo", "")
	if _, err := ex.Execute(ctx, "t1", "echo", map[string]any{"text": "x"}, "k6"); err != nil {
		t.Fatalf("kembali ke bawaan: %v", err)
	}
	if err := st.SetToolRule("echo", "aneh"); err == nil {
		t.Fatal("mode tak dikenal harus ditolak")
	}
}
