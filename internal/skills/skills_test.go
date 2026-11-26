package skills

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func known(names ...string) func(string) bool {
	return func(n string) bool {
		for _, x := range names {
			if x == n {
				return true
			}
		}
		return false
	}
}

func TestParse(t *testing.T) {
	s, err := Parse("x", "---\nname: cek-cuaca\ndescription: Cek cuaca\ntriggers: cuaca, Hujan\ntools: [web_fetch, \"time_now\"]\n---\n1. Lakukan sesuatu.\n")
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != "cek-cuaca" || len(s.Triggers) != 2 || s.Triggers[1] != "hujan" || len(s.Tools) != 2 || s.Tools[1] != "time_now" {
		t.Fatalf("hasil parse: %+v", s)
	}
	if !strings.Contains(s.Instructions(), "1. Lakukan sesuatu.") {
		t.Fatal("instruksi tanpa isi")
	}
}

func TestParseInvalid(t *testing.T) {
	cases := map[string]string{
		"tanpa front matter": "halo",
		"tidak ditutup":      "---\nname: a\n",
		"nama salah":         "---\nname: Nama Salah\ndescription: d\n---\nisi",
		"tanpa deskripsi":    "---\nname: a\n---\nisi",
		"isi kosong":         "---\nname: a\ndescription: d\n---\n",
		"baris rusak":        "---\nname a\n---\nisi",
	}
	for label, c := range cases {
		if _, err := Parse("x", c); err == nil {
			t.Errorf("%s: seharusnya ditolak", label)
		}
	}
}

func TestLoadBuiltinAndDir(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "cuaca.md"), []byte("---\nname: cek-cuaca\ndescription: Cuaca\ntriggers: cuaca\ntools: time_now\n---\nlangkah"), 0o644)
	os.MkdirAll(filepath.Join(dir, "rusak"), 0o755)
	os.WriteFile(filepath.Join(dir, "rusak", "SKILL.md"), []byte("bukan skill"), 0o644)
	// Menimpa skill bawaan bernama sama.
	os.WriteFile(filepath.Join(dir, "pagi.md"), []byte("---\nname: ringkasan-pagi\ndescription: versi pengguna\ntriggers: ringkasan pagi\n---\nlangkah pengguna"), 0o644)
	set, rejected, err := Load(dir, known("time_now", "memory_search", "memory_save"))
	if err != nil {
		t.Fatal(err)
	}
	if set.Get("cek-cuaca") == nil || set.Get("catat-preferensi") == nil {
		t.Fatalf("skill tidak termuat: %v", set.List())
	}
	if set.Get("ringkasan-pagi").Description != "versi pengguna" {
		t.Fatal("skill di dir harus menimpa bawaan")
	}
	// baca-halaman butuh web_fetch, catatan-obsidian butuh vault_* (tidak
	// terdaftar), dan berkas rusak → ditolak.
	var reasons []string
	for _, r := range rejected {
		reasons = append(reasons, r.Source+": "+r.Reason)
	}
	joined := strings.Join(reasons, "\n")
	if len(rejected) != 3 || !strings.Contains(joined, `tool "web_fetch" tidak terdaftar`) || !strings.Contains(joined, `tool "vault_search" tidak terdaftar`) || !strings.Contains(joined, "SKILL.md") {
		t.Fatalf("penolakan: %s", joined)
	}
}

func TestLoadMissingDir(t *testing.T) {
	set, _, err := Load(filepath.Join(t.TempDir(), "tidak-ada"), nil)
	if err != nil || len(set.List()) != 4 {
		t.Fatalf("seharusnya 4 skill bawaan: %v %v", set.List(), err)
	}
}

func TestSelect(t *testing.T) {
	set, _, _ := Load("", nil)
	cases := map[string]string{
		"tolong ringkasan pagi dong":                 "ringkasan-pagi",
		"aku suka kopi hitam, tolong catat bahwa ya": "catat-preferensi",
		"ringkas artikel https://contoh.id/a":        "baca-halaman",
		"/catat-preferensi kopi":                     "catat-preferensi",
		"apa ibu kota Indonesia?":                    "",
	}
	for msg, want := range cases {
		sk, _ := set.Select(msg)
		got := ""
		if sk != nil {
			got = sk.Name
		}
		if got != want {
			t.Errorf("%q → %q, seharusnya %q", msg, got, want)
		}
	}
	var nilSet *Set
	if sk, _ := nilSet.Select("ringkasan pagi"); sk != nil {
		t.Fatal("set nil harus aman")
	}
}

func TestAllowsTool(t *testing.T) {
	var none *Skill
	if !none.AllowsTool("apa saja") {
		t.Fatal("tanpa skill semua tool boleh")
	}
	s := &Skill{Tools: []string{"time_now"}}
	if !s.AllowsTool("time_now") || s.AllowsTool("echo") {
		t.Fatal("pembatasan tool salah")
	}
}

// SKILL.md bergaya repositori lain: description multi-baris, allowed-tools,
// metadata bertingkat, tanpa pemicu.
const foreignSkill = `---
name: PDF Reader
description: >
  Membaca dan meringkas
  dokumen PDF.
license: MIT
allowed-tools: Read, Bash
metadata:
  version: "1.0"
---
# PDF

Gunakan python untuk mengekstrak teks lalu ringkas.
`

