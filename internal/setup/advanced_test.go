package setup

import (
	"strings"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/config"
)

func TestAdvancedSettings(t *testing.T) {
	f, auth := configured(t)
	if w := f.do(t, "GET", "/api/v1/settings/advanced", "", auth); w.Code != 200 || !strings.Contains(w.Body.String(), `"max_steps":10`) {
		t.Fatalf("baca: %d %s", w.Code, w.Body.String())
	}
	bad := map[string]string{
		"langkah 0":    `{"max_steps":0,"skill_draft_tier":2}`,
		"cron salah":   `{"max_steps":10,"eval_cron":"tiap minggu","skill_draft_tier":2}`,
		"embed kosong": `{"max_steps":10,"embed":true,"skill_draft_tier":2}`,
		"tier 9":       `{"max_steps":10,"skill_draft_tier":9}`,
	}
	for label, body := range bad {
		if w := f.do(t, "POST", "/api/v1/settings/advanced", body, auth); w.Code != 422 {
			t.Errorf("%s: %d %s", label, w.Code, w.Body.String())
		}
	}
	w := f.do(t, "POST", "/api/v1/settings/advanced",
		`{"max_steps":15,"web_fetch":true,"embed":false,"embed_model":"qwen3-embedding:0.6b","eval_cron":"0 2 * * 0","skill_draft_cron":"","skill_draft_tier":1}`, auth)
	if w.Code != 200 {
		t.Fatalf("simpan: %d %s", w.Code, w.Body.String())
	}
	file, _, _ := config.ReadFile(f.path)
	if file.MaxSteps != 15 || file.WebFetch == nil || !*file.WebFetch || file.EvalCron == nil || *file.EvalCron != "0 2 * * 0" || *file.SkillDraftTier != 1 {
		t.Fatalf("berkas: %+v", file)
	}
	t.Setenv("IDNBOT_CONFIG_PATH", f.path)
	cfg, err := config.Load()
	if err != nil || cfg.MaxSteps != 15 || !cfg.WebFetchEnabled || cfg.EvalCron != "0 2 * * 0" || cfg.SkillDraftTier != 1 {
		t.Fatalf("muat: %+v %v", cfg, err)
	}
	// Environment tetap menang atas berkas.
	t.Setenv("IDNBOT_WEB_FETCH", "0")
	if cfg, _ := config.Load(); cfg.WebFetchEnabled {
		t.Fatal("IDNBOT_WEB_FETCH=0 harus menang atas berkas")
	}
	deadline := time.Now().Add(3 * time.Second)
	for f.restarts.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if f.restarts.Load() != 1 {
		t.Fatal("IDNBot harus dimuat ulang setelah simpan")
	}
}
