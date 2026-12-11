package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// speaker menebak agent yang sedang dipanggil dari pesan persona.
func speaker(req gateway.Request) string {
	for _, m := range req.Messages {
		if m.Role == gateway.RoleSystem && strings.Contains(m.Content, "kamu adalah agent bernama ") {
			rest := m.Content[strings.Index(m.Content, "bernama ")+len("bernama "):]
			return strings.FieldsFunc(rest, func(r rune) bool { return r == ',' || r == '.' })[0]
		}
	}
	return "IDNBot"
}

func TestHandoffFlow(t *testing.T) {
	loop, st, p := funcLoop(t, func(req gateway.Request) gateway.Completion {
		last := lastMsg(req)
		switch speaker(req) {
		case "IDNBot":
			if last.Role == gateway.RoleTool {
				return gateway.Completion{Reply: "Penulis akan membantu menulis pengumuman rapat."}
			}
			return call("h1", HandoffTool, `{"agent":"penulis","reason":"permintaan menulis"}`)
		case "Penulis":
			if hasTool(req, HandoffTool) && last.Role != gateway.RoleTool && strings.Contains(last.Content, "[IDNBot]") {
				return gateway.Completion{Reply: "Pengumuman: rapat Senin pukul 09.00."}
			}
			return gateway.Completion{Reply: "jawaban penulis"}
		}
		return gateway.Completion{Reply: "?"}
	})
	st.EnsureSession("sess_a", "dashboard")
	st.AddMessage("m1", "sess_a", "user", "tolong buatkan pengumuman rapat")
	st.CreateTask("t1", "sess_a", "tolong buatkan pengumuman rapat", 1)
	reply, err := loop.Run(context.Background(), "t1")
	if err != nil || !strings.Contains(reply, "Penulis akan membantu") {
		t.Fatalf("reply=%q err=%v", reply, err)
	}
	// Sebelum tugas asal selesai disimpan, agent percakapan belum berganti.
	st.AddAgentMessage("m2", "sess_a", "idnbot", reply)
	next, agentID, err := loop.RunHandoff(context.Background(), "t1")
	if err != nil || next == "" || agentID != "penulis" {
		t.Fatalf("handoff: next=%q agent=%q err=%v", next, agentID, err)
	}
	nt, _ := st.GetTask(next)
	if nt.State != store.StateCompleted || nt.Result != "Pengumuman: rapat Senin pukul 09.00." {
		t.Fatalf("tugas lanjutan: %+v", nt)
	}
	if nt.Prompt != "tolong buatkan pengumuman rapat" || st.TaskAgent(next) != "penulis" || st.HandoffFrom(next) != "t1" {
		t.Fatalf("tugas lanjutan salah: prompt=%q agent=%q from=%q", nt.Prompt, st.TaskAgent(next), st.HandoffFrom(next))
	}
	if got := st.GetSessionInfo("sess_a").AgentID; got != "penulis" {
		t.Fatalf("agent percakapan harus pindah ke penulis, dapat %q", got)
	}
	// Penerima melihat pesan pemilik lalu pengantar dari IDNBot.
	last := p.reqs[len(p.reqs)-1]
	if c := lastMsg(last).Content; !strings.HasPrefix(c, "tolong buatkan pengumuman rapat") || !strings.HasSuffix(c, "[IDNBot] Penulis akan membantu menulis pengumuman rapat.") {
		t.Fatalf("penerima tidak melihat pengantar: %+v", last.Messages)
	}
	// Dijalankan lagi: tidak ada serah-terima kedua.
	if n, _, _ := loop.RunHandoff(context.Background(), "t1"); n != "" {
		t.Fatalf("serah-terima tidak boleh dijalankan dua kali: %s", n)
	}
}

