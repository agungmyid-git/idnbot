package agent

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

type namedProvider struct {
	name string
	fn   func(req gateway.Request) (gateway.Completion, error)
	n    int
}

func (p *namedProvider) Name() string { return p.name }
func (p *namedProvider) Complete(ctx context.Context, req gateway.Request) (gateway.Completion, error) {
	p.n++
	return p.fn(req)
}

// tieredLoop memetakan tier 0..4 ke provider yang berbeda.
func tieredLoop(t *testing.T, providers map[int]*namedProvider) (*Loop, *store.Store) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	reg := gateway.NewRegistry()
	routes := map[int]gateway.TierRoute{}
	rates := gateway.RateTable{}
	for tier, p := range providers {
		reg.Register(p)
		routes[tier] = gateway.TierRoute{Provider: p.name, Model: p.name}
		rates[p.name] = gateway.Rate{}
	}
	gw := gateway.NewGateway(reg, routes, rates, st, slog.Default())
	toolReg := tools.NewRegistry()
	tools.RegisterBuiltins(toolReg)
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	return NewLoop(st, gw, ex, toolReg, memory.New(st), 100000, 500, 1500, slog.Default()), st
}

func failing(name string) *namedProvider {
	return &namedProvider{name: name, fn: func(gateway.Request) (gateway.Completion, error) {
		return gateway.Completion{}, errors.New("HTTP 503")
	}}
}

func answering(name, reply string) *namedProvider {
	return &namedProvider{name: name, fn: func(gateway.Request) (gateway.Completion, error) {
		return gateway.Completion{Reply: reply}, nil
	}}
}

func TestEscalateOnProviderFailure(t *testing.T) {
	loop, st := tieredLoop(t, map[int]*namedProvider{
		1: failing("murah"), 2: answering("menengah", "dijawab tier 2"), 3: answering("kuat", "tier 3"),
	})
	st.CreateTask("t1", "s1", "apa kabar hari ini?", 1) // tier 1
	reply, err := loop.Run(context.Background(), "t1")
	if err != nil || reply != "dijawab tier 2" {
		t.Fatalf("reply=%q err=%v", reply, err)
	}
	task, _ := st.GetTask("t1")
	if task.Tier != 2 {
		t.Fatalf("tier task seharusnya 2, dapat %d", task.Tier)
	}
	steps, _ := st.ListSteps("t1")
	var found bool
	for _, s := range steps {
		if s.Kind == "escalate" && strings.Contains(s.Detail, "1 → 2") {
			found = true
		}
	}
	if !found {
		t.Fatalf("langkah escalate tidak tercatat: %+v", steps)
	}
}

func TestEscalateOnEmptyReply(t *testing.T) {
	loop, st := tieredLoop(t, map[int]*namedProvider{
		1: answering("murah", "  "), 2: answering("menengah", "jawaban berisi"),
	})
	st.CreateTask("t1", "s1", "apa kabar hari ini?", 1)
	reply, err := loop.Run(context.Background(), "t1")
	if err != nil || reply != "jawaban berisi" {
		t.Fatalf("reply=%q err=%v", reply, err)
	}
}

// Eskalasi berhenti di tier 3: tier 4 (flagship) tidak pernah dipakai
// otomatis, walau tier 3 gagal.
func TestEscalationNeverReachesFlagship(t *testing.T) {
	flagship := answering("flagship", "mahal")
	loop, st := tieredLoop(t, map[int]*namedProvider{
		3: failing("kuat"), 4: flagship,
	})
	st.CreateTask("t1", "s1", "tolong debug kode ini", 1) // kata kunci kode → tier 3
	if _, err := loop.Run(context.Background(), "t1"); err == nil {
		t.Fatal("seharusnya gagal")
	}
	if flagship.n != 0 {
		t.Fatal("tier 4 dipakai otomatis")
	}
	task, _ := st.GetTask("t1")
	if task.State != store.StateFailed || task.Tier != 3 {
		t.Fatalf("state=%s tier=%d", task.State, task.Tier)
	}
}

// Tool gagal berulang → eskalasi sekali sebelum batas kegagalan.
func TestEscalateOnToolErrors(t *testing.T) {
	bad := &namedProvider{name: "murah", fn: func(gateway.Request) (gateway.Completion, error) {
		return gateway.Completion{ToolCalls: []gateway.ToolCall{{Name: "echo", Arguments: `{}`}}}, nil
	}}
	good := &namedProvider{name: "menengah", fn: func(req gateway.Request) (gateway.Completion, error) {
		return gateway.Completion{Reply: "diperbaiki tier 2"}, nil
	}}
	loop, st := tieredLoop(t, map[int]*namedProvider{1: bad, 2: good})
	st.CreateTask("t1", "s1", "apa kabar hari ini?", 1)
	reply, err := loop.Run(context.Background(), "t1")
	if err != nil || reply != "diperbaiki tier 2" {
		t.Fatalf("reply=%q err=%v", reply, err)
	}
	if bad.n != 2 {
		t.Fatalf("tier 1 seharusnya dipanggil 2× sebelum eskalasi, dapat %d", bad.n)
	}
}
