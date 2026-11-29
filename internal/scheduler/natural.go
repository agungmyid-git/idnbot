package scheduler

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // zona waktu tetap tersedia di Windows/STB tanpa tzdata sistem
)

// Location adalah zona waktu jadwal. Bawaan: IDNBOT_TZ bila diisi; bila jam
// sistem UTC (umum di STB/VPS) dipakai Asia/Jakarta; selain itu zona sistem.
var Location = defaultLocation()

func defaultLocation() *time.Location {
	if tz := os.Getenv("IDNBOT_TZ"); tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			return l
		}
	}
	if name, off := time.Now().Zone(); off == 0 && (name == "UTC" || name == "") {
		if l, err := time.LoadLocation("Asia/Jakarta"); err == nil {
			return l
		}
	}
	return time.Local
}

// Now mengembalikan waktu sekarang di zona jadwal.
func Now() time.Time { return time.Now().In(Location) }

var (
	dayNames = map[string]int{
		"minggu": 0, "ahad": 0, "senin": 1, "selasa": 2, "rabu": 3, "kamis": 4, "jumat": 5, "jum'at": 5, "sabtu": 6,
		"sunday": 0, "monday": 1, "tuesday": 2, "wednesday": 3, "thursday": 4, "friday": 5, "saturday": 6,
		"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6,
	}
	reTime    = regexp.MustCompile(`(?:jam|pukul|pkl\.?|at|@)\s*(\d{1,2})(?:[.:](\d{2}))?\s*(am|pm|pagi|siang|sore|malam)?`)
	reTimeBar = regexp.MustCompile(`\b(\d{1,2})[.:](\d{2})\b|\b(\d{1,2})\s*(am|pm)\b`)
	reEveryN  = regexp.MustCompile(`(?:setiap|tiap|every)\s+(\d{1,3})\s*(menit|minutes?|mins?|jam|hours?)`)
	reDate    = regexp.MustCompile(`(?:tanggal|tgl\.?|on the|day)\s*(\d{1,2})(?:st|nd|rd|th)?`)
)

