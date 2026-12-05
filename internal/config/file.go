package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// File adalah isi berkas konfigurasi (idnbot.config.json) yang ditulis
// halaman Setup. Berisi rahasia (token bot, API key, token dashboard):
// disimpan dengan izin 0600 dan tidak pernah ditampilkan ulang utuh.
// Environment variable selalu menang atas nilai di berkas ini.
type File struct {
	// Version adalah versi format berkas (lihat ConfigVersion). Berkas lama
	// tanpa kolom ini dianggap versi 0 dan dimigrasikan otomatis.
	Version         int    `json:"config_version"`
	SetupDone       bool   `json:"setup_done"`
	TelegramToken   string `json:"telegram_token,omitempty"`
	TelegramAllow   string `json:"telegram_allow,omitempty"`
	AnthropicAPIKey string `json:"anthropic_api_key,omitempty"`
	VikeyAPIKey     string `json:"vikey_api_key,omitempty"`
	PrimaryProvider string `json:"primary_provider,omitempty"`
	USDToIDR        int    `json:"usd_idr,omitempty"`
	LocalModel      *bool  `json:"local_model,omitempty"`
	MonthlyCapIDR   int    `json:"monthly_cap_idr,omitempty"`
	AuthToken       string `json:"auth_token,omitempty"`
	// Providers dan Models diisi menu Model di dashboard: penyedia
	// tambahan (selain bawaan) dan daftar model per tier beserta harganya.
	// Bila Models berisi model aktif, routing tier memakai daftar ini.
	Providers []ProviderConf `json:"providers,omitempty"`
	Models    []ModelConf    `json:"models,omitempty"`
	// Pengaturan lanjutan dari menu Tools (nil = pakai bawaan).
	MaxSteps       int     `json:"max_steps,omitempty"`
	WebFetch       *bool   `json:"web_fetch,omitempty"`
	WebSearch      *bool   `json:"web_search,omitempty"`
	SearchProvider string  `json:"search_provider,omitempty"`
	SearchKey      string  `json:"search_key,omitempty"` // rahasia
	SearchURL      string  `json:"search_url,omitempty"`
	Embed          *bool   `json:"embed,omitempty"`
	EmbedModel     string  `json:"embed_model,omitempty"`
	EvalCron       *string `json:"eval_cron,omitempty"`
	SkillDraftCron *string `json:"skill_draft_cron,omitempty"`
	SkillDraftTier *int    `json:"skill_draft_tier,omitempty"`
	SkillLearn     string  `json:"skill_learn,omitempty"`
	WeatherCity    string  `json:"weather_city,omitempty"`
	// GitHub (menu Tools). Token rahasia — tidak pernah ditampilkan utuh.
	GitHub      *bool  `json:"github,omitempty"`
	GitHubToken string `json:"github_token,omitempty"`
	// Server MCP (menu Tools).
	MCPServers []MCPServerConf `json:"mcp_servers,omitempty"`
	// Vault Obsidian (menu Tools).
	VaultDir         *string `json:"vault_dir,omitempty"`
	VaultWriteFolder string  `json:"vault_write_folder,omitempty"`
	// Cadangan (Beranda → Data).
	BackupDaily      *bool   `json:"backup_daily,omitempty"`
	BackupCopyDir    *string `json:"backup_copy_dir,omitempty"`
	BackupWithConfig *bool   `json:"backup_with_config,omitempty"`
	// Peringatan kondisi komputer ke Telegram (halaman Sistem).
	MonitorAlerts *bool `json:"monitor_alerts,omitempty"`
	// WhatsApp resmi (Cloud API). Token, verify token, app secret: rahasia.
	WAToken       string `json:"wa_token,omitempty"`
	WAPhoneID     string `json:"wa_phone_id,omitempty"`
	WAVerifyToken string `json:"wa_verify_token,omitempty"`
	WAAppSecret   string `json:"wa_app_secret,omitempty"`
	WAAllow       string `json:"wa_allow,omitempty"`
	// Batas biaya bulanan per pengguna lain (tamu), Rp.
	GuestCapIDR int `json:"guest_cap_idr,omitempty"`
	// Laporan mingguan ke Telegram (halaman Sistem).
	WeeklyReport *bool `json:"weekly_report,omitempty"`
}

