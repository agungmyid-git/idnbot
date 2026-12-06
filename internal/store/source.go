package store

import "strings"

// Asal pemakaian model: untuk apa sebuah task atau panggilan model dipakai.
// Kunci ini ditampilkan di menu Pemakaian (label ada di dashboard).
const (
	SourceTelegram = "telegram"
	SourceWhatsApp = "whatsapp"
	SourceChat     = "chat"     // chat dashboard / API
	SourceGuest    = "guest"    // pengguna tamu
	SourceEval     = "eval"     // evaluasi otomatis (pertanyaan uji bawaan)
	SourceBench    = "bench"    // uji banding model
	SourceSchedule = "schedule" // jadwal
	SourceMission  = "mission"
	SourceWebhook  = "webhook"
	SourceAsk      = "ask"     // agent bertanya ke agent lain
	SourceSummary  = "summary" // ringkasan obrolan otomatis
	SourceLearn    = "learn"   // belajar dari pengalaman
	SourceEvolve   = "evolve"  // usulan skill mingguan
	SourceDraft    = "agent-draft"
	SourceTidy     = "tidy" // rapikan memori
	SourceOther    = "other"
)

// TaskSource menentukan asal sebuah task dari session-nya.
func TaskSource(sessionID, userID string) string {
	switch {
	case userID != "":
		return SourceGuest
	case strings.HasPrefix(sessionID, "tg:"):
		return SourceTelegram
	case strings.HasPrefix(sessionID, "wa:"):
		return SourceWhatsApp
	case strings.HasPrefix(sessionID, "eval:"):
		return SourceEval
	case strings.HasPrefix(sessionID, "bench"):
		return SourceBench
	case sessionID == "scheduler":
		return SourceSchedule
	case strings.HasPrefix(sessionID, "mission:"):
		return SourceMission
	case strings.HasPrefix(sessionID, "hook:"):
		return SourceWebhook
	case strings.HasPrefix(sessionID, "ask:"):
		return SourceAsk
	}
	return SourceChat
}

// CostSource menentukan asal satu catatan biaya. Panggilan model di luar
// task memakai kunci khusus sebagai task_id (summary:, learn:, evolve:, …).
func CostSource(costTaskID string, task *Task, userID string) string {
	if task != nil {
		return TaskSource(task.SessionID, userID)
	}
	switch {
	case strings.HasPrefix(costTaskID, "summary:"):
		return SourceSummary
	case strings.HasPrefix(costTaskID, "learn:"):
		return SourceLearn
	case strings.HasPrefix(costTaskID, "evolve:"):
		return SourceEvolve
	case costTaskID == "agent-draft":
		return SourceDraft
	case costTaskID == "memory-tidy":
		return SourceTidy
	case strings.HasPrefix(costTaskID, "mis_"):
		return SourceMission
	}
	return SourceOther
}

// sourceSQL adalah padanan SQL dari CostSource (c = cost_records,
// t = tasks LEFT JOIN). Urutan cabang harus sama dengan fungsi Go di atas.
const sourceSQL = `CASE
	WHEN t.id IS NOT NULL THEN CASE
		WHEN COALESCE(t.user_id,'') <> '' THEN 'guest'
		WHEN t.session_id LIKE 'tg:%' THEN 'telegram'
		WHEN t.session_id LIKE 'wa:%' THEN 'whatsapp'
		WHEN t.session_id LIKE 'eval:%' THEN 'eval'
		WHEN t.session_id LIKE 'bench%' THEN 'bench'
		WHEN t.session_id = 'scheduler' THEN 'schedule'
		WHEN t.session_id LIKE 'mission:%' THEN 'mission'
		WHEN t.session_id LIKE 'hook:%' THEN 'webhook'
		WHEN t.session_id LIKE 'ask:%' THEN 'ask'
		ELSE 'chat' END
	WHEN c.task_id LIKE 'summary:%' THEN 'summary'
	WHEN c.task_id LIKE 'learn:%' THEN 'learn'
	WHEN c.task_id LIKE 'evolve:%' THEN 'evolve'
	WHEN c.task_id = 'agent-draft' THEN 'agent-draft'
	WHEN c.task_id = 'memory-tidy' THEN 'tidy'
	WHEN c.task_id LIKE 'mis\_%' ESCAPE '\' THEN 'mission'
	ELSE 'other' END`

// CostDetail adalah catatan biaya beserta asal dan perintah task-nya.
type CostDetail struct {
	CostRecord
	Source    string `json:"source"`
	Prompt    string `json:"prompt,omitempty"`
	AgentID   string `json:"agent_id,omitempty"`
	SessionID string `json:"session_id,omitempty"`
}

// TaskDetail adalah task beserta asal, agent, dan biayanya.
type TaskDetail struct {
	Task
	Source  string `json:"source"`
	AgentID string `json:"agent_id"`
	CostIDR int    `json:"cost_idr"`
	Tokens  int    `json:"tokens"`
	Calls   int    `json:"calls"`
}

// ListTaskDetails mengembalikan task terbaru beserta asal & biayanya
// (satu kueri, tanpa N+1).
func (s *Store) ListTaskDetails(limit int) ([]TaskDetail, error) {
	rows, err := s.DB.Query(`SELECT t.id, t.session_id, t.prompt, t.state, t.tier, t.result, t.error, t.context,
		t.created_at, t.updated_at, COALESCE(t.user_id,''), COALESCE(t.agent_id,''),
		COALESCE(SUM(c.cost_idr),0), COALESCE(SUM(c.input_tokens + c.output_tokens),0), COUNT(c.id)
		FROM tasks t LEFT JOIN cost_records c ON c.task_id = t.id
		GROUP BY t.id ORDER BY t.created_at DESC, t.rowid DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TaskDetail{}
	for rows.Next() {
		var d TaskDetail
		var user string
		if err := rows.Scan(&d.ID, &d.SessionID, &d.Prompt, &d.State, &d.Tier, &d.Result, &d.Error, &d.Context,
			&d.CreatedAt, &d.UpdatedAt, &user, &d.AgentID, &d.CostIDR, &d.Tokens, &d.Calls); err != nil {
			return nil, err
		}
		d.Source = TaskSource(d.SessionID, user)
		out = append(out, d)
	}
	return out, rows.Err()
}

// ListCostDetails mengembalikan catatan biaya terbaru beserta asalnya.
// taskID tidak kosong membatasi ke satu task.
func (s *Store) ListCostDetails(limit int, taskID string) ([]CostDetail, error) {
	q := `SELECT c.id, c.task_id, c.provider, c.tier, c.model, c.input_tokens, c.output_tokens, c.cost_idr, c.created_at,
		` + sourceSQL + `, COALESCE(t.prompt,''), COALESCE(t.agent_id,''), COALESCE(t.session_id,'')
		FROM cost_records c LEFT JOIN tasks t ON t.id = c.task_id`
	args := []any{}
	if taskID != "" {
		q += ` WHERE c.task_id = ?`
		args = append(args, taskID)
	}
	q += ` ORDER BY c.created_at DESC, c.rowid DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CostDetail{}
	for rows.Next() {
		var d CostDetail
		if err := rows.Scan(&d.ID, &d.TaskID, &d.Provider, &d.Tier, &d.Model, &d.InputTokens, &d.OutputTokens, &d.CostIDR, &d.CreatedAt,
			&d.Source, &d.Prompt, &d.AgentID, &d.SessionID); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
