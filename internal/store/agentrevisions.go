package store

import (
	"database/sql"
	"encoding/json"
	"errors"
)

// Asal sebuah revisi agent.
const (
	RevSourceBaseline = "baseline" // keadaan sebelum riwayat mulai dicatat
	RevSourceCreate   = "create"   // agent dibuat
	RevSourceEdit     = "edit"     // diubah dari dashboard
	RevSourceImport   = "import"   // diimpor dari berkas agent
	RevSourceTeam     = "team"     // dipasang/diaktifkan lewat templat tim
	RevSourceRestore  = "restore"  // dipulihkan dari revisi lain
)

// maxAgentRevisions membatasi jumlah revisi per agent (yang terlama dibuang).
const maxAgentRevisions = 50

// AgentRevision adalah salinan utuh konfigurasi agent pada satu saat.
type AgentRevision struct {
	ID        int64    `json:"id"`
	AgentID   string   `json:"agent_id"`
	Source    string   `json:"source"`
	RestoreOf int64    `json:"restore_of,omitempty"` // revisi asal bila Source = restore
	CreatedAt string   `json:"created_at"`
	Agent     Agent    `json:"agent"`
	Changed   []string `json:"changed"` // isian yang berbeda dari revisi sebelumnya
}

// agentConfig adalah bagian agent yang dicatat dalam revisi (tanpa waktu).
type agentConfig struct {
	Name          string   `json:"name"`
	Emoji         string   `json:"emoji"`
	Role          string   `json:"role"`
	Instructions  string   `json:"instructions"`
	Model         string   `json:"model"`
	Skills        []string `json:"skills"`
	Tools         []string `json:"tools"`
	MemoryMode    string   `json:"memory_mode"`
	MonthlyCapIDR int      `json:"monthly_cap_idr"`
	Enabled       bool     `json:"enabled"`
	RestoreOf     int64    `json:"restore_of,omitempty"`
}

func configOf(a Agent) agentConfig {
	norm := func(v []string) []string {
		if v == nil {
			return []string{}
		}
		return v
	}
	return agentConfig{a.Name, a.Emoji, a.Role, a.Instructions, a.Model, norm(a.Skills), norm(a.Tools),
		a.MemoryMode, a.MonthlyCapIDR, a.Enabled, 0}
}

// changedFields mengembalikan nama isian yang berbeda antara dua konfigurasi.
func changedFields(a, b agentConfig) []string {
	out := []string{}
	add := func(diff bool, name string) {
		if diff {
			out = append(out, name)
		}
	}
	add(a.Name != b.Name, "name")
	add(a.Emoji != b.Emoji, "emoji")
	add(a.Role != b.Role, "role")
	add(a.Instructions != b.Instructions, "instructions")
	add(a.Model != b.Model, "model")
	add(joinList(a.Skills) != joinList(b.Skills), "skills")
	add(joinList(a.Tools) != joinList(b.Tools), "tools")
	add(a.MemoryMode != b.MemoryMode, "memory_mode")
	add(a.MonthlyCapIDR != b.MonthlyCapIDR, "monthly_cap_idr")
	add(a.Enabled != b.Enabled, "enabled")
	return out
}

// SaveAgent membuat atau memperbarui agent dan mencatat revisinya (asal
// "edit", atau "create" untuk agent baru).
func (s *Store) SaveAgent(a Agent) error { return s.SaveAgentFrom(a, "") }

// SaveAgentFrom seperti SaveAgent dengan asal revisi tertentu ("" = otomatis:
// create/edit). Revisi baru hanya dicatat bila konfigurasinya berubah.
func (s *Store) SaveAgentFrom(a Agent, source string) error {
	return s.saveAgentRev(a, source, 0)
}

