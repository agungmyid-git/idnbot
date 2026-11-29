// Package update memeriksa rilis IDNBot di GitHub Releases, mengunduh biner
// yang cocok untuk sistem ini, memverifikasi SHA-256-nya, lalu mengganti
// program yang sedang berjalan. Proses baru dijalankan oleh pemanggil
// (lihat Relaunch) setelah IDNBot berhenti dengan rapi.
package update

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// DefaultRepo adalah repositori rilis bawaan.
const DefaultRepo = "agungmyid-git/idnbot"

const (
	maxBinary   = 150 << 20 // batas ukuran satu biner
	sumsName    = "SHA256SUMS.txt"
	checkPeriod = 6 * time.Hour
)

// Release adalah rilis yang ditemukan.
type Release struct {
	Version   string    `json:"version"` // tanpa awalan "v"
	Tag       string    `json:"tag"`
	Notes     string    `json:"notes"`
	URL       string    `json:"url"`
	Published time.Time `json:"published"`
	assets    map[string]asset
}

type asset struct {
	Name string `json:"name"`
	URL  string `json:"url"` // URL API (unduh dengan Accept: application/octet-stream)
	Size int64  `json:"size"`
}

// Status adalah keadaan pembaruan untuk dashboard.
type Status struct {
	Current   string    `json:"current"`
	Latest    string    `json:"latest,omitempty"`
	Available bool      `json:"available"`
	Notes     string    `json:"notes,omitempty"`
	URL       string    `json:"url,omitempty"`
	Published time.Time `json:"published,omitempty"`
	CheckedAt time.Time `json:"checked_at,omitempty"`
	Error     string    `json:"error,omitempty"`
	CanApply  bool      `json:"can_apply"`
	Reason    string    `json:"reason,omitempty"` // mengapa tidak bisa dipasang otomatis
	Applying  bool      `json:"applying"`
	Repo      string    `json:"repo"`
}

// Updater memeriksa dan memasang pembaruan.
type Updater struct {
	Repo    string
	Token   string // token GitHub (wajib bila repositori privat)
	Current string // versi yang berjalan, tanpa "v"
	API     string // bawaan https://api.github.com (bisa diganti saat uji)
	HTTP    *http.Client
	// Exe adalah path program yang berjalan; kosong = os.Executable().
	Exe  string
	GOOS string
	Arch string

	mu       sync.Mutex
	latest   *Release
	checked  time.Time
	lastErr  string
	applying bool
}

// New membuat Updater untuk versi yang sedang berjalan.
func New(repo, token, current string) *Updater {
	if strings.TrimSpace(repo) == "" {
		repo = DefaultRepo
	}
	return &Updater{
		Repo: strings.TrimSpace(repo), Token: strings.TrimSpace(token), Current: strings.TrimPrefix(current, "v"),
		API: "https://api.github.com", HTTP: &http.Client{Timeout: 5 * time.Minute},
		GOOS: runtime.GOOS, Arch: runtime.GOARCH,
	}
}

// Status mengembalikan keadaan terakhir (tanpa memeriksa ulang).
func (u *Updater) Status() Status {
	u.mu.Lock()
	defer u.mu.Unlock()
	s := Status{Current: u.Current, CheckedAt: u.checked, Error: u.lastErr, Applying: u.applying, Repo: u.Repo}
	if r := u.latest; r != nil {
		s.Latest, s.Notes, s.URL, s.Published = r.Version, r.Notes, r.URL, r.Published
		s.Available = Newer(r.Version, u.Current)
		if s.Available {
			if _, err := u.plan(r); err != nil {
				s.Reason = err.Error()
			} else {
				s.CanApply = true
			}
		}
	}
	return s
}

// Check menanyakan rilis terbaru ke GitHub.
func (u *Updater) Check(ctx context.Context) (Status, error) {
	r, err := u.fetchLatest(ctx)
	u.mu.Lock()
	u.checked = time.Now()
	if err != nil {
		u.lastErr = err.Error()
	} else {
		u.lastErr = ""
		u.latest = r
	}
	u.mu.Unlock()
	return u.Status(), err
}

