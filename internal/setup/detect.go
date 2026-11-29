package setup

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/sysmon"
)

// detectResult: hal yang bisa dipakai tanpa API key di komputer ini.
type detectResult struct {
	Ollama struct {
		Found  bool     `json:"found"`
		URL    string   `json:"url"`
		Models []string `json:"models"`
	} `json:"ollama"`
	// RAMBytes dan Recommend: model Ollama yang cocok untuk RAM komputer ini.
	RAMBytes  uint64 `json:"ram_bytes"`
	Recommend string `json:"recommend"`
}

// recommendOllama memilih model lokal yang muat di RAM (perkiraan kasar).
func recommendOllama(ram uint64) string {
	const gb = 1 << 30
	switch {
	case ram == 0 || ram < 4*gb:
		return "qwen3:1.7b"
	case ram < 10*gb:
		return "qwen3:4b"
	default:
		return "qwen3:8b"
	}
}

// handleDetect mencari Ollama yang berjalan di komputer ini (cepat, ±1,5 dtk).
func (s *Service) handleDetect(w http.ResponseWriter, r *http.Request) {
	var res detectResult
	res.RAMBytes = (&sysmon.Sampler{}).Sample().MemTotal
	res.Recommend = recommendOllama(res.RAMBytes)
	urls := []string{"http://localhost:11434"}
	if u := strings.TrimRight(s.cfg.OllamaBaseURL, "/"); u != "" && u != urls[0] {
		urls = append([]string{u}, urls...)
	}
	res.Ollama.Models = []string{}
	for _, u := range urls {
		ctx, cancel := context.WithTimeout(r.Context(), 1500*time.Millisecond)
		models, err := gateway.NewOllamaClient(u).ListModels(ctx)
		cancel()
		if err == nil {
			res.Ollama.Found, res.Ollama.URL = true, u
			sort.Strings(models)
			if models != nil {
				res.Ollama.Models = models
			}
			break
		}
	}
	writeJSON(w, http.StatusOK, res)
}

// freeModels menandai model gratis dari daftar penyedia: semua model Ollama,
// model berakhiran ":free" (OpenRouter), atau berharga 0/0.
func freeModels(ids []string, prices map[string][2]float64, ollama bool) []string {
	out := []string{}
	for _, id := range ids {
		p, priced := prices[id]
		if ollama || strings.HasSuffix(id, ":free") || (priced && p[0] == 0 && p[1] == 0) {
			out = append(out, id)
		}
	}
	return out
}
