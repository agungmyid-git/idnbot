package store

import (
	"database/sql"
	"errors"
)

// MessageHit adalah satu hasil pencarian obrolan.
type MessageHit struct {
	MessageID string `json:"message_id"`
	SessionID string `json:"session_id"`
	Role      string `json:"role"`
	AgentID   string `json:"agent_id"`
	Snippet   string `json:"snippet"` // cuplikan dengan penanda [[...]] di sekitar kata yang cocok
	CreatedAt string `json:"created_at"`
	Channel   string `json:"channel"`
	Title     string `json:"title"`
}

// SearchMessages mencari di semua obrolan (terbaru & paling relevan dulu).
func (s *Store) SearchMessages(query string, limit int) ([]MessageHit, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.DB.Query(`SELECT m.id, m.session_id, m.role, m.agent_id,
		snippet(messages_fts, 0, '[[', ']]', '…', 18), m.created_at,
		COALESCE(se.channel, ''), COALESCE(se.title, '')
		FROM messages_fts f JOIN messages m ON m.rowid = f.rowid
		LEFT JOIN sessions se ON se.id = m.session_id
		WHERE messages_fts MATCH ? ORDER BY rank, m.created_at DESC LIMIT ?`, quoteFTS(query), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MessageHit{}
	for rows.Next() {
		var h MessageHit
		if err := rows.Scan(&h.MessageID, &h.SessionID, &h.Role, &h.AgentID, &h.Snippet, &h.CreatedAt, &h.Channel, &h.Title); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// SessionSummary mengembalikan ringkasan percakapan lama sebuah sesi dan
// urutan pesan terakhir yang sudah diringkas (0 = belum ada ringkasan).
func (s *Store) SessionSummary(sessionID string) (string, int64) {
	var sum string
	var upto int64
	err := s.DB.QueryRow(`SELECT summary, upto_seq FROM session_summaries WHERE session_id = ?`, sessionID).Scan(&sum, &upto)
	if errors.Is(err, sql.ErrNoRows) || err != nil {
		return "", 0
	}
	return sum, upto
}

// SetSessionSummary menyimpan ringkasan sesi sampai pesan dengan urutan upto.
func (s *Store) SetSessionSummary(sessionID, summary string, upto int64) error {
	_, err := s.DB.Exec(`INSERT INTO session_summaries (session_id, summary, upto_seq, updated_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(session_id) DO UPDATE SET summary = excluded.summary, upto_seq = excluded.upto_seq, updated_at = CURRENT_TIMESTAMP`,
		sessionID, summary, upto)
	return err
}
