// Package observability menyediakan logging JSON dan metrik dasar (ADR-006).
package observability

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// maxLogBytes: berkas log yang lebih besar dari ini dipindah ke .1 saat start.
const maxLogBytes = 10 << 20

// NewLogger membuat logger JSON (slog) dengan level yang diminta.
// Level yang tidak dikenal jatuh ke info. Tujuan log: lihat LogOutput.
func NewLogger(level string) *slog.Logger {
	var l slog.Level
	switch strings.ToLower(level) {
	case "debug":
		l = slog.LevelDebug
	case "warn", "warning":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(LogOutput(), &slog.HandlerOptions{Level: l}))
}

// LogOutput mengembalikan tujuan log: berkas IDNBOT_LOG_FILE bila diatur;
// berkas idnbot.log bila IDNBot berjalan tanpa terminal (mis. biner
// Windows tanpa jendela yang dijalankan dari shortcut — stdout tidak ada);
// selain itu stdout.
func LogOutput() io.Writer {
	path := os.Getenv("IDNBOT_LOG_FILE")
	if path == "" && StdoutUsable() {
		return os.Stdout
	}
	if path == "" {
		path = "idnbot.log"
	}
	if fi, err := os.Stat(path); err == nil && fi.Size() > maxLogBytes {
		os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return io.Discard
	}
	return f
}

// StdoutUsable melaporkan apakah stdout tersambung ke sesuatu (terminal,
// pipe, atau berkas). Pada biner Windows tanpa jendela, handle stdout tidak
// valid sehingga Stat gagal.
func StdoutUsable() bool {
	if os.Stdout == nil {
		return false
	}
	_, err := os.Stdout.Stat()
	return err == nil
}
