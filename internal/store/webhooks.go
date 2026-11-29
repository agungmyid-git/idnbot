package store

import (
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"time"
)

// Webhook adalah URL rahasia yang memicu agent dari layanan lain.
type Webhook struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	AgentID      string     `json:"agent_id"`
	Prompt       string     `json:"prompt"`
	Notify       bool       `json:"notify"`
	Enabled      bool       `json:"enabled"`
	Calls        int        `json:"calls"`
	LastCalledAt *time.Time `json:"last_called_at"`
	CreatedAt    time.Time  `json:"created_at"`
	tokenHash    string
}

// HashToken mengubah token webhook menjadi hash yang disimpan (token asli
// hanya ditampilkan sekali saat dibuat).
func HashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// TokenMatches membandingkan token dengan hash tersimpan (waktu konstan).
func (w *Webhook) TokenMatches(token string) bool {
	return subtle.ConstantTimeCompare([]byte(HashToken(token)), []byte(w.tokenHash)) == 1
}

const webhookCols = `id, name, agent_id, prompt, token_hash, notify, enabled, calls, last_called_at, created_at`

func scanWebhook(sc interface{ Scan(...any) error }) (*Webhook, error) {
	var w Webhook
	var last sql.NullTime
	if err := sc.Scan(&w.ID, &w.Name, &w.AgentID, &w.Prompt, &w.tokenHash, &w.Notify, &w.Enabled, &w.Calls, &last, &w.CreatedAt); err != nil {
		return nil, err
	}
	if last.Valid {
		w.LastCalledAt = &last.Time
	}
	return &w, nil
}

// CreateWebhook menyimpan webhook baru beserta hash tokennya.
func (s *Store) CreateWebhook(w *Webhook, token string) error {
	_, err := s.DB.Exec(`INSERT INTO webhooks (id, name, agent_id, prompt, token_hash, notify, enabled) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		w.ID, w.Name, w.AgentID, w.Prompt, HashToken(token), w.Notify, w.Enabled)
	return err
}

// GetWebhook mengambil satu webhook.
func (s *Store) GetWebhook(id string) (*Webhook, error) {
	return scanWebhook(s.DB.QueryRow(`SELECT `+webhookCols+` FROM webhooks WHERE id = ?`, id))
}

// ListWebhooks mengembalikan semua webhook.
func (s *Store) ListWebhooks() ([]Webhook, error) {
	rows, err := s.DB.Query(`SELECT ` + webhookCols + ` FROM webhooks ORDER BY created_at, rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Webhook{}
	for rows.Next() {
		w, err := scanWebhook(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *w)
	}
	return out, rows.Err()
}

// UpdateWebhook mengubah nama, agent, instruksi, kabar, dan status.
func (s *Store) UpdateWebhook(w *Webhook) error {
	res, err := s.DB.Exec(`UPDATE webhooks SET name = ?, agent_id = ?, prompt = ?, notify = ?, enabled = ? WHERE id = ?`,
		w.Name, w.AgentID, w.Prompt, w.Notify, w.Enabled, w.ID)
	return mustAffect(res, err)
}

// RotateWebhookToken mengganti token (URL lama langsung tidak berlaku).
func (s *Store) RotateWebhookToken(id, token string) error {
	res, err := s.DB.Exec(`UPDATE webhooks SET token_hash = ? WHERE id = ?`, HashToken(token), id)
	return mustAffect(res, err)
}

// DeleteWebhook menghapus webhook.
func (s *Store) DeleteWebhook(id string) error {
	res, err := s.DB.Exec(`DELETE FROM webhooks WHERE id = ?`, id)
	return mustAffect(res, err)
}

// TouchWebhook mencatat satu panggilan.
func (s *Store) TouchWebhook(id string) {
	s.DB.Exec(`UPDATE webhooks SET calls = calls + 1, last_called_at = CURRENT_TIMESTAMP WHERE id = ?`, id)
}

// CountWebhooks menghitung jumlah webhook.
func (s *Store) CountWebhooks() int {
	var n int
	s.DB.QueryRow(`SELECT COUNT(*) FROM webhooks`).Scan(&n)
	return n
}

func mustAffect(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
