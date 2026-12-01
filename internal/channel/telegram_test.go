package channel

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const testToken = "123456:RAHASIA-token-bot"

// fakeBotAPI meniru Bot API Telegram: getMe, getUpdates (antrean update
// sekali kirim), sendMessage dan sendChatAction (direkam).
type fakeBotAPI struct {
	mu      sync.Mutex
	updates []map[string]any
	sent    []map[string]any
	badTok  bool
	// rejectHTML meniru Telegram yang menolak format (entitas tidak valid).
	rejectHTML bool
}

func (f *fakeBotAPI) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/file/bot"+testToken+"/documents/laporan.pdf" {
			w.Write([]byte("%PDF-1.4 isi"))
			return
		}
		if r.URL.Path == "/file/bot"+testToken+"/voice/v.ogg" {
			w.Write([]byte("OggS-suara"))
			return
		}
		if r.URL.Path == "/file/bot"+testToken+"/photos/p.jpg" {
			w.Write([]byte{0xFF, 0xD8, 0xFF, 0xE0, 1, 2, 3})
			return
		}
		prefix := "/bot" + testToken + "/"
		if !strings.HasPrefix(r.URL.Path, prefix) || f.badTok {
			w.WriteHeader(401)
			w.Write([]byte(`{"ok":false,"description":"Unauthorized"}`))
			return
		}
		var body map[string]any
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &body)
		method := strings.TrimPrefix(r.URL.Path, prefix)
		f.mu.Lock()
		defer f.mu.Unlock()
		switch method {
		case "getFile":
			if body["file_id"] == "suara-1" {
				w.Write([]byte(`{"ok":true,"result":{"file_path":"voice/v.ogg"}}`))
				return
			}
			if body["file_id"] == "foto-besar" {
				w.Write([]byte(`{"ok":true,"result":{"file_path":"photos/p.jpg"}}`))
				return
			}
			w.Write([]byte(`{"ok":true,"result":{"file_path":"documents/laporan.pdf"}}`))
		case "getMe":
			w.Write([]byte(`{"ok":true,"result":{"id":1,"is_bot":true,"username":"idnbot_test_bot"}}`))
		case "getUpdates":
			res, _ := json.Marshal(f.updates)
			f.updates = nil
			w.Write([]byte(`{"ok":true,"result":` + string(res) + `}`))
		case "sendMessage", "sendChatAction":
			if f.rejectHTML && body["parse_mode"] != nil {
				w.WriteHeader(400)
				w.Write([]byte(`{"ok":false,"description":"Bad Request: can't parse entities: unexpected end tag"}`))
				return
			}
			body["_method"] = method
			f.sent = append(f.sent, body)
			w.Write([]byte(`{"ok":true,"result":{}}`))
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"ok":false,"description":"Not Found"}`))
		}
	}
}

func (f *fakeBotAPI) messages() []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []map[string]any
	for _, m := range f.sent {
		if m["_method"] == "sendMessage" {
			out = append(out, m)
		}
	}
	return out
}

func update(id int, fromID int64, chatType, text string, isBot bool) map[string]any {
	return map[string]any{
		"update_id": id,
		"message": map[string]any{
			"text": text,
			"from": map[string]any{"id": fromID, "is_bot": isBot},
			"chat": map[string]any{"id": fromID, "type": chatType},
		},
	}
}

func newTestTelegram(t *testing.T, api *fakeBotAPI, allow ...string) *Telegram {
	t.Helper()
	srv := httptest.NewServer(api.handler(t))
	t.Cleanup(srv.Close)
	tg, err := NewTelegram(testToken, allow, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	tg.baseURL = srv.URL
	tg.pollWait = 0
	return tg
}

func TestNewTelegramValidation(t *testing.T) {
	if _, err := NewTelegram(" ", nil, slog.Default()); err == nil {
		t.Fatal("token kosong harus ditolak")
	}
	if _, err := NewTelegram(testToken, []string{"@budi"}, slog.Default()); err == nil {
		t.Fatal("allowlist non-angka harus ditolak")
	}
	tg, err := NewTelegram(testToken, []string{" 111 ", "", "222"}, slog.Default())
	if err != nil || tg.SelfID() != "111" || !tg.Allowed("222") || tg.Allowed("333") {
		t.Fatalf("allowlist: %+v %v", tg, err)
	}
}

// Hanya chat pribadi dari user di allowlist yang diteruskan; /id dijawab
// untuk siapa saja; bot dan grup diabaikan.
func TestTelegramDispatch(t *testing.T) {
	api := &fakeBotAPI{updates: []map[string]any{
		update(1, 111, "private", "halo bot", false),
		update(2, 999, "private", "saya orang asing", false),
		update(3, 111, "group", "pesan di grup", false),
		update(4, 555, "private", "aku bot", true),
		update(5, 999, "private", "/id", false),
		update(6, 111, "private", "  ", false),
	}}
	tg := newTestTelegram(t, api, "111")
	var mu sync.Mutex
	var got []Message
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- tg.Start(ctx, func(ctx context.Context, m Message) {
			mu.Lock()
			got = append(got, m)
			mu.Unlock()
		})
	}()
	waitFor(t, func() bool { return len(api.messages()) == 1 })
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 1 || got[0].From != "111" || got[0].Text != "halo bot" || got[0].Channel != "telegram" {
		t.Fatalf("pesan diteruskan: %+v", got)
	}
	msgs := api.messages()
	if msgs[0]["chat_id"] != "999" || !strings.Contains(msgs[0]["text"].(string), "ID Telegram kamu: 999") ||
		!strings.Contains(msgs[0]["text"].(string), "belum terdaftar") {
		t.Fatalf("balasan /id: %+v", msgs[0])
	}
	if st := tg.Status(); st.Bot != "@idnbot_test_bot" || st.Status != "disconnected" {
		t.Fatalf("status: %+v", st)
	}
}

// Token tidak valid: Start gagal, error tidak memuat token.
func TestTelegramBadTokenNotLeaked(t *testing.T) {
	tg := newTestTelegram(t, &fakeBotAPI{badTok: true}, "111")
	err := tg.Start(context.Background(), func(context.Context, Message) {})
	if err == nil || strings.Contains(err.Error(), testToken) {
		t.Fatalf("err=%v", err)
	}
	if tg.Status().Status != "error" {
		t.Fatalf("status: %+v", tg.Status())
	}
	// Galat jaringan (URL memuat token) juga disamarkan.
	tg.baseURL = "http://127.0.0.1:1"
	err = tg.Send(context.Background(), "111", "x")
	if err == nil || strings.Contains(err.Error(), testToken) || !strings.Contains(err.Error(), "<token>") {
		t.Fatalf("token bocor di error jaringan: %v", err)
	}
}

func TestTelegramSendSplitsLongText(t *testing.T) {
	api := &fakeBotAPI{}
	tg := newTestTelegram(t, api, "111")
	long := strings.Repeat("baris panjang IDNBot\n", 400) // ~8400 byte
	if err := tg.Send(context.Background(), "111", long); err != nil {
		t.Fatal(err)
	}
	msgs := api.messages()
	if len(msgs) != 3 {
		t.Fatalf("seharusnya 3 bagian, dapat %d", len(msgs))
	}
	total := 0
	for _, m := range msgs {
		txt := m["text"].(string)
		if len(txt) > maxTelegramText {
			t.Fatalf("bagian terlalu panjang: %d", len(txt))
		}
		total += strings.Count(txt, "IDNBot")
	}
	if total != 400 {
		t.Fatalf("isi hilang saat dipecah: %d", total)
	}
}

func TestSplitTextUTF8(t *testing.T) {
	s := strings.Repeat("é", 3000) // 6000 byte, tanpa baris baru
	for _, p := range splitText(s, 4000) {
		if !strings.HasPrefix(p, "é") || len(p)%2 != 0 {
			t.Fatalf("karakter UTF-8 terpotong: %q…", p[:4])
		}
	}
}

// End-to-end: pesan Telegram → Router → agent loop → balasan ke chat yang
// sama, dengan sesi berawalan "tg:".
func TestTelegramRouterEndToEnd(t *testing.T) {
	router, st, _ := testRouter(t, nil)
	api := &fakeBotAPI{updates: []map[string]any{update(1, 111, "private", "halo", false)}}
	tg := newTestTelegram(t, api, "111")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go tg.Start(ctx, func(ctx context.Context, m Message) { router.Handle(ctx, tg, m) })
	waitFor(t, func() bool { return len(api.messages()) == 1 })
	msg := api.messages()[0]
	if msg["chat_id"] != "111" || !strings.Contains(msg["text"].(string), "halo") {
		t.Fatalf("balasan: %+v", msg)
	}
	msgs, err := st.Messages("tg:111")
	if err != nil || len(msgs) != 2 {
		t.Fatalf("riwayat sesi tg:111: %+v %v", msgs, err)
	}
	time.Sleep(10 * time.Millisecond)
}

// Klien Telegram memakai HTTP/1.1 walau server menawarkan HTTP/2 (di
// sebagian jaringan kantor POST lewat HTTP/2 ke api.telegram.org tertahan).
func TestTelegramUsesHTTP1(t *testing.T) {
	var proto string
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proto = r.Proto
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true,"result":{"username":"uji_bot"}}`))
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()
	// Pastikan server memang mendukung h2 (klien bawaan httptest memakai h2).
	if resp, err := srv.Client().Get(srv.URL); err != nil || resp.Proto != "HTTP/2.0" {
		t.Fatalf("server uji harus h2: %v %v", resp, err)
	}
	tr := HTTP1Transport()
	if tr.ForceAttemptHTTP2 || tr.TLSNextProto == nil {
		t.Fatal("HTTP/2 harus dimatikan")
	}
	if tr.TLSClientConfig == nil {
		tr.TLSClientConfig = &tls.Config{}
	}
	tr.TLSClientConfig.RootCAs = srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	tg, _ := NewTelegram(testToken, nil, slog.Default())
	tg.SetAPIBase(srv.URL)
	tg.client.Transport = tr
	if bot, err := tg.Verify(context.Background()); err != nil || bot != "@uji_bot" {
		t.Fatalf("verify: %q %v", bot, err)
	}
	if proto != "HTTP/1.1" {
		t.Fatalf("klien Telegram memakai %s, seharusnya HTTP/1.1", proto)
	}
}

