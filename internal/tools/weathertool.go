package tools

import (
	"context"
	"time"

	"github.com/agungmyid-git/idnbot/internal/policy"
)

// WeatherFunc mengembalikan ringkasan cuaca hari ini untuk kota.
type WeatherFunc func(ctx context.Context, city string) (string, error)

// weatherTool menjawab cuaca hari ini (Open-Meteo, tanpa API key). Risiko
// rendah: hanya nama kota yang dikirim ke layanan cuaca.
type weatherTool struct {
	fn          WeatherFunc
	defaultCity func() string
}

// RegisterWeatherTool mendaftarkan tool weather_today.
func RegisterWeatherTool(reg *Registry, fn WeatherFunc, defaultCity func() string) error {
	return reg.Register(weatherTool{fn: fn, defaultCity: defaultCity})
}

func (weatherTool) Name() string { return "weather_today" }
func (weatherTool) Description() string {
	return "Cuaca hari ini untuk sebuah kota (suhu sekarang, kondisi, kisaran suhu, peluang hujan). Kosongkan kota untuk kota bawaan pemilik."
}
func (weatherTool) Risk() policy.Risk      { return policy.RiskLow }
func (weatherTool) Timeout() time.Duration { return 30 * time.Second }
func (weatherTool) MaxOutputBytes() int    { return 2048 }
func (weatherTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{"city": {"string", "Nama kota, mis. Bandung (opsional)"}})
}
func (t weatherTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	city := argStr(args, "city")
	if city == "" && t.defaultCity != nil {
		city = t.defaultCity()
	}
	return t.fn(ctx, city)
}
