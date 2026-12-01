package channel

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agungmyid-git/idnbot/internal/files"
	"github.com/agungmyid-git/idnbot/internal/memx"
)

// Telegram adalah adaptor kanal Telegram (FR-025) memakai Bot API resmi
// lewat long polling (getUpdates): koneksi outbound saja, tanpa IP publik
// atau webhook inbound (D-G2-02 polling-first), tanpa dependensi tambahan.
//
// Keamanan:
//   - Hanya chat pribadi yang diproses; grup/kanal diabaikan.
//   - Hanya user ID di allowlist yang diteruskan ke Router. Pengirim lain
//     hanya mendapat balasan /start atau /id (ID Telegram mereka sendiri,
//     untuk membantu pemilik mengisi allowlist) — tidak ada task dibuat.
//   - Token bot tidak pernah muncul di log/error (URL Bot API memuat token).
type Telegram struct {
	token   string
	baseURL string
	client  *http.Client
	allow   map[string]bool
	owner   string
	log     *slog.Logger

	// OnStranger (opsional) dipanggil untuk pesan pribadi dari pengirim di
	// luar allowlist (termasuk /start) — dipakai halaman Setup untuk
	// mendeteksi pemilik. Pesan tidak diteruskan ke agen.
	OnStranger func(id, name, text string)

	// OnVoice mengubah pesan suara menjadi teks (nil = belum didukung).
	OnVoice func(ctx context.Context, audio []byte, filename string) (string, error)
	// OnFile (opsional) menyimpan berkas yang dikirim pemilik (mis. PDF) dan
	// mengembalikan rujukan "file:f_…" untuk dibaca agen lewat file_read.
	OnFile func(name string, data []byte) (ref string, err error)

	mu       sync.Mutex
	status   string // "disconnected", "connected", "error"
	botName  string
	lastErr  string
	offset   int64
	pollWait time.Duration
}

// TelegramStatus adalah ringkasan status kanal untuk dashboard/API.
type TelegramStatus struct {
	Status  string `json:"status"`
	Bot     string `json:"bot,omitempty"`
	Owner   string `json:"owner,omitempty"`
	LastErr string `json:"last_error,omitempty"`
}

// NewTelegram membuat adaptor Telegram. allow adalah user ID Telegram yang
// boleh mengobrol; ID pertama adalah pemilik (tujuan laporan terjadwal,
// alert biaya, dan laporan evaluasi).
func NewTelegram(token string, allow []string, log *slog.Logger) (*Telegram, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("token bot Telegram kosong (IDNBOT_TELEGRAM_TOKEN)")
	}
	t := &Telegram{
		token:    token,
		baseURL:  "https://api.telegram.org",
		client:   &http.Client{Timeout: 60 * time.Second, Transport: HTTP1Transport()},
		allow:    map[string]bool{},
		log:      log,
		status:   "disconnected",
		pollWait: 30 * time.Second,
	}
	for _, id := range allow {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, err := strconv.ParseInt(id, 10, 64); err != nil {
			return nil, fmt.Errorf("IDNBOT_TELEGRAM_ALLOW: %q bukan user ID Telegram (angka)", id)
		}
		if t.owner == "" {
			t.owner = id
		}
		t.allow[id] = true
	}
	return t, nil
}

// Name mengembalikan nama kanal.
func (t *Telegram) Name() string { return "telegram" }

// SelfID mengembalikan chat pemilik (user ID pertama di allowlist) —
// tujuan laporan dan alert. Kosong bila allowlist kosong.
func (t *Telegram) SelfID() string { return t.owner }

// Allowed melaporkan apakah user ID boleh mengobrol.
func (t *Telegram) Allowed(id string) bool { return t.allow[id] }

// Status mengembalikan status kanal.
func (t *Telegram) Status() TelegramStatus {
	t.mu.Lock()
	defer t.mu.Unlock()
	return TelegramStatus{Status: t.status, Bot: t.botName, Owner: t.owner, LastErr: t.lastErr}
}

func (t *Telegram) setStatus(status, lastErr string) {
	t.mu.Lock()
	t.status, t.lastErr = status, lastErr
	t.mu.Unlock()
}

// redact membuang token bot dari teks (pesan error net/http memuat URL).
func (t *Telegram) redact(s string) string {
	return strings.ReplaceAll(s, t.token, "<token>")
}

type tgResponse struct {
	OK          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	Description string          `json:"description"`
	Parameters  struct {
		RetryAfter int `json:"retry_after"`
	} `json:"parameters"`
}

