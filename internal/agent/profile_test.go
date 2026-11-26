package agent

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/store"
)

func systemText(req gateway.Request) string {
	var b strings.Builder
	for _, m := range req.Messages {
		if m.Role == gateway.RoleSystem {
			b.WriteString(m.Content + "\n")
		}
	}
	return b.String()
}

func toolNames(req gateway.Request) []string {
	var out []string
	for _, t := range req.Tools {
		out = append(out, t.Name)
	}
	return out
}

// Agent dengan persona, tool terbatas, dan memori pribadi.
func TestAgentProfileApplied(t *testing.T) {
	loop, st, p := scriptedLoop(t,
		call("c1", "memory_save", `{"kind":"fact","content":"draf artikel tentang kopi"}`),
		gateway.Completion{Reply: "siap"},
	)
	st.SaveAgent(store.Agent{ID: "penulis", Name: "Penulis", Role: "penulis konten", Instructions: "Gaya santai.",
		Tools: []string{"memory_save", "memory_search"}, MemoryMode: store.MemoryPrivate, Enabled: true})
	st.CreateMemory("m-owner", "fact", "Pemilik suka kopi", 0)
	st.CreateTask("t1", "s1", "tulis tentang kopi", 1)
	st.SetTaskAgent("t1", "penulis")
	if _, err := loop.Run(context.Background(), "t1"); err != nil {
		t.Fatal(err)
	}
	sys := systemText(p.reqs[0])
	if !strings.Contains(sys, "agent bernama Penulis") || !strings.Contains(sys, "Gaya santai.") || !strings.Contains(sys, "Pemilik suka kopi") {
		t.Fatalf("persona/memori utama tidak masuk: %q", sys)
	}
	if got := toolNames(p.reqs[0]); !slices.Equal(got, []string{"memory_save", "memory_search"}) && !slices.Equal(got, []string{"memory_search", "memory_save"}) {
		t.Fatalf("tool agent: %v", got)
	}
	mems, _ := st.ListMemories(10)
	var saved *store.Memory
	for i := range mems {
		if strings.Contains(mems[i].Content, "draf artikel") {
			saved = &mems[i]
		}
	}
	if saved == nil || saved.UserID != "agent:penulis" {
		t.Fatalf("memori pribadi agent: %+v", saved)
	}
}

// Memori mati: tanpa konteks memori dan tanpa tool memori.
func TestAgentMemoryOff(t *testing.T) {
	loop, st, p := scriptedLoop(t, gateway.Completion{Reply: "ok"})
	st.SaveAgent(store.Agent{ID: "kalkulator", Name: "Kalkulator", MemoryMode: store.MemoryOff, Enabled: true})
	st.CreateMemory("m1", "fact", "rahasia kopi", 0)
	st.CreateTask("t1", "s1", "kopi", 1)
	st.SetTaskAgent("t1", "kalkulator")
	loop.Run(context.Background(), "t1")
	if strings.Contains(systemText(p.reqs[0]), "rahasia kopi") {
		t.Fatal("memori tidak boleh dipakai")
	}
	for _, n := range toolNames(p.reqs[0]) {
		if strings.HasPrefix(n, "memory_") {
			t.Fatalf("tool memori harus mati: %v", toolNames(p.reqs[0]))
		}
	}
}

// Model dipatok + plafon agent.
func TestAgentPinnedModelAndCap(t *testing.T) {
	loop, st, p := scriptedLoop(t, gateway.Completion{Reply: "ok"})
	st.SaveAgent(store.Agent{ID: "kuat", Name: "Kuat", Model: "scripted/scripted", MemoryMode: store.MemoryShared, Enabled: true})
	st.CreateTask("t1", "s1", "halo", 1)
	st.SetTaskAgent("t1", "kuat")
	if _, err := loop.Run(context.Background(), "t1"); err != nil {
		t.Fatal(err)
	}
	if p.reqs[0].Model != "scripted" || len(p.reqs) != 1 {
		t.Fatalf("model dipatok: %q", p.reqs[0].Model)
	}
	st.SaveAgent(store.Agent{ID: "hemat", Name: "Hemat", MonthlyCapIDR: 1, MemoryMode: store.MemoryShared, Enabled: true})
	st.CreateTask("t2", "s1", "halo", 1)
	st.SetTaskAgent("t2", "hemat")
	st.AddCostRecord("c1", "t2", "scripted", 1, "scripted", 1, 1, 5)
	if _, err := loop.Run(context.Background(), "t2"); err == nil || !strings.Contains(err.Error(), "plafon bulanan agent") {
		t.Fatalf("plafon agent harus berlaku: %v", err)
	}
}

// Grup: balasan agent lain di ronde yang sama terlihat sebagai [Nama].
func TestGroupHistory(t *testing.T) {
	names := map[string]store.Agent{"penulis": {ID: "penulis", Name: "Penulis"}, "editor": {ID: "editor", Name: "Editor"}}
	hist := []store.Message{
		{Role: "user", Content: "halo"}, {Role: "assistant", Content: "hai", AgentID: "penulis"},
		{Role: "user", Content: "buat judul"}, {Role: "assistant", Content: "Judul A", AgentID: "penulis"},
	}
	got := historyMessages(hist, "buat judul", "editor", names)
	last := got[len(got)-1]
	if last.Role != gateway.RoleUser || !strings.Contains(last.Content, "buat judul") || !strings.Contains(last.Content, "[Penulis] Judul A") {
		t.Fatalf("riwayat grup: %+v", got)
	}
	for i := 1; i < len(got); i++ {
		if got[i].Role == got[i-1].Role {
			t.Fatalf("peran berurutan harus digabung: %+v", got)
		}
	}
	own := historyMessages(hist, "buat judul", "penulis", names)
	if own[len(own)-1].Role != gateway.RoleAssistant {
		t.Fatalf("balasan sendiri = assistant: %+v", own)
	}
}

type stubVault struct{}

func (stubVault) Context(prompt string, n, budget int) string {
	return "Catatan Obsidian: [[Proyek X]] tenggat Desember"
}

func TestVaultContextInjected(t *testing.T) {
	loop, st, p := scriptedLoop(t, gateway.Completion{Reply: "ok"}, gateway.Completion{Reply: "ok"})
	loop.SetVault(stubVault{})
	st.CreateTask("t1", "s1", "kapan tenggat proyek x?", 1)
	loop.Run(context.Background(), "t1")
	if !strings.Contains(systemText(p.reqs[0]), "[[Proyek X]]") {
		t.Fatal("konteks vault harus masuk")
	}
	st.SaveAgent(store.Agent{ID: "netral", Name: "Netral", MemoryMode: store.MemoryOff, Enabled: true})
	st.CreateTask("t2", "s2", "kapan tenggat proyek x?", 1)
	st.SetTaskAgent("t2", "netral")
	loop.Run(context.Background(), "t2")
	if strings.Contains(systemText(p.reqs[1]), "[[Proyek X]]") {
		t.Fatal("agent tanpa memori tidak boleh membaca vault")
	}
}
