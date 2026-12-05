package channel

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// stepTool adalah tool berisiko tiruan (selalu butuh persetujuan).
type stepTool struct{ name string }

func (s stepTool) Name() string           { return s.name }
func (s stepTool) Description() string    { return "tool berisiko " + s.name }
func (s stepTool) Risk() policy.Risk      { return policy.RiskHigh }
func (s stepTool) Timeout() time.Duration { return 5 * time.Second }
func (s stepTool) MaxOutputBytes() int    { return 1024 }
func (s stepTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	return s.name + " beres", nil
}

// chainProvider memanggil langkah1, lalu langkah2, lalu menjawab — seperti
// web_search diikuti web_fetch.
type chainProvider struct{}

func (chainProvider) Name() string { return "chain" }
func (chainProvider) Complete(ctx context.Context, req gateway.Request) (gateway.Completion, error) {
	p := req.Prompt
	if p == "" {
		p = gateway.Flatten(req.Messages)
	}
	u := gateway.Usage{Provider: "chain", Model: "chain", InputTokens: 1, OutputTokens: 1}
	switch {
	case strings.Contains(p, "langkah2 beres"):
		return gateway.Completion{Reply: "harga sudah dicek", Usage: u}, nil
	case strings.Contains(p, "langkah1 beres"):
		return gateway.Completion{ToolCalls: []gateway.ToolCall{{ID: "c2", Name: "langkah2", Arguments: "{}"}}, Usage: u}, nil
	default:
		return gateway.Completion{ToolCalls: []gateway.ToolCall{{ID: "c1", Name: "langkah1", Arguments: "{}"}}, Usage: u}, nil
	}
}

// Persetujuan kedua dalam satu tugas harus ditanyakan lagi di kanal yang
// sama, bukan hanya muncul di dashboard.
func TestRouterSecondApprovalAskedInChannel(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	reg := gateway.NewRegistry()
	reg.Register(chainProvider{})
	routes := map[int]gateway.TierRoute{}
	for i := 0; i <= 3; i++ {
		routes[i] = gateway.TierRoute{Provider: "chain", Model: "chain"}
	}
	gw := gateway.NewGateway(reg, routes, gateway.RateTable{"chain": {InputPer1M: 1, OutputPer1M: 1}}, st, slog.Default())
	toolReg := tools.NewRegistry()
	toolReg.Register(stepTool{"langkah1"})
	toolReg.Register(stepTool{"langkah2"})
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	mem := memory.New(st)
	loop := agent.NewLoop(st, gw, ex, toolReg, mem, 100000, 500, 1500, slog.Default())
	r := NewRouter(st, loop, mem, nil, slog.Default())
	fake := &fakeChannel{selfID: "628000000001"}
	owner := Message{Channel: "fake", From: "628000000001", IsSelf: true}

	owner.Text = "cek harga emas"
	r.Handle(context.Background(), fake, owner)
	waitFor(t, func() bool { return len(fake.Sent()) == 1 })
	if s := fake.Sent()[0].text; !strings.Contains(s, "tool:langkah1") {
		t.Fatalf("persetujuan pertama: %q", s)
	}

	owner.Text = "setuju"
	r.Handle(context.Background(), fake, owner)
	waitFor(t, func() bool {
		for _, m := range fake.Sent() {
			if strings.Contains(m.text, "tool:langkah2") {
				return true
			}
		}
		return false
	})

	owner.Text = "setuju"
	r.Handle(context.Background(), fake, owner)
	waitFor(t, func() bool {
		sent := fake.Sent()
		return strings.Contains(sent[len(sent)-1].text, "harga sudah dicek")
	})
	for _, m := range fake.Sent() {
		if strings.Contains(m.text, "Task "+store.StateWaitingApproval) {
			t.Fatalf("tidak boleh mengirim status mentah: %q", m.text)
		}
	}
}
