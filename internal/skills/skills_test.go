package skills

import (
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
	// baca-halaman butuh web_fetch (tidak terdaftar) dan berkas rusak → ditolak.
	var reasons []string
	for _, r := range rejected {
		reasons = append(reasons, r.Source+": "+r.Reason)
	}
	joined := strings.Join(reasons, "\n")
	if len(rejected) != 2 || !strings.Contains(joined, `tool "web_fetch" tidak terdaftar`) || !strings.Contains(joined, "SKILL.md") {
		t.Fatalf("penolakan: %s", joined)
	}
}

func TestLoadMissingDir(t *testing.T) {
	set, _, err := Load(filepath.Join(t.TempDir(), "tidak-ada"), nil)
	if err != nil || len(set.List()) != 3 {
		t.Fatalf("seharusnya 3 skill bawaan: %v %v", set.List(), err)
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
