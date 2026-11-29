package store

import "time"

// ScheduledTask adalah satu tugas terjadwal (FR-015).
type ScheduledTask struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CronExpr  string `json:"cron_expr"`
	Prompt    string `json:"prompt"`
	Enabled   bool   `json:"enabled"`
	NextRunAt string `json:"next_run_at"`
	CreatedAt string `json:"created_at"`
}

// CreateScheduledTask membuat tugas terjadwal baru.
// Waktu disimpan sebagai UTC "2006-01-02 15:04:05" (format yang sama dengan
// CURRENT_TIMESTAMP SQLite) agar perbandingan string di SQL konsisten.
// Catatan: driver modernc.org/sqlite mengembalikan kolom DATETIME sebagai
// RFC3339 saat di-scan ke string — pemanggil yang butuh time.Time harus
// mem-parsing dengan time.RFC3339.
func (s *Store) CreateScheduledTask(id, name, cronExpr, prompt string, nextRunAt time.Time) error {
	_, err := s.DB.Exec(
		`INSERT INTO scheduled_tasks (id, name, cron_expr, prompt, enabled, next_run_at) VALUES (?, ?, ?, ?, 1, ?)`,
		id, name, cronExpr, prompt, nextRunAt.UTC().Format("2006-01-02 15:04:05"),
	)
	return err
}

// ListScheduledTasks mengembalikan semua tugas terjadwal.
func (s *Store) ListScheduledTasks() ([]ScheduledTask, error) {
	rows, err := s.DB.Query(
		`SELECT id, name, cron_expr, prompt, enabled, next_run_at, created_at FROM scheduled_tasks ORDER BY created_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ScheduledTask
	for rows.Next() {
		var t ScheduledTask
		var enabled int
		if err := rows.Scan(&t.ID, &t.Name, &t.CronExpr, &t.Prompt, &enabled, &t.NextRunAt, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.Enabled = enabled == 1
		out = append(out, t)
	}
	return out, rows.Err()
}

// DueScheduledTasks mengembalikan tugas terjadwal aktif yang sudah waktunya jalan.
func (s *Store) DueScheduledTasks(now time.Time) ([]ScheduledTask, error) {
	rows, err := s.DB.Query(
		`SELECT id, name, cron_expr, prompt, enabled, next_run_at, created_at
		 FROM scheduled_tasks WHERE enabled = 1 AND next_run_at <= ? ORDER BY next_run_at`,
		now.UTC().Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ScheduledTask
	for rows.Next() {
		var t ScheduledTask
		var enabled int
		if err := rows.Scan(&t.ID, &t.Name, &t.CronExpr, &t.Prompt, &enabled, &t.NextRunAt, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.Enabled = enabled == 1
		out = append(out, t)
	}
	return out, rows.Err()
}

// UpdateNextRun mengubah waktu jalan berikutnya tugas terjadwal.
func (s *Store) UpdateNextRun(id string, next time.Time) error {
	_, err := s.DB.Exec(
		`UPDATE scheduled_tasks SET next_run_at = ? WHERE id = ?`,
		next.UTC().Format("2006-01-02 15:04:05"), id,
	)
	return err
}

// TaskRun adalah satu eksekusi tugas terjadwal.
type TaskRun struct {
	ID              string `json:"id"`
	ScheduledTaskID string `json:"scheduled_task_id"`
	TaskID          string `json:"task_id"`
	Status          string `json:"status"`
}

// CreateTaskRun mencatat awal eksekusi tugas terjadwal.
func (s *Store) CreateTaskRun(id, scheduledTaskID, taskID string) error {
	_, err := s.DB.Exec(
		`INSERT INTO task_runs (id, scheduled_task_id, task_id, status) VALUES (?, ?, ?, 'running')`,
		id, scheduledTaskID, taskID,
	)
	return err
}

// FinishTaskRun menutup eksekusi tugas terjadwal dengan status akhir.
func (s *Store) FinishTaskRun(id, status string) error {
	_, err := s.DB.Exec(
		`UPDATE task_runs SET status = ?, finished_at = CURRENT_TIMESTAMP WHERE id = ?`, status, id,
	)
	return err
}

// DeleteScheduledTask menghapus tugas terjadwal. False bila tidak ada.
func (s *Store) DeleteScheduledTask(id string) (bool, error) {
	res, err := s.DB.Exec(`DELETE FROM scheduled_tasks WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// SetScheduledTaskEnabled menyalakan/mematikan tugas terjadwal; saat
// dinyalakan, waktu jalan berikutnya diperbarui.
func (s *Store) SetScheduledTaskEnabled(id string, on bool, next time.Time) (bool, error) {
	v := 0
	if on {
		v = 1
	}
	res, err := s.DB.Exec(`UPDATE scheduled_tasks SET enabled = ?, next_run_at = ? WHERE id = ?`, v, next.UTC().Format("2006-01-02 15:04:05"), id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// CountScheduledTasks menghitung jumlah tugas terjadwal.
func (s *Store) CountScheduledTasks() int {
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM scheduled_tasks`).Scan(&n)
	return n
}
