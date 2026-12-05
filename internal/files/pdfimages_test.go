package files

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

// fakeJPEG membuat JPEG berderau (cukup besar untuk lolos batas minimum).
func fakeJPEG(t *testing.T, seed int) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 200, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			img.SetGray(x, y, color.Gray{uint8((x*7 + y*13 + seed*31 + x*y) % 251)})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// scanPDF meniru PDF aplikasi scanner: tiap halaman satu XObject DCTDecode.
func scanPDF(pages ...[]byte) []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	for i, p := range pages {
		fmt.Fprintf(&b, "%d 0 obj\n<< /Type /XObject /Subtype /Image /Width 200 /Height 200 /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\r\n", i+10, len(p))
		b.Write(p)
		b.WriteString("\r\nendstream\nendobj\n")
		fmt.Fprintf(&b, "%d 0 obj\n<< /Length 20 >>\nstream\nq 200 0 0 200 0 0 cm\nendstream\nendobj\n", i+50)
	}
	b.WriteString("trailer\n<< >>\n%%EOF\n")
	return b.Bytes()
}

func TestScanJPEGs(t *testing.T) {
	p1, p2 := fakeJPEG(t, 1), fakeJPEG(t, 2)
	got := scanJPEGs(scanPDF(p1, p2, p1)) // halaman 3 = duplikat
	if len(got) != 2 || !bytes.Equal(got[0], p1) || !bytes.Equal(got[1], p2) {
		t.Fatalf("halaman: %d", len(got))
	}
	if len(scanJPEGs([]byte("%PDF-1.4\n1 0 obj\n<< >>\nstream\nBT /F1 12 Tf (halo) Tj ET\nendstream\n"))) != 0 {
		t.Fatal("PDF teks tidak boleh menghasilkan foto")
	}
}

func TestVisualScannedPDF(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	p1 := fakeJPEG(t, 3)
	m, err := s.Save("scan.pdf", scanPDF(p1), "telegram")
	if err != nil {
		t.Fatal(err)
	}
	if !m.Scanned {
		t.Fatal("harus terdeteksi sebagai pindaian")
	}
	blobs, err := s.Visual(m.ID)
	if err != nil || len(blobs) != 1 || blobs[0].MIME != "image/jpeg" || !bytes.Equal(blobs[0].Data, p1) {
		t.Fatalf("visual: %v %+v", err, blobs)
	}
	// PDF pindaian tanpa JPEG (mis. JBIG2) tetap dikirim sebagai PDF.
	m2, _ := s.Save("scan2.pdf", []byte("%PDF-1.4\n1 0 obj\n<< /Filter /JBIG2Decode /Length 3 >>\nstream\nabc\nendstream\nendobj\n%%EOF\n"), "telegram")
	if m2 != nil && m2.Scanned {
		if b2, err := s.Visual(m2.ID); err != nil || len(b2) != 1 || b2[0].MIME != "application/pdf" {
			t.Fatalf("cadangan PDF: %v %+v", err, b2)
		}
	}
}

// flatePDF meniru PDF dari foto berformat FlateDecode (mis. "Microsoft
// Print to PDF"), dengan prediktor PNG dan masker transparansi.
func flatePDF(t *testing.T) []byte {
	t.Helper()
	const w, h = 400, 400
	var rows bytes.Buffer
	for y := 0; y < h; y++ {
		rows.WriteByte(2) // filter PNG "Up"
		for x := 0; x < w*3; x++ {
			if y == 0 {
				rows.WriteByte(byte(x % 251))
			} else {
				rows.WriteByte(1)
			}
		}
	}
	var z bytes.Buffer
	zw := zlib.NewWriter(&z)
	zw.Write(rows.Bytes())
	zw.Close()
	mask := bytes.Repeat([]byte{255}, w*h)
	var zm bytes.Buffer
	zw = zlib.NewWriter(&zm)
	zw.Write(mask)
	zw.Close()
	var b bytes.Buffer
	b.WriteString("%PDF-1.7\n")
	fmt.Fprintf(&b, "5 0 obj\n<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /SMask 6 0 R /Filter /FlateDecode /DecodeParms << /Predictor 15 /Colors 3 /Columns %d >> /Length %d >>\nstream\n", w, h, w, z.Len())
	b.Write(z.Bytes())
	b.WriteString("\nendstream\nendobj\n")
	fmt.Fprintf(&b, "6 0 obj\n<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode /Length %d >>\nstream\n", w, h, zm.Len())
	b.Write(zm.Bytes())
	b.WriteString("\nendstream\nendobj\n%%EOF\n")
	return b.Bytes()
}

func TestScanFlateImage(t *testing.T) {
	got := scanJPEGs(flatePDF(t))
	if len(got) != 1 {
		t.Fatalf("halaman: %d (masker harus dilewati)", len(got))
	}
	img, err := jpeg.Decode(bytes.NewReader(got[0]))
	if err != nil || img.Bounds().Dx() != 400 {
		t.Fatalf("jpeg: %v", err)
	}
	// Baris ke-10 = baris pertama + 9 (filter "Up" menambah 1 per baris).
	r, _, _, _ := img.At(0, 10).RGBA()
	if v := int(r >> 8); v < 5 || v > 13 {
		t.Fatalf("piksel hasil prediktor salah: %d", v)
	}
}
