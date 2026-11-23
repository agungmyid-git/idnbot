package store

import (
	"database/sql"
	"time"
)

// Approval adalah satu permintaan persetujuan aksi berisiko (FR-017).
type Approval struct {
	ID              string `json:"id"`
	TaskID          string `json:"task_id"`
	Action          string `json:"action"`
	Target          string `json:"target"`
	Params          string `json:"params"`
	CostEstimateIDR int    `json:"cost_estimate_idr"`
	Status          string `json:"status"` // pending, approved, rejected, expired
	ExpiresAt       string `json:"expires_at"`
	CreatedAt       string `json:"created_at"`
}

// CreateApproval membuat permintaan approval baru (status pending, kedaluwarsa 24 jam).
func (s *Store) CreateApproval(id, taskID, action, target, params string, costEstimateIDR int) error {
	expires := time.Now().Add(24 * time.Hour).UTC().Format("2006-01-02 15:04:05")
	_, err := s.DB.Exec(
		`INSERT INTO approvals (id, task_id, action, target, params, cost_estimate_idr, status, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?, 'pending', ?)`,
		id, taskID, action, target, params, costEstimateIDR, expires,
	)
	return err
}

// GetApproval mengambil approval berdasarkan ID.
func (s *Store) GetApproval(id string) (*Approval, error) {
	var a Approval
	err := s.DB.QueryRow(
		`SELECT id, task_id, action, target, params, cost_estimate_idr, status, expires_at, created_at
		 FROM approvals WHERE id = ?`, id,
	).Scan(&a.ID, &a.TaskID, &a.Action, &a.Target, &a.Params, &a.CostEstimateIDR, &a.Status, &a.ExpiresAt, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ListPendingApprovals mengembalikan approval yang masih pending.
func (s *Store) ListPendingApprovals() ([]Approval, error) {
	rows, err := s.DB.Query(
		`SELECT id, task_id, action, target, params, cost_estimate_idr, status, expires_at, created_at
		 FROM approvals WHERE status = 'pending' ORDER BY created_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Approval
	for rows.Next() {
		var a Approval
		if err := rows.Scan(&a.ID, &a.TaskID, &a.Action, &a.Target, &a.Params, &a.CostEstimateIDR, &a.Status, &a.ExpiresAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// DecideApproval memutuskan approval pending (approved/rejected).
// Hanya approval berstatus pending yang dapat diputuskan.
func (s *Store) DecideApproval(id, decision, decidedBy string) (bool, error) {
	res, err := s.DB.Exec(
		`UPDATE approvals SET status = ?, decided_at = CURRENT_TIMESTAMP, decided_by = ?
		 WHERE id = ? AND status = 'pending'`, decision, decidedBy, id,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n == 1, nil
}

// PendingApprovalForTask mengembalikan approval pending untuk task tertentu (bila ada).
func (s *Store) PendingApprovalForTask(taskID string) (*Approval, error) {
	var a Approval
	err := s.DB.QueryRow(
		`SELECT id, task_id, action, target, params, cost_estimate_idr, status, expires_at, created_at
		 FROM approvals WHERE task_id = ? AND status = 'pending' ORDER BY created_at LIMIT 1`, taskID,
	).Scan(&a.ID, &a.TaskID, &a.Action, &a.Target, &a.Params, &a.CostEstimateIDR, &a.Status, &a.ExpiresAt, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// LatestApprovalForTask mengembalikan approval terbaru untuk task tertentu
// (sudah diputuskan maupun belum).
func (s *Store) LatestApprovalForTask(taskID string) (*Approval, error) {
	var a Approval
	err := s.DB.QueryRow(
		`SELECT id, task_id, action, target, params, cost_estimate_idr, status, expires_at, created_at
		 FROM approvals WHERE task_id = ? ORDER BY created_at DESC, rowid DESC LIMIT 1`, taskID,
	).Scan(&a.ID, &a.TaskID, &a.Action, &a.Target, &a.Params, &a.CostEstimateIDR, &a.Status, &a.ExpiresAt, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// LatestApprovedBudgetApproval mengembalikan approval budget:continue terbaru
// yang disetujui untuk satu task (nil, nil bila tidak ada). Dipakai loop agen
// untuk membaca plafon yang disetujui pemilik (O-04).
func (s *Store) LatestApprovedBudgetApproval(taskID string) (*Approval, error) {
	var a Approval
	err := s.DB.QueryRow(
		`SELECT id, task_id, action, target, params, cost_estimate_idr, status, expires_at, created_at
		 FROM approvals WHERE task_id = ? AND action = 'budget:continue' AND status = 'approved'
		 ORDER BY decided_at DESC, rowid DESC LIMIT 1`, taskID,
	).Scan(&a.ID, &a.TaskID, &a.Action, &a.Target, &a.Params, &a.CostEstimateIDR, &a.Status, &a.ExpiresAt, &a.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ListApprovals mengembalikan semua approval (terbaru dulu).
func (s *Store) ListApprovals(limit int) ([]Approval, error) {
	rows, err := s.DB.Query(
		`SELECT id, task_id, action, target, params, cost_estimate_idr, status, expires_at, created_at
		 FROM approvals ORDER BY created_at DESC, rowid DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Approval
	for rows.Next() {
		var a Approval
		if err := rows.Scan(&a.ID, &a.TaskID, &a.Action, &a.Target, &a.Params, &a.CostEstimateIDR, &a.Status, &a.ExpiresAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
