// Package files menyimpan berkas yang dikirim pemilik (lewat Telegram atau
// dashboard) dan membaca isinya sebagai teks: PDF, TXT, MD, CSV.
package files

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
)

// MaxBytes adalah ukuran berkas maksimum (sama dengan batas unduh bot Telegram).
const MaxBytes = 20 << 20

// Meta adalah keterangan berkas tersimpan.
type Meta struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Kind string `json:"kind"` // pdf | text | image
	MIME string `json:"mime,omitempty"`
	// Scanned: PDF tanpa lapisan teks (hasil pindaian) — dikirim langsung ke
	// model yang bisa membaca PDF.
	Scanned bool   `json:"scanned,omitempty"`
	Source  string `json:"source"`
	Created string `json:"created"`
}

// Store menyimpan berkas di satu folder: <id>.<ext> + <id>.json.
type Store struct{ dir string }

// NewStore membuat penyimpanan berkas di dir.
func NewStore(dir string) *Store { return &Store{dir: dir} }

var idRe = regexp.MustCompile(`^f_[0-9a-f]{16}$`)

// KindOf menentukan jenis berkas dari nama & isinya; "" bila tidak didukung.
func KindOf(name string, head []byte) string {
	if bytes.HasPrefix(head, []byte("%PDF")) {
		return "pdf"
	}
	if ImageMIME(head) != "" {
		return "image"
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt", ".md", ".csv", ".json", ".log":
		if utf8.Valid(head) {
			return "text"
		}
	}
	return ""
}

// ImageMIME mengenali gambar dari isinya (JPEG, PNG, WebP, GIF); "" bila bukan.
func ImageMIME(head []byte) string {
	switch {
	case bytes.HasPrefix(head, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg"
	case bytes.HasPrefix(head, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case len(head) >= 12 && string(head[:4]) == "RIFF" && string(head[8:12]) == "WEBP":
		return "image/webp"
	case bytes.HasPrefix(head, []byte("GIF8")):
		return "image/gif"
	}
	return ""
}

// Image membaca lampiran yang dilihat langsung oleh model: gambar, atau PDF
// hasil pindaian (tanpa teks). Dokumen biasa dibaca lewat Text.
func (s *Store) Image(ref string) (string, []byte, error) {
	m, err := s.Get(ref)
	if err != nil {
		return "", nil, err
	}
	switch {
	case m.Kind == "image":
	case m.Kind == "pdf" && m.Scanned:
	default:
		return "", nil, fmt.Errorf("berkas %s bukan gambar/PDF pindaian", m.ID)
	}
	data, err := os.ReadFile(s.dataPath(m.ID))
	if err != nil {
		return "", nil, err
	}
	if m.Kind == "pdf" {
		return "application/pdf", data, nil
	}
	return ImageMIME(data), data, nil
}

// Visual mengembalikan lampiran yang dilihat langsung oleh model: gambar
// apa adanya; PDF hasil pindaian sebagai foto JPEG per halaman (didukung
// hampir semua model vision), atau PDF utuh bila fotonya tidak bisa diambil.
func (s *Store) Visual(ref string) ([]Blob, error) {
	mime, data, err := s.Image(ref)
	if err != nil {
		return nil, err
	}
	if mime == "application/pdf" {
		if pages := scanJPEGs(data); len(pages) > 0 {
			out := make([]Blob, len(pages))
			for i, p := range pages {
				out[i] = Blob{MIME: "image/jpeg", Data: p}
			}
			return out, nil
		}
	}
	return []Blob{{MIME: mime, Data: data}}, nil
}

// Save menyimpan isi berkas; jenis yang tidak didukung ditolak.
func (s *Store) Save(name string, data []byte, source string) (*Meta, error) {
	if len(data) == 0 {
		return nil, errors.New("berkas kosong")
	}
	if len(data) > MaxBytes {
		return nil, fmt.Errorf("berkas terlalu besar (maks %d MB)", MaxBytes>>20)
	}
	kind := KindOf(name, data[:min(len(data), 4096)])
	if kind == "" {
		return nil, errors.New("jenis berkas belum didukung — kirim PDF, TXT, MD, CSV, atau gambar (JPG/PNG/WebP)")
	}
	b := make([]byte, 8)
	rand.Read(b)
	m := &Meta{ID: "f_" + hex.EncodeToString(b), Name: cleanName(name), Size: int64(len(data)), Kind: kind,
		Source: source, Created: time.Now().UTC().Format(time.RFC3339), MIME: ImageMIME(data[:min(len(data), 16)])}
	if err := os.MkdirAll(s.dir, 0o750); err != nil {
		return nil, err
	}
	if err := os.WriteFile(s.dataPath(m.ID), data, 0o640); err != nil {
		return nil, err
	}
	if kind == "pdf" {
		if text, n, err := pdfText(s.dataPath(m.ID), ""); err == nil && n > 0 && len(strings.TrimSpace(pageHeadRe.ReplaceAllString(text, ""))) < 10*n {
			m.Scanned = true // hampir tanpa teks per halaman
		} else if err != nil {
			m.Scanned = true // tidak terbaca sebagai teks
		}
	}
	meta, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(s.dir, m.ID+".json"), meta, 0o640); err != nil {
		return nil, err
	}
	return m, nil
}

func cleanName(n string) string {
	n = filepath.Base(strings.ReplaceAll(n, "\\", "/"))
	n = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"|?*`, r) {
			return '_'
		}
		return r
	}, n)
	if n == "" || n == "." {
		n = "berkas"
	}
	if r := []rune(n); len(r) > 120 {
		n = string(r[:120])
	}
	return n
}

