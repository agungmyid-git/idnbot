package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/store"
)

func TestAskAgent(t *testing.T) {
	loop, st, p := scriptedLoop(t,
		call("c1", AskAgentTool, `{"agent":"@Peneliti","question":"Apa ibu kota Kanada?"}`), // induk bertanya
		call("c2", AskAgentTool, `{"agent":"idnbot","question":"balik tanya"}`),            // agent ditanya mencoba bertanya balik
		call("c3", "risky", `{}`),                                                         // lalu mencoba tool berisiko
		gateway.Completion{Reply: "Ottawa"},                                               // jawaban agent ditanya
		gateway.Completion{Reply: "Ibu kotanya Ottawa."},                                  // jawaban akhir induk
	)
	loop.noSummary = true
	if err := RegisterAskAgent(loop.toolReg, loop); err != nil {
		t.Fatal(err)
	}
	st.SaveAgent(store.Agent{ID: "peneliti", Name: "Peneliti", Emoji: "🔎", Role: "riset fakta", MemoryMode: store.MemoryShared, Enabled: true})
	st.CreateTask("t1", "s1", "ibu kota Kanada apa?", 1)
	reply, err := loop.Run(context.Background(), "t1")
	if err != nil || reply != "Ibu kotanya Ottawa." {
		t.Fatalf("reply=%q err=%v", reply, err)
	}
	// Agent ditanya tidak ditawari ask_agent maupun tool berisiko.
	for _, td := range p.reqs[1].Tools {
		if td.Name == AskAgentTool || td.Name == "risky" {
			t.Fatalf("tool %s tidak boleh ditawarkan ke agent yang ditanya", td.Name)
		}
	}
	if !strings.Contains(p.reqs[1].Messages[len(p.reqs[1].Messages)-1].Content, "Apa ibu kota Kanada?") {
		t.Fatalf("pertanyaan tidak sampai: %+v", p.reqs[1].Messages)
	}
	last := p.reqs[4].Messages[len(p.reqs[4].Messages)-1]
	if last.Role != gateway.RoleTool || !strings.Contains(last.Content, "Jawaban 🔎 Peneliti:\nOttawa") {
		t.Fatalf("hasil ask_agent: %+v", last)
	}
	// Tugas agent ditanya tercatat atas nama Peneliti; tidak ada persetujuan.
	var sub string
	st.DB.QueryRow(`SELECT id FROM tasks WHERE session_id = 'ask:t1'`).Scan(&sub)
	if sub == "" || st.TaskAgent(sub) != "peneliti" {
		t.Fatalf("tugas delegasi: %q", sub)
	}
	var n int
	st.DB.QueryRow(`SELECT COUNT(*) FROM approvals`).Scan(&n)
	if n != 0 {
		t.Fatalf("delegasi tidak boleh memicu persetujuan: %d", n)
	}
}

func TestAskAgentLimits(t *testing.T) {
	loop, st, _ := scriptedLoop(t)
	RegisterAskAgent(loop.toolReg, loop)
	tool, _ := loop.toolReg.Get(AskAgentTool)
	ctx := withTask(context.Background(), "t1")
	st.CreateTask("t1", "s1", "x", 1)
	if _, err := tool.Execute(ctx, map[string]any{"agent": "idnbot", "question": "q"}); err == nil || !strings.Contains(err.Error(), "diri sendiri") {
		t.Fatalf("bertanya ke diri sendiri: %v", err)
	}
	if _, err := tool.Execute(ctx, map[string]any{"agent": "tidak-ada", "question": "q"}); err == nil || !strings.Contains(err.Error(), "tidak ditemukan") {
		t.Fatalf("agent tak dikenal: %v", err)
	}
	if _, err := tool.Execute(context.Background(), map[string]any{"agent": "x", "question": "q"}); err == nil {
		t.Fatal("tanpa tugas induk seharusnya ditolak")
	}
}
