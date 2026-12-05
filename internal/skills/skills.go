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
	"unicode/utf8"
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
	// Builtin: skill bawaan biner (tidak dapat dihapus, hanya dimatikan).
	Builtin bool `json:"builtin"`
	// Enabled: false bila dimatikan pemilik lewat menu Skill.
	Enabled bool `json:"enabled"`
	// URL asal skill yang dipasang dari tautan (kunci front matter "source").
	SourceURL string `json:"source_url,omitempty"`
}

// ReadToolName adalah tool untuk membaca bagian skill panjang; selalu
// diizinkan saat skill aktif.
const ReadToolName = "skill_read"

// AllowsTool melaporkan apakah tool boleh dipakai saat skill aktif.
func (s *Skill) AllowsTool(name string) bool {
	if s == nil || len(s.Tools) == 0 || name == ReadToolName {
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
	body := strings.TrimSpace(s.Body)
	if len(body) <= InlineLimit {
		b.WriteString("Ikuti langkah berikut:\n")
		b.WriteString(body)
		return b.String()
	}
	// Skill panjang: hanya bagian awal + daftar isi yang selalu dikirim;
	// bagian lain dibaca agen lewat tool skill_read bila dibutuhkan.
	fmt.Fprintf(&b, "Instruksi skill ini panjang (%d karakter). Berikut bagian awalnya; "+
		"untuk bagian lain panggil tool %s dengan name=%q dan section=<judul bagian> (atau offset).\n\n", len(body), ReadToolName, s.Name)
	b.WriteString(cutAt(body, InlineExcerpt))
	if toc := s.Outline(); len(toc) > 0 {
		b.WriteString("\n\nDaftar bagian:\n- " + strings.Join(toc, "\n- "))
	}
	return b.String()
}

// InlineLimit: skill sampai panjang ini dikirim utuh; di atasnya hanya
// cuplikan awal (InlineExcerpt) + daftar isi.
const (
	InlineLimit   = 8000
	InlineExcerpt = 4000
)

// Outline mengembalikan judul-judul Markdown (## …) di isi skill.
func (s *Skill) Outline() []string {
	var out []string
	inCode := false
	for _, l := range strings.Split(s.Body, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") {
			inCode = !inCode
			continue
		}
		if !inCode && strings.HasPrefix(t, "#") {
			h := strings.TrimSpace(strings.TrimLeft(t, "#"))
			if h != "" && len(out) < 60 {
				out = append(out, strings.Repeat("  ", max(0, len(t)-len(strings.TrimLeft(t, "#"))-1))+h)
			}
		}
	}
	return out
}

// Section mengembalikan bagian isi skill: dari judul yang memuat query
// (sampai judul setingkat/lebih tinggi berikutnya), atau dari offset.
// Hasil dibatasi limit karakter; next = offset lanjutan (-1 bila habis).
func (s *Skill) Section(query string, offset, limit int) (text string, next int) {
	body := s.Body
	start, end := 0, len(body)
	if q := strings.ToLower(strings.TrimSpace(query)); q != "" {
		lines := strings.SplitAfter(body, "\n")
		pos, level, found := 0, 0, false
		for _, l := range lines {
			t := strings.TrimSpace(l)
			lv := len(t) - len(strings.TrimLeft(t, "#"))
			if !found && lv > 0 && strings.Contains(strings.ToLower(t), q) {
				start, level, found = pos, lv, true
			} else if found && lv > 0 && lv <= level {
				end = pos
				break
			}
			pos += len(l)
		}
		if !found {
			return "", -1
		}
	}
	start += max(0, offset)
	if start >= end {
		return "", -1
	}
	stop := min(end, start+limit)
	text = cutAt(body[start:stop], limit)
	if start+len(text) < end {
		return text, offset + len(text)
	}
	return text, -1
}

// cutAt memotong teks ≤ n byte di batas baris (tanpa memotong UTF-8).
func cutAt(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := strings.LastIndex(s[:n], "\n")
	if cut < n/2 {
		cut = n
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
	}
	return s[:cut]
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
	s := &Skill{Source: source, Body: strings.TrimSpace(body), Enabled: true}
	fields, err := parseFront(front)
	if err != nil {
		return nil, err
	}
	s.Name = fields["name"].scalar()
	s.Description = fields["description"].scalar()
	s.SourceURL = fields["source"].scalar()
	for _, t := range fields["triggers"].list() {
		s.Triggers = append(s.Triggers, strings.ToLower(t))
	}
	s.Tools = fields["tools"].list()
	switch {
	case !nameRe.MatchString(s.Name):
		return nil, fmt.Errorf("name %q tidak valid (huruf kecil, angka, tanda hubung)", s.Name)
	case s.Description == "":
		return nil, errors.New("description wajib diisi")
	case s.Body == "":
		return nil, errors.New("isi langkah skill kosong")
	case len(s.Body) > MaxBody:
		return nil, fmt.Errorf("isi skill terlalu panjang (maks %d karakter)", MaxBody)
	}
	return s, nil
}

