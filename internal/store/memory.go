package store

import (
	"strings"
	"time"
)

// Memory adalah satu fakta/preferensi/instruksi pengguna yang tersimpan
// persisten (FR-013). Kebijakan retensi final (keputusan pemilik 24 Nov 2026):
// memori eksplisit TIDAK auto-hapus — hanya pengguna yang menghapusnya.
// Kolom retention_days dipertahankan (0 = tanpa kedaluwarsa) tanpa perubahan
// skema.
type Memory struct {
	ID            string `json:"id"`
	UserID        string `json:"user_id"`
	Kind          string `json:"kind"` // fact, preference, instruction
	Content       string `json:"content"`
	RetentionDays int    `json:"retention_days"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// Kebijakan retensi final (keputusan pemilik 24 Nov 2026;
// release/RETENTION-PROPOSAL.md). Memori eksplisit: tanpa auto-hapus.
// Pesan chat: 30 hari (FR-004). Task + approval + audit: 90 hari.
// Cost record: 365 hari (catatan keuangan). Backup: 7 terbaru (G6).
const (
	// DefaultRetentionDays adalah retensi memori baru; 0 = tanpa kedaluwarsa.
	DefaultRetentionDays = 0
	// DefaultMessageRetentionDays adalah retensi pesan chat.
	DefaultMessageRetentionDays = 30
	// TaskRetentionDays adalah retensi task terminal (+ langkah + tool call).
	TaskRetentionDays = 90
	// CostRetentionDays adalah retensi catatan biaya.
	CostRetentionDays = 365
	// AuditRetentionDays adalah retensi entri audit.
	AuditRetentionDays = 90
	// ApprovalRetentionDays adalah retensi approval.
	ApprovalRetentionDays = 90
)

// CreateMemory menyimpan memori baru.
func (s *Store) CreateMemory(id, kind, content string, retentionDays int) error {
	_, err := s.DB.Exec(
		`INSERT INTO memories (id, kind, content, retention_days) VALUES (?, ?, ?, ?)`,
		id, kind, content, retentionDays,
	)
	return err
}

// CreateMemoryFor menyimpan memori milik pemilik tertentu ("owner" =
// memori utama, "agent:<id>" = memori pribadi agent).
func (s *Store) CreateMemoryFor(id, userID, kind, content string, retentionDays int) error {
	_, err := s.DB.Exec(
		`INSERT INTO memories (id, user_id, kind, content, retention_days) VALUES (?, ?, ?, ?, ?)`,
		id, userID, kind, content, retentionDays,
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

// CleanupReport adalah hasil satu putaran pembersihan retensi.
type CleanupReport struct {
	Messages     int
	Tasks        int
	CostRecords  int
	AuditEntries int
	Approvals    int
}

// Total mengembalikan jumlah baris yang dihapus.
func (r CleanupReport) Total() int {
	return r.Messages + r.Tasks + r.CostRecords + r.AuditEntries + r.Approvals
}

// CleanupExpired menghapus data yang sudah melewati retensi final
// (keputusan pemilik 24 Nov 2026). Memori TIDAK pernah dihapus otomatis.
// Task hanya dihapus bila sudah terminal; anak-anaknya (langkah, tool call,
// approval) ikut terhapus. Cost record dipertahankan 365 hari dan TIDAK ikut
// terhapus bersama task-nya.
func (s *Store) CleanupExpired() (CleanupReport, error) {
	var rep CleanupReport
	now := time.Now().UTC()
	cutoff := func(days int) string {
		return now.AddDate(0, 0, -days).Format("2006-01-02 15:04:05")
	}
	del := func(q string, args ...any) (int, error) {
		res, err := s.DB.Exec(q, args...)
		if err != nil {
			return 0, err
		}
		n, _ := res.RowsAffected()
		return int(n), nil
	}

	// Pesan chat: 30 hari.
	n, err := del(`DELETE FROM messages WHERE created_at < ?`, cutoff(DefaultMessageRetentionDays))
	if err != nil {
		return rep, err
	}
	rep.Messages = n

	// Task terminal: 90 hari. Hapus anak dulu, baru task-nya.
	taskCutoff := cutoff(TaskRetentionDays)
	terminal := `state IN ('completed','failed','cancelled','expired','rejected')`
	oldTasks := `SELECT id FROM tasks WHERE created_at < ? AND ` + terminal
	if _, err := del(`DELETE FROM task_steps WHERE task_id IN (`+oldTasks+`)`, taskCutoff); err != nil {
		return rep, err
	}
	if _, err := del(`DELETE FROM tool_calls WHERE task_id IN (`+oldTasks+`)`, taskCutoff); err != nil {
		return rep, err
	}
	// Approval: 90 hari (berdasarkan usianya sendiri ATAU task-nya sudah dihapus).
	n, err = del(`DELETE FROM approvals WHERE created_at < ? OR task_id IN (`+oldTasks+`)`, cutoff(ApprovalRetentionDays), taskCutoff)
	if err != nil {
		return rep, err
	}
	rep.Approvals = n
	n, err = del(`DELETE FROM tasks WHERE created_at < ? AND `+terminal, taskCutoff)
	if err != nil {
		return rep, err
	}
	rep.Tasks = n

	// Cost record: 365 hari.
	n, err = del(`DELETE FROM cost_records WHERE created_at < ?`, cutoff(CostRetentionDays))
	if err != nil {
		return rep, err
	}
	rep.CostRecords = n

	// Audit: 90 hari.
	n, err = del(`DELETE FROM audit_entries WHERE created_at < ?`, cutoff(AuditRetentionDays))
	if err != nil {
		return rep, err
	}
	rep.AuditEntries = n
	return rep, nil
}

// SessionSummary adalah satu percakapan untuk daftar chat: kanal, judul
// (pesan pertama pemilik), pesan terakhir, dan waktu aktivitas terakhir.
type SessionSummary struct {
	ID           string   `json:"id"`
	Channel      string   `json:"channel"`
	Title        string   `json:"title"`
	LastMessage  string   `json:"last_message"`
	LastRole     string   `json:"last_role"`
	LastAgent    string   `json:"last_agent"`
	MessageCount int      `json:"message_count"`
	LastActiveAt string   `json:"last_active_at"`
	Kind         string   `json:"kind"`
	AgentID      string   `json:"agent_id"`
	Members      []string `json:"members"`
	GroupTitle   string   `json:"group_title"`
}

// ListSessionSummaries mengembalikan percakapan yang punya pesan — serta
// grup yang baru dibuat — terbaru dulu (berdasarkan pesan terakhir).
func (s *Store) ListSessionSummaries(limit int) ([]SessionSummary, error) {
	// Ambil sesi terbaru dulu (memakai indeks), baru isi ringkasannya —
	// tetap cepat walau pesan berjumlah puluhan ribu.
	rows, err := s.DB.Query(`
		WITH recent AS (
		  SELECT session_id, MAX(created_at) AS last_at, COUNT(*) AS n
		  FROM messages GROUP BY session_id
		)
		SELECT s.id, s.channel, COALESCE(r.n, 0), COALESCE(r.last_at, s.started_at),
		  s.kind, s.agent_id, s.members, s.title
		FROM sessions s LEFT JOIN recent r ON r.session_id = s.id
		WHERE r.n > 0 OR s.kind = 'group'
		ORDER BY 4 DESC, s.rowid DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	out := []SessionSummary{}
	for rows.Next() {
		var x SessionSummary
		var members string
		if err := rows.Scan(&x.ID, &x.Channel, &x.MessageCount, &x.LastActiveAt, &x.Kind, &x.AgentID, &members, &x.GroupTitle); err != nil {
			rows.Close()
			return nil, err
		}
		x.Members = splitList(members)
		out = append(out, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		x := &out[i]
		s.DB.QueryRow(`SELECT content FROM messages WHERE session_id = ? AND role = 'user' ORDER BY created_at, rowid LIMIT 1`, x.ID).Scan(&x.Title)
		s.DB.QueryRow(`SELECT content, role, agent_id FROM messages WHERE session_id = ? ORDER BY created_at DESC, rowid DESC LIMIT 1`, x.ID).
			Scan(&x.LastMessage, &x.LastRole, &x.LastAgent)
		x.Title, x.LastMessage = clip(x.Title, 80), clip(x.LastMessage, 120)
	}
	return out, nil
}

// clip memotong teks ke n rune dalam satu baris.
func clip(t string, n int) string {
	t = strings.Join(strings.Fields(t), " ")
	if r := []rune(t); len(r) > n {
		return string(r[:n]) + "…"
	}
	return t
}

// ListMemoriesByKind mengembalikan memori utama (milik pemilik) satu jenis.
func (s *Store) ListMemoriesByKind(kind string, limit int) ([]Memory, error) {
	rows, err := s.DB.Query(
		`SELECT id, user_id, kind, content, retention_days, created_at, updated_at
		 FROM memories WHERE kind = ? AND user_id = 'owner' ORDER BY updated_at DESC, rowid DESC LIMIT ?`, kind, limit)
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

// OwnerMemories mengembalikan memori utama (bukan memori pribadi agent).
func (s *Store) OwnerMemories(limit int) ([]Memory, error) {
	rows, err := s.DB.Query(
		`SELECT id, user_id, kind, content, retention_days, created_at, updated_at
		 FROM memories WHERE user_id = 'owner' ORDER BY created_at, rowid LIMIT ?`, limit)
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

// UserMessagesSince mengembalikan pesan pemilik (role user) sejak waktu
// tertentu, terlama dulu — bahan profil orang.
func (s *Store) UserMessagesSince(since time.Time, limit int) ([]string, error) {
	rows, err := s.DB.Query(`SELECT content FROM messages WHERE role = 'user' AND created_at >= ?
		ORDER BY created_at DESC, rowid DESC LIMIT ?`, since.UTC().Format("2006-01-02 15:04:05"), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var c string
		if rows.Scan(&c) == nil {
			out = append([]string{c}, out...)
		}
	}
	return out, rows.Err()
}
