package api

import (
	"context"
	"net/http"
	"time"

	"github.com/agungmyid-git/idnbot/internal/report"
	"github.com/agungmyid-git/idnbot/internal/scheduler"
)

func (s *Server) registerReportRoutes() {
	s.mux.HandleFunc("GET /api/v1/report/weekly", s.limit(s.auth(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"text": report.Build(s.store, scheduler.Now(), scheduler.Location)})
	})))
	s.mux.HandleFunc("POST /api/v1/report/weekly/send", s.limit(s.auth(func(w http.ResponseWriter, r *http.Request) {
		if s.hookNotify == nil {
			writeError(w, http.StatusConflict, "TELEGRAM_UNAVAILABLE", "Telegram belum terhubung", "")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		if err := s.hookNotify(ctx, report.Build(s.store, scheduler.Now(), scheduler.Location)); err != nil {
			writeError(w, http.StatusBadGateway, "SEND_FAILED", "gagal mengirim ke Telegram", "")
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"sent": true})
	})))
}
