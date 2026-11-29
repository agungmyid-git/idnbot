// Package sysmon mengukur kondisi komputer tempat IDNBot berjalan (CPU, RAM,
// disk, suhu) tanpa pustaka tambahan: /proc dan /sys di Linux, API Windows
// di Windows. Nilai yang tidak tersedia di suatu sistem dilaporkan sebagai
// -1 / 0 dan disembunyikan oleh dashboard.
package sysmon

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"
)

// Snapshot adalah satu pengukuran.
type Snapshot struct {
	Time       time.Time `json:"time"`
	CPUPercent float64   `json:"cpu_percent"` // seluruh komputer, 0–100; -1 = tidak tersedia
	Cores      int       `json:"cores"`
	Load1      float64   `json:"load1"` // Linux; -1 = tidak tersedia
	MemTotal   uint64    `json:"mem_total"`
	MemUsed    uint64    `json:"mem_used"`
	SwapTotal  uint64    `json:"swap_total"`
	SwapUsed   uint64    `json:"swap_used"`
	DiskPath   string    `json:"disk_path"`
	DiskTotal  uint64    `json:"disk_total"`
	DiskFree   uint64    `json:"disk_free"`
	TempC      float64   `json:"temp_c"`   // suhu prosesor; -1 = tidak tersedia
	ProcRSS    uint64    `json:"proc_rss"` // memori yang dipakai IDNBot
	GoHeap     uint64    `json:"go_heap"`
	Goroutines int       `json:"goroutines"`
	Uptime     int64     `json:"uptime_seconds"` // lama komputer menyala; 0 = tidak tersedia
}

// MemPercent mengembalikan persentase RAM terpakai (0 bila tidak diketahui).
func (s Snapshot) MemPercent() float64 {
	if s.MemTotal == 0 {
		return 0
	}
	return float64(s.MemUsed) / float64(s.MemTotal) * 100
}

// DiskUsedPercent mengembalikan persentase disk terpakai.
func (s Snapshot) DiskUsedPercent() float64 {
	if s.DiskTotal == 0 {
		return 0
	}
	return float64(s.DiskTotal-s.DiskFree) / float64(s.DiskTotal) * 100
}

// Sampler mengambil pengukuran; CPU dihitung dari selisih dua pengukuran.
type Sampler struct {
	DiskPath string
	mu       sync.Mutex
	prevIdle uint64
	prevAll  uint64
}

// Sample mengambil pengukuran sekarang.
func (sm *Sampler) Sample() Snapshot {
	s := Snapshot{Time: time.Now(), Cores: runtime.NumCPU(), CPUPercent: -1, Load1: -1, TempC: -1, Goroutines: runtime.NumGoroutine()}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	s.GoHeap = ms.HeapInuse
	s.ProcRSS = ms.Sys // cadangan bila RSS asli tidak tersedia
	path := sm.DiskPath
	if path == "" {
		path = "."
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	s.DiskPath = path
	if idle, all, ok := cpuTimes(); ok {
		sm.mu.Lock()
		if sm.prevAll > 0 && all > sm.prevAll {
			busy := float64((all-sm.prevAll)-(idle-sm.prevIdle)) / float64(all-sm.prevAll) * 100
			if busy < 0 {
				busy = 0
			}
			s.CPUPercent = busy
		}
		sm.prevIdle, sm.prevAll = idle, all
		sm.mu.Unlock()
	}
	fillPlatform(&s, path)
	return s
}

// DirUsage adalah ukuran satu bagian data IDNBot.
type DirUsage struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
	Files int    `json:"files"`
}

// Usage menghitung ukuran berkas/folder data IDNBot (terbesar dulu).
// paths: nama tampilan → path. Path yang tidak ada dilewati.
func Usage(paths map[string][]string) []DirUsage {
	var out []DirUsage
	for name, ps := range paths {
		u := DirUsage{Name: name}
		for _, p := range ps {
			if p == "" {
				continue
			}
			if u.Path == "" {
				if abs, err := filepath.Abs(p); err == nil {
					u.Path = abs
				}
			}
			filepath.Walk(p, func(_ string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return nil
				}
				u.Bytes += info.Size()
				u.Files++
				return nil
			})
		}
		if u.Files > 0 {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Bytes > out[j].Bytes })
	return out
}