func TestHandoffRules(t *testing.T) {
	loop, st, _ := funcLoop(t, func(gateway.Request) gateway.Completion { return gateway.Completion{Reply: "ok"} })
	tool, _ := loop.toolReg.Get(HandoffTool)
	try := func(taskID, who string) error {
		_, err := tool.Execute(withTask(context.Background(), taskID), map[string]any{"agent": who})
		return err
	}
	st.CreateTask("chat", "sess_a", "x", 1)
	st.CreateTask("sched", "scheduler", "x", 1)
	st.CreateTask("misi", "mission:m1", "x", 1)
	st.ConfigureSession(store.SessionInfo{ID: "grp_1", Kind: "group", AgentID: "peneliti", Members: []string{"peneliti", "analis"}}, "dashboard")
	st.CreateTask("grup", "grp_1", "x", 1)
	st.CreateTask("tamu", "tg:999", "x", 1)
	st.SetTaskUser("tamu", "999")
	cases := []struct{ task, who, want string }{
		{"sched", "penulis", "obrolan langsung"},
		{"misi", "penulis", "obrolan langsung"},
		{"grup", "penulis", "di grup"},
		{"tamu", "penulis", "tamu"},
		{"chat", "idnbot", "diri sendiri"},
		{"chat", "tidak-ada", "tidak ditemukan"},
	}
	for _, c := range cases {
		if err := try(c.task, c.who); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%s→%s: err=%v, ingin %q", c.task, c.who, err, c.want)
		}
	}
	if err := try("chat", "penulis"); err != nil {
		t.Fatal(err)
	}
	if err := try("chat", "analis"); err == nil || !strings.Contains(err.Error(), "sudah diserahkan") {
		t.Fatalf("serah-terima kedua dalam satu tugas: %v", err)
	}
	next, _ := st.HandoffOf("chat")
	if err := try(next, "analis"); err == nil || !strings.Contains(err.Error(), "sudah diserahkan sekali") {
		t.Fatalf("penerima tidak boleh menyerahkan lagi untuk pesan yang sama: %v", err)
	}
	// Tugas asal gagal → serah-terima dibatalkan, agent percakapan tetap.
	st.FinishTask("chat", store.StateFailed, "", "galat")
	if n, _ := loop.TakeHandoff("chat"); n != "" {
		t.Fatalf("serah-terima harus batal: %s", n)
	}
	if nt, _ := st.GetTask(next); nt.State != store.StateCancelled {
		t.Fatalf("tugas lanjutan: %s", nt.State)
	}
	if got := st.GetSessionInfo("sess_a").AgentID; got != store.DefaultAgentID {
		t.Fatalf("agent percakapan tidak boleh berubah: %s", got)
	}
}

// Pemimpin grup hanya boleh membagi kerja ke anggota grup.
func TestDelegateGroupLeadMembersOnly(t *testing.T) {
	loop, st, _ := funcLoop(t, func(gateway.Request) gateway.Completion { return gateway.Completion{Reply: "ok"} })
	st.ConfigureSession(store.SessionInfo{ID: "grp_1", Kind: "group", AgentID: "analis", Members: []string{"analis", "peneliti"}, Lead: "analis"}, "dashboard")
	st.CreateTask("t1", "grp_1", "x", 1)
	st.SetTaskAgent("t1", "analis")
	tool, _ := loop.toolReg.Get(DelegateTool)
	ctx := withTask(context.Background(), "t1")
	if _, err := tool.Execute(ctx, map[string]any{"tasks": []any{map[string]any{"agent": "penulis", "task": "tulis"}}}); err == nil || !strings.Contains(err.Error(), "bukan anggota") {
		t.Fatalf("non-anggota: %v", err)
	}
	if _, err := tool.Execute(ctx, map[string]any{"tasks": []any{map[string]any{"agent": "peneliti", "task": "cari"}}}); err != nil {
		t.Fatalf("anggota: %v", err)
	}
}

func TestPersonaGroupLead(t *testing.T) {
	loop, st, _ := funcLoop(t, nil)
	sess := store.SessionInfo{ID: "g", Kind: "group", Members: []string{"analis", "peneliti", "penulis"}, Title: "Tim", Lead: "analis"}
	names := loop.agentNames()
	an, _ := st.GetAgent("analis")
	pe, _ := st.GetAgent("peneliti")
	if p := loop.personaMessage(an, sess, names); !strings.Contains(p, "PEMIMPIN") || !strings.Contains(p, "peneliti, penulis") {
		t.Fatalf("persona pemimpin: %s", p)
	}
	if p := loop.personaMessage(pe, sess, names); !strings.Contains(p, "Pemimpin grup ini: Analis.") || strings.Contains(p, "PEMIMPIN") {
		t.Fatalf("persona anggota: %s", p)
	}
}
