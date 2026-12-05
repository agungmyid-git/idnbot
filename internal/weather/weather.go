// Package weather menjawab cuaca hari ini dari Open-Meteo (gratis, tanpa
// API key): geocoding nama kota lalu prakiraan saat ini & harian.
package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Client memanggil Open-Meteo. Alamat dapat diganti untuk pengujian.
type Client struct {
	GeoURL      string
	ForecastURL string
	HTTP        *http.Client

	mu    sync.Mutex
	cache map[string]cached
}

type cached struct {
	at   time.Time
	text string
}

// New membuat klien Open-Meteo.
func New() *Client {
	return &Client{
		GeoURL:      "https://geocoding-api.open-meteo.com/v1/search",
		ForecastURL: "https://api.open-meteo.com/v1/forecast",
		HTTP:        &http.Client{Timeout: 15 * time.Second},
		cache:       map[string]cached{},
	}
}

// ErrNotFound: kota tidak ditemukan.
var ErrNotFound = errors.New("kota tidak ditemukan")

type place struct {
	Name      string  `json:"name"`
	Admin1    string  `json:"admin1"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (c *Client) getJSON(ctx context.Context, u string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "IDNBot")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("layanan cuaca tidak terjangkau: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("layanan cuaca menjawab HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) locate(ctx context.Context, city string) (*place, error) {
	q := url.Values{"name": {city}, "count": {"1"}, "language": {"id"}, "format": {"json"}}
	var r struct {
		Results []place `json:"results"`
	}
	if err := c.getJSON(ctx, c.GeoURL+"?"+q.Encode(), &r); err != nil {
		return nil, err
	}
	if len(r.Results) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, city)
	}
	return &r.Results[0], nil
}

// Today mengembalikan ringkasan cuaca hari ini untuk kota (hasil disimpan
// 10 menit agar tidak memanggil layanan berulang).
func (c *Client) Today(ctx context.Context, city string) (string, error) {
	city = strings.TrimSpace(city)
	if city == "" {
		return "", errors.New("sebutkan nama kota, mis. /cuaca Bandung")
	}
	key := strings.ToLower(city)
	c.mu.Lock()
	if v, ok := c.cache[key]; ok && time.Since(v.at) < 10*time.Minute {
		c.mu.Unlock()
		return v.text, nil
	}
	c.mu.Unlock()
	p, err := c.locate(ctx, city)
	if err != nil {
		return "", err
	}
	q := url.Values{
		"latitude":      {fmt.Sprintf("%.4f", p.Latitude)},
		"longitude":     {fmt.Sprintf("%.4f", p.Longitude)},
		"current":       {"temperature_2m,relative_humidity_2m,weather_code,wind_speed_10m,apparent_temperature"},
		"daily":         {"weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max"},
		"timezone":      {"auto"},
		"forecast_days": {"1"},
	}
	var f struct {
		Current struct {
			Temp     float64 `json:"temperature_2m"`
			Feels    float64 `json:"apparent_temperature"`
			Humidity float64 `json:"relative_humidity_2m"`
			Code     int     `json:"weather_code"`
			Wind     float64 `json:"wind_speed_10m"`
		} `json:"current"`
		Daily struct {
			Code []int      `json:"weather_code"`
			Max  []float64  `json:"temperature_2m_max"`
			Min  []float64  `json:"temperature_2m_min"`
			Rain []*float64 `json:"precipitation_probability_max"`
		} `json:"daily"`
	}
	if err := c.getJSON(ctx, c.ForecastURL+"?"+q.Encode(), &f); err != nil {
		return "", err
	}
	where := p.Name
	if p.Admin1 != "" && p.Admin1 != p.Name {
		where += ", " + p.Admin1
	}
	ico, desc := Describe(f.Current.Code)
	var b strings.Builder
	fmt.Fprintf(&b, "%s Cuaca %s sekarang: %s, %s°C (terasa %s°C)\n", ico, where, desc, num(f.Current.Temp), num(f.Current.Feels))
	if len(f.Daily.Max) > 0 && len(f.Daily.Min) > 0 {
		_, dd := Describe(first(f.Daily.Code, f.Current.Code))
		fmt.Fprintf(&b, "Hari ini: %s, %s–%s°C", dd, num(f.Daily.Min[0]), num(f.Daily.Max[0]))
		if len(f.Daily.Rain) > 0 && f.Daily.Rain[0] != nil {
			fmt.Fprintf(&b, ", peluang hujan %s%%", num(*f.Daily.Rain[0]))
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "Kelembapan %s%% · angin %s km/jam\n", num(f.Current.Humidity), num(f.Current.Wind))
	b.WriteString("Sumber: Open-Meteo")
	text := b.String()
	c.mu.Lock()
	c.cache[key] = cached{time.Now(), text}
	c.mu.Unlock()
	return text, nil
}

func first(v []int, d int) int {
	if len(v) > 0 {
		return v[0]
	}
	return d
}

func num(v float64) string { return fmt.Sprintf("%.0f", math.Round(v)) }

// Describe mengubah kode cuaca WMO menjadi ikon dan keterangan.
func Describe(code int) (string, string) {
	switch {
	case code == 0:
		return "☀️", "cerah"
	case code == 1:
		return "🌤️", "cerah berawan"
	case code == 2:
		return "⛅", "berawan sebagian"
	case code == 3:
		return "☁️", "mendung"
	case code == 45 || code == 48:
		return "🌫️", "berkabut"
	case code >= 51 && code <= 57:
		return "🌦️", "gerimis"
	case code == 61 || code == 80:
		return "🌦️", "hujan ringan"
	case code == 63 || code == 81:
		return "🌧️", "hujan sedang"
	case code == 65 || code == 82:
		return "🌧️", "hujan lebat"
	case code == 66 || code == 67:
		return "🌧️", "hujan dingin"
	case code >= 71 && code <= 77 || code == 85 || code == 86:
		return "🌨️", "salju"
	case code == 95:
		return "⛈️", "badai petir"
	case code == 96 || code == 99:
		return "⛈️", "badai petir disertai es"
	}
	return "🌡️", "tidak diketahui"
}

// ParseCommand mengenali "/cuaca", "/cuaca Bandung", "/weather Bandung"
// (juga "/cuaca@namabot"). ok=false bila bukan perintah cuaca.
func ParseCommand(text string) (city string, ok bool) {
	t := strings.TrimSpace(text)
	head, rest, _ := strings.Cut(t, " ")
	head = strings.ToLower(strings.SplitN(head, "@", 2)[0])
	if head != "/cuaca" && head != "/weather" {
		return "", false
	}
	return strings.TrimSpace(rest), true
}
