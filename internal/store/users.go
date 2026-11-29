package store

import (
	"database/sql"
	"time"
)

// GuestMemoryOwner adalah pemilik memori seorang tamu (pengguna lain).
func GuestMemoryOwner(user string) string { return "user:" + user }

// SetTaskUser menandai tugas milik pengguna lain ("" = pemilik).
func (s *Store) SetTaskUser(taskID, user string) error {
	_, err := s.DB.Exec(`UPDATE tasks SET user_id = ? WHERE id = ?`, user, taskID)
	return err
}

// TaskUser mengembalikan pengguna lain pemilik tugas ("" = pemilik IDNBot).
func (s *Store) TaskUser(taskID string) string {
	var u string
	s.DB.QueryRow(`SELECT user_id FROM tasks WHERE id = ?`, taskID).Scan(&u)
	return u
}

// UserCostSince menjumlahkan biaya tugas milik seorang tamu sejak waktu tertentu.
func (s *Store) UserCostSince(user string, since time.Time) int {
	var n sql.NullInt64
	s.DB.QueryRow(`SELECT SUM(c.cost_idr) FROM cost_records c JOIN tasks t ON t.id = c.task_id
		WHERE t.user_id = ? AND c.created_at >= ?`, user, since.UTC().Format("2006-01-02 15:04:05")).Scan(&n)
	return int(n.Int64)
}

// GuestUsage adalah pemakaian seorang tamu.
type GuestUsage struct {
	User    string `json:"user"`
	Tasks   int    `json:"tasks"`
	CostIDR int    `json:"cost_idr"`
}

// GuestUsageBetween meringkas pemakaian semua tamu dalam rentang waktu.
func (s *Store) GuestUsageBetween(from, to time.Time) []GuestUsage {
	f, t := from.UTC().Format("2006-01-02 15:04:05"), to.UTC().Format("2006-01-02 15:04:05")
	rows, err := s.DB.Query(`SELECT t.user_id, COUNT(DISTINCT t.id), COALESCE(SUM(c.cost_idr), 0)
		FROM tasks t LEFT JOIN cost_records c ON c.task_id = t.id
		WHERE t.user_id != '' AND t.created_at >= ? AND t.created_at < ?
		GROUP BY t.user_id ORDER BY 3 DESC`, f, t)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []GuestUsage
	for rows.Next() {
		var g GuestUsage
		if rows.Scan(&g.User, &g.Tasks, &g.CostIDR) == nil {
			out = append(out, g)
		}
	}
	return out
}
