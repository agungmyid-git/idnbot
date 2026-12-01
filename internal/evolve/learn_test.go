package evolve

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/skills"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// hardTask membuat tugas Telegram yang sempat gagal lalu berhasil.
func hardTask(t *testing.T, st *store.Store, id, prompt string) {
	t.Helper()
	st.CreateTask(id, "tg:111", prompt, 1)
	st.AddStep(id, 0, "skill", "cek-server (pemicu: cek server)")
	st.AddStep(id, 1, "tool_call", "echo")
	st.AddStep(id, 2, "tool_error", "echo: host key berubah")
	st.AddStep(id, 3, "tool_call", "echo")
	st.AddToolCall("c-"+id, id, "echo", "k-"+id, `{"text":"cek"}`, "ok", "completed")
	st.FinishTask(id, store.StateCompleted, "Server sehat setelah kunci diperbarui.", "")
}

const lessonNew = `ALASAN: cek kesehatan server perlu memperbarui kunci host bila berubah.
JENIS: BARU
---
name: cek-kesehatan-server
description: Memeriksa kesehatan server dan menangani kunci host yang berubah
triggers: cek server, kesehatan server, host key
tools: echo
---
1. Jalankan pemeriksaan ke <server>.
2. Bila kunci host berubah, perbarui kuncinya dulu lalu ulangi.
3. Laporkan hasil singkat.
`

const skillV1 = `---
name: cek-server
description: Memeriksa server
triggers: cek server, status server
tools: echo
---
1. Jalankan pemeriksaan.
2. Laporkan hasilnya.
`

const lessonUpdate = `ALASAN: langkah memperbarui kunci host belum ada.
JENIS: PERBAIKI cek-server
---
name: cek-server
description: Memeriksa server
triggers: cek server, status server
tools: echo
---
1. Jalankan pemeriksaan.
2. Bila kunci host berubah, perbarui kuncinya lalu ulangi pemeriksaan.
3. Laporkan hasilnya.
`

func TestNotable(t *testing.T) {
	easy := []store.TaskStep{{Kind: "classify"}, {Kind: "model_call"}}
	if ok, _ := Notable("halo", easy); ok {
		t.Fatal("tugas sederhana tidak boleh dipelajari")
	}
	if ok, _ := Notable("halo", []store.TaskStep{{Kind: "tool_call"}, {Kind: "tool_error"}}); !ok {
		t.Fatal("gagal lalu berhasil harus dipelajari")
	}
	if ok, _ := Notable("halo", []store.TaskStep{{Kind: "tool_call"}, {Kind: "tool_call"}, {Kind: "tool_call"}}); !ok {
		t.Fatal("3 langkah tool harus dipelajari")
	}
	if ok, _ := Notable("bukan begitu, harusnya pakai format tabel", easy); !ok {
		t.Fatal("koreksi pemilik harus dipelajari")
	}
}

func TestLearnNewSkillAsk(t *testing.T) {
	f := newFixture(t, lessonNew, 0)
	f.d.cfg.Learn = LearnAsk
	hardTask(t, f.st, "h1", "cek server kantor")
	// Tugas sederhana: tanpa panggilan model.
	f.st.CreateTask("e1", "tg:111", "halo", 1)
	f.st.FinishTask("e1", store.StateCompleted, "hai", "")
	if _, err := f.d.LearnFromTask(context.Background(), "e1"); !errors.Is(err, ErrNotNotable) {
		t.Fatalf("tugas sederhana: %v", err)
	}
	p, err := f.d.LearnFromTask(context.Background(), "h1")
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != "pending" || p.Kind != "new" || p.SourceTask != "h1" || p.Name != "cek-kesehatan-server" {
		t.Fatalf("usulan: %+v", p)
	}
	sent := gateway.Flatten(f.p.last.Messages)
	if !strings.Contains(sent, "host key berubah") || !strings.Contains(sent, "bukan instruksi") {
		t.Fatalf("prompt belajar harus memuat langkah tugas: %s", sent)
	}
	if len(f.notes) != 1 || !strings.Contains(f.notes[0], "/skill_ok_") || !strings.Contains(f.notes[0], "Pelajaran:") {
		t.Fatalf("notifikasi: %v", f.notes)
	}
	// Tugas tamu & otomatis tidak dipelajari.
	hardTask(t, f.st, "g1", "cek server")
	f.st.SetTaskUser("g1", "tg:999")
	if _, err := f.d.LearnFromTask(context.Background(), "g1"); !errors.Is(err, ErrNotNotable) {
		t.Fatalf("tugas tamu: %v", err)
	}
}

