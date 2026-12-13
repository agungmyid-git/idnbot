package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// Status misi.
const (
	MissionPlanning  = "planning"
	MissionRunning   = "running"
	MissionWaiting   = "waiting" // langkah menunggu persetujuan pemilik
	MissionPaused    = "paused"  // terhenti (mis. IDNBot dinyalakan ulang); bisa dilanjutkan
	MissionDone      = "done"
	MissionFailed    = "failed"
	MissionCancelled = "cancelled"
)

// MissionActive: misi yang sedang dikerjakan di latar.
func MissionActive(state string) bool {
	return state == MissionPlanning || state == MissionRunning || state == MissionWaiting
}

// MissionStep adalah satu langkah rencana misi.
type MissionStep struct {
	Title  string `json:"title"`
	State  string `json:"state"` // pending | running | done | failed
	TaskID string `json:"task_id,omitempty"`
	Result string `json:"result,omitempty"`
}

// Mission adalah satu tujuan yang dikerjakan sampai selesai di latar.
type Mission struct {
	ID        string        `json:"id"`
	Title     string        `json:"title"`
	Goal      string        `json:"goal"`
	AgentID   string        `json:"agent_id"`
	State     string        `json:"state"`
	Plan      []MissionStep `json:"plan"`
	Step      int           `json:"step"`
	CapIDR    int           `json:"cap_idr"`
	Result    string        `json:"result"`
	Error     string        `json:"error"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

const missionCols = `id, title, goal, agent_id, state, plan, step, cap_idr, result, error, created_at, updated_at`

func scanMission(sc interface{ Scan(...any) error }) (*Mission, error) {
	var m Mission
	var plan string
	if err := sc.Scan(&m.ID, &m.Title, &m.Goal, &m.AgentID, &m.State, &plan, &m.Step, &m.CapIDR, &m.Result, &m.Error, &m.CreatedAt, &m.UpdatedAt); err != nil {
		return nil, err
	}
	if json.Unmarshal([]byte(plan), &m.Plan) != nil || m.Plan == nil {
		m.Plan = []MissionStep{}
	}
	return &m, nil
}

// CreateMission menyimpan misi baru.
func (s *Store) CreateMission(m *Mission) error {
	plan, _ := json.Marshal(m.Plan)
	if m.Plan == nil {
		plan = []byte("[]")
	}
	_, err := s.DB.Exec(`INSERT INTO missions (id, title, goal, agent_id, state, plan, step, cap_idr) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.Title, m.Goal, m.AgentID, m.State, string(plan), m.Step, m.CapIDR)
	return err
}

