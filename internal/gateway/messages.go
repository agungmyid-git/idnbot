package gateway

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

// Peran pesan dalam percakapan terstruktur (M0 v0.2).
const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleTool      = "tool"
)

// Message adalah satu pesan percakapan terstruktur yang dikirim ke provider.
// Pesan assistant dapat membawa ToolCalls; setiap tool call wajib dijawab
// oleh satu pesan tool dengan ToolCallID yang sama.
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	// Name adalah nama tool untuk pesan bertipe tool.
	Name string `json:"name,omitempty"`
	// Raw adalah isi asli pesan assistant dari provider (RawProvider),
	// dikirim ulang APA ADANYA ke provider yang sama. Dipakai Anthropic:
	// blok thinking harus diputar ulang tanpa diubah (bertanda tangan).
	// Provider lain memakai Content/ToolCalls dan mengabaikan Raw.
	Raw         json.RawMessage `json:"raw,omitempty"`
	RawProvider string          `json:"raw_provider,omitempty"`
	// Images dilampirkan pada pesan user (foto dari Telegram/dashboard).
	// Tidak disimpan ke riwayat — hanya untuk pesan yang sedang dijawab.
	Images []Image `json:"-"`
}

// Image adalah lampiran yang dilihat langsung oleh model: gambar
// (JPEG/PNG/WebP/GIF) atau PDF (MIME application/pdf, mis. hasil pindaian).
type Image struct {
	MIME string
	Data []byte
}

// IsPDF: lampiran berupa dokumen PDF.
func (i Image) IsPDF() bool { return i.MIME == "application/pdf" }

// DataURL mengembalikan gambar sebagai data URL base64.
func (i Image) DataURL() string {
	return "data:" + i.MIME + ";base64," + base64.StdEncoding.EncodeToString(i.Data)
}

// HasImages: ada pesan yang membawa gambar.
func HasImages(msgs []Message) bool {
	for _, m := range msgs {
		if len(m.Images) > 0 {
			return true
		}
	}
	return false
}

// WithoutImages membuang gambar dan menambahkan catatan untuk model yang
// tidak bisa membaca gambar.
func WithoutImages(msgs []Message) []Message {
	out := make([]Message, len(msgs))
	for i, m := range msgs {
		if len(m.Images) > 0 {
			m.Content += fmt.Sprintf("\n\n[%d lampiran (gambar/PDF pindaian) tidak bisa dibaca model ini. Beri tahu pemilik untuk memilih model yang mendukung gambar/PDF (mis. Claude, GPT-4o/4.1, Gemini) di menu Model AI, atau mengirim foto halamannya.]", len(m.Images))
			m.Images = nil
		}
		out[i] = m
	}
	return out
}

// Conversation mengembalikan percakapan request. Bila Messages kosong,
// Prompt diperlakukan sebagai satu pesan user (kompatibilitas mundur).
func (r Request) Conversation() []Message {
	if len(r.Messages) > 0 {
		return r.Messages
	}
	if r.Prompt == "" {
		return nil
	}
	return []Message{{Role: RoleUser, Content: r.Prompt}}
}

// Flatten merender percakapan menjadi teks datar — dipakai provider yang
// hanya memahami teks (mock) serta untuk log. Hasil tool dirender sebagai
// "hasil tool <nama>: <isi>".
func Flatten(msgs []Message) string {
	var b strings.Builder
	for i, m := range msgs {
		if i > 0 {
			b.WriteString("\n")
		}
		switch m.Role {
		case RoleTool:
			b.WriteString("hasil tool ")
			b.WriteString(m.Name)
			b.WriteString(": ")
			b.WriteString(m.Content)
		case RoleUser:
			b.WriteString(m.Content)
		default:
			if m.Content != "" {
				b.WriteString(m.Role)
				b.WriteString(": ")
				b.WriteString(m.Content)
			}
			for _, tc := range m.ToolCalls {
				b.WriteString("[memanggil tool ")
				b.WriteString(tc.Name)
				b.WriteString("]")
			}
		}
	}
	return b.String()
}

// redactMessages menyamarkan PII di semua isi pesan (untuk provider
// non-lokal). Slice baru dikembalikan; masukan tidak diubah.
//
// Raw tidak diubah: isinya keluaran provider API yang sama, yang dihasilkan
// dari masukan yang SUDAH diredaksi; mengubahnya merusak tanda tangan blok
// thinking Anthropic.
func redactMessages(msgs []Message) []Message {
	out := make([]Message, len(msgs))
	for i, m := range msgs {
		m.Content = Redact(m.Content)
		if len(m.ToolCalls) > 0 {
			tcs := make([]ToolCall, len(m.ToolCalls))
			for j, tc := range m.ToolCalls {
				tc.Arguments = Redact(tc.Arguments)
				tcs[j] = tc
			}
			m.ToolCalls = tcs
		}
		out[i] = m
	}
	return out
}

// EmptyParams adalah JSON schema untuk tool tanpa argumen.
func EmptyParams() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
