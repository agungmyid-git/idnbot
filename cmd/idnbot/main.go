// Command idnbot adalah entrypoint IDNBot Core (satu proses, ADR-001).
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/agungmyid-git/idnbot"
	"github.com/agungmyid-git/idnbot/internal/auth"
	"github.com/agungmyid-git/idnbot/internal/backup"
	"github.com/agungmyid-git/idnbot/internal/files"
	"github.com/agungmyid-git/idnbot/internal/ghub"
	"github.com/agungmyid-git/idnbot/internal/i18n"
	"github.com/agungmyid-git/idnbot/internal/mcp"
	"github.com/agungmyid-git/idnbot/internal/memx"
	"github.com/agungmyid-git/idnbot/internal/syralp"
	"github.com/agungmyid-git/idnbot/internal/update"
	"github.com/agungmyid-git/idnbot/internal/vault"
	"github.com/agungmyid-git/idnbot/internal/version"
	"github.com/agungmyid-git/idnbot/internal/weather"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/api"
	"github.com/agungmyid-git/idnbot/internal/channel"
	"github.com/agungmyid-git/idnbot/internal/config"
	"github.com/agungmyid-git/idnbot/internal/eval"
	"github.com/agungmyid-git/idnbot/internal/evolve"
	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/mission"
	"github.com/agungmyid-git/idnbot/internal/netx"
	"github.com/agungmyid-git/idnbot/internal/oauth"
	"github.com/agungmyid-git/idnbot/internal/observability"
	"github.com/agungmyid-git/idnbot/internal/report"
	"github.com/agungmyid-git/idnbot/internal/scheduler"
	"github.com/agungmyid-git/idnbot/internal/service"
	"github.com/agungmyid-git/idnbot/internal/setup"
	"github.com/agungmyid-git/idnbot/internal/skills"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/sysmon"
	"github.com/agungmyid-git/idnbot/internal/tidy"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

func main() {
	// `idnbot install | uninstall | service`: layanan systemd (Linux/STB).
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install":
			fs := flag.NewFlagSet("install", flag.ExitOnError)
			o := service.Options{}
			fs.StringVar(&o.Dir, "dir", "", "folder pemasangan (bawaan /opt/idnbot, atau folder pemasangan lama)")
			fs.StringVar(&o.Data, "data", "", "folder data (bawaan <dir>/data, atau data pemasangan lama)")
			fs.StringVar(&o.User, "user", "", "pengguna sistem yang menjalankan IDNBot (bawaan idnbot)")
			fs.IntVar(&o.Port, "port", 0, "port dashboard (bawaan 47200)")
			fs.BoolVar(&o.DryRun, "dry-run", false, "tampilkan langkah tanpa mengubah sistem")
			fs.Parse(os.Args[2:])
			if err := service.Install(o); err != nil {
				fmt.Fprintln(os.Stderr, "idnbot install:", err)
				os.Exit(1)
			}
			return
		case "uninstall":
			if err := service.Uninstall(os.Stdout, len(os.Args) > 2 && os.Args[2] == "--dry-run"); err != nil {
				fmt.Fprintln(os.Stderr, "idnbot uninstall:", err)
				os.Exit(1)
			}
			return
		case "service":
			service.Status(os.Stdout)
			return
		case "version", "--version", "-v":
			fmt.Println("IDNBot", version.String(), version.Commit())
			return
		}
	}
	// `idnbot diag`: diagnosis koneksi ke Telegram dan API model.
	if len(os.Args) > 1 && os.Args[1] == "diag" {
		if os.Getenv("IDNBOT_IPV4") == "1" {
			netx.ForceIPv4()
		}
		netx.Diagnose(os.Stdout, []string{"api.telegram.org", "api.anthropic.com"})
		// Uji verifikasi token persis seperti halaman Setup, bila token
		// tersedia (IDNBOT_TELEGRAM_TOKEN atau berkas konfigurasi).
		if cfg, err := config.Load(); err == nil && cfg.TelegramToken != "" {
			netx.TraceTelegramVerify(os.Stdout, "https://api.telegram.org", cfg.TelegramToken,
				&http.Client{Transport: channel.HTTP1Transport()}, "HTTP/1.1 (yang dipakai IDNBot)")
			netx.TraceTelegramVerify(os.Stdout, "https://api.telegram.org", cfg.TelegramToken,
				http.DefaultClient, "HTTP/2 (pembanding)")
		} else {
			fmt.Println("\n(Uji verifikasi token dilewati — isi dulu: $env:IDNBOT_TELEGRAM_TOKEN = \"<token>\")")
		}
		return
	}
	// IDNBOT_IPV4=1: semua koneksi keluar lewat IPv4 (jaringan dengan IPv6
	// yang macet).
	if os.Getenv("IDNBOT_IPV4") == "1" {
		netx.ForceIPv4()
	}
	// `idnbot open` (dipakai shortcut Desktop): buka dashboard di browser.
	openDashboard := len(os.Args) > 1 && os.Args[1] == "open"

	// Satu IDNBot saja per komputer: bila sudah berjalan, cukup buka
	// dashboard-nya (dua bot dengan token yang sama saling bentrok di
	// Telegram).
	// Setelah pembaruan, proses lama masih menutup diri sebentar: tunggu
	// sampai port-nya bebas, jangan dianggap instance ganda.
	relaunched := os.Getenv("IDNBOT_RELAUNCHED") == "1"
	os.Unsetenv("IDNBOT_RELAUNCHED")
	update.Cleanup("")
	if cfg, err := config.Load(); err == nil {
		if relaunched {
			for i := 0; i < 30; i++ {
				if _, ok := runningInstance(cfg.Port, true); !ok {
					break
				}
				time.Sleep(500 * time.Millisecond)
			}
		} else if url, ok := runningInstance(cfg.Port, cfg.PortExplicit); ok {
			openBrowser(url)
			return
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// RAM tetap kecil: batas lunak + kembalikan memori kerja yang menganggur.
	memx.Setup(30 * time.Second)
	// IDNBot memuat ulang dirinya sendiri (tanpa restart proses) setelah
	// konfigurasi disimpan lewat halaman Setup/Pengaturan.
	for first := true; ; first = false {
		err := run(ctx, first, first && openDashboard, stop)
		if errors.Is(err, setup.ErrRestart) && ctx.Err() == nil {
			continue
		}
		if errors.Is(err, errRelaunch) {
			if rerr := relaunch(); rerr != nil {
				fatal(fmt.Errorf("program baru sudah terpasang, tetapi gagal dijalankan — jalankan IDNBot lagi secara manual: %w", rerr))
			}
			return
		}
		if err != nil {
			fatal(err)
		}
		return
	}
}

// fatal melaporkan galat fatal ke stderr, dan juga ke berkas log bila
// IDNBot berjalan tanpa terminal (agar penyebab berhenti tetap terbaca).
func fatal(err error) {
	fmt.Fprintln(os.Stderr, "idnbot:", err)
	if !observability.StdoutUsable() {
		fmt.Fprintf(observability.LogOutput(), "{\"time\":%q,\"level\":\"ERROR\",\"msg\":\"idnbot berhenti karena galat\",\"error\":%q}\n",
			time.Now().Format(time.RFC3339), err.Error())
	}
	os.Exit(1)
}

// runningInstance mencari IDNBot yang sudah berjalan di port bawaan (dan
// port cadangannya) lewat /healthz. Mengembalikan URL dashboard-nya.
func runningInstance(port int, explicit bool) (string, bool) {
	tries := 20
	if explicit {
		tries = 1
	}
	client := &http.Client{Timeout: 700 * time.Millisecond}
	for i := 0; i < tries; i++ {
		base := fmt.Sprintf("http://127.0.0.1:%d", port+i)
		resp, err := client.Get(base + "/healthz")
		if err != nil {
			continue
		}
		var h struct {
			App string `json:"app"`
		}
		json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&h)
		resp.Body.Close()
		if h.App == "idnbot" {
			return fmt.Sprintf("http://localhost:%d/", port+i), true
		}
	}
	return "", false
}

