package store

import (
	"testing"
	"time"
)

func TestAgentDetail(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	exec := func(q string, a ...any) {
		if _, err := st.DB.Exec(q, a...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO tasks (id, session_id, prompt, state, agent_id) VALUES ('t1','s1','tulis caption','completed','penulis')`)
	exec(`INSERT INTO tasks (id, session_id, prompt, state, agent_id) VALUES ('t2','s1','tulis artikel','running','penulis')`)
	exec(`INSERT INTO tasks (id, session_id, prompt, state, agent_id) VALUES ('t3','s2','cari data','waiting_approval','peneliti')`)
	st.AddCostRecord("c1", "t1", "vikey", 1, "deepseek", 1000, 100, 25)
	st.AddCostRecord("c2", "t1", "vikey", 2, "gpt", 2000, 200, 75)
	st.CreateMemoryFor("m1", "agent:peneliti", "fact", "catatan pribadi", 0)
	acts, err := st.AgentActivities()
	if err != nil || acts["penulis"].Status != "working" || acts["peneliti"].Status != "waiting" {
		t.Fatalf("aktivitas: %+v %v", acts, err)
	}
	tasks, err := st.AgentTasks("penulis", 10)
	if err != nil || len(tasks) != 2 {
		t.Fatalf("tugas: %+v %v", tasks, err)
	}
	var t1 AgentTask
	for _, x := range tasks {
		if x.ID == "t1" {
			t1 = x
		}
	}
	if t1.CostIDR != 100 || t1.Calls != 2 || t1.InputTokens != 3000 {
		t.Fatalf("biaya tugas: %+v", t1)
	}
	now := time.Now()
	daily, models, tot, err := st.AgentUsage("penulis", now.AddDate(0, 0, -29), now)
	if err != nil || len(daily) != 30 || tot.CostIDR != 100 || len(models) != 2 || models[0].Key != "gpt" {
		t.Fatalf("pemakaian: %d %+v %+v %v", len(daily), models, tot, err)
	}
	if _, _, tot, _ := st.AgentUsage("peneliti", now.AddDate(0, 0, -29), now); tot.Requests != 0 {
		t.Fatal("biaya agent lain ikut terhitung")
	}
	mems, err := st.ListMemoriesOf("agent:peneliti", 10)
	if err != nil || len(mems) != 1 {
		t.Fatalf("memori: %+v %v", mems, err)
	}
}
