package setup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/config"
	"github.com/agungmyid-git/idnbot/internal/gateway"
)

// fakeClient: penyedia tiruan yang mencatat kunci yang dipakai.
type fakeClient struct {
	p config.ProviderConf
}

func (f fakeClient) Name() string { return f.p.ID }
func (f fakeClient) Complete(ctx context.Context, req gateway.Request) (gateway.Completion, error) {
	if f.p.APIKey == "salah" {
		return gateway.Completion{}, errors.New("401 unauthorized")
	}
	return gateway.Completion{Reply: "OK dari " + req.Model, Usage: gateway.Usage{InputTokens: 12, OutputTokens: 2}}, nil
}
func (f fakeClient) ListModels(ctx context.Context) ([]string, error) {
	if f.p.APIKey == "salah" {
		return nil, errors.New("401 unauthorized")
	}
	return []string{"z-model", "deepseek/deepseek-chat", "meta/llama:free"}, nil
}

func configured(t *testing.T) (*fixture, func(*http.Request)) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "idnbot.config.json")
	off := false
	config.WriteFile(path, config.File{SetupDone: true, TelegramToken: botToken, TelegramAllow: "4242",
		AnthropicAPIKey: "sk-ant-lama-123456", PrimaryProvider: "anthropic", USDToIDR: 16500, LocalModel: &off,
		MonthlyCapIDR: 100000, AuthToken: "tok-dash"})
	t.Setenv("IDNBOT_CONFIG_PATH", path)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	f := newFixture(t, cfg, nil)
	f.svc.cfg.ConfigPath, f.path = path, path
	f.svc.ClientFor = func(p config.ProviderConf) gateway.Provider { return fakeClient{p} }
	return f, func(r *http.Request) { r.Header.Set("Authorization", "Bearer tok-dash") }
}