func run(parent context.Context, firstRun, openDashboard bool, quit func()) error {
	ctx, cancelRun := context.WithCancel(parent)
	defer cancelRun()
	var restartRequested, relaunchRequested atomic.Bool
	requestRestart := func() {
		restartRequested.Store(true)
		cancelRun()
	}
	requestRelaunch := func() {
		relaunchRequested.Store(true)
		cancelRun()
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := observability.NewLogger(cfg.LogLevel)
	// Rahasia IDNBot sendiri selalu disamarkan sebelum teks dikirim ke model.
	secrets := []string{cfg.TelegramToken, cfg.AnthropicAPIKey, cfg.VikeyAPIKey, cfg.DirectAPIKey, cfg.AuthToken, cfg.GitHubToken, cfg.SearchKey, cfg.WAToken, cfg.WAAppSecret, cfg.WAVerifyToken}
	for _, p := range cfg.Providers {
		secrets = append(secrets, p.APIKey)
	}
	for _, m := range cfg.MCPServers {
		secrets = append(secrets, m.Token)
	}
	gateway.SetSecrets(secrets)

	// Pemulihan cadangan yang disiapkan dari dashboard dipasang di sini,
	// saat database belum dibuka (cadangan pengaman dibuat lebih dulu).
	bkPaths := backup.Paths{DB: cfg.DBPath, Config: cfg.ConfigPath, Skills: cfg.SkillsDir, Backups: cfg.BackupDir, CopyDir: cfg.BackupCopyDir}
	restored, rerr := backup.ApplyPending(bkPaths, version.Number)
	if rerr != nil {
		log.Error("pemulihan cadangan gagal — data sekarang tetap dipakai", "error", rerr)
		os.RemoveAll(backup.PendingDir(bkPaths))
	} else if restored.Applied {
		log.Info("cadangan dipulihkan", "dari", restored.From, "cadangan_pengaman", restored.Safety, "pengaturan", restored.Config)
		if restored.Config {
			if c2, err := config.Load(); err == nil {
				cfg = c2
			}
		}
	}

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("buka database: %w", err)
	}
	defer st.Close()

	if restored.Applied {
		st.AddAuditEntry("owner", "data:restore", restored.From, "pengaman: "+restored.Safety, "")
	}
	// Cadangan otomatis harian (diperiksa tiap jam; dibuat bila yang
	// terakhir lebih dari ±24 jam lalu), disalin ke folder tambahan bila diisi.
	if cfg.BackupDaily {
		go func() {
			t := time.NewTimer(2 * time.Minute)
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
				}
				if backup.Due(bkPaths.Backups, time.Now()) {
					if info, err := backup.Create(st, bkPaths, version.Number, cfg.BackupWithConfig, "otomatis"); err != nil {
						log.Error("cadangan otomatis gagal", "error", err)
					} else {
						log.Info("cadangan otomatis dibuat", "nama", info.Name, "ukuran", info.SizeBytes)
					}
				}
				t.Reset(time.Hour)
			}
		}()
	}

	// Pulihkan task yang terhenti restart (FR-016).
	if n, err := st.RecoverInterruptedTasks(); err != nil {
		log.Error("gagal memulihkan task terhenti", "error", err)
	} else if n > 0 {
		log.Info("task terhenti restart ditutup sebagai gagal", "count", n)
	}

	// Gateway: mock selalu ada; Ollama lokal bila IDNBOT_LOCAL_MODEL≠0;
	// provider API (Vikey, Anthropic, direct) hanya bila API key diisi.
	reg := gateway.NewRegistry()
	if err := reg.Register(gateway.MockProvider{}); err != nil {
		return err
	}
	if cfg.LocalModel {
		if err := reg.Register(gateway.NewOllamaClient(cfg.OllamaBaseURL)); err != nil {
			return err
		}
	}
	var apiProviders []string
	if cfg.VikeyAPIKey != "" {
		if err := reg.Register(gateway.NewOpenAICompatibleClient("vikey", cfg.VikeyBaseURL, cfg.VikeyAPIKey)); err != nil {
			return err
		}
		apiProviders = append(apiProviders, "vikey")
	}
	if cfg.AnthropicAPIKey != "" {
		if err := reg.Register(gateway.NewAnthropicClient(cfg.AnthropicAPIKey)); err != nil {
			return err
		}
		apiProviders = append(apiProviders, "anthropic")
	}
	if cfg.DirectAPIKey != "" {
		if err := reg.Register(gateway.NewOpenAICompatibleClient("direct", cfg.DirectBaseURL, cfg.DirectAPIKey)); err != nil {
			return err
		}
		apiProviders = append(apiProviders, "direct")
	}
	if cfg.PrimaryProvider != "" {
		idx := slices.Index(apiProviders, cfg.PrimaryProvider)
		if idx < 0 {
			return fmt.Errorf("IDNBOT_PRIMARY_PROVIDER=%s tetapi API key provider itu kosong", cfg.PrimaryProvider)
		}
		apiProviders = append([]string{cfg.PrimaryProvider}, slices.Delete(slices.Clone(apiProviders), idx, idx+1)...)
	}
	if len(apiProviders) == 0 && !cfg.LocalModel {
		log.Warn("tidak ada provider API dan model lokal dimatikan — semua jawaban memakai mock-local (mode terdegradasi)")
	}
	rates := gateway.ClaudeRates(cfg.USDToIDR)
	explicit, err := gateway.ParseRates(cfg.RatesJSON)
	if err != nil {
		return err
	}
	for model, r := range explicit {
		rates[model] = r // IDNBOT_RATES selalu menang atas tarif turunan kurs
	}
	if cfg.AnthropicAPIKey != "" && cfg.USDToIDR == 0 {
		log.Warn("provider anthropic aktif tanpa IDNBOT_USD_IDR — panggilan Claude ditolak kecuali tarifnya ada di IDNBOT_RATES")
	}
	// Penyedia tambahan dari menu Model.
	var localProviders []string
	for _, p := range cfg.Providers {
		var prov gateway.Provider
		switch p.Type {
		case config.ProviderAnthropic:
			var opts []option.RequestOption
			if p.BaseURL != "" {
				opts = append(opts, option.WithBaseURL(p.BaseURL))
			}
			prov = gateway.NewAnthropicClientNamed(p.ID, p.APIKey, opts...)
		case config.ProviderOllama:
			prov = gateway.NewOllamaClientNamed(p.ID, p.BaseURL)
			localProviders = append(localProviders, p.ID)
		case config.ProviderOpenAI:
			prov = gateway.NewOpenAICompatibleClient(p.ID, p.BaseURL, p.APIKey)
		default:
			log.Warn("penyedia dengan jenis tak dikenal dilewati", "id", p.ID, "jenis", p.Type)
			continue
		}
		if err := reg.Register(prov); err != nil {
			log.Warn("penyedia dilewati", "id", p.ID, "error", err)
		}
	}
	// Daftar model dari menu Model (bila ada model aktif) menentukan route
	// tier dan tarifnya; selain itu route bawaan dari provider aktif.
	var entries []gateway.ModelEntry
	var priced []gateway.PricedModel
	for _, m := range cfg.Models {
		if !m.Enabled {
			continue
		}
		entries = append(entries, gateway.ModelEntry{Provider: m.Provider, Model: m.Model, Tier: m.Tier})
		priced = append(priced, gateway.PricedModel{Model: m.Model, InputPrice: m.InputPrice, OutputPrice: m.OutputPrice, Currency: m.Currency})
		if m.Provider == "ollama" && !cfg.LocalModel {
			if _, err := reg.Get("ollama"); err != nil {
				reg.Register(gateway.NewOllamaClient(cfg.OllamaBaseURL))
			}
		}
	}
	routes, sources := gateway.BuildRoutesFromModels(entries)
	if routes == nil {
		routes = gateway.BuildRoutes(gateway.RouteOptions{
			LocalModel: cfg.LocalModel, OllamaModel: cfg.OllamaModel, Providers: apiProviders,
		})
		log.Info("provider model (bawaan)", "api", apiProviders, "model_lokal", cfg.LocalModel,
			"tier1", routes[1].Provider+"/"+routes[1].Model, "tier3", routes[3].Provider+"/"+routes[3].Model)
	} else {
		for model, r := range gateway.ModelRates(priced, cfg.USDToIDR) {
			if _, explicitRate := explicit[model]; !explicitRate {
				rates[model] = r
			}
		}
		for _, src := range sources {
			log.Info("route tier (menu Model)", "tier", src.Tier, "model", src.Primary, "cadangan", src.Fallback, "dari_tier", src.From)
		}
	}
	// Model berbayar tanpa harga: biayanya tercatat Rp0 dan tidak terkena
	// plafon — ditandai di dashboard agar pemilik tahu.
	var unpriced []string
	for _, m := range cfg.Models {
		if !m.Enabled || m.Provider == "ollama" || slices.Contains(localProviders, m.Provider) {
			continue
		}
		if r, ok := rates[m.Model]; !ok || (r.InputPer1M == 0 && r.OutputPer1M == 0) {
			if !strings.HasSuffix(m.Model, ":free") {
				unpriced = append(unpriced, m.Model)
			}
		}
	}
	if len(unpriced) > 0 {
		log.Warn("model tanpa harga: biayanya tidak dihitung dan tidak terkena plafon bulanan", "model", unpriced)
	}
	gw := gateway.NewGateway(reg, routes, rates, st, log)
	for _, id := range localProviders {
		gw.MarkLocal(id)
	}
	gw.MonthlyCapIDR = cfg.MonthlyCapIDR

	toolReg := tools.NewRegistry()
	if err := tools.RegisterBuiltins(toolReg); err != nil {
		return err
	}
	mem := memory.New(st)
	if cfg.EmbedEnabled {
		mem.SetEmbedder(gateway.NewOllamaEmbedder(cfg.OllamaBaseURL, cfg.EmbedModel), cfg.EmbedMinSim, log)
		log.Info("retrieval memori hybrid aktif", "model", cfg.EmbedModel, "ambang", cfg.EmbedMinSim)
	}
	if err := tools.RegisterMemoryTools(toolReg, mem); err != nil {
		return err
	}
	// Berkas kiriman pemilik (PDF, TXT, MD, CSV) dan tool pembacanya.
	fileStore := files.NewStore(cfg.FilesDir)
	if err := tools.RegisterChatTools(toolReg, st); err != nil {
		return err
	}
	if err := tools.RegisterScheduleTools(toolReg, st, tools.ScheduleFuncs{
		Resolve: func(when, cron string) (string, time.Time, error) {
			if strings.TrimSpace(when) != "" {
				c, err := scheduler.ParseNatural(when)
				if err != nil {
					return "", time.Time{}, err
				}
				cron = c
			}
			next, err := scheduler.NextRun(cron, scheduler.Now())
			return cron, next, err
		},
		Describe: func(c string) string { return scheduler.Describe(c, "id") },
		Max:      50,
	}); err != nil {
		return err
	}
	if err := tools.RegisterFileTools(toolReg, fileStore); err != nil {
		return err
	}
	// GitHub: baca issue/PR/berkas; tulis issue/komentar dengan persetujuan.
	if cfg.GitHubEnabled {
		tools.SetGitHubHomeRepo(cfg.UpdateRepo)
		if err := tools.RegisterGitHubTools(toolReg, ghub.New(cfg.GitHubToken)); err != nil {
			return err
		}
	}
	// Syra LP: tool BACA-SAJA (daftar izin dikunci di package syralp).
	var syraClient *syralp.Client
	if cfg.SyraLPEnabled {
		tf := cfg.SyraLPTokenFile
		if tf == "" {
			if home, err := os.UserHomeDir(); err == nil {
				tf = filepath.Join(home, ".config", "syra-lp", "session.json")
			}
		}
		syraClient = syralp.New(tf, cfg.SyraLPToken)
		if err := tools.RegisterSyraLPTools(toolReg, syraClient); err != nil {
			return err
		}
		// Ringkasan harian: gabungan pindai yang dipanggil lewat tool (tool_calls)
		// dan pindai pekerja tanpa LLM (syra_lp_scans), urut waktu.
		if err := tools.RegisterSyraLPDaily(toolReg, func(since time.Time) ([]syralp.Run, error) {
			recs, err := st.ToolCallsSince("syra_lp_scan", since)
			if err != nil {
				return nil, err
			}
			scans, err := st.SyraLPScansSince(since)
			if err != nil {
				return nil, err
			}
			runs := make([]syralp.Run, 0, len(recs)+len(scans))
			for _, r := range recs {
				runs = append(runs, syralp.Run{At: r.CreatedAt, Output: r.Output, Failed: r.Status != "completed"})
			}
			for _, r := range scans {
				runs = append(runs, syralp.Run{At: r.At, Output: r.Report, Failed: !r.OK})
			}
			sort.SliceStable(runs, func(i, j int) bool { return runs[i].At.Before(runs[j].At) })
			return runs, nil
		}, scheduler.Location, func(since time.Time) ([]syralp.TrackRow, error) {
			rows, err := st.SyraLPTrackRows(since)
			if err != nil {
				return nil, err
			}
			out := make([]syralp.TrackRow, 0, len(rows))
			for _, r := range rows {
				tr := syralp.TrackRow{ID: r.ID, PoolName: r.PoolName, Profile: r.Profile, Flagged: r.Flags != "",
					FirstSeen: r.FirstSeen, EntryPrice: r.EntryPrice, Bins: r.Bins}
				for _, sn := range r.Snaps {
					tr.Snaps = append(tr.Snaps, syralp.TrackSnap{HorizonMin: sn.HorizonMin, Price: sn.Price, Liquid: sn.Liquid})
				}
				out = append(out, tr)
			}
			return out, nil
		}); err != nil {
			return err
		}
	}
	// Server MCP: tool dari server didaftarkan saat mulai (paralel, maks 20 dtk).
	mcpEnvVars := mcpEnv(filepath.Dir(cfg.DBPath))
	mcpStatus := connectMCP(ctx, cfg.MCPServers, mcpEnvVars, toolReg, log)
	// Vault Obsidian sebagai memori terstruktur (opsional, menu Tools).
	var vlt *vault.Vault
	if cfg.VaultDir != "" {
		if v, err := vault.New(st.DB, cfg.VaultDir, cfg.VaultWriteFolder); err != nil {
			log.Warn("vault Obsidian tidak dipakai", "folder", cfg.VaultDir, "error", err)
		} else if err := tools.RegisterVaultTools(toolReg, v); err != nil {
			return err
		} else {
			vlt = v
			// Log pengembangan: catat rilis yang sedang berjalan ke vault
			// (sekali per versi) beserta riwayat lengkapnya.
			if ok, err := v.WriteRelease(version.Number, idnbot.ReleaseNotes(version.Number), idnbot.Changelog); err != nil {
				log.Warn("gagal mencatat rilis ke vault", "error", err)
			} else if ok {
				log.Info("rilis dicatat ke vault", "versi", version.Number)
			}
			go func() {
				// Indeks awal di latar, lalu pindai ulang berkala (hanya
				// catatan yang berubah yang dibaca ulang).
				for {
					start := time.Now()
					n, err := v.Scan()
					if err != nil {
						log.Warn("pindai vault gagal", "error", err)
					} else if n > 0 {
						log.Info("vault Obsidian diindeks", "berubah", n, "catatan", v.Status().Notes, "durasi", time.Since(start).Round(time.Millisecond))
					}
					select {
					case <-ctx.Done():
						return
					case <-time.After(2 * time.Minute):
					}
				}
			}()
		}
	}
	// Cuaca hari ini (Open-Meteo, tanpa API key): tool weather_today dan
	// perintah /cuaca di Telegram/WhatsApp (dijawab langsung tanpa model).
	weatherClient := weather.New()
	weatherCity := func() string { return cfg.WeatherCity }
	weatherFor := func(ctx context.Context, city string) (string, error) {
		if city == "" {
			city = weatherCity()
		}
		return weatherClient.Today(ctx, city)
	}
	if err := tools.RegisterWeatherTool(toolReg, weatherClient.Today, weatherCity); err != nil {
		return err
	}
	if cfg.WebSearch {
		if err := toolReg.Register(tools.NewWebSearchTool(tools.SearchConfig{Provider: cfg.SearchProvider, Key: cfg.SearchKey, URL: cfg.SearchURL})); err != nil {
			return err
		}
	}
	if cfg.WebFetchEnabled {
		if err := toolReg.Register(tools.NewWebFetchTool()); err != nil {
			return err
		}
	}
	ex := tools.NewExecutor(st, toolReg, log)
	loop := agent.NewLoop(st, gw, ex, toolReg, mem, cfg.MonthlyCapIDR, cfg.TaskCapIDR, cfg.ComplexTaskCapIDR, log)
	if vlt != nil {
		loop.SetVault(vlt)
	}
	loop.SetMaxSteps(cfg.MaxSteps)
	loop.SetTeamParallel(cfg.TeamParallel)
	loop.SetGuestCap(cfg.GuestCapIDR)
	// Foto & PDF pindaian dari Telegram/dashboard dilihat model yang mendukung gambar.
	loop.SetImages(func(ref string) ([]gateway.Image, error) {
		blobs, err := fileStore.Visual(ref)
		out := make([]gateway.Image, len(blobs))
		for i, b := range blobs {
			out[i] = gateway.Image{MIME: b.MIME, Data: b.Data}
		}
		return out, err
	})
	if err := agent.RegisterAskAgent(toolReg, loop); err != nil {
		return err
	}
	if err := agent.RegisterDelegate(toolReg, loop); err != nil {
		return err
	}
	if err := agent.RegisterHandoff(toolReg, loop); err != nil {
		return err
	}
	if err := agent.RegisterMessageAgent(toolReg, loop); err != nil {
		return err
	}
	// Misi: tujuan besar dikerjakan langkah demi langkah di latar.
	missions := mission.New(st, loop, log)
	// Perapian memori tiap malam (profil orang + gabung memori dobel).
	tidier := tidy.New(st, mem, loop, log)
	if err := mission.RegisterTool(toolReg, missions); err != nil {
		return err
	}
	// Skill dimuat saat start dan dimuat ulang (tanpa restart) setelah
	// pemilik menyetujui/menonaktifkan draf skill.
	var (
		skillMu       sync.Mutex
		skillSet      *skills.Set
		skillRejected []skills.Rejected
		onSkills      func(*skills.Set, []skills.Rejected)
	)
	reloadSkills := func() error {
		set, rejected, err := skills.Load(cfg.SkillsDir, func(name string) bool {
			_, err := toolReg.Get(name)
			return err == nil
		})
		if err != nil {
			return err
		}
		for _, r := range rejected {
			log.Warn("skill ditolak", "sumber", r.Source, "alasan", r.Reason)
		}
		log.Info("skill dimuat", "jumlah", len(set.List()), "ditolak", len(rejected))
		loop.SetSkills(set)
		skillMu.Lock()
		skillSet, skillRejected = set, rejected
		cb := onSkills
		skillMu.Unlock()
		if cb != nil {
			cb(set, rejected)
		}
		return nil
	}
	if err := reloadSkills(); err != nil {
		return fmt.Errorf("memuat skill: %w", err)
	}
	currentSkills := func() *skills.Set {
		skillMu.Lock()
		defer skillMu.Unlock()
		return skillSet
	}
	// Tool untuk membaca bagian skill panjang (hanya ditawarkan saat skill aktif).
	if err := toolReg.Register(tools.NewSkillReadTool(currentSkills)); err != nil {
		return err
	}

	// Penyusun draf skill (evolusi terkendali): draf dari pola permintaan,
	// aktif hanya setelah pemilik menyetujui.
	drafter := evolve.New(st, gw, evolve.Config{
		SkillsDir: cfg.SkillsDir, Tier: cfg.SkillDraftTier, MonthlyCapIDR: cfg.MonthlyCapIDR, Learn: cfg.SkillLearn,
	}, log)
	drafter.Tools = func() []string {
		var names []string
		for _, t := range toolReg.List() {
			names = append(names, t.Name())
		}
		return names
	}
	drafter.Current = currentSkills
	drafter.Reload = reloadSkills
	// Belajar dari pengalaman: setelah tugas yang tidak sepele, pelajarannya
	// menjadi skill baru atau perbaikan skill (usulan atau langsung, sesuai
	// pengaturan). Tugas sederhana tidak memanggil model sama sekali.
	if cfg.SkillLearn == evolve.LearnAsk || cfg.SkillLearn == evolve.LearnAuto {
		loop.OnComplete = func(taskID string) {
			lctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
			defer cancel()
			p, err := drafter.LearnFromTask(lctx, taskID)
			switch {
			case err == nil:
				log.Info("belajar dari tugas", "tugas", taskID, "skill", p.Name, "jenis", p.Kind, "status", p.Status)
			case errors.Is(err, evolve.ErrNotNotable), errors.Is(err, evolve.ErrNoPattern), errors.Is(err, evolve.ErrBusy):
			default:
				log.Info("belajar dari tugas: dilewati", "tugas", taskID, "alasan", err)
			}
		}
	}

	// Evaluator REA (M3): loop terpisah dengan tool bawaan risiko rendah
	// saja dan tanpa memori pengguna — evaluasi tidak bisa memicu approval
	// atau mengubah/terpengaruh memori. Biaya tetap tunduk pada plafon.
	evalReg := tools.NewRegistry()
	if err := tools.RegisterBuiltins(evalReg); err != nil {
		return err
	}
	evalLoop := agent.NewLoop(st, gw, tools.NewExecutor(st, evalReg, log), evalReg, nil, cfg.MonthlyCapIDR, cfg.TaskCapIDR, cfg.ComplexTaskCapIDR, log)
	evalLoop.SetMaxSteps(cfg.MaxSteps)
	evalRunner := eval.NewRunner(st, evalLoop, nil, cfg.EvalTiers, log)

	// Backfill embedding memori di latar: saat start lalu tiap jam (mengisi
	// memori lama dan yang gagal di-embed saat Ollama tidak tersedia).
	if cfg.EmbedEnabled {
		go func() {
			ticker := time.NewTicker(time.Hour)
			defer ticker.Stop()
			for {
				if n, err := mem.Backfill(ctx); err != nil {
					log.Warn("backfill embedding tertunda", "terisi", n, "error", err)
				} else if n > 0 {
					log.Info("backfill embedding selesai", "terisi", n)
				}
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
			}
		}()
	}

	// Scheduler berjalan di latar (cek tiap 1 menit).
	sch := scheduler.New(st, loop, time.Minute, log)
	go sch.Start(ctx)

	// notifyTargets adalah kanal tujuan laporan terjadwal, alert biaya 80%
	// (FR-007), dan laporan evaluasi — dikirim ke chat pemilik tiap kanal.
	var notifyTargets []channel.Channel

	// Kanal Telegram (kanal utama, aktif bila IDNBOT_TELEGRAM_TOKEN diisi).
	// Long polling outbound; gangguan jaringan di-retry di dalam adaptor,
	// token tidak valid di-retry tiap 5 menit tanpa mematikan proses.
	var tg *channel.Telegram
	if cfg.TelegramToken != "" {
		var err error
		tg, err = channel.NewTelegram(cfg.TelegramToken, strings.Split(cfg.TelegramAllow, ","), log)
		if err != nil {
			return fmt.Errorf("kanal Telegram: %w", err)
		}
		if v := os.Getenv("IDNBOT_TELEGRAM_API"); v != "" { // server Bot API sendiri / pengujian
			tg.SetAPIBase(strings.TrimRight(v, "/"))
		}
		tg.OnFile = func(name string, data []byte) (string, error) {
			m, err := fileStore.Save(name, data, "telegram")
			if err != nil {
				return "", err
			}
			return "file:" + m.ID, nil
		}
		if tr := pickTranscriber(cfg); tr != nil && os.Getenv("IDNBOT_TRANSCRIBE") != "0" {
			log.Info("pesan suara Telegram aktif", "penyedia", tr.Name, "model", tr.Model)
			tg.OnVoice = func(ctx context.Context, audio []byte, name string) (string, error) {
				cctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
				defer cancel()
				return tr.Transcribe(cctx, audio, name)
			}
		}
		router := channel.NewRouter(st, loop, mem, nil, log)
		router.Commands = drafter.HandleCommand
		router.Tools = toolReg
		router.Weather = weatherFor
		notifyTargets = append(notifyTargets, tg)
		go func() {
			for {
				err := tg.Start(ctx, func(ctx context.Context, msg channel.Message) {
					router.Handle(ctx, tg, msg)
				})
				if err == nil {
					return
				}
				log.Error("Telegram gagal terhubung (token salah, atau jaringan/proxy memblokir api.telegram.org) — coba lagi dalam 5 menit", "error", err)
				select {
				case <-ctx.Done():
					return
				case <-time.After(5 * time.Minute):
				}
			}
		}()
	}

	// Pembersihan retensi harian (angka PROVISIONAL sampai pemilik
	// memutuskan kebijakan final).
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				rep, err := st.CleanupExpired()
				if err != nil {
					log.Error("gagal membersihkan data kedaluwarsa", "error", err)
				} else if rep.Total() > 0 {
					log.Info("pembersihan retensi", "messages", rep.Messages, "tasks", rep.Tasks,
						"cost_records", rep.CostRecords, "audit", rep.AuditEntries, "approvals", rep.Approvals)
				}
			}
		}
	}()

	var hookNotify func(ctx context.Context, text string) error
	if len(notifyTargets) > 0 {
		notify := func(ctx context.Context, text string) error {
			var errs []error
			for _, ch := range notifyTargets {
				if ch.SelfID() == "" {
					continue
				}
				if err := ch.Send(ctx, ch.SelfID(), text); err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", ch.Name(), err))
				}
			}
			return errors.Join(errs...)
		}
		sch.Notify = notify
		loop.Notify = notify
		missions.Notify = notify
		tidier.Notify = notify
		hookNotify = notify
		evalRunner.Notify = notify
		drafter.Notify = notify
		gw.OnBudgetAlert = func(total, cap int) {
			if err := notify(context.Background(), fmt.Sprintf("⚠️ Biaya API IDNBot bulan ini sudah Rp%d (80%% dari plafon Rp%d).", total, cap)); err != nil {
				log.Warn("gagal mengirim alert biaya", "error", err)
			}
		}
	}
	// Kotak pesan antar agent: lanjutkan pesan yang tertunda saat IDNBot
	// berhenti (setelah Notify terpasang agar balasannya bisa dikabarkan).
	if n := loop.ResumeMail(); n > 0 {
		log.Info("kotak pesan antar agent dilanjutkan", "jumlah", n)
	}

	// Syra LP: pekerja pindai tanpa LLM (mode bayangan; biaya run senyap nol).
	// Mengirim pesan hanya bila ada kandidat baru atau galat berulang.
	if syraClient != nil && cfg.SyraLPScanEvery > 0 {
		dex := syralp.NewDex()
		w := syralp.NewWorker(syraClient, dex, syralp.DefaultConfig(), cfg.SyraLPScanEvery)
		w.Log = log
		// Pelacak kandidat: catat kandidat baru dan ikuti +1/+6/+24 jam.
		w.TrackSeen = st.SyraLPCandidateSeen
		w.TrackNew = func(c syralp.NewCandidate) error {
			_, err := st.AddSyraLPCandidate(store.SyraLPCandidate{PoolAddress: c.PoolAddress, PoolName: c.PoolName, BaseMint: c.BaseMint,
				Profile: c.Profile, Flags: c.Flags, EntryPrice: c.EntryPrice, EntryLiquid: c.EntryLiquid, Bins: c.Bins})
			return err
		}
		w.TrackDue = func(now time.Time, hs []int, late time.Duration) ([]syralp.DueSnap, error) {
			ds, err := st.DueSyraLPSnaps(now, hs, late)
			if err != nil {
				return nil, err
			}
			out := make([]syralp.DueSnap, 0, len(ds))
			for _, d := range ds {
				out = append(out, syralp.DueSnap{ID: d.ID, PoolAddress: d.PoolAddress, BaseMint: d.BaseMint, HorizonMin: d.HorizonMin})
			}
			return out, nil
		}
		w.TrackSnap = st.AddSyraLPSnap
		w.Quotes = dex.PoolPairs
		w.PruneTrack = func(before time.Time) error { _, err := st.PruneSyraLPCandidates(before); return err }
		w.Notify = hookNotify
		w.Record = func(r syralp.ScanRecord) error {
			return st.AddSyraLPScan(r.OK, r.Pools, r.PassedBase, r.PassedWide, r.Report)
		}
		w.Prune = func(before time.Time) error { _, err := st.PruneSyraLPScans(before); return err }
		go w.Run(ctx)
		log.Info("pekerja pindai Syra LP aktif (mode bayangan)", "interval", cfg.SyraLPScanEvery.String())
	}

	// Pembaruan otomatis dari GitHub Releases: periksa berkala, kabari
	// pemilik sekali per versi baru; pemasangan lewat dashboard (Tentang).
	updater := update.New(cfg.UpdateRepo, cfg.GitHubToken, version.Number)
	if v := os.Getenv("IDNBOT_UPDATE_API"); v != "" { // GitHub Enterprise / pengujian
		updater.API = strings.TrimRight(v, "/")
	}
	if cfg.UpdateCheck {
		statePath := filepath.Join(filepath.Dir(cfg.DBPath), "idnbot.update.json")
		go updater.Run(ctx, time.Minute, func(us update.Status) {
			if len(notifyTargets) == 0 || !markNotified(statePath, us.Latest) {
				return
			}
			msg := fmt.Sprintf("🆕 IDNBot v%s tersedia (sekarang v%s).\nBuka dashboard → Tentang IDNBot → Perbarui sekarang.", us.Latest, us.Current)
			for _, ch := range notifyTargets {
				if ch.SelfID() != "" {
					if err := ch.Send(ctx, ch.SelfID(), msg); err != nil {
						log.Warn("gagal mengirim kabar pembaruan", "error", err)
					}
				}
			}
		})
	}

	if cfg.SkillDraftCron != "" {
		if err := drafter.StartSchedule(ctx, cfg.SkillDraftCron); err != nil {
			return fmt.Errorf("IDNBOT_SKILL_DRAFT_CRON tidak valid: %w", err)
		}
		log.Info("penyusunan draf skill terjadwal aktif", "cron", cfg.SkillDraftCron, "tier", cfg.SkillDraftTier)
	}

	// Jadwal evaluasi dimulai setelah Notify (kanal chat) terpasang.
	if cfg.EvalCron != "" {
		if err := evalRunner.StartSchedule(ctx, cfg.EvalCron); err != nil {
			return fmt.Errorf("IDNBOT_EVAL_CRON tidak valid: %w", err)
		}
		log.Info("evaluasi terjadwal aktif", "cron", cfg.EvalCron, "tier", cfg.EvalTiers)
	}

	apiServer := api.New(st, loop, toolReg, mem, cfg.AuthToken, cfg.BackupDir, log)
	if logins := oauthProviders(cfg); len(logins) > 0 {
		if cfg.AuthToken == "" {
			log.Warn("login Google/GitHub diabaikan: dashboard belum memakai token (selesaikan setup dulu)")
		} else {
			apiServer.SetOAuth(logins, oauth.ParseAllow(cfg.LoginAllow), cfg.PublicURL)
			names := []string{}
			for _, p := range logins {
				names = append(names, p.Label)
			}
			log.Info("login dashboard dengan akun aktif", "penyedia", names, "public_url", cfg.PublicURL)
		}
	}
	apiServer.SetSkills(currentSkills(), func() []skills.Rejected {
		skillMu.Lock()
		defer skillMu.Unlock()
		return skillRejected
	}())
	skillMu.Lock()
	onSkills = apiServer.SetSkills
	skillMu.Unlock()
	apiServer.SetSkillDrafter(drafter)
	apiServer.SetSkillManager(cfg.SkillsDir, reloadSkills)
	apiServer.SetFiles(fileStore)
	apiServer.SetMCPStatus(mcpStatus)
	if vlt != nil {
		apiServer.SetVault(vlt)
	}
	apiServer.SetUpdater(updater, requestRelaunch)
	// Pemantauan sistem 24/7 (halaman Sistem + peringatan Telegram).
	dataDir := filepath.Dir(cfg.DBPath)
	mon := monitorFor(parent, dataDir)
	var monNotify func(ctx context.Context, text string) error
	if cfg.MonitorAlerts && len(notifyTargets) > 0 {
		monNotify = func(ctx context.Context, text string) error {
			var errs []error
			for _, ch := range notifyTargets {
				if ch.SelfID() != "" {
					errs = append(errs, ch.Send(ctx, ch.SelfID(), text))
				}
			}
			return errors.Join(errs...)
		}
	}
	mon.Attach(st, monNotify)
	defer mon.Attach(nil, nil)
	logPath := os.Getenv("IDNBOT_LOG_FILE")
	if logPath == "" {
		logPath = "idnbot.log"
	}
	apiServer.SetMonitor(mon, dataDir, map[string][]string{
		"Database":   {cfg.DBPath, cfg.DBPath + "-wal", cfg.DBPath + "-shm"},
		"Cadangan":   {cfg.BackupDir},
		"Berkas":     {cfg.FilesDir},
		"Skill":      {cfg.SkillsDir},
		"Log":        {logPath, logPath + ".1"},
		"Pengaturan": {cfg.ConfigPath},
	})
	apiServer.SetBackup(bkPaths, version.Number, requestRestart)
	apiServer.SetEvaluator(evalRunner)
	apiServer.SetMissions(missions)
	apiServer.SetTidier(tidier)
	// WhatsApp resmi (Cloud API): webhook di /wa/webhook, butuh alamat HTTPS publik.
	if cfg.WAToken != "" {
		wa, err := channel.NewWhatsApp(channel.WhatsAppConfig{Token: cfg.WAToken, PhoneID: cfg.WAPhoneID, VerifyToken: cfg.WAVerifyToken,
			AppSecret: cfg.WAAppSecret, Allow: strings.Split(cfg.WAAllow, ",")}, log)
		if err != nil {
			log.Warn("WhatsApp tidak aktif", "error", err)
		} else {
			waRouter := channel.NewRouter(st, loop, mem, nil, log)
			waRouter.Commands = drafter.HandleCommand
			waRouter.Tools = toolReg
			waRouter.Weather = weatherFor
			wa.Handler = func(ctx context.Context, msg channel.Message) { waRouter.Handle(ctx, wa, msg) }
			apiServer.SetWhatsApp(wa)
			log.Info("kanal WhatsApp aktif", "nomor", len(strings.Split(cfg.WAAllow, ",")))
		}
	}
	apiServer.SetHookNotify(hookNotify)
	if cfg.WeeklyReport && hookNotify != nil { // Senin 07.13 (zona jadwal), tanpa model
		report.Start(ctx, st, scheduler.Location, 7, 13, hookNotify, log)
	}
	if os.Getenv("IDNBOT_MEMORY_TIDY") != "0" { // tiap malam 02.30 (zona jadwal)
		tidier.Start(ctx, scheduler.Location, 2, 30)
	}
	apiServer.SetShutdown(quit)
	apiServer.SetUnpriced(unpriced)
	if tg != nil {
		apiServer.SetTelegram(tg)
	}
	// Halaman Setup/Pengaturan. Saat belum dikonfigurasi, "/" diarahkan ke
	// /setup (hanya dari komputer lokal).
	setupSvc := setup.New(ctx, cfg, requestRestart, log)
	setupSvc.MCPEnv = mcpEnvVars
	top := http.NewServeMux()
	setupSvc.Register(top)
	apiHandler := apiServer.Handler()
	top.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if setupSvc.SetupMode() && r.URL.Path == "/" {
			http.Redirect(w, r, "/setup", http.StatusFound)
			return
		}
		apiHandler.ServeHTTP(w, r)
	}))
	srv := &http.Server{
		Handler:      i18n.Middleware(auth.SecurityHeaders(top)),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 120 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()

	log.Info("idnbot berjalan", "versi", version.String(), "port", cfg.Port, "db", cfg.DBPath,
		"monthly_cap_idr", cfg.MonthlyCapIDR, "task_cap_idr", cfg.TaskCapIDR,
		"complex_task_cap_idr", cfg.ComplexTaskCapIDR,
		"telegram", cfg.TelegramToken != "", "auth", cfg.AuthToken != "")
	if cfg.AuthToken == "" {
		log.Warn("autentikasi dashboard/API nonaktif (IDNBOT_AUTH_TOKEN kosong) — jangan ekspos ke internet")
	}
	ln, port, err := listen(cfg.Port, cfg.PortExplicit)
	apiServer.SetListenPort(port)
	if err != nil {
		return err
	}
	if port != cfg.Port {
		log.Warn("port bawaan terpakai aplikasi lain — memakai port berikutnya", "port_bawaan", cfg.Port, "port", port)
	}
	log.Info("dashboard IDNBot", "url", fmt.Sprintf("http://localhost:%d", port))
	setupURL := fmt.Sprintf("http://localhost:%d/setup", port)
	if openDashboard && !cfg.NeedsSetup() {
		go func() {
			time.Sleep(700 * time.Millisecond)
			openBrowser(fmt.Sprintf("http://localhost:%d/", port))
		}()
	}
	if cfg.NeedsSetup() {
		log.Warn("IDNBot belum dikonfigurasi — buka halaman setup di browser", "url", setupURL)
		if firstRun && os.Getenv("IDNBOT_NO_BROWSER") != "1" {
			go func() {
				time.Sleep(700 * time.Millisecond)
				openBrowser(setupURL)
			}()
		}
	}
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server HTTP: %w", err)
	}
	if relaunchRequested.Load() {
		log.Info("pembaruan terpasang — menjalankan versi baru")
		return errRelaunch
	}
	if restartRequested.Load() {
		log.Info("konfigurasi baru disimpan — memuat ulang IDNBot")
		return setup.ErrRestart
	}
	log.Info("idnbot berhenti")
	return nil
}

