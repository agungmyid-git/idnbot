// Package config memuat konfigurasi IDNBot dari environment variable.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config adalah konfigurasi runtime IDNBot.
type Config struct {
	// Port HTTP API (bind localhost). Default 47200 — sengaja tidak memakai
	// port umum (8080, 8000, 3000, …) yang sering sudah terpakai aplikasi
	// lain. Bila tidak diatur eksplisit dan port terpakai, IDNBot mencoba
	// port berikutnya (lihat PortExplicit).
	Port int
	// PortExplicit: port diatur lewat IDNBOT_PORT — tidak ada fallback ke
	// port lain (penting di VPS, karena Caddy mengarah ke port ini).
	PortExplicit bool
	// DBPath adalah path berkas SQLite. Default idnbot.db.
	// Nilai ":memory:" memakai database in-memory (untuk test).
	DBPath string
	// LogLevel: debug, info, warn, error. Default info.
	LogLevel string
	// VikeyAPIKey adalah kunci API Vikey.ai (kosong = provider vikey tidak aktif).
	VikeyAPIKey string
	// VikeyBaseURL adalah base URL API Vikey. Default https://api.vikey.ai/v1.
	VikeyBaseURL string
	// DirectAPIKey adalah kunci API langsung (OpenAI-compatible).
	DirectAPIKey string
	// DirectBaseURL adalah base URL API langsung. Default https://api.openai.com/v1.
	DirectBaseURL string
	// AnthropicAPIKey adalah API key Claude dari Claude Console
	// (platform.claude.com). Kosong = provider anthropic tidak aktif.
	// Langganan Claude Pro/Max di claude.ai TIDAK memberi akses API.
	AnthropicAPIKey string
	// PrimaryProvider memilih provider API utama: vikey, anthropic, atau
	// direct. Kosong = provider pertama yang punya API key (urutan: vikey,
	// anthropic, direct). Provider aktif berikutnya menjadi fallback.
	PrimaryProvider string
	// USDToIDR adalah kurs Rp per 1 USD untuk menghitung tarif Claude dari
	// harga resmi USD. 0 = tarif Claude harus diisi lewat IDNBOT_RATES.
	USDToIDR int
	// LocalModel: tier 0 memakai model lokal Ollama (default true).
	// IDNBOT_LOCAL_MODEL=0 → tier 0 memakai model API termurah dan Ollama
	// tidak dipakai untuk chat — untuk server kecil (1 vCPU / 1 GB).
	LocalModel bool
	// OllamaBaseURL adalah base URL Ollama lokal. Default http://localhost:11434.
	OllamaBaseURL string
	// OllamaModel adalah model Ollama tier 0. Default "qwen3:4b".
	OllamaModel string
	// MonthlyCapIDR adalah plafon biaya API bulanan (Rp). Default 100000 (D-014).
	MonthlyCapIDR int
	// TaskCapIDR adalah plafon biaya per task (Rp). Default 500 (provisional).
	TaskCapIDR int
	// ComplexTaskCapIDR adalah plafon biaya tugas kompleks (Rp). Default 1500
	// (O-04, opsi A — keputusan pemilik 23 Nov 2026). Di antara TaskCapIDR
	// dan plafon ini task jalan dengan catatan audit; di atasnya task
	// meminta approval pemilik.
	ComplexTaskCapIDR int
	// RatesJSON adalah tarif model dalam JSON:
	// {"model":{"input_per_1m":1080,"output_per_1m":5400}}.
	// Model tanpa tarif tidak dapat dipakai untuk provider berbayar.
	RatesJSON string
	// TelegramToken adalah token bot Telegram dari @BotFather (rahasia).
	// Kosong = kanal Telegram nonaktif. Kanal utama untuk chat, approval,
	// laporan terjadwal, alert biaya, dan laporan evaluasi.
	TelegramToken string
	// TelegramAllow adalah user ID Telegram (angka, dipisah koma) yang boleh
	// mengobrol. ID pertama = pemilik (tujuan laporan/alert). Kosong = semua
	// pesan diabaikan (kirim /id ke bot untuk melihat user ID).
	TelegramAllow string
	// AuthToken adalah token Bearer untuk dashboard + API. Kosong = tanpa
	// autentikasi (hanya untuk pengembangan lokal; WAJIB diisi di VPS).
	AuthToken string
	// ConfigPath adalah path berkas konfigurasi yang ditulis halaman Setup
	// (IDNBOT_CONFIG_PATH, default idnbot.config.json).
	ConfigPath string
	// SetupDone: halaman Setup pernah diselesaikan (dari berkas konfigurasi).
	SetupDone bool
	// Providers/Models: penyedia tambahan dan daftar model per tier dari
	// menu Model (berkas konfigurasi).
	Providers []ProviderConf
	Models    []ModelConf
	// BackupDir adalah direktori berkas backup SQLite. Default "backups".
	BackupDir string
	// MaxSteps adalah batas pemanggilan model per task (total lintas
	// Resume). Default 10.
	MaxSteps int
	// TeamParallel adalah jumlah agent yang boleh bekerja bersamaan saat
	// pekerjaan dibagi (tool delegate). Default 3.
	TeamParallel int
	// Login dashboard dengan Google/GitHub (OAuth). Aktif bila Client ID dan
	// Secret penyedianya diisi; LoginAllow (email atau nama pengguna GitHub)
	// wajib diisi agar tidak sembarang akun bisa masuk. PublicURL adalah
	// alamat dashboard dari luar (untuk alamat callback), mis.
	// https://bot.contoh.id — kosong = dari alamat yang dibuka di peramban.
	GoogleClientID, GoogleClientSecret string
	GitHubClientID, GitHubClientSecret string
	LoginAllow                         string
	PublicURL                          string
	// WebFetchEnabled mendaftarkan tool web_fetch (IDNBOT_WEB_FETCH=1).
	// Setiap fetch tetap wajib approval pemilik (risiko menengah).
	WebFetchEnabled bool
	// WebSearch mendaftarkan tool web_search (bawaan aktif). SearchProvider:
	// duckduckgo (tanpa key) | brave | tavily | searxng.
	WebSearch      bool
	SearchProvider string
	SearchKey      string
	SearchURL      string
	// SkillsDir adalah direktori skill Markdown tambahan (*.md atau
	// */SKILL.md). Default "skills"; tidak ada = hanya skill bawaan.
	SkillsDir string
	// EmbedEnabled mengaktifkan retrieval memori hybrid (FTS5 + vektor)
	// lewat embedding Ollama lokal (IDNBOT_EMBED=1). Model harus sudah
	// di-pull di Ollama.
	EmbedEnabled bool
	// EmbedModel adalah model embedding Ollama. Default qwen3-embedding:0.6b.
	EmbedModel string
	// EmbedMinSim adalah ambang kemiripan kosinus hasil vektor (0–1).
	// Default 0.5; kalibrasi dengan benchmark memori live.
	EmbedMinSim float64
	// EvalCron adalah jadwal evaluasi REA (cron 5 kolom, mis. "0 2 * * 0"
	// = Minggu 02:00). Kosong = hanya manual via POST /api/v1/evals/run.
	EvalCron string
	// EvalTiers adalah tier yang dievaluasi. Default 0,1,2,3.
	EvalTiers []int
	// SkillDraftCron adalah jadwal penyusunan draf skill otomatis dari pola
	// permintaan (cron 5 kolom). Kosong = hanya manual via API. Draf selalu
	// menunggu persetujuan pemilik.
	SkillDraftCron string
	// SkillDraftTier adalah tier model penyusun draf. Default 2.
	SkillDraftTier int
	// SkillLearn: belajar dari pengalaman setelah tugas yang tidak sepele —
	// "off", "ask" (usulan dikirim untuk disetujui, bawaan), atau "auto"
	// (langsung dipakai, bisa dibatalkan).
	SkillLearn string
	// WeatherCity adalah kota bawaan untuk /cuaca dan tool weather_today.
	WeatherCity string
	// MCPServers adalah server MCP yang tool-nya didaftarkan untuk agen.
	MCPServers []MCPServerConf
	// GitHubEnabled mendaftarkan tool GitHub; GitHubToken (opsional) untuk
	// repositori privat & menulis issue/komentar.
	GitHubEnabled bool
	GitHubToken   string
	// SyraLPEnabled mendaftarkan tool baca-saja Syra LP (IDNBOT_SYRA_LP=1).
	// Token dibaca dari SyraLPTokenFile (JSON {"lpMcpToken":"…"}, izin 600)
	// atau IDNBOT_SYRA_LP_TOKEN; tidak pernah dari model.
	SyraLPEnabled   bool
	SyraLPTokenFile string
	SyraLPToken     string
	// SyraLPScanEvery: interval pekerja pindai tanpa LLM (IDNBOT_SYRA_LP_SCAN_EVERY,
	// mis. "30m"; "0" atau "off" = mati). Bawaan 30 menit, minimum 10 menit.
	SyraLPScanEvery time.Duration
	// FilesDir adalah folder berkas kiriman pemilik (PDF, dll). Default "files".
	FilesDir string
	// VaultDir adalah folder vault Obsidian (kosong = tidak dipakai).
	VaultDir string
	// VaultWriteFolder adalah subfolder vault tempat IDNBot menulis catatan
	// sendiri. Default "IDNBot".
	VaultWriteFolder string
	// UpdateRepo adalah repositori GitHub sumber pembaruan (pemilik/repo).
	// Kosong = bawaan agungmyid-git/idnbot.
	UpdateRepo string
	// UpdateCheck: periksa rilis baru berkala (bawaan aktif).
	UpdateCheck bool
	// BackupDaily membuat cadangan otomatis sekali sehari (bawaan aktif).
	BackupDaily bool
	// BackupCopyDir: folder salinan cadangan tambahan (mis. Google Drive).
	BackupCopyDir string
	// BackupWithConfig: cadangan otomatis ikut menyimpan pengaturan (berisi
	// kunci API). Bawaan mati.
	BackupWithConfig bool
	// MonitorAlerts mengirim peringatan kondisi komputer (disk, RAM, CPU,
	// suhu) ke Telegram. Bawaan aktif.
	MonitorAlerts bool
	// WhatsApp resmi (Cloud API Meta). Aktif bila token, phone ID, app
	// secret, verify token, dan daftar nomor terisi.
	WAToken, WAPhoneID, WAVerifyToken, WAAppSecret, WAAllow string
	// GuestCapIDR adalah batas biaya bulanan per pengguna lain (tamu) di
	// allowlist Telegram. 0 = bawaan (Rp10.000).
	GuestCapIDR int
	// WeeklyReport mengirim laporan mingguan (Senin pagi) ke Telegram.
	// Bawaan aktif; tanpa panggilan model.
	WeeklyReport bool
}

