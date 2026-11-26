package agent

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

func claudeToolUse(id, name, sig string) string {
	return `{"id":"msg","type":"message","role":"assistant","model":"claude-sonnet-5-5",
	 "content":[{"type":"thinking","thinking":"","signature":"` + sig + `"},
	            {"type":"tool_use","id":"` + id + `","name":"` + name + `","input":{}}],
	 "stop_reason":"tool_use","stop_sequence":null,
	 "usage":{"input_tokens":10,"output_tokens":5,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}`
}

const claudeDone = `{"id":"msg","type":"message","role":"assistant","model":"claude-sonnet-5-5",
 "content":[{"type":"text","text":"selesai"}],"stop_reason":"end_turn","stop_sequence":null,
 "usage":{"input_tokens":10,"output_tokens":5,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}`

// Blok thinking bertanda tangan dari Claude harus diputar ulang utuh pada
// langkah berikutnya — juga setelah task berhenti menunggu approval dan
// konteksnya dipersist ke database lalu di-Resume.
func TestClaudeThinkingSurvivesApprovalResume(t *testing.T) {
	var mu sync.Mutex
	responses := []string{claudeToolUse("toolu_r", "risky", "SIG-LANGKAH-1"), claudeDone}
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		resp := responses[0]
		responses = responses[1:]
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(resp))
	}))
	defer srv.Close()

	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	reg := gateway.NewRegistry()
	reg.Register(gateway.NewAnthropicClient("sk-ant-uji", option.WithBaseURL(srv.URL), option.WithMaxRetries(0)))
	routes := gateway.BuildRoutes(gateway.RouteOptions{LocalModel: false, Providers: []string{"anthropic"}})
	gw := gateway.NewGateway(reg, routes, gateway.ClaudeRates(16500), st, slog.Default())
	toolReg := tools.NewRegistry()
	tools.RegisterBuiltins(toolReg)
	toolReg.Register(riskyTool{})
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	loop := NewLoop(st, gw, ex, toolReg, memory.New(st), 100000, 500, 1500, slog.Default())

	st.CreateTask("t1", "s1", "tolong analisis dan jalankan tindakan berisiko", 1) // tier 2 → Sonnet
	if _, err := loop.Run(context.Background(), "t1"); err != ErrWaitingApproval {
		t.Fatalf("seharusnya menunggu approval: %v", err)
	}
	if !strings.Contains(bodies[0], `"claude-sonnet-5-5"`) {
		t.Fatalf("tier 2 seharusnya Sonnet 5.5: %s", bodies[0][:200])
	}
	task, _ := st.GetTask("t1")
	if !strings.Contains(task.Context, "SIG-LANGKAH-1") {
		t.Fatal("blok thinking tidak ikut dipersist ke konteks task")
	}
	appr, _ := st.PendingApprovalForTask("t1")
	st.DecideApproval(appr.ID, "approved", "owner")
	reply, err := loop.Resume(context.Background(), "t1")
	if err != nil || reply != "selesai" {
		t.Fatalf("resume: %q %v", reply, err)
	}
	second := bodies[1]
	if !strings.Contains(second, "SIG-LANGKAH-1") || !strings.Contains(second, `"tool_use_id":"toolu_r"`) || !strings.Contains(second, "risky selesai") {
		t.Fatalf("langkah setelah resume tidak memutar ulang thinking + hasil tool: %s", second)
	}
	// Tarif Claude dari kurs tersedia (tanpa ErrNoRate) dan biaya tercatat.
	cost, _ := st.SumCostForTask("t1")
	t.Logf("biaya task: Rp%d", cost)
}
