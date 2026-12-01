package syralp

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/store"
)

// Pekerja → database sungguhan → ringkasan harian, tanpa LLM sama sekali.
func TestWorkerToStoreToDailySummary(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	var calls int32
	var sent []string
	w := NewWorker(wideServer(t, &calls, false), nil, DefaultConfig(), 30*time.Minute)
	w.Notify = func(_ context.Context, text string) error { sent = append(sent, text); return nil }
	w.Record = func(r ScanRecord) error { return st.AddSyraLPScan(r.OK, r.Pools, r.PassedBase, r.PassedWide, r.Report) }
	w.Prune = func(before time.Time) error { _, err := st.PruneSyraLPScans(before); return err }

	w.RunOnce(context.Background())
	if len(sent) != 1 || !strings.Contains(sent[0], "GOOD-SOL (luas)") {
		t.Fatalf("kandidat luas harus diberitahukan sekali: %v", sent)
	}

	scans, err := st.SyraLPScansSince(time.Now().Add(-time.Hour))
	if err != nil || len(scans) != 1 || !scans[0].OK || scans[0].Pools != 3 || scans[0].PassedBase != 0 || scans[0].PassedWide != 1 {
		t.Fatalf("pindai tersimpan salah: %+v %v", scans, err)
	}

	var runs []Run
	for _, r := range scans {
		runs = append(runs, Run{At: r.At, Output: r.Report, Failed: !r.OK})
	}
	out := Summarize(runs, time.UTC, time.Now(), 24)
	for _, want := range []string{"berhasil 1", "(profil dasar)", "ada kandidat di 1 pindai", "GOOD-SOL (luas): 1×"} {
		if !strings.Contains(out, want) {
			t.Errorf("ringkasan tanpa %q:\n%s", want, out)
		}
	}
}
