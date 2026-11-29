package api

import (
	"context"
	_ "embed"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/agungmyid-git/idnbot/internal/backup"
	"github.com/agungmyid-git/idnbot/internal/i18n"
	"github.com/agungmyid-git/idnbot/internal/sysmon"
	"github.com/agungmyid-git/idnbot/internal/version"
)

//go:embed system.html
var systemHTML []byte

// systemState menyimpan monitor dan lokasi data untuk halaman Sistem.
type systemState struct {
	mon       *sysmon.Monitor
	usageDirs map[string][]string
	dataDir   string

	mu        sync.Mutex
	usage     []sysmon.DirUsage
	usageAt   time.Time
	usageBusy bool
}

// SetMonitor memasang monitor sistem. usageDirs: nama bagian → path berkas
// atau folder data IDNBot yang ukurannya ditampilkan.
func (s *Server) SetMonitor(m *sysmon.Monitor, dataDir string, usageDirs map[string][]string) {
	s.sys = &systemState{mon: m, usageDirs: usageDirs, dataDir: dataDir}
}

// usageCached menghitung ukuran folder data paling sering tiap 5 menit.
func (st *systemState) usageCached(force bool) ([]sysmon.DirUsage, time.Time) {
	st.mu.Lock()
	fresh := !st.usageAt.IsZero() && time.Since(st.usageAt) < 5*time.Minute && !force
	if fresh || st.usageBusy {
		u, at := st.usage, st.usageAt
		st.mu.Unlock()
		return u, at
	}
	st.usageBusy = true
	st.mu.Unlock()
	u := sysmon.Usage(st.usageDirs)
	st.mu.Lock()
	st.usage, st.usageAt, st.usageBusy = u, time.Now(), false
	st.mu.Unlock()
	return u, time.Now()
}

type healthCheck struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Status string `json:"status"` // ok | warn | bad | off
	Detail string `json:"detail"`
}

// handleSystem mengembalikan kondisi komputer, IDNBot, dan pemeriksaan kesehatan.
func (s *Server) handleSystem(w http.ResponseWriter, r *http.Request) {
	if s.sys == nil {
		writeError(w, http.StatusUnprocessableEntity, "NOT_CONFIGURED", "pemantauan sistem tidak aktif", "")
		return
	}
	snap := s.sys.mon.Last()
	usage, usageAt := s.sys.usageCached(r.URL.Query().Get("recount") == "1")
	var usageTotal int64
	for _, u := range usage {
		usageTotal += u.Bytes
	}
	host, _ := os.Hostname()
	dataDir, _ := filepath.Abs(s.sys.dataDir)
	writeJSON(w, http.StatusOK, map[string]any{
		"snapshot": snap,
		"alerts":   s.sys.mon.Alerts(),
		"idnbot": map[string]any{
			"version": version.String(), "commit": version.Commit(), "started_at": s.sys.mon.Started(),
			"os": runtime.GOOS, "arch": runtime.GOARCH, "go": runtime.Version(), "host": host, "data_dir": dataDir,
		},
		"usage": usage, "usage_total": usageTotal, "usage_at": usageAt,
		"health": localizeHealth(w, s.healthChecks(r.Context())),
	})
}

func localizeHealth(w http.ResponseWriter, hs []healthCheck) []healthCheck {
	for i := range hs {
		hs[i].Detail = i18n.Translate(w, hs[i].Detail)
	}
	return hs
}

