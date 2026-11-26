package eval

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// tierProvider menjawab benar atau salah tergantung kualitasnya.
type tierProvider struct {
	name  string
	smart bool
}

func (p tierProvider) Name() string { return p.name }
func (p tierProvider) Complete(ctx context.Context, req gateway.Request) (gateway.Completion, error) {
	usage := gateway.Usage{InputTokens: 1000, OutputTokens: 100}
	if !p.smart {
		return gateway.Completion{Reply: "tidak tahu", Usage: usage}, nil
	}
	msgs := req.Messages
	last := msgs[len(msgs)-1]
	if last.Role == gateway.RoleTool {
		return gateway.Completion{Reply: "hasil: " + last.Content, Usage: usage}, nil
	}
	answers := map[string]string{
		"17 dikali 23": "391", "ibu kota": "Jakarta", "setelah hari Senin": "Selasa",
		"good morning": "Selamat pagi", "prima terkecil": "2", "Ringkas": "Kopi populer di Indonesia.",
	}
	for k, v := range answers {
		if strings.Contains(last.Content, k) {
			return gateway.Completion{Reply: v, Usage: usage}, nil
		}
	}
	if strings.Contains(last.Content, "tool waktu") {
		return gateway.Completion{ToolCalls: []gateway.ToolCall{{ID: "c1", Name: "time_now", Arguments: "{}"}}, Usage: usage}, nil
	}
	if strings.Contains(last.Content, "tool echo") {
		return gateway.Completion{ToolCalls: []gateway.ToolCall{{ID: "c1", Name: "echo", Arguments: `{"text":"merdeka"}`}}, Usage: usage}, nil
	}
	return gateway.Completion{Reply: "?", Usage: usage}, nil
}

func testRunner(t *testing.T, smart map[int]bool) (*Runner, *store.Store) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	reg := gateway.NewRegistry()
	routes := map[int]gateway.TierRoute{}
	rates := gateway.RateTable{}
	var tiers []int
	for tier := 0; tier <= 3; tier++ {
		name := "p" + string(rune('0'+tier))
		reg.Register(tierProvider{name: name, smart: smart[tier]})
		routes[tier] = gateway.TierRoute{Provider: name, Model: name}
		rates[name] = gateway.Rate{InputPer1M: 1000 * (tier + 1), OutputPer1M: 5000 * (tier + 1)}
		tiers = append(tiers, tier)
	}
	gw := gateway.NewGateway(reg, routes, rates, st, slog.Default())
	toolReg := tools.NewRegistry()
	tools.RegisterBuiltins(toolReg)
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	loop := agent.NewLoop(st, gw, ex, toolReg, nil, 1_000_000, 500, 1500, slog.Default())
	return NewRunner(st, loop, nil, tiers, slog.Default()), st
}

func TestEvalRunAndProposal(t *testing.T) {
	r, st := testRunner(t, map[int]bool{1: true, 2: true, 3: true}) // tier 0 lemah
	var notified string
	r.Notify = func(ctx context.Context, text string) error { notified = text; return nil }
	run, err := r.RunSync(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != "completed" || run.ProposalStatus != "pending" {
		t.Fatalf("run: %+v", run)
	}
	var rep Report
	if err := json.Unmarshal([]byte(run.Report), &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Tiers) != 4 {
		t.Fatalf("tier: %d", len(rep.Tiers))
	}
	if rep.Tiers[0].Passed != 0 || rep.Tiers[1].Passed != len(DefaultSuite) {
		t.Fatalf("hasil tier 0=%d tier 1=%d: %+v", rep.Tiers[0].Passed, rep.Tiers[1].Passed, rep.Tiers[1].Results)
	}
	if rep.Tiers[1].CostIDR == 0 {
		t.Fatal("biaya evaluasi harus tercatat")
	}
	if !strings.Contains(run.Proposal, "Tier 1 lulus 100%") || !strings.Contains(run.Proposal, "Tier 0 hanya lulus 0%") {
		t.Fatalf("usulan: %s", run.Proposal)
	}
	if !strings.Contains(notified, "Tier 1: 8/8") {
		t.Fatalf("laporan: %s", notified)
	}
	// Eskalasi dimatikan: tier 0 tetap tier 0.
	tasks, _ := st.ListTasks(100)
	for _, tk := range tasks {
		if strings.HasPrefix(tk.SessionID, "eval:") && tk.Tier > 3 {
			t.Fatalf("tier tak terduga: %+v", tk)
		}
	}
	// Keputusan pemilik.
	ok, err := st.DecideEvalProposal(run.ID, "accepted", "owner")
	if err != nil || !ok {
		t.Fatalf("decide: %v %v", ok, err)
	}
	if ok, _ := st.DecideEvalProposal(run.ID, "rejected", "owner"); ok {
		t.Fatal("usulan yang sudah diputuskan tidak boleh diputuskan ulang")
	}
}

func TestNoProposalWhenAllGood(t *testing.T) {
	rep := &Report{Tiers: []TierResult{{Tier: 2, PassRate: 1}, {Tier: 3, PassRate: 0.95}}}
	if p := Propose(rep); p != "" {
		t.Fatalf("tidak seharusnya ada usulan: %s", p)
	}
}

func TestCheck(t *testing.T) {
	c := Case{ExpectAny: []string{"Jakarta"}, ExpectTool: "time_now"}
	if ok, _ := Check(c, "ibu kota: jakarta", []string{"time_now"}); !ok {
		t.Fatal("seharusnya lulus")
	}
	if ok, why := Check(c, "jakarta", nil); ok || !strings.Contains(why, "time_now") {
		t.Fatal("tanpa tool harus gagal")
	}
	if ok, _ := Check(c, "bandung", []string{"time_now"}); ok {
		t.Fatal("jawaban salah harus gagal")
	}
}

func TestBusyAndSchedule(t *testing.T) {
	r, _ := testRunner(t, map[int]bool{})
	r.mu.Lock()
	if _, err := r.RunSync(context.Background()); err != ErrBusy {
		t.Fatalf("seharusnya sibuk: %v", err)
	}
	if _, err := r.Start(context.Background()); err != ErrBusy {
		t.Fatalf("seharusnya sibuk: %v", err)
	}
	r.mu.Unlock()
	if err := r.StartSchedule(context.Background(), "bukan cron"); err == nil {
		t.Fatal("cron tidak valid harus error")
	}
}
