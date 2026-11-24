// Package skills memuat skill Markdown (FR-011, M2 v0.2): kemampuan
// tambahan yang didefinisikan sebagai berkas SKILL.md tanpa mengubah Core.
//
// Format berkas:
//
//	---
//	name: ringkasan-pagi
//	description: Ringkasan pagi berisi tanggal, agenda, dan pengingat
//	triggers: ringkasan pagi, briefing pagi, agenda hari ini
//	tools: time_now, memory_search
//	---
//	Langkah-langkah (instruksi untuk agen) dalam Markdown bebas.
//
// name: huruf kecil, angka, tanda hubung. triggers: frasa (dipisah koma)
// yang memilih skill bila muncul di pesan pengguna; skill juga dapat
// dipanggil eksplisit dengan "/nama-skill" di awal pesan. tools: daftar
// tool yang boleh dipakai saat skill aktif (kosong = semua tool terdaftar);
// skill yang merujuk tool tak terdaftar ditolak dengan pesan jelas.
//
// Skill hanya dibaca dari disk/biner — agen tidak memiliki tool untuk
// menulis skill (larangan self-modification, Thread 07).
package skills

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

//go:embed builtin/*.md
var builtinFS embed.FS

// Skill adalah satu skill yang dimuat.
type Skill struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Triggers    []string `json:"triggers"`
	Tools       []string `json:"tools"`
	Body        string   `json:"-"`
	Source      string   `json:"source"`
}

// AllowsTool melaporkan apakah tool boleh dipakai saat skill aktif.
func (s *Skill) AllowsTool(name string) bool {
	if s == nil || len(s.Tools) == 0 {
		return true
	}
	for _, t := range s.Tools {
		if t == name {
			return true
		}
	}
	return false
}

// Instructions merender skill sebagai pesan system untuk agen.
func (s *Skill) Instructions() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Skill aktif: %s — %s\n", s.Name, s.Description)
	if len(s.Tools) > 0 {
		fmt.Fprintf(&b, "Tool yang boleh dipakai: %s\n", strings.Join(s.Tools, ", "))
	}
	b.WriteString("Ikuti langkah berikut:\n")
	b.WriteString(strings.TrimSpace(s.Body))
	return b.String()
}

// Set adalah kumpulan skill yang valid.
type Set struct {
	skills map[string]*Skill
}

// Rejected mencatat berkas skill yang ditolak beserta alasannya.
type Rejected struct {
	Source string `json:"source"`
	Reason string `json:"reason"`
}

var nameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// Parse mem-parsing isi berkas skill.
func Parse(source, content string) (*Skill, error) {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if !strings.HasPrefix(content, "---\n") {
		return nil, errors.New("tidak diawali front matter '---'")
	}
	rest := content[4:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return nil, errors.New("front matter tidak ditutup '---'")
	}
	front, body := rest[:end], rest[end+4:]
	body = strings.TrimPrefix(body, "\n")
	s := &Skill{Source: source, Body: strings.TrimSpace(body)}
	for i, line := range strings.Split(front, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("baris front matter %d tidak berformat 'kunci: nilai'", i+1)
		}
		key, val = strings.TrimSpace(strings.ToLower(key)), strings.TrimSpace(val)
		switch key {
		case "name":
			s.Name = val
		case "description":
			s.Description = val
		case "triggers":
			for _, t := range splitList(val) {
				s.Triggers = append(s.Triggers, strings.ToLower(t))
			}
		case "tools":
			s.Tools = splitList(val)
		default:
			// Kunci tak dikenal diabaikan agar format dapat berkembang.
		}
	}
	switch {
	case !nameRe.MatchString(s.Name):
		return nil, fmt.Errorf("name %q tidak valid (huruf kecil, angka, tanda hubung)", s.Name)
	case s.Description == "":
		return nil, errors.New("description wajib diisi")
	case s.Body == "":
		return nil, errors.New("isi langkah skill kosong")
	case len(s.Body) > 8000:
		return nil, errors.New("isi skill terlalu panjang (maks 8000 karakter)")
	}
	return s, nil
}

func splitList(v string) []string {
	v = strings.Trim(v, "[]")
	var out []string
	for _, p := range strings.Split(v, ",") {
		p = strings.Trim(strings.TrimSpace(p), `"'`)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Load memuat skill bawaan lalu skill dari dir (berkas *.md atau
// */SKILL.md). Skill di dir menimpa skill bawaan bernama sama. knownTool
// memvalidasi daftar tools; nil = tanpa validasi. dir kosong atau tidak ada
// berarti hanya skill bawaan.
func Load(dir string, knownTool func(string) bool) (*Set, []Rejected, error) {
	set := &Set{skills: map[string]*Skill{}}
	var rejected []Rejected
	add := func(source, content string) {
		s, err := Parse(source, content)
		if err == nil {
			for _, t := range s.Tools {
				if knownTool != nil && !knownTool(t) {
					err = fmt.Errorf("tool %q tidak terdaftar", t)
					break
				}
			}
		}
		if err != nil {
			rejected = append(rejected, Rejected{Source: source, Reason: err.Error()})
			return
		}
		set.skills[s.Name] = s
	}
	entries, _ := fs.ReadDir(builtinFS, "builtin")
	for _, e := range entries {
		data, err := builtinFS.ReadFile("builtin/" + e.Name())
		if err != nil {
			return nil, nil, err
		}
		add("bawaan:"+e.Name(), string(data))
	}
	if dir == "" {
		return set, rejected, nil
	}
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		return set, rejected, nil
	}
	var files []string
	top, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	nested, _ := filepath.Glob(filepath.Join(dir, "*", "SKILL.md"))
	files = append(append(files, top...), nested...)
	sort.Strings(files)
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			rejected = append(rejected, Rejected{Source: f, Reason: err.Error()})
			continue
		}
		add(f, string(data))
	}
	return set, rejected, nil
}

// Get mengambil skill berdasarkan nama.
func (s *Set) Get(name string) *Skill {
	if s == nil {
		return nil
	}
	return s.skills[name]
}

// List mengembalikan semua skill terurut nama.
func (s *Set) List() []*Skill {
	if s == nil {
		return nil
	}
	out := make([]*Skill, 0, len(s.skills))
	for _, sk := range s.skills {
		out = append(out, sk)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Select memilih skill untuk pesan: "/nama-skill" di awal pesan memilih
// eksplisit; selain itu skill dengan frasa pemicu terbanyak yang muncul di
// pesan (seri → nama terurut). Mengembalikan nil bila tidak ada yang cocok.
// Pemilihan deterministik dan tanpa biaya model.
func (s *Set) Select(message string) (*Skill, string) {
	if s == nil {
		return nil, ""
	}
	msg := strings.ToLower(strings.TrimSpace(message))
	if strings.HasPrefix(msg, "/") {
		name := strings.Fields(msg[1:])
		if len(name) > 0 {
			if sk := s.skills[name[0]]; sk != nil {
				return sk, "dipanggil eksplisit"
			}
		}
	}
	var best *Skill
	bestScore := 0
	var bestHits []string
	for _, sk := range s.List() {
		score := 0
		var hits []string
		for _, t := range sk.Triggers {
			if t != "" && strings.Contains(msg, t) {
				score++
				hits = append(hits, t)
			}
		}
		if score > bestScore {
			best, bestScore, bestHits = sk, score, hits
		}
	}
	if best == nil {
		return nil, ""
	}
	return best, "pemicu: " + strings.Join(bestHits, ", ")
}
