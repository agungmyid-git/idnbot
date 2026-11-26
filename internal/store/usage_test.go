package store

import (
	"errors"
	"testing"
	"time"
)

func TestUsage(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	loc := time.FixedZone("WIB", 7*3600)
	add := func(id, task, prov, model string, in, out, cost int, at time.Time) {
		if err := st.AddCostRecord(id, task, prov, 1, model, in, out, cost); err != nil {
			t.Fatal(err)
		}
		st.DB.Exec(`UPDATE cost_records SET created_at = ? WHERE id = ?`, at.UTC().Format("2006-01-02 15:04:05"), id)
	}
	st.DB.Exec(`INSERT INTO tasks (id, session_id, prompt, state, agent_id) VALUES ('t1','s1','x','completed','penulis')`)
	// 25 Nov 23:30 WIB = 25 Nov 16:30 UTC → tanggal lokal 25 Nov.
	add("c1", "t1", "vikey", "deepseek", 1000, 100, 20, time.Date(2026, 11, 25, 23, 30, 0, 0, loc))
	// 26 Nov 06:00 WIB = 25 Nov 23:00 UTC → tanggal lokal 26 Nov (bukan 25).
	add("c2", "", "vikey", "deepseek", 2000, 200, 30, time.Date(2026, 11, 26, 6, 0, 0, 0, loc))
	add("c3", "", "openrouter", "gpt", 500, 50, 40, time.Date(2026, 11, 26, 9, 0, 0, 0, loc))
	// Di luar rentang.
	add("c4", "", "vikey", "deepseek", 9999, 999, 999, time.Date(2026, 11, 20, 9, 0, 0, 0, loc))

	rep, err := st.Usage(time.Date(2026, 11, 24, 0, 0, 0, 0, loc), time.Date(2026, 11, 26, 0, 0, 0, 0, loc), "date")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Totals.Requests != 3 || rep.Totals.CostIDR != 90 || rep.Totals.InputTokens != 3500 {
		t.Fatalf("total: %+v", rep.Totals)
	}
	if len(rep.Daily) != 3 || rep.Daily[0].Requests != 0 || rep.Daily[1].CostIDR != 20 || rep.Daily[2].CostIDR != 70 {
		t.Fatalf("harian: %+v", rep.Daily)
	}
	if len(rep.Rows) != 2 || rep.Rows[0].Key != "2026-11-26" {
		t.Fatalf("baris tanggal: %+v", rep.Rows)
	}
	rep, _ = st.Usage(time.Date(2026, 11, 24, 0, 0, 0, 0, loc), time.Date(2026, 11, 26, 0, 0, 0, 0, loc), "model")
	if len(rep.Rows) != 2 || rep.Rows[0].Key != "deepseek" || rep.Rows[0].CostIDR != 50 || rep.Rows[0].Extra != "vikey" {
		t.Fatalf("per model: %+v", rep.Rows)
	}
	rep, _ = st.Usage(time.Date(2026, 11, 24, 0, 0, 0, 0, loc), time.Date(2026, 11, 26, 0, 0, 0, 0, loc), "agent")
	got := map[string]int{}
	for _, r := range rep.Rows {
		got[r.Key] = r.CostIDR
	}
	if got["penulis"] != 20 || got["idnbot"] != 70 {
		t.Fatalf("per agent: %+v", rep.Rows)
	}
}

func TestRejectsNewerSchema(t *testing.T) {
	path := t.TempDir() + "/x.db"
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	st.DB.Exec(`INSERT INTO schema_version (version) VALUES (?)`, LatestSchema+1)
	st.Close()
	if _, err := Open(path); err == nil || !errors.Is(err, ErrNewerSchema) {
		t.Fatalf("harus menolak skema lebih baru: %v", err)
	}
}
