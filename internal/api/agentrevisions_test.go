package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/store"
)

func TestAgentRevisionAPI(t *testing.T) {
	s, st := testServer(t)
	doReq(t, s, http.MethodPost, "/api/v1/agents", `{"name":"Analis","role":"angka","memory_mode":"shared","enabled":true}`)
	doReq(t, s, http.MethodPost, "/api/v1/agents", `{"id":"analis","name":"Analis","role":"angka","instructions":"Selalu pakai tabel.","memory_mode":"shared","enabled":true}`)

	var out struct {
		Revisions []store.AgentRevision `json:"revisions"`
	}
	rec := doReq(t, s, http.MethodGet, "/api/v1/agents/analis/revisions", "")
	json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code != 200 || len(out.Revisions) != 2 || out.Revisions[0].Changed[0] != "instructions" {
		t.Fatalf("daftar revisi: %d %s", rec.Code, rec.Body.String())
	}
	first := strconv.FormatInt(out.Revisions[1].ID, 10)
	rec = doReq(t, s, http.MethodPost, "/api/v1/agents/analis/revisions/"+first+"/restore", "")
	if rec.Code != 200 {
		t.Fatalf("pulihkan: %d %s", rec.Code, rec.Body.String())
	}
	if a, _ := st.GetAgent("analis"); a.Instructions != "" {
		t.Fatalf("instruksi harus kembali kosong: %q", a.Instructions)
	}

	// Revisi yang memakai tool yang sudah tidak dikenal ditolak.
	st.DB.Exec(`INSERT INTO agent_revisions (agent_id, snapshot, source) VALUES ('analis', '{"name":"Analis","memory_mode":"shared","tools":["tool_hilang"],"enabled":true}', 'edit')`)
	var bad int64
	st.DB.QueryRow(`SELECT MAX(id) FROM agent_revisions`).Scan(&bad)
	if rec := doReq(t, s, http.MethodPost, "/api/v1/agents/analis/revisions/"+strconv.FormatInt(bad, 10)+"/restore", ""); rec.Code != 422 {
		t.Fatalf("tool hilang harus 422: %d", rec.Code)
	}
	for path, code := range map[string]int{
		"/api/v1/agents/analis/revisions/abc/restore":  400,
		"/api/v1/agents/analis/revisions/9999/restore": 404,
		"/api/v1/agents/tidak-ada/revisions/1/restore": 404,
	} {
		if rec := doReq(t, s, http.MethodPost, path, ""); rec.Code != code {
			t.Errorf("%s: %d, ingin %d", path, rec.Code, code)
		}
	}
	if rec := doReq(t, s, http.MethodGet, "/api/v1/agents/tidak-ada/revisions", ""); rec.Code != 404 {
		t.Errorf("agent tidak ada: %d", rec.Code)
	}
}
