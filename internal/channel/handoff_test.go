package channel

import (
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// handoffProvider: agent utama menyerahkan ke Penulis; Penulis menjawab.
type handoffProvider struct{}

func (handoffProvider) Name() string { return "ho" }
func (handoffProvider) Complete(ctx context.Context, req gateway.Request) (gateway.Completion, error) {
	u := gateway.Usage{Provider: "ho", Model: "ho", InputTokens: 1, OutputTokens: 1}
	penulis := false
	for _, m := range req.Messages {
		if m.Role == gateway.RoleSystem && strings.Contains(m.Content, "agent bernama Penulis") {
			penulis = true
		}
	}
	last := req.Messages[len(req.Messages)-1]
	switch {
	case penulis:
		return gateway.Completion{Reply: "draf dari penulis", Usage: u}, nil
	case last.Role == gateway.RoleTool:
		return gateway.Completion{Reply: "Penulis yang akan membantu.", Usage: u}, nil
	default:
		return gateway.Completion{ToolCalls: []gateway.ToolCall{{ID: "h", Name: agent.HandoffTool, Arguments: `{"agent":"penulis"}`}}, Usage: u}, nil
	}
}

// Serah-terima di Telegram: jawaban pengantar lalu jawaban penerima
// terkirim, dan pesan berikutnya langsung ke penerima.
func TestRouterHandoff(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	reg := gateway.NewRegistry()
	reg.Register(handoffProvider{})
	routes := map[int]gateway.TierRoute{}
	for i := 0; i <= 3; i++ {
		routes[i] = gateway.TierRoute{Provider: "ho", Model: "ho"}
	}
	gw := gateway.NewGateway(reg, routes, gateway.RateTable{"ho": {}}, st, slog.Default())
	toolReg := tools.NewRegistry()
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	mem := memory.New(st)
	loop := agent.NewLoop(st, gw, ex, toolReg, mem, 100000, 500, 1500, slog.Default())
	agent.RegisterHandoff(toolReg, loop)
	st.SaveAgent(store.Agent{ID: "penulis", Name: "Penulis", Emoji: "✍️", MemoryMode: store.MemoryShared, Enabled: true})
	r := NewRouter(st, loop, mem, nil, slog.Default())
	fake := &fakeChannel{selfID: "628000000001"}
	owner := Message{Channel: "fake", From: "628000000001", IsSelf: true, Text: "buatkan pengumuman"}

	r.Handle(context.Background(), fake, owner)
	waitFor(t, func() bool { return len(fake.Sent()) == 2 })
	sent := fake.Sent()
	if sent[0].text != "Penulis yang akan membantu." || sent[1].text != "✍️ Penulis:\ndraf dari penulis" {
		t.Fatalf("balasan: %q / %q", sent[0].text, sent[1].text)
	}
	if got := st.GetSessionInfo("fake:628000000001").AgentID; got != "penulis" {
		t.Fatalf("agent percakapan: %q", got)
	}
	owner.Text = "ganti jadi hari Selasa"
	r.Handle(context.Background(), fake, owner)
	waitFor(t, func() bool { return len(fake.Sent()) == 3 })
	if s := fake.Sent()[2].text; s != "✍️ Penulis:\ndraf dari penulis" {
		t.Fatalf("pesan berikutnya harus ke penulis: %q", s)
	}
	owner.Text = "/utama"
	r.Handle(context.Background(), fake, owner)
	waitFor(t, func() bool { return len(fake.Sent()) == 4 })
	if got := st.GetSessionInfo("fake:628000000001").AgentID; got != store.DefaultAgentID {
		t.Fatalf("/utama harus kembali ke agent utama: %q", got)
	}
}
