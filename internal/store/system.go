package store

import "time"

// SystemSample adalah ringkasan kondisi komputer untuk satu selang waktu
// (rata-rata CPU/RAM, puncak suhu & memori IDNBot).
type SystemSample struct {
	Time      time.Time `json:"time"`
	CPU       float64   `json:"cpu"` // -1 = tidak tersedia
	MemUsed   int64     `json:"mem_used"`
	MemTotal  int64     `json:"mem_total"`
	ProcRSS   int64     `json:"proc_rss"`
	DiskFree  int64     `json:"disk_free"`
	DiskTotal int64     `json:"disk_total"`
	Temp      float64   `json:"temp"` // -1 = tidak tersedia
}

// AddSystemSample menyimpan satu ringkasan (menimpa bila waktunya sama).
func (s *Store) AddSystemSample(x SystemSample) error {
	_, err := s.DB.Exec(`INSERT OR REPLACE INTO system_samples (ts, cpu, mem_used, mem_total, proc_rss, disk_free, disk_total, temp)
		VALUES (?,?,?,?,?,?,?,?)`, x.Time.Unix(), x.CPU, x.MemUsed, x.MemTotal, x.ProcRSS, x.DiskFree, x.DiskTotal, x.Temp)
	return err
}

// SystemHistory mengembalikan ringkasan sejak waktu tertentu, digabung per
// bucket detik (rata-rata; suhu & memori IDNBot memakai puncak).
func (s *Store) SystemHistory(since time.Time, bucket int64) ([]SystemSample, error) {
	if bucket < 60 {
		bucket = 60
	}
	rows, err := s.DB.Query(`SELECT (ts / ?) * ?, AVG(cpu), CAST(AVG(mem_used) AS INTEGER), MAX(mem_total), MAX(proc_rss),
		MIN(disk_free), MAX(disk_total), MAX(temp)
		FROM system_samples WHERE ts >= ? GROUP BY 1 ORDER BY 1`, bucket, bucket, since.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SystemSample{}
	for rows.Next() {
		var x SystemSample
		var ts int64
		if err := rows.Scan(&ts, &x.CPU, &x.MemUsed, &x.MemTotal, &x.ProcRSS, &x.DiskFree, &x.DiskTotal, &x.Temp); err != nil {
			return nil, err
		}
		x.Time = time.Unix(ts, 0)
		out = append(out, x)
	}
	return out, rows.Err()
}

// PruneSystemSamples menghapus ringkasan yang lebih lama dari batas.
func (s *Store) PruneSystemSamples(before time.Time) error {
	_, err := s.DB.Exec(`DELETE FROM system_samples WHERE ts < ?`, before.Unix())
	return err
}