// listen membuka port HTTP di 127.0.0.1. Bila port tidak diatur eksplisit
// dan sedang terpakai, mencoba hingga 20 port berikutnya.
func listen(port int, explicit bool) (net.Listener, int, error) {
	tries := 20
	if explicit {
		tries = 1
	}
	var lastErr error
	for i := 0; i < tries; i++ {
		p := port + i
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err == nil {
			return ln, p, nil
		}
		lastErr = err
	}
	if explicit {
		return nil, 0, fmt.Errorf("port %d terpakai (IDNBOT_PORT) — pilih port lain: %w", port, lastErr)
	}
	return nil, 0, fmt.Errorf("port %d–%d terpakai semua — atur IDNBOT_PORT: %w", port, port+tries-1, lastErr)
}

// openBrowser membuka URL di browser bawaan (best-effort; diam bila gagal,
// mis. di server tanpa layar).
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

// connectMCP menghubungkan server MCP aktif dan mendaftarkan tool-nya.
// Server yang gagal tidak menghentikan IDNBot — statusnya tampil di menu Tools.
// pickTranscriber memilih penyedia transkripsi suara dari penyedia yang
// sudah didaftarkan: Groq (Whisper, ada kuota gratis) lalu OpenAI.
func pickTranscriber(cfg config.Config) *gateway.Transcriber {
	type cand struct{ name, url, key string }
	var cs []cand
	for _, p := range cfg.Providers {
		if p.Type == config.ProviderOpenAI && p.APIKey != "" {
			cs = append(cs, cand{p.Name, p.BaseURL, p.APIKey})
		}
	}
	if cfg.DirectAPIKey != "" {
		cs = append(cs, cand{"API langsung", cfg.DirectBaseURL, cfg.DirectAPIKey})
	}
	for _, want := range []string{"api.groq.com", "api.openai.com"} {
		for _, c := range cs {
			if strings.Contains(c.url, want) {
				return gateway.NewTranscriber(c.name, c.url, c.key, gateway.TranscribeFor(c.url))
			}
		}
	}
	return nil
}

