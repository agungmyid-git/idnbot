package store

import "errors"

// Aturan persetujuan tool yang dipilih pemilik. Tanpa aturan = bawaan:
// tool risiko rendah otomatis, risiko menengah/tinggi tanya dulu.
const (
	ToolAsk  = "ask"  // selalu minta persetujuan
	ToolAuto = "auto" // jalan tanpa bertanya ("setujui selalu")
	ToolOff  = "off"  // dimatikan: tidak ditawarkan ke model
)

// ErrToolRule berarti mode aturan tidak dikenal.
var ErrToolRule = errors.New("mode aturan tool tidak dikenal")

// ToolRules mengembalikan semua aturan tool (nama → mode).
func (s *Store) ToolRules() map[string]string {
	out := map[string]string{}
	rows, err := s.DB.Query(`SELECT tool, mode FROM tool_rules`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var t, m string
		if rows.Scan(&t, &m) == nil {
			out[t] = m
		}
	}
	return out
}

// ToolRule mengembalikan aturan satu tool ("" = bawaan).
func (s *Store) ToolRule(tool string) string {
	var m string
	s.DB.QueryRow(`SELECT mode FROM tool_rules WHERE tool = ?`, tool).Scan(&m)
	return m
}

// SetToolRule menyimpan aturan; mode "" mengembalikan ke bawaan.
func (s *Store) SetToolRule(tool, mode string) error {
	switch mode {
	case "":
		_, err := s.DB.Exec(`DELETE FROM tool_rules WHERE tool = ?`, tool)
		return err
	case ToolAsk, ToolAuto, ToolOff:
		_, err := s.DB.Exec(`INSERT INTO tool_rules (tool, mode) VALUES (?, ?)
			ON CONFLICT(tool) DO UPDATE SET mode = excluded.mode, updated_at = CURRENT_TIMESTAMP`, tool, mode)
		return err
	}
	return ErrToolRule
}
