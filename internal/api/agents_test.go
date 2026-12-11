package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/store"
)

func TestAgentsAndGroupChat(t *testing.T) {
	s, st := testServer(t)
	rec := doReq(t, s, http.MethodPost, "/api/v1/agents", `{"name":"Penulis Konten","emoji":"✍️","role":"menulis","memory_mode":"private","enabled":true}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"id":"penulis-konten"`) {
		t.Fatalf("buat agent: %d %s", rec.Code, rec.Body.String())
	}
	bad := []string{
		`{"name":"","memory_mode":"shared"}`,
		`{"name":"X","memory_mode":"aneh"}`,
		`{"name":"X","memory_mode":"shared","tools":["rm_rf"]}`,
		`{"name":"X","memory_mode":"shared","model":"tanpa-garis-miring"}`,
	}
	for _, b := range bad {
		if rec := doReq(t, s, http.MethodPost, "/api/v1/agents", b); rec.Code != 422 {
			t.Errorf("%s: %d", b, rec.Code)
		}
	}
	doReq(t, s, http.MethodPost, "/api/v1/agents", `{"name":"Editor","memory_mode":"shared","enabled":true}`)
	if rec := doReq(t, s, http.MethodDelete, "/api/v1/agents/idnbot", ""); rec.Code != 422 {
		t.Fatalf("agent utama tidak boleh dihapus: %d", rec.Code)
	}
	rec = doReq(t, s, http.MethodGet, "/api/v1/agents", "")
	if !strings.Contains(rec.Body.String(), `"usage"`) || strings.Count(rec.Body.String(), `"id":`) != 3 {
		t.Fatalf("daftar: %s", rec.Body.String())
	}

	// Grup dua agent: pesan tanpa sebutan → keduanya menjawab berurutan.
	rec = doReq(t, s, http.MethodPost, "/api/v1/groups", `{"title":"Tim Konten","members":["penulis-konten","editor"]}`)
	var g struct {
		Session store.SessionInfo `json:"session"`
	}
	json.Unmarshal(rec.Body.Bytes(), &g)
	if rec.Code != 200 || g.Session.Kind != "group" {
		t.Fatalf("grup: %d %s", rec.Code, rec.Body.String())
	}
	rec = doReq(t, s, http.MethodPost, "/api/v1/chat", `{"session_id":"`+g.Session.ID+`","message":"rencana minggu ini"}`)
	var cr chatResponse
	json.Unmarshal(rec.Body.Bytes(), &cr)
	if len(cr.TaskIDs) != 2 || cr.Agents[0] != "penulis-konten" || cr.Agents[1] != "editor" {
		t.Fatalf("penjawab grup: %+v", cr)
	}
	// Sebutan @editor → hanya Editor.
	rec = doReq(t, s, http.MethodPost, "/api/v1/chat", `{"session_id":"`+g.Session.ID+`","message":"@editor periksa ya"}`)
	json.Unmarshal(rec.Body.Bytes(), &cr)
	if len(cr.TaskIDs) != 1 || cr.Agents[0] != "editor" {
		t.Fatalf("sebutan: %+v", cr)
	}
	for _, id := range cr.TaskIDs {
		waitTask(t, st, id)
	}
	// Balasan tersimpan dengan penanda agent.
	var msgs []store.Message
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		msgs, _ = st.Messages(g.Session.ID)
		if n := len(msgs); n > 0 && msgs[n-1].AgentID == "editor" {
			break
		}
	}
	if n := len(msgs); n == 0 || msgs[n-1].AgentID == "" {
		t.Fatalf("pesan agent: %+v", msgs)
	}
	// Chat langsung baru dengan agent tertentu.
	rec = doReq(t, s, http.MethodPost, "/api/v1/chat", `{"session_id":"sess_baru","agent_id":"editor","message":"halo"}`)
	json.Unmarshal(rec.Body.Bytes(), &cr)
	if cr.Agents[0] != "editor" || st.GetSessionInfo("sess_baru").AgentID != "editor" {
		t.Fatalf("chat langsung: %+v", cr)
	}
}

func TestMentionedAgents(t *testing.T) {
	list := []store.Agent{{ID: "idnbot", Name: "IDNBot", Enabled: true}, {ID: "penulis", Name: "Penulis", Enabled: true}, {ID: "mati", Name: "Mati", Enabled: false}}
	got := store.MentionedAgents("halo @Penulis dan @mati, email a@b.com", list)
	if len(got) != 1 || got[0].ID != "penulis" {
		t.Fatalf("%+v", got)
	}
}

func TestDraftAgent(t *testing.T) {
	s, _ := testServer(t)
	if rec := doReq(t, s, http.MethodPost, "/api/v1/agents/draft", `{"description":"ab"}`); rec.Code != 422 {
		t.Fatalf("keterangan pendek: %d", rec.Code)
	}
	// Mock memantulkan prompt; hasilnya harus berupa draf valid atau galat yang jelas, tak pernah 500.
	rec := doReq(t, s, http.MethodPost, "/api/v1/agents/draft", `{"description":"agent yang membuat daftar belanja mingguan"}`)
	if rec.Code != 200 && rec.Code != 422 && rec.Code != 502 {
		t.Fatalf("draf: %d %s", rec.Code, rec.Body.String())
	}
	// Tidak ada agent baru yang tersimpan.
	if rec := doReq(t, s, http.MethodGet, "/api/v1/agents", ""); strings.Count(rec.Body.String(), `"id":`) != 1 {
		t.Fatalf("draf tidak boleh menyimpan: %s", rec.Body.String())
	}
}

