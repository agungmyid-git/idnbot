package files

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// makePDF membuat PDF sederhana satu halaman per teks.
func makePDF(pages ...string) []byte {
	var b bytes.Buffer
	var offs []int
	obj := func(s string) { offs = append(offs, b.Len()); b.WriteString(s) }
	b.WriteString("%PDF-1.4\n")
	n := len(pages)
	kids := ""
	for i := range pages {
		kids += fmt.Sprintf("%d 0 R ", 4+i*2)
	}
	obj("1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	obj(fmt.Sprintf("2 0 obj\n<< /Type /Pages /Kids [%s] /Count %d >>\nendobj\n", kids, n))
	obj("3 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>\nendobj\n")
	for i, p := range pages {
		stream := fmt.Sprintf("BT /F1 12 Tf 72 720 Td (%s) Tj ET", p)
		obj(fmt.Sprintf("%d 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>\nendobj\n", 4+i*2, 5+i*2))
		obj(fmt.Sprintf("%d 0 obj\n<< /Length %d >>\nstream\n%s\nendstream\nendobj\n", 5+i*2, len(stream), stream))
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offs)+1, xref)
	return b.Bytes()
}

func TestPDFText(t *testing.T) {
	s := NewStore(t.TempDir())
	m, err := s.Save("laporan.pdf", makePDF("Anggaran sekolah 2027", "Tenggat 15 Desember"), "uji")
	if err != nil || m.Kind != "pdf" {
		t.Fatalf("simpan: %+v %v", m, err)
	}
	got, err := s.Get("file:" + m.ID)
	if err != nil || got.Name != "laporan.pdf" {
		t.Fatalf("get: %+v %v", got, err)
	}
	text, n, err := s.Text(got, "")
	if err != nil || n != 2 || !strings.Contains(text, "Anggaran sekolah 2027") || !strings.Contains(text, "Halaman 2") {
		t.Fatalf("teks: %d %v %q", n, err, text)
	}
	text, _, _ = s.Text(got, "2")
	if strings.Contains(text, "Anggaran") || !strings.Contains(text, "Tenggat") {
		t.Fatalf("halaman 2 saja: %q", text)
	}
}

func TestSaveRejects(t *testing.T) {
	s := NewStore(t.TempDir())
	if _, err := s.Save("x.exe", []byte("MZ\x90\x00"), ""); err == nil {
		t.Fatal("exe harus ditolak")
	}
	if _, err := s.Save("rusak.pdf", []byte("%PDF-1.4 rusak"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("../../etc/passwd"); err == nil {
		t.Fatal("ID tidak valid harus ditolak")
	}
	m, _ := s.Save("catatan.md", []byte("# Judul\nisi"), "")
	if text, _, err := s.Text(m, ""); err != nil || !strings.Contains(text, "isi") {
		t.Fatalf("teks md: %q %v", text, err)
	}
}

func TestBrokenPDFNoPanic(t *testing.T) {
	s := NewStore(t.TempDir())
	m, _ := s.Save("rusak.pdf", []byte("%PDF-1.4\n1 0 obj << >> endobj\ntrailer << >>\n%%EOF"), "")
	if _, _, err := s.Text(m, ""); err == nil {
		t.Fatal("PDF rusak harus mengembalikan error, bukan panic")
	}
}
