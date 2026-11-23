package store

import "time"

// AddAuditEntry menambahkan satu entri audit (append-only, FR-018).
func (s *Store) AddAuditEntry(actor, action, target, result, correlationID string) error {
	_, err := s.DB.Exec(
		`INSERT INTO audit_entries (actor, action, target, result, correlation_id) VALUES (?, ?, ?, ?, ?)`,
		actor, action, target, result, correlationID,
	)
	return err
}

// HasAuditEntry mengembalikan true bila sudah ada entri audit dengan action
// dan target yang diberikan (untuk dedup catatan sekali-per-task).
func (s *Store) HasAuditEntry(action, target string) (bool, error) {
	var n int
	err := s.DB.QueryRow(
		`SELECT COUNT(*) FROM audit_entries WHERE action = ? AND target = ?`,
		action, target,
	).Scan(&n)
	return n > 0, err
}

// SumCostSince mengembalikan total biaya (Rp) sejak waktu yang diberikan.
func (s *Store) SumCostSince(since time.Time) (int, error) {
	var total int
	err := s.DB.QueryRow(
		`SELECT COALESCE(SUM(cost_idr), 0) FROM cost_records WHERE created_at >= ?`,
		since.UTC().Format("2006-01-02 15:04:05"),
	).Scan(&total)
	return total, err
}

// SumCostForTask mengembalikan total biaya (Rp) satu task.
func (s *Store) SumCostForTask(taskID string) (int, error) {
	var total int
	err := s.DB.QueryRow(
		`SELECT COALESCE(SUM(cost_idr), 0) FROM cost_records WHERE task_id = ?`, taskID,
	).Scan(&total)
	return total, err
}

// CostRecord adalah satu catatan biaya.
type CostRecord struct {
	ID           string `json:"id"`
	TaskID       string `json:"task_id"`
	Provider     string `json:"provider"`
	Tier         int    `json:"tier"`
	Model        string `json:"model"`
	InputTokens  int    `json:"input_tokens"`
	OutputTokens int    `json:"output_tokens"`
	CostIDR      int    `json:"cost_idr"`
	CreatedAt    string `json:"created_at"`
}

// ListCostRecords mengembalikan catatan biaya terbaru (paling baru dulu).
func (s *Store) ListCostRecords(limit int) ([]CostRecord, error) {
	rows, err := s.DB.Query(
		`SELECT id, task_id, provider, tier, model, input_tokens, output_tokens, cost_idr, created_at
		 FROM cost_records ORDER BY created_at DESC, rowid DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CostRecord
	for rows.Next() {
		var c CostRecord
		if err := rows.Scan(&c.ID, &c.TaskID, &c.Provider, &c.Tier, &c.Model, &c.InputTokens, &c.OutputTokens, &c.CostIDR, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CountTasksByState mengembalikan jumlah task per state.
func (s *Store) CountTasksByState() (map[string]int, error) {
	rows, err := s.DB.Query(`SELECT state, COUNT(*) FROM tasks GROUP BY state`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var state string
		var n int
		if err := rows.Scan(&state, &n); err != nil {
			return nil, err
		}
		out[state] = n
	}
	return out, nil
}

// CountPendingApprovals mengembalikan jumlah approval yang masih menunggu.
func (s *Store) CountPendingApprovals() (int, error) {
	var n int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM approvals WHERE status = 'pending'`).Scan(&n)
	return n, err
}

// CountMemories mengembalikan jumlah memori tersimpan.
func (s *Store) CountMemories() (int, error) {
	var n int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM memories`).Scan(&n)
	return n, err
}

// CountCostRecords mengembalikan jumlah catatan biaya.
func (s *Store) CountCostRecords() (int, error) {
	var n int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM cost_records`).Scan(&n)
	return n, err
}

// HasAuditActionSince mengembalikan true bila ada entri audit dengan aksi
// tersebut sejak waktu yang diberikan (untuk deduplikasi alert).
func (s *Store) HasAuditActionSince(action string, since time.Time) (bool, error) {
	var n int
	err := s.DB.QueryRow(
		`SELECT COUNT(*) FROM audit_entries WHERE action = ? AND created_at >= ?`,
		action, since.UTC().Format("2006-01-02 15:04:05"),
	).Scan(&n)
	return n > 0, err
}

// MonthStart mengembalikan awal bulan berjalan (zona Asia/Jakarta).
func MonthStart(now time.Time) time.Time {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.UTC
	}
	t := now.In(loc)
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, loc)
}
