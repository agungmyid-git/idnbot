package backup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/config"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/store"
)

func setup(t *testing.T) (Paths, *store.Store) {
	t.Helper()
	dir := t.TempDir()
	p := Paths{
		DB: filepath.Join(dir, "idnbot.db"), Config: filepath.Join(dir, "idnbot.config.json"),
		Skills: filepath.Join(dir, "skills"), Backups: filepath.Join(dir, "backups"),
	}
	os.WriteFile(p.Config, []byte(`{"setup_done":true,"telegram_token":"lama"}`), 0o600)
	os.MkdirAll(filepath.Join(p.Skills, "balas-email"), 0o750)
	os.WriteFile(filepath.Join(p.Skills, "balas-email", "SKILL.md"), []byte("---\nname: balas-email\n---\nisi"), 0o600)
	st, err := store.Open(p.DB)
	if err != nil {
		t.Fatal(err)
	}
	return p, st
}

func TestCreateInspectRestore(t *testing.T) {
	p, st := setup(t)
	memory.New(st).Save("fact", "sebelum backup")
	info, err := Create(st, p, "0.22.0", true, "manual")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(info.Name, ".zip") || info.SizeBytes == 0 {
		t.Fatalf("info: %+v", info)
	}
	sum, err := Inspect(filepath.Join(p.Backups, info.Name))
	if err != nil {
		t.Fatal(err)
	}
	if sum.Memories != 1 || !sum.WithConfig || sum.Skills != 1 || sum.Version != "0.22.0" || sum.Schema != store.LatestSchema {
		t.Fatalf("ringkasan: %+v", sum)
	}

	// Data berubah setelah backup.
	memory.New(st).Save("fact", "sesudah backup")
	os.WriteFile(p.Config, []byte(`{"setup_done":true,"telegram_token":"baru"}`), 0o600)
	os.RemoveAll(p.Skills)

	if _, err := Stage(filepath.Join(p.Backups, info.Name), p, true); err != nil {
		t.Fatal(err)
	}
	st.Close() // seperti saat IDNBot dimuat ulang
	res, err := ApplyPending(p, "0.22.0")
	if err != nil || !res.Applied || !res.Config || res.Safety == "" {
		t.Fatalf("apply: %+v %v", res, err)
	}
	st2, err := store.Open(p.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	mems, _ := st2.ListMemories(10)
	if len(mems) != 1 || mems[0].Content != "sebelum backup" {
		t.Fatalf("memori setelah pulih: %+v", mems)
	}
	if b, _ := os.ReadFile(p.Config); !strings.Contains(string(b), "lama") {
		t.Fatalf("pengaturan tidak dipulihkan: %s", b)
	}
	if _, err := os.Stat(filepath.Join(p.Skills, "balas-email", "SKILL.md")); err != nil {
		t.Fatal("skill tidak dipulihkan")
	}
	// Cadangan pengaman memuat keadaan sebelum pemulihan.
	safe, err := Inspect(filepath.Join(p.Backups, res.Safety))
	if err != nil || safe.Memories != 2 {
		t.Fatalf("cadangan pengaman: %+v %v", safe, err)
	}
	// Tidak ada pemulihan tertunda lagi.
	if res, _ := ApplyPending(p, "0.22.0"); res.Applied {
		t.Fatal("pemulihan diterapkan dua kali")
	}
}

func TestStageWithoutConfigAndOldDB(t *testing.T) {
	p, st := setup(t)
	memory.New(st).Save("fact", "format lama")
	old := filepath.Join(p.Backups, "idnbot-20261101-010203.db")
	os.MkdirAll(p.Backups, 0o750)
	if err := st.Backup(old); err != nil {
		t.Fatal(err)
	}
	info, _ := Create(st, p, "0.22.0", true, "manual")
	sum, err := Stage(filepath.Join(p.Backups, info.Name), p, false)
	if err != nil || sum.WithConfig {
		t.Fatalf("stage tanpa config: %+v %v", sum, err)
	}
	if _, err := os.Stat(filepath.Join(PendingDir(p), "idnbot.config.json")); err == nil {
		t.Fatal("pengaturan ikut disiapkan padahal tidak dipilih")
	}
	// Cadangan .db format lama tetap bisa diperiksa.
	if s, err := Inspect(old); err != nil || s.Memories != 1 {
		t.Fatalf("backup .db lama: %+v %v", s, err)
	}
	st.Close()
}

func TestRejectsBadFiles(t *testing.T) {
	p, st := setup(t)
	defer st.Close()
	os.MkdirAll(p.Backups, 0o750)
	bad := filepath.Join(p.Backups, "rusak.zip")
	os.WriteFile(bad, []byte("bukan zip"), 0o600)
	if _, err := Inspect(bad); err == nil {
		t.Fatal("zip rusak harus ditolak")
	}
	notdb := filepath.Join(p.Backups, "x.db")
	os.WriteFile(notdb, []byte("SQLite format 3\x00 palsu"), 0o600)
	if _, err := Inspect(notdb); err == nil {
		t.Fatal("database palsu harus ditolak")
	}
	if ValidName("../idnbot.db") || ValidName("a/b.zip") || !ValidName("idnbot-backup-20261126-010203.zip") {
		t.Fatal("ValidName salah")
	}
}

func TestPruneAndDue(t *testing.T) {
	p, st := setup(t)
	defer st.Close()
	os.MkdirAll(p.Backups, 0o750)
	now := time.Now()
	for i := 0; i < Keep+3; i++ {
		f := filepath.Join(p.Backups, "idnbot-backup-2026010"+string(rune('a'+i))+"-otomatis.zip")
		os.WriteFile(f, []byte("x"), 0o600)
		os.Chtimes(f, now.Add(-time.Duration(i+30)*time.Hour), now.Add(-time.Duration(i+30)*time.Hour))
	}
	os.WriteFile(filepath.Join(p.Backups, "idnbot-backup-1-pengaman.zip"), []byte("x"), 0o600)
	prune(p.Backups)
	n, safe := 0, 0
	for _, i := range List(p.Backups) {
		if i.Kind == "otomatis" {
			n++
		}
		if i.Kind == "pengaman" {
			safe++
		}
	}
	if n != Keep || safe != 1 {
		t.Fatalf("prune: otomatis=%d pengaman=%d", n, safe)
	}
	if !Due(p.Backups, now) {
		t.Fatal("harus jatuh tempo (terakhir 30 jam lalu)")
	}
	if _, err := Create(st, p, "0.22.0", false, "otomatis"); err != nil {
		t.Fatal(err)
	}
	if Due(p.Backups, time.Now()) {
		t.Fatal("baru saja dibuat, belum jatuh tempo")
	}
}

func TestCopyDir(t *testing.T) {
	p, st := setup(t)
	defer st.Close()
	p.CopyDir = filepath.Join(t.TempDir(), "Drive", "IDNBot Backup")
	info, err := Create(st, p, "0.22.0", false, "manual")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(p.CopyDir, info.Name)); err != nil {
		t.Fatal("salinan tidak dibuat:", err)
	}
}

// Pengaturan terenkripsi + kuncinya ikut cadangan dan terbaca di komputer lain.
func TestEncryptedConfigMovesWithKey(t *testing.T) {
	p, st := setup(t)
	if err := config.WriteFile(p.Config, config.File{SetupDone: true, TelegramToken: "999:rahasia"}); err != nil {
		t.Fatal(err)
	}
	info, err := Create(st, p, "0.37.0", true, "manual")
	if err != nil {
		t.Fatal(err)
	}
	st.Close()
	// "Komputer lain": folder kosong tanpa berkas kunci.
	q, st2 := setup(t)
	st2.Close()
	os.Remove(q.Config)
	if _, err := Stage(filepath.Join(p.Backups, info.Name), q, true); err != nil {
		t.Fatal(err)
	}
	if res, err := ApplyPending(q, "0.37.0"); err != nil || !res.Config {
		t.Fatalf("apply: %+v %v", res, err)
	}
	f, _, err := config.ReadFile(q.Config)
	if err != nil || f.TelegramToken != "999:rahasia" {
		t.Fatalf("pengaturan di komputer baru: %v %q", err, f.TelegramToken)
	}
}
