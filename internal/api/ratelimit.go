package api

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// Rate limiter per IP (DEF-004): token bucket sederhana, tanpa dependensi.
// Batas default: isi ulang 2 token/detik (120/menit berkelanjutan), burst 120.
// Angka ini longgar untuk satu pengguna: polling chat dashboard (±1 req/detik
// selama 2 menit ≈ 120 request) masih muat dalam burst; banjir request di atas
// itu ditahan dengan 429. /healthz TIDAK dibatasi (liveness probe monitoring
// tidak boleh diblokir).
//
// Kunci adalah IP dari RemoteAddr. Di balik reverse proxy (Caddy), RemoteAddr
// adalah 127.0.0.1 sehingga semua klien berbagi satu bucket — dapat diterima
// untuk v0.1 satu pengguna; X-Forwarded-For sengaja tidak dipercaya tanpa
// daftar trusted proxy.

const (
	defaultRatePerSecond = 2
	defaultBurst         = 120
	bucketIdleTTL        = 10 * time.Minute
	bucketPruneThreshold = 1000
)

type tokenBucket struct {
	tokens float64
	last   time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	clients map[string]*tokenBucket
	rate    float64 // token per detik
	burst   float64
}

func newRateLimiter(ratePerSecond, burst int) *rateLimiter {
	return &rateLimiter{
		clients: make(map[string]*tokenBucket),
		rate:    float64(ratePerSecond),
		burst:   float64(burst),
	}
}

// allow mengembalikan true bila request dari ip boleh lewat.
func (l *rateLimiter) allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.clients) >= bucketPruneThreshold {
		for k, b := range l.clients {
			if now.Sub(b.last) > bucketIdleTTL {
				delete(l.clients, k)
			}
		}
	}

	b, ok := l.clients[ip]
	if !ok {
		b = &tokenBucket{tokens: l.burst, last: now}
		l.clients[ip] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens += elapsed * l.rate
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// limit adalah middleware rate limit; 429 + Retry-After bila melewati batas.
func (s *Server) limit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.limiter != nil && !s.limiter.allow(clientIP(r), time.Now()) {
			w.Header().Set("Retry-After", "1")
			writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "terlalu banyak request, coba lagi sebentar", "")
			return
		}
		next(w, r)
	}
}