// mcpEnv: lingkungan tambahan untuk server MCP lokal. Layanan systemd
// berjalan sebagai pengguna tanpa folder rumah yang bisa ditulisi, padahal
// npx/uvx butuh tempat cache — pakai folder data IDNBot.
func mcpEnv(dataDir string) []string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if f, err := os.CreateTemp(home, ".idnbot-probe-*"); err == nil {
			f.Close()
			os.Remove(f.Name())
			return nil
		}
	}
	h := filepath.Join(dataDir, "mcp-home")
	if abs, err := filepath.Abs(h); err == nil {
		h = abs
	}
	os.MkdirAll(h, 0o750)
	return []string{"HOME=" + h, "npm_config_cache=" + filepath.Join(h, ".npm"), "XDG_CACHE_HOME=" + filepath.Join(h, ".cache")}
}

func connectMCP(ctx context.Context, servers []config.MCPServerConf, env []string, reg *tools.Registry, log *slog.Logger) []api.MCPStatus {
	out := make([]api.MCPStatus, len(servers))
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i, sv := range servers {
		addr := sv.URL
		if sv.Command != "" {
			addr = sv.Command
		}
		out[i] = api.MCPStatus{ID: sv.ID, Name: sv.Name, URL: addr, Trusted: sv.Trusted, Enabled: sv.Enabled, Tools: []string{}}
		if !sv.Enabled {
			continue
		}
		wg.Add(1)
		go func(i int, sv config.MCPServerConf) {
			defer wg.Done()
			c := mcp.New(sv.URL, sv.Token, version.String())
			timeout := 20 * time.Second
			if sv.Command != "" {
				// Program lokal hidup selama IDNBot berjalan (ctx), dinyalakan ulang bila mati.
				var err error
				if c, err = mcp.NewStdio(ctx, sv.Command, env, version.String()); err != nil {
					mu.Lock()
					out[i].Error = err.Error()
					mu.Unlock()
					return
				}
				timeout = 90 * time.Second // npx/uvx bisa mengunduh paket dulu
			}
			cctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			list, err := c.ListTools(cctx)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				out[i].Error = err.Error()
				log.Warn("server MCP tidak terhubung", "server", sv.Name, "error", err)
				return
			}
			names, _ := tools.RegisterMCPTools(reg, sv.ID, sv.Name, c, list, sv.Trusted)
			out[i].Connected, out[i].Tools = true, names
			log.Info("server MCP terhubung", "server", sv.Name, "tool", len(names))
		}(i, sv)
	}
	wg.Wait()
	return out
}

