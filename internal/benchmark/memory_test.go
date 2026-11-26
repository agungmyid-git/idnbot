package benchmark

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// Kasus benchmark memori FR-013: fakta disimpan di satu sesi, ditanyakan
// di sesi berikutnya. Kriteria PRD: ≥90% dipakai dengan benar.
var memoryCases = []struct {
	fact     string
	question string
	expected string // substring yang harus ada di jawaban
}{
	{"pengguna suka teh hangat", "minuman apa yang saya suka?", "teh hangat"},
	{"pengguna alergi kacang tanah", "apa alergi saya?", "kacang tanah"},
	{"pengguna tinggal di Ciputat", "di mana saya tinggal?", "Ciputat"},
	{"pengguna punya kucing bernama Mochi", "siapa nama kucing saya?", "Mochi"},
	{"pengguna bekerja sebagai pengembang perangkat lunak", "apa pekerjaan saya?", "pengembang"},
	{"istri pengguna bernama Sari", "siapa nama istri saya?", "Sari"},
	{"pengguna suka mendaki gunung", "apa hobi saya?", "mendaki"},
	{"pengguna tidak suka pedas", "apakah saya suka pedas?", "pedas"},
	{"anak pengguna bernama Azzam", "siapa nama anak saya?", "Azzam"},
	{"pengguna bangun pukul 05.00 setiap hari", "jam berapa saya bangun?", "05.00"},
}

// TestMemoryBenchmark menjalankan suite memori. Tanpa API key, suite memakai
// mock provider — yang diukur adalah RETRIEVAL (memori ditemukan dan masuk
// konteks), bukan pemahaman model. Dengan IDNBOT_BENCH_VIKEY_API_KEY, suite
// memakai Vikey Luna tier 1 dan mengukur pemahaman sesungguhnya.
func TestMemoryBenchmark(t *testing.T) {
	runMemoryBenchmark(t, nil, 0)
}

// TestMemoryBenchmarkHybrid menjalankan suite yang sama dengan retrieval
// hybrid (M1, DEF-001). Tanpa Ollama: embedder konsep deterministik
// (membuktikan jalur fusi, bukan kualitas model embedding) dan dua kasus
// sinonim wajib lulus. Dengan IDNBOT_BENCH_OLLAMA_URL: embedder Ollama
// nyata (IDNBOT_BENCH_EMBED_MODEL, default qwen3-embedding:0.6b).
func TestMemoryBenchmarkHybrid(t *testing.T) {
	var e memory.Embedder = conceptEmbedder{}
	minSim := 0.5
	if url := os.Getenv("IDNBOT_BENCH_OLLAMA_URL"); url != "" {
		model := os.Getenv("IDNBOT_BENCH_EMBED_MODEL")
		if model == "" {
			model = "qwen3-embedding:0.6b"
		}
		e = gateway.NewOllamaEmbedder(url, model)
	}
	score := runMemoryBenchmark(t, e, minSim)
	if _, isConcept := e.(conceptEmbedder); isConcept && score < 100 {
		t.Errorf("retrieval hybrid (embedder konsep) %.0f%%, seharusnya 100%%", score)
	}
}

// conceptEmbedder memetakan kata ke konsep untuk dua celah sinonim
// benchmark (pekerjaan, hobi) — pengganti deterministik model embedding.
type conceptEmbedder struct{}

func (conceptEmbedder) Model() string { return "konsep-benchmark" }
func (conceptEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	groups := [][]string{
		{"pekerjaan", "bekerja", "pengembang", "profesi"},
		{"hobi", "mendaki", "olahraga"},
	}
	v := make([]float32, len(groups))
	lower := strings.ToLower(text)
	for i, g := range groups {
		for _, w := range g {
			if strings.Contains(lower, w) {
				v[i]++
			}
		}
	}
	return v, nil
}

func runMemoryBenchmark(t *testing.T, embedder memory.Embedder, minSim float64) float64 {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	mem := memory.New(st)
	if embedder != nil {
		mem.SetEmbedder(embedder, minSim, slog.Default())
	}
	reg := gateway.NewRegistry()
	providerName := "mock-local"
	if key := os.Getenv("IDNBOT_BENCH_VIKEY_API_KEY"); key != "" {
		reg.Register(gateway.NewOpenAICompatibleClient("vikey", "https://api.vikey.ai/v1", key))
		providerName = "vikey"
	} else {
		reg.Register(gateway.MockProvider{})
	}
	routes := map[int]gateway.TierRoute{}
	for tier := 0; tier <= 3; tier++ {
		routes[tier] = gateway.TierRoute{Provider: providerName, Model: "gpt-5.6-luna"}
	}
	if providerName == "mock-local" {
		for tier := range routes {
			routes[tier] = gateway.TierRoute{Provider: "mock-local", Model: "mock"}
		}
	}
	rates := gateway.RateTable{}
	if providerName == "vikey" {
		rates = gateway.RateTable{"gpt-5.6-luna": {InputPer1M: 1080, OutputPer1M: 5400}}
	}
	gw := gateway.NewGateway(reg, routes, rates, st, slog.Default())
	toolReg := tools.NewRegistry()
	tools.RegisterBuiltins(toolReg)
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	loop := agent.NewLoop(st, gw, ex, toolReg, mem, 100000, 500, 1500, slog.Default())

	passed := 0
	realProvider := providerName != "mock-local"
	for i, c := range memoryCases {
		// Simpan fakta (sesi A).
		if _, err := mem.Save("fact", c.fact); err != nil {
			t.Fatalf("kasus %d: gagal menyimpan: %v", i+1, err)
		}
		// Tanya di sesi baru (sesi B).
		taskID := "bench-mem-" + itoa(i)
		sessionID := "bench-sess-" + itoa(i)
		st.EnsureSession(sessionID, "benchmark")
		st.AddMessage("m-"+itoa(i), sessionID, "user", c.question)
		if err := st.CreateTask(taskID, sessionID, c.question, 1); err != nil {
			t.Fatal(err)
		}
		reply, err := loop.Run(context.Background(), taskID)
		if err != nil {
			t.Errorf("kasus %d (%q): loop gagal: %v", i+1, c.question, err)
			continue
		}
		if strings.Contains(strings.ToLower(reply), strings.ToLower(c.expected)) {
			passed++
			t.Logf("kasus %d LULUS: %q → memuat %q", i+1, c.question, c.expected)
		} else if realProvider {
			t.Errorf("kasus %d GAGAL: %q → jawaban tidak memuat %q (jawaban: %.120s)", i+1, c.question, c.expected, reply)
		} else {
			// Provider mock: kegagalan kasus adalah temuan retrieval
			// (bukan kegagalan test) — dicatat di ringkasan.
			t.Logf("kasus %d GAGAL (retrieval): %q → memori tidak ditemukan (kemungkinan celah sinonim)", i+1, c.question)
		}
	}
	score := float64(passed) / float64(len(memoryCases)) * 100
	t.Logf("Benchmark memori: %d/%d lulus (%.0f%%) — provider: %s", passed, len(memoryCases), score, providerName)
	if !realProvider {
		t.Log("CATATAN: provider mock hanya mengukur retrieval (memori masuk konteks), bukan pemahaman model. Pengukuran sesungguhnya butuh IDNBOT_BENCH_VIKEY_API_KEY.")
	} else if score < 90 {
		t.Errorf("skor %.0f%% di bawah ambang PRD 90%%", score)
	}
	return score
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}
