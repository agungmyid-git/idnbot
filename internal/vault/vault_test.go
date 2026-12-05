package vault

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/store"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func testVault(t *testing.T) (*Vault, string) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	root := t.TempDir()
	write(t, root, "Proyek/Proyek Website Sekolah.md", "---\naliases: [Web Sekolah]\ntags: [proyek, sekolah]\n---\n# Proyek Website\nKlien: [[Pak Budi]]. Rapat: [[Rapat 2026-11-20|rapat terakhir]].\nTenggat Desember. #prioritas\n```\n#bukan-tag [[BukanTautan]]\n```")
	write(t, root, "Orang/Pak Budi.md", "Kepala sekolah. Terlibat di [[Web Sekolah]].")
	write(t, root, "Rapat 2026-11-20.md", "Keputusan: desain biru. Lihat [[Proyek Website Sekolah#Tenggat]] dan [[Catatan Hilang]].")
	write(t, root, ".obsidian/workspace.md", "jangan diindeks")
	v, err := New(st.DB, root, "IDNBot")
	if err != nil {
		t.Fatal(err)
	}
	// Catatan pengantar dibuat otomatis; diuji terpisah di TestVaultWriteFolderCreated.
	os.Remove(filepath.Join(root, "IDNBot", "Tentang folder ini.md"))
	if n, err := v.Scan(); err != nil || n != 3 {
		t.Fatalf("scan: %d %v", n, err)
	}
	return v, root
}

func TestVaultIndexAndLinks(t *testing.T) {
	v, _ := testVault(t)
	st := v.Status()
	if st.Notes != 3 || st.Tags != 3 {
		t.Fatalf("status: %+v", st)
	}
	n, err := v.Read("web sekolah") // lewat alias
	if err != nil {
		t.Fatal(err)
	}
	if n.Path != "Proyek/Proyek Website Sekolah.md" || !slices.Contains(n.Tags, "prioritas") || slices.Contains(n.Tags, "bukan-tag") {
		t.Fatalf("catatan: %+v", n)
	}
	if !slices.Contains(n.Links, "Pak Budi") || !slices.Contains(n.Links, "Rapat 2026-11-20") || slices.Contains(n.Links, "BukanTautan") {
		t.Fatalf("tautan keluar: %v", n.Links)
	}
	if !slices.Contains(n.Backlinks, "Pak Budi") || !slices.Contains(n.Backlinks, "Rapat 2026-11-20") {
		t.Fatalf("backlink (judul + alias): %v", n.Backlinks)
	}
	r, _ := v.Read("Rapat 2026-11-20")
	if !slices.Contains(r.Missing, "catatan hilang") {
		t.Fatalf("tautan ke catatan yang belum ada: %+v", r)
	}
}

func TestVaultSearchAndContext(t *testing.T) {
	v, _ := testVault(t)
	hits, err := v.Search("desain website", 5)
	if err != nil || len(hits) < 2 {
		t.Fatalf("cari: %+v %v", hits, err)
	}
	ctx := v.Context("kapan tenggat proyek website?", 3, 3000)
	if !strings.Contains(ctx, "[[Proyek Website Sekolah]]") || !strings.Contains(ctx, "Ditautkan dari") || !strings.Contains(ctx, "[[Pak Budi]]") {
		t.Fatalf("konteks:\n%s", ctx)
	}
	if strings.Contains(ctx, "workspace") {
		t.Fatal("folder .obsidian tidak boleh diindeks")
	}
}

func TestVaultWriteSafety(t *testing.T) {
	v, root := testVault(t)
	rel, err := v.Write("Ringkasan Rapat", "Ringkasan: [[Proyek Website Sekolah]] #ringkasan", "create")
	if err != nil || rel != "IDNBot/Ringkasan Rapat.md" {
		t.Fatalf("tulis: %s %v", rel, err)
	}
	if _, err := v.Write("Ringkasan Rapat", "x", "create"); err == nil {
		t.Fatal("create ganda harus ditolak")
	}
	v.Write("Ringkasan Rapat", "tambahan", "append")
	data, _ := os.ReadFile(filepath.Join(root, "IDNBot", "Ringkasan Rapat.md"))
	if !strings.HasSuffix(string(data), "\n\ntambahan") {
		t.Fatalf("append: %q", data)
	}
	// Judul berbahaya dibersihkan, tetap di folder IDNBot.
	rel, err = v.Write("../../etc/passwd", "x", "create")
	if err != nil || !strings.HasPrefix(rel, "IDNBot/") || strings.Contains(rel, "..") {
		t.Fatalf("judul berbahaya: %s %v", rel, err)
	}
	// Catatan baru langsung terindeks + backlink muncul.
	n, _ := v.Read("Proyek Website Sekolah")
	if !slices.Contains(n.Backlinks, "Ringkasan Rapat") {
		t.Fatalf("backlink catatan baru: %v", n.Backlinks)
	}
	if _, err := v.Append("Pak Budi", "Nomor telepon: (rahasia)"); err != nil {
		t.Fatal(err)
	}
	if _, err := v.Append("../luar", "x"); err == nil {
		t.Fatal("append ke luar vault harus ditolak")
	}
}

