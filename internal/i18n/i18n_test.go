package i18n

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestEN(t *testing.T) {
	cases := map[string]string{
		"memori tidak ditemukan": "memory not found",
		"gagal membuat cadangan: gagal menyalin database: disk penuh":                           "failed to create backup: failed to copy database: disk penuh",
		"cadangan dibuat oleh IDNBot yang lebih baru (skema 12 > 9) — perbarui IDNBot dulu":     "the backup was made by a newer IDNBot (schema 12 > 9) — update IDNBot first",
		`skill "balas-email" sudah terpasang`:                                                   `skill "balas-email" is already installed`,
		"pesan yang tidak dikenal":                                                              "pesan yang tidak dikenal",
		"Folder vault tidak ditemukan: D:\\Vault — salin path folder vault dari File Explorer.": "Vault folder not found: D:\\Vault — copy the vault folder path from File Explorer.",
	}
	for in, want := range cases {
		if got := EN(in); got != want {
			t.Errorf("EN(%q)\n got  %q\n want %q", in, got, want)
		}
	}
}

func TestCatalogVerbsMatch(t *testing.T) {
	for id, en := range catalog {
		a, b := verb.FindAllString(id, -1), verb.FindAllString(en, -1)
		if len(a) != len(b) {
			t.Errorf("jumlah verb beda: %q → %q", id, en)
		}
	}
}

func TestMiddleware(t *testing.T) {
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(Translate(w, "task tidak ditemukan")))
	}))
	for lang, want := range map[string]string{"en": "task not found", "": "task tidak ditemukan", "id": "task tidak ditemukan"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/", nil)
		if lang != "" {
			req.Header.Set(Header, lang)
		}
		h.ServeHTTP(rec, req)
		if rec.Body.String() != want {
			t.Errorf("lang %q: %q", lang, rec.Body.String())
		}
	}
}

// composed adalah contoh lengkap pesan yang disusun dari beberapa bagian.
var composed = map[string]string{
	"Folder vault tidak ditemukan: ": "Folder vault tidak ditemukan: D:\\Vault — salin path folder vault dari File Explorer.",
	"Token ditolak Telegram: ":       "Token ditolak Telegram: token sudah tidak berlaku (mungkin sudah di-/revoke) — pakai token terbaru dari @BotFather. (Unauthorized)",
	"Komputer ini tidak bisa menghubungi server Telegram (api.telegram.org) — token belum diperiksa. ": "Komputer ini tidak bisa menghubungi server Telegram (api.telegram.org) — token belum diperiksa. " +
		"Kemungkinan jaringan kantor/publik memblokir Telegram, butuh proxy (jalankan dengan $env:HTTPS_PROXY), atau firewall/antivirus menahan idnbot. " +
		"Coba jaringan lain (mis. hotspot HP). (dial tcp: timeout)",
}

func TestComposed(t *testing.T) {
	want := map[string]string{
		"Token ditolak Telegram: ": "Telegram rejected the token: the token is no longer valid (maybe it was /revoke-d) — use the latest token from @BotFather. (Unauthorized)",
	}
	for k, full := range composed {
		got := EN(full)
		if got == full {
			t.Errorf("tidak diterjemahkan: %q", full)
		}
		if w, ok := want[k]; ok && got != w {
			t.Errorf("got %q want %q", got, w)
		}
	}
}

// TestCoverage memastikan setiap pesan galat yang dikirim ke dashboard
// (writeError/writeErr) punya terjemahan. Bila tes ini gagal setelah
// menambah pesan baru, tambahkan terjemahannya di catalog.go.
func TestCoverage(t *testing.T) {
	re := regexp.MustCompile(`(?:writeError\(w, [^,]+, "[A-Z_]+", |writeErr\(w, [^,]+, )("(?:[^"\\]|\\.)*")`)
	var missing []string
	for _, dir := range []string{"../api", "../setup"} {
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			src, _ := os.ReadFile(f)
			for _, m := range re.FindAllSubmatch(src, -1) {
				lit, err := strconv.Unquote(string(m[1]))
				if err != nil || !regexp.MustCompile(`[a-z]{3}`).MatchString(lit) {
					continue
				}
				// Pesan yang disambung dengan nilai lain: uji dengan contoh nilai.
				sample := lit
				if strings.HasSuffix(lit, ": ") || strings.HasSuffix(lit, ":") || strings.HasSuffix(lit, " ") {
					sample = lit + "x"
				}
				if strings.HasSuffix(lit, `skill "`) {
					sample = lit + `x" sudah terpasang`
				}
				if full, ok := composed[lit]; ok {
					sample = full
				}
				if EN(sample) == sample {
					missing = append(missing, filepath.Base(f)+": "+lit)
				}
			}
		}
	}
	if len(missing) > 0 {
		t.Fatalf("%d pesan belum diterjemahkan:\n%s", len(missing), strings.Join(missing, "\n"))
	}
}

func TestUpdateHintsTranslated(t *testing.T) {
	for _, s := range []string{
		`folder program /data/idnbot/bin hanya-baca — layanan systemd IDNBot mengunci folder ini (ProtectSystem/ReadOnlyPaths); tambahkan ReadWritePaths=/data/idnbot/bin lewat "sudo systemctl edit idnbot", lalu restart layanan`,
		`folder program /x ada di partisi hanya-baca — pasang ulang dengan izin tulis (mis. "sudo mount -o remount,rw" dan ubah ro→rw di /etc/fstab)`,
	} {
		if EN(s) == s {
			t.Errorf("belum diterjemahkan: %s", s)
		}
	}
}