// call memanggil satu metode Bot API.
func (t *Telegram) call(ctx context.Context, method string, payload any, out any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.baseURL+"/bot"+t.token+"/"+method, bytes.NewReader(data))
	if err != nil {
		return errors.New(t.redact(err.Error()))
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := t.client.Do(req)
	if err != nil {
		return errors.New(t.redact(err.Error()))
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return errors.New(t.redact(err.Error()))
	}
	var r tgResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return fmt.Errorf("telegram %s: HTTP %d, respons tidak valid", method, resp.StatusCode)
	}
	if !r.OK {
		if r.Parameters.RetryAfter > 0 {
			return &retryAfterError{after: time.Duration(r.Parameters.RetryAfter) * time.Second, desc: r.Description}
		}
		return &APIError{Method: method, Description: t.redact(r.Description)}
	}
	if out != nil {
		return json.Unmarshal(r.Result, out)
	}
	return nil
}

// APIError adalah penolakan dari server Telegram (mis. token salah →
// "Unauthorized"). Galat lain dari call adalah gangguan jaringan (tidak
// sampai ke Telegram).
type APIError struct {
	Method      string
	Description string
}

func (e *APIError) Error() string { return "telegram " + e.Method + ": " + e.Description }

type retryAfterError struct {
	after time.Duration
	desc  string
}

func (e *retryAfterError) Error() string {
	return fmt.Sprintf("telegram: dibatasi, coba lagi setelah %s (%s)", e.after, e.desc)
}

type tgUpdate struct {
	UpdateID int64      `json:"update_id"`
	Message  *tgMessage `json:"message"`
}

