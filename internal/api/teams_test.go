package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/store"
)

func TestAgentExportImport(t *testing.T) {
	s, st := testServer(t)
	doReq(t, s, http.MethodPost, "/api/v1/agents", `{"name":"Ahli Pajak","emoji":"🧾","role":"menjawab soal pajak","instructions":"Jawab singkat.\nSebut dasar aturannya.","memory_mode":"private","monthly_cap_idr":20000,"enabled":true}`)
	rec := doReq(t, s, http.MethodGet, "/api/v1/agents/ahli-pajak/export", "")
	md := rec.Body.String()
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/markdown") ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), "ahli-pajak.md") || !strings.Contains(md, "memory: private") {
		t.Fatalf("export: %d %q", rec.Code, md)
	}
	if rec := doReq(t, s, http.MethodGet, "/api/v1/agents/tidak-ada/export", ""); rec.Code != 404 {
		t.Fatalf("export 404: %d", rec.Code)
	}
	// Impor berkas yang sama: tidak menimpa, dapat ID baru.
	body, _ := json.Marshal(map[string]string{"markdown": md})
	rec = doReq(t, s, http.MethodPost, "/api/v1/agents/import", string(body))
	var r struct{ Agent store.Agent }
	json.Unmarshal(rec.Body.Bytes(), &r)
	if rec.Code != 200 || r.Agent.ID != "ahli-pajak-2" || r.Agent.Instructions != "Jawab singkat.\nSebut dasar aturannya." ||
		r.Agent.MemoryMode != "private" || r.Agent.MonthlyCapIDR != 20000 || !r.Agent.Enabled {
		t.Fatalf("import: %d %s", rec.Code, rec.Body.String())
	}
	// id: idnbot tidak boleh menimpa agent utama.
	body, _ = json.Marshal(map[string]string{"markdown": "---\nid: idnbot\nname: Palsu\n---\nhai"})
	rec = doReq(t, s, http.MethodPost, "/api/v1/agents/import", string(body))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"id":"palsu"`) {
		t.Fatalf("import idnbot: %d %s", rec.Code, rec.Body.String())
	}
	if a, _ := st.GetAgent("idnbot"); a.Name == "Palsu" {
		t.Fatal("agent utama tertimpa")
	}
	for _, bad := range []string{"bukan markdown", "---\nname: X\ntools: rm_rf\n---\n", "---\nname: X\nmemory: aneh\n---\n"} {
		body, _ = json.Marshal(map[string]string{"markdown": bad})
		if rec := doReq(t, s, http.MethodPost, "/api/v1/agents/import", string(body)); rec.Code != 422 {
			t.Errorf("%q: %d", bad, rec.Code)
		}
	}
}

func TestTeamTemplates(t *testing.T) {
	s, st := testServer(t)
	// Agent "peneliti" milik pengguna (nonaktif) dipakai ulang, tidak ditimpa.
	doReq(t, s, http.MethodPost, "/api/v1/agents", `{"name":"Peneliti","role":"versi saya","memory_mode":"shared","enabled":false}`)
	rec := doReq(t, s, http.MethodGet, "/api/v1/teams/templates", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"id":"konten"`) || !strings.Contains(rec.Body.String(), `"have":["peneliti"]`) {
		t.Fatalf("daftar: %d %s", rec.Code, rec.Body.String())
	}
	rec = doReq(t, s, http.MethodPost, "/api/v1/teams/templates/konten", "")
	var r struct {
		Session store.SessionInfo
		Created []string
		Reused  []string
	}
	json.Unmarshal(rec.Body.Bytes(), &r)
	if rec.Code != 200 || r.Session.Lead != "penyunting" || len(r.Session.Members) != 3 ||
		strings.Join(r.Created, ",") != "penyunting,penulis" || strings.Join(r.Reused, ",") != "peneliti" {
		t.Fatalf("pasang: %d %s", rec.Code, rec.Body.String())
	}
	info := st.GetSessionInfo(r.Session.ID)
	if info.Kind != "group" || info.Lead != "penyunting" || info.Title != "Tim Konten" {
		t.Fatalf("grup: %+v", info)
	}
	if a, _ := st.GetAgent("peneliti"); a.Role != "versi saya" || !a.Enabled {
		t.Fatalf("peneliti: %+v", a)
	}
	// Pesan tanpa sebutan → hanya pemimpin.
	rec = doReq(t, s, http.MethodPost, "/api/v1/chat", `{"session_id":"`+r.Session.ID+`","message":"buat artikel"}`)
	var cr chatResponse
	json.Unmarshal(rec.Body.Bytes(), &cr)
	if len(cr.Agents) != 1 || cr.Agents[0] != "penyunting" {
		t.Fatalf("penjawab: %+v", cr)
	}
	// Dipasang lagi: tidak ada agent baru, grup baru.
	rec = doReq(t, s, http.MethodPost, "/api/v1/teams/templates/konten", "")
	if !strings.Contains(rec.Body.String(), `"created":[]`) {
		t.Fatalf("pasang ulang: %s", rec.Body.String())
	}
	if rec := doReq(t, s, http.MethodPost, "/api/v1/teams/templates/tidak-ada", ""); rec.Code != 404 {
		t.Fatalf("404: %d", rec.Code)
	}
}
