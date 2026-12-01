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