// healthChecks memeriksa bagian-bagian penting IDNBot.
func (s *Server) healthChecks(ctx context.Context) []healthCheck {
	var out []healthCheck
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := s.store.DB.PingContext(ctx); err != nil {
		out = append(out, healthCheck{"db", "Database", "bad", err.Error()})
	} else {
		out = append(out, healthCheck{"db", "Database", "ok", "dapat dibaca & ditulis"})
	}
	if s.tg == nil {
		out = append(out, healthCheck{"telegram", "Telegram", "off", "belum diatur"})
	} else if st := s.tg.Status(); st.Status == "connected" {
		out = append(out, healthCheck{"telegram", "Telegram", "ok", "terhubung · " + st.Bot})
	} else {
		d := "tidak terhubung"
		if st.LastErr != "" {
			d = shortErr(st.LastErr)
		}
		out = append(out, healthCheck{"telegram", "Telegram", "bad", d})
	}
	if s.vault != nil {
		vs := s.vault.Status()
		if vs.Error != "" {
			out = append(out, healthCheck{"vault", "Vault Obsidian", "warn", vs.Error})
		} else {
			out = append(out, healthCheck{"vault", "Vault Obsidian", "ok", itoa(vs.Notes) + " catatan terindeks"})
		}
	}
	if len(s.mcp) > 0 {
		on, total := 0, 0
		for _, m := range s.mcp {
			if !m.Enabled {
				continue
			}
			total++
			if m.Connected {
				on++
			}
		}
		st := "ok"
		if on < total {
			st = "warn"
		}
		out = append(out, healthCheck{"mcp", "Server MCP", st, itoa(on) + " dari " + itoa(total) + " terhubung"})
	}
	if bp := s.backupPathsOrDefault(); bp.Backups != "" {
		list := backup.List(bp.Backups)
		switch {
		case len(list) == 0:
			out = append(out, healthCheck{"backup", "Cadangan", "warn", "belum ada cadangan"})
		case time.Since(list[0].CreatedAt) > 48*time.Hour:
			out = append(out, healthCheck{"backup", "Cadangan", "warn", "terakhir " + ago(list[0].CreatedAt)})
		default:
			out = append(out, healthCheck{"backup", "Cadangan", "ok", "terakhir " + ago(list[0].CreatedAt)})
		}
	}
	if s.updater != nil {
		us := s.updater.Status()
		switch {
		case us.Available:
			out = append(out, healthCheck{"update", "Pembaruan", "warn", "v" + us.Latest + " tersedia"})
		case us.Error != "":
			out = append(out, healthCheck{"update", "Pembaruan", "off", "belum bisa diperiksa"})
		case us.Latest != "":
			out = append(out, healthCheck{"update", "Pembaruan", "ok", "versi terbaru"})
		}
	}
	return out
}

// shortErr meringkas galat jaringan yang panjang (mis. `Post "https://…": x`)
// menjadi bagian yang berarti saja.
func shortErr(e string) string {
	if i := strings.LastIndex(e, "\": "); i >= 0 {
		e = e[i+3:]
	}
	if len(e) > 120 {
		e = e[:117] + "…"
	}
	return e
}

// ago menulis selang waktu singkat dalam bahasa Indonesia.
func ago(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Hour:
		return itoa(int(d.Minutes())) + " menit lalu"
	case d < 48*time.Hour:
		return itoa(int(d.Hours())) + " jam lalu"
	default:
		return itoa(int(d.Hours()/24)) + " hari lalu"
	}
}

// handleSystemHistory mengembalikan riwayat (?range=24h|7d|30d).
func (s *Server) handleSystemHistory(w http.ResponseWriter, r *http.Request) {
	if s.sys == nil || s.sys.mon.Store() == nil {
		writeError(w, http.StatusUnprocessableEntity, "NOT_CONFIGURED", "pemantauan sistem tidak aktif", "")
		return
	}
	span, bucket := 24*time.Hour, int64(300)
	switch r.URL.Query().Get("range") {
	case "7d":
		span, bucket = 7*24*time.Hour, 1800
	case "30d":
		span, bucket = 30*24*time.Hour, 7200
	}
	h, err := s.sys.mon.Store().SystemHistory(time.Now().Add(-span), bucket)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", err.Error(), "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"samples": h, "bucket_seconds": bucket, "span_seconds": int64(span.Seconds())})
}
