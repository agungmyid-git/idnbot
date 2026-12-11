package store

import (
	"testing"
	"time"
)

func TestOpenAndMigrate(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	// Migrasi idempotent: store kedua juga terbuka tanpa error.
	st2, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
}

func TestSessionAndMessage(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.EnsureSession("sess_1", "dashboard"); err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureSession("sess_1", "dashboard"); err != nil {
		t.Fatal("EnsureSession kedua harus idempotent:", err)
	}
	if err := st.AddMessage("msg_1", "sess_1", "user", "halo"); err != nil {
		t.Fatal(err)
	}
	msgs, err := st.Messages("sess_1")
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 || msgs[0].Content != "halo" || msgs[0].Role != "user" {
		t.Fatalf("pesan tidak sesuai: %+v", msgs)
	}
}

func TestCostRecord(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.AddCostRecord("cost_1", "task_1", "mock-local", 0, "mock", 10, 24, 0); err != nil {
		t.Fatal(err)
	}
}

// TestCleanupExpired: kebijakan retensi final (keputusan pemilik 24 Nov 2026).
// Memori lama TIDAK dihapus; pesan >30 hari, task terminal >90 hari (+ anak),
// approval >90 hari, audit >90 hari, dan cost record >365 hari dihapus.
func TestCleanupExpired(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	old := func(days int) string {
		return time.Now().AddDate(0, 0, -days).UTC().Format("2006-01-02 15:04:05")
	}
	backdate := func(table, id string, days int) {
		t.Helper()
		if _, err := st.DB.Exec(`UPDATE `+table+` SET created_at = ? WHERE id = ?`, old(days), id); err != nil {
			t.Fatal(err)
		}
	}

	// Memori 200 hari: harus bertahan.
	if err := st.CreateMemory("mem_old", "fact", "saya suka teh", DefaultRetentionDays); err != nil {
		t.Fatal(err)
	}
	backdate("memories", "mem_old", 200)

	// Pesan: 40 hari (hapus) vs baru (tahan).
	if err := st.EnsureSession("s1", "dashboard"); err != nil {
		t.Fatal(err)
	}
	if err := st.AddMessage("msg_old", "s1", "user", "lama"); err != nil {
		t.Fatal(err)
	}
	if err := st.AddMessage("msg_new", "s1", "user", "baru"); err != nil {
		t.Fatal(err)
	}
	backdate("messages", "msg_old", 40)

	// Task terminal 100 hari + anak-anaknya: hapus semua.
	if err := st.CreateTask("t_old", "s1", "lama", 1); err != nil {
		t.Fatal(err)
	}
	if err := st.FinishTask("t_old", StateCompleted, "ok", ""); err != nil {
		t.Fatal(err)
	}
	if err := st.AddStep("t_old", 1, "model_call", "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(`INSERT INTO tool_calls (id, task_id, tool, idempotency_key) VALUES ('tc1','t_old','time_now','k1')`); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateApproval("ap_old", "t_old", "tool:risky", "risky", "{}", 0); err != nil {
		t.Fatal(err)
	}
	backdate("tasks", "t_old", 100)
	backdate("approvals", "ap_old", 100)

	// Task non-terminal 100 hari: task-nya bertahan.
	if err := st.CreateTask("t_wait", "s1", "menunggu", 1); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateTaskState("t_wait", StateWaitingApproval); err != nil {
		t.Fatal(err)
	}
	backdate("tasks", "t_wait", 100)

	// Cost record: 400 hari (hapus) vs 100 hari (tahan).
	if err := st.AddCostRecord("c_old", "t_old", "direct", 1, "m", 1, 1, 10); err != nil {
		t.Fatal(err)
	}
	if err := st.AddCostRecord("c_new", "t_old", "direct", 1, "m", 1, 1, 10); err != nil {
		t.Fatal(err)
	}
	backdate("cost_records", "c_old", 400)
	backdate("cost_records", "c_new", 100)

	// Audit: 100 hari (hapus) vs baru (tahan).
	if err := st.AddAuditEntry("agent", "task:complete", "t_old", "completed", "t_old"); err != nil {
		t.Fatal(err)
	}
	if err := st.AddAuditEntry("agent", "task:complete", "t_wait", "completed", "t_wait"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(`UPDATE audit_entries SET created_at = ? WHERE target = 't_old'`, old(100)); err != nil {
		t.Fatal(err)
	}

	rep, err := st.CleanupExpired()
	if err != nil {
		t.Fatal(err)
	}
	if rep.Messages != 1 || rep.Tasks != 1 || rep.CostRecords != 1 || rep.AuditEntries != 1 || rep.Approvals != 1 {
		t.Fatalf("laporan: %+v", rep)
	}
	// Yang bertahan.
	if _, err := st.GetMemory("mem_old"); err != nil {
		t.Fatal("memori lama seharusnya bertahan:", err)
	}
	msgs, _ := st.Messages("s1")
	if len(msgs) != 1 || msgs[0].ID != "msg_new" {
		t.Fatalf("pesan tersisa: %+v", msgs)
	}
	if _, err := st.GetTask("t_wait"); err != nil {
		t.Fatal("task non-terminal seharusnya bertahan:", err)
	}
	if _, err := st.GetTask("t_old"); err == nil {
		t.Fatal("task terminal lama seharusnya terhapus")
	}
	steps, _ := st.ListSteps("t_old")
	if len(steps) != 0 {
		t.Fatalf("langkah task lama tersisa: %d", len(steps))
	}
	total, _ := st.SumCostForTask("t_old")
	if total != 10 {
		t.Fatalf("cost record 100 hari seharusnya bertahan, total=%d", total)
	}
}

func TestListSessionSummaries(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	st.EnsureSession("kosong", "dashboard")
	st.EnsureSession("web", "dashboard")
	st.AddMessage("m1", "web", "user", "Tolong ringkas\nberita hari ini")
	st.AddMessage("m2", "web", "assistant", "Ini ringkasannya")
	st.EnsureSession("tg:42", "telegram")
	st.AddMessage("m3", "tg:42", "user", "halo")
	list, err := st.ListSessionSummaries(10)
	if err != nil || len(list) != 2 {
		t.Fatalf("%+v %v", list, err)
	}
	var web SessionSummary
	for _, x := range list {
		if x.ID == "web" {
			web = x
		}
	}
	if web.Title != "Tolong ringkas berita hari ini" || web.LastMessage != "Ini ringkasannya" || web.LastRole != "assistant" || web.MessageCount != 2 {
		t.Fatalf("ringkasan: %+v", web)
	}
	msgs, _ := st.Messages("web")
	if len(msgs) != 2 || msgs[0].Role != "user" || msgs[0].CreatedAt == "" {
		t.Fatalf("pesan: %+v", msgs)
	}
}

func TestToolCallsSince(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.CreateTask("task_1", "scheduler", "p", 1); err != nil {
		t.Fatal(err)
	}
	for i, tc := range []struct{ id, tool, out, age string }{
		{"a", "syra_lp_scan", "lama", "-30 hours"},
		{"b", "syra_lp_scan", "baru1", "-2 hours"},
		{"c", "syra_lp_scan", "baru2", "-1 hours"},
		{"d", "echo", "lain", "-1 hours"},
	} {
		if err := st.AddToolCall("tc_"+tc.id, "task_1", tc.tool, "k"+tc.id, "{}", tc.out, "completed"); err != nil {
			t.Fatal(i, err)
		}
		if _, err := st.DB.Exec(`UPDATE tool_calls SET created_at = datetime('now', ?) WHERE id = ?`, tc.age, "tc_"+tc.id); err != nil {
			t.Fatal(err)
		}
	}
	recs, err := st.ToolCallsSince("syra_lp_scan", time.Now().Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 || recs[0].Output != "baru1" || recs[1].Output != "baru2" {
		t.Fatalf("hasil salah: %+v", recs)
	}
	if age := time.Since(recs[0].CreatedAt); age < 100*time.Minute || age > 140*time.Minute {
		t.Errorf("CreatedAt salah: %v (umur %v)", recs[0].CreatedAt, age)
	}
}

func TestSyraLPScansRoundTripAndPrune(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.AddSyraLPScan(true, 12, 1, 2, "laporan A"); err != nil {
		t.Fatal(err)
	}
	if err := st.AddSyraLPScan(false, 0, 0, 0, "error: x"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(`UPDATE syra_lp_scans SET at = datetime('now', '-40 days') WHERE report = 'laporan A'`); err != nil {
		t.Fatal(err)
	}
	recent, err := st.SyraLPScansSince(time.Now().Add(-24 * time.Hour))
	if err != nil || len(recent) != 1 || recent[0].OK || recent[0].Report != "error: x" {
		t.Fatalf("pindai 24 jam salah: %+v %v", recent, err)
	}
	all, _ := st.SyraLPScansSince(time.Now().Add(-90 * 24 * time.Hour))
	if len(all) != 2 || !all[0].OK || all[0].Pools != 12 || all[0].PassedBase != 1 || all[0].PassedWide != 2 {
		t.Fatalf("semua pindai salah: %+v", all)
	}
	n, err := st.PruneSyraLPScans(time.Now().Add(-30 * 24 * time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("retensi harus menghapus 1 baris: n=%d err=%v", n, err)
	}
}

func TestSchemaIs18(t *testing.T) {
	if LatestSchema != 19 {
		t.Fatalf("LatestSchema = %d, ingin 19", LatestSchema)
	}
}

func TestMigrateFromV16KeepsDataAndAddsScansTable(t *testing.T) {
	path := t.TempDir() + "/lama.db"
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureSession("sess_lama", "dashboard"); err != nil {
		t.Fatal(err)
	}
	if err := st.AddMessage("msg_lama", "sess_lama", "user", "data dari versi lama"); err != nil {
		t.Fatal(err)
	}
	// Meniru database buatan versi 16: tanpa tabel dan baris skema 17 dan 18.
	for _, stmt := range []string{
		`DROP TABLE syra_lp_scans`,
		`DROP TABLE syra_lp_candidates`,
		`DROP TABLE syra_lp_candidate_snaps`,
		`DELETE FROM schema_version WHERE version >= 17`,
	} {
		if _, err := st.DB.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	st.Close()

	st2, err := Open(path)
	if err != nil {
		t.Fatalf("database v16 harus bisa dibuka dan dimigrasikan: %v", err)
	}
	defer st2.Close()
	var v int
	if err := st2.DB.QueryRow(`SELECT MAX(version) FROM schema_version`).Scan(&v); err != nil || v != LatestSchema {
		t.Fatalf("skema harus %d, dapat %d (%v)", LatestSchema, v, err)
	}
	if err := st2.AddSyraLPScan(true, 1, 0, 0, "ok"); err != nil {
		t.Fatalf("tabel pindai harus bisa dipakai: %v", err)
	}
	if _, err := st2.AddSyraLPCandidate(SyraLPCandidate{PoolAddress: "P", PoolName: "X", EntryPrice: 1}); err != nil {
		t.Fatalf("tabel kandidat harus bisa dipakai: %v", err)
	}
	msgs, err := st2.Messages("sess_lama")
	if err != nil || len(msgs) != 1 || msgs[0].Content != "data dari versi lama" {
		t.Fatalf("data lama harus utuh: %+v %v", msgs, err)
	}
}

func TestSyraLPCandidateTrackerLifecycle(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	id, err := st.AddSyraLPCandidate(SyraLPCandidate{PoolAddress: "P1", PoolName: "A-SOL", BaseMint: "M1", Profile: "dasar", Flags: "baru pump", EntryPrice: 0.5, EntryLiquid: 1000, Bins: 104})
	if err != nil || id == 0 {
		t.Fatalf("AddSyraLPCandidate: %d %v", id, err)
	}
	if seen, _ := st.SyraLPCandidateSeen("P1", time.Now().Add(-24*time.Hour)); !seen {
		t.Error("kandidat baru harus terlihat sebagai sudah tercatat")
	}
	if seen, _ := st.SyraLPCandidateSeen("P2", time.Now().Add(-24*time.Hour)); seen {
		t.Error("pool lain tidak boleh terlihat")
	}
	back := func(d string) {
		t.Helper()
		if _, err := st.DB.Exec(`UPDATE syra_lp_candidates SET first_seen = datetime('now', ?) WHERE id = ?`, d, id); err != nil {
			t.Fatal(err)
		}
	}
	hs := []int{60, 360, 1440}
	late := 90 * time.Minute

	back("-30 minutes") // belum jatuh tempo
	if due, _ := st.DueSyraLPSnaps(time.Now(), hs, late); len(due) != 0 {
		t.Errorf("belum jatuh tempo: %+v", due)
	}
	back("-65 minutes") // +1 jam jatuh tempo
	due, err := st.DueSyraLPSnaps(time.Now(), hs, late)
	if err != nil || len(due) != 1 || due[0].HorizonMin != 60 || due[0].PoolAddress != "P1" || due[0].BaseMint != "M1" {
		t.Fatalf("harus jatuh tempo +1 jam: %+v %v", due, err)
	}
	if err := st.AddSyraLPSnap(id, 60, 0.55, 1100); err != nil {
		t.Fatal(err)
	}
	if err := st.AddSyraLPSnap(id, 60, 9, 9); err != nil { // idempotent: tidak menimpa
		t.Fatal(err)
	}
	if due, _ := st.DueSyraLPSnaps(time.Now(), hs, late); len(due) != 0 {
		t.Errorf("foto +1 jam sudah ada: %+v", due)
	}
	back("-3 hours") // +1 jam sudah terlambat lebih dari 90 menit → dilewati; +6 jam belum
	if due, _ := st.DueSyraLPSnaps(time.Now(), hs, late); len(due) != 0 {
		t.Errorf("foto terlalu terlambat harus dilewati: %+v", due)
	}
	back("-361 minutes")
	if due, _ := st.DueSyraLPSnaps(time.Now(), hs, late); len(due) != 1 || due[0].HorizonMin != 360 {
		t.Errorf("harus jatuh tempo +6 jam: %+v", due)
	}

	rows, err := st.SyraLPTrackRows(time.Now().Add(-48 * time.Hour))
	if err != nil || len(rows) != 1 || rows[0].Flags != "baru pump" || len(rows[0].Snaps) != 1 || rows[0].Snaps[0].Price != 0.55 {
		t.Fatalf("SyraLPTrackRows salah: %+v %v", rows, err)
	}
	back("-100 days")
	n, err := st.PruneSyraLPCandidates(time.Now().Add(-60 * 24 * time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("retensi harus menghapus 1 kandidat: n=%d err=%v", n, err)
	}
	var left int
	st.DB.QueryRow(`SELECT COUNT(*) FROM syra_lp_candidate_snaps`).Scan(&left)
	if left != 0 {
		t.Errorf("foto kandidat yang dihapus harus ikut terhapus: %d tersisa", left)
	}
}
