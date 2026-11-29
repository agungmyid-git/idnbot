package scheduler

import "testing"

func TestParseNatural(t *testing.T) {
	cases := map[string]string{
		"setiap Senin jam 7":               "0 7 * * 1",
		"tiap senin dan kamis pukul 08.30": "30 8 * * 1,4",
		"setiap hari jam 7 malam":          "0 19 * * *",
		"tiap hari kerja pukul 06:15":      "15 6 * * 1-5",
		"akhir pekan jam 9":                "0 9 * * 0,6",
		"setiap 15 menit":                  "*/15 * * * *",
		"setiap 2 jam":                     "0 */2 * * *",
		"setiap jam":                       "0 * * * *",
		"tanggal 1 setiap bulan jam 8":     "0 8 1 * *",
		"setiap bulan":                     "0 7 1 * *",
		"setiap pagi":                      "0 7 * * *",
		"tiap sore":                        "0 16 * * *",
		"every monday at 9am":              "0 9 * * 1",
		"weekdays at 5:30 pm":              "30 17 * * 1-5",
		"daily 21.00":                      "0 21 * * *",
		"every 30 minutes":                 "*/30 * * * *",
		"0 9 * * 1":                        "0 9 * * 1",
		"Jumat jam 13.00":                  "0 13 * * 5",
		"tiap minggu jam 12 siang":         "0 12 * * 0",
		"setiap tanggal 15 pukul 10":       "0 10 15 * *",
	}
	for in, want := range cases {
		got, err := ParseNatural(in)
		if err != nil || got != want {
			t.Errorf("ParseNatural(%q) = %q, %v; mau %q", in, got, err, want)
			continue
		}
		if _, err := NextRun(got, Now()); err != nil {
			t.Errorf("cron tidak valid %q: %v", got, err)
		}
	}
	for _, bad := range []string{"", "kapan-kapan saja", "setiap 90 menit", "jam 25"} {
		if got, err := ParseNatural(bad); err == nil {
			t.Errorf("seharusnya gagal: %q → %q", bad, got)
		}
	}
}

func TestDescribe(t *testing.T) {
	cases := map[[2]string]string{
		{"0 7 * * 1", "id"}:    "Setiap Senin pukul 07.00",
		{"30 8 * * 1,4", "id"}: "Setiap Senin dan Kamis pukul 08.30",
		{"15 6 * * 1-5", "id"}: "Setiap hari kerja (Senin–Jumat) pukul 06.15",
		{"0 8 1 * *", "id"}:    "Setiap tanggal 1 pukul 08.00",
		{"*/15 * * * *", "id"}: "Setiap 15 menit",
		{"0 */2 * * *", "id"}:  "Setiap 2 jam",
		{"0 19 * * *", "en"}:   "Every day at 19:00",
		{"0 9 * * 0,6", "en"}:  "Weekends at 09:00",
		{"0 9 1-7 * 1", "id"}:  "0 9 1-7 * 1",
	}
	for in, want := range cases {
		if got := Describe(in[0], in[1]); got != want {
			t.Errorf("Describe(%v) = %q, mau %q", in, got, want)
		}
	}
}
