package store

// Mail adalah satu pesan antar agent yang dikerjakan di latar (tool
// message_agent): tugas penerima, pengirimnya, dan percakapan tujuan balasan.
type Mail struct {
	TaskID    string `json:"task_id"`
	FromTask  string `json:"from_task"`
	FromAgent string `json:"from_agent"`
	ToAgent   string `json:"to_agent"`
	SessionID string `json:"session_id"`
}

// AddMail mencatat pesan antar agent yang balasannya belum terkirim.
func (s *Store) AddMail(m Mail) error {
	_, err := s.DB.Exec(`INSERT INTO agent_mail (task_id, from_task, from_agent, to_agent, session_id) VALUES (?, ?, ?, ?, ?)`,
		m.TaskID, m.FromTask, m.FromAgent, m.ToAgent, m.SessionID)
	return err
}

// PendingMail mengembalikan pesan yang balasannya belum terkirim (terlama dulu).
func (s *Store) PendingMail() ([]Mail, error) {
	rows, err := s.DB.Query(`SELECT task_id, from_task, from_agent, to_agent, session_id FROM agent_mail WHERE delivered = 0 ORDER BY created_at, rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Mail
	for rows.Next() {
		var m Mail
		if err := rows.Scan(&m.TaskID, &m.FromTask, &m.FromAgent, &m.ToAgent, &m.SessionID); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// CountPendingMail menghitung pesan yang balasannya belum terkirim.
func (s *Store) CountPendingMail() int {
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM agent_mail WHERE delivered = 0`).Scan(&n)
	return n
}

// MarkMailDelivered menandai balasan sudah terkirim. Mengembalikan false bila
// sudah ditandai sebelumnya (mencegah balasan terkirim dua kali).
func (s *Store) MarkMailDelivered(taskID string) bool {
	res, err := s.DB.Exec(`UPDATE agent_mail SET delivered = 1 WHERE task_id = ? AND delivered = 0`, taskID)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n == 1
}

// IsMail melaporkan apakah tugas ini pesan antar agent (asinkron).
func (s *Store) IsMail(taskID string) bool {
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM agent_mail WHERE task_id = ?`, taskID).Scan(&n)
	return n > 0
}