// DefaultPort adalah port bawaan dashboard/API IDNBot.
const DefaultPort = 47200

// Default mengembalikan konfigurasi bawaan.
func Default() Config {
	return Config{
		Port:              DefaultPort,
		DBPath:            "idnbot.db",
		LogLevel:          "info",
		VikeyBaseURL:      "https://api.vikey.ai/v1",
		DirectBaseURL:     "https://api.openai.com/v1",
		OllamaBaseURL:     "http://localhost:11434",
		OllamaModel:       "qwen3:4b",
		LocalModel:        true,
		MonthlyCapIDR:     100000,
		TaskCapIDR:        500,
		ComplexTaskCapIDR: 1500,
		BackupDir:         "backups",
		MaxSteps:          10,
		TeamParallel:      3,
		SkillsDir:         "skills",
		VaultWriteFolder:  "IDNBot",
		FilesDir:          "files",
		UpdateCheck:       true,
		SyraLPScanEvery:   30 * time.Minute,
		BackupDaily:       true,
		MonitorAlerts:     true,
		WebSearch:         true,
		SearchProvider:    "duckduckgo",
		WeeklyReport:      true,
		EmbedModel:        "qwen3-embedding:0.6b",
		EmbedMinSim:       0.5,
		EvalTiers:         []int{0, 1, 2, 3},
		SkillDraftTier:    2,
		SkillLearn:        "ask",
		WeatherCity:       "Jakarta",
	}
}

