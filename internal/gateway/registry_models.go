package gateway

import (
	"context"
	"math"
)

// ModelLister diimplementasikan provider yang dapat menampilkan daftar
// modelnya (dipakai tombol "Ambil daftar model" di menu Model).
type ModelLister interface {
	ListModels(ctx context.Context) ([]string, error)
}

// ModelPricer diimplementasikan provider yang daftar modelnya memuat harga
// (USD per 1 juta token), dipakai untuk mengisi harga otomatis.
type ModelPricer interface {
	ListModelsPriced(ctx context.Context) ([]string, map[string][2]float64, error)
}

// ModelEntry adalah satu model terdaftar untuk routing.
type ModelEntry struct {
	Provider string
	Model    string
	Tier     int
}

// TierSource menjelaskan asal route satu tier (untuk pratinjau).
type TierSource struct {
	Tier int `json:"tier"`
	// From adalah tier yang modelnya dipakai (sama dengan Tier bila ada
	// model terdaftar di tier ini; lain bila mewarisi).
	From     int    `json:"from"`
	Primary  string `json:"primary"`
	Fallback string `json:"fallback,omitempty"`
}

// BuildRoutesFromModels membangun route tier 0–4 dari daftar model aktif
// (urutan dalam daftar = prioritas): model pertama di tier itu melayani,
// model kedua menjadi fallback (maks 1). Tier tanpa model mewarisi tier
// terdekat di bawahnya yang punya model, atau bila tidak ada, tier
// terdekat di atasnya. Mengembalikan nil bila daftar kosong.
func BuildRoutesFromModels(models []ModelEntry) (map[int]TierRoute, []TierSource) {
	byTier := map[int][]ModelEntry{}
	for _, m := range models {
		if m.Tier < 0 || m.Tier > 4 || m.Provider == "" || m.Model == "" {
			continue
		}
		byTier[m.Tier] = append(byTier[m.Tier], m)
	}
	if len(byTier) == 0 {
		return nil, nil
	}
	routes := map[int]TierRoute{}
	var sources []TierSource
	for tier := 0; tier <= 4; tier++ {
		from := -1
		for d := 0; d <= 4 && from < 0; d++ {
			if t := tier - d; t >= 0 && len(byTier[t]) > 0 {
				from = t
			}
		}
		for d := 1; d <= 4 && from < 0; d++ {
			if t := tier + d; t <= 4 && len(byTier[t]) > 0 {
				from = t
			}
		}
		list := byTier[from]
		r := TierRoute{Provider: list[0].Provider, Model: list[0].Model}
		src := TierSource{Tier: tier, From: from, Primary: list[0].Provider + "/" + list[0].Model}
		if len(list) > 1 {
			r.Fallback = []TierRoute{{Provider: list[1].Provider, Model: list[1].Model}}
			src.Fallback = list[1].Provider + "/" + list[1].Model
		}
		routes[tier] = r
		sources = append(sources, src)
	}
	return routes, sources
}

// PricedModel adalah harga satu model per 1 juta token.
type PricedModel struct {
	Model       string
	InputPrice  float64
	OutputPrice float64
	Currency    string // "USD" atau "IDR"
}

// ModelRates mengubah harga model terdaftar menjadi tarif rupiah. Harga USD
// butuh kurs usdToIDR > 0; tanpa kurs model USD dilewati (fail-closed:
// panggilannya ditolak sampai kurs diisi).
func ModelRates(models []PricedModel, usdToIDR int) RateTable {
	out := RateTable{}
	for _, m := range models {
		in, outP := m.InputPrice, m.OutputPrice
		if in == 0 && outP == 0 {
			// Harga tidak diisi: model tetap bisa dipakai, biayanya Rp0
			// (tidak terkena plafon; ditandai di dashboard).
			out[m.Model] = Rate{}
			continue
		}
		if m.Currency == "USD" {
			if usdToIDR <= 0 {
				continue
			}
			in, outP = in*float64(usdToIDR), outP*float64(usdToIDR)
		}
		out[m.Model] = Rate{InputPer1M: int(math.Round(in)), OutputPer1M: int(math.Round(outP))}
	}
	return out
}
