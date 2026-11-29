package sysmon

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/agungmyid-git/idnbot/internal/store"
)

// Batas peringatan. Peringatan dikirim bila kondisi bertahan selama Sustain,
// dan kabar "pulih" dikirim saat nilai kembali di bawah Recover.
type Rule struct {
	Key      string
	Label    string
	Limit    float64
	Recover  float64
	Sustain  time.Duration
	Value    func(Snapshot) (float64, bool)
	Format   func(Snapshot) string
	since    time.Time
	alerting bool
}

// DefaultRules adalah batas bawaan yang aman untuk laptop, STB, dan VPS.
func DefaultRules() []*Rule {
	return []*Rule{
		{Key: "disk", Label: "Disk hampir penuh", Limit: 90, Recover: 88, Sustain: 0,
			Value: func(s Snapshot) (float64, bool) { return s.DiskUsedPercent(), s.DiskTotal > 0 },
			Format: func(s Snapshot) string {
				return fmt.Sprintf("tersisa %s dari %s (%.0f%% terpakai)", HumanBytes(s.DiskFree), HumanBytes(s.DiskTotal), s.DiskUsedPercent())
			}},
		{Key: "mem", Label: "RAM hampir habis", Limit: 92, Recover: 85, Sustain: 10 * time.Minute,
			Value: func(s Snapshot) (float64, bool) { return s.MemPercent(), s.MemTotal > 0 },
			Format: func(s Snapshot) string {
				return fmt.Sprintf("%s dari %s terpakai (%.0f%%); IDNBot memakai %s", HumanBytes(s.MemUsed), HumanBytes(s.MemTotal), s.MemPercent(), HumanBytes(s.ProcRSS))
			}},
		{Key: "cpu", Label: "CPU sibuk terus", Limit: 90, Recover: 75, Sustain: 15 * time.Minute,
			Value:  func(s Snapshot) (float64, bool) { return s.CPUPercent, s.CPUPercent >= 0 },
			Format: func(s Snapshot) string { return fmt.Sprintf("CPU %.0f%% selama lebih dari 15 menit", s.CPUPercent) }},
		{Key: "temp", Label: "Suhu prosesor tinggi", Limit: 80, Recover: 72, Sustain: 5 * time.Minute,
			Value: func(s Snapshot) (float64, bool) { return s.TempC, s.TempC > 0 },
			Format: func(s Snapshot) string {
				return fmt.Sprintf("%.0f°C — periksa ventilasi/pendingin perangkat", s.TempC)
			}},
	}
}

// Monitor mengukur tiap Interval, menyimpan ringkasan tiap SaveEvery ke
// database (riwayat Keep), dan mengirim peringatan lewat Notify.
type Monitor struct {
	Sampler   *Sampler
	Rules     []*Rule
	Interval  time.Duration
	SaveEvery time.Duration
	Keep      time.Duration

	mu      sync.Mutex
	store   *store.Store
	notify  func(ctx context.Context, text string) error
	last    Snapshot
	alerts  map[string]string // kunci aturan → pesan peringatan aktif
	bucket  []Snapshot
	started time.Time
}

// NewMonitor membuat monitor dengan pengaturan bawaan.
func NewMonitor(diskPath string, st *store.Store) *Monitor {
	return &Monitor{
		Sampler: &Sampler{DiskPath: diskPath}, store: st, Rules: DefaultRules(),
		Interval: time.Minute, SaveEvery: 5 * time.Minute, Keep: 30 * 24 * time.Hour,
		alerts: map[string]string{}, started: time.Now(),
	}
}

// Last mengembalikan pengukuran terakhir (mengukur sekarang bila belum ada).
func (m *Monitor) Last() Snapshot {
	m.mu.Lock()
	s := m.last
	m.mu.Unlock()
	if s.Time.IsZero() || time.Since(s.Time) > 2*m.Interval {
		s = m.Sampler.Sample()
	}
	return s
}

// Alerts mengembalikan peringatan yang sedang aktif.
func (m *Monitor) Alerts() map[string]string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[string]string{}
	for k, v := range m.alerts {
		out[k] = v
	}
	return out
}

