package auth

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestRemoteDetection(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "127.0.0.1:5000"
	if IsRemote(r) || ClientIP(r) != "127.0.0.1" {
		t.Fatal("akses lokal dianggap dari luar")
	}
	r.Header.Set("Tailscale-User-Login", "pemilik@example.com")
	r.Header.Set("X-Forwarded-For", "100.64.0.7")
	if !IsRemote(r) || ClientIP(r) != "100.64.0.7" || Who(r) != "pemilik@example.com via Tailscale" {
		t.Fatalf("lewat Tailscale Serve: %v %q %q", IsRemote(r), ClientIP(r), Who(r))
	}
	// Header penerus dari alamat bukan-loopback tidak dipercaya.
	r2 := httptest.NewRequest("GET", "/", nil)
	r2.RemoteAddr = "203.0.113.5:1234"
	r2.Header.Set("X-Forwarded-For", "127.0.0.1")
	if !IsRemote(r2) || ClientIP(r2) != "203.0.113.5" || Who(r2) != "203.0.113.5" {
		t.Fatalf("header palsu dipercaya: %q", ClientIP(r2))
	}
	if Device("Mozilla/5.0 (Linux; Android 14) AppleWebKit Chrome/130 Mobile") != "Chrome · Android" {
		t.Fatal("nama perangkat")
	}
}

func TestLockout(t *testing.T) {
	l := NewLockout()
	now := time.Now()
	l.now = func() time.Time { return now }
	for i := 0; i < l.Max-1; i++ {
		if l.Fail("1.2.3.4") {
			t.Fatal("terkunci terlalu cepat")
		}
	}
	if l.Blocked("1.2.3.4") || !l.Fail("1.2.3.4") || !l.Blocked("1.2.3.4") || l.Blocked("5.6.7.8") {
		t.Fatal("penguncian salah")
	}
	now = now.Add(l.Block + time.Second)
	if l.Blocked("1.2.3.4") {
		t.Fatal("kunci tidak berakhir")
	}
}