// procMonitor memantau komputer sepanjang proses (tidak ikut dimuat ulang
// saat pengaturan disimpan, agar riwayat & status peringatan tidak hilang).
var (
	procMonitorOnce sync.Once
	procMonitor     *sysmon.Monitor
)

func monitorFor(ctx context.Context, dataDir string) *sysmon.Monitor {
	procMonitorOnce.Do(func() {
		procMonitor = sysmon.NewMonitor(dataDir, nil)
		go procMonitor.Run(ctx)
	})
	return procMonitor
}

// errRelaunch menandai bahwa program baru sudah terpasang dan proses ini
// harus diganti dengan menjalankan program baru.
var errRelaunch = errors.New("pembaruan terpasang — jalankan versi baru")

// relaunch menjalankan program (yang sudah diganti versi baru) sebagai proses
// baru dengan argumen yang sama, lalu proses ini selesai. Di bawah systemd,
// cukup keluar dengan kode 75 agar systemd menyalakannya lagi
// (Restart=always / on-failure).
func relaunch() error {
	if os.Getenv("INVOCATION_ID") != "" {
		os.Exit(75)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// Program lama sudah diganti nama menjadi *.old (Linux melaporkan nama
	// barunya); jalankan berkas baru di path aslinya.
	exe = strings.TrimSuffix(exe, update.OldSuffix)
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "open" {
		args = args[1:] // jangan buka browser lagi
	}
	cmd := exec.Command(exe, args...)
	cmd.Env = append(os.Environ(), "IDNBOT_RELAUNCHED=1")
	if observability.StdoutUsable() { // program tanpa jendela (idnbot-bg.exe) tidak punya konsol
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	}
	return cmd.Start()
}

// markNotified mencatat versi yang sudah dikabarkan ke pemilik agar kabar
// pembaruan tidak terulang setiap IDNBot dinyalakan. True bila belum pernah.
func markNotified(path, ver string) bool {
	var st struct {
		Notified string `json:"notified"`
	}
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &st)
	}
	if st.Notified == ver {
		return false
	}
	st.Notified = ver
	b, _ := json.Marshal(st)
	os.WriteFile(path, b, 0o600)
	return true
}

// oauthProviders mengembalikan penyedia login dashboard yang diatur.
func oauthProviders(cfg config.Config) []*oauth.Provider {
	var out []*oauth.Provider
	if cfg.GoogleClientID != "" {
		out = append(out, oauth.Google(cfg.GoogleClientID, cfg.GoogleClientSecret))
	}
	if cfg.GitHubClientID != "" {
		out = append(out, oauth.GitHub(cfg.GitHubClientID, cfg.GitHubClientSecret))
	}
	return out
}