func (s *Store) saveAgentRev(a Agent, source string, restoreOf int64) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	prev, err := scanAgent(tx.QueryRow(`SELECT `+agentCols+` FROM agents WHERE id = ?`, a.ID))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	enabled := 0
	if a.Enabled {
		enabled = 1
	}
	if _, err := tx.Exec(`INSERT INTO agents (id, name, emoji, role, instructions, model, skills, tools, memory_mode, monthly_cap_idr, enabled)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, emoji=excluded.emoji, role=excluded.role,
		  instructions=excluded.instructions, model=excluded.model, skills=excluded.skills, tools=excluded.tools,
		  memory_mode=excluded.memory_mode, monthly_cap_idr=excluded.monthly_cap_idr, enabled=excluded.enabled,
		  updated_at=CURRENT_TIMESTAMP`,
		a.ID, a.Name, a.Emoji, a.Role, a.Instructions, a.Model, joinList(a.Skills), joinList(a.Tools), a.MemoryMode, a.MonthlyCapIDR, enabled); err != nil {
		return err
	}

	cur := configOf(a)
	if prev != nil {
		old := configOf(*prev)
		if len(changedFields(old, cur)) == 0 {
			return tx.Commit() // tidak ada yang berubah: tanpa revisi baru
		}
		// Agent lama yang belum punya riwayat: catat dulu keadaan sebelumnya
		// supaya perubahan pertama pun bisa dibatalkan.
		var n int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM agent_revisions WHERE agent_id = ?`, a.ID).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			if err := insertRevision(tx, a.ID, old, RevSourceBaseline, prev.UpdatedAt); err != nil {
				return err
			}
		}
	}
	if source == "" {
		source = RevSourceEdit
		if prev == nil {
			source = RevSourceCreate
		}
	}
	cur.RestoreOf = restoreOf
	if err := insertRevision(tx, a.ID, cur, source, ""); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM agent_revisions WHERE agent_id = ? AND id NOT IN
		(SELECT id FROM agent_revisions WHERE agent_id = ? ORDER BY id DESC LIMIT ?)`, a.ID, a.ID, maxAgentRevisions); err != nil {
		return err
	}
	return tx.Commit()
}

func insertRevision(tx *sql.Tx, agentID string, c agentConfig, source, at string) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if at != "" {
		_, err = tx.Exec(`INSERT INTO agent_revisions (agent_id, snapshot, source, created_at) VALUES (?, ?, ?, ?)`, agentID, string(b), source, at)
	} else {
		_, err = tx.Exec(`INSERT INTO agent_revisions (agent_id, snapshot, source) VALUES (?, ?, ?)`, agentID, string(b), source)
	}
	return err
}

func revisionAgent(agentID, snapshot string) (Agent, int64, error) {
	var c agentConfig
	if err := json.Unmarshal([]byte(snapshot), &c); err != nil {
		return Agent{}, 0, err
	}
	a := Agent{ID: agentID, Name: c.Name, Emoji: c.Emoji, Role: c.Role, Instructions: c.Instructions, Model: c.Model,
		Skills: c.Skills, Tools: c.Tools, MemoryMode: c.MemoryMode, MonthlyCapIDR: c.MonthlyCapIDR, Enabled: c.Enabled}
	if a.Skills == nil {
		a.Skills = []string{}
	}
	if a.Tools == nil {
		a.Tools = []string{}
	}
	return a, c.RestoreOf, nil
}

// ListAgentRevisions mengembalikan revisi agent, terbaru lebih dulu, beserta
// isian yang berubah dibanding revisi sebelumnya.
func (s *Store) ListAgentRevisions(agentID string) ([]AgentRevision, error) {
	rows, err := s.DB.Query(`SELECT id, snapshot, source, created_at FROM agent_revisions WHERE agent_id = ? ORDER BY id`, agentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	asc := []AgentRevision{}
	for rows.Next() {
		var r AgentRevision
		var snap string
		if err := rows.Scan(&r.ID, &snap, &r.Source, &r.CreatedAt); err != nil {
			return nil, err
		}
		a, restoreOf, err := revisionAgent(agentID, snap)
		if err != nil {
			continue // salinan rusak dilewati, yang lain tetap tampil
		}
		r.AgentID, r.Agent, r.RestoreOf, r.Changed = agentID, a, restoreOf, []string{}
		if n := len(asc); n > 0 {
			r.Changed = changedFields(configOf(asc[n-1].Agent), configOf(a))
		}
		asc = append(asc, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]AgentRevision, len(asc))
	for i, r := range asc {
		out[len(asc)-1-i] = r
	}
	return out, nil
}

// GetAgentRevision mengambil satu revisi milik agent; ErrNoRows bila tidak ada.
func (s *Store) GetAgentRevision(agentID string, revID int64) (*AgentRevision, error) {
	var r AgentRevision
	var snap string
	err := s.DB.QueryRow(`SELECT id, snapshot, source, created_at FROM agent_revisions WHERE agent_id = ? AND id = ?`, agentID, revID).
		Scan(&r.ID, &snap, &r.Source, &r.CreatedAt)
	if err != nil {
		return nil, err
	}
	a, restoreOf, err := revisionAgent(agentID, snap)
	if err != nil {
		return nil, err
	}
	r.AgentID, r.Agent, r.RestoreOf, r.Changed = agentID, a, restoreOf, []string{}
	return &r, nil
}

// RestoreAgentRevision menyimpan konfigurasi a (hasil revisi revID yang sudah
// diperiksa pemanggil) sebagai versi terbaru agent, dengan asal "restore".
func (s *Store) RestoreAgentRevision(a Agent, revID int64) error {
	return s.saveAgentRev(a, RevSourceRestore, revID)
}
