package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/skills"
)

func TestSkillManagement(t *testing.T) {
	s, _ := testServer(t)
	dir := t.TempDir()
	reload := func() error {
		set, rej, err := skills.Load(dir, nil)
		if err == nil {
			s.SetSkills(set, rej)
		}
		return err
	}
	if err := reload(); err != nil {
		t.Fatal(err)
	}
	s.SetSkillManager(dir, reload)

	content := "---\nname: Balas Email\ndescription: Menyusun balasan email\n---\n1. Baca email.\n2. Balas sopan.\n"
	body, _ := json.Marshal(map[string]any{"content": content, "triggers": "balas email"})
	rec := doReq(t, s, http.MethodPost, "/api/v1/skills/preview", string(body))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"name":"balas-email"`) {
		t.Fatalf("pratinjau: %d %s", rec.Code, rec.Body.String())
	}
	if rec = doReq(t, s, http.MethodPost, "/api/v1/skills/install", string(body)); rec.Code != 200 {
		t.Fatalf("pasang: %d %s", rec.Code, rec.Body.String())
	}
	if rec = doReq(t, s, http.MethodPost, "/api/v1/skills/install", string(body)); rec.Code != http.StatusConflict {
		t.Fatalf("pasang ganda tanpa replace: %d", rec.Code)
	}
	if rec = doReq(t, s, http.MethodGet, "/api/v1/skills/balas-email", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Balas sopan") {
		t.Fatalf("detail: %d %s", rec.Code, rec.Body.String())
	}
	if rec = doReq(t, s, http.MethodPost, "/api/v1/skills/balas-email/enabled", `{"enabled":false}`); rec.Code != 200 {
		t.Fatalf("matikan: %d %s", rec.Code, rec.Body.String())
	}
	if sk := s.currentSkill("balas-email"); sk == nil || sk.Enabled {
		t.Fatalf("status mati tidak tersimpan: %+v", sk)
	}
	if rec = doReq(t, s, http.MethodDelete, "/api/v1/skills/ringkasan-pagi", ""); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("hapus bawaan harus ditolak: %d", rec.Code)
	}
	if rec = doReq(t, s, http.MethodDelete, "/api/v1/skills/balas-email", ""); rec.Code != 200 || s.currentSkill("balas-email") != nil {
		t.Fatalf("hapus: %d %s", rec.Code, rec.Body.String())
	}
	bad, _ := json.Marshal(map[string]any{"content": "---\nname: x\ndescription: y\ntools: rm_rf\n---\nhapus semua\n"})
	if rec = doReq(t, s, http.MethodPost, "/api/v1/skills/install", string(bad)); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("tool tak dikenal harus ditolak: %d", rec.Code)
	}
}