// Jenis penyedia model.
const (
	ProviderAnthropic = "anthropic" // Claude (Messages API, SDK resmi)
	ProviderOpenAI    = "openai"    // OpenAI-compatible (OpenRouter, Vikey, DeepSeek, Groq, …)
	ProviderOllama    = "ollama"    // Ollama lokal (gratis, tanpa data keluar)
)

// MCPServerConf adalah satu server MCP (Streamable HTTP).
type MCPServerConf struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	URL   string `json:"url"`
	Token string `json:"token,omitempty"` // rahasia: Authorization Bearer
	// Command: server dijalankan sebagai program lokal (stdio), mis.
	// "npx -y @modelcontextprotocol/server-filesystem /home/saya/Dokumen".
	// Bila diisi, URL diabaikan.
	Command string `json:"command,omitempty"`
	Trusted bool   `json:"trusted"` // true = tool jalan tanpa persetujuan
	Enabled bool   `json:"enabled"`
}

// ProviderConf adalah penyedia model yang didaftarkan pemilik.
type ProviderConf struct {
	ID      string `json:"id"`   // slug unik, mis. "openrouter"
	Name    string `json:"name"` // nama tampilan
	Type    string `json:"type"` // anthropic | openai | ollama
	BaseURL string `json:"base_url,omitempty"`
	APIKey  string `json:"api_key,omitempty"`
}

// ModelConf adalah satu model yang dipakai IDNBot.
type ModelConf struct {
	Provider string `json:"provider"` // ID penyedia (bawaan atau terdaftar)
	Model    string `json:"model"`    // ID model persis seperti di API penyedia
	Tier     int    `json:"tier"`     // 0 ringan/lokal, 1 murah, 2 menengah, 3 kuat, 4 flagship (manual)
	// Harga per 1 juta token. Currency "USD" dikonversi dengan kurs
	// (usd_idr); "IDR" dipakai langsung. 0 = gratis (mis. model lokal).
	InputPrice  float64 `json:"input_price"`
	OutputPrice float64 `json:"output_price"`
	Currency    string  `json:"currency"`
	Enabled     bool    `json:"enabled"`
}

// ConfigVersion adalah versi format berkas konfigurasi yang ditulis program
// ini. Naikkan hanya bila arti/bentuk kolom berubah, lalu tambahkan langkah
// di migrateFile. Kolom baru yang opsional TIDAK perlu menaikkan versi.
const ConfigVersion = 2

// ErrNewerConfig berarti berkas konfigurasi dibuat oleh IDNBot yang lebih baru.
var ErrNewerConfig = errors.New("berkas pengaturan dibuat oleh IDNBot yang lebih baru — perbarui IDNBot dulu")

// migrateFile menaikkan berkas konfigurasi lama ke ConfigVersion. Berkas asli
// disimpan sebagai <path>.v<N>.bak sebelum ditulis ulang. Gagal menulis
// (mis. folder hanya-baca) tidak fatal: konfigurasi tetap dipakai di memori.
func migrateFile(path string, f File) File {
	if f.Version >= ConfigVersion {
		return f
	}
	// v0 → v1: belum ada perubahan bentuk; hanya penanda versi.
	// v1 → v2: rahasia dienkripsi (lihat secret.go). Salinan .bak sengaja
	// TIDAK dibuat karena akan berisi rahasia tanpa enkripsi; untuk kembali ke
	// versi lama pakai cadangan .zip (dibuat sebelum setiap pembaruan).
	f.Version = ConfigVersion
	WriteFile(path, f)
	return f
}

// ConfigPath mengembalikan path berkas konfigurasi.
func ConfigPath() string {
	if v := os.Getenv("IDNBOT_CONFIG_PATH"); v != "" {
		return v
	}
	return "idnbot.config.json"
}