func TestTelegramSendFormatted(t *testing.T) {
	api := &fakeBotAPI{}
	tg := newTestTelegram(t, api, "111")
	if err := tg.Send(context.Background(), "111", "**Penting**: cek *jadwal*"); err != nil {
		t.Fatal(err)
	}
	m := api.messages()[0]
	if m["parse_mode"] != "HTML" || m["text"] != "<b>Penting</b>: cek <i>jadwal</i>" {
		t.Fatalf("format: %+v", m)
	}
	// Format ditolak → dikirim ulang sebagai teks polos (tanpa tanda **).
	api2 := &fakeBotAPI{rejectHTML: true}
	tg2 := newTestTelegram(t, api2, "111")
	if err := tg2.Send(context.Background(), "111", "**Penting**: cek"); err != nil {
		t.Fatal(err)
	}
	if m := api2.messages(); len(m) != 1 || m[0]["text"] != "Penting: cek" || m[0]["parse_mode"] != nil {
		t.Fatalf("cadangan polos: %+v", m)
	}
}

func TestTelegramReceivesDocument(t *testing.T) {
	doc := update(1, 111, "private", "", false)
	m := doc["message"].(map[string]any)
	m["caption"] = "ringkas ya"
	m["document"] = map[string]any{"file_id": "abc", "file_name": "laporan.pdf", "mime_type": "application/pdf", "file_size": 12}
	api := &fakeBotAPI{updates: []map[string]any{doc}}
	tg := newTestTelegram(t, api, "111")
	var saved []byte
	tg.OnFile = func(name string, data []byte) (string, error) { saved = data; return "file:f_0123456789abcdef", nil }
	var mu sync.Mutex
	var got []Message
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- tg.Start(ctx, func(ctx context.Context, m Message) { mu.Lock(); got = append(got, m); mu.Unlock() })
	}()
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(got) == 1 })
	cancel()
	<-done
	if string(saved) != "%PDF-1.4 isi" || !strings.HasPrefix(got[0].Text, "ringkas ya") || !strings.Contains(got[0].Text, "file:f_0123456789abcdef") {
		t.Fatalf("berkas: %q / %+v", saved, got)
	}
}

