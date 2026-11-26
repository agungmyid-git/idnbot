package auth

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestSessionAndCheck(t *testing.T) {
	secret := "rahasia-dashboard"
	tok, exp := NewSession(secret, time.Hour)
	if !strings.HasPrefix(tok, "s1.") || time.Until(exp) < 59*time.Minute {
		t.Fatalf("sesi: %q %v", tok, exp)
	}
	if !Check(secret, "Bearer "+tok) || !Check(secret, "Bearer "+secret) {
		t.Fatal("sesi/token sah ditolak")
	}
	for _, bad := range []string{"", "Bearer ", "Bearer salah", "Bearer " + tok + "x", "Bearer " + strings.Replace(tok, "s1.", "s1.A", 1)} {
		if Check(secret, bad) {
			t.Errorf("diterima: %q", bad)
		}
	}
	// Token dashboard diganti → semua sesi batal.
	if Check("token-baru", "Bearer "+tok) {
		t.Fatal("sesi lama masih berlaku setelah token diganti")
	}
	// Kedaluwarsa.
	old, _ := NewSession(secret, -time.Minute)
	if Check(secret, "Bearer "+old) {
		t.Fatal("sesi kedaluwarsa diterima")
	}
	if !Check("", "") {
		t.Fatal("tanpa secret, autentikasi harus nonaktif")
	}
}

func TestCodes(t *testing.T) {
	now := time.Now()
	c := NewCodes()
	c.now = func() time.Time { return now }
	if err := c.Verify("123456"); !errors.Is(err, ErrNoCode) {
		t.Fatal(err)
	}
	code, err := c.Issue()
	if err != nil || len(code) != 6 {
		t.Fatalf("issue: %q %v", code, err)
	}
	if err := c.Verify("000000x"); !errors.Is(err, ErrWrongCode) && code != "000000" {
		t.Fatal(err)
	}
	if err := c.Verify(code[:3] + " " + code[3:]); err != nil { // spasi diabaikan
		t.Fatalf("kode benar ditolak: %v", err)
	}
	if err := c.Verify(code); !errors.Is(err, ErrNoCode) {
		t.Fatal("kode bisa dipakai dua kali")
	}
	// Kedaluwarsa.
	code, _ = c.Issue()
	now = now.Add(CodeTTL + time.Second)
	if err := c.Verify(code); !errors.Is(err, ErrExpired) {
		t.Fatal(err)
	}
	// Batas permintaan: 3 kode per 10 menit (dua sudah dipakai di atas).
	if _, err := c.Issue(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Issue(); !errors.Is(err, ErrTooMany) {
		t.Fatalf("batas kirim: %v", err)
	}
	now = now.Add(11 * time.Minute)
	code, err = c.Issue()
	if err != nil {
		t.Fatal(err)
	}
	// Terkunci setelah 5 kali salah.
	wrong := "999999"
	if code == wrong {
		wrong = "888888"
	}
	for i := 0; i < 4; i++ {
		if err := c.Verify(wrong); !errors.Is(err, ErrWrongCode) {
			t.Fatal(err)
		}
	}
	if err := c.Verify(wrong); !errors.Is(err, ErrLocked) {
		t.Fatal(err)
	}
	if err := c.Verify(code); err == nil {
		t.Fatal("kode benar diterima setelah terkunci")
	}
}
