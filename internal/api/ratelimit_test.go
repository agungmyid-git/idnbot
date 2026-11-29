package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestRateLimit: burst kecil (3) habis → 429 → setelah isi ulang, lolos lagi.
func TestRateLimit(t *testing.T) {
	srv, _ := testServer(t)
	srv.limiter = newRateLimiter(10, 3) // isi ulang cepat agar tes tidak lama

	ok := 0
	limited := false
	for i := 0; i < 5; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/methods", nil)
		req.RemoteAddr = "203.0.113.7:1234"
		srv.Handler().ServeHTTP(rec, req)
		switch rec.Code {
		case http.StatusOK:
			ok++
		case http.StatusTooManyRequests:
			limited = true
			if rec.Header().Get("Retry-After") == "" {
				t.Error("respons 429 tanpa header Retry-After")
			}
		default:
			t.Fatalf("status tak terduga: %d", rec.Code)
		}
	}
	if ok != 3 {
		t.Fatalf("request lolos = %d, want 3 (burst)", ok)
	}
	if !limited {
		t.Fatal("tidak ada request yang dibatasi 429")
	}

	// Setelah 1 detik (isi ulang 10 token), request lolos lagi.
	time.Sleep(1100 * time.Millisecond)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/methods", nil)
	req.RemoteAddr = "203.0.113.7:1234"
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("setelah isi ulang status = %d, want 200", rec.Code)
	}

	// IP lain punya bucket sendiri: langsung lolos.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/methods", nil)
	req.RemoteAddr = "198.51.100.9:4321"
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("IP lain status = %d, want 200", rec.Code)
	}
}

// TestHealthzUnlimited: /healthz tidak kena rate limit meski burst habis.
func TestHealthzUnlimited(t *testing.T) {
	srv, _ := testServer(t)
	srv.limiter = newRateLimiter(1, 1)
	for i := 0; i < 5; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		req.RemoteAddr = "203.0.113.7:1234"
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("percobaan %d: /healthz status = %d, want 200", i, rec.Code)
		}
	}
}