// ParseNatural mengubah jadwal dalam bahasa biasa (Indonesia/Inggris) menjadi
// ekspresi cron 5 kolom. Mis. "setiap Senin jam 7" → "0 7 * * 1".
func ParseNatural(text string) (string, error) {
	t := " " + strings.ToLower(strings.TrimSpace(text)) + " "
	t = strings.NewReplacer(",", " ", " dan ", " ", " and ", " ", "&", " ").Replace(t)
	if strings.TrimSpace(t) == "" {
		return "", fmt.Errorf("tulis kapan jadwal berjalan, mis. \"setiap Senin jam 7\"")
	}
	// Sudah berupa cron?
	if f := strings.Fields(text); len(f) == 5 && strings.ContainsAny(text, "*0123456789") && !strings.ContainsAny(strings.ToLower(text), "abcdefghijklmnopqrstuvwxyz") {
		if _, err := NextRun(text, time.Now()); err == nil {
			return strings.Join(f, " "), nil
		}
	}
	// Setiap N menit / jam.
	if m := reEveryN.FindStringSubmatch(t); m != nil {
		n, _ := strconv.Atoi(m[1])
		if strings.HasPrefix(m[2], "m") {
			if n < 1 || n > 59 {
				return "", fmt.Errorf("selang menit harus 1–59")
			}
			return fmt.Sprintf("*/%d * * * *", n), nil
		}
		if n < 1 || n > 23 {
			return "", fmt.Errorf("selang jam harus 1–23")
		}
		return fmt.Sprintf("0 */%d * * *", n), nil
	}
	if containsAny(t, " setiap jam ", " tiap jam ", " every hour ", " hourly ", " per jam ") {
		return "0 * * * *", nil
	}

	hour, min, hasTime := parseTime(t)
	dom, dow := "*", "*"
	var days []int
	for name, d := range dayNames {
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`).MatchString(t) {
			days = append(days, d)
		}
	}
	switch {
	case containsAny(t, "hari kerja", "weekday", "senin-jumat", "senin sampai jumat", "senin s/d jumat", "mon-fri"):
		dow = "1-5"
	case containsAny(t, "akhir pekan", "weekend", "sabtu-minggu"):
		dow = "0,6"
	case len(days) > 0:
		sort.Ints(days)
		days = uniq(days)
		parts := make([]string, len(days))
		for i, d := range days {
			parts[i] = strconv.Itoa(d)
		}
		dow = strings.Join(parts, ",")
	}
	if m := reDate.FindStringSubmatch(t); m != nil {
		d, _ := strconv.Atoi(m[1])
		if d < 1 || d > 31 {
			return "", fmt.Errorf("tanggal harus 1–31")
		}
		dom = strconv.Itoa(d)
	} else if containsAny(t, "awal bulan", "start of the month", "beginning of the month") {
		dom = "1"
	} else if containsAny(t, "setiap bulan", "tiap bulan", "bulanan", "every month", "monthly") && dow == "*" {
		dom = "1"
	}
	daily := containsAny(t, "setiap hari", "tiap hari", "harian", "every day", "daily", "everyday", "tiap pagi", "setiap pagi", "tiap malam", "setiap malam", "tiap sore", "setiap sore", "tiap siang", "setiap siang")
	if !hasTime && !daily && dow == "*" && dom == "*" {
		return "", fmt.Errorf("tidak mengerti kapan — contoh: \"setiap hari jam 7\", \"tiap Senin pukul 08.30\", \"setiap 15 menit\", \"tanggal 1 setiap bulan jam 9\"")
	}
	if !hasTime {
		hour, min = 7, 0 // bawaan pagi
		switch {
		case strings.Contains(t, "siang"):
			hour = 12
		case strings.Contains(t, "sore"):
			hour = 16
		case strings.Contains(t, "malam"):
			hour = 19
		}
	}
	return fmt.Sprintf("%d %d %s * %s", min, hour, dom, dow), nil
}

func parseTime(t string) (hour, min int, ok bool) {
	var hs, ms, ap string
	if m := reTime.FindStringSubmatch(t); m != nil {
		hs, ms, ap = m[1], m[2], m[3]
	} else if m := reTimeBar.FindStringSubmatch(t); m != nil {
		if m[1] != "" {
			hs, ms = m[1], m[2]
		} else {
			hs, ap = m[3], m[4]
		}
	} else {
		return 0, 0, false
	}
	hour, _ = strconv.Atoi(hs)
	if ms != "" {
		min, _ = strconv.Atoi(ms)
	}
	if ap == "" {
		for _, w := range []string{"siang", "sore", "malam"} {
			if strings.Contains(t, w) {
				ap = w
			}
		}
	}
	switch ap {
	case "pm", "sore", "malam":
		if hour < 12 {
			hour += 12
		}
	case "siang":
		if hour < 6 {
			hour += 12
		}
	case "am", "pagi":
		if hour == 12 {
			hour = 0
		}
	}
	if hour > 23 || min > 59 {
		return 0, 0, false
	}
	return hour, min, true
}

func containsAny(s string, subs ...string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}

func uniq(v []int) []int {
	out := v[:0]
	for i, x := range v {
		if i == 0 || x != v[i-1] {
			out = append(out, x)
		}
	}
	return out
}

var (
	dayID = []string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	dayEN = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
)

// Describe menjelaskan ekspresi cron dalam bahasa biasa ("id" atau "en").
// Bentuk yang tidak dikenal dikembalikan apa adanya.
func Describe(expr, lang string) string {
	f := strings.Fields(expr)
	if len(f) != 5 {
		return expr
	}
	en := lang == "en"
	m, h, dom, mon, dow := f[0], f[1], f[2], f[3], f[4]
	if mon != "*" {
		return expr
	}
	if strings.HasPrefix(m, "*/") && h == "*" && dom == "*" && dow == "*" {
		if en {
			return "Every " + m[2:] + " minutes"
		}
		return "Setiap " + m[2:] + " menit"
	}
	mi, err1 := strconv.Atoi(m)
	if err1 != nil {
		return expr
	}
	if h == "*" && dom == "*" && dow == "*" {
		if en {
			return fmt.Sprintf("Every hour at :%02d", mi)
		}
		return fmt.Sprintf("Setiap jam, menit ke-%d", mi)
	}
	if strings.HasPrefix(h, "*/") && dom == "*" && dow == "*" {
		if en {
			return "Every " + h[2:] + " hours"
		}
		return "Setiap " + h[2:] + " jam"
	}
	hi, err2 := strconv.Atoi(h)
	if err2 != nil {
		return expr
	}
	at := fmt.Sprintf(" pukul %02d.%02d", hi, mi)
	if en {
		at = fmt.Sprintf(" at %02d:%02d", hi, mi)
	}
	switch {
	case dom == "*" && dow == "*":
		if en {
			return "Every day" + at
		}
		return "Setiap hari" + at
	case dom == "*" && dow == "1-5":
		if en {
			return "Weekdays" + at
		}
		return "Setiap hari kerja (Senin–Jumat)" + at
	case dom == "*" && (dow == "0,6" || dow == "6,0"):
		if en {
			return "Weekends" + at
		}
		return "Setiap akhir pekan" + at
	case dom == "*":
		var names []string
		for _, p := range strings.Split(dow, ",") {
			d, err := strconv.Atoi(p)
			if err != nil || d < 0 || d > 6 {
				return expr
			}
			if en {
				names = append(names, dayEN[d])
			} else {
				names = append(names, dayID[d])
			}
		}
		if en {
			return "Every " + joinNames(names, "and") + at
		}
		return "Setiap " + joinNames(names, "dan") + at
	case dow == "*":
		if _, err := strconv.Atoi(dom); err != nil {
			return expr
		}
		if en {
			return "Monthly on day " + dom + at
		}
		return "Setiap tanggal " + dom + at
	}
	return expr
}

func joinNames(n []string, and string) string {
	if len(n) <= 1 {
		return strings.Join(n, "")
	}
	return strings.Join(n[:len(n)-1], ", ") + " " + and + " " + n[len(n)-1]
}
