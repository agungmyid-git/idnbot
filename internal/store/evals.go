package store

// EvalRun adalah satu putaran evaluasi (M3 v0.2, REA): laporan per tier
// dan usulan adaptasi yang menunggu keputusan pemilik.
//
// status: running, completed, failed.
// proposal_status: none (tanpa usulan), pending, accepted, rejected.
// Usulan yang diterima TIDAK diterapkan otomatis — pemilik mengubah
// konfigurasi sendiri (larangan self-modification, Thread 07).
type EvalRun struct {
	ID             string `json:"id"`
	Status         string `json:"status"`
	Report         string `json:"report"`
	Proposal       string `json:"proposal"`
	ProposalStatus string `json:"proposal_status"`
	DecidedBy      string `json:"decided_by,omitempty"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

// CreateEvalRun mencatat putaran evaluasi baru (status running).
func (s *Store) CreateEvalRun(id string) error {
	_, err := s.DB.Exec(`INSERT INTO eval_runs (id) VALUES (?)`, id)
	return err
}

// FinishEvalRun menyimpan laporan + usulan. proposal kosong = tanpa usulan.
func (s *Store) FinishEvalRun(id, status, report, proposal string) error {
	ps := "none"
	if proposal != "" {
		ps = "pending"
	}
	_, err := s.DB.Exec(
		`UPDATE eval_runs SET status = ?, report = ?, proposal = ?, proposal_status = ?,
		 updated_at = CURRENT_TIMESTAMP WHERE id = ?`, status, report, proposal, ps, id,
	)
	return err
}

// DecideEvalProposal memutuskan usulan yang masih pending. Mengembalikan
// false bila run tidak ada atau usulannya tidak pending.
func (s *Store) DecideEvalProposal(id, decision, by string) (bool, error) {
	res, err := s.DB.Exec(
		`UPDATE eval_runs SET proposal_status = ?, decided_by = ?, updated_at = CURRENT_TIMESTAMP
		 WHERE id = ? AND proposal_status = 'pending'`, decision, by, id,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// GetEvalRun mengambil satu putaran evaluasi.
func (s *Store) GetEvalRun(id string) (*EvalRun, error) {
	var r EvalRun
	err := s.DB.QueryRow(
		`SELECT id, status, report, proposal, proposal_status, decided_by, created_at, updated_at
		 FROM eval_runs WHERE id = ?`, id,
	).Scan(&r.ID, &r.Status, &r.Report, &r.Proposal, &r.ProposalStatus, &r.DecidedBy, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// ListEvalRuns mengembalikan putaran evaluasi terbaru dulu.
func (s *Store) ListEvalRuns(limit int) ([]EvalRun, error) {
	rows, err := s.DB.Query(
		`SELECT id, status, report, proposal, proposal_status, decided_by, created_at, updated_at
		 FROM eval_runs ORDER BY created_at DESC, rowid DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EvalRun
	for rows.Next() {
		var r EvalRun
		if err := rows.Scan(&r.ID, &r.Status, &r.Report, &r.Proposal, &r.ProposalStatus, &r.DecidedBy, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
