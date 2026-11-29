package sysmon

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/store"
)

func TestSample(t *testing.T) {
	sm := &Sampler{DiskPath: t.TempDir()}
	sm.Sample()
	time.Sleep(50 * time.Millisecond)
	s := sm.Sample()
	if s.Cores < 1 || s.ProcRSS == 0 || s.Goroutines < 1 {
		t.Fatalf("snapshot: %+v", s)
	}
	if runtime.GOOS == "linux" {
		if s.MemTotal == 0 || s.MemUsed == 0 || s.DiskTotal == 0 || s.CPUPercent < 0 || s.CPUPercent > 100 {
			t.Fatalf("linux snapshot: %+v", s)
		}
	}
}

func TestUsage(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "backups"), 0o755)
	os.WriteFile(filepath.Join(dir, "idnbot.db"), make([]byte, 3000), 0o600)
	os.WriteFile(filepath.Join(dir, "backups", "a.zip"), make([]byte, 5000), 0o600)
	os.WriteFile(filepath.Join(dir, "backups", "b.zip"), make([]byte, 1000), 0o600)
	u := Usage(map[string][]string{
		"Database": {filepath.Join(dir, "idnbot.db"), filepath.Join(dir, "idnbot.db-wal")},
		"Cadangan": {filepath.Join(dir, "backups")},
		"Kosong":   {filepath.Join(dir, "tidak-ada")},
	})
	if len(u) != 2 || u[0].Name != "Cadangan" || u[0].Bytes != 6000 || u[0].Files != 2 || u[1].Bytes != 3000 {
		t.Fatalf("usage: %+v", u)
	}
}

func TestAlertsSustainAndRecover(t *testing.T) {
	var sent []string
	m := &Monitor{Rules: DefaultRules(), alerts: map[string]string{}}
	m.Attach(nil, func(_ context.Context, s string) error {
		sent = append(sent, s)
		return nil
	})
	t0 := time.Now()
	snap := func(min int, mem float64, disk float64) Snapshot {
		return Snapshot{Time: t0.Add(time.Duration(min) * time.Minute), CPUPercent: 10, TempC: -1,
			MemTotal: 1000, MemUsed: uint64(mem * 10), DiskTotal: 1000, DiskFree: uint64(1000 - disk*10)}
	}
	// RAM 95% selama 9 menit: belum peringatan; menit ke-10: peringatan.
	for i := 0; i <= 9; i++ {
		m.evaluate(context.Background(), snap(i, 95, 50))
	}
	if len(sent) != 0 {
		t.Fatalf("peringatan terlalu cepat: %v", sent)
	}
	m.evaluate(context.Background(), snap(10, 95, 50))
	if len(sent) != 1 || !strings.Contains(sent[0], "RAM") || len(m.Alerts()) != 1 {
		t.Fatalf("peringatan RAM: %v", sent)
	}
	// Tetap tinggi: tidak dikirim ulang.
	m.evaluate(context.Background(), snap(11, 96, 50))
	// Turun ke 88% (di atas batas pulih 85%): belum pulih.
	m.evaluate(context.Background(), snap(12, 88, 50))
	if len(sent) != 1 {
		t.Fatalf("pesan berulang: %v", sent)
	}
	m.evaluate(context.Background(), snap(13, 60, 50))
	if len(sent) != 2 || !strings.Contains(sent[1], "Pulih") || len(m.Alerts()) != 0 {
		t.Fatalf("pulih: %v", sent)
	}
	// Disk 95% → peringatan langsung.
	m.evaluate(context.Background(), snap(14, 60, 95))
	if len(sent) != 3 || !strings.Contains(sent[2], "Disk") {
		t.Fatalf("disk: %v", sent)
	}
}

func TestSummarizeAndHistory(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	t0 := time.Now().Truncate(time.Hour).Add(-2 * time.Hour)
	for i := 0; i < 24; i++ { // 2 jam, tiap 5 menit
		st.AddSystemSample(Summarize([]Snapshot{{Time: t0.Add(time.Duration(i*5) * time.Minute), CPUPercent: float64(i), MemUsed: 500, MemTotal: 1000, TempC: 50, ProcRSS: 30}}))
	}
	h, err := st.SystemHistory(t0, 3600)
	if err != nil || len(h) != 2 {
		t.Fatalf("history per jam: %d %v", len(h), err)
	}
	if h[0].CPU != 5.5 || h[0].Temp != 50 || h[0].MemUsed != 500 {
		t.Fatalf("rata-rata: %+v", h[0])
	}
	st.PruneSystemSamples(t0.Add(time.Hour))
	if h, _ := st.SystemHistory(t0, 300); len(h) != 12 {
		t.Fatalf("prune: %d", len(h))
	}
	if HumanBytes(1536) != "1.5 KB" || HumanBytes(5*1024*1024*1024) != "5.0 GB" {
		t.Fatal(HumanBytes(1536), HumanBytes(5*1024*1024*1024))
	}
}
