package files

import (
	"bytes"
	"compress/zlib"
	"encoding/ascii85"
	"crypto/sha256"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"regexp"
	"strconv"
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

// scanJPEGs mengambil foto halaman dari PDF hasil pindaian atau PDF yang
// dibuat dari foto, tanpa merender PDF: tiap halaman biasanya satu gambar
// utuh, disimpan sebagai JPEG (DCTDecode) atau piksel terkompresi
// (FlateDecode, mis. "Microsoft Print to PDF") — yang kedua diubah ke JPEG.
// Gambar yang sama (mis. tanda air) dan masker transparansi dilewati. Hasil
// kosong berarti format lain (mis. JBIG2) — pemanggil mengirim PDF-nya saja.
func scanJPEGs(pdf []byte) [][]byte {
	var out [][]byte
	seen := map[[32]byte]bool{}
	masks := map[string]bool{}
	for _, m := range smaskRe.FindAllSubmatch(pdf, -1) {
		masks[string(m[1])] = true
	}
	for i := 0; i < len(pdf) && len(out) < maxScanPages; {
		k := bytes.Index(pdf[i:], streamKw)
		if k < 0 {
			break
		}
		kwAt := i + k
		start := kwAt + len(streamKw)
		i = start
		// "stream" harus diikuti CRLF atau LF (bukan bagian "endstream").
		if bytes.HasSuffix(pdf[:kwAt], []byte("end")) {
			continue
		}
		if start < len(pdf) && pdf[start] == '\r' {
			start++
		}
		if start < len(pdf) && pdf[start] == '\n' {
			start++
		}
		end := bytes.Index(pdf[start:], endstreamKw)
		if end < 0 {
			break
		}
		raw := pdf[start : start+end]
		i = start + end + len(endstreamKw)
		var data []byte
		if bytes.HasPrefix(raw, jpegSOI) {
			data = raw
			// Potong sampai penanda akhir JPEG (FFD9) terakhir.
			if eoi := bytes.LastIndex(data, []byte{0xFF, 0xD9}); eoi > 0 {
				data = data[:eoi+2]
			}
		} else {
			num, dict := objDict(pdf, kwAt)
			if masks[num] {
				continue
			}
			data = flateImage(dict, raw)
		}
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

var (
	smaskRe  = regexp.MustCompile(`/SMask\s+(\d+)\s+\d+\s+R`)
	objRe    = regexp.MustCompile(`(\d+)\s+\d+\s+obj\b`)
	intKeyRe = func(k string) *regexp.Regexp { return regexp.MustCompile(`/` + k + `\s+(\d+)`) }
	widthRe  = intKeyRe("Width")
	heightRe = intKeyRe("Height")
	bpcRe    = intKeyRe("BitsPerComponent")
	predRe   = intKeyRe("Predictor")
	imageRe  = regexp.MustCompile(`/Subtype\s*/Image\b`)
	flateRe  = regexp.MustCompile(`/Filter\s*(?:\[\s*(?:/ASCII85Decode\s*)?)?/FlateDecode`)
)

// objDict mengembalikan nomor objek dan teks kamus objek tepat sebelum
// kata "stream" di posisi kwAt.
func objDict(pdf []byte, kwAt int) (string, []byte) {
	from := kwAt - 4096
	if from < 0 {
		from = 0
	}
	seg := pdf[from:kwAt]
	locs := objRe.FindAllSubmatchIndex(seg, -1)
	if len(locs) == 0 {
		return "", seg
	}
	l := locs[len(locs)-1]
	return string(seg[l[2]:l[3]]), seg[l[1]:]
}

func intKey(re *regexp.Regexp, dict []byte) int {
	m := re.FindSubmatch(dict)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(string(m[1]))
	return n
}

const (
	minScanSide = 300  // gambar lebih kecil dari ini bukan halaman (ikon, logo)
	maxScanSide = 2400 // halaman diperkecil ke sisi terpanjang ini
	maxRawBytes = 80 << 20
)

// flateImage mengubah gambar FlateDecode 8-bit (abu-abu/RGB/CMYK) menjadi
// JPEG. Nil bila bukan gambar halaman yang didukung.
func flateImage(dict, raw []byte) []byte {
	if !imageRe.Match(dict) || !flateRe.Match(dict) || bytes.Contains(dict, []byte("/Indexed")) || bytes.Contains(dict, []byte("/DecodeParms")) && intKey(predRe, dict) > 0 && intKey(predRe, dict) < 10 {
		return nil
	}
	w, h := intKey(widthRe, dict), intKey(heightRe, dict)
	if intKey(bpcRe, dict) != 8 || w < minScanSide || h < minScanSide || w*h > maxRawBytes/4 {
		return nil
	}
	if bytes.Contains(dict, []byte("/ASCII85Decode")) {
		// Beberapa pembuat PDF membungkus data sebagai teks ASCII85 dulu.
		enc := bytes.TrimSuffix(bytes.TrimSpace(raw), []byte("~>"))
		dec := make([]byte, len(enc))
		n, _, err := ascii85.Decode(dec, enc, true)
		if err != nil {
			return nil
		}
		raw = dec[:n]
	}
	zr, err := zlib.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	px, err := io.ReadAll(io.LimitReader(zr, maxRawBytes))
	if err != nil && len(px) == 0 {
		return nil
	}
	png := intKey(predRe, dict) >= 10
	// Jumlah komponen warna ditebak dari ukuran data (aman untuk ICCBased).
	comps := 0
	for _, c := range []int{1, 3, 4} {
		row := w * c
		if png {
			row++
		}
		if len(px) == row*h {
			comps = c
			break
		}
	}
	if comps == 0 {
		return nil
	}
	if png {
		if px = unpredictPNG(px, w*comps, comps, h); px == nil {
			return nil
		}
	}
	step := 1
	for max(w, h)/step > maxScanSide {
		step++
	}
	ow, oh := w/step, h/step
	var img image.Image
	switch comps {
	case 1:
		g := image.NewGray(image.Rect(0, 0, ow, oh))
		for y := 0; y < oh; y++ {
			for x := 0; x < ow; x++ {
				g.Pix[y*g.Stride+x] = px[(y*step)*w+x*step]
			}
		}
		img = g
	default:
		c := image.NewRGBA(image.Rect(0, 0, ow, oh))
		for y := 0; y < oh; y++ {
			for x := 0; x < ow; x++ {
				o := ((y*step)*w + x*step) * comps
				var r, g, b uint8
				if comps == 3 {
					r, g, b = px[o], px[o+1], px[o+2]
				} else {
					r, g, b = color.CMYKToRGB(px[o], px[o+1], px[o+2], px[o+3])
				}
				d := y*c.Stride + x*4
				c.Pix[d], c.Pix[d+1], c.Pix[d+2], c.Pix[d+3] = r, g, b, 255
			}
		}
		img = c
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil
	}
	return out.Bytes()
}

// unpredictPNG membalik filter prediktor PNG per baris (Predictor >= 10).
func unpredictPNG(data []byte, rowLen, bpp, rows int) []byte {
	out := make([]byte, rowLen*rows)
	prev := make([]byte, rowLen)
	for y := 0; y < rows; y++ {
		src := data[y*(rowLen+1):]
		ft, line := src[0], src[1:rowLen+1]
		cur := out[y*rowLen : (y+1)*rowLen]
		for x := 0; x < rowLen; x++ {
			var a, c byte
			if x >= bpp {
				a, c = cur[x-bpp], prev[x-bpp]
			}
			b := prev[x]
			switch ft {
			case 0:
				cur[x] = line[x]
			case 1:
				cur[x] = line[x] + a
			case 2:
				cur[x] = line[x] + b
			case 3:
				cur[x] = line[x] + byte((int(a)+int(b))/2)
			case 4:
				cur[x] = line[x] + paeth(a, b, c)
			default:
				return nil
			}
		}
		prev = cur
	}
	return out
}

func paeth(a, b, c byte) byte {
	p := int(a) + int(b) - int(c)
	pa, pb, pc := abs(p-int(a)), abs(p-int(b)), abs(p-int(c))
	switch {
	case pa <= pb && pa <= pc:
		return a
	case pb <= pc:
		return b
	}
	return c
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
