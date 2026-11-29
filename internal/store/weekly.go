package store

import "time"

// WeekStats adalah angka ringkas untuk laporan berkala.
type WeekStats struct {
	TasksDone    int
	TasksFailed  int
	MissionsDone int
	NewMemories  int
	NewPeople    int
	ScheduleRuns int
	WebhookCalls int
	Pending      int // persetujuan yang masih menunggu
}

// WeekStatsBetween menghitung aktivitas antara from dan to.
func (s *Store) WeekStatsBetween(from, to time.Time) WeekStats {
	f, t := from.UTC().Format("2006-01-02 15:04:05"), to.UTC().Format("2006-01-02 15:04:05")
	var w WeekStats
	q := func(dst *int, sql string, args ...any) { s.DB.QueryRow(sql, args...).Scan(dst) }
	q(&w.TasksDone, `SELECT COUNT(*) FROM tasks WHERE state = 'completed' AND updated_at >= ? AND updated_at < ? AND session_id NOT LIKE 'ask:%'`, f, t)
	q(&w.TasksFailed, `SELECT COUNT(*) FROM tasks WHERE state = 'failed' AND updated_at >= ? AND updated_at < ?`, f, t)
	q(&w.MissionsDone, `SELECT COUNT(*) FROM missions WHERE state = 'done' AND updated_at >= ? AND updated_at < ?`, f, t)
	q(&w.NewMemories, `SELECT COUNT(*) FROM memories WHERE kind != 'person' AND created_at >= ? AND created_at < ?`, f, t)
	q(&w.NewPeople, `SELECT COUNT(*) FROM memories WHERE kind = 'person' AND created_at >= ? AND created_at < ?`, f, t)
	q(&w.ScheduleRuns, `SELECT COUNT(*) FROM tasks WHERE session_id = 'scheduler' AND created_at >= ? AND created_at < ?`, f, t)
	q(&w.WebhookCalls, `SELECT COUNT(*) FROM audit_entries WHERE action = 'webhook:call' AND created_at >= ? AND created_at < ?`, f, t)
	q(&w.Pending, `SELECT COUNT(*) FROM approvals WHERE status = 'pending'`)
	return w
}