// ReadFile membaca berkas konfigurasi. exists=false bila berkas belum ada.
func ReadFile(path string) (f File, exists bool, err error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return File{}, false, nil
	}
	if err != nil {
		return File{}, false, fmt.Errorf("baca %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return File{}, false, fmt.Errorf("berkas konfigurasi %s rusak: %w", path, err)
	}
	if f.Version > ConfigVersion {
		return f, true, fmt.Errorf("%w (format %d, program ini %d): %s", ErrNewerConfig, f.Version, ConfigVersion, path)
	}
	if err := decryptSecrets(path, &f); err != nil {
		return File{}, true, fmt.Errorf("%s: %w", path, err)
	}
	return f, true, nil
}

// WriteFile menulis berkas konfigurasi secara atomik (berkas sementara +
// rename) dengan izin 0600 — hanya pemilik proses yang dapat membacanya.
func WriteFile(path string, f File) error {
	// Jangan menimpa berkas dari IDNBot yang lebih baru: kolom yang tidak
	// dikenal program ini akan hilang.
	if raw, err := os.ReadFile(path); err == nil {
		var cur struct {
			Version int `json:"config_version"`
		}
		if json.Unmarshal(raw, &cur) == nil && cur.Version > ConfigVersion {
			return fmt.Errorf("%w (format %d)", ErrNewerConfig, cur.Version)
		}
	}
	f.Version = ConfigVersion
	f, err := encryptSecrets(path, f)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".idnbot-config-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func (f File) apply(c *Config) {
	c.SetupDone = f.SetupDone
	setStr := func(dst *string, v string) {
		if v != "" {
			*dst = v
		}
	}
	setStr(&c.TelegramToken, f.TelegramToken)
	setStr(&c.TelegramAllow, f.TelegramAllow)
	setStr(&c.AnthropicAPIKey, f.AnthropicAPIKey)
	setStr(&c.VikeyAPIKey, f.VikeyAPIKey)
	setStr(&c.AuthToken, f.AuthToken)
	switch f.PrimaryProvider {
	case "vikey", "anthropic", "direct":
		c.PrimaryProvider = f.PrimaryProvider
	}
	if f.USDToIDR > 0 {
		c.USDToIDR = f.USDToIDR
	}
	if f.LocalModel != nil {
		c.LocalModel = *f.LocalModel
	}
	if f.MonthlyCapIDR > 0 {
		c.MonthlyCapIDR = f.MonthlyCapIDR
	}
	c.Providers = f.Providers
	c.Models = f.Models
	if f.MaxSteps > 0 {
		c.MaxSteps = f.MaxSteps
	}
	if f.WebFetch != nil {
		c.WebFetchEnabled = *f.WebFetch
	}
	if f.WebSearch != nil {
		c.WebSearch = *f.WebSearch
	}
	setStr(&c.SearchProvider, f.SearchProvider)
	setStr(&c.SearchKey, f.SearchKey)
	setStr(&c.SearchURL, f.SearchURL)
	if f.Embed != nil {
		c.EmbedEnabled = *f.Embed
	}
	setStr(&c.EmbedModel, f.EmbedModel)
	if f.EvalCron != nil {
		c.EvalCron = *f.EvalCron
	}
	if f.SkillDraftCron != nil {
		c.SkillDraftCron = *f.SkillDraftCron
	}
	if f.SkillLearn != "" {
		c.SkillLearn = f.SkillLearn
	}
	if f.WeatherCity != "" {
		c.WeatherCity = f.WeatherCity
	}
	if f.SkillDraftTier != nil {
		c.SkillDraftTier = *f.SkillDraftTier
	}
	c.MCPServers = f.MCPServers
	if f.GitHub != nil {
		c.GitHubEnabled = *f.GitHub
	}
	setStr(&c.GitHubToken, f.GitHubToken)
	if f.VaultDir != nil {
		c.VaultDir = *f.VaultDir
	}
	setStr(&c.VaultWriteFolder, f.VaultWriteFolder)
	if f.BackupDaily != nil {
		c.BackupDaily = *f.BackupDaily
	}
	if f.BackupCopyDir != nil {
		c.BackupCopyDir = *f.BackupCopyDir
	}
	if f.BackupWithConfig != nil {
		c.BackupWithConfig = *f.BackupWithConfig
	}
	if f.MonitorAlerts != nil {
		c.MonitorAlerts = *f.MonitorAlerts
	}
	setStr(&c.WAToken, f.WAToken)
	setStr(&c.WAPhoneID, f.WAPhoneID)
	setStr(&c.WAVerifyToken, f.WAVerifyToken)
	setStr(&c.WAAppSecret, f.WAAppSecret)
	setStr(&c.WAAllow, f.WAAllow)
	if f.GuestCapIDR > 0 {
		c.GuestCapIDR = f.GuestCapIDR
	}
	if f.WeeklyReport != nil {
		c.WeeklyReport = *f.WeeklyReport
	}
}

