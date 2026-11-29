// Package backup membuat cadangan lengkap IDNBot (.zip: database, skill
// pasangan sendiri, dan — bila dipilih — berkas pengaturan), memeriksanya,
// dan memulihkannya. Pemulihan dua tahap: Stage menyiapkan isi cadangan di
// folder "restore-pending", lalu ApplyPending memasangnya saat IDNBot dimuat
// ulang (database sedang tertutup), setelah membuat cadangan pengaman.
package backup

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/config"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// Paths adalah lokasi data IDNBot.
type Paths struct {
	DB      string // berkas database (idnbot.db)
	Config  string // berkas pengaturan (idnbot.config.json)
	Skills  string // folder skill pasangan sendiri
	Backups string // folder cadangan
	CopyDir string // folder salinan tambahan (opsional, mis. Google Drive)
}

// Keep adalah jumlah cadangan yang disimpan per folder (yang lama dihapus).
const Keep = 10

const (
	manifestName = "manifest.json"
	dbName       = "idnbot.db"
	configName   = "idnbot.config.json"
	keyName      = config.KeyName // kunci rahasia pengaturan (ikut bila pengaturan ikut)
	skillsPrefix = "skills/"
	pendingDir   = "restore-pending"
	maxEntry     = 2 << 30 // batas satu berkas di dalam zip saat dibuka
)

// Manifest menjelaskan isi cadangan.
type Manifest struct {
	App        string    `json:"app"`
	Version    string    `json:"version"`
	Created    time.Time `json:"created"`
	Schema     int       `json:"schema"`
	Kind       string    `json:"kind"` // manual | otomatis | pengaman | unggahan
	WithConfig bool      `json:"with_config"`
	Skills     int       `json:"skills"`
}

// Info adalah satu cadangan di folder.
type Info struct {
	Name      string    `json:"name"`
	SizeBytes int64     `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
	Kind      string    `json:"kind"`
}

// Summary adalah hasil pemeriksaan cadangan sebelum dipulihkan.
type Summary struct {
	Name       string    `json:"name"`
	Version    string    `json:"version,omitempty"`
	Created    time.Time `json:"created,omitempty"`
	Schema     int       `json:"schema"`
	Memories   int       `json:"memories"`
	Messages   int       `json:"messages"`
	Agents     int       `json:"agents"`
	Tasks      int       `json:"tasks"`
	WithConfig bool      `json:"with_config"`
	Skills     int       `json:"skills"`
}

var nameRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,120}\.(zip|db)$`)

// ValidName memastikan nama berkas cadangan aman (tanpa folder).
func ValidName(name string) bool { return nameRe.MatchString(name) && !strings.Contains(name, "..") }

// Create membuat cadangan .zip di folder Backups (dan salinan di CopyDir
// bila diisi). kind: "manual", "otomatis", atau "pengaman".
func Create(st *store.Store, p Paths, version string, withConfig bool, kind string) (Info, error) {
	if err := os.MkdirAll(p.Backups, 0o750); err != nil {
		return Info{}, fmt.Errorf("gagal membuat folder cadangan: %w", err)
	}
	tmpDir, err := os.MkdirTemp(p.Backups, ".tmp-")
	if err != nil {
		return Info{}, err
	}
	defer os.RemoveAll(tmpDir)
	dbCopy := filepath.Join(tmpDir, dbName)
	if err := st.Backup(dbCopy); err != nil {
		return Info{}, fmt.Errorf("gagal menyalin database: %w", err)
	}
	now := time.Now()
	label := map[string]string{"otomatis": "-otomatis", "pengaman": "-pengaman"}[kind]
	name := "idnbot-backup-" + now.Format("20060102-150405") + label + ".zip"
	out := filepath.Join(tmpDir, name)
	m := Manifest{App: "idnbot", Version: version, Created: now.UTC(), Schema: store.LatestSchema, Kind: kind}
	if err := writeZip(out, dbCopy, p, withConfig, &m); err != nil {
		return Info{}, err
	}
	final := filepath.Join(p.Backups, name)
	if err := os.Rename(out, final); err != nil {
		return Info{}, err
	}
	prune(p.Backups)
	if p.CopyDir != "" {
		if err := copyTo(final, p.CopyDir); err != nil {
			return Info{}, fmt.Errorf("cadangan dibuat, tetapi gagal disalin ke %s: %w", p.CopyDir, err)
		}
	}
	fi, _ := os.Stat(final)
	return Info{Name: name, SizeBytes: fi.Size(), CreatedAt: now, Kind: kind}, nil
}

