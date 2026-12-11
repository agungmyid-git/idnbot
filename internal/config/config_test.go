package config

import (
	"strings"
	"testing"
	"time"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	if cfg.Port != 47200 || cfg.PortExplicit || cfg.DBPath != "idnbot.db" || cfg.LogLevel != "info" {
		t.Fatalf("default tidak sesuai: %+v", cfg)
	}
	if cfg.MonthlyCapIDR != 100000 || cfg.TaskCapIDR != 500 {
		t.Fatalf("plafon default tidak sesuai: %+v", cfg)
	}
	if cfg.VikeyBaseURL != "https://api.vikey.ai/v1" || cfg.OllamaBaseURL != "http://localhost:11434" {
		t.Fatalf("base URL default tidak sesuai: %+v", cfg)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("IDNBOT_PORT", "9090")
	t.Setenv("IDNBOT_DB_PATH", ":memory:")
	t.Setenv("IDNBOT_LOG_LEVEL", "debug")
	t.Setenv("IDNBOT_VIKEY_API_KEY", "vk-test")
	t.Setenv("IDNBOT_MONTHLY_CAP", "50000")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9090 || cfg.DBPath != ":memory:" || cfg.LogLevel != "debug" {
		t.Fatalf("env tidak terbaca: %+v", cfg)
	}
	if cfg.VikeyAPIKey != "vk-test" || cfg.MonthlyCapIDR != 50000 {
		t.Fatalf("env provider/cap tidak terbaca: %+v", cfg)
	}
}

func TestLoadInvalidPort(t *testing.T) {
	t.Setenv("IDNBOT_PORT", "bukan-angka")
	if _, err := Load(); err == nil {
		t.Fatal("port tidak valid seharusnya error")
	}
	t.Setenv("IDNBOT_PORT", "99999")
	if _, err := Load(); err == nil {
		t.Fatal("port di luar rentang seharusnya error")
	}
}

func TestLoadInvalidCap(t *testing.T) {
	t.Setenv("IDNBOT_MONTHLY_CAP", "-5")
	if _, err := Load(); err == nil {
		t.Fatal("cap negatif seharusnya error")
	}
}

func TestMaxStepsAndWebFetch(t *testing.T) {
	if Default().MaxSteps != 10 {
		t.Fatal("default MaxSteps harus 10")
	}
	t.Setenv("IDNBOT_MAX_STEPS", "25")
	t.Setenv("IDNBOT_WEB_FETCH", "1")
	cfg, err := Load()
	if err != nil || cfg.MaxSteps != 25 || !cfg.WebFetchEnabled {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
	for _, bad := range []string{"0", "101", "abc"} {
		t.Setenv("IDNBOT_MAX_STEPS", bad)
		if _, err := Load(); err == nil {
			t.Fatalf("IDNBOT_MAX_STEPS=%q seharusnya ditolak", bad)
		}
	}
}

func TestEmbedConfig(t *testing.T) {
	d := Default()
	if d.EmbedEnabled || d.EmbedModel != "qwen3-embedding:0.6b" || d.EmbedMinSim != 0.5 {
		t.Fatalf("default embed: %+v", d)
	}
	t.Setenv("IDNBOT_EMBED", "1")
	t.Setenv("IDNBOT_EMBED_MODEL", "nomic-embed-text")
	t.Setenv("IDNBOT_EMBED_MIN_SIM", "0.4")
	cfg, err := Load()
	if err != nil || !cfg.EmbedEnabled || cfg.EmbedModel != "nomic-embed-text" || cfg.EmbedMinSim != 0.4 {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
	t.Setenv("IDNBOT_EMBED_MIN_SIM", "2")
	if _, err := Load(); err == nil {
		t.Fatal("ambang >1 harus ditolak")
	}
}

func TestEvalConfig(t *testing.T) {
	if len(Default().EvalTiers) != 4 || Default().EvalCron != "" {
		t.Fatal("default evaluasi salah")
	}
	t.Setenv("IDNBOT_EVAL_CRON", "0 2 * * 0")
	t.Setenv("IDNBOT_EVAL_TIERS", "1, 2")
	cfg, err := Load()
	if err != nil || cfg.EvalCron != "0 2 * * 0" || len(cfg.EvalTiers) != 2 || cfg.EvalTiers[1] != 2 {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
	t.Setenv("IDNBOT_EVAL_TIERS", "1,9")
	if _, err := Load(); err == nil {
		t.Fatal("tier 9 harus ditolak")
	}
}

func TestTelegramConfig(t *testing.T) {
	t.Setenv("IDNBOT_TELEGRAM_TOKEN", "123:abc")
	t.Setenv("IDNBOT_TELEGRAM_ALLOW", "111,222")
	cfg, err := Load()
	if err != nil || cfg.TelegramToken != "123:abc" || cfg.TelegramAllow != "111,222" {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
}

func TestSkillDraftConfig(t *testing.T) {
	if Default().SkillDraftTier != 2 || Default().SkillDraftCron != "" {
		t.Fatal("default draf skill salah")
	}
	t.Setenv("IDNBOT_SKILL_DRAFT_CRON", "0 3 * * 1")
	t.Setenv("IDNBOT_SKILL_DRAFT_TIER", "1")
	cfg, err := Load()
	if err != nil || cfg.SkillDraftCron != "0 3 * * 1" || cfg.SkillDraftTier != 1 {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
	t.Setenv("IDNBOT_SKILL_DRAFT_TIER", "4")
	if _, err := Load(); err == nil {
		t.Fatal("tier 4 (flagship) tidak boleh untuk draf otomatis")
	}
}

func TestProviderConfig(t *testing.T) {
	d := Default()
	if !d.LocalModel || d.PrimaryProvider != "" || d.USDToIDR != 0 {
		t.Fatalf("default provider: %+v", d)
	}
	t.Setenv("IDNBOT_ANTHROPIC_API_KEY", "sk-ant-uji")
	t.Setenv("IDNBOT_PRIMARY_PROVIDER", "anthropic")
	t.Setenv("IDNBOT_USD_IDR", "16500")
	t.Setenv("IDNBOT_LOCAL_MODEL", "0")
	cfg, err := Load()
	if err != nil || cfg.AnthropicAPIKey != "sk-ant-uji" || cfg.PrimaryProvider != "anthropic" || cfg.USDToIDR != 16500 || cfg.LocalModel {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
	t.Setenv("IDNBOT_PRIMARY_PROVIDER", "openai")
	if _, err := Load(); err == nil {
		t.Fatal("provider tak dikenal harus ditolak")
	}
	t.Setenv("IDNBOT_PRIMARY_PROVIDER", "")
	t.Setenv("IDNBOT_USD_IDR", "16,5")
	if _, err := Load(); err == nil {
		t.Fatal("kurs tidak valid harus ditolak")
	}
}

func TestPortExplicit(t *testing.T) {
	t.Setenv("IDNBOT_PORT", "47200")
	cfg, err := Load()
	if err != nil || cfg.Port != 47200 || !cfg.PortExplicit {
		t.Fatalf("port eksplisit: %+v %v", cfg.Port, err)
	}
}

func TestSyraLPScanEvery(t *testing.T) {
	c, err := Load()
	if err != nil || c.SyraLPScanEvery != 30*time.Minute {
		t.Fatalf("bawaan harus 30 menit: %v %v", c.SyraLPScanEvery, err)
	}
	for in, want := range map[string]time.Duration{"15m": 15 * time.Minute, "1h": time.Hour, "0": 0, "off": 0, "OFF": 0} {
		t.Setenv("IDNBOT_SYRA_LP_SCAN_EVERY", in)
		c, err := Load()
		if err != nil || c.SyraLPScanEvery != want {
			t.Errorf("%q → %v (err %v), ingin %v", in, c.SyraLPScanEvery, err, want)
		}
	}
	for _, bad := range []string{"abc", "-5m", "30"} {
		t.Setenv("IDNBOT_SYRA_LP_SCAN_EVERY", bad)
		if _, err := Load(); err == nil {
			t.Errorf("%q harus ditolak", bad)
		}
	}
}

func TestLoadOAuth(t *testing.T) {
	t.Setenv("IDNBOT_GITHUB_CLIENT_ID", "cid")
	t.Setenv("IDNBOT_GITHUB_CLIENT_SECRET", "rahasia")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "IDNBOT_LOGIN_ALLOW") {
		t.Fatalf("tanpa daftar izin harus gagal: %v", err)
	}
	t.Setenv("IDNBOT_LOGIN_ALLOW", "octocat")
	t.Setenv("IDNBOT_PUBLIC_URL", "https://bot.contoh.id/")
	cfg, err := Load()
	if err != nil || cfg.GitHubClientID != "cid" || cfg.PublicURL != "https://bot.contoh.id" || cfg.LoginAllow != "octocat" {
		t.Fatalf("%v %+v", err, cfg)
	}
	t.Setenv("IDNBOT_PUBLIC_URL", "bot.contoh.id")
	if _, err := Load(); err == nil {
		t.Fatal("PUBLIC_URL tanpa skema harus gagal")
	}
	t.Setenv("IDNBOT_PUBLIC_URL", "")
	t.Setenv("IDNBOT_GOOGLE_CLIENT_SECRET", "s")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "GOOGLE") {
		t.Fatalf("secret tanpa ID harus gagal: %v", err)
	}
}