// EnvLocked mengembalikan nama kolom berkas konfigurasi yang nilainya
// ditimpa environment variable (tidak dapat diubah lewat halaman Setup).
func EnvLocked() []string {
	pairs := [][2]string{
		{"telegram_token", "IDNBOT_TELEGRAM_TOKEN"}, {"telegram_allow", "IDNBOT_TELEGRAM_ALLOW"},
		{"anthropic_api_key", "IDNBOT_ANTHROPIC_API_KEY"}, {"vikey_api_key", "IDNBOT_VIKEY_API_KEY"},
		{"primary_provider", "IDNBOT_PRIMARY_PROVIDER"}, {"usd_idr", "IDNBOT_USD_IDR"},
		{"local_model", "IDNBOT_LOCAL_MODEL"}, {"monthly_cap_idr", "IDNBOT_MONTHLY_CAP"},
		{"auth_token", "IDNBOT_AUTH_TOKEN"},
		{"max_steps", "IDNBOT_MAX_STEPS"}, {"web_fetch", "IDNBOT_WEB_FETCH"}, {"web_search", "IDNBOT_WEB_SEARCH"}, {"search_provider", "IDNBOT_SEARCH_PROVIDER"}, {"search_key", "IDNBOT_SEARCH_KEY"}, {"search_url", "IDNBOT_SEARCH_URL"}, {"embed", "IDNBOT_EMBED"},
		{"embed_model", "IDNBOT_EMBED_MODEL"}, {"eval_cron", "IDNBOT_EVAL_CRON"},
		{"skill_draft_cron", "IDNBOT_SKILL_DRAFT_CRON"}, {"skill_draft_tier", "IDNBOT_SKILL_DRAFT_TIER"}, {"skill_learn", "IDNBOT_SKILL_LEARN"}, {"weather_city", "IDNBOT_WEATHER_CITY"},
		{"github", "IDNBOT_GITHUB"}, {"github_token", "IDNBOT_GITHUB_TOKEN"},
		{"vault_dir", "IDNBOT_VAULT_DIR"}, {"vault_write_folder", "IDNBOT_VAULT_WRITE_FOLDER"},
		{"backup_daily", "IDNBOT_BACKUP_DAILY"}, {"monitor_alerts", "IDNBOT_MONITOR_ALERTS"}, {"weekly_report", "IDNBOT_WEEKLY_REPORT"}, {"guest_cap_idr", "IDNBOT_GUEST_CAP"}, {"wa_token", "IDNBOT_WA_TOKEN"}, {"wa_phone_id", "IDNBOT_WA_PHONE_ID"}, {"wa_verify_token", "IDNBOT_WA_VERIFY_TOKEN"}, {"wa_app_secret", "IDNBOT_WA_APP_SECRET"}, {"wa_allow", "IDNBOT_WA_ALLOW"}, {"backup_copy_dir", "IDNBOT_BACKUP_COPY_DIR"},
	}
	var out []string
	for _, p := range pairs {
		if os.Getenv(p[1]) != "" {
			out = append(out, p[0])
		}
	}
	return out
}