func TestTelegramReceivesPhoto(t *testing.T) {
	up := update(1, 111, "private", "", false)
	m := up["message"].(map[string]any)
	m["photo"] = []map[string]any{{"file_id": "foto-kecil", "file_size": 10, "width": 90}, {"file_id": "foto-besar", "file_size": 7, "width": 1280}}
	api := &fakeBotAPI{updates: []map[string]any{up}}
	tg := newTestTelegram(t, api, "111")
	var saved []byte
	tg.OnFile = func(name string, data []byte) (string, error) { saved = data; return "file:f_00000000000000aa", nil }
	var mu sync.Mutex
	var got []Message
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- tg.Start(ctx, func(ctx context.Context, m Message) { mu.Lock(); got = append(got, m); mu.Unlock() })
	}()
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(got) == 1 })
	cancel()
	<-done
	if len(saved) != 7 || !strings.Contains(got[0].Text, "Tolong jelaskan gambar ini.") || !strings.Contains(got[0].Text, "[Gambar dari pemilik: foto.jpg — file:f_00000000000000aa]") {
		t.Fatalf("foto: %d bita / %+v", len(saved), got)
	}
}

func TestTelegramVoice(t *testing.T) {
	up := update(1, 111, "private", "", false)
	up["message"].(map[string]any)["voice"] = map[string]any{"file_id": "suara-1", "duration": 4, "file_size": 10}
	api := &fakeBotAPI{updates: []map[string]any{up}}
	tg := newTestTelegram(t, api, "111")
	var heardAudio string
	tg.OnVoice = func(ctx context.Context, audio []byte, name string) (string, error) {
		heardAudio = string(audio)
		return "ingatkan saya rapat jam tiga", nil
	}
	var mu sync.Mutex
	var got []Message
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- tg.Start(ctx, func(ctx context.Context, m Message) { mu.Lock(); got = append(got, m); mu.Unlock() })
	}()
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(got) == 1 })
	cancel()
	<-done
	if heardAudio != "OggS-suara" || got[0].Text != "ingatkan saya rapat jam tiga" {
		t.Fatalf("suara: %q / %+v", heardAudio, got)
	}
	echoed := false
	for _, m := range api.messages() {
		if s, _ := m["text"].(string); strings.Contains(s, "🎤") && strings.Contains(s, "rapat jam tiga") {
			echoed = true
		}
	}
	if !echoed {
		t.Fatalf("transkrip tidak dikirim balik: %+v", api.messages())
	}
}

