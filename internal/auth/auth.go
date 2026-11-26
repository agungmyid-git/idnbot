// Package auth mengatur masuk ke dashboard IDNBot.
//
// Dua cara yang diterima sebagai "Authorization: Bearer …":
//   - token dashboard (auth_token) — dibuat saat setup, untuk API & cadangan;
//   - sesi masuk — didapat dengan kode 6 angka yang dikirim ke Telegram
//     pemilik. Sesi ditandatangani HMAC dengan token dashboard, jadi tidak
//     perlu disimpan di server, tetap berlaku setelah IDNBot dimuat ulang,
//     dan otomatis batal semua bila token dashboard diganti.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"
)

const sessionPrefix = "s1."

// Check melaporkan apakah nilai header Authorization sah untuk secret
// (token dashboard). Kosongnya secret berarti autentikasi tidak aktif.
func Check(secret, header string) bool {
	if secret == "" {
		return true
	}
	got := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if got == "" {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(got), []byte(secret)) == 1 {
		return true
	}
	_, ok := VerifySession(secret, got)
	return ok
}

// NewSession membuat token sesi yang berlaku selama ttl.
func NewSession(secret string, ttl time.Duration) (string, time.Time) {
	exp := time.Now().Add(ttl).Truncate(time.Second)
	body := make([]byte, 8+12)
	binary.BigEndian.PutUint64(body, uint64(exp.Unix()))
	rand.Read(body[8:])
	b := base64.RawURLEncoding.EncodeToString(body)
	return sessionPrefix + b + "." + sign(secret, b), exp
}

// VerifySession memeriksa tanda tangan & masa berlaku token sesi.
func VerifySession(secret, tok string) (time.Time, bool) {
	if secret == "" || !strings.HasPrefix(tok, sessionPrefix) {
		return time.Time{}, false
	}
	parts := strings.Split(strings.TrimPrefix(tok, sessionPrefix), ".")
	if len(parts) != 2 || !hmac.Equal([]byte(parts[1]), []byte(sign(secret, parts[0]))) {
		return time.Time{}, false
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || len(body) != 20 {
		return time.Time{}, false
	}
	exp := time.Unix(int64(binary.BigEndian.Uint64(body)), 0)
	return exp, time.Now().Before(exp)
}

func sign(secret, msg string) string {
	m := hmac.New(sha256.New, []byte("idnbot-session|"+secret))
	m.Write([]byte(msg))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// Kode masuk lewat Telegram.
const (
	CodeTTL     = 5 * time.Minute
	maxAttempts = 5 // salah ketik per kode
	maxSends    = 3 // kode per jendela waktu
	sendWindow  = 10 * time.Minute
	codeDigits  = 6
)

var (
	ErrTooMany   = errors.New("terlalu banyak permintaan kode — tunggu beberapa menit")
	ErrNoCode    = errors.New("minta kode baru dulu")
	ErrExpired   = errors.New("kode sudah kedaluwarsa — minta kode baru")
	ErrWrongCode = errors.New("kode salah — periksa lagi angka di Telegram")
	ErrLocked    = errors.New("terlalu banyak percobaan salah — minta kode baru")
)

// Codes menyimpan satu kode masuk yang aktif (hanya hash-nya).
type Codes struct {
	mu       sync.Mutex
	hash     []byte
	expires  time.Time
	attempts int
	sends    []time.Time
	now      func() time.Time
}

// NewCodes membuat penyimpan kode.
func NewCodes() *Codes { return &Codes{now: time.Now} }

// Issue membuat kode baru (menggantikan kode sebelumnya).
func (c *Codes) Issue() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	recent := c.sends[:0]
	for _, t := range c.sends {
		if now.Sub(t) < sendWindow {
			recent = append(recent, t)
		}
	}
	c.sends = recent
	if len(c.sends) >= maxSends {
		return "", ErrTooMany
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%0*d", codeDigits, n.Int64())
	h := sha256.Sum256([]byte(code))
	c.hash, c.expires, c.attempts = h[:], now.Add(CodeTTL), 0
	c.sends = append(c.sends, now)
	return code, nil
}

// Verify memeriksa kode; kode yang benar langsung hangus (sekali pakai).
func (c *Codes) Verify(code string) error {
	code = strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, code)
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case c.hash == nil:
		return ErrNoCode
	case c.now().After(c.expires):
		c.hash = nil
		return ErrExpired
	case c.attempts >= maxAttempts:
		return ErrLocked
	}
	h := sha256.Sum256([]byte(code))
	if subtle.ConstantTimeCompare(h[:], c.hash) != 1 {
		c.attempts++
		if c.attempts >= maxAttempts {
			c.hash = nil
			return ErrLocked
		}
		return ErrWrongCode
	}
	c.hash = nil
	return nil
}