func TestVaultRescanDetectsChanges(t *testing.T) {
	v, root := testVault(t)
	os.Remove(filepath.Join(root, "Orang", "Pak Budi.md"))
	write(t, root, "Baru.md", "catatan baru tentang anggaran")
	if n, _ := v.Scan(); n != 2 {
		t.Fatalf("perubahan: %d", n)
	}
	if hits, _ := v.Search("anggaran", 5); len(hits) != 1 {
		t.Fatalf("catatan baru tidak ditemukan: %+v", hits)
	}
	if _, err := v.Read("Pak Budi"); err == nil {
		t.Fatal("catatan terhapus masih ada")
	}
}

func TestVaultWriteFolderCreated(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	root := t.TempDir()
	write(t, root, "Catatan.md", "isi")
	if _, err := New(st.DB, root, "Bot/Tulis"); err != nil {
		t.Fatal(err)
	}
	note := filepath.Join(root, "Bot", "Tulis", "Tentang folder ini.md")
	if _, err := os.Stat(note); err != nil {
		t.Fatalf("catatan pengantar tidak dibuat: %v", err)
	}
	// Folder yang sudah ada tidak diisi ulang (catatan yang dihapus pengguna tidak muncul lagi).
	os.Remove(note)
	if _, err := New(st.DB, root, "Bot/Tulis"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(note); err == nil {
		t.Fatal("catatan pengantar dibuat ulang padahal folder sudah ada")
	}
}

func TestVaultTestWriteAndRelease(t *testing.T) {
	v, root := testVault(t)
	res, err := v.TestWrite()
	if err != nil || res.Path != "IDNBot/tes-koneksi.md" {
		t.Fatalf("test write: %+v %v", res, err)
	}
	if _, err := os.Stat(filepath.Join(root, "IDNBot", "tes-koneksi.md")); err != nil {
		t.Fatal(err)
	}
	ok, err := v.WriteRelease("1.2.3", "- fitur baru", "# Catatan\n\n## 1.2.3\n- fitur baru")
	if err != nil || !ok {
		t.Fatalf("release: %v %v", ok, err)
	}
	b, err := os.ReadFile(filepath.Join(root, "IDNBot", "Rilis", "IDNBot v1.2.3.md"))
	if err != nil || !strings.Contains(string(b), "fitur baru") || !strings.Contains(string(b), "[[Riwayat rilis]]") {
		t.Fatalf("isi rilis: %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(root, "IDNBot", "Rilis", "Riwayat rilis.md")); err != nil {
		t.Fatal(err)
	}
	// Versi yang sama tidak ditulis ulang.
	if ok, _ := v.WriteRelease("1.2.3", "- lain", ""); ok {
		t.Fatal("rilis yang sama ditulis ulang")
	}
	if n, err := v.Read("IDNBot v1.2.3"); err != nil || n == nil {
		t.Fatalf("catatan rilis tidak terindeks: %v", err)
	}
}

// Judul yang menyertakan folder tulis tidak menghasilkan "IDNBot/IDNBot …".
func TestVaultWriteStripsFolderPrefix(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	root := t.TempDir()
	v, err := New(st.DB, root, "IDNBot")
	if err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"IDNBot/Ide & Bug", "idnbot/Ide & Bug.md", "Ide & Bug"} {
		rel, err := v.Write(title, "- [ ] ide\n", "append")
		if err != nil {
			t.Fatal(err)
		}
		if rel != "IDNBot/Ide & Bug.md" {
			t.Fatalf("%q → %q, mau IDNBot/Ide & Bug.md", title, rel)
		}
	}
}