// MaxBody adalah panjang maksimum isi skill. Skill di atas InlineLimit
// tidak dikirim utuh ke model — hanya cuplikan + daftar isi; sisanya dibaca
// lewat tool skill_read — sehingga biaya per pesan tetap wajar.
const MaxBody = 200000

// frontValue adalah nilai satu kunci front matter: teks satu baris, teks
// lanjutan (YAML "|" / ">" atau baris menjorok), dan/atau item daftar "- x".
type frontValue struct {
	text  []string
	items []string
}

func (v frontValue) scalar() string {
	return strings.Trim(strings.TrimSpace(strings.Join(v.text, " ")), `"'`)
}

func (v frontValue) list() []string {
	out := splitList(strings.Join(v.text, ","))
	for _, it := range v.items {
		if it = strings.Trim(strings.TrimSpace(it), `"'`); it != "" {
			out = append(out, it)
		}
	}
	return out
}

// parseFront membaca front matter bergaya YAML sederhana. Selain
// "kunci: nilai", diterima juga nilai multi-baris (description: | atau >,
// baris menjorok) dan daftar "- item" — format SKILL.md dari repositori
// lain (mis. GitHub). Kunci tak dikenal (license, metadata, allowed-tools)
// disimpan tetapi diabaikan pemanggil.
func parseFront(front string) (map[string]frontValue, error) {
	fields := map[string]frontValue{}
	last := ""
	for i, raw := range strings.Split(front, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		indented := raw != strings.TrimLeft(raw, " \t")
		if indented || strings.HasPrefix(line, "- ") {
			if last == "" {
				continue
			}
			v := fields[last]
			if strings.HasPrefix(line, "- ") {
				v.items = append(v.items, strings.TrimPrefix(line, "- "))
			} else {
				v.text = append(v.text, line)
			}
			fields[last] = v
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("baris front matter %d tidak berformat 'kunci: nilai'", i+1)
		}
		last = strings.TrimSpace(strings.ToLower(key))
		val = strings.TrimSpace(val)
		v := frontValue{}
		if val != "" && val != "|" && val != ">" && val != "|-" && val != ">-" {
			v.text = []string{val}
		}
		fields[last] = v
	}
	return fields, nil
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
	disabled := map[string]bool{}
	for _, n := range ReadState(dir).Disabled {
		disabled[n] = true
	}
	add := func(source, content string) {
		s, err := Parse(source, content)
		if err == nil {
			s.Builtin = strings.HasPrefix(source, "bawaan:")
			s.Enabled = !disabled[s.Name]
		}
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

// Get mengambil skill AKTIF berdasarkan nama (nil bila tidak ada atau
// dimatikan).
func (s *Set) Get(name string) *Skill {
	if sk := s.Lookup(name); sk != nil && sk.Enabled {
		return sk
	}
	return nil
}

// Lookup mengambil skill berdasarkan nama, aktif maupun dimatikan.
func (s *Set) Lookup(name string) *Skill {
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
	return s.SelectAllowed(message, nil)
}

// SelectAllowed seperti Select, tetapi hanya mempertimbangkan skill yang
// diizinkan allow (nil = semua) — dipakai agent dengan daftar skill sendiri.
func (s *Set) SelectAllowed(message string, allow func(string) bool) (*Skill, string) {
	if s == nil {
		return nil, ""
	}
	ok := func(sk *Skill) bool { return sk != nil && (allow == nil || allow(sk.Name)) }
	msg := strings.ToLower(strings.TrimSpace(message))
	if strings.HasPrefix(msg, "/") {
		name := strings.Fields(msg[1:])
		if len(name) > 0 {
			if sk := s.Get(name[0]); ok(sk) {
				return sk, "dipanggil eksplisit"
			}
		}
	}
	var best *Skill
	bestScore := 0
	var bestHits []string
	for _, sk := range s.List() {
		if !sk.Enabled || !ok(sk) {
			continue
		}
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

// Raw mengembalikan isi lengkap berkas skill (front matter + isi) — dipakai
// saat IDNBot menyusun perbaikan skill dari pengalaman.
func Raw(s *Skill) (string, error) {
	if s == nil {
		return "", errors.New("skill kosong")
	}
	if name, ok := strings.CutPrefix(s.Source, "bawaan:"); ok {
		data, err := builtinFS.ReadFile("builtin/" + name)
		return string(data), err
	}
	data, err := os.ReadFile(s.Source)
	return string(data), err
}
