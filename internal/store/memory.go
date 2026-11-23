package store

import (
	"strings"
	"time"
)

// Memory adalah satu fakta/preferensi/instruksi pengguna yang tersimpan
// persisten (FR-013). retention_days bersifat PROVISIONAL (kebijakan retensi
// final belum diputuskan pemilik; angka 90 hari mengikuti contoh ilustratif
// di deliverable G2, bukan kebijakan final).
type Memory struct {
	ID            string `json:"id"`
	UserID        string `json:"user_id"`
	Kind          string `json:"kind"` // fact, preference, instruction
	Content       string `json:"content"`
	RetentionDays int    `json:"retention_days"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// DefaultRetentionDays adalah retensi default memori (PROVISIONAL).
const DefaultRetentionDays = 90

// DefaultMessageRetentionDays adalah retensi default pesan chat (PROVISIONAL).
const DefaultMessageRetentionDays = 30

// CreateMemory menyimpan memori baru.
func (s *Store) CreateMemory(id, kind, content string, retentionDays int) error {
	_, err := s.DB.Exec(
		`INSERT INTO memories (id, kind, content, retention_days) VALUES (?, ?, ?, ?)`,
		id, kind, content, retentionDays,
	)
	return err
}

// GetMemory mengambil memori berdasarkan ID.
func (s *Store) GetMemory(id string) (*Memory, error) {
	var m Memory
	err := s.DB.QueryRow(
		`SELECT id, user_id, kind, content, retention_days, created_at, updated_at FROM memories WHERE id = ?`,
		id,
	).Scan(&m.ID, &m.UserID, &m.Kind, &m.Content, &m.RetentionDays, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ListMemories mengembalikan semua memori (terbaru dulu).
func (s *Store) ListMemories(limit int) ([]Memory, error) {
	rows, err := s.DB.Query(
		`SELECT id, user_id, kind, content, retention_days, created_at, updated_at
		 FROM memories ORDER BY created_at DESC, rowid DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Memory
	for rows.Next() {
		var m Memory
		if err := rows.Scan(&m.ID, &m.UserID, &m.Kind, &m.Content, &m.RetentionDays, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// UpdateMemory mengubah isi memori (koreksi, FR-013).
func (s *Store) UpdateMemory(id, content string) (bool, error) {
	res, err := s.DB.Exec(
		`UPDATE memories SET content = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, content, id,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// DeleteMemory menghapus memori (FR-013/FR-020). Trigger FTS5 ikut menghapus
// indeksnya.
func (s *Store) DeleteMemory(id string) (bool, error) {
	res, err := s.DB.Exec(`DELETE FROM memories WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// SearchMemories mencari memori yang relevan dengan query memakai FTS5.
func (s *Store) SearchMemories(query string, limit int) ([]Memory, error) {
	rows, err := s.DB.Query(
		`SELECT m.id, m.user_id, m.kind, m.content, m.retention_days, m.created_at, m.updated_at
		 FROM memories m JOIN memories_fts f ON m.rowid = f.rowid
		 WHERE memories_fts MATCH ? ORDER BY rank LIMIT ?`,
		quoteFTS(query), limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Memory
	for rows.Next() {
		var m Memory
		if err := rows.Scan(&m.ID, &m.UserID, &m.Kind, &m.Content, &m.RetentionDays, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// quoteFTS mengubah query bebas menjadi query FTS5 yang aman (tiap kata
// dikutip dan digabung OR).
func quoteFTS(query string) string {
	words := splitWords(query)
	if len(words) == 0 {
		return `""`
	}
	out := ""
	for i, w := range words {
		if i > 0 {
			out += " OR "
		}
		out += `"` + escapeQuotes(w) + `"`
	}
	return out
}

func splitWords(s string) []string {
	var out []string
	word := ""
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == ',' || r == '.' || r == '?' || r == '!' {
			if word != "" {
				out = append(out, word)
				word = ""
			}
			continue
		}
		word += string(r)
	}
	if word != "" {
		out = append(out, word)
	}
	return out
}

func escapeQuotes(s string) string {
	out := ""
	for _, r := range s {
		if r == '"' {
			out += `""`
			continue
		}
		out += string(r)
	}
	return out
}

// Session adalah satu sesi chat.
type Session struct {
	ID           string `json:"id"`
	UserID       string `json:"user_id"`
	Channel      string `json:"channel"`
	StartedAt    string `json:"started_at"`
	LastActiveAt string `json:"last_active_at"`
}

// ListSessions mengembalikan sesi-sesi terbaru.
func (s *Store) ListSessions(limit int) ([]Session, error) {
	rows, err := s.DB.Query(
		`SELECT id, user_id, channel, started_at, last_active_at FROM sessions
		 ORDER BY last_active_at DESC, rowid DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Session
	for rows.Next() {
		var sess Session
		if err := rows.Scan(&sess.ID, &sess.UserID, &sess.Channel, &sess.StartedAt, &sess.LastActiveAt); err != nil {
			return nil, err
		}
		out = append(out, sess)
	}
	return out, rows.Err()
}

// AuditEntry adalah satu entri audit (FR-018).
type AuditEntry struct {
	ID            int    `json:"id"`
	Actor         string `json:"actor"`
	Action        string `json:"action"`
	Target        string `json:"target"`
	Result        string `json:"result"`
	CorrelationID string `json:"correlation_id"`
	CreatedAt     string `json:"created_at"`
}

// ListAuditEntries mengembalikan entri audit terbaru.
func (s *Store) ListAuditEntries(limit int) ([]AuditEntry, error) {
	rows, err := s.DB.Query(
		`SELECT id, actor, action, target, result, correlation_id, created_at
		 FROM audit_entries ORDER BY id DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditEntry
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.Actor, &e.Action, &e.Target, &e.Result, &e.CorrelationID, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Backup membuat salinan konsisten database ke path tujuan memakai
// VACUUM INTO (aman saat database sedang dipakai; berkas tujuan tidak
// boleh sudah ada).
func (s *Store) Backup(path string) error {
	// VACUUM INTO tidak menerima parameter terikat di semua versi SQLite,
	// jadi path diloloskan sebagai literal. Path selalu dibuat server
	// (bukan input pengguna), sehingga aman.
	quoted := "'" + strings.ReplaceAll(path, "'", "''") + "'"
	_, err := s.DB.Exec(`VACUUM INTO ` + quoted)
	return err
}

// saat Core restart (FR-016: antrean persisten; task yang terhenti restart
// ditandai gagal dengan jelas, bukan terjebak selamanya).
func (s *Store) RecoverInterruptedTasks() (int, error) {
	res, err := s.DB.Exec(
		`UPDATE tasks SET state = 'failed', error = 'terhenti karena restart', updated_at = CURRENT_TIMESTAMP WHERE state = 'running'`,
	)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	if _, err := s.DB.Exec(`UPDATE task_runs SET status = 'failed', finished_at = CURRENT_TIMESTAMP WHERE status = 'running'`); err != nil {
		return int(n), err
	}
	return int(n), nil
}

// CleanupExpired menghapus memori dan pesan yang sudah melewati retensi.
// Angka retensi bersifat PROVISIONAL sampai pemilik memutuskan kebijakan
// final. Mengembalikan jumlah baris yang dihapus.
func (s *Store) CleanupExpired() (memories, messages int, err error) {
	now := time.Now().UTC()
	cutoff := now.AddDate(0, 0, -DefaultRetentionDays).Format("2006-01-02 15:04:05")
	res, err := s.DB.Exec(
		`DELETE FROM memories WHERE created_at < ? AND retention_days <= ?`, cutoff, DefaultRetentionDays,
	)
	if err != nil {
		return 0, 0, err
	}
	n, _ := res.RowsAffected()
	memories = int(n)
	msgCutoff := now.AddDate(0, 0, -DefaultMessageRetentionDays).Format("2006-01-02 15:04:05")
	res, err = s.DB.Exec(`DELETE FROM messages WHERE created_at < ?`, msgCutoff)
	if err != nil {
		return memories, 0, err
	}
	n, _ = res.RowsAffected()
	messages = int(n)
	return memories, messages, nil
}
