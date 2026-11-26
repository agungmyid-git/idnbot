package skills

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// stateFile menyimpan skill yang dimatikan pemilik (di dalam direktori
// skill, agar ikut terbawa saat folder dipindah/dicadangkan).
const stateFile = ".idnbot-skills.json"

// State adalah status skill yang diatur pemilik lewat menu Skill.
type State struct {
	Disabled []string `json:"disabled"`
}

// ReadState membaca status skill; berkas tidak ada = semua aktif.
func ReadState(dir string) State {
	var st State
	if dir == "" {
		return st
	}
	data, err := os.ReadFile(filepath.Join(dir, stateFile))
	if err == nil {
		_ = json.Unmarshal(data, &st)
	}
	return st
}

// SetEnabled mengaktifkan/mematikan skill (bawaan maupun terpasang).
func SetEnabled(dir, name string, enabled bool) error {
	if dir == "" {
		return errors.New("direktori skill tidak diatur")
	}
	st := ReadState(dir)
	st.Disabled = slices.DeleteFunc(st.Disabled, func(n string) bool { return n == name })
	if !enabled {
		st.Disabled = append(st.Disabled, name)
		slices.Sort(st.Disabled)
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(st, "", "  ")
	return writeAtomic(filepath.Join(dir, stateFile), data)
}

// Install menulis skill (konten SKILL.md yang sudah dinormalisasi) ke
// dir/<nama>/SKILL.md. Skill terpasang bernama sama ditimpa hanya bila
// replace bernilai true.
func Install(dir, content string, replace bool) (*Skill, error) {
	if dir == "" {
		return nil, errors.New("direktori skill tidak diatur")
	}
	sk, err := Parse("baru", content)
	if err != nil {
		return nil, err
	}
	folder := filepath.Join(dir, sk.Name)
	path := filepath.Join(folder, "SKILL.md")
	flat := filepath.Join(dir, sk.Name+".md")
	if !replace {
		for _, p := range []string{path, flat} {
			if _, err := os.Stat(p); err == nil {
				return nil, fmt.Errorf("skill %q sudah terpasang — pilih ganti untuk menimpanya", sk.Name)
			}
		}
	}
	if err := os.MkdirAll(folder, 0o750); err != nil {
		return nil, err
	}
	if err := writeAtomic(path, []byte(content)); err != nil {
		return nil, err
	}
	// Versi lama berbentuk berkas datar (mis. dari draf skill) diganti.
	if replace {
		os.Remove(flat)
	}
	sk.Source = path
	return sk, nil
}

// Remove menghapus berkas skill terpasang. Skill bawaan tidak dapat dihapus
// (matikan saja). source harus berada di dalam dir.
func Remove(dir string, sk *Skill) error {
	if sk == nil {
		return errors.New("skill tidak ditemukan")
	}
	if sk.Builtin {
		return errors.New("skill bawaan tidak dapat dihapus — matikan saja")
	}
	absDir, err1 := filepath.Abs(dir)
	absSrc, err2 := filepath.Abs(sk.Source)
	if err1 != nil || err2 != nil || !strings.HasPrefix(absSrc, absDir+string(filepath.Separator)) {
		return errors.New("berkas skill berada di luar direktori skill")
	}
	if err := os.Remove(absSrc); err != nil {
		return err
	}
	if filepath.Base(absSrc) == "SKILL.md" {
		os.Remove(filepath.Dir(absSrc)) // hanya terhapus bila sudah kosong
	}
	// Bersihkan status mati agar nama dapat dipakai lagi dengan bersih.
	_ = SetEnabled(dir, sk.Name, true)
	return nil
}

func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o640); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

