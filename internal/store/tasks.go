package store

// Task adalah satu tugas agen (state kanonis Thread 05).
type Task struct {
	ID        string `json:"id"`
	SessionID string `json:"session_id"`
	Prompt    string `json:"prompt"`
	State     string `json:"state"`
	Tier      int    `json:"tier"`
	Result    string `json:"result"`
	Error     string `json:"error"`
	Context   string `json:"context,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// State task kanonis (Thread 05). Terminal: completed, failed, cancelled, expired, rejected.
const (
	StateQueued          = "queued"
	StateRunning         = "running"
	StateWaitingApproval = "waiting_approval"
	StateCompleted       = "completed"
	StateFailed          = "failed"
	StateCancelled       = "cancelled"
	StateExpired         = "expired"
	StateRejected        = "rejected"
)

// IsTerminal mengembalikan true bila state adalah state terminal.
func IsTerminal(state string) bool {
	switch state {
	case StateCompleted, StateFailed, StateCancelled, StateExpired, StateRejected:
		return true
	}
	return false
}

// CreateTask membuat task baru dalam state queued.
func (s *Store) CreateTask(id, sessionID, prompt string, tier int) error {
	_, err := s.DB.Exec(
		`INSERT INTO tasks (id, session_id, prompt, state, tier) VALUES (?, ?, ?, 'queued', ?)`,
		id, sessionID, prompt, tier,
	)
	return err
}

// GetTask mengambil task berdasarkan ID.
func (s *Store) GetTask(id string) (*Task, error) {
	var t Task
	err := s.DB.QueryRow(
		`SELECT id, session_id, prompt, state, tier, result, error, context, created_at, updated_at FROM tasks WHERE id = ?`,
		id,
	).Scan(&t.ID, &t.SessionID, &t.Prompt, &t.State, &t.Tier, &t.Result, &t.Error, &t.Context, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// UpdateTaskState mengubah state task (dan updated_at).
func (s *Store) UpdateTaskState(id, state string) error {
	_, err := s.DB.Exec(
		`UPDATE tasks SET state = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, state, id,
	)
	return err
}

// UpdateTaskTier mengubah tier task.
func (s *Store) UpdateTaskTier(id string, tier int) error {
	_, err := s.DB.Exec(`UPDATE tasks SET tier = ? WHERE id = ?`, tier, id)
	return err
}

// SetTaskContext menyimpan konteks riwayat task (untuk Resume penuh).
func (s *Store) SetTaskContext(id, context string) error {
	_, err := s.DB.Exec(`UPDATE tasks SET context = ? WHERE id = ?`, context, id)
	return err
}

// FinishTask menyelesaikan task dengan state terminal + hasil/error.
func (s *Store) FinishTask(id, state, result, errMsg string) error {
	_, err := s.DB.Exec(
		`UPDATE tasks SET state = ?, result = ?, error = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		state, result, errMsg, id,
	)
	return err
}

// ListTasks mengembalikan task terbaru (paling baru dulu), dibatasi limit.
func (s *Store) ListTasks(limit int) ([]Task, error) {
	rows, err := s.DB.Query(
		`SELECT id, session_id, prompt, state, tier, result, error, context, created_at, updated_at
		 FROM tasks ORDER BY created_at DESC, rowid DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.SessionID, &t.Prompt, &t.State, &t.Tier, &t.Result, &t.Error, &t.Context, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// LatestTaskForSession mengembalikan task terbaru dari satu sesi.
func (s *Store) LatestTaskForSession(sessionID string) (*Task, error) {
	var t Task
	err := s.DB.QueryRow(
		`SELECT id, session_id, prompt, state, tier, result, error, context, created_at, updated_at
		 FROM tasks WHERE session_id = ? ORDER BY created_at DESC, rowid DESC LIMIT 1`, sessionID,
	).Scan(&t.ID, &t.SessionID, &t.Prompt, &t.State, &t.Tier, &t.Result, &t.Error, &t.Context, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// TaskStep adalah satu langkah dalam eksekusi task.
type TaskStep struct {
	StepNo int    `json:"step_no"`
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
}

// AddStep mencatat satu langkah eksekusi task.
func (s *Store) AddStep(taskID string, stepNo int, kind, detail string) error {
	_, err := s.DB.Exec(
		`INSERT INTO task_steps (task_id, step_no, kind, detail) VALUES (?, ?, ?, ?)`,
		taskID, stepNo, kind, detail,
	)
	return err
}

// ListSteps mengembalikan langkah-langkah task terurut.
func (s *Store) ListSteps(taskID string) ([]TaskStep, error) {
	rows, err := s.DB.Query(
		`SELECT step_no, kind, detail FROM task_steps WHERE task_id = ? ORDER BY step_no`, taskID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TaskStep
	for rows.Next() {
		var st TaskStep
		if err := rows.Scan(&st.StepNo, &st.Kind, &st.Detail); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// CreateHandoffTask membuat tugas lanjutan untuk agent penerima serah-terima:
// sesi dan perintah sama dengan tugas asal, menunjuk tugas asalnya.
func (s *Store) CreateHandoffTask(id, fromTaskID, agentID string) error {
	_, err := s.DB.Exec(
		`INSERT INTO tasks (id, session_id, prompt, state, tier, agent_id, handoff_from, user_id)
		 SELECT ?, session_id, prompt, 'queued', tier, ?, id, user_id FROM tasks WHERE id = ?`,
		id, agentID, fromTaskID)
	return err
}

// HandoffOf mengembalikan tugas lanjutan (dan agentnya) dari serah-terima
// tugas ini; kosong bila tidak ada.
func (s *Store) HandoffOf(taskID string) (nextID, agentID string) {
	s.DB.QueryRow(`SELECT id, agent_id FROM tasks WHERE handoff_from = ? ORDER BY rowid LIMIT 1`, taskID).Scan(&nextID, &agentID)
	return nextID, agentID
}

// HandoffFrom mengembalikan tugas asal bila tugas ini hasil serah-terima.
func (s *Store) HandoffFrom(taskID string) string {
	var from string
	s.DB.QueryRow(`SELECT handoff_from FROM tasks WHERE id = ?`, taskID).Scan(&from)
	return from
}
