package store

import "errors"

// ToolCallRecord adalah rekaman satu eksekusi tool (FR-010: idempotency).
type ToolCallRecord struct {
	ID             string
	TaskID         string
	Tool           string
	IdempotencyKey string
	Input          string
	Output         string
	Status         string
}

// GetToolCallByKey mengambil rekaman tool call berdasarkan idempotency key.
// Mengembalikan sql.ErrNoRows bila belum ada.
func (s *Store) GetToolCallByKey(key string) (*ToolCallRecord, error) {
	var r ToolCallRecord
	err := s.DB.QueryRow(
		`SELECT id, task_id, tool, idempotency_key, input, output, status FROM tool_calls WHERE idempotency_key = ?`,
		key,
	).Scan(&r.ID, &r.TaskID, &r.Tool, &r.IdempotencyKey, &r.Input, &r.Output, &r.Status)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// AddToolCall menyimpan rekaman tool call. Key duplikat mengembalikan error
// dan rekaman lama tetap dipakai (idempotency).
func (s *Store) AddToolCall(id, taskID, tool, key, input, output, status string) error {
	_, err := s.DB.Exec(
		`INSERT INTO tool_calls (id, task_id, tool, idempotency_key, input, output, status) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, taskID, tool, key, input, output, status,
	)
	return err
}

// ErrToolCallExists dipakai executor untuk membedakan konflik idempotency.
var ErrToolCallExists = errors.New("tool call dengan idempotency key ini sudah ada")

// ListToolCalls mengembalikan tool call satu task, urut waktu.
func (s *Store) ListToolCalls(taskID string) ([]ToolCallRecord, error) {
	rows, err := s.DB.Query(
		`SELECT id, task_id, tool, idempotency_key, input, output, status FROM tool_calls WHERE task_id = ? ORDER BY created_at, rowid`, taskID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ToolCallRecord
	for rows.Next() {
		var r ToolCallRecord
		if err := rows.Scan(&r.ID, &r.TaskID, &r.Tool, &r.IdempotencyKey, &r.Input, &r.Output, &r.Status); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