func TestNormalizeForeignSkill(t *testing.T) {
	d, err := Normalize(foreignSkill, "", "https://github.com/x/y/blob/main/pdf/SKILL.md", func(string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	sk := d.Skill
	if sk.Name != "pdf-reader" || sk.Description != "Membaca dan meringkas dokumen PDF." || len(sk.Triggers) != 1 || sk.Triggers[0] != "pdf reader" || sk.SourceURL == "" {
		t.Fatalf("skill: %+v", sk)
	}
	if len(d.Warnings) != 3 {
		t.Fatalf("peringatan (pemicu, allowed-tools, skrip): %v", d.Warnings)
	}
	d2, err := Normalize(foreignSkill, "baca pdf, ringkas pdf", "", nil)
	if err != nil || strings.Join(d2.Skill.Triggers, "|") != "baca pdf|ringkas pdf" {
		t.Fatalf("pemicu manual: %+v %v", d2, err)
	}
}

func TestInstallDisableRemove(t *testing.T) {
	dir := t.TempDir()
	d, _ := Normalize(foreignSkill, "pdf", "", nil)
	if _, err := Install(dir, d.Content, false); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(dir, d.Content, false); err == nil {
		t.Fatal("pasang ganda tanpa replace harus ditolak")
	}
	if _, err := Install(dir, d.Content, true); err != nil {
		t.Fatal(err)
	}
	if err := SetEnabled(dir, "pdf-reader", false); err != nil {
		t.Fatal(err)
	}
	set, rej, _ := Load(dir, nil)
	sk := set.Lookup("pdf-reader")
	if len(rej) != 0 || sk == nil || sk.Enabled || sk.Builtin || set.Get("pdf-reader") != nil {
		t.Fatalf("dimatikan: %+v %v", sk, rej)
	}
	if got, _ := set.Select("tolong baca pdf ini"); got != nil && got.Name == "pdf-reader" {
		t.Fatal("skill mati tidak boleh terpilih")
	}
	if b := set.Lookup("ringkasan-pagi"); b == nil || !b.Builtin || Remove(dir, b) == nil {
		t.Fatal("skill bawaan tidak boleh dihapus")
	}
	if err := Remove(dir, sk); err != nil {
		t.Fatal(err)
	}
	set, _, _ = Load(dir, nil)
	if set.Lookup("pdf-reader") != nil {
		t.Fatal("skill masih ada setelah dihapus")
	}
}

func TestFetchGitHub(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/git/trees/HEAD", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"tree":[{"path":"README.md","type":"blob"},{"path":"skills/pdf/SKILL.md","type":"blob"},{"path":"skills/git/SKILL.md","type":"blob"}]}`))
	})
	mux.HandleFunc("/o/r/HEAD/skills/pdf/SKILL.md", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(foreignSkill)) })
	mux.HandleFunc("/o/r/main/pdf/SKILL.md", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(foreignSkill)) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	f := &Fetcher{Client: srv.Client(), RawBase: srv.URL, APIBase: srv.URL}
	ctx := context.Background()
	got, err := f.Fetch(ctx, "https://github.com/o/r")
	if err != nil || len(got.Candidates) != 2 {
		t.Fatalf("repo: %+v %v", got, err)
	}
	got, err = f.Fetch(ctx, "https://github.com/o/r/tree/HEAD/skills/pdf")
	if err != nil || !strings.Contains(got.Content, "PDF Reader") {
		t.Fatalf("folder: %+v %v", got, err)
	}
	got, err = f.Fetch(ctx, "https://github.com/o/r/blob/main/pdf/SKILL.md")
	if err != nil || !strings.Contains(got.Content, "PDF Reader") || got.SourceURL != "https://github.com/o/r/blob/main/pdf/SKILL.md" {
		t.Fatalf("berkas: %+v %v", got, err)
	}
	if _, err := f.Fetch(ctx, "http://github.com/o/r"); err == nil {
		t.Fatal("http harus ditolak")
	}
}

func TestFetchRejectsPrivate(t *testing.T) {
	f := NewFetcher()
	for _, u := range []string{"https://127.0.0.1/SKILL.md", "https://localhost/SKILL.md", "https://192.168.1.5/x.md"} {
		if _, err := f.Fetch(context.Background(), u); err == nil {
			t.Errorf("%s harus ditolak", u)
		}
	}
}

func TestLongSkillProgressive(t *testing.T) {
	var b strings.Builder
	b.WriteString("---\nname: panjang\ndescription: skill panjang\ntriggers: panjang\n---\n# Pengantar\nawal skill.\n")
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&b, "\n## Bagian %d\n%s\n", i, strings.Repeat("isi bagian ", 100))
	}
	b.WriteString("\n## Penutup Rahasia\nkalimat terakhir.\n")
	sk, err := Parse("uji", b.String())
	if err != nil {
		t.Fatal(err)
	}
	ins := sk.Instructions()
	if len(ins) > InlineExcerpt+4000 || !strings.Contains(ins, "skill_read") || !strings.Contains(ins, "Penutup Rahasia") || strings.Contains(ins, "kalimat terakhir") {
		t.Fatalf("instruksi skill panjang tidak diringkas (%d karakter)", len(ins))
	}
	text, next := sk.Section("penutup", 0, 6000)
	if !strings.Contains(text, "kalimat terakhir") || next != -1 {
		t.Fatalf("bagian: %q %d", text, next)
	}
	text, next = sk.Section("", 0, 6000)
	if len(text) > 6000 || next <= 0 {
		t.Fatalf("potongan pertama: %d %d", len(text), next)
	}
	if t2, _ := sk.Section("", next, 6000); t2 == "" || strings.HasPrefix(text, t2[:20]) {
		t.Fatal("offset lanjutan harus memberi bagian berikutnya")
	}
	if !sk.AllowsTool(ReadToolName) {
		t.Fatal("skill_read selalu diizinkan")
	}
}
