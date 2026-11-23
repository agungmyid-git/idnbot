// Package observability menyediakan logging JSON dan metrik dasar (ADR-006).
package observability

import (
	"log/slog"
	"os"
	"strings"
)

// NewLogger membuat logger JSON (slog) dengan level yang diminta.
// Level yang tidak dikenal jatuh ke info.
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
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l}))
}
