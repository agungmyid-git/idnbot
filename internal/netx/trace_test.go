package netx

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTraceTelegramVerify(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/bot123:RAHASIA/getMe" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("permintaan berbeda dari verifikasi Setup: %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{"ok":true,"result":{"username":"uji_bot"}}`))
	}))
	defer srv.Close()
	var out bytes.Buffer
	TraceTelegramVerify(&out, srv.URL, "123:RAHASIA", http.DefaultClient, "uji")
	s := out.String()
	if strings.Contains(s, "RAHASIA") {
		t.Fatalf("token bocor ke keluaran:\n%s", s)
	}
	for _, want := range []string{"TCP selesai", "permintaan terkirim", "balasan pertama", "SELESAI", "uji_bot"} {
		if !strings.Contains(s, want) {
			t.Fatalf("keluaran tanpa %q:\n%s", want, s)
		}
	}
}
