package store

import (
	"fmt"
	"time"
)

// AgentActivity adalah keadaan kerja satu agent saat ini.
type AgentActivity struct {
	Status     string `json:"status"` // working | waiting | idle | off
	Running    int    `json:"running"`
	Waiting    int    `json:"waiting"`
	LastActive string `json:"last_active,omitempty"`
}

// AgentActivities mengembalikan keadaan kerja tiap agent (berdasarkan task).
func (s *Store) AgentActivities() (map[string]AgentActivity, error) {
	rows, err := s.DB.Query(`SELECT agent_id,
		COALESCE(SUM(CASE WHEN state IN (?, ?) THEN 1 END), 0),
		COALESCE(SUM(CASE WHEN state = ? THEN 1 END), 0),
		MAX(updated_at)
		FROM tasks GROUP BY agent_id`, StateRunning, StateQueued, StateWaitingApproval)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]AgentActivity{}
	for rows.Next() {
		var id string
		var a AgentActivity
		if err := rows.Scan(&id, &a.Running, &a.Waiting, &a.LastActive); err != nil {
			return nil, err
		}
		a.Status = "idle"
		switch {
		case a.Running > 0:
			a.Status = "working"
		case a.Waiting > 0:
			a.Status = "waiting"
		}
		out[id] = a
	}
	return out, rows.Err()
}

// AgentTask adalah satu tugas agent beserta biaya & modelnya.
type AgentTask struct {
	ID           string `json:"id"`
	SessionID    string `json:"session_id"`
	Prompt       string `json:"prompt"`
	State        string `json:"state"`
	Error        string `json:"error,omitempty"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
	CostIDR      int    `json:"cost_idr"`
	InputTokens  int    `json:"input_tokens"`
	OutputTokens int    `json:"output_tokens"`
	Calls        int    `json:"calls"`
	Model        string `json:"model,omitempty"`
}

// AgentTasks mengembalikan tugas terbaru agent (terbaru dulu).
func (s *Store) AgentTasks(agentID string, limit int) ([]AgentTask, error) {
	rows, err := s.DB.Query(`SELECT t.id, t.session_id, t.prompt, t.state, t.error, t.created_at, t.updated_at,
		COALESCE(SUM(c.cost_idr),0), COALESCE(SUM(c.input_tokens),0), COALESCE(SUM(c.output_tokens),0), COUNT(c.id),
		COALESCE(MAX(c.model), '')
		FROM tasks t LEFT JOIN cost_records c ON c.task_id = t.id
		WHERE t.agent_id = ? GROUP BY t.id ORDER BY t.created_at DESC, t.rowid DESC LIMIT ?`, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AgentTask{}
	for rows.Next() {
		var t AgentTask
		if err := rows.Scan(&t.ID, &t.SessionID, &t.Prompt, &t.State, &t.Error, &t.CreatedAt, &t.UpdatedAt,
			&t.CostIDR, &t.InputTokens, &t.OutputTokens, &t.Calls, &t.Model); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// AgentUsage merinci pemakaian satu agent sejak from: per hari (tanggal lokal
// zona from, termasuk hari kosong sampai to) dan per model.
func (s *Store) AgentUsage(agentID string, from, to time.Time) (daily, models []UsageRow, totals UsageTotals, err error) {
	loc := from.Location()
	from = time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, loc)
	to = time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, loc)
	_, off := from.Zone()
	day := fmt.Sprintf("date(c.created_at, '%+d seconds')", off)
	lo := from.UTC().Format("2006-01-02 15:04:05")
	hi := to.AddDate(0, 0, 1).UTC().Format("2006-01-02 15:04:05")
	const base = ` FROM cost_records c JOIN tasks t ON t.id = c.task_id WHERE t.agent_id = ? AND c.created_at >= ? AND c.created_at < ?`
	sums := `COUNT(*), COALESCE(SUM(c.input_tokens),0), COALESCE(SUM(c.output_tokens),0), COALESCE(SUM(c.cost_idr),0)`
	if err = s.DB.QueryRow(`SELECT `+sums+base, agentID, lo, hi).Scan(&totals.Requests, &totals.InputTokens, &totals.OutputTokens, &totals.CostIDR); err != nil {
		return
	}
	scan := func(q string) ([]UsageRow, error) {
		rows, err := s.DB.Query(q, agentID, lo, hi)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []UsageRow{}
		for rows.Next() {
			var r UsageRow
			if err := rows.Scan(&r.Key, &r.Extra, &r.Requests, &r.InputTokens, &r.OutputTokens, &r.CostIDR); err != nil {
				return nil, err
			}
			out = append(out, r)
		}
		return out, rows.Err()
	}
	days, err := scan(`SELECT ` + day + `, '', ` + sums + base + ` GROUP BY 1 ORDER BY 1`)
	if err != nil {
		return
	}
	by := map[string]UsageRow{}
	for _, d := range days {
		by[d.Key] = d
	}
	daily = []UsageRow{}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		k := d.Format("2006-01-02")
		r, ok := by[k]
		if !ok {
			r = UsageRow{Key: k}
		}
		daily = append(daily, r)
	}
	models, err = scan(`SELECT c.model, MIN(c.provider), ` + sums + base + ` GROUP BY c.model ORDER BY 6 DESC`)
	return
}

// ListMemoriesOf mengembalikan memori milik satu pemilik (mis. "agent:penulis").
func (s *Store) ListMemoriesOf(userID string, limit int) ([]Memory, error) {
	rows, err := s.DB.Query(`SELECT id, user_id, kind, content, retention_days, created_at, updated_at
		FROM memories WHERE user_id = ? ORDER BY created_at DESC, rowid DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Memory{}
	for rows.Next() {
		var m Memory
		if err := rows.Scan(&m.ID, &m.UserID, &m.Kind, &m.Content, &m.RetentionDays, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
