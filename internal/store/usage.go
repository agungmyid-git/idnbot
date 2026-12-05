package store

import (
	"fmt"
	"time"
)

// UsageTotals adalah jumlah pemakaian model dalam satu kelompok.
type UsageTotals struct {
	Requests     int `json:"requests"`
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	CostIDR      int `json:"cost_idr"`
}

// UsageRow adalah satu baris rincian pemakaian (per tanggal/model/agent/…).
type UsageRow struct {
	Key   string `json:"key"`
	Extra string `json:"extra,omitempty"` // mis. penyedia untuk baris model
	UsageTotals
}

// UsageReport adalah rincian pemakaian token & biaya untuk rentang tanggal.
type UsageReport struct {
	From   string      `json:"from"` // YYYY-MM-DD (zona lokal)
	To     string      `json:"to"`
	Group  string      `json:"group"`
	Totals UsageTotals `json:"totals"`
	Daily  []UsageRow  `json:"daily"` // satu baris per hari (termasuk hari kosong)
	Rows   []UsageRow  `json:"rows"`  // sesuai Group
}

// usageGroups memetakan pengelompokan ke ekspresi SQL.
var usageGroups = map[string]string{
	"date":     "", // diisi dengan ekspresi tanggal lokal
	"model":    "c.model",
	"provider": "c.provider",
	"agent":    "COALESCE(t.agent_id, 'idnbot')",
	"tier":     "CAST(c.tier AS TEXT)",
	"source":   sourceSQL,
}

// Usage menghitung pemakaian antara from dan to (tanggal lokal, inklusif)
// dikelompokkan per group: date | model | provider | agent | tier | source.
func (s *Store) Usage(from, to time.Time, group string) (*UsageReport, error) {
	loc := from.Location()
	from = time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, loc)
	to = time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, loc)
	if to.Before(from) {
		from, to = to, from
	}
	if to.Sub(from) > 731*24*time.Hour {
		return nil, fmt.Errorf("rentang maksimal 2 tahun")
	}
	if _, ok := usageGroups[group]; !ok {
		group = "date"
	}
	_, off := from.Zone()
	localDate := fmt.Sprintf("date(c.created_at, '%+d seconds')", off)
	expr := usageGroups[group]
	if group == "date" {
		expr = localDate
	}
	lo := from.UTC().Format("2006-01-02 15:04:05")
	hi := to.AddDate(0, 0, 1).UTC().Format("2006-01-02 15:04:05")
	const base = ` FROM cost_records c LEFT JOIN tasks t ON t.id = c.task_id WHERE c.created_at >= ? AND c.created_at < ?`
	sums := `COUNT(*), COALESCE(SUM(c.input_tokens),0), COALESCE(SUM(c.output_tokens),0), COALESCE(SUM(c.cost_idr),0)`

	rep := &UsageReport{From: from.Format("2006-01-02"), To: to.Format("2006-01-02"), Group: group, Daily: []UsageRow{}, Rows: []UsageRow{}}
	t := &rep.Totals
	if err := s.DB.QueryRow(`SELECT `+sums+base, lo, hi).Scan(&t.Requests, &t.InputTokens, &t.OutputTokens, &t.CostIDR); err != nil {
		return nil, err
	}
	scan := func(q string) ([]UsageRow, error) {
		rows, err := s.DB.Query(q, lo, hi)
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
	daily, err := scan(`SELECT ` + localDate + `, '', ` + sums + base + ` GROUP BY 1 ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	byDay := map[string]UsageRow{}
	for _, d := range daily {
		byDay[d.Key] = d
	}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		k := d.Format("2006-01-02")
		r, ok := byDay[k]
		if !ok {
			r = UsageRow{Key: k}
		}
		rep.Daily = append(rep.Daily, r)
	}
	switch group {
	case "date":
		for i := len(rep.Daily) - 1; i >= 0; i-- { // terbaru dulu, hanya hari berisi
			if rep.Daily[i].Requests > 0 {
				rep.Rows = append(rep.Rows, rep.Daily[i])
			}
		}
	case "model":
		rep.Rows, err = scan(`SELECT c.model, MIN(c.provider), ` + sums + base + ` GROUP BY c.model ORDER BY 6 DESC, 3 DESC`)
	default:
		rep.Rows, err = scan(`SELECT ` + expr + `, '', ` + sums + base + ` GROUP BY 1 ORDER BY 6 DESC, 3 DESC`)
	}
	if err != nil {
		return nil, err
	}
	return rep, nil
}