// Slug membuat nama skill yang valid dari teks bebas.
func Slug(s string) string {
	s = strings.Trim(slugRe.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > 60 {
		s = strings.Trim(s[:60], "-")
	}
	return s
}

// Draft adalah hasil normalisasi skill sebelum dipasang (untuk pratinjau).
type Draft struct {
	Content  string   `json:"content"`
	Skill    *Skill   `json:"skill"`
	Body     string   `json:"body"`
	Warnings []string `json:"warnings"`
}

var scriptHints = regexp.MustCompile(`(?i)\b(python3?|bash|node|npm|pip install|\.py\b|\.sh\b|scripts/)`)

// Normalize mengubah SKILL.md (format IDNBot atau format lain, mis. SKILL.md
// di GitHub) ke format IDNBot: nama dirapikan, deskripsi satu baris, pemicu
// (dari parameter, front matter, atau nama), dan URL asal. Kunci yang tidak
// dipakai IDNBot (allowed-tools, license, metadata) dibuang dengan peringatan.
func Normalize(content, triggers, sourceURL string, knownTool func(string) bool) (*Draft, error) {
	content = strings.ReplaceAll(strings.TrimPrefix(content, "\ufeff"), "\r\n", "\n")
	front, body := "", content
	if strings.HasPrefix(content, "---\n") {
		rest := content[4:]
		end := strings.Index(rest, "\n---")
		if end < 0 {
			return nil, errors.New("front matter tidak ditutup '---'")
		}
		front, body = rest[:end], strings.TrimPrefix(rest[end+4:], "\n")
	}
	fields, err := parseFront(front)
	if err != nil {
		return nil, err
	}
	body = strings.TrimSpace(body)
	var warnings []string
	name := Slug(fields["name"].scalar())
	if name == "" {
		// Tanpa nama: ambil dari judul Markdown pertama.
		for _, line := range strings.Split(body, "\n") {
			if t := strings.TrimSpace(strings.TrimLeft(line, "#")); strings.HasPrefix(line, "#") && t != "" {
				name = Slug(t)
				break
			}
		}
	}
	if name == "" {
		return nil, errors.New("skill tidak punya nama (kunci name di front matter)")
	}
	desc := fields["description"].scalar()
	if desc == "" {
		return nil, errors.New("skill tidak punya deskripsi (kunci description di front matter)")
	}
	if r := []rune(desc); len(r) > 400 {
		desc = string(r[:400]) + "…"
	}
	trig := splitList(triggers)
	if len(trig) == 0 {
		trig = fields["triggers"].list()
	}
	if len(trig) == 0 {
		trig = []string{strings.ReplaceAll(name, "-", " ")}
		warnings = append(warnings, "Skill ini tidak punya pemicu; dipakai pemicu \""+trig[0]+"\". Ubah bila perlu — skill juga bisa dipanggil dengan /"+name+".")
	}
	tools := fields["tools"].list()
	var unknown []string
	for _, t := range tools {
		if knownTool != nil && !knownTool(t) {
			unknown = append(unknown, t)
		}
	}
	if len(unknown) > 0 {
		return nil, fmt.Errorf("skill memakai tool yang tidak ada di IDNBot: %s", strings.Join(unknown, ", "))
	}
	if _, ok := fields["allowed-tools"]; ok {
		warnings = append(warnings, "Kunci allowed-tools (milik aplikasi lain) diabaikan; skill memakai tool IDNBot yang tersedia.")
	}
	if scriptHints.MatchString(body) {
		warnings = append(warnings, "Instruksi menyebut skrip/perintah (mis. python, bash). IDNBot tidak menjalankan skrip — hanya instruksi teksnya yang dipakai, jadi sebagian langkah mungkin tidak bisa dijalankan.")
	}
	if len(body) > MaxBody {
		return nil, fmt.Errorf("isi skill %d karakter — maksimal %d", len(body), MaxBody)
	}
	if len(body) > InlineLimit {
		warnings = append(warnings, fmt.Sprintf("Skill ini panjang (%d karakter). Agar hemat, hanya bagian awal (±%d karakter) dan daftar isinya yang dikirim ke model setiap kali skill aktif; bagian lain dibaca agen sendiri saat dibutuhkan.", len(body), InlineExcerpt))
	}
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "name: %s\n", name)
	fmt.Fprintf(&b, "description: %s\n", strings.ReplaceAll(desc, "\n", " "))
	fmt.Fprintf(&b, "triggers: %s\n", strings.Join(cleanList(trig), ", "))
	if len(tools) > 0 {
		fmt.Fprintf(&b, "tools: %s\n", strings.Join(tools, ", "))
	}
	if sourceURL != "" {
		fmt.Fprintf(&b, "source: %s\n", sourceURL)
	}
	b.WriteString("---\n")
	b.WriteString(body)
	b.WriteString("\n")
	out := b.String()
	sk, err := Parse("pratinjau", out)
	if err != nil {
		return nil, err
	}
	return &Draft{Content: out, Skill: sk, Body: sk.Body, Warnings: warnings}, nil
}

func cleanList(in []string) []string {
	var out []string
	for _, t := range in {
		t = strings.ToLower(strings.TrimSpace(strings.ReplaceAll(t, ",", " ")))
		if t != "" && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}
