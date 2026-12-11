package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
)

// DefaultAgentID adalah agent utama (selalu ada, tidak dapat dihapus).
const DefaultAgentID = "idnbot"

// Mode memori agent.
const (
	MemoryShared  = "shared"  // membaca & menyimpan ke memori utama
	MemoryPrivate = "private" // membaca memori utama + miliknya; menyimpan ke miliknya
	MemoryOff     = "off"     // tanpa memori
)

// Agent adalah satu anggota tim: persona, model, skill, tool, memori, dan
// plafon biayanya sendiri.
type Agent struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Emoji         string   `json:"emoji"`
	Role          string   `json:"role"`
	Instructions  string   `json:"instructions"`
	Model         string   `json:"model"`  // "" = otomatis (tier); "penyedia/model" = dipatok
	Skills        []string `json:"skills"` // kosong = semua skill aktif
	Tools         []string `json:"tools"`  // kosong = semua tool
	MemoryMode    string   `json:"memory_mode"`
	MonthlyCapIDR int      `json:"monthly_cap_idr"` // 0 = hanya plafon global
	Enabled       bool     `json:"enabled"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
}

// MemoryScope mengembalikan pemilik memori yang dibaca dan tujuan simpan.
func (a *Agent) MemoryScope() (read []string, write string, off bool) {
	switch a.MemoryMode {
	case MemoryOff:
		return nil, "", true
	case MemoryPrivate:
		own := "agent:" + a.ID
		return []string{"owner", own}, own, false
	}
	return []string{"owner"}, "owner", false
}

func joinList(v []string) string {
	if len(v) == 0 {
		return ""
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func splitList(s string) []string {
	out := []string{}
	if s != "" {
		_ = json.Unmarshal([]byte(s), &out)
	}
	return out
}

const agentCols = `id, name, emoji, role, instructions, model, skills, tools, memory_mode, monthly_cap_idr, enabled, created_at, updated_at`

func scanAgent(sc interface{ Scan(...any) error }) (*Agent, error) {
	var a Agent
	var skills, tools string
	var enabled int
	if err := sc.Scan(&a.ID, &a.Name, &a.Emoji, &a.Role, &a.Instructions, &a.Model, &skills, &tools,
		&a.MemoryMode, &a.MonthlyCapIDR, &enabled, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return nil, err
	}
	a.Skills, a.Tools, a.Enabled = splitList(skills), splitList(tools), enabled == 1
	return &a, nil
}

// ListAgents mengembalikan semua agent; agent utama selalu pertama.
func (s *Store) ListAgents() ([]Agent, error) {
	rows, err := s.DB.Query(`SELECT ` + agentCols + ` FROM agents ORDER BY id != 'idnbot', created_at, rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Agent{}
	for rows.Next() {
		a, err := scanAgent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

// GetAgent mengambil agent; ErrNoRows bila tidak ada.
func (s *Store) GetAgent(id string) (*Agent, error) {
	return scanAgent(s.DB.QueryRow(`SELECT `+agentCols+` FROM agents WHERE id = ?`, id))
}

// SaveAgent membuat atau memperbarui agent.
func (s *Store) SaveAgent(a Agent) error {
	enabled := 0
	if a.Enabled {
		enabled = 1
	}
	_, err := s.DB.Exec(`INSERT INTO agents (id, name, emoji, role, instructions, model, skills, tools, memory_mode, monthly_cap_idr, enabled)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, emoji=excluded.emoji, role=excluded.role,
		  instructions=excluded.instructions, model=excluded.model, skills=excluded.skills, tools=excluded.tools,
		  memory_mode=excluded.memory_mode, monthly_cap_idr=excluded.monthly_cap_idr, enabled=excluded.enabled,
		  updated_at=CURRENT_TIMESTAMP`,
		a.ID, a.Name, a.Emoji, a.Role, a.Instructions, a.Model, joinList(a.Skills), joinList(a.Tools), a.MemoryMode, a.MonthlyCapIDR, enabled)
	return err
}

// DeleteAgent menghapus agent (bukan agent utama). Riwayat chat & biaya
// tetap tersimpan.
func (s *Store) DeleteAgent(id string) error {
	if id == DefaultAgentID {
		return errors.New("agent utama tidak dapat dihapus")
	}
	res, err := s.DB.Exec(`DELETE FROM agents WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// AgentUsage adalah ringkasan pemakaian satu agent.
type AgentUsage struct {
	MonthIDR   int `json:"month_idr"`
	TotalIDR   int `json:"total_idr"`
	MonthTasks int `json:"month_tasks"`
	TotalTasks int `json:"total_tasks"`
}

// AgentUsageSince menghitung biaya & jumlah task per agent (bulan ini dan
// sepanjang waktu).
func (s *Store) AgentUsageSince(monthStart time.Time) (map[string]AgentUsage, error) {
	since := monthStart.UTC().Format("2006-01-02 15:04:05")
	out := map[string]AgentUsage{}
	rows, err := s.DB.Query(`SELECT t.agent_id,
		  COALESCE(SUM(CASE WHEN c.created_at >= ? THEN c.cost_idr END), 0), COALESCE(SUM(c.cost_idr), 0)
		FROM cost_records c JOIN tasks t ON t.id = c.task_id GROUP BY t.agent_id`, since)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		var u AgentUsage
		if err := rows.Scan(&id, &u.MonthIDR, &u.TotalIDR); err != nil {
			rows.Close()
			return nil, err
		}
		out[id] = u
	}
	rows.Close()
	rows, err = s.DB.Query(`SELECT agent_id, COALESCE(SUM(CASE WHEN created_at >= ? THEN 1 END), 0), COUNT(*) FROM tasks GROUP BY agent_id`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var m, t int
		if err := rows.Scan(&id, &m, &t); err != nil {
			return nil, err
		}
		u := out[id]
		u.MonthTasks, u.TotalTasks = m, t
		out[id] = u
	}
	return out, rows.Err()
}

// SetTaskAgent menandai agent yang mengerjakan task.
func (s *Store) SetTaskAgent(taskID, agentID string) error {
	_, err := s.DB.Exec(`UPDATE tasks SET agent_id = ? WHERE id = ?`, agentID, taskID)
	return err
}

// TaskAgent mengembalikan agent pengerja task (agent utama bila kosong).
func (s *Store) TaskAgent(taskID string) string {
	var id string
	if err := s.DB.QueryRow(`SELECT agent_id FROM tasks WHERE id = ?`, taskID).Scan(&id); err != nil || id == "" {
		return DefaultAgentID
	}
	return id
}

// AddAgentMessage menyimpan balasan dari agent tertentu.
func (s *Store) AddAgentMessage(id, sessionID, agentID, content string) error {
	_, err := s.DB.Exec(`INSERT INTO messages (id, session_id, role, content, agent_id) VALUES (?, ?, 'assistant', ?, ?)`,
		id, sessionID, content, agentID)
	return err
}

// SessionInfo adalah jenis percakapan: langsung dengan satu agent, atau grup.
type SessionInfo struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"` // direct | group
	AgentID string   `json:"agent_id"`
	Members []string `json:"members"`
	Title   string   `json:"title"`
	// Lead adalah pemimpin grup (kosong = semua anggota menjawab bergiliran).
	// Dengan pemimpin: hanya pemimpin yang menjawab pesan tanpa @sebutan,
	// dan boleh membagi kerja ke anggota grup.
	Lead string `json:"lead,omitempty"`
}

// GetSessionInfo membaca jenis sesi; sesi tak dikenal = langsung dengan agent utama.
func (s *Store) GetSessionInfo(id string) SessionInfo {
	info := SessionInfo{ID: id, Kind: "direct", AgentID: DefaultAgentID, Members: []string{}}
	var members string
	if err := s.DB.QueryRow(`SELECT kind, agent_id, members, title, lead FROM sessions WHERE id = ?`, id).
		Scan(&info.Kind, &info.AgentID, &members, &info.Title, &info.Lead); err == nil {
		info.Members = splitList(members)
	}
	if info.AgentID == "" {
		info.AgentID = DefaultAgentID
	}
	return info
}

// ConfigureSession mengatur agent / grup sebuah sesi (dibuat bila belum ada).
func (s *Store) ConfigureSession(info SessionInfo, channel string) error {
	if info.Kind == "" {
		info.Kind = "direct"
	}
	_, err := s.DB.Exec(`INSERT INTO sessions (id, channel, kind, agent_id, members, title, lead) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET kind=excluded.kind, agent_id=excluded.agent_id, members=excluded.members, title=excluded.title, lead=excluded.lead`,
		info.ID, channel, info.Kind, info.AgentID, joinList(info.Members), strings.TrimSpace(info.Title), info.Lead)
	return err
}

// AgentCostSince menjumlahkan biaya task milik agent sejak waktu tertentu.
func (s *Store) AgentCostSince(agentID string, since time.Time) (int, error) {
	var total int
	err := s.DB.QueryRow(`SELECT COALESCE(SUM(c.cost_idr), 0) FROM cost_records c JOIN tasks t ON t.id = c.task_id
		WHERE t.agent_id = ? AND c.created_at >= ?`, agentID, since.UTC().Format("2006-01-02 15:04:05")).Scan(&total)
	return total, err
}

// IsMember melaporkan apakah agent termasuk anggota grup ini.
func (i SessionInfo) IsMember(agentID string) bool {
	for _, m := range i.Members {
		if m == agentID {
			return true
		}
	}
	return false
}

// SetSessionAgent mengganti agent percakapan langsung (serah-terima).
func (s *Store) SetSessionAgent(sessionID, agentID string) error {
	_, err := s.DB.Exec(`UPDATE sessions SET agent_id = ? WHERE id = ? AND kind = 'direct'`, agentID, sessionID)
	return err
}

// MentionsEveryone melaporkan apakah pesan memanggil semua anggota grup
// (@semua / @everyone / @all).
func MentionsEveryone(text string) bool {
	for _, m := range mentionRe.FindAllStringSubmatch(text, -1) {
		switch strings.ToLower(m[1]) {
		case "semua", "everyone", "all":
			return true
		}
	}
	return false
}

var mentionRe = regexp.MustCompile(`(?i)(?:^|[\s(])@([\p{L}0-9][\p{L}0-9_-]{0,40})`)

// MentionedAgents mengembalikan agent aktif yang disebut dengan @id atau
// @nama (tanpa spasi, tidak peka huruf besar) di teks, berurutan & unik.
func MentionedAgents(text string, list []Agent) []Agent {
	var out []Agent
	seen := map[string]bool{}
	for _, m := range mentionRe.FindAllStringSubmatch(text, -1) {
		key := strings.ToLower(m[1])
		for _, a := range list {
			if !a.Enabled || seen[a.ID] {
				continue
			}
			nameKey := strings.ToLower(strings.ReplaceAll(a.Name, " ", ""))
			if key == a.ID || key == nameKey {
				out = append(out, a)
				seen[a.ID] = true
				break
			}
		}
	}
	return out
}
