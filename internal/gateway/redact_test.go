package gateway

import (
	"strings"
	"testing"
)

func TestRedactSecrets(t *testing.T) {
	SetSecrets([]string{"dash-token-1234567", "pendek"})
	defer SetSecrets(nil)
	secrets := map[string]string{
		"pakai kunci sk-or-v1-0123456789abcdefghijABCDEFGHIJ ya":                             "sk-or-v1-0123456789",
		"kunci Claude sk-ant-api03-AbCdEfGhIjKlMnOpQrStUvWx":                                 "sk-ant-api03",
		"token github ghp_0123456789abcdefghijABCDEFGHIJabcd":                                "ghp_0123",
		"github_pat_11ABCDEFG0123456789_abcdefghijklmnopqrstuvwxyz":                          "github_pat_11",
		"google AIzaSyA-0123456789abcdefghijklmnopqrstu":                                     "AIzaSy",
		"aws AKIAIOSFODNN7EXAMPLE":                                                           "AKIAIOSFODNN7EXAMPLE",
		"bot 123456789:AAHdqTcvCH1vGWJxfSeofSAs0K5PALDsaw0":                                  "AAHdqTcv",
		"jwt eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkw.SflKxwRJSMeKKF2QT4fwpMeJ":         "eyJhbGci",
		"password: Rahasia!2026":                                                             "Rahasia!2026",
		"kata sandi wifi adalah kucingoren99":                                                "kucingoren99",
		"pin saya = 482913":                                                                  "482913",
		"token dashboard dash-token-1234567 jangan dibagikan":                                "dash-token-1234567",
		"-----BEGIN OPENSSH PRIVATE KEY-----\nb3BlbnNzaA\n-----END OPENSSH PRIVATE KEY-----": "b3BlbnNzaA",
	}
	for in, leak := range secrets {
		out := Redact(in)
		if strings.Contains(out, leak) || !strings.Contains(out, SecretMask) {
			t.Errorf("tidak tersamar: %q → %q", in, out)
		}
	}
	// Teks biasa tidak boleh berubah.
	for _, ok := range []string{
		"tolong reset password akun saya", "kirim pin lokasi rapat", "berapa token yang terpakai bulan ini?",
		"pendek", "skor 10-2 untuk tim kita", "sk-1 adalah kode ruang",
	} {
		if out := Redact(ok); out != ok {
			t.Errorf("teks biasa ikut berubah: %q → %q", ok, out)
		}
	}
}
