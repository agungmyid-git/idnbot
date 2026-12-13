package store

import (
	"strings"
)

// TeamWork adalah satu pekerjaan tim: tugas induk beserta bagian-bagian yang
// dibagikan ke agent lain (lewat ask_agent atau delegate).
type TeamWork struct {
	ParentID    string     `json:"parent_id"`
	ParentAgent string     `json:"parent_agent"`
	Prompt      string     `json:"prompt"`
	State       string     `json:"state"`
	UpdatedAt   string     `json:"updated_at"`
	Parts       []TeamPart `json:"parts"`
}

// TeamPart adalah satu bagian pekerjaan yang dikerjakan seorang agent.
type TeamPart struct {
	ID        string `json:"id"`
	Agent     string `json:"agent"`
	Prompt    string `json:"prompt"`
	State     string `json:"state"`
	Result    string `json:"result,omitempty"`
	Error     string `json:"error,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	// Mail: pesan latar (message_agent) — pengirim tidak menunggu.
	Mail bool `json:"mail,omitempty"`
}

// TeamBoard mengembalikan pekerjaan tim terbaru (paling baru dulu): tugas
// induk yang membagikan pekerjaan ke agent lain, dengan status tiap bagian.
// Tidak butuh tabel sendiri — dibaca dari tasks (session_id "ask:<induk>").
func (s *Store) TeamBoard(limit int) ([]TeamWork, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.DB.Query(
		`SELECT c.id, c.session_id, c.agent_id, c.prompt, c.state, c.result, c.error, c.created_at, c.updated_at,
		   EXISTS(SELECT 1 FROM agent_mail m WHERE m.task_id = c.id)
		 FROM tasks c
		 WHERE c.session_id IN (
		   SELECT session_id FROM tasks WHERE session_id LIKE 'ask:%'
		   GROUP BY session_id ORDER BY MAX(created_at) DESC, MAX(rowid) DESC LIMIT ?)
		 ORDER BY c.created_at, c.rowid`, limit)
	if err != nil {
		return nil, err
	}
	var order []string
	byParent := map[string]*TeamWork{}
	for rows.Next() {
		var p TeamPart
		var sid string
		if err := rows.Scan(&p.ID, &sid, &p.Agent, &p.Prompt, &p.State, &p.Result, &p.Error, &p.CreatedAt, &p.UpdatedAt, &p.Mail); err != nil {
			rows.Close()
			return nil, err
		}
		if p.Agent == "" {
			p.Agent = DefaultAgentID
		}
		p.Prompt = clip(stripDelegateHeader(p.Prompt), 240)
		p.Result = clip(p.Result, 600)
		parent := strings.TrimPrefix(sid, "ask:")
		w := byParent[parent]
		if w == nil {
			w = &TeamWork{ParentID: parent}
			byParent[parent] = w
			order = append(order, parent)
		}
		w.Parts = append(w.Parts, p)
	}
	rows.Close() // satu koneksi SQLite: tutup sebelum query berikutnya
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]TeamWork, 0, len(order))
	for i := len(order) - 1; i >= 0; i-- {
		w := byParent[order[i]]
		w.ParentAgent = DefaultAgentID
		if t, err := s.GetTask(w.ParentID); err == nil {
			w.Prompt = clip(t.Prompt, 240)
			w.State = t.State
			w.UpdatedAt = t.UpdatedAt
			w.ParentAgent = s.TaskAgent(t.ID)
		}
		out = append(out, *w)
	}
	return out, nil
}

// GoalContextMarker mengawali konteks tujuan besar yang disisipkan agent ke
// instruksi untuk agent lain (lihat agent.goalContext).
const GoalContextMarker = "\n\nKonteks (untuk memahami tujuan besarnya"

// stripDelegateHeader membuang awalan "[Tugas dari agent X] " /
// "[Pertanyaan dari agent X] " dan kalimat penutup instruksi delegasi.
func stripDelegateHeader(p string) string {
	if i := strings.Index(p, GoalContextMarker); i > 0 {
		p = p[:i] // konteks tujuan besar bukan bagian instruksinya
	}
	if strings.HasPrefix(p, "[") {
		if i := strings.Index(p, "] "); i > 0 && i < 80 {
			p = p[i+2:]
		}
	}
	if i := strings.LastIndex(p, "\n\n"); i > 0 {
		p = p[:i]
	}
	return strings.TrimSpace(p)
}
