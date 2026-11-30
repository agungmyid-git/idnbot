package tools

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/agungmyid-git/idnbot/internal/files"
	"github.com/agungmyid-git/idnbot/internal/policy"
)

// Tool berkas: file_read membaca berkas yang dikirim pemilik (otomatis);
// pdf_fetch mengunduh PDF dari internet (butuh persetujuan).

type fileReadTool struct{ s *files.Store }
type pdfFetchTool struct{ s *files.Store }

// RegisterFileTools mendaftarkan file_read dan pdf_fetch.
func RegisterFileTools(reg *Registry, s *files.Store) error {
	if err := reg.Register(fileReadTool{s}); err != nil {
		return err
	}
	return reg.Register(pdfFetchTool{s})
}

const fileChunk = 12000

func chunk(text string, offset int) (string, int) {
	if offset < 0 || offset >= len(text) {
		return "", -1
	}
	end := min(len(text), offset+fileChunk)
	for end < len(text) && !utf8.RuneStart(text[end]) {
		end--
	}
	if end < len(text) {
		return text[offset:end], end
	}
	return text[offset:], -1
}

func (fileReadTool) Name() string { return "file_read" }
func (fileReadTool) Description() string {
	return "Baca isi berkas yang dikirim pemilik (PDF, TXT, MD, CSV) berdasarkan ID file:f_…. " +
		"Untuk PDF panjang pakai pages (mis. \"1-5\") atau offset dari bacaan sebelumnya."
}
func (fileReadTool) Risk() policy.Risk      { return policy.RiskLow }
func (fileReadTool) Timeout() time.Duration { return 60 * time.Second }
func (fileReadTool) MaxOutputBytes() int    { return fileChunk + 600 }
func (fileReadTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{
		"file":   {"string", "ID berkas, mis. file:f_0123456789abcdef"},
		"pages":  {"string", "Halaman PDF, mis. \"3\" atau \"2-6\" (opsional)"},
		"offset": {"integer", "Posisi lanjutan dari bacaan sebelumnya (opsional)"},
	}, "file")
}
func (t fileReadTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	ref, _ := args["file"].(string)
	m, err := t.s.Get(ref)
	if err != nil {
		return "", err
	}
	if m.Kind == "pdf" && m.Scanned {
		return fmt.Sprintf("Berkas %s adalah PDF hasil pindaian (tanpa teks yang bisa diambil). Halaman-halamannya sudah dilampirkan langsung "+
			"ke pesan pemilik sebagai gambar (maks 8 halaman) — baca dari gambar itu. Bila gambarnya tidak terlihat, model yang dipakai belum "+
			"bisa melihat gambar: minta pemilik memilih model vision (mis. GPT-4o-mini, Gemini Flash, Claude) di menu Model AI.", m.Name), nil
	}
	pages, _ := args["pages"].(string)
	offset := 0
	if f, ok := args["offset"].(float64); ok && f > 0 {
		offset = int(f)
	}
	text, n, err := t.s.Text(m, pages)
	if err != nil {
		return "", err
	}
	part, next := chunk(text, offset)
	var b strings.Builder
	fmt.Fprintf(&b, "Berkas %s (%s", m.Name, m.Kind)
	if n > 0 {
		fmt.Fprintf(&b, ", %d halaman", n)
	}
	fmt.Fprintf(&b, ", %d karakter teks)\n", len(text))
	b.WriteString(part)
	if next > 0 {
		fmt.Fprintf(&b, "\n\n[bersambung — panggil file_read lagi dengan offset=%d", next)
		if pages != "" {
			fmt.Fprintf(&b, " dan pages=%q", pages)
		}
		b.WriteString("]")
	}
	return b.String(), nil
}

func (pdfFetchTool) Name() string { return "pdf_fetch" }
func (pdfFetchTool) Description() string {
	return "Unduh PDF dari tautan https publik lalu simpan sebagai berkas (butuh persetujuan pemilik). " +
		"Mengembalikan ID file:f_… dan awal isinya; baca lanjutannya dengan file_read."
}
func (pdfFetchTool) Risk() policy.Risk      { return policy.RiskMedium }
func (pdfFetchTool) Timeout() time.Duration { return 90 * time.Second }
func (pdfFetchTool) MaxOutputBytes() int    { return 4500 }
func (pdfFetchTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{"url": {"string", "Tautan https ke berkas PDF"}}, "url")
}
func (t pdfFetchTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	u, _ := args["url"].(string)
	m, err := t.s.Fetch(ctx, u)
	if err != nil {
		return "", err
	}
	text, n, err := t.s.Text(m, "")
	if err != nil {
		return fmt.Sprintf("tersimpan sebagai file:%s (%s), tetapi teksnya tidak terbaca: %v", m.ID, m.Name, err), nil
	}
	part, _ := chunk(text, 0)
	if len(part) > 3500 {
		part = part[:3500]
		for len(part) > 0 && !utf8.RuneStart(part[len(part)-1]) {
			part = part[:len(part)-1]
		}
	}
	return fmt.Sprintf("tersimpan sebagai file:%s (%s, %d halaman, %d karakter). Awal isi:\n%s\n\n[baca lanjutannya dengan file_read file=file:%s offset=%d]",
		m.ID, m.Name, n, len(text), part, m.ID, len(part)), nil
}