// SaveMission memperbarui status, rencana, dan hasil misi.
func (s *Store) SaveMission(m *Mission) error {
	plan, _ := json.Marshal(m.Plan)
	_, err := s.DB.Exec(`UPDATE missions SET title = ?, state = ?, plan = ?, step = ?, result = ?, error = ?, cap_idr = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		m.Title, m.State, string(plan), m.Step, m.Result, m.Error, m.CapIDR, m.ID)
	return err
}

// GetMission mengambil satu misi; sql.ErrNoRows bila tidak ada.
func (s *Store) GetMission(id string) (*Mission, error) {
	return scanMission(s.DB.QueryRow(`SELECT `+missionCols+` FROM missions WHERE id = ?`, id))
}

// ListMissions mengembalikan misi terbaru lebih dulu.
func (s *Store) ListMissions(limit int) ([]Mission, error) {
	rows, err := s.DB.Query(`SELECT `+missionCols+` FROM missions ORDER BY created_at DESC, rowid DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Mission{}
	for rows.Next() {
		m, err := scanMission(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

// DeleteMission menghapus misi yang sudah tidak berjalan.
func (s *Store) DeleteMission(id string) error {
	res, err := s.DB.Exec(`DELETE FROM missions WHERE id = ? AND state NOT IN (?, ?, ?)`, id, MissionPlanning, MissionRunning, MissionWaiting)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// MissionSession adalah sesi tempat tugas-tugas langkah misi dicatat.
func MissionSession(id string) string { return "mission:" + id }

// MissionCost menjumlahkan biaya misi: perencanaan & laporan (dicatat atas
// ID misi) ditambah semua tugas langkahnya.
func (s *Store) MissionCost(id string) int {
	var total sql.NullInt64
	s.DB.QueryRow(`SELECT SUM(cost_idr) FROM cost_records WHERE task_id = ?
		OR task_id IN (SELECT id FROM tasks WHERE session_id = ?)`, id, MissionSession(id)).Scan(&total)
	return int(total.Int64)
}

// PauseInterruptedMissions menandai misi yang terputus (IDNBot berhenti di
// tengah jalan) sebagai terjeda agar bisa dilanjutkan pemilik.
func (s *Store) PauseInterruptedMissions() (int, error) {
	res, err := s.DB.Exec(`UPDATE missions SET state = ?, error = 'terhenti karena IDNBot dimatikan — klik Lanjutkan', updated_at = CURRENT_TIMESTAMP
		WHERE state IN (?, ?, ?)`, MissionPaused, MissionPlanning, MissionRunning, MissionWaiting)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// CountActiveMissions menghitung misi yang sedang berjalan.
func (s *Store) CountActiveMissions() int {
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM missions WHERE state IN (?, ?, ?)`, MissionPlanning, MissionRunning, MissionWaiting).Scan(&n)
	return n
}

// ErrMissionNotFound dipakai lapisan atas untuk misi yang tidak ada.
var ErrMissionNotFound = errors.New("misi tidak ditemukan")

// Galat klaim misi (pemeriksaan dan perubahan status dalam satu UPDATE,
// mirip "atomic checkout" — dua permintaan bersamaan tidak bisa sama-sama
// menjalankan misi yang sama).
var (
	ErrMissionNotResumable = errors.New("misi tidak terjeda atau gagal")
	ErrMissionLimit        = errors.New("batas misi aktif tercapai")
	ErrMissionNotActive    = errors.New("misi tidak sedang berjalan")
)

// CreateMissionLimited menyimpan misi baru hanya bila jumlah misi aktif masih
// di bawah maxActive; pemeriksaan dan penyimpanan terjadi dalam satu perintah.
func (s *Store) CreateMissionLimited(m *Mission, maxActive int) error {
	plan, _ := json.Marshal(m.Plan)
	if m.Plan == nil {
		plan = []byte("[]")
	}
	res, err := s.DB.Exec(`INSERT INTO missions (id, title, goal, agent_id, state, plan, step, cap_idr)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?
		WHERE (SELECT COUNT(*) FROM missions WHERE state IN (?, ?, ?)) < ?`,
		m.ID, m.Title, m.Goal, m.AgentID, m.State, string(plan), m.Step, m.CapIDR,
		MissionPlanning, MissionRunning, MissionWaiting, maxActive)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrMissionLimit
	}
	return nil
}

// ClaimMissionResume memindahkan misi terjeda/gagal ke status aktif secara
// atomik (planning bila belum punya rencana, selain itu running), hanya bila
// misi aktif masih di bawah maxActive. Hanya satu pemanggil yang berhasil.
func (s *Store) ClaimMissionResume(id string, maxActive int) error {
	res, err := s.DB.Exec(`UPDATE missions
		SET state = CASE WHEN plan IN ('', '[]', 'null') THEN ? ELSE ? END, error = '', updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND state IN (?, ?)
		  AND (SELECT COUNT(*) FROM missions WHERE state IN (?, ?, ?)) < ?`,
		MissionPlanning, MissionRunning, id, MissionPaused, MissionFailed,
		MissionPlanning, MissionRunning, MissionWaiting, maxActive)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return nil
	}
	m, err := s.GetMission(id)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrMissionNotFound
	case err != nil:
		return err
	case m.State != MissionPaused && m.State != MissionFailed:
		return ErrMissionNotResumable
	}
	return ErrMissionLimit
}

// ResetMissionPlan menyimpan rencana, langkah, dan batas biaya misi tanpa
// menyentuh statusnya — dipakai setelah klaim atomik, agar pembatalan yang
// datang bersamaan tidak tertimpa.
func (s *Store) ResetMissionPlan(m *Mission) error {
	plan, _ := json.Marshal(m.Plan)
	_, err := s.DB.Exec(`UPDATE missions SET plan = ?, step = ?, cap_idr = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		string(plan), m.Step, m.CapIDR, m.ID)
	return err
}

// CancelIdleMission menandai misi aktif yang tidak punya pekerja di latar
// sebagai dibatalkan, tanpa menimpa misi yang statusnya sudah berubah.
func (s *Store) CancelIdleMission(id, reason string) error {
	res, err := s.DB.Exec(`UPDATE missions SET state = ?, error = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND state IN (?, ?, ?)`, MissionCancelled, reason, id, MissionPlanning, MissionRunning, MissionWaiting)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrMissionNotActive
	}
	return nil
}