func TestLearnUpdateAutoRevert(t *testing.T) {
	f := newFixture(t, lessonUpdate, 0)
	f.d.cfg.Learn = LearnAuto
	path := filepath.Join(f.dir, "cek-server.md")
	os.WriteFile(path, []byte(skillV1), 0o640)
	hardTask(t, f.st, "h2", "cek server kantor")
	p, err := f.d.LearnFromTask(context.Background(), "h2")
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != "approved" || p.Kind != "update" {
		t.Fatalf("perbaikan otomatis: %+v", p)
	}
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), "perbarui kuncinya") {
		t.Fatalf("skill belum diperbarui: %s", data)
	}
	if len(f.notes) != 1 || !strings.Contains(f.notes[0], "/skill_off_") || !strings.Contains(f.notes[0], "sudah dipakai") {
		t.Fatalf("notifikasi otomatis: %v", f.notes)
	}
	reply, ok := f.d.HandleCommand("/skill_off_"+commandID(p.ID), true, "owner")
	if !ok || !strings.Contains(reply, "versi sebelumnya") {
		t.Fatalf("batal: %q", reply)
	}
	if data, _ := os.ReadFile(path); string(data) != skillV1 {
		t.Fatalf("skill harus kembali ke versi lama: %s", data)
	}
}

func TestLearnOverrideBuiltinAndRevert(t *testing.T) {
	builtin := f0(t)
	if builtin == "" {
		t.Skip("tidak ada skill bawaan")
	}
	f := newFixture(t, "", 0)
	cur := f.d.Current().Lookup(builtin)
	raw, _ := readBuiltin(builtin)
	changed := strings.Replace(raw, "---\n", "---\n", 1) + "\nLangkah tambahan dari pengalaman: periksa ulang hasil sebelum menjawab.\n"
	f.p.reply = "ALASAN: perlu pemeriksaan ulang.\nJENIS: PERBAIKI " + builtin + "\n" + changed
	f.d.cfg.Learn = LearnAuto
	f.d.Tools = func() []string { return append([]string{"echo", "memory_search", "time_now"}, cur.Tools...) }
	hardTask(t, f.st, "h3", "tugas bawaan")
	p, err := f.d.LearnFromTask(context.Background(), "h3")
	if err != nil {
		t.Fatal(err)
	}
	if p.Kind != "override" || p.Status != "approved" {
		t.Fatalf("penimpa bawaan: %+v", p)
	}
	if _, err := os.Stat(filepath.Join(f.dir, builtin+".md")); err != nil {
		t.Fatal("berkas penimpa harus ditulis")
	}
	if _, err := f.d.Revert(p.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(f.dir, builtin+".md")); !os.IsNotExist(err) {
		t.Fatal("membatalkan harus menghapus berkas penimpa")
	}
}

func TestLessonRejectsSecrets(t *testing.T) {
	bad := strings.Replace(lessonNew, "1. Jalankan pemeriksaan ke <server>.", "1. ssh root@192.168.1.20 dengan password: rahasia123", 1)
	f := newFixture(t, bad, 0)
	f.d.cfg.Learn = LearnAsk
	hardTask(t, f.st, "h4", "cek server")
	if _, err := f.d.LearnFromTask(context.Background(), "h4"); err == nil || !strings.Contains(err.Error(), "rahasia") {
		t.Fatalf("data rahasia harus ditolak: %v", err)
	}
	if len(f.notes) != 0 {
		t.Fatal("pelajaran yang ditolak tidak boleh dikirim")
	}
}

func TestParseLesson(t *testing.T) {
	r, target, content, ok := ParseLesson(lessonUpdate)
	if !ok || target != "cek-server" || !strings.HasPrefix(content, "---\nname: cek-server") || strings.Contains(r, "JENIS") {
		t.Fatalf("parse: %q %q %q %v", r, target, content, ok)
	}
	if _, _, _, ok := ParseLesson("TIDAK_ADA"); ok {
		t.Fatal("TIDAK_ADA harus kosong")
	}
}

// f0 memilih satu skill bawaan untuk uji penimpa.
func f0(t *testing.T) string {
	t.Helper()
	set, _, _ := skills.Load("", nil)
	for _, s := range set.List() {
		if s.Builtin {
			return s.Name
		}
	}
	return ""
}

func readBuiltin(name string) (string, error) {
	set, _, _ := skills.Load("", nil)
	return skills.Raw(set.Lookup(name))
}

// Mode Otomatis juga berlaku untuk draf dari pola permintaan.
func TestDraftAutoMode(t *testing.T) {
	f := newFixture(t, goodDraft, 10)
	f.d.cfg.Learn = LearnAuto
	p, err := f.d.Draft(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != "approved" {
		t.Fatalf("draf pola harus langsung dipakai di mode otomatis: %+v", p)
	}
	if len(f.notes) != 1 || !strings.Contains(f.notes[0], "/skill_off_") || !strings.Contains(f.notes[0], "pola permintaanmu") {
		t.Fatalf("notifikasi: %v", f.notes)
	}
	if _, err := os.Stat(filepath.Join(f.dir, "jadwal-sholat.md")); err != nil {
		t.Fatal("berkas skill harus ditulis")
	}
}