// Load membaca konfigurasi dari environment variable.
//
// Urutan sumber (yang belakang menang): nilai bawaan → berkas konfigurasi
// (idnbot.config.json, ditulis halaman Setup) → environment variable.
func Load() (Config, error) {
	cfg := Default()
	cfg.ConfigPath = ConfigPath()
	f, exists, err := ReadFile(cfg.ConfigPath)
	if err != nil {
		return Config{}, err
	}
	if exists {
		f = migrateFile(cfg.ConfigPath, f)
		f.apply(&cfg)
	}
	if v := os.Getenv("IDNBOT_PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			return Config{}, fmt.Errorf("IDNBOT_PORT tidak valid: %q", v)
		}
		cfg.Port = p
		cfg.PortExplicit = true
	}
	if v := os.Getenv("IDNBOT_DB_PATH"); v != "" {
		cfg.DBPath = v
	}
	if v := os.Getenv("IDNBOT_LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	if v := os.Getenv("IDNBOT_VIKEY_API_KEY"); v != "" {
		cfg.VikeyAPIKey = v
	}
	if v := os.Getenv("IDNBOT_VIKEY_BASE_URL"); v != "" {
		cfg.VikeyBaseURL = v
	}
	if v := os.Getenv("IDNBOT_DIRECT_API_KEY"); v != "" {
		cfg.DirectAPIKey = v
	}
	if v := os.Getenv("IDNBOT_DIRECT_BASE_URL"); v != "" {
		cfg.DirectBaseURL = v
	}
	if v := os.Getenv("IDNBOT_ANTHROPIC_API_KEY"); v != "" {
		cfg.AnthropicAPIKey = v
	}
	switch v := strings.TrimSpace(os.Getenv("IDNBOT_PRIMARY_PROVIDER")); v {
	case "":
	case "vikey", "anthropic", "direct":
		cfg.PrimaryProvider = v
	default:
		return Config{}, fmt.Errorf("IDNBOT_PRIMARY_PROVIDER tidak valid (vikey/anthropic/direct): %q", v)
	}
	if v := os.Getenv("IDNBOT_USD_IDR"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1000 || n > 1000000 {
			return Config{}, fmt.Errorf("IDNBOT_USD_IDR tidak valid (kurs Rp per USD, mis. 16500): %q", v)
		}
		cfg.USDToIDR = n
	}
	if v := os.Getenv("IDNBOT_LOCAL_MODEL"); v != "" {
		cfg.LocalModel = v != "0"
	}
	if v := os.Getenv("IDNBOT_OLLAMA_BASE_URL"); v != "" {
		cfg.OllamaBaseURL = v
	}
	if v := os.Getenv("IDNBOT_OLLAMA_MODEL"); v != "" {
		cfg.OllamaModel = v
	}
	if v := os.Getenv("IDNBOT_MONTHLY_CAP"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return Config{}, fmt.Errorf("IDNBOT_MONTHLY_CAP tidak valid: %q", v)
		}
		cfg.MonthlyCapIDR = n
	}
	if v := os.Getenv("IDNBOT_TASK_CAP"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return Config{}, fmt.Errorf("IDNBOT_TASK_CAP tidak valid: %q", v)
		}
		cfg.TaskCapIDR = n
	}
	if v := os.Getenv("IDNBOT_COMPLEX_TASK_CAP"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return Config{}, fmt.Errorf("IDNBOT_COMPLEX_TASK_CAP tidak valid: %q", v)
		}
		cfg.ComplexTaskCapIDR = n
	}
	cfg.RatesJSON = os.Getenv("IDNBOT_RATES")
	if v := os.Getenv("IDNBOT_TELEGRAM_TOKEN"); v != "" {
		cfg.TelegramToken = v
	}
	if v := os.Getenv("IDNBOT_TELEGRAM_ALLOW"); v != "" {
		cfg.TelegramAllow = v
	}
	if v := os.Getenv("IDNBOT_AUTH_TOKEN"); v != "" {
		cfg.AuthToken = v
	}
	if v := os.Getenv("IDNBOT_BACKUP_DIR"); v != "" {
		cfg.BackupDir = v
	}
	if v := os.Getenv("IDNBOT_MAX_STEPS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			return Config{}, fmt.Errorf("IDNBOT_MAX_STEPS tidak valid (1–100): %q", v)
		}
		cfg.MaxSteps = n
	}
	if v := os.Getenv("IDNBOT_TEAM_PARALLEL"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 8 {
			return Config{}, fmt.Errorf("IDNBOT_TEAM_PARALLEL tidak valid (1–8): %q", v)
		}
		cfg.TeamParallel = n
	}
	cfg.GoogleClientID = strings.TrimSpace(os.Getenv("IDNBOT_GOOGLE_CLIENT_ID"))
	cfg.GoogleClientSecret = strings.TrimSpace(os.Getenv("IDNBOT_GOOGLE_CLIENT_SECRET"))
	cfg.GitHubClientID = strings.TrimSpace(os.Getenv("IDNBOT_GITHUB_CLIENT_ID"))
	cfg.GitHubClientSecret = strings.TrimSpace(os.Getenv("IDNBOT_GITHUB_CLIENT_SECRET"))
	cfg.LoginAllow = strings.TrimSpace(os.Getenv("IDNBOT_LOGIN_ALLOW"))
	cfg.PublicURL = strings.TrimRight(strings.TrimSpace(os.Getenv("IDNBOT_PUBLIC_URL")), "/")
	for _, p := range [][3]string{{"GOOGLE", cfg.GoogleClientID, cfg.GoogleClientSecret}, {"GITHUB", cfg.GitHubClientID, cfg.GitHubClientSecret}} {
		if (p[1] == "") != (p[2] == "") {
			return Config{}, fmt.Errorf("IDNBOT_%s_CLIENT_ID dan IDNBOT_%s_CLIENT_SECRET harus diisi berdua", p[0], p[0])
		}
	}
	if (cfg.GoogleClientID != "" || cfg.GitHubClientID != "") && cfg.LoginAllow == "" {
		return Config{}, fmt.Errorf("IDNBOT_LOGIN_ALLOW wajib diisi (email atau nama pengguna GitHub yang boleh masuk) bila login Google/GitHub aktif")
	}
	if cfg.PublicURL != "" {
		if u, err := url.Parse(cfg.PublicURL); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return Config{}, fmt.Errorf("IDNBOT_PUBLIC_URL tidak valid (mis. https://bot.contoh.id): %q", cfg.PublicURL)
		}
	}
	if v := os.Getenv("IDNBOT_WEB_FETCH"); v != "" {
		cfg.WebFetchEnabled = v == "1"
	}
	if v := os.Getenv("IDNBOT_WEB_SEARCH"); v != "" {
		cfg.WebSearch = v != "0"
	}
	if v := os.Getenv("IDNBOT_SEARCH_PROVIDER"); v != "" {
		cfg.SearchProvider = v
	}
	if v := os.Getenv("IDNBOT_SEARCH_KEY"); v != "" {
		cfg.SearchKey = v
	}
	if v := os.Getenv("IDNBOT_SEARCH_URL"); v != "" {
		cfg.SearchURL = v
	}
	if v := os.Getenv("IDNBOT_GITHUB_TOKEN"); v != "" {
		cfg.GitHubToken, cfg.GitHubEnabled = v, true
	}
	if v := os.Getenv("IDNBOT_GITHUB"); v != "" {
		cfg.GitHubEnabled = v == "1"
	}
	if v := os.Getenv("IDNBOT_SYRA_LP"); v != "" {
		cfg.SyraLPEnabled = v == "1"
	}
	if v := os.Getenv("IDNBOT_SYRA_LP_TOKEN_FILE"); v != "" {
		cfg.SyraLPTokenFile = v
	}
	if v := os.Getenv("IDNBOT_SYRA_LP_TOKEN"); v != "" {
		cfg.SyraLPToken = v
	}
	if v := strings.TrimSpace(os.Getenv("IDNBOT_SYRA_LP_SCAN_EVERY")); v != "" {
		if v == "0" || strings.EqualFold(v, "off") {
			cfg.SyraLPScanEvery = 0
		} else {
			d, err := time.ParseDuration(v)
			if err != nil || d < 0 {
				return Config{}, fmt.Errorf("IDNBOT_SYRA_LP_SCAN_EVERY tidak valid (mis. 30m, atau 0/off untuk mematikan): %q", v)
			}
			cfg.SyraLPScanEvery = d
		}
	}
	if v := os.Getenv("IDNBOT_MONITOR_ALERTS"); v != "" {
		cfg.MonitorAlerts = v != "0"
	}
	for env, dst := range map[string]*string{"IDNBOT_WA_TOKEN": &cfg.WAToken, "IDNBOT_WA_PHONE_ID": &cfg.WAPhoneID,
		"IDNBOT_WA_VERIFY_TOKEN": &cfg.WAVerifyToken, "IDNBOT_WA_APP_SECRET": &cfg.WAAppSecret, "IDNBOT_WA_ALLOW": &cfg.WAAllow} {
		if v := os.Getenv(env); v != "" {
			*dst = v
		}
	}
	if v := os.Getenv("IDNBOT_GUEST_CAP"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return Config{}, fmt.Errorf("IDNBOT_GUEST_CAP tidak valid (Rp per bulan per pengguna lain): %q", v)
		}
		cfg.GuestCapIDR = n
	}
	if v := os.Getenv("IDNBOT_WEEKLY_REPORT"); v != "" {
		cfg.WeeklyReport = v != "0"
	}
	if v := os.Getenv("IDNBOT_BACKUP_DAILY"); v != "" {
		cfg.BackupDaily = v != "0"
	}
	if v := os.Getenv("IDNBOT_BACKUP_COPY_DIR"); v != "" {
		cfg.BackupCopyDir = v
	}
	if v := os.Getenv("IDNBOT_UPDATE_REPO"); v != "" {
		cfg.UpdateRepo = v
	}
	if v := os.Getenv("IDNBOT_UPDATE_CHECK"); v != "" {
		cfg.UpdateCheck = v != "0"
	}
	if v := os.Getenv("IDNBOT_FILES_DIR"); v != "" {
		cfg.FilesDir = v
	}
	if v := os.Getenv("IDNBOT_VAULT_DIR"); v != "" {
		cfg.VaultDir = v
	}
	if v := os.Getenv("IDNBOT_VAULT_WRITE_FOLDER"); v != "" {
		cfg.VaultWriteFolder = v
	}
	if v := os.Getenv("IDNBOT_SKILLS_DIR"); v != "" {
		cfg.SkillsDir = v
	}
	if v := os.Getenv("IDNBOT_EMBED"); v != "" {
		cfg.EmbedEnabled = v == "1"
	}
	if v := os.Getenv("IDNBOT_EMBED_MODEL"); v != "" {
		cfg.EmbedModel = v
	}
	if v := os.Getenv("IDNBOT_EMBED_MIN_SIM"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 || f > 1 {
			return Config{}, fmt.Errorf("IDNBOT_EMBED_MIN_SIM tidak valid (0–1): %q", v)
		}
		cfg.EmbedMinSim = f
	}
	if v, ok := os.LookupEnv("IDNBOT_EVAL_CRON"); ok && v != "" {
		cfg.EvalCron = strings.TrimSpace(v)
	}
	if v, ok := os.LookupEnv("IDNBOT_SKILL_DRAFT_CRON"); ok && v != "" {
		cfg.SkillDraftCron = strings.TrimSpace(v)
	}
	if v := strings.TrimSpace(os.Getenv("IDNBOT_WEATHER_CITY")); v != "" {
		cfg.WeatherCity = v
	}
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("IDNBOT_SKILL_LEARN"))); v != "" {
		if v != "off" && v != "ask" && v != "auto" {
			return Config{}, fmt.Errorf("IDNBOT_SKILL_LEARN harus off, ask, atau auto: %q", v)
		}
		cfg.SkillLearn = v
	}
	if v := os.Getenv("IDNBOT_SKILL_DRAFT_TIER"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 3 {
			return Config{}, fmt.Errorf("IDNBOT_SKILL_DRAFT_TIER tidak valid (0–3): %q", v)
		}
		cfg.SkillDraftTier = n
	}
	if v := os.Getenv("IDNBOT_EVAL_TIERS"); v != "" {
		var tiers []int
		for _, p := range strings.Split(v, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil || n < 0 || n > 4 {
				return Config{}, fmt.Errorf("IDNBOT_EVAL_TIERS tidak valid (0–4, dipisah koma): %q", v)
			}
			tiers = append(tiers, n)
		}
		cfg.EvalTiers = tiers
	}
	return cfg, nil
}

// NeedsSetup melaporkan apakah IDNBot belum dikonfigurasi sama sekali:
// Setup belum pernah diselesaikan dan tidak ada token Telegram maupun API
// key dari environment. Dalam keadaan ini halaman Setup terbuka (hanya
// dari komputer lokal).
func (c Config) NeedsSetup() bool {
	return !c.SetupDone && c.TelegramToken == "" && c.AnthropicAPIKey == "" &&
		c.VikeyAPIKey == "" && c.DirectAPIKey == ""
}