func (s *Store) dataPath(id string) string { return filepath.Join(s.dir, id+".bin") }

// Get mengambil keterangan berkas. ref boleh "file:f_…" atau "f_…".
func (s *Store) Get(ref string) (*Meta, error) {
	id := strings.TrimPrefix(strings.TrimSpace(ref), "file:")
	if !idRe.MatchString(id) {
		return nil, fmt.Errorf("ID berkas %q tidak valid (bentuk file:f_…)", ref)
	}
	data, err := os.ReadFile(filepath.Join(s.dir, id+".json"))
	if err != nil {
		return nil, fmt.Errorf("berkas %s tidak ditemukan", id)
	}
	var m Meta
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// Text membaca isi berkas sebagai teks. Untuk PDF, pages "3-5" memilih
// halaman (kosong = semua). Mengembalikan teks dan jumlah halaman.
func (s *Store) Text(m *Meta, pages string) (string, int, error) {
	path := s.dataPath(m.ID)
	if m.Kind == "image" {
		return "", 0, errors.New("ini gambar, bukan dokumen teks — isinya sudah terlampir untuk dilihat langsung (bila model mendukung gambar)")
	}
	if m.Kind == "text" {
		data, err := os.ReadFile(path)
		return string(data), 0, err
	}
	return pdfText(path, pages)
}

// pageHeadRe adalah judul halaman yang ditambahkan pdfText.
var pageHeadRe = regexp.MustCompile(`(?m)^--- Halaman \d+ ---$`)

var rangeRe = regexp.MustCompile(`^\s*(\d+)\s*(?:-\s*(\d+))?\s*$`)

func pdfText(path, pages string) (text string, n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("PDF tidak dapat dibaca (rusak atau format tidak didukung): %v", r)
		}
	}()
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", 0, fmt.Errorf("PDF tidak dapat dibuka: %w", err)
	}
	defer f.Close()
	n = r.NumPage()
	from, to := 1, n
	if m := rangeRe.FindStringSubmatch(pages); m != nil {
		fmt.Sscan(m[1], &from)
		to = from
		if m[2] != "" {
			fmt.Sscan(m[2], &to)
		}
	}
	from, to = max(1, from), min(n, to)
	var b strings.Builder
	fonts := map[string]*pdf.Font{}
	for i := from; i <= to; i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		for _, name := range p.Fonts() {
			if _, ok := fonts[name]; !ok {
				f := p.Font(name)
				fonts[name] = &f
			}
		}
		t, err := p.GetPlainText(fonts)
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "\n--- Halaman %d ---\n%s", i, strings.TrimSpace(t))
		if b.Len() > 2_000_000 {
			break
		}
	}
	out := strings.TrimSpace(b.String())
	if strings.TrimSpace(strings.NewReplacer("--- Halaman", "", "---", "").Replace(out)) == "" {
		return "", n, errors.New("PDF ini tidak berisi teks yang bisa dibaca (mungkin hasil pindaian/gambar — butuh OCR)")
	}
	return out, n, nil
}

// Fetch mengunduh berkas dari tautan https publik (bukan jaringan lokal).
func (s *Store) Fetch(ctx context.Context, raw string) (*Meta, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, errors.New("tautan harus diawali https://")
	}
	if err := checkPublic(ctx, u); err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("terlalu banyak pengalihan")
		}
		return checkPublic(req.Context(), req.URL)
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "IDNBot")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	name := filepath.Base(u.Path)
	if name == "" || name == "/" || name == "." {
		name = "unduhan.pdf"
	}
	return s.Save(name, data, raw)
}

func checkPublic(ctx context.Context, u *url.URL) error {
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") || strings.HasSuffix(strings.ToLower(host), ".local") {
		return fmt.Errorf("alamat %s tidak diizinkan", host)
	}
	bad := func(ip net.IP) bool {
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || ip.IsMulticast()
	}
	if ip := net.ParseIP(host); ip != nil {
		if bad(ip) {
			return fmt.Errorf("alamat %s bukan alamat publik", host)
		}
		return nil
	}
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip", host)
	if err != nil {
		if p, _ := http.ProxyFromEnvironment(&http.Request{URL: u}); p != nil {
			return nil
		}
		return err
	}
	for _, ip := range ips {
		if bad(ip) {
			return fmt.Errorf("alamat %s bukan alamat publik", host)
		}
	}
	return nil
}