func TestToolRuleAPI(t *testing.T) {
	s, st := testServer(t)
	if rec := doReq(t, s, http.MethodPost, "/api/v1/tools/echo/rule", `{"mode":"off"}`); rec.Code != 200 {
		t.Fatalf("atur: %d %s", rec.Code, rec.Body.String())
	}
	if st.ToolRule("echo") != store.ToolOff {
		t.Fatal("aturan tidak tersimpan")
	}
	if rec := doReq(t, s, http.MethodGet, "/api/v1/tools", ""); !strings.Contains(rec.Body.String(), `"rule":"off"`) {
		t.Fatalf("daftar: %s", rec.Body.String())
	}
	if rec := doReq(t, s, http.MethodPost, "/api/v1/tools/echo/rule", `{"mode":"aneh"}`); rec.Code != 422 {
		t.Fatalf("mode aneh: %d", rec.Code)
	}
	if rec := doReq(t, s, http.MethodPost, "/api/v1/tools/tidak-ada/rule", `{"mode":""}`); rec.Code != 404 {
		t.Fatalf("tool tak dikenal: %d", rec.Code)
	}
	// "Setujui selalu" pada persetujuan anggaran (bukan tool) ditolak.
	st.CreateTask("t9", "s9", "x", 1)
	st.CreateApproval("appr_b", "t9", "budget:continue", "task:t9", "{}", 0)
	if rec := doReq(t, s, http.MethodPost, "/api/v1/approvals/appr_b/decide", `{"decision":"always"}`); rec.Code != 422 {
		t.Fatalf("always pada anggaran: %d", rec.Code)
	}
}

func TestTeamBoard(t *testing.T) {
	s, st := testServer(t)
	rec := doReq(t, s, http.MethodGet, "/api/v1/team/board", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"active":0`) {
		t.Fatalf("papan kosong: %d %s", rec.Code, rec.Body.String())
	}
	st.CreateTask("induk", "s1", "riset lalu hitung", 1)
	st.CreateTask("b1", "ask:induk", "[Tugas dari agent IDNBot] cari data\n\nKerjakan bagianmu saja.", 1)
	st.SetTaskAgent("b1", "peneliti")
	st.FinishTask("b1", store.StateCompleted, "data ketemu", "")
	st.CreateTask("b2", "ask:induk", "[Tugas dari agent IDNBot] hitung\n\nKerjakan bagianmu saja.", 1)
	st.UpdateTaskState("b2", store.StateRunning)
	rec = doReq(t, s, http.MethodGet, "/api/v1/team/board", "")
	var j struct {
		Active int              `json:"active"`
		Work   []store.TeamWork `json:"work"`
	}
	json.Unmarshal(rec.Body.Bytes(), &j)
	if j.Active != 1 || len(j.Work) != 1 || len(j.Work[0].Parts) != 2 {
		t.Fatalf("papan: %s", rec.Body.String())
	}
	if p := j.Work[0].Parts[0]; p.Agent != "peneliti" || p.Prompt != "cari data" || p.Result != "data ketemu" {
		t.Fatalf("bagian: %+v", p)
	}
	if j.Work[0].Prompt != "riset lalu hitung" {
		t.Fatalf("induk: %+v", j.Work[0])
	}
}

func TestGroupLeadRouting(t *testing.T) {
	s, _ := testServer(t)
	doReq(t, s, http.MethodPost, "/api/v1/agents", `{"name":"Peneliti","memory_mode":"shared","enabled":true}`)
	doReq(t, s, http.MethodPost, "/api/v1/agents", `{"name":"Editor","memory_mode":"shared","enabled":true}`)
	if rec := doReq(t, s, http.MethodPost, "/api/v1/groups", `{"title":"Tim","members":["peneliti","editor"],"lead":"idnbot"}`); rec.Code != 422 {
		t.Fatalf("pemimpin bukan anggota harus ditolak: %d", rec.Code)
	}
	rec := doReq(t, s, http.MethodPost, "/api/v1/groups", `{"title":"Tim","members":["idnbot","peneliti","editor"],"lead":"idnbot"}`)
	var g struct {
		Session store.SessionInfo `json:"session"`
	}
	json.Unmarshal(rec.Body.Bytes(), &g)
	if rec.Code != 200 || g.Session.Lead != "idnbot" {
		t.Fatalf("grup: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(t, s, http.MethodGet, "/api/v1/sessions/"+g.Session.ID+"/info", ""); !strings.Contains(rec.Body.String(), `"lead":"idnbot"`) {
		t.Fatalf("info: %s", rec.Body.String())
	}
	agentsFor := func(msg string) []string {
		rec := doReq(t, s, http.MethodPost, "/api/v1/chat", `{"session_id":"`+g.Session.ID+`","message":"`+msg+`"}`)
		var cr chatResponse
		json.Unmarshal(rec.Body.Bytes(), &cr)
		return cr.Agents
	}
	if a := agentsFor("rencana minggu ini"); strings.Join(a, ",") != "idnbot" {
		t.Fatalf("tanpa sebutan hanya pemimpin: %v", a)
	}
	if a := agentsFor("@editor cek ejaan"); strings.Join(a, ",") != "editor" {
		t.Fatalf("sebutan langsung ke anggota: %v", a)
	}
	if a := agentsFor("@semua pendapat kalian?"); strings.Join(a, ",") != "idnbot,peneliti,editor" {
		t.Fatalf("@semua ke semua anggota: %v", a)
	}
}
