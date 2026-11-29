package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"0.21.0", "0.20.0", true}, {"0.20.1", "0.20.0", true}, {"1.0.0", "0.99.9", true},
		{"0.20.0", "0.20.0", false}, {"0.19.9", "0.20.0", false}, {"v0.21.0", "0.20.0", true},
		{"0.21.0-rc1", "0.20.0", false}, {"rusak", "0.20.0", false}, {"0.10.0", "0.9.0", true},
	}
	for _, c := range cases {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q,%q)=%v, mau %v", c.a, c.b, got, c.want)
		}
	}
}

// fakeGitHub meniru API rilis GitHub. files: nama aset → isi.
func fakeGitHub(t *testing.T, tag string, files map[string][]byte, tamper string) *httptest.Server {
	t.Helper()
	var sums strings.Builder
	for name, b := range files {
		h := sha256.Sum256(b)
		if name == tamper {
			h = sha256.Sum256([]byte("lain"))
		}
		fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(h[:]), name)
	}
	all := map[string][]byte{"SHA256SUMS.txt": []byte(sums.String())}
	for k, v := range files {
		all[k] = v
	}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer rahasia" {
			http.Error(w, "not found", http.StatusNotFound) // perilaku repo privat
			return
		}
		switch {
		case r.URL.Path == "/repos/pemilik/idnbot/releases":
			var assets []map[string]any
			for name, b := range all {
				assets = append(assets, map[string]any{"name": name, "url": srv.URL + "/dl/" + name, "size": len(b)})
			}
			json.NewEncoder(w).Encode([]map[string]any{
				{"tag_name": "v0.99.0-rc1", "prerelease": true},
				{"tag_name": tag, "body": "- fitur baru", "html_url": "https://github.com/x", "assets": assets},
				{"tag_name": "v0.1.0", "assets": []any{}},
			})
		case strings.HasPrefix(r.URL.Path, "/dl/"):
			if r.Header.Get("Accept") != "application/octet-stream" {
				http.Error(w, "accept", http.StatusBadRequest)
				return
			}
			b, ok := all[strings.TrimPrefix(r.URL.Path, "/dl/")]
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Write(b)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newTest(srv *httptest.Server, exe, goos string) *Updater {
	u := New("pemilik/idnbot", "rahasia", "0.20.0")
	u.API, u.Exe, u.GOOS, u.Arch = srv.URL, exe, goos, "amd64"
	return u
}

func TestCheckAndApplyWindowsPair(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "idnbot-bg.exe")
	os.WriteFile(exe, []byte("lama-bg"), 0o755)
	os.WriteFile(filepath.Join(dir, "idnbot.exe"), []byte("lama"), 0o755)
	srv := fakeGitHub(t, "v0.21.0", map[string][]byte{
		"idnbot-v0.21.0-windows-amd64.exe":    []byte("baru"),
		"idnbot-v0.21.0-windows-amd64-bg.exe": []byte("baru-bg"),
	}, "")
	u := newTest(srv, exe, "windows")
	st, err := u.Check(context.Background())
	if err != nil || !st.Available || st.Latest != "0.21.0" || !st.CanApply || st.Notes != "- fitur baru" {
		t.Fatalf("status: %+v %v", st, err)
	}
	ver, err := u.Apply(context.Background())
	if err != nil || ver != "0.21.0" {
		t.Fatalf("apply: %q %v", ver, err)
	}
	for file, want := range map[string]string{"idnbot-bg.exe": "baru-bg", "idnbot.exe": "baru", "idnbot-bg.exe.old": "lama-bg", "idnbot.exe.old": "lama"} {
		if b, _ := os.ReadFile(filepath.Join(dir, file)); string(b) != want {
			t.Errorf("%s = %q, mau %q", file, b, want)
		}
	}
	Cleanup(exe)
	if _, err := os.Stat(exe + ".old"); !os.IsNotExist(err) {
		t.Error("berkas .old tidak dibersihkan")
	}
}

func TestApplyRejectsBadChecksum(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "idnbot")
	os.WriteFile(exe, []byte("lama"), 0o755)
	srv := fakeGitHub(t, "v0.21.0", map[string][]byte{"idnbot-v0.21.0-linux-amd64": []byte("jahat")}, "idnbot-v0.21.0-linux-amd64")
	u := newTest(srv, exe, "linux")
	if _, err := u.Apply(context.Background()); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("harus gagal checksum, dapat %v", err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "lama" {
		t.Fatalf("program lama berubah: %q", b)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".idnbot-update-*")); len(left) > 0 {
		t.Fatalf("berkas sementara tertinggal: %v", left)
	}
}

func TestMissingAssetAndPrivateRepo(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "idnbot")
	os.WriteFile(exe, []byte("lama"), 0o755)
	srv := fakeGitHub(t, "v0.21.0", map[string][]byte{"idnbot-v0.21.0-windows-amd64.exe": []byte("x")}, "")
	u := newTest(srv, exe, "linux")
	u.Arch = "arm64"
	st, err := u.Check(context.Background())
	if err != nil || !st.Available || st.CanApply || !strings.Contains(st.Reason, "linux/arm64") {
		t.Fatalf("status: %+v %v", st, err)
	}
	u.Token = ""
	if _, err := u.Check(context.Background()); err == nil || !strings.Contains(err.Error(), "token GitHub") {
		t.Fatalf("repo privat tanpa token: %v", err)
	}
}

func TestAlreadyLatest(t *testing.T) {
	dir := t.TempDir()
	srv := fakeGitHub(t, "v0.20.0", map[string][]byte{"idnbot-v0.20.0-linux-amd64": []byte("x")}, "")
	u := newTest(srv, filepath.Join(dir, "idnbot"), "linux")
	st, err := u.Check(context.Background())
	if err != nil || st.Available {
		t.Fatalf("status: %+v %v", st, err)
	}
	if _, err := u.Apply(context.Background()); err == nil {
		t.Fatal("apply harus menolak bila sudah terbaru")
	}
}

func TestWriteHint(t *testing.T) {
	ro := &os.PathError{Op: "open", Path: "/x/.probe", Err: syscall.EROFS}
	t.Setenv("INVOCATION_ID", "abc")
	if e := writeHint("/data/idnbot/bin", ro).Error(); !strings.Contains(e, "sudo /data/idnbot/bin/idnbot install") {
		t.Fatalf("systemd: %s", e)
	}
	t.Setenv("INVOCATION_ID", "")
	if e := writeHint("/x", ro).Error(); !strings.Contains(e, "hanya-baca") {
		t.Fatalf("ro: %s", e)
	}
	perm := &os.PathError{Op: "open", Path: "/x/.probe", Err: os.ErrPermission}
	if e := writeHint("/x", perm).Error(); !strings.Contains(e, "chown") {
		t.Fatalf("izin: %s", e)
	}
}
