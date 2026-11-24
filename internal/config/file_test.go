package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestConfigFileAndEnvPrecedence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "idnbot.config.json")
	t.Setenv("IDNBOT_CONFIG_PATH", path)

	cfg, err := Load()
	if err != nil || !cfg.NeedsSetup() || cfg.ConfigPath != path {
		t.Fatalf("tanpa berkas: needsSetup=%v path=%s err=%v", cfg.NeedsSetup(), cfg.ConfigPath, err)
	}

	off := false
	if err := WriteFile(path, File{
		SetupDone: true, TelegramToken: "111:berkas", TelegramAllow: "42",
		AnthropicAPIKey: "sk-ant-berkas", PrimaryProvider: "anthropic", USDToIDR: 16000,
		LocalModel: &off, MonthlyCapIDR: 75000, AuthToken: "tok-berkas",
	}); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
			t.Fatalf("izin berkas %v, seharusnya 0600", fi.Mode().Perm())
		}
	}
	cfg, err = Load()
	if err != nil || cfg.NeedsSetup() || cfg.TelegramToken != "111:berkas" || cfg.AnthropicAPIKey != "sk-ant-berkas" ||
		cfg.PrimaryProvider != "anthropic" || cfg.USDToIDR != 16000 || cfg.LocalModel || cfg.MonthlyCapIDR != 75000 || cfg.AuthToken != "tok-berkas" {
		t.Fatalf("dari berkas: %+v err=%v", cfg, err)
	}

	// Environment menang atas berkas.
	t.Setenv("IDNBOT_ANTHROPIC_API_KEY", "sk-ant-env")
	t.Setenv("IDNBOT_MONTHLY_CAP", "20000")
	cfg, _ = Load()
	if cfg.AnthropicAPIKey != "sk-ant-env" || cfg.MonthlyCapIDR != 20000 || cfg.TelegramToken != "111:berkas" {
		t.Fatalf("env harus menang: %+v", cfg)
	}
	locked := EnvLocked()
	if len(locked) != 2 || locked[0] != "anthropic_api_key" || locked[1] != "monthly_cap_idr" {
		t.Fatalf("env terkunci: %v", locked)
	}
}

func TestConfigFileCorrupt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rusak.json")
	os.WriteFile(path, []byte("{bukan json"), 0o600)
	t.Setenv("IDNBOT_CONFIG_PATH", path)
	if _, err := Load(); err == nil {
		t.Fatal("berkas rusak harus error, bukan diabaikan diam-diam")
	}
}

func TestNeedsSetupWithEnvOnly(t *testing.T) {
	t.Setenv("IDNBOT_CONFIG_PATH", filepath.Join(t.TempDir(), "x.json"))
	t.Setenv("IDNBOT_TELEGRAM_TOKEN", "1:env")
	cfg, _ := Load()
	if cfg.NeedsSetup() {
		t.Fatal("deployment berbasis env (VPS) tidak boleh masuk mode setup")
	}
}