func TestTelegramForwardedVoiceIsContent(t *testing.T) {
	up := update(1, 111, "private", "", false)
	m := up["message"].(map[string]any)
	m["voice"] = map[string]any{"file_id": "suara-1", "duration": 4, "file_size": 10}
	m["forward_origin"] = map[string]any{"type": "user", "date": 1}
	api := &fakeBotAPI{updates: []map[string]any{up}}
	tg := newTestTelegram(t, api, "111")
	tg.OnVoice = func(ctx context.Context, audio []byte, name string) (string, error) {
		return "tolong kirim laporan bulanan sebelum jumat", nil
	}
	var mu sync.Mutex
	var got []Message
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- tg.Start(ctx, func(ctx context.Context, m Message) { mu.Lock(); got = append(got, m); mu.Unlock() })
	}()
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(got) == 1 })
	cancel()
	<-done
	if !got[0].NoTask || !strings.Contains(got[0].Text, "laporan bulanan") {
		t.Fatalf("pesan suara diteruskan harus jadi isi, bukan perintah: %+v", got[0])
	}
	asked := false
	for _, m := range api.messages() {
		if s, _ := m["text"].(string); strings.Contains(s, "Mau diapakan") {
			asked = true
		}
	}
	if !asked {
		t.Fatalf("bot harus menanyakan perintah: %+v", api.messages())
	}
}
