package channel

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"

	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/binary/proto"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"

	_ "modernc.org/sqlite"
)

// WhatsApp adalah adaptor kanal WhatsApp memakai whatsmeow (klien langsung,
// tanpa pihak ketiga). Pairing lewat kode QR yang ditampilkan di dashboard.
// Koneksi outbound ke server WhatsApp — tidak butuh IP publik/inbound
// webhook (D-G2-02 polling-first).
type WhatsApp struct {
	client *whatsmeow.Client
	log    *slog.Logger

	mu     sync.Mutex
	status string // "disconnected", "pairing", "connected"
	qrCode string

	handler func(ctx context.Context, msg Message)
}

// NewWhatsApp membuat adaptor WhatsApp. dbPath adalah path database sesi
// whatsmeow (menyimpan kredensial perangkat tertaut).
func NewWhatsApp(dbPath string, log *slog.Logger) (*WhatsApp, error) {
	ctx := context.Background()
	container, err := sqlstore.New(ctx, "sqlite", "file:"+dbPath+"?_pragma=foreign_keys(1)", waLog.Noop)
	if err != nil {
		return nil, fmt.Errorf("buka store WhatsApp: %w", err)
	}
	// DEF-006: berkas sesi menyimpan kredensial perangkat tertaut — kunci
	// aksesnya ke pemilik saja (0600). Best-effort: kegagalan hanya dicatat,
	// direktori 750 tetap menjadi lapisan perlindungan.
	restrictSessionFiles(dbPath, log)
	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		return nil, fmt.Errorf("baca perangkat WhatsApp: %w", err)
	}
	wa := &WhatsApp{log: log, status: "disconnected"}
	wa.client = whatsmeow.NewClient(device, waLog.Noop)
	wa.client.AddEventHandler(wa.handleEvent)
	return wa, nil
}

// restrictSessionFiles mengunci izin berkas database sesi WhatsApp (0600).
// Berkas -wal/-shm hanya dikunci bila sudah ada saat dipanggil.
func restrictSessionFiles(dbPath string, log *slog.Logger) {
	for _, p := range []string{dbPath, dbPath + "-wal", dbPath + "-shm"} {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if err := os.Chmod(p, 0600); err != nil {
			log.Warn("gagal mengunci izin berkas sesi WhatsApp", "path", p, "error", err)
		}
	}
}

// Name mengembalikan nama kanal.
func (w *WhatsApp) Name() string { return "whatsapp" }

// Status mengembalikan status koneksi: disconnected, pairing, connected.
func (w *WhatsApp) Status() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.status
}

// Phone mengembalikan nomor akun WhatsApp yang terhubung ("" bila belum pairing).
func (w *WhatsApp) Phone() string { return w.SelfID() }

// QRCode mengembalikan kode QR pairing terbaru ("" bila tidak dalam pairing).
func (w *WhatsApp) QRCode() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.qrCode
}

// SelfID mengembalikan nomor akun bot sendiri.
func (w *WhatsApp) SelfID() string {
	if w.client.Store.ID == nil {
		return ""
	}
	return w.client.Store.ID.User
}

// Start menghubungkan klien. Bila belum pernah pairing, kode QR tersedia
// lewat QRCode() sampai pemindaian berhasil.
func (w *WhatsApp) Start(ctx context.Context, handler func(ctx context.Context, msg Message)) error {
	w.handler = handler
	if w.client.Store.ID == nil {
		qrChan, err := w.client.GetQRChannel(ctx)
		if err != nil {
			return fmt.Errorf("kanal QR: %w", err)
		}
		w.setStatus("pairing")
		go func() {
			for evt := range qrChan {
				switch evt.Event {
				case "code":
					w.setQR(evt.Code)
				case "success":
					w.setQR("")
					w.setStatus("connected")
					w.log.Info("WhatsApp terhubung", "phone", w.SelfID())
				case "timeout", "error":
					w.setStatus("disconnected")
				}
			}
		}()
	}
	if err := w.client.Connect(); err != nil {
		w.setStatus("disconnected")
		return fmt.Errorf("hubung WhatsApp: %w", err)
	}
	if w.client.Store.ID != nil {
		w.setStatus("connected")
		w.log.Info("WhatsApp terhubung", "phone", w.SelfID())
	}
	return nil
}

// Send mengirim pesan teks ke nomor tujuan (tanpa +, mis. "62812...").
func (w *WhatsApp) Send(ctx context.Context, to, text string) error {
	to = strings.TrimPrefix(strings.TrimSpace(to), "+")
	jid := types.NewJID(to, types.DefaultUserServer)
	_, err := w.client.SendMessage(ctx, jid, &waProto.Message{
		Conversation: proto.String(text),
	})
	return err
}

// Stop memutuskan klien.
func (w *WhatsApp) Stop() {
	w.client.Disconnect()
	w.setStatus("disconnected")
}

func (w *WhatsApp) setStatus(s string) {
	w.mu.Lock()
	w.status = s
	w.mu.Unlock()
}

func (w *WhatsApp) setQR(code string) {
	w.mu.Lock()
	w.qrCode = code
	w.mu.Unlock()
}

func (w *WhatsApp) handleEvent(evt any) {
	switch v := evt.(type) {
	case *events.Message:
		if w.handler == nil {
			return
		}
		if v.Info.IsGroup {
			return // v0.1: hanya chat 1:1
		}
		text := v.Message.GetConversation()
		if text == "" {
			text = v.Message.GetExtendedTextMessage().GetText()
		}
		if text == "" {
			return
		}
		w.handler(context.Background(), Message{
			Channel: "whatsapp",
			From:    v.Info.Sender.User,
			Text:    text,
			IsSelf:  v.Info.IsFromMe,
		})
	case *events.Connected:
		w.setStatus("connected")
	case *events.Disconnected:
		w.setStatus("disconnected")
	}
}
