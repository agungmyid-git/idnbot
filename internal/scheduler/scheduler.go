// Package scheduler menjalankan tugas terjadwal (FR-015): membaca tugas
// dari antrean persisten SQLite, mengeksekusinya lewat agent loop, dan
// mencatat hasil eksekusi (task run). Ekspresi cron 5 kolom (menit jam
// tanggal bulan hari) dengan *, angka, daftar, rentang, dan langkah.
package scheduler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// Scheduler menjalankan tugas terjadwal.
type Scheduler struct {
	store    *store.Store
	loop     *agent.Loop
	interval time.Duration
	log      *slog.Logger
	// Notify dipanggil setelah setiap task run dengan laporan hasil
	// (nil = tanpa laporan).
	Notify func(ctx context.Context, text string) error
}

// New membuat scheduler dengan interval pengecekan.
func New(st *store.Store, loop *agent.Loop, interval time.Duration, log *slog.Logger) *Scheduler {
	return &Scheduler{store: st, loop: loop, interval: interval, log: log}
}

// Start menjalankan loop pengecekan sampai konteks dibatalkan.
func (s *Scheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.RunOnce(ctx)
		}
	}
}

// RunOnce mengeksekusi semua tugas yang sudah waktunya jalan.
func (s *Scheduler) RunOnce(ctx context.Context) {
	now := Now()
	due, err := s.store.DueScheduledTasks(now)
	if err != nil {
		s.log.Error("gagal membaca tugas terjadwal", "error", err)
		return
	}
	for _, t := range due {
		s.runOne(ctx, t, now)
	}
}

func (s *Scheduler) runOne(ctx context.Context, t store.ScheduledTask, now time.Time) {
	taskID := "task_" + newID()
	runID := "run_" + newID()
	if err := s.store.CreateTask(taskID, "scheduler", t.Prompt, 1); err != nil {
		s.log.Error("gagal membuat task terjadwal", "task", t.ID, "error", err)
		return
	}
	if err := s.store.CreateTaskRun(runID, t.ID, taskID); err != nil {
		s.log.Error("gagal mencatat task run", "task", t.ID, "error", err)
		return
	}
	// Jadwalkan jalan berikutnya SEBELUM eksekusi agar kegagalan tidak
	// membuat tugas terjebak di antrean.
	if next, err := NextRun(t.CronExpr, now); err == nil {
		s.store.UpdateNextRun(t.ID, next)
	} else {
		s.log.Error("ekspresi cron tidak valid", "task", t.ID, "cron", t.CronExpr, "error", err)
	}
	_, err := s.loop.Run(ctx, taskID)
	status := "completed"
	if err != nil {
		status = "failed"
		s.log.Warn("tugas terjadwal gagal", "task", t.ID, "error", err)
	}
	if err := s.store.FinishTaskRun(runID, status); err != nil {
		s.log.Error("gagal menutup task run", "error", err)
	}
	// Laporan hasil (FR-015): kegagalan dilaporkan, bukan disembunyikan.
	if s.Notify != nil {
		task, _ := s.store.GetTask(taskID)
		if !shouldNotify(status, task.Result) {
			return
		}
		var text string
		if status == "completed" {
			text = "✅ [" + t.Name + "] selesai:\n" + truncate(task.Result, 1000)
		} else {
			text = "❌ [" + t.Name + "] gagal: " + task.Error
		}
		if err := s.Notify(ctx, text); err != nil {
			s.log.Error("gagal mengirim laporan tugas terjadwal", "error", err)
		}
	}
}

// SilentToken: bila hasil sebuah tugas yang SELESAI persis sama dengan kata
// kode ini, laporan ke pemilik tidak dikirim (run tetap tercatat). Dipakai
// tugas rutin yang hanya perlu melapor saat ada perubahan. Kegagalan tetap
// selalu dilaporkan.
const SilentToken = "[SENYAP]"

func shouldNotify(status, result string) bool {
	return !(status == "completed" && strings.TrimSpace(result) == SilentToken)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// NextRun menghitung waktu jalan berikutnya setelah `from` untuk ekspresi
// cron 5 kolom. Mendukung *, angka, daftar (1,2), rentang (1-5), langkah (*/15).
func NextRun(expr string, from time.Time) (time.Time, error) {
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return time.Time{}, fmt.Errorf("ekspresi cron harus 5 kolom: %q", expr)
	}
	minutes, err := parseField(fields[0], 0, 59)
	if err != nil {
		return time.Time{}, fmt.Errorf("kolom menit: %w", err)
	}
	hours, err := parseField(fields[1], 0, 23)
	if err != nil {
		return time.Time{}, fmt.Errorf("kolom jam: %w", err)
	}
	doms, err := parseField(fields[2], 1, 31)
	if err != nil {
		return time.Time{}, fmt.Errorf("kolom tanggal: %w", err)
	}
	months, err := parseField(fields[3], 1, 12)
	if err != nil {
		return time.Time{}, fmt.Errorf("kolom bulan: %w", err)
	}
	dows, err := parseField(fields[4], 0, 6)
	if err != nil {
		return time.Time{}, fmt.Errorf("kolom hari: %w", err)
	}
	// Cari menit berikutnya yang cocok (maks 366 hari ke depan).
	next := from.Truncate(time.Minute).Add(time.Minute)
	for i := 0; i < 366*24*60; i++ {
		if minutes[next.Minute()] && hours[next.Hour()] && doms[next.Day()] &&
			months[int(next.Month())] && dows[int(next.Weekday())] {
			return next, nil
		}
		next = next.Add(time.Minute)
	}
	return time.Time{}, fmt.Errorf("tidak ada jadwal dalam 366 hari: %q", expr)
}

func parseField(field string, min, max int) (map[int]bool, error) {
	out := map[int]bool{}
	for _, part := range strings.Split(field, ",") {
		step := 1
		if strings.Contains(part, "/") {
			parts := strings.SplitN(part, "/", 2)
			part = parts[0]
			n, err := strconv.Atoi(parts[1])
			if err != nil || n < 1 {
				return nil, fmt.Errorf("langkah tidak valid: %q", parts[1])
			}
			step = n
		}
		lo, hi := min, max
		if part != "*" && part != "" {
			if strings.Contains(part, "-") {
				bounds := strings.SplitN(part, "-", 2)
				a, err1 := strconv.Atoi(bounds[0])
				b, err2 := strconv.Atoi(bounds[1])
				if err1 != nil || err2 != nil || a < min || b > max || a > b {
					return nil, fmt.Errorf("rentang tidak valid: %q", part)
				}
				lo, hi = a, b
			} else {
				n, err := strconv.Atoi(part)
				if err != nil || n < min || n > max {
					return nil, fmt.Errorf("nilai tidak valid: %q", part)
				}
				lo, hi = n, n
			}
		}
		for v := lo; v <= hi; v += step {
			out[v] = true
		}
	}
	return out, nil
}

func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("20060102150405.000000")
	}
	return hex.EncodeToString(b)
}
