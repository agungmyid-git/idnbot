package store

import "time"

// SyraLPScan adalah satu pindai kolam panas Syra LP oleh pekerja (mode
// bayangan). Report berisi teks laporan yang sama dengan tool syra_lp_scan;
// untuk pindai gagal berisi "error: …" dan OK=false.
type SyraLPScan struct {
	At         time.Time
	OK         bool
	Pools      int
	PassedBase int
	PassedWide int
	Report     string
}

// AddSyraLPScan menyimpan satu pindai.
func (s *Store) AddSyraLPScan(ok bool, pools, passedBase, passedWide int, report string) error {
	v := 0
	if ok {
		v = 1
	}
	_, err := s.DB.Exec(
		`INSERT INTO syra_lp_scans (ok, pools, passed_base, passed_wide, report) VALUES (?, ?, ?, ?, ?)`,
		v, pools, passedBase, passedWide, report,
	)
	return err
}

// SyraLPScansSince mengembalikan pindai sejak waktu tertentu, urut waktu.
func (s *Store) SyraLPScansSince(since time.Time) ([]SyraLPScan, error) {
	rows, err := s.DB.Query(
		`SELECT strftime('%Y-%m-%d %H:%M:%S', at), ok, pools, passed_base, passed_wide, report
		 FROM syra_lp_scans WHERE at >= ? ORDER BY at, id`,
		since.UTC().Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SyraLPScan
	for rows.Next() {
		var r SyraLPScan
		var at string
		var ok int
		if err := rows.Scan(&at, &ok, &r.Pools, &r.PassedBase, &r.PassedWide, &r.Report); err != nil {
			return nil, err
		}
		r.At, _ = time.ParseInLocation("2006-01-02 15:04:05", at, time.UTC)
		r.OK = ok == 1
		out = append(out, r)
	}
	return out, rows.Err()
}

// PruneSyraLPScans menghapus pindai yang lebih lama dari batas (retensi).
func (s *Store) PruneSyraLPScans(before time.Time) (int64, error) {
	res, err := s.DB.Exec(`DELETE FROM syra_lp_scans WHERE at < ?`, before.UTC().Format("2006-01-02 15:04:05"))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// SyraLPCandidate adalah satu kandidat yang dilacak (mode bayangan).
type SyraLPCandidate struct {
	ID          int64
	PoolAddress string
	PoolName    string
	BaseMint    string
	Profile     string
	Flags       string // penanda ⚠ dipisah "; ", kosong = bersih
	FirstSeen   time.Time
	EntryPrice  float64 // harga token dalam SOL saat pertama terlihat
	EntryLiquid float64
	Bins        int
}

// SyraLPSnap adalah foto lanjutan sebuah kandidat pada +horizon menit.
type SyraLPSnap struct {
	HorizonMin int
	At         time.Time
	Price      float64
	Liquid     float64
}

// SyraLPTrackRow adalah kandidat beserta foto lanjutannya.
type SyraLPTrackRow struct {
	SyraLPCandidate
	Snaps []SyraLPSnap
}

// AddSyraLPCandidate menyimpan kandidat baru dan mengembalikan ID-nya.
func (s *Store) AddSyraLPCandidate(c SyraLPCandidate) (int64, error) {
	res, err := s.DB.Exec(
		`INSERT INTO syra_lp_candidates (pool_address, pool_name, base_mint, profile, flags, entry_price, entry_liquid, bins)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.PoolAddress, c.PoolName, c.BaseMint, c.Profile, c.Flags, c.EntryPrice, c.EntryLiquid, c.Bins,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// SyraLPCandidateSeen melaporkan apakah pool sudah tercatat sebagai kandidat
// sejak waktu tertentu (mencegah pelacakan ganda untuk pool yang sama).
func (s *Store) SyraLPCandidateSeen(pool string, since time.Time) (bool, error) {
	var n int
	err := s.DB.QueryRow(
		`SELECT COUNT(*) FROM syra_lp_candidates WHERE pool_address = ? AND first_seen >= ?`,
		pool, since.UTC().Format("2006-01-02 15:04:05"),
	).Scan(&n)
	return n > 0, err
}

// SyraLPDue adalah foto lanjutan yang sudah waktunya diambil.
type SyraLPDue struct {
	ID          int64
	PoolAddress string
	BaseMint    string
	HorizonMin  int
}

// DueSyraLPSnaps mengembalikan foto yang jatuh tempo: kandidat berumur
// >= horizon tetapi terlambat tidak lebih dari lateness (foto yang terlalu
// terlambat dilewati supaya tidak menyesatkan), dan belum punya foto itu.
func (s *Store) DueSyraLPSnaps(now time.Time, horizonsMin []int, lateness time.Duration) ([]SyraLPDue, error) {
	var out []SyraLPDue
	for _, h := range horizonsMin {
		newest := now.Add(-time.Duration(h) * time.Minute).UTC().Format("2006-01-02 15:04:05")
		oldest := now.Add(-time.Duration(h)*time.Minute - lateness).UTC().Format("2006-01-02 15:04:05")
		rows, err := s.DB.Query(
			`SELECT c.id, c.pool_address, c.base_mint FROM syra_lp_candidates c
			 WHERE c.first_seen <= ? AND c.first_seen >= ?
			   AND NOT EXISTS (SELECT 1 FROM syra_lp_candidate_snaps x WHERE x.candidate_id = c.id AND x.horizon_min = ?)
			 ORDER BY c.id`, newest, oldest, h,
		)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			d := SyraLPDue{HorizonMin: h}
			if err := rows.Scan(&d.ID, &d.PoolAddress, &d.BaseMint); err != nil {
				rows.Close()
				return nil, err
			}
			out = append(out, d)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
	}
	return out, nil
}

// AddSyraLPSnap menyimpan foto lanjutan (idempotent per kandidat+horizon).
func (s *Store) AddSyraLPSnap(id int64, horizonMin int, price, liquid float64) error {
	_, err := s.DB.Exec(
		`INSERT OR IGNORE INTO syra_lp_candidate_snaps (candidate_id, horizon_min, price, liquid) VALUES (?, ?, ?, ?)`,
		id, horizonMin, price, liquid,
	)
	return err
}

// SyraLPTrackRows mengembalikan kandidat sejak waktu tertentu beserta fotonya.
func (s *Store) SyraLPTrackRows(since time.Time) ([]SyraLPTrackRow, error) {
	rows, err := s.DB.Query(
		`SELECT id, pool_address, pool_name, base_mint, profile, flags,
		        strftime('%Y-%m-%d %H:%M:%S', first_seen), entry_price, entry_liquid, bins
		 FROM syra_lp_candidates WHERE first_seen >= ? ORDER BY id`,
		since.UTC().Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return nil, err
	}
	var out []SyraLPTrackRow
	for rows.Next() {
		var r SyraLPTrackRow
		var at string
		if err := rows.Scan(&r.ID, &r.PoolAddress, &r.PoolName, &r.BaseMint, &r.Profile, &r.Flags, &at, &r.EntryPrice, &r.EntryLiquid, &r.Bins); err != nil {
			rows.Close()
			return nil, err
		}
		r.FirstSeen, _ = time.ParseInLocation("2006-01-02 15:04:05", at, time.UTC)
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for i := range out {
		sr, err := s.DB.Query(
			`SELECT horizon_min, strftime('%Y-%m-%d %H:%M:%S', at), price, liquid FROM syra_lp_candidate_snaps
			 WHERE candidate_id = ? ORDER BY horizon_min`, out[i].ID)
		if err != nil {
			return nil, err
		}
		for sr.Next() {
			var sn SyraLPSnap
			var sat string
			if err := sr.Scan(&sn.HorizonMin, &sat, &sn.Price, &sn.Liquid); err != nil {
				sr.Close()
				return nil, err
			}
			sn.At, _ = time.ParseInLocation("2006-01-02 15:04:05", sat, time.UTC)
			out[i].Snaps = append(out[i].Snaps, sn)
		}
		sr.Close()
	}
	return out, nil
}

// PruneSyraLPCandidates menghapus kandidat (dan fotonya) yang lebih lama dari batas.
func (s *Store) PruneSyraLPCandidates(before time.Time) (int64, error) {
	cut := before.UTC().Format("2006-01-02 15:04:05")
	if _, err := s.DB.Exec(`DELETE FROM syra_lp_candidate_snaps WHERE candidate_id IN (SELECT id FROM syra_lp_candidates WHERE first_seen < ?)`, cut); err != nil {
		return 0, err
	}
	res, err := s.DB.Exec(`DELETE FROM syra_lp_candidates WHERE first_seen < ?`, cut)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