type tgMessage struct {
	Text    string `json:"text"`
	Caption string `json:"caption"`
	// Penanda pesan yang diteruskan dari chat lain (Bot API 7+ dan lama).
	ForwardOrigin json.RawMessage `json:"forward_origin"`
	ForwardDate   int64           `json:"forward_date"`
	Voice         *struct {
		FileID   string `json:"file_id"`
		Duration int    `json:"duration"`
		FileSize int64  `json:"file_size"`
	} `json:"voice"`
	Audio *struct {
		FileID   string `json:"file_id"`
		Duration int    `json:"duration"`
		FileName string `json:"file_name"`
		FileSize int64  `json:"file_size"`
	} `json:"audio"`
	Photo []struct {
		FileID   string `json:"file_id"`
		FileSize int64  `json:"file_size"`
		Width    int    `json:"width"`
	} `json:"photo"`
	Document *struct {
		FileID   string `json:"file_id"`
		FileName string `json:"file_name"`
		MimeType string `json:"mime_type"`
		FileSize int64  `json:"file_size"`
	} `json:"document"`
	From *struct {
		ID        int64  `json:"id"`
		IsBot     bool   `json:"is_bot"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Username  string `json:"username"`
	} `json:"from"`
	Chat struct {
		ID   int64  `json:"id"`
		Type string `json:"type"`
	} `json:"chat"`
}

// receiveFile mengunduh berkas kiriman pemilik dari server Telegram (maks
// 20 MB, batas bot API) lalu menyimpannya lewat OnFile.
func (t *Telegram) receiveFile(ctx context.Context, fileID, name string, size int64) (string, error) {
	ref, _, err := t.receive(ctx, fileID, name, size)
	return ref, err
}

// receive mengunduh berkas, menyimpannya lewat OnFile, dan melaporkan
// apakah isinya gambar.
func (t *Telegram) receive(ctx context.Context, fileID, name string, size int64) (string, bool, error) {
	data, err := t.download(ctx, fileID, size)
	if err != nil {
		return "", false, err
	}
	ref, err := t.OnFile(name, data)
	defer memx.Soon() // isi berkas sudah tersimpan di disk
	return ref, files.ImageMIME(data[:min(len(data), 16)]) != "", err
}

// download mengunduh isi berkas dari server Telegram (maks 20 MB).
func (t *Telegram) download(ctx context.Context, fileID string, size int64) ([]byte, error) {
	const maxFile = 20 << 20
	if size > maxFile {
		return nil, errors.New("berkas lebih dari 20 MB (batas bot Telegram)")
	}
	var f struct {
		FilePath string `json:"file_path"`
	}
	if err := t.call(ctx, "getFile", map[string]any{"file_id": fileID}, &f); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.baseURL+"/file/bot"+t.token+"/"+f.FilePath, nil)
	if err != nil {
		return nil, errors.New(t.redact(err.Error()))
	}
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, errors.New(t.redact(err.Error()))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unduh berkas: HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxFile+1))
	if err != nil {
		return nil, errors.New(t.redact(err.Error()))
	}
	return data, nil
}

// HTTP1Transport mengembalikan salinan transport bawaan (ikut pengaturan
// IPv4/proxy) dengan HTTP/2 dimatikan. Bot API Telegram tidak butuh HTTP/2,
// dan di sebagian jaringan kantor/sekolah permintaan POST lewat HTTP/2 ke
// api.telegram.org tertahan tanpa balasan (terukur: TLS selesai dengan
// proto=h2, permintaan terkirim, lalu timeout), sementara HTTP/1.1 lancar.
func HTTP1Transport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ForceAttemptHTTP2 = false
	t.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
	if t.TLSClientConfig != nil {
		t.TLSClientConfig.NextProtos = []string{"http/1.1"}
	}
	return t
}

// SetAPIBase mengganti base URL Bot API (untuk pengujian).
func (t *Telegram) SetAPIBase(url string) { t.baseURL = url }

// Verify memeriksa token lewat getMe dan mengembalikan username bot
// (tanpa memulai polling).
func (t *Telegram) Verify(ctx context.Context) (string, error) {
	var me struct {
		Username string `json:"username"`
	}
	if err := t.call(ctx, "getMe", map[string]any{}, &me); err != nil {
		return "", err
	}
	return "@" + me.Username, nil
}

// Start memverifikasi token (getMe) lalu menjalankan long polling sampai
// ctx dibatalkan. Error dikembalikan bila token tidak valid; gangguan
// jaringan saat polling di-retry dengan jeda.
func (t *Telegram) Start(ctx context.Context, handler func(ctx context.Context, msg Message)) error {
	var me struct {
		Username string `json:"username"`
	}
	if err := t.call(ctx, "getMe", map[string]any{}, &me); err != nil {
		t.setStatus("error", err.Error())
		return err
	}
	t.mu.Lock()
	t.botName = "@" + me.Username
	t.mu.Unlock()
	t.setStatus("connected", "")
	if len(t.allow) == 0 {
		t.log.Warn("IDNBOT_TELEGRAM_ALLOW kosong — semua pesan diabaikan; kirim /id ke bot untuk melihat user ID-mu")
	}
	t.log.Info("kanal Telegram terhubung", "bot", t.botName)
	backoff := time.Second
	for {
		if ctx.Err() != nil {
			t.setStatus("disconnected", "")
			return nil
		}
		var updates []tgUpdate
		err := t.call(ctx, "getUpdates", map[string]any{
			"offset":          t.offset,
			"timeout":         int(t.pollWait.Seconds()),
			"allowed_updates": []string{"message"},
		}, &updates)
		if err != nil {
			if ctx.Err() != nil {
				t.setStatus("disconnected", "")
				return nil
			}
			wait := backoff
			var ra *retryAfterError
			if errors.As(err, &ra) {
				wait = ra.after
			}
			t.setStatus("error", err.Error())
			t.log.Warn("polling Telegram gagal, coba lagi", "jeda", wait, "error", err)
			select {
			case <-ctx.Done():
				t.setStatus("disconnected", "")
				return nil
			case <-time.After(wait):
			}
			if backoff < time.Minute {
				backoff *= 2
			}
			continue
		}
		backoff = time.Second
		t.setStatus("connected", "")
		for _, u := range updates {
			t.offset = u.UpdateID + 1
			t.dispatch(ctx, u, handler)
		}
	}
}

// dispatch memfilter satu update lalu meneruskannya ke handler.
func (t *Telegram) dispatch(ctx context.Context, u tgUpdate, handler func(ctx context.Context, msg Message)) {
	m := u.Message
	if m == nil || m.From == nil || m.From.IsBot || m.Chat.Type != "private" {
		return
	}
	text := strings.TrimSpace(m.Text)
	if text == "" {
		text = strings.TrimSpace(m.Caption)
	}
	if text == "" && m.Document == nil && len(m.Photo) == 0 && m.Voice == nil && m.Audio == nil {
		return // stiker dll. belum didukung
	}
	from := strconv.FormatInt(m.From.ID, 10)
	if !t.allow[from] && t.OnStranger != nil {
		name := strings.TrimSpace(m.From.FirstName + " " + m.From.LastName)
		if m.From.Username != "" {
			name += " (@" + m.From.Username + ")"
		}
		t.OnStranger(from, strings.TrimSpace(name), text)
	}
	cmd := strings.ToLower(strings.SplitN(text, " ", 2)[0])
	cmd = strings.SplitN(cmd, "@", 2)[0] // "/id@namabot"
	switch cmd {
	case "/start", "/id":
		msg := "ID Telegram kamu: " + from
		if t.allow[from] {
			msg += "\nKamu terdaftar. Kirim pesan apa saja untuk mulai. Balas 'setuju', 'selalu', atau 'tolak' untuk approval."
		} else {
			msg += "\nKamu belum terdaftar. Pemilik bot perlu menambahkan ID ini ke IDNBOT_TELEGRAM_ALLOW."
		}
		if err := t.Send(ctx, from, msg); err != nil {
			t.log.Warn("gagal membalas perintah Telegram", "error", err)
		}
		return
	}
	if !t.allow[from] {
		t.log.Info("pesan Telegram diabaikan (pengirim tidak diizinkan)", "from", from)
		return
	}
	_ = t.call(ctx, "sendChatAction", map[string]any{"chat_id": m.Chat.ID, "action": "typing"}, nil)
	if m.Document != nil {
		if t.OnFile == nil {
			t.Send(ctx, from, "Berkas belum bisa diterima.")
			return
		}
		ref, isImg, err := t.receive(ctx, m.Document.FileID, m.Document.FileName, m.Document.FileSize)
		if err != nil {
			t.Send(ctx, from, "Berkas tidak bisa dibaca: "+err.Error())
			return
		}
		text = withAttachment(text, m.Document.FileName, ref, isImg)
	}
	if m.Voice != nil || m.Audio != nil {
		fileID, dur, size, name := "", 0, int64(0), "suara.ogg"
		if m.Voice != nil {
			fileID, dur, size = m.Voice.FileID, m.Voice.Duration, m.Voice.FileSize
		} else {
			fileID, dur, size = m.Audio.FileID, m.Audio.Duration, m.Audio.FileSize
			if m.Audio.FileName != "" {
				name = m.Audio.FileName
			}
		}
		if t.OnVoice == nil {
			t.Send(ctx, from, "🎤 Pesan suara belum bisa diubah ke teks — tambahkan penyedia Groq (ada kuota gratis) atau OpenAI di menu Model AI.")
			return
		}
		if dur > maxVoiceSeconds {
			t.Send(ctx, from, fmt.Sprintf("🎤 Pesan suara terlalu panjang (maks %d menit).", maxVoiceSeconds/60))
			return
		}
		audio, err := t.download(ctx, fileID, size)
		if err != nil {
			t.Send(ctx, from, "Pesan suara tidak bisa diunduh: "+err.Error())
			return
		}
		heard, err := t.OnVoice(ctx, audio, name)
		audio = nil
		memx.Soon() // berkas audio tidak dibutuhkan lagi
		if err != nil || strings.TrimSpace(heard) == "" {
			msg := "tidak ada suara yang dikenali"
			if err != nil {
				msg = err.Error()
			}
			t.Send(ctx, from, "🎤 Gagal mengubah suara ke teks: "+msg)
			return
		}
		forwarded := len(m.ForwardOrigin) > 0 || m.ForwardDate != 0
		switch voiceMode(forwarded, m.Audio != nil, dur, text) {
		case voiceContent:
			// Isi rekaman (diteruskan, berkas audio, atau panjang): jangan
			// dianggap perintah — tampilkan transkrip lalu tunggu perintah.
			t.Send(ctx, from, "🎤 Transkrip:\n\n"+heard)
			t.Send(ctx, from, "Mau diapakan? Balas mis. \"ringkas\", \"buat poin-poin\", \"apa tindak lanjutnya?\", atau \"terjemahkan ke Inggris\".")
			handler(ctx, Message{Channel: "telegram", From: from, IsSelf: true, NoTask: true,
				Text: "[Transkrip pesan suara — isi rekaman, belum ada perintah]\n" + heard})
			return
		case voiceWithCaption:
			// Keterangan (caption) = perintah, transkrip = bahannya.
			t.Send(ctx, from, "🎤 \u201c"+heard+"\u201d")
			text = text + "\n\n[Transkrip pesan suara]\n" + heard
		default:
			t.Send(ctx, from, "🎤 \u201c"+heard+"\u201d")
			text = heard
		}
	}
	if len(m.Photo) > 0 && m.Document == nil {
		if t.OnFile == nil {
			t.Send(ctx, from, "Foto belum bisa diterima.")
			return
		}
		// Telegram mengirim beberapa ukuran; pakai yang terbesar (±1280 px).
		p := m.Photo[len(m.Photo)-1]
		ref, _, err := t.receive(ctx, p.FileID, "foto.jpg", p.FileSize)
		if err != nil {
			t.Send(ctx, from, "Foto tidak bisa dibaca: "+err.Error())
			return
		}
		text = withAttachment(text, "foto.jpg", ref, true)
	}
	// IsSelf: pengirim sudah lolos allowlist adaptor (Router memakai
	// allowlist-nya sendiri untuk kanal lain).
	handler(ctx, Message{Channel: "telegram", From: from, Text: text, IsSelf: true})
}

// maxTelegramText adalah batas aman panjang satu pesan (batas API 4096).
const maxTelegramText = 4000

// Send mengirim teks ke chat (user ID untuk chat pribadi). Markdown dari
// model diubah ke HTML Telegram (tebal, miring, kode, kutipan, tautan, …).
// Teks panjang dipecah dulu, baru diubah per bagian; bila Telegram menolak
// format (entitas tidak valid), bagian itu dikirim ulang sebagai teks polos.
func (t *Telegram) Send(ctx context.Context, to, text string) error {
	if strings.TrimSpace(text) == "" {
		text = "(balasan kosong)"
	}
	for _, part := range splitText(text, maxTelegramText-500) {
		formatted := TelegramHTML(part)
		payload := map[string]any{"chat_id": to, "text": formatted, "parse_mode": "HTML",
			"link_preview_options": map[string]any{"is_disabled": true}}
		if len(formatted) > maxTelegramText {
			payload = map[string]any{"chat_id": to, "text": PlainText(part)}
		}
		err := t.send(ctx, payload)
		var apiErr *APIError
		if err != nil && errors.As(err, &apiErr) && strings.Contains(strings.ToLower(apiErr.Description), "parse") {
			err = t.send(ctx, map[string]any{"chat_id": to, "text": PlainText(part)})
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// send memanggil sendMessage, menunggu sekali bila dibatasi (retry after).
func (t *Telegram) send(ctx context.Context, payload map[string]any) error {
	err := t.call(ctx, "sendMessage", payload, nil)
	var ra *retryAfterError
	if errors.As(err, &ra) && ra.after <= 30*time.Second {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(ra.after):
		}
		err = t.call(ctx, "sendMessage", payload, nil)
	}
	return err
}

// splitText memecah teks menjadi bagian ≤ n byte, sebisa mungkin di batas
// baris, tanpa memotong karakter UTF-8.
func splitText(s string, n int) []string {
	var parts []string
	for len(s) > n {
		cut := strings.LastIndex(s[:n], "\n")
		if cut < n/2 {
			cut = n
			for cut > 0 && !utf8Start(s[cut]) {
				cut--
			}
		}
		parts = append(parts, strings.TrimRight(s[:cut], "\n"))
		s = strings.TrimLeft(s[cut:], "\n")
	}
	if s != "" {
		parts = append(parts, s)
	}
	return parts
}

func utf8Start(b byte) bool { return b&0xC0 != 0x80 }

// maxVoiceSeconds membatasi panjang pesan suara (biaya & waktu tunggu).
const maxVoiceSeconds = 10 * 60

// commandVoiceSeconds: voice note sampai sepanjang ini dianggap perintah;
// lebih panjang dianggap rekaman (rapat, kuliah) yang ditranskrip saja.
const commandVoiceSeconds = 60

type voiceKind int

const (
	voiceCommand     voiceKind = iota // dijawab sebagai perintah
	voiceWithCaption                  // caption = perintah, transkrip = bahan
	voiceContent                      // transkrip saja, tunggu perintah
)

// voiceMode menentukan perlakuan pesan suara: voice note pendek yang
// direkam langsung = perintah; pesan suara yang diteruskan, berkas audio,
// atau rekaman panjang = isi yang ditranskrip saja; caption selalu menjadi
// perintah atas transkripnya.
func voiceMode(forwarded, audioFile bool, seconds int, caption string) voiceKind {
	switch {
	case strings.TrimSpace(caption) != "":
		return voiceWithCaption
	case forwarded || audioFile || seconds > commandVoiceSeconds:
		return voiceContent
	}
	return voiceCommand
}

// withAttachment menambahkan penanda lampiran ke pesan: gambar dilihat
// langsung oleh model (bila mendukung), dokumen dibaca dengan file_read.
func withAttachment(text, name, ref string, image bool) string {
	if image {
		if text == "" {
			text = "Tolong jelaskan gambar ini."
		}
		return text + "\n\n[Gambar dari pemilik: " + name + " — " + ref + "]"
	}
	if text == "" {
		text = "Tolong baca dan ringkas berkas ini."
	}
	return text + "\n\n[Berkas dari pemilik: " + name + " — " + ref + ". Baca isinya dengan file_read.]"
}
