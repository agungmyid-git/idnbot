package setup

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/channel"
	"github.com/agungmyid-git/idnbot/internal/config"
)

const botToken = "7770001234:AAH-TOKEN_BOT_RAHASIA_abcdefghijklm"

// fakeBot meniru Bot API: getMe dan getUpdates (update sekali kirim).
type fakeBot struct {
	mu      sync.Mutex
	updates []map[string]any
}

func (f *fakeBot) server(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/bot"+botToken+"/") {
			w.WriteHeader(401)
			w.Write([]byte(`{"ok":false,"description":"Unauthorized"}`))
			return
		}
		io.ReadAll(r.Body)
		f.mu.Lock()
		defer f.mu.Unlock()
		switch strings.TrimPrefix(r.URL.Path, "/bot"+botToken+"/") {
		case "getMe":
			w.Write([]byte(`{"ok":true,"result":{"username":"asistenku_bot"}}`))
		case "getUpdates":
			res, _ := json.Marshal(f.updates)
			f.updates = nil
			w.Write([]byte(`{"ok":true,"result":` + string(res) + `}`))
		default:
			w.Write([]byte(`{"ok":true,"result":{}}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

type fixture struct {
	svc      *Service
	mux      *http.ServeMux
	path     string
	restarts atomic.Int32
}

func newFixture(t *testing.T, cfg config.Config, bot *fakeBot) *fixture {
	t.Helper()
	f := &fixture{path: filepath.Join(t.TempDir(), "idnbot.config.json")}
	cfg.ConfigPath = f.path
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	f.svc = New(ctx, cfg, func() { f.restarts.Add(1) }, slog.Default())
	f.svc.TestModel = func(ctx context.Context, provider, key string) (string, error) {
		if key == "kunci-salah" {
			return "", errors.New("401 invalid x-api-key")
		}
		return "OK", nil
	}
	if bot != nil {
		srv := bot.server(t)
		f.svc.NewTelegram = func(token string) (*channel.Telegram, error) {
			tg, err := channel.NewTelegram(token, nil, slog.Default())
			if err == nil {
				tg.SetAPIBase(srv.URL)
			}
			return tg, err
		}
	}
	f.mux = http.NewServeMux()
	f.svc.Register(f.mux)
	return f
}

func (f *fixture) do(t *testing.T, method, path, body string, mod func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = "127.0.0.1:50000"
	if mod != nil {
		mod(r)
	}
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)
	return w
}

func setupMode() config.Config { return config.Default() }

func TestSetupModeAccessControl(t *testing.T) {
	f := newFixture(t, setupMode(), nil)
	if w := f.do(t, "GET", "/api/v1/setup/status", "", nil); w.Code != 200 || !strings.Contains(w.Body.String(), `"setup_mode":true`) {
		t.Fatalf("loopback: %d %s", w.Code, w.Body.String())
	}
	if w := f.do(t, "GET", "/api/v1/setup/status", "", func(r *http.Request) { r.RemoteAddr = "203.0.113.9:4000" }); w.Code != 403 {
		t.Fatalf("akses jarak jauh saat setup harus ditolak: %d", w.Code)
	}
	if w := f.do(t, "GET", "/api/v1/setup/status", "", func(r *http.Request) { r.Header.Set("X-Forwarded-For", "203.0.113.9") }); w.Code != 403 {
		t.Fatalf("akses lewat proxy saat setup harus ditolak: %d", w.Code)
	}
	if w := f.do(t, "GET", "/setup", "", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "Selamat datang di IDNBot") {
		t.Fatalf("halaman: %d", w.Code)
	}
}

func TestConfiguredModeRequiresToken(t *testing.T) {
	cfg := config.Default()
	cfg.SetupDone, cfg.AuthToken, cfg.TelegramToken = true, "tok-dash", botToken
	cfg.AnthropicAPIKey = "sk-ant-api03-abcdefghijklmnop"
	f := newFixture(t, cfg, nil)
	if w := f.do(t, "GET", "/api/v1/setup/status", "", nil); w.Code != 401 {
		t.Fatalf("tanpa token: %d", w.Code)
	}
	w := f.do(t, "GET", "/api/v1/setup/status", "", func(r *http.Request) { r.Header.Set("Authorization", "Bearer tok-dash") })
	body := w.Body.String()
	if w.Code != 200 || !strings.Contains(body, `"setup_mode":false`) {
		t.Fatalf("dengan token: %d %s", w.Code, body)
	}
	if strings.Contains(body, "abcdefghijklmnop") || strings.Contains(body, "TOKEN_BOT_RAHASIA") || !strings.Contains(body, "sk-ant…mnop") {
		t.Fatalf("rahasia harus tersamar: %s", body)
	}
}

func TestTelegramVerifyAndOwnerDetection(t *testing.T) {
	bot := &fakeBot{}
	f := newFixture(t, setupMode(), bot)
	if w := f.do(t, "POST", "/api/v1/setup/telegram", `{"token":"7770001234:AAH-salah-salah-salah-salah-salah1"}`, nil); w.Code != 422 || strings.Contains(w.Body.String(), "SALAH") {
		t.Fatalf("token salah: %d %s", w.Code, w.Body.String())
	}
	w := f.do(t, "POST", "/api/v1/setup/telegram", `{"token":"`+botToken+`"}`, nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"bot":"@asistenku_bot"`) || !strings.Contains(w.Body.String(), `"listening":true`) {
		t.Fatalf("verifikasi: %d %s", w.Code, w.Body.String())
	}
	bot.mu.Lock()
	bot.updates = []map[string]any{{
		"update_id": 1,
		"message": map[string]any{"text": "halo bot",
			"from": map[string]any{"id": 4242, "first_name": "Agung", "username": "agung"},
			"chat": map[string]any{"id": 4242, "type": "private"}},
	}}
	bot.mu.Unlock()
	deadline := time.Now().Add(5 * time.Second)
	for {
		w := f.do(t, "GET", "/api/v1/setup/telegram/senders", "", nil)
		if strings.Contains(w.Body.String(), `"id":"4242"`) {
			if !strings.Contains(w.Body.String(), "Agung (@agung)") || !strings.Contains(w.Body.String(), "halo bot") {
				t.Fatalf("kandidat: %s", w.Body.String())
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("pengirim tidak terdeteksi")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestTestModel(t *testing.T) {
	f := newFixture(t, setupMode(), nil)
	if w := f.do(t, "POST", "/api/v1/setup/test-model", `{"provider":"anthropic","api_key":"kunci-salah"}`, nil); w.Code != 422 || !strings.Contains(w.Body.String(), "Uji koneksi gagal") {
		t.Fatalf("kunci salah: %d %s", w.Code, w.Body.String())
	}
	if w := f.do(t, "POST", "/api/v1/setup/test-model", `{"provider":"anthropic","api_key":"sk-ant-ok"}`, nil); w.Code != 200 || !strings.Contains(w.Body.String(), `"reply":"OK"`) {
		t.Fatalf("kunci benar: %d %s", w.Code, w.Body.String())
	}
	if w := f.do(t, "POST", "/api/v1/setup/test-model", `{"provider":"anthropic"}`, nil); w.Code != 422 {
		t.Fatalf("tanpa kunci: %d", w.Code)
	}
}

func TestSaveFirstSetup(t *testing.T) {
	f := newFixture(t, setupMode(), nil)
	bad := map[string]string{
		"tanpa telegram": `{"owner_id":"42","provider":"anthropic","api_key":"k","usd_idr":16500,"monthly_cap_idr":50000}`,
		"tanpa pemilik":  `{"telegram_token":"1:a","provider":"anthropic","api_key":"k","usd_idr":16500,"monthly_cap_idr":50000}`,
		"pemilik huruf":  `{"telegram_token":"1:a","owner_id":"agung","provider":"anthropic","api_key":"k","usd_idr":16500,"monthly_cap_idr":50000}`,
		"tanpa kurs":     `{"telegram_token":"1:a","owner_id":"42","provider":"anthropic","api_key":"k","monthly_cap_idr":50000}`,
		"tanpa provider": `{"telegram_token":"1:a","owner_id":"42","api_key":"k","monthly_cap_idr":50000}`,
		"plafon nol":     `{"telegram_token":"1:a","owner_id":"42","provider":"anthropic","api_key":"k","usd_idr":16500}`,
	}
	for label, body := range bad {
		if w := f.do(t, "POST", "/api/v1/setup/save", body, nil); w.Code != 422 {
			t.Errorf("%s: %d %s", label, w.Code, w.Body.String())
		}
	}
	if _, err := os.Stat(f.path); err == nil {
		t.Fatal("berkas tidak boleh ditulis saat validasi gagal")
	}
	w := f.do(t, "POST", "/api/v1/setup/save",
		`{"telegram_token":"`+botToken+`","owner_id":"4242","extra_ids":"55, 4242","provider":"anthropic","api_key":"sk-ant-baru","usd_idr":16500,"monthly_cap_idr":50000,"local_model":false}`, nil)
	var resp struct {
		OK        bool   `json:"ok"`
		AuthToken string `json:"auth_token"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if w.Code != 200 || !resp.OK || len(resp.AuthToken) != 48 {
		t.Fatalf("simpan: %d %s", w.Code, w.Body.String())
	}
	file, exists, err := config.ReadFile(f.path)
	if err != nil || !exists || !file.SetupDone || file.TelegramToken != botToken || file.TelegramAllow != "4242,55" ||
		file.AnthropicAPIKey != "sk-ant-baru" || file.PrimaryProvider != "anthropic" || file.USDToIDR != 16500 ||
		file.MonthlyCapIDR != 50000 || file.LocalModel == nil || *file.LocalModel || file.AuthToken != resp.AuthToken {
		t.Fatalf("berkas: %+v %v", file, err)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(f.path); fi.Mode().Perm() != 0o600 {
			t.Fatalf("izin berkas: %v", fi.Mode().Perm())
		}
	}
	deadline := time.Now().Add(3 * time.Second)
	for f.restarts.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if f.restarts.Load() != 1 {
		t.Fatal("IDNBot harus dimuat ulang setelah simpan")
	}
	if w := f.do(t, "POST", "/api/v1/setup/save", `{}`, nil); w.Code != 409 {
		t.Fatalf("simpan ganda: %d", w.Code)
	}
	// Konfigurasi hasil berkas: tidak lagi mode setup.
	t.Setenv("IDNBOT_CONFIG_PATH", f.path)
	cfg, err := config.Load()
	if err != nil || cfg.NeedsSetup() || cfg.AuthToken != resp.AuthToken || cfg.LocalModel {
		t.Fatalf("muat ulang: %+v %v", cfg, err)
	}
}

// Pengaturan ulang: kolom rahasia kosong = pakai nilai lama; token
// dashboard tidak dibuat/dikembalikan lagi.
func TestSaveReconfigureKeepsSecrets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "idnbot.config.json")
	off := false
	config.WriteFile(path, config.File{SetupDone: true, TelegramToken: botToken, TelegramAllow: "4242",
		AnthropicAPIKey: "sk-ant-lama", PrimaryProvider: "anthropic", USDToIDR: 16000, LocalModel: &off,
		MonthlyCapIDR: 100000, AuthToken: "tok-dash"})
	t.Setenv("IDNBOT_CONFIG_PATH", path)
	cfg, _ := config.Load()
	f := newFixture(t, cfg, nil)
	f.svc.cfg.ConfigPath = path
	auth := func(r *http.Request) { r.Header.Set("Authorization", "Bearer tok-dash") }
	w := f.do(t, "POST", "/api/v1/setup/save",
		`{"owner_id":"4242","provider":"anthropic","usd_idr":16800,"monthly_cap_idr":25000,"local_model":false}`, auth)
	if w.Code != 200 || strings.Contains(w.Body.String(), "tok-dash") || !strings.Contains(w.Body.String(), `"auth_token":""`) {
		t.Fatalf("simpan ulang: %d %s", w.Code, w.Body.String())
	}
	file, _, _ := config.ReadFile(path)
	if file.TelegramToken != botToken || file.AnthropicAPIKey != "sk-ant-lama" || file.AuthToken != "tok-dash" ||
		file.USDToIDR != 16800 || file.MonthlyCapIDR != 25000 {
		t.Fatalf("rahasia lama hilang / nilai baru tidak tersimpan: %+v", file)
	}
}

func TestMaskAndParseIDs(t *testing.T) {
	if Mask("") != "" || Mask("pendek") != "••••" || Mask("sk-ant-api03-xyz1234") != "sk-ant…1234" {
		t.Fatal("mask salah")
	}
	ids, err := parseIDs(" 1 ", "2, ,1,3")
	if err != nil || strings.Join(ids, ",") != "1,2,3" {
		t.Fatalf("ids: %v %v", ids, err)
	}
	if _, err := parseIDs("1", "abc"); err == nil {
		t.Fatal("ID non-angka harus ditolak")
	}
}

// Gangguan jaringan tidak boleh dilaporkan sebagai "token salah".
func TestTelegramNetworkErrorNotBlamedOnToken(t *testing.T) {
	f := newFixture(t, setupMode(), nil)
	f.svc.NewTelegram = func(token string) (*channel.Telegram, error) {
		tg, err := channel.NewTelegram(token, nil, slog.Default())
		if err == nil {
			tg.SetAPIBase("http://127.0.0.1:1") // tidak ada server: koneksi ditolak
		}
		return tg, err
	}
	w := f.do(t, "POST", "/api/v1/setup/telegram", `{"token":"`+botToken+`"}`, nil)
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "tidak bisa menghubungi server Telegram") ||
		strings.Contains(w.Body.String(), "ditolak") || strings.Contains(w.Body.String(), "TOKEN_BOT_RAHASIA") {
		t.Fatalf("galat jaringan: %d %s", w.Code, w.Body.String())
	}
	bot := &fakeBot{}
	f2 := newFixture(t, setupMode(), bot)
	w = f2.do(t, "POST", "/api/v1/setup/telegram", `{"token":"7770001234:AAH-salah-salah-salah-salah-salah1"}`, nil)
	if w.Code != 422 || !strings.Contains(w.Body.String(), "Token ditolak Telegram") {
		t.Fatalf("token salah: %d %s", w.Code, w.Body.String())
	}
}

func TestCleanBotTokenAndFormat(t *testing.T) {
	want := "7770001234:AAH-TOKEN_BOT_RAHASIA_abcdefghijklm"
	for _, raw := range []string{want, " " + want + "\n", `"` + want + `"`, "bot" + want, "7770001234:AAH-TOKEN_BOT_\nRAHASIA_abcdefghijklm", "“" + want + "”"} {
		if got := CleanBotToken(raw); got != want || !botTokenRe.MatchString(got) {
			t.Errorf("CleanBotToken(%q) = %q", raw, got)
		}
	}
	f := newFixture(t, setupMode(), nil)
	for _, bad := range []string{"Use this token to access the HTTP API", "7770001234", "7770001234:pendek", "https://t.me/IDNbotAa_bot"} {
		w := f.do(t, "POST", "/api/v1/setup/telegram", `{"token":"`+bad+`"}`, nil)
		if w.Code != 422 || !strings.Contains(w.Body.String(), "Format token tidak dikenali") {
			t.Errorf("%q: %d %s", bad, w.Code, w.Body.String())
		}
	}
}

// Setup awal dengan penyedia bebas: nama, jenis, endpoint, API key, model.
func TestSaveFirstSetupCustomProvider(t *testing.T) {
	f := newFixture(t, setupMode(), nil)
	base := `"telegram_token":"` + botToken + `","owner_id":"4242","monthly_cap_idr":50000`
	ai := func(fields string) string { return `{` + base + `,"ai":{` + fields + `}}` }
	bad := map[string]string{
		"tanpa nama":     ai(`"type":"openai","base_url":"https://openrouter.ai/api/v1","api_key":"k","model":"m","input_price":1,"output_price":2,"currency":"IDR"`),
		"url salah":      ai(`"name":"X","type":"openai","base_url":"openrouter.ai","api_key":"k","model":"m","input_price":1,"output_price":2,"currency":"IDR"`),
		"tanpa key":      ai(`"name":"X","type":"openai","base_url":"https://x.ai/v1","model":"m","input_price":1,"output_price":2,"currency":"IDR"`),
		"tanpa model":    ai(`"name":"X","type":"openai","base_url":"https://x.ai/v1","api_key":"k","input_price":1,"output_price":2,"currency":"IDR"`),
		"usd tanpa kurs": ai(`"name":"X","type":"openai","base_url":"https://x.ai/v1","api_key":"k","model":"m","input_price":1,"output_price":2,"currency":"USD"`),
		"tanpa ai":       `{` + base + `}`,
	}
	for label, body := range bad {
		if w := f.do(t, "POST", "/api/v1/setup/save", body, nil); w.Code != 422 {
			t.Errorf("%s: %d %s", label, w.Code, w.Body.String())
		}
	}
	w := f.do(t, "POST", "/api/v1/setup/save",
		`{`+base+`,"usd_idr":16500,"ai":{"name":"OpenRouter","type":"openai","base_url":"https://openrouter.ai/api/v1/","api_key":"sk-or-1","model":"deepseek/deepseek-chat","input_price":0.3,"output_price":1.2,"currency":"USD"}}`, nil)
	if w.Code != 200 {
		t.Fatalf("simpan: %d %s", w.Code, w.Body.String())
	}
	file, _, err := config.ReadFile(f.path)
	if err != nil || len(file.Providers) != 1 || len(file.Models) != 1 || file.PrimaryProvider != "" || file.USDToIDR != 16500 {
		t.Fatalf("berkas: %+v %v", file, err)
	}
	p, m := file.Providers[0], file.Models[0]
	if p.ID != "openrouter" || p.Name != "OpenRouter" || p.BaseURL != "https://openrouter.ai/api/v1" || p.APIKey != "sk-or-1" {
		t.Fatalf("penyedia: %+v", p)
	}
	if m.Provider != "openrouter" || m.Model != "deepseek/deepseek-chat" || m.Tier != 1 || !m.Enabled || m.Currency != "USD" {
		t.Fatalf("model: %+v", m)
	}
	t.Setenv("IDNBOT_CONFIG_PATH", f.path)
	if cfg, err := config.Load(); err != nil || cfg.NeedsSetup() || len(cfg.Models) != 1 {
		t.Fatalf("muat ulang: %+v %v", cfg, err)
	}
}

// Harga opsional: model tanpa harga tetap bisa disimpan (biaya tidak dihitung).
func TestSaveFirstSetupWithoutPrice(t *testing.T) {
	f := newFixture(t, setupMode(), nil)
	w := f.do(t, "POST", "/api/v1/setup/save", `{"telegram_token":"`+botToken+`","owner_id":"4242","monthly_cap_idr":50000,`+
		`"ai":{"name":"Vikey.ai","type":"openai","base_url":"https://api.vikey.ai/v1","api_key":"vk-1","model":"deepseek flash"}}`, nil)
	if w.Code != 200 {
		t.Fatalf("simpan: %d %s", w.Code, w.Body.String())
	}
	file, _, _ := config.ReadFile(f.path)
	if len(file.Models) != 1 || file.Models[0].InputPrice != 0 || file.Models[0].Currency != "USD" || file.Providers[0].ID != "vikey-ai" {
		t.Fatalf("berkas: %+v", file)
	}
}

func TestProviderSlug(t *testing.T) {
	for in, want := range map[string]string{"Vikey.ai": "vikey-ai", "OpenRouter": "openrouter", "Ollama": "ollama-2", "!": "ai", "Claude": "claude"} {
		if got := providerSlug(in); got != want || !providerIDRe.MatchString(got) {
			t.Errorf("%q → %q, mau %q", in, got, want)
		}
	}
}
