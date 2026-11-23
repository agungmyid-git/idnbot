package store

import (
	"fmt"
	"path/filepath"
	"testing"
)

// Benchmark throughput jalur tulis SQLite (O-08, sebagian).
// Diukur pada DB berkas (mode produksi: WAL), bukan :memory: — angka :memory:
// lebih cepat tapi tidak mewakili deployment. Dijalankan dengan:
// go test ./internal/store/ -run '^$' -bench . -benchtime 1000x
// Ambang sqlite-vec (bagian lain O-08) belum diukur: sqlite-vec adalah bagian
// FR-014 yang ditunda ke v0.2.

func openBenchStore(b *testing.B) *Store {
	b.Helper()
	st, err := Open(filepath.Join(b.TempDir(), "bench.db"))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { st.Close() })
	return st
}

func BenchmarkCreateTask(b *testing.B) {
	st := openBenchStore(b)
	if err := st.EnsureSession("sess_bench", "dashboard"); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := st.CreateTask(fmt.Sprintf("task_%d", i), "sess_bench", "prompt benchmark", 1); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAddCostRecord(b *testing.B) {
	st := openBenchStore(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := st.AddCostRecord(fmt.Sprintf("cost_%d", i), "task_x", "vikey", 1, "gpt-5.6-luna", 1000, 500, 12); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSearchMemories1000(b *testing.B) {
	st := openBenchStore(b)
	for i := 0; i < 1000; i++ {
		if err := st.CreateMemory(fmt.Sprintf("mem_%d", i), "fact", fmt.Sprintf("fakta nomor %d tentang teh dan kopi", i), 90); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := st.SearchMemories("teh kopi", 5); err != nil {
			b.Fatal(err)
		}
	}
}
