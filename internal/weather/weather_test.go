package weather

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func fake(t *testing.T) (*Client, *int32) {
	t.Helper()
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		switch r.URL.Path {
		case "/geo":
			if strings.EqualFold(r.URL.Query().Get("name"), "Antah") {
				w.Write([]byte(`{}`))
				return
			}
			w.Write([]byte(`{"results":[{"name":"Bandung","admin1":"Jawa Barat","country":"Indonesia","latitude":-6.9,"longitude":107.6}]}`))
		case "/fc":
			if r.URL.Query().Get("latitude") != "-6.9000" {
				t.Errorf("lintang salah: %s", r.URL.Query().Get("latitude"))
			}
			w.Write([]byte(`{"current":{"temperature_2m":24.6,"apparent_temperature":26.1,"relative_humidity_2m":81,"weather_code":61,"wind_speed_10m":7.2},
			"daily":{"weather_code":[63],"temperature_2m_max":[28.4],"temperature_2m_min":[19.2],"precipitation_probability_max":[85]}}`))
		}
	}))
	t.Cleanup(srv.Close)
	c := New()
	c.GeoURL, c.ForecastURL = srv.URL+"/geo", srv.URL+"/fc"
	return c, &calls
}

func TestToday(t *testing.T) {
	c, calls := fake(t)
	got, err := c.Today(context.Background(), "bandung")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Bandung, Jawa Barat", "hujan ringan, 25°C (terasa 26°C)", "hujan sedang, 19–28°C", "peluang hujan 85%", "Kelembapan 81%", "angin 7 km/jam"} {
		if !strings.Contains(got, want) {
			t.Errorf("tidak memuat %q:\n%s", want, got)
		}
	}
	// Disimpan 10 menit: panggilan kedua tidak menghubungi layanan.
	n := atomic.LoadInt32(calls)
	if _, err := c.Today(context.Background(), "Bandung"); err != nil || atomic.LoadInt32(calls) != n {
		t.Fatalf("hasil harus diambil dari simpanan: %v", err)
	}
	if _, err := c.Today(context.Background(), "Antah"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("kota tak dikenal: %v", err)
	}
}

func TestParseCommand(t *testing.T) {
	cases := map[string]struct {
		city string
		ok   bool
	}{
		"/cuaca": {"", true}, "/cuaca Bandung": {"Bandung", true}, "/cuaca@idnbot_bot Bogor Barat": {"Bogor Barat", true},
		"/weather Paris": {"Paris", true}, "cuaca hari ini": {"", false}, "/cuacaku": {"", false},
	}
	for in, want := range cases {
		if city, ok := ParseCommand(in); city != want.city || ok != want.ok {
			t.Errorf("%q → %q %v", in, city, ok)
		}
	}
}
