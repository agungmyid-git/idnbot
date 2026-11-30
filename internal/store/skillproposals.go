package store

// SkillProposal adalah draf skill yang disusun agen dari pola permintaan
// pengguna (evolusi terkendali, Thread 07). Draf tidak aktif sampai
// pemilik menyetujuinya.
//
// status: pending, approved (berkas skill ditulis + aktif), rejected,
// reverted (disetujui lalu dinonaktifkan pemilik).
type SkillProposal struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Content   string `json:"content"`
	Rationale string `json:"rationale"`
	Status    string `json:"status"`
	DecidedBy string `json:"decided_by,omitempty"`
	Path      string `json:"path,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	// Kind: "new" (skill baru), "update" (perbaikan skill di folder skill),
	// atau "override" (perbaikan skill bawaan → berkas penimpa).
	Kind string `json:"kind"`
	// Previous: isi skill sebelum diperbaiki (untuk dibatalkan).
	Previous string `json:"-"`
	// SourceTask: tugas asal pelajaran ("" = dari pola permintaan).
	SourceTask string `json:"source_task,omitempty"`
}

const skillProposalCols = `id, name, content, rationale, status, decided_by, path, created_at, updated_at, kind, previous, source_task`

func scanSkillProposal(sc interface{ Scan(...any) error }) (*SkillProposal, error) {
	var p SkillProposal
	err := sc.Scan(&p.ID, &p.Name, &p.Content, &p.Rationale, &p.Status, &p.DecidedBy, &p.Path, &p.CreatedAt, &p.UpdatedAt, &p.Kind, &p.Previous, &p.SourceTask)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreateSkillProposal menyimpan draf skill baru (status pending).
func (s *Store) CreateSkillProposal(id, name, content, rationale string) error {
	_, err := s.DB.Exec(
		`INSERT INTO skill_proposals (id, name, content, rationale) VALUES (?, ?, ?, ?)`,
		id, name, content, rationale,
	)
	return err
}

// GetSkillProposal mengambil satu draf.
func (s *Store) GetSkillProposal(id string) (*SkillProposal, error) {
	return scanSkillProposal(s.DB.QueryRow(`SELECT `+skillProposalCols+` FROM skill_proposals WHERE id = ?`, id))
}

// ListSkillProposals mengembalikan draf terbaru dulu.
func (s *Store) ListSkillProposals(limit int) ([]SkillProposal, error) {
	rows, err := s.DB.Query(`SELECT `+skillProposalCols+` FROM skill_proposals ORDER BY created_at DESC, rowid DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SkillProposal
	for rows.Next() {
		p, err := scanSkillProposal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

// CreateLearnedSkillProposal menyimpan usulan hasil belajar dari tugas:
// skill baru atau perbaikan skill yang ada (kind update/override).
func (s *Store) CreateLearnedSkillProposal(id, name, content, rationale, kind, previous, sourceTask string) error {
	_, err := s.DB.Exec(
		`INSERT INTO skill_proposals (id, name, content, rationale, kind, previous, source_task) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, name, content, rationale, kind, previous, sourceTask,
	)
	return err
}

// CountLearnedSince menghitung usulan hasil belajar sejak waktu tertentu
// (batas harian agar biaya dan notifikasi tetap wajar).
func (s *Store) CountLearnedSince(since string) (int, error) {
	var n int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM skill_proposals WHERE source_task <> '' AND created_at >= ?`, since).Scan(&n)
	return n, err
}

// HasPendingSkillProposal melaporkan apakah ada usulan pending untuk skill
// bernama sama (mencegah usulan perbaikan bertumpuk).
func (s *Store) HasPendingSkillProposal(name string) (bool, error) {
	var n int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM skill_proposals WHERE name = ? AND status = 'pending'`, name).Scan(&n)
	return n > 0, err
}

// HasOpenSkillProposal melaporkan apakah sudah ada draf pending/approved
// dengan nama yang sama (mencegah usulan berulang).
func (s *Store) HasOpenSkillProposal(name string) (bool, error) {
	var n int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM skill_proposals WHERE name = ? AND status IN ('pending','approved')`, name).Scan(&n)
	return n > 0, err
}

// TransitionSkillProposal mengubah status draf dari status `from` ke `to`
// secara atomik. Mengembalikan false bila draf tidak ada atau statusnya
// bukan `from` (mis. sudah diputuskan).
func (s *Store) TransitionSkillProposal(id, from, to, by, path string) (bool, error) {
	res, err := s.DB.Exec(
		`UPDATE skill_proposals SET status = ?, decided_by = ?, path = ?, updated_at = CURRENT_TIMESTAMP
		 WHERE id = ? AND status = ?`, to, by, path, id, from,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
