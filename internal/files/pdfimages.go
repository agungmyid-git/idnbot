package files

import (
	"bytes"
	"crypto/sha256"
)

// Blob adalah satu lampiran visual (gambar atau PDF) untuk model.
type Blob struct {
	MIME string
	Data []byte
}

const (
	maxScanPages   = 8       // halaman pindaian yang dikirim ke model
	minScanJPEG    = 4 << 10 // abaikan JPEG kecil (logo, ikon)
	maxScanJPEGLen = 10 << 20
)

var (
	streamKw    = []byte("stream")
	endstreamKw = []byte("endstream")
	jpegSOI     = []byte{0xFF, 0xD8, 0xFF}
)

// scanJPEGs mengambil foto halaman (JPEG/DCTDecode) dari PDF hasil
// pindaian tanpa merender PDF: aplikasi scanner menyimpan tiap halaman
// sebagai satu JPEG utuh. Gambar yang sama (mis. tanda air) hanya diambil
// sekali. Hasil kosong berarti PDF memakai format lain (mis. JBIG2) —
// pemanggil lalu mengirim PDF-nya saja.
func scanJPEGs(pdf []byte) [][]byte {
	var out [][]byte
	seen := map[[32]byte]bool{}
	for i := 0; i < len(pdf) && len(out) < maxScanPages; {
		k := bytes.Index(pdf[i:], streamKw)
		if k < 0 {
			break
		}
		start := i + k + len(streamKw)
		i = start
		// "stream" harus diikuti CRLF atau LF (bukan bagian "endstream").
		if k >= 3 && bytes.HasSuffix(pdf[:start-len(streamKw)], []byte("end")) {
			continue
		}
		if start < len(pdf) && pdf[start] == '\r' {
			start++
		}
		if start < len(pdf) && pdf[start] == '\n' {
			start++
		}
		if !bytes.HasPrefix(pdf[start:], jpegSOI) {
			continue
		}
		end := bytes.Index(pdf[start:], endstreamKw)
		if end < 0 {
			break
		}
		data := pdf[start : start+end]
		// Potong sampai penanda akhir JPEG (FFD9) terakhir.
		if eoi := bytes.LastIndex(data, []byte{0xFF, 0xD9}); eoi > 0 {
			data = data[:eoi+2]
		}
		i = start + end + len(endstreamKw)
		if len(data) < minScanJPEG || len(data) > maxScanJPEGLen {
			continue
		}
		h := sha256.Sum256(data)
		if seen[h] {
			continue
		}
		seen[h] = true
		out = append(out, append([]byte(nil), data...))
	}
	return out
}