func writeZip(out, dbCopy string, p Paths, withConfig bool, m *Manifest) error {
	f, err := os.OpenFile(out, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	add := func(name, src string) error {
		in, err := os.Open(src)
		if err != nil {
			return err
		}
		defer in.Close()
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Now()})
		if err != nil {
			return err
		}
		_, err = io.Copy(w, in)
		return err
	}
	err = add(dbName, dbCopy)
	if err == nil && withConfig && p.Config != "" {
		if _, serr := os.Stat(p.Config); serr == nil {
			err = add(configName, p.Config)
			m.WithConfig = err == nil
			if kp := config.KeyPath(p.Config); err == nil {
				if _, kerr := os.Stat(kp); kerr == nil {
					err = add(keyName, kp)
				}
			}
		}
	}
	if err == nil && p.Skills != "" {
		err = filepath.WalkDir(p.Skills, func(path string, d fs.DirEntry, werr error) error {
			if werr != nil || d.IsDir() {
				return nil
			}
			rel, rerr := filepath.Rel(p.Skills, path)
			if rerr != nil {
				return nil
			}
			if strings.HasSuffix(strings.ToLower(rel), ".md") {
				m.Skills++
			}
			return add(skillsPrefix+filepath.ToSlash(rel), path)
		})
	}
	if err == nil {
		var w io.Writer
		if w, err = zw.Create(manifestName); err == nil {
			err = json.NewEncoder(w).Encode(m)
		}
	}
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func copyTo(src, dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	dst := filepath.Join(dir, filepath.Base(src))
	if err := copyFile(src, dst+".part"); err != nil {
		os.Remove(dst + ".part")
		return err
	}
	if err := os.Rename(dst+".part", dst); err != nil {
		return err
	}
	prune(dir)
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// List mengembalikan cadangan di folder, terbaru dulu.
func List(dir string) []Info {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []Info{}
	}
	out := []Info{}
	for _, e := range entries {
		if e.IsDir() || !ValidName(e.Name()) {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		kind := "manual"
		switch {
		case strings.Contains(e.Name(), "-otomatis"):
			kind = "otomatis"
		case strings.Contains(e.Name(), "-pengaman"):
			kind = "pengaman"
		case strings.Contains(e.Name(), "-unggahan"):
			kind = "unggahan"
		case strings.HasSuffix(e.Name(), ".db"):
			kind = "database"
		}
		out = append(out, Info{Name: e.Name(), SizeBytes: fi.Size(), CreatedAt: fi.ModTime(), Kind: kind})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

// prune menyisakan Keep cadangan terbaru per jenis (cadangan pengaman dan
// unggahan dihitung terpisah agar tidak terdorong keluar oleh cadangan harian).
func prune(dir string) {
	groups := map[string][]Info{}
	for _, i := range List(dir) {
		groups[i.Kind] = append(groups[i.Kind], i)
	}
	for _, g := range groups {
		for _, old := range g[min(len(g), Keep):] {
			os.Remove(filepath.Join(dir, old.Name))
		}
	}
}

// Inspect memeriksa cadangan (.zip atau .db): bisa dibuka, utuh, dan
// skemanya tidak lebih baru dari program ini.
func Inspect(path string) (Summary, error) {
	work, err := os.MkdirTemp(filepath.Dir(path), ".inspect-")
	if err != nil {
		return Summary{}, err
	}
	defer os.RemoveAll(work)
	sum, err := extract(path, work)
	if err != nil {
		return Summary{}, err
	}
	sum.Name = filepath.Base(path)
	return sum, nil
}

// extract membuka cadangan ke folder dst (dst/idnbot.db, dst/idnbot.config.json,
// dst/skills/...) lalu memeriksa database-nya.
func extract(path, dst string) (Summary, error) {
	var sum Summary
	if strings.HasSuffix(strings.ToLower(path), ".db") {
		if err := copyFile(path, filepath.Join(dst, dbName)); err != nil {
			return sum, err
		}
	} else {
		zr, err := zip.OpenReader(path)
		if err != nil {
			return sum, fmt.Errorf("berkas bukan cadangan IDNBot (.zip rusak): %w", err)
		}
		defer zr.Close()
		var m Manifest
		for _, f := range zr.File {
			name := filepath.ToSlash(f.Name)
			if strings.Contains(name, "..") || strings.HasPrefix(name, "/") || f.FileInfo().IsDir() {
				continue
			}
			if name != dbName && name != configName && name != keyName && name != manifestName && !strings.HasPrefix(name, skillsPrefix) {
				continue
			}
			if f.UncompressedSize64 > maxEntry {
				return sum, fmt.Errorf("%s terlalu besar", name)
			}
			rc, err := f.Open()
			if err != nil {
				return sum, err
			}
			if name == manifestName {
				json.NewDecoder(io.LimitReader(rc, 1<<20)).Decode(&m)
				rc.Close()
				continue
			}
			target := filepath.Join(dst, filepath.FromSlash(name))
			os.MkdirAll(filepath.Dir(target), 0o750)
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
			if err != nil {
				rc.Close()
				return sum, err
			}
			_, err = io.Copy(out, io.LimitReader(rc, maxEntry))
			rc.Close()
			if cerr := out.Close(); err == nil {
				err = cerr
			}
			if err != nil {
				return sum, err
			}
			switch {
			case name == configName:
				sum.WithConfig = true
			case strings.HasPrefix(name, skillsPrefix) && strings.HasSuffix(strings.ToLower(name), ".md"):
				sum.Skills++
			}
		}
		if m.App != "" && m.App != "idnbot" {
			return sum, errors.New("berkas ini bukan cadangan IDNBot")
		}
		sum.Version, sum.Created = m.Version, m.Created
	}
	if _, err := os.Stat(filepath.Join(dst, dbName)); err != nil {
		return sum, errors.New("cadangan tidak berisi database IDNBot (idnbot.db)")
	}
	if err := checkDB(filepath.Join(dst, dbName), &sum); err != nil {
		return sum, err
	}
	if sum.WithConfig {
		if _, _, err := config.ReadFile(filepath.Join(dst, configName)); err != nil {
			return sum, fmt.Errorf("pengaturan di dalam cadangan tidak bisa dipakai: %w", err)
		}
	}
	return sum, nil
}

// checkDB membuka database cadangan tanpa migrasi, memeriksa keutuhan dan
// versi skema, lalu menghitung isinya.
func checkDB(path string, sum *Summary) error {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	var ok string
	if err := db.QueryRow(`PRAGMA quick_check`).Scan(&ok); err != nil || ok != "ok" {
		return fmt.Errorf("database cadangan rusak (%v %s)", err, ok)
	}
	if err := db.QueryRow(`SELECT COALESCE(MAX(version),0) FROM schema_version`).Scan(&sum.Schema); err != nil {
		return errors.New("berkas ini bukan database IDNBot")
	}
	if sum.Schema > store.LatestSchema {
		return fmt.Errorf("cadangan dibuat oleh IDNBot yang lebih baru (skema %d > %d) — perbarui IDNBot dulu", sum.Schema, store.LatestSchema)
	}
	count := func(table string) int {
		var n int
		db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n)
		return n
	}
	sum.Memories, sum.Messages, sum.Agents, sum.Tasks = count("memories"), count("messages"), count("agents"), count("tasks")
	return nil
}

// PendingDir mengembalikan folder pemulihan tertunda (di samping database).
func PendingDir(p Paths) string { return filepath.Join(filepath.Dir(p.DB), pendingDir) }

// Stage memeriksa cadangan lalu menyiapkannya untuk dipasang saat IDNBot
// dimuat ulang. withConfig=false mengabaikan pengaturan di dalam cadangan.
func Stage(path string, p Paths, withConfig bool) (Summary, error) {
	dir := PendingDir(p)
	os.RemoveAll(dir)
	tmp := dir + ".tmp"
	os.RemoveAll(tmp)
	if err := os.MkdirAll(tmp, 0o750); err != nil {
		return Summary{}, err
	}
	sum, err := extract(path, tmp)
	if err != nil {
		os.RemoveAll(tmp)
		return Summary{}, err
	}
	if !withConfig {
		os.Remove(filepath.Join(tmp, configName))
		os.Remove(filepath.Join(tmp, keyName))
		sum.WithConfig = false
	}
	sum.Name = filepath.Base(path)
	b, _ := json.Marshal(sum)
	if err := os.WriteFile(filepath.Join(tmp, "pending.json"), b, 0o600); err != nil {
		os.RemoveAll(tmp)
		return Summary{}, err
	}
	if err := os.Rename(tmp, dir); err != nil {
		os.RemoveAll(tmp)
		return Summary{}, err
	}
	return sum, nil
}

// Result adalah hasil ApplyPending.
type Result struct {
	Applied bool
	From    string // nama cadangan yang dipulihkan
	Safety  string // cadangan pengaman yang dibuat sebelum memulihkan
	Config  bool   // pengaturan ikut dipulihkan
}

// ApplyPending memasang pemulihan tertunda. Harus dipanggil saat database
// TIDAK sedang dibuka. Sebelum mengganti apa pun, database dan pengaturan
// sekarang disimpan sebagai cadangan pengaman.
func ApplyPending(p Paths, version string) (Result, error) {
	dir := PendingDir(p)
	b, err := os.ReadFile(filepath.Join(dir, "pending.json"))
	if err != nil {
		os.RemoveAll(dir + ".tmp") // sisa persiapan yang terputus
		return Result{}, nil
	}
	var sum Summary
	json.Unmarshal(b, &sum)
	res := Result{From: sum.Name}
	// 1. Cadangan pengaman dari keadaan sekarang.
	if _, err := os.Stat(p.DB); err == nil {
		st, err := store.Open(p.DB)
		if err != nil {
			return res, fmt.Errorf("gagal membuka database sekarang untuk cadangan pengaman: %w", err)
		}
		info, err := Create(st, Paths{Config: p.Config, Skills: p.Skills, Backups: p.Backups}, version, true, "pengaman")
		st.Close()
		if err != nil {
			return res, fmt.Errorf("gagal membuat cadangan pengaman — pemulihan dibatalkan: %w", err)
		}
		res.Safety = info.Name
	}
	// 2. Ganti database (berkas WAL/SHM lama ikut dihapus).
	for _, suf := range []string{"-wal", "-shm"} {
		os.Remove(p.DB + suf)
	}
	os.Remove(p.DB + ".old")
	if _, err := os.Stat(p.DB); err == nil {
		if err := os.Rename(p.DB, p.DB+".old"); err != nil {
			return res, err
		}
	}
	if err := os.Rename(filepath.Join(dir, dbName), p.DB); err != nil {
		os.Rename(p.DB+".old", p.DB)
		return res, fmt.Errorf("gagal memasang database cadangan: %w", err)
	}
	os.Remove(p.DB + ".old")
	// 3. Pengaturan (bila ikut dipulihkan).
	if _, err := os.Stat(filepath.Join(dir, configName)); err == nil && p.Config != "" {
		// Kunci dulu, baru pengaturan: pengaturan terenkripsi butuh kuncinya.
		if _, kerr := os.Stat(filepath.Join(dir, keyName)); kerr == nil {
			copyFile(filepath.Join(dir, keyName), config.KeyPath(p.Config))
			os.Chmod(config.KeyPath(p.Config), 0o600)
		}
		if err := copyFile(filepath.Join(dir, configName), p.Config); err == nil {
			res.Config = true
		}
	}
	// 4. Skill pasangan sendiri: berkas dari cadangan ditimpakan.
	if p.Skills != "" {
		src := filepath.Join(dir, "skills")
		filepath.WalkDir(src, func(path string, d fs.DirEntry, werr error) error {
			if werr != nil || d.IsDir() {
				return nil
			}
			rel, _ := filepath.Rel(src, path)
			target := filepath.Join(p.Skills, rel)
			os.MkdirAll(filepath.Dir(target), 0o750)
			copyFile(path, target)
			return nil
		})
	}
	os.RemoveAll(dir)
	res.Applied = true
	return res, nil
}

// Due melaporkan apakah cadangan otomatis perlu dibuat (terakhir > 24 jam).
func Due(dir string, now time.Time) bool {
	for _, i := range List(dir) {
		if i.Kind == "otomatis" && now.Sub(i.CreatedAt) < 23*time.Hour {
			return false
		}
	}
	return true
}
