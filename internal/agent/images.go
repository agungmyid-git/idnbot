package agent

import (
	"regexp"
	"strings"

	"github.com/agungmyid-git/idnbot/internal/gateway"
)

// ImageLoader membaca gambar tersimpan (berkas dari Telegram/dashboard).
type ImageLoader func(ref string) (mime string, data []byte, err error)

// SetImages memasang pembaca gambar agar foto yang dikirim pemilik bisa
// dilihat model yang mendukung gambar.
func (l *Loop) SetImages(fn ImageLoader) { l.images = fn }

// Penanda lampiran di teks pesan: "[Gambar dari pemilik: nama — f_…]" atau
// "[Berkas dari pemilik: …]". Pembaca hanya mengembalikan gambar dan PDF hasil
// pindaian; dokumen biasa tetap dibaca lewat file_read.
var imageMarkRe = regexp.MustCompile(`\[(?:Gambar|Berkas) dari pemilik: [^\]\n]*?(f_[0-9a-f]{16})`)

const (
	maxImagesPerMessage = 4
	maxImageBytes       = 10 << 20
)

// ImageRefs mengembalikan ID berkas gambar yang ditandai di teks.
func ImageRefs(text string) []string {
	var out []string
	for _, m := range imageMarkRe.FindAllStringSubmatch(text, -1) {
		out = append(out, m[1])
	}
	return out
}

// attachImages melampirkan gambar ke pesan user yang sedang dijawab saja
// (riwayat lama tidak dikirim ulang → hemat token).
func (l *Loop) attachImages(msgs []gateway.Message, prompt string) []gateway.Message {
	refs := ImageRefs(prompt)
	if l.images == nil || len(refs) == 0 {
		return msgs
	}
	idx := -1
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == gateway.RoleUser && strings.Contains(msgs[i].Content, refs[0]) {
			idx = i
			break
		}
	}
	if idx < 0 {
		return msgs
	}
	for i, ref := range refs {
		if i >= maxImagesPerMessage {
			break
		}
		mime, data, err := l.images(ref)
		if err != nil || len(data) == 0 || len(data) > maxImageBytes {
			continue
		}
		msgs[idx].Images = append(msgs[idx].Images, gateway.Image{MIME: mime, Data: data})
	}
	return msgs
}
