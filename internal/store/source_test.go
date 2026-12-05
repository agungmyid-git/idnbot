package store

import (
	"testing"
	"time"
)

// TestSourceGoMatchesSQL memastikan asal yang dihitung SQL (pengelompokan
// "Sumber" di Pemakaian) sama dengan fungsi Go (tabel & detail).
func TestSourceGoMatchesSQL(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	tasks := map[string]string{ // id -> session
		"t_tg": "tg:123", "t_eval": "eval:run1", "t_sch": "scheduler", "t_mis": "mission:mis_a",
		"t_hook": "hook:h1", "t_ask": "ask:t_tg", "t_chat": "sess_abc", "t_guest": "tg:999", "t_bench": "bench:x",
	}
	for id, sess := range tasks {
		if err := st.CreateTask(id, sess, "perintah "+id, 1); err != nil {
			t.Fatal(err)
		}
	}
	st.SetTaskUser("t_guest", "tg:999")
	want := map[string]string{
		"t_tg": SourceTelegram, "t_eval": SourceEval, "t_sch": SourceSchedule, "t_mis": SourceMission,
		"t_hook": SourceWebhook, "t_ask": SourceAsk, "t_chat": SourceChat, "t_guest": SourceGuest, "t_bench": SourceBench,
		"summary:tg:1": SourceSummary, "learn:t_tg": SourceLearn, "evolve:x": SourceEvolve,
		"agent-draft": SourceDraft, "memory-tidy": SourceTidy, "mis_b": SourceMission, "aneh": SourceOther,
	}
	i := 0
	for key := range want {
		i++
		if err := st.AddCostRecord("c"+string(rune('a'+i)), key, "p", 1, "m", 10, 5, 2); err != nil {
			t.Fatal(err)
		}
	}
	recs, err := st.ListCostDetails(100, "")
	if err != nil || len(recs) != len(want) {
		t.Fatalf("recs=%d err=%v", len(recs), err)
	}
	for _, r := range recs {
		if r.Source != want[r.TaskID] {
			t.Errorf("SQL %s: %s, mau %s", r.TaskID, r.Source, want[r.TaskID])
		}
		task, _ := st.GetTask(r.TaskID)
		if task != nil && task.ID == "" {
			task = nil
		}
		if got := CostSource(r.TaskID, task, st.TaskUser(r.TaskID)); got != want[r.TaskID] {
			t.Errorf("Go %s: %s, mau %s", r.TaskID, got, want[r.TaskID])
		}
	}
	tds, err := st.ListTaskDetails(50)
	if err != nil || len(tds) != len(tasks) {
		t.Fatalf("tasks=%d err=%v", len(tds), err)
	}
	for _, d := range tds {
		if d.Source != want[d.ID] || d.Calls != 1 || d.CostIDR != 2 || d.Tokens != 15 {
			t.Errorf("task %s: %+v", d.ID, d)
		}
	}
	rep, err := st.Usage(time.Now().AddDate(0, 0, -1), time.Now().AddDate(0, 0, 1), "source")
	if err != nil || rep.Group != "source" || len(rep.Rows) == 0 {
		t.Fatalf("usage source: %+v %v", rep, err)
	}
	if one, _ := st.ListCostDetails(10, "t_tg"); len(one) != 1 || one[0].Prompt != "perintah t_tg" {
		t.Errorf("filter task: %+v", one)
	}
}