// Run memeriksa pembaruan berkala (pertama setelah delay). onNew dipanggil
// sekali untuk setiap versi baru yang ditemukan selama proses ini.
func (u *Updater) Run(ctx context.Context, delay time.Duration, onNew func(Status)) {
	seen := ""
	t := time.NewTimer(delay)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if st, err := u.Check(ctx); err == nil && st.Available && st.Latest != seen {
			seen = st.Latest
			if onNew != nil {
				onNew(st)
			}
		}
		t.Reset(checkPeriod)
	}
}

func (u *Updater) get(ctx context.Context, url, accept string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "idnbot-updater")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if u.Token != "" {
		req.Header.Set("Authorization", "Bearer "+u.Token)
	}
	return u.HTTP.Do(req)
}

func (u *Updater) fetchLatest(ctx context.Context) (*Release, error) {
	resp, err := u.get(ctx, u.API+"/repos/"+u.Repo+"/releases?per_page=20", "application/vnd.github+json")
	if err != nil {
		return nil, fmt.Errorf("tidak bisa menghubungi GitHub: %w", err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, fmt.Errorf("repositori %s tidak ditemukan — bila repositorinya privat, isi token GitHub (izin Contents: Read) di menu Tools", u.Repo)
	case resp.StatusCode == http.StatusUnauthorized:
		return nil, errors.New("token GitHub tidak valid atau kedaluwarsa (menu Tools → GitHub)")
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests:
		return nil, errors.New("batas permintaan GitHub tercapai — coba lagi nanti atau isi token GitHub")
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("GitHub menjawab HTTP %d", resp.StatusCode)
	}
	var raw []struct {
		Tag        string    `json:"tag_name"`
		Body       string    `json:"body"`
		HTMLURL    string    `json:"html_url"`
		Draft      bool      `json:"draft"`
		Prerelease bool      `json:"prerelease"`
		Published  time.Time `json:"published_at"`
		Assets     []asset   `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&raw); err != nil {
		return nil, fmt.Errorf("jawaban GitHub tidak terbaca: %w", err)
	}
	var best *Release
	for _, r := range raw {
		v := strings.TrimPrefix(r.Tag, "v")
		if r.Draft || r.Prerelease || parse(v) == nil {
			continue
		}
		if best != nil && !Newer(v, best.Version) {
			continue
		}
		rel := &Release{Version: v, Tag: r.Tag, Notes: strings.TrimSpace(r.Body), URL: r.HTMLURL, Published: r.Published, assets: map[string]asset{}}
		for _, a := range r.Assets {
			rel.assets[a.Name] = a
		}
		best = rel
	}
	if best == nil {
		return nil, errors.New("belum ada rilis di GitHub")
	}
	return best, nil
}

// target adalah satu berkas program yang akan diganti.
type target struct {
	path  string // berkas di disk
	asset asset
}

// plan menentukan berkas mana yang diganti dengan aset mana.
func (u *Updater) plan(r *Release) ([]target, error) {
	exe := u.Exe
	if exe == "" {
		e, err := os.Executable()
		if err != nil {
			return nil, err
		}
		if e2, err := filepath.EvalSymlinks(e); err == nil {
			e = e2
		}
		exe = e
	}
	if strings.Contains(filepath.ToSlash(exe), "/go-build") {
		return nil, errors.New("IDNBot dijalankan dengan `go run` — pembaruan otomatis hanya untuk program hasil build")
	}
	if _, ok := r.assets[sumsName]; !ok {
		return nil, errors.New("rilis tidak punya " + sumsName + " — tidak bisa diverifikasi")
	}
	base := "idnbot-" + r.Tag + "-" + u.GOOS + "-" + u.Arch
	ext := ""
	if u.GOOS == "windows" {
		ext = ".exe"
	}
	plain, bg := base+ext, base+"-bg"+ext
	dir := filepath.Dir(exe)
	name := strings.ToLower(filepath.Base(exe))
	var ts []target
	add := func(path, assetName string) error {
		a, ok := r.assets[assetName]
		if !ok {
			return fmt.Errorf("rilis %s belum punya program untuk %s/%s (%s)", r.Tag, u.GOOS, u.Arch, assetName)
		}
		for _, t := range ts {
			if strings.EqualFold(t.path, path) {
				return nil
			}
		}
		ts = append(ts, target{path: path, asset: a})
		return nil
	}
	// Program yang sedang berjalan.
	if u.GOOS == "windows" && strings.Contains(name, "-bg") {
		if err := add(exe, bg); err != nil {
			return nil, err
		}
	} else if err := add(exe, plain); err != nil {
		return nil, err
	}
	// Pasangannya di Windows (idnbot.exe ↔ idnbot-bg.exe) ikut diperbarui.
	if u.GOOS == "windows" {
		for file, as := range map[string]string{"idnbot.exe": plain, "idnbot-bg.exe": bg} {
			p := filepath.Join(dir, file)
			if _, err := os.Stat(p); err == nil {
				if err := add(p, as); err != nil {
					return nil, err
				}
			}
		}
	}
	// Folder harus bisa ditulisi.
	probe := filepath.Join(dir, ".idnbot-update-probe")
	if err := os.WriteFile(probe, nil, 0o600); err != nil {
		return nil, writeHint(dir, err)
	}
	os.Remove(probe)
	return ts, nil
}

// OldSuffix adalah akhiran program lama yang disisihkan saat pembaruan.
const OldSuffix = ".old"

// ErrBusy berarti pembaruan lain sedang berjalan.
var ErrBusy = errors.New("pembaruan sedang berjalan")

// Apply mengunduh rilis terbaru, memverifikasi SHA-256, lalu mengganti
// program di disk. Program yang sedang berjalan tetap berjalan sampai
// pemanggil memulai ulang (Relaunch). Mengembalikan versi yang dipasang.
func (u *Updater) Apply(ctx context.Context) (string, error) {
	u.mu.Lock()
	if u.applying {
		u.mu.Unlock()
		return "", ErrBusy
	}
	u.applying = true
	u.mu.Unlock()
	defer func() { u.mu.Lock(); u.applying = false; u.mu.Unlock() }()

	r, err := u.fetchLatest(ctx)
	if err != nil {
		return "", err
	}
	u.mu.Lock()
	u.latest, u.checked = r, time.Now()
	u.mu.Unlock()
	if !Newer(r.Version, u.Current) {
		return "", fmt.Errorf("sudah versi terbaru (v%s)", u.Current)
	}
	ts, err := u.plan(r)
	if err != nil {
		return "", err
	}
	sums, err := u.checksums(ctx, r.assets[sumsName])
	if err != nil {
		return "", err
	}
	// Unduh semua dulu ke berkas sementara; baru ganti bila semuanya lolos.
	tmp := make([]string, len(ts))
	defer func() {
		for _, p := range tmp {
			if p != "" {
				os.Remove(p)
			}
		}
	}()
	for i, t := range ts {
		want, ok := sums[t.asset.Name]
		if !ok {
			return "", fmt.Errorf("%s tidak tercantum di %s", t.asset.Name, sumsName)
		}
		p, err := u.download(ctx, t.asset, filepath.Dir(t.path), want)
		if err != nil {
			return "", err
		}
		tmp[i] = p
	}
	for i, t := range ts {
		if err := replace(t.path, tmp[i]); err != nil {
			return "", fmt.Errorf("gagal mengganti %s: %w", filepath.Base(t.path), err)
		}
		tmp[i] = ""
	}
	return r.Version, nil
}

func (u *Updater) checksums(ctx context.Context, a asset) (map[string]string, error) {
	resp, err := u.get(ctx, a.URL, "application/octet-stream")
	if err != nil {
		return nil, fmt.Errorf("gagal mengunduh %s: %w", sumsName, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gagal mengunduh %s: HTTP %d", sumsName, resp.StatusCode)
	}
	out := map[string]string{}
	sc := bufio.NewScanner(io.LimitReader(resp.Body, 1<<20))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && len(f[0]) == 64 {
			out[strings.TrimPrefix(f[1], "*")] = strings.ToLower(f[0])
		}
	}
	return out, sc.Err()
}

func (u *Updater) download(ctx context.Context, a asset, dir, wantSum string) (string, error) {
	if a.Size > maxBinary {
		return "", fmt.Errorf("%s terlalu besar (%d byte)", a.Name, a.Size)
	}
	resp, err := u.get(ctx, a.URL, "application/octet-stream")
	if err != nil {
		return "", fmt.Errorf("gagal mengunduh %s: %w", a.Name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("gagal mengunduh %s: HTTP %d", a.Name, resp.StatusCode)
	}
	f, err := os.CreateTemp(dir, ".idnbot-update-*")
	if err != nil {
		return "", err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, maxBinary+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > maxBinary {
		err = fmt.Errorf("%s melebihi batas ukuran", a.Name)
	}
	if err == nil && hex.EncodeToString(h.Sum(nil)) != wantSum {
		err = fmt.Errorf("checksum %s tidak cocok — unduhan rusak atau dimodifikasi, pembaruan dibatalkan", a.Name)
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	os.Chmod(f.Name(), 0o755)
	return f.Name(), nil
}

// replace mengganti path dengan berkas baru. Berkas lama dipindah ke
// path+".old" dulu (Windows mengizinkan mengganti nama program yang sedang
// berjalan, tetapi tidak menimpanya); dihapus saat start berikutnya.
func replace(path, newFile string) error {
	old := path + OldSuffix
	os.Remove(old)
	hadOld := false
	if _, err := os.Stat(path); err == nil {
		if err := os.Rename(path, old); err != nil {
			return err
		}
		hadOld = true
	}
	if err := os.Rename(newFile, path); err != nil {
		if hadOld {
			os.Rename(old, path) // kembalikan
		}
		return err
	}
	return nil
}

// Cleanup menghapus sisa program lama (*.old) dari pembaruan sebelumnya.
func Cleanup(exe string) {
	if exe == "" {
		var err error
		if exe, err = os.Executable(); err != nil {
			return
		}
	}
	dir := filepath.Dir(exe)
	matches, _ := filepath.Glob(filepath.Join(dir, "*"+OldSuffix))
	for _, m := range matches {
		if strings.HasPrefix(strings.ToLower(filepath.Base(m)), "idnbot") {
			os.Remove(m)
		}
	}
	tmps, _ := filepath.Glob(filepath.Join(dir, ".idnbot-update-*"))
	for _, m := range tmps {
		os.Remove(m)
	}
}

// Newer melaporkan apakah versi a lebih baru dari b (SemVer MAYOR.MINOR.PATCH).
func Newer(a, b string) bool {
	pa, pb := parse(a), parse(b)
	if pa == nil {
		return false
	}
	if pb == nil {
		return true
	}
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parse(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		return nil // pra-rilis tidak dipakai
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return nil
	}
	out := make([]int, 3)
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil
		}
		out[i] = n
	}
	return out
}

// writeHint menjelaskan kenapa folder program tidak bisa ditulisi dan cara
// memperbaikinya (systemd yang dikunci, partisi hanya-baca, Docker, izin).
func writeHint(dir string, err error) error {
	switch {
	case errors.Is(err, syscall.EROFS):
		switch {
		case os.Getenv("INVOCATION_ID") != "":
			return fmt.Errorf("folder program %s hanya-baca — layanan systemd IDNBot mengunci folder ini (ProtectSystem/ReadOnlyPaths); tambahkan ReadWritePaths=%s lewat \"sudo systemctl edit idnbot\", lalu restart layanan", dir, dir)
		case inContainer():
			return fmt.Errorf("folder program %s hanya-baca — IDNBot berjalan di dalam container; perbarui dengan menarik image baru", dir)
		default:
			return fmt.Errorf("folder program %s ada di partisi hanya-baca — pasang ulang dengan izin tulis (mis. \"sudo mount -o remount,rw\" dan ubah ro→rw di /etc/fstab)", dir)
		}
	case errors.Is(err, os.ErrPermission):
		return fmt.Errorf("IDNBot tidak punya izin menulis ke folder program %s — jadikan folder itu milik pengguna yang menjalankan IDNBot (mis. \"sudo chown -R <pengguna> %s\")", dir, dir)
	}
	return fmt.Errorf("folder program %s tidak bisa ditulisi: %w", dir, err)
}

func inContainer() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	b, _ := os.ReadFile("/proc/1/cgroup")
	return strings.Contains(string(b), "docker") || strings.Contains(string(b), "containerd") || strings.Contains(string(b), "kubepods")
}
