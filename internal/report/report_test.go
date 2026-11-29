package report

import (
	"strings"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/store"
)

func TestBuild(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	st.CreateTask("t1", "s1", "x", 1)
	st.FinishTask("t1", store.StateCompleted, "ok", "")
	st.CreateTask("t2", "scheduler", "y", 1)
	st.FinishTask("t2", store.StateCompleted, "ok", "")
	st.DB.Exec(`INSERT INTO cost_records (id, task_id, provider, tier, model, input_tokens, output_tokens, cost_idr) VALUES ('c1','t1','or',1,'model-a',1000,500,1250)`)
	st.AddAuditEntry("webhook", "webhook:call", "wh_1", "x", "")
	loc := time.UTC
	end := time.Now().In(loc).AddDate(0, 0, 1)
	out := Build(st, time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, loc), loc)
	for _, want := range []string{"Laporan mingguan", "Rp1.250", "model-a", "Tugas selesai: 2", "Jadwal berjalan: 1×", "Panggilan webhook: 1"} {
		if !strings.Contains(out, want) {
			t.Errorf("laporan tidak memuat %q:\n%s", want, out)
		}
	}
	if thousands(1234567) != "1.234.567" || thousands(-1500) != "-1.500" {
		t.Error("format ribuan")
	}
}