func TestModelsGetDefaults(t *testing.T) {
	f, auth := configured(t)
	if w := f.do(t, "GET", "/api/v1/models-config", "", nil); w.Code != 401 {
		t.Fatalf("tanpa token: %d", w.Code)
	}
	w := f.do(t, "GET", "/api/v1/models-config", "", auth)
	var resp struct {
		Providers     []providerView     `json:"providers"`
		Models        []config.ModelConf `json:"models"`
		UsingDefaults bool               `json:"using_defaults"`
		Presets       []Preset           `json:"presets"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if w.Code != 200 || !resp.UsingDefaults || len(resp.Presets) == 0 {
		t.Fatalf("respons: %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "sk-ant-lama-123456") {
		t.Fatal("API key bocor ke browser")
	}
	if resp.Providers[0].ID != "anthropic" || !resp.Providers[0].Builtin || resp.Providers[len(resp.Providers)-1].ID != "ollama" {
		t.Fatalf("penyedia bawaan: %+v", resp.Providers)
	}
	// Bawaan: Haiku/Sonnet/Opus aktif dengan harga resmi USD; Fable nonaktif.
	byModel := map[string]config.ModelConf{}
	for _, m := range resp.Models {
		byModel[m.Model] = m
	}
	h := byModel["claude-haiku-5-5"]
	if h.Tier != 1 || h.Currency != "USD" || h.InputPrice != 0.10 || !h.Enabled || byModel["claude-fable-5-2"].Enabled {
		t.Fatalf("model bawaan: %+v", resp.Models)
	}
}

func TestModelsListAndTest(t *testing.T) {
	f, auth := configured(t)
	w := f.do(t, "POST", "/api/v1/models-config/list", `{"provider":{"id":"openrouter","type":"openai","base_url":"https://openrouter.ai/api/v1","api_key":"k"}}`, auth)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `["deepseek/deepseek-chat","meta/llama:free","z-model"]`) {
		t.Fatalf("daftar (terurut): %d %s", w.Code, w.Body.String())
	}
	if w := f.do(t, "POST", "/api/v1/models-config/list", `{"provider":{"id":"x","type":"openai","base_url":"ftp://x"}}`, auth); w.Code != 422 {
		t.Fatalf("URL tidak valid: %d", w.Code)
	}
	if w := f.do(t, "POST", "/api/v1/models-config/list", `{"provider":{"id":"x","type":"openai","base_url":"https://x","api_key":"salah"}}`, auth); w.Code != 422 || !strings.Contains(w.Body.String(), "Gagal mengambil") {
		t.Fatalf("kunci salah: %d %s", w.Code, w.Body.String())
	}
	// Penyedia bawaan memakai kunci tersimpan (input kunci diabaikan).
	w = f.do(t, "POST", "/api/v1/models-config/test", `{"provider":{"id":"anthropic","api_key":"salah"},"model":"claude-haiku-5-5"}`, auth)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "OK dari claude-haiku-5-5") || !strings.Contains(w.Body.String(), `"input_tokens":12`) {
		t.Fatalf("uji bawaan: %d %s", w.Code, w.Body.String())
	}
	if w := f.do(t, "POST", "/api/v1/models-config/test", `{"provider":{"id":"anthropic"},"model":" "}`, auth); w.Code != 422 {
		t.Fatalf("tanpa model: %d", w.Code)
	}
}

func TestModelsSaveValidation(t *testing.T) {
	f, auth := configured(t)
	prov := `{"id":"openrouter","name":"OpenRouter","type":"openai","base_url":"https://openrouter.ai/api/v1","api_key":"k"}`
	m := func(extra string) string {
		return `[{"provider":"openrouter","model":"deepseek/deepseek-chat","tier":1,"input_price":0.27,"output_price":1.1,"currency":"USD","enabled":true}` + extra + `]`
	}
	bad := map[string]string{
		"ID bawaan":        `{"providers":[{"id":"anthropic","type":"openai","base_url":"https://x"}],"models":` + m("") + `}`,
		"ID tidak valid":   `{"providers":[{"id":"Open Router","type":"openai","base_url":"https://x"}],"models":` + m("") + `}`,
		"ID ganda":         `{"providers":[` + prov + `,` + prov + `],"models":` + m("") + `}`,
		"URL salah":        `{"providers":[{"id":"or","type":"openai","base_url":"openrouter.ai"}],"models":[]}`,
		"claude tanpa key": `{"providers":[{"id":"claude-2","type":"anthropic"}],"models":` + m("") + `}`,
		"penyedia hilang":  `{"providers":[],"models":` + m("") + `}`,
		"harga nol":        `{"providers":[` + prov + `],"models":[{"provider":"openrouter","model":"x","tier":1,"currency":"USD","enabled":true}]}`,
		"tier salah":       `{"providers":[` + prov + `],"models":[{"provider":"openrouter","model":"x","tier":7,"input_price":1,"currency":"USD","enabled":true}]}`,
		"model ganda":      `{"providers":[` + prov + `],"models":` + m(`,{"provider":"openrouter","model":"deepseek/deepseek-chat","tier":2,"input_price":1,"currency":"USD","enabled":true}`) + `}`,
		"tanpa aktif":      `{"providers":[` + prov + `],"models":[{"provider":"openrouter","model":"x","tier":1,"input_price":1,"currency":"USD","enabled":false}]}`,
		"mata uang":        `{"providers":[` + prov + `],"models":[{"provider":"openrouter","model":"x","tier":1,"input_price":1,"currency":"EUR","enabled":true}]}`,
		"baris baru di ID": `{"providers":[` + prov + `],"models":[{"provider":"openrouter","model":"a\nb","tier":1,"input_price":1,"currency":"USD","enabled":true}]}`,
	}
	for label, body := range bad {
		if w := f.do(t, "POST", "/api/v1/models-config/save", body, auth); w.Code != 422 {
			t.Errorf("%s: %d %s", label, w.Code, w.Body.String())
		}
	}
	file, _, _ := config.ReadFile(f.path)
	if len(file.Models) != 0 || len(file.Providers) != 0 {
		t.Fatal("berkas tidak boleh berubah saat validasi gagal")
	}
}

func TestModelsSaveAndKeepKey(t *testing.T) {
	f, auth := configured(t)
	body := `{"providers":[{"id":"openrouter","name":"OpenRouter","type":"openai","base_url":"https://openrouter.ai/api/v1/","api_key":"sk-or-rahasia"},
	                       {"id":"ollama-rumah","type":"ollama","base_url":"http://192.168.1.10:11434"}],
	          "models":[{"provider":"ollama-rumah","model":"qwen3:4b","tier":0,"currency":"IDR","enabled":true},
	                    {"provider":"openrouter","model":"meta/llama:free","tier":1,"currency":"USD","enabled":true},
	                    {"provider":"anthropic","model":"claude-haiku-5-5","tier":1,"input_price":0.1,"output_price":0.5,"currency":"USD","enabled":true},
	                    {"provider":"anthropic","model":"claude-opus-5-5","tier":3,"input_price":4,"output_price":20,"currency":"USD","enabled":true},
	                    {"provider":"openrouter","model":"z-model","tier":2,"currency":"IDR","enabled":false}]}`
	w := f.do(t, "POST", "/api/v1/models-config/save", body, auth)
	if w.Code != 200 {
		t.Fatalf("simpan: %d %s", w.Code, w.Body.String())
	}
	file, _, _ := config.ReadFile(f.path)
	if len(file.Providers) != 2 || file.Providers[0].BaseURL != "https://openrouter.ai/api/v1" || file.Providers[0].APIKey != "sk-or-rahasia" ||
		file.Providers[1].Name != "ollama-rumah" || len(file.Models) != 5 || file.AnthropicAPIKey != "sk-ant-lama-123456" || file.AuthToken != "tok-dash" {
		t.Fatalf("berkas: %+v", file)
	}
	deadline := time.Now().Add(3 * time.Second)
	for f.restarts.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if f.restarts.Load() != 1 {
		t.Fatal("harus memuat ulang setelah simpan")
	}

	// Muat ulang: GET tidak lagi memakai bawaan; kunci tersamar; simpan
	// ulang tanpa kunci → kunci lama dipertahankan.
	cfg, _ := config.Load()
	f2 := newFixture(t, cfg, nil)
	f2.svc.cfg.ConfigPath = f.path
	w = f2.do(t, "GET", "/api/v1/models-config", "", auth)
	if !strings.Contains(w.Body.String(), `"using_defaults":false`) || strings.Contains(w.Body.String(), "sk-or-rahasia") || !strings.Contains(w.Body.String(), "sk-or-…asia") {
		t.Fatalf("GET setelah simpan: %s", w.Body.String())
	}
	body2 := `{"providers":[{"id":"openrouter","name":"OpenRouter","type":"openai","base_url":"https://openrouter.ai/api/v1","api_key":""}],
	           "models":[{"provider":"openrouter","model":"meta/llama:free","tier":1,"currency":"USD","enabled":true}]}`
	if w := f2.do(t, "POST", "/api/v1/models-config/save", body2, auth); w.Code != 200 {
		t.Fatalf("simpan ulang: %d %s", w.Code, w.Body.String())
	}
	file, _, _ = config.ReadFile(f.path)
	if file.Providers[0].APIKey != "sk-or-rahasia" {
		t.Fatalf("kunci lama harus dipertahankan: %+v", file.Providers)
	}
}

// Nama model berspasi (gaya sebagian gateway) diterima; mata uang Rp untuk
// Vikey tanpa kurs diterima.
func TestModelsSaveVikeyRupiahWithSpaces(t *testing.T) {
	f, auth := configured(t)
	f.svc.cfg.VikeyAPIKey = "vk-uji-1234567890"
	body := `{"providers":[],"models":[{"provider":"vikey","model":"DeepSeek V3.2 Flash","tier":1,"input_price":1500,"output_price":6000,"currency":"IDR","enabled":true}]}`
	if w := f.do(t, "POST", "/api/v1/models-config/save", body, auth); w.Code != 200 {
		t.Fatalf("simpan Vikey: %d %s", w.Code, w.Body.String())
	}
}

func TestModelsPageServed(t *testing.T) {
	f, _ := configured(t)
	if w := f.do(t, "GET", "/models", "", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "<title>IDNBot — Model AI</title>") {
		t.Fatalf("halaman: %d", w.Code)
	}
}