// Attach memasang database & kanal kabar (dipanggil tiap IDNBot dimuat
// ulang; nil melepas). Monitor sendiri tetap berjalan sepanjang proses.
func (m *Monitor) Attach(st *store.Store, notify func(ctx context.Context, text string) error) {
	m.mu.Lock()
	m.store, m.notify = st, notify
	m.mu.Unlock()
}

// Store mengembalikan database yang sedang terpasang.
func (m *Monitor) Store() *store.Store {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.store
}

// Started mengembalikan waktu IDNBot mulai dipantau (= mulai berjalan).
func (m *Monitor) Started() time.Time { return m.started }

// Run berjalan sampai ctx selesai.
func (m *Monitor) Run(ctx context.Context) {
	m.Sampler.Sample() // pengukuran awal untuk selisih CPU
	tick := time.NewTicker(m.Interval)
	defer tick.Stop()
	lastSave, lastPrune := time.Now(), time.Time{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		s := m.Sampler.Sample()
		m.mu.Lock()
		m.last = s
		m.bucket = append(m.bucket, s)
		m.mu.Unlock()
		m.evaluate(ctx, s)
		if time.Since(lastSave) >= m.SaveEvery {
			m.flush()
			lastSave = time.Now()
		}
		if st := m.Store(); st != nil && time.Since(lastPrune) > 24*time.Hour {
			st.PruneSystemSamples(time.Now().Add(-m.Keep))
			lastPrune = time.Now()
		}
	}
}

// flush menyimpan ringkasan pengukuran yang terkumpul.
func (m *Monitor) flush() {
	m.mu.Lock()
	b, st := m.bucket, m.store
	m.bucket = nil
	m.mu.Unlock()
	if st == nil || len(b) == 0 {
		return
	}
	st.AddSystemSample(Summarize(b))
}

// Summarize meringkas beberapa pengukuran menjadi satu baris riwayat.
func Summarize(b []Snapshot) store.SystemSample {
	last := b[len(b)-1]
	x := store.SystemSample{Time: last.Time.Truncate(time.Minute), MemTotal: int64(last.MemTotal),
		DiskFree: int64(last.DiskFree), DiskTotal: int64(last.DiskTotal), CPU: -1, Temp: -1}
	var cpuSum, memSum float64
	var cpuN int
	for _, s := range b {
		if s.CPUPercent >= 0 {
			cpuSum += s.CPUPercent
			cpuN++
		}
		memSum += float64(s.MemUsed)
		if int64(s.ProcRSS) > x.ProcRSS {
			x.ProcRSS = int64(s.ProcRSS)
		}
		if s.TempC > x.Temp {
			x.Temp = s.TempC
		}
	}
	if cpuN > 0 {
		x.CPU = math.Round(cpuSum/float64(cpuN)*10) / 10
	}
	x.MemUsed = int64(memSum / float64(len(b)))
	return x
}

// evaluate memeriksa aturan peringatan untuk satu pengukuran.
func (m *Monitor) evaluate(ctx context.Context, s Snapshot) {
	for _, r := range m.Rules {
		v, ok := r.Value(s)
		if !ok {
			continue
		}
		switch {
		case !r.alerting && v >= r.Limit:
			if r.since.IsZero() {
				r.since = s.Time
			}
			if s.Time.Sub(r.since) >= r.Sustain {
				r.alerting = true
				msg := "⚠️ " + r.Label + ": " + r.Format(s)
				m.mu.Lock()
				m.alerts[r.Key] = msg
				m.mu.Unlock()
				m.send(ctx, msg+"\nLihat dashboard → Sistem.")
			}
		case !r.alerting && v < r.Limit:
			r.since = time.Time{}
		case r.alerting && v <= r.Recover:
			r.alerting, r.since = false, time.Time{}
			m.mu.Lock()
			delete(m.alerts, r.Key)
			m.mu.Unlock()
			m.send(ctx, "✅ Pulih — "+r.Label+": sekarang "+r.Format(s))
		}
	}
}

func (m *Monitor) send(ctx context.Context, text string) {
	m.mu.Lock()
	n := m.notify
	m.mu.Unlock()
	if n == nil {
		return
	}
	c, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	n(c, text)
}

// HumanBytes menulis ukuran yang mudah dibaca (1 KB = 1024 byte).
func HumanBytes(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := uint64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
