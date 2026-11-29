package api

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/channel"
	"github.com/agungmyid-git/idnbot/internal/eval"
	"github.com/agungmyid-git/idnbot/internal/evolve"
	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/skills"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

func testServer(t *testing.T) (*Server, *store.Store) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	reg := gateway.NewRegistry()
	reg.Register(gateway.MockProvider{})
	routes := map[int]gateway.TierRoute{
		0: {Provider: "mock-local", Model: "mock"},
		1: {Provider: "mock-local", Model: "mock"},
		2: {Provider: "mock-local", Model: "mock"},
		3: {Provider: "mock-local", Model: "mock"},
	}
	gw := gateway.NewGateway(reg, routes, gateway.RateTable{}, st, slog.Default())
	toolReg := tools.NewRegistry()
	tools.RegisterBuiltins(toolReg)
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	mem := memory.New(st)
	loop := agent.NewLoop(st, gw, ex, toolReg, mem, 100000, 500, 1500, slog.Default())
	return New(st, loop, toolReg, mem, "", t.TempDir(), slog.Default()), st
}

func doReq(t *testing.T, s *Server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var buf *bytes.Buffer
	if body != "" {
		buf = bytes.NewBufferString(body)
	} else {
		buf = bytes.NewBuffer(nil)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, buf)
	req.RemoteAddr = "127.0.0.1:12345" // IDNBot hanya mendengarkan di loopback
	s.Handler().ServeHTTP(rec, req)
	return rec
}

// waitTask menunggu task mencapai state terminal.
func waitTask(t *testing.T, st *store.Store, id string) *store.Task {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		task, err := st.GetTask(id)
		if err == nil && store.IsTerminal(task.State) {
			return task
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("task %s tidak selesai dalam 5 detik", id)
	return nil
}

func TestHealth(t *testing.T) {
	s, _ := testServer(t)
	rec := doReq(t, s, http.MethodGet, "/healthz", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health: %d", rec.Code)
	}
}

func TestDashboard(t *testing.T) {
	s, _ := testServer(t)
	rec := doReq(t, s, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("dashboard: %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("IDNBot")) {
		t.Fatal("dashboard tidak memuat judul IDNBot")
	}
}

func TestChatAsync(t *testing.T) {
	s, st := testServer(t)
	rec := doReq(t, s, http.MethodPost, "/api/v1/chat", `{"message":"halo","channel":"dashboard"}`)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("chat async seharusnya 202, dapat %d: %s", rec.Code, rec.Body.String())
	}
	var resp chatResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.TaskID == "" || resp.State != "queued" {
		t.Fatalf("respons tidak sesuai: %+v", resp)
	}
	task := waitTask(t, st, resp.TaskID)
	if task.State != "completed" {
		t.Fatalf("state: %s (%s)", task.State, task.Error)
	}
	// Pesan asisten tersimpan di sesi — ditulis handler sesaat SETELAH task
	// selesai, jadi tunggu sebentar (tanpa ini test sesekali gagal).
	var msgs []store.Message
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if msgs, _ = st.Messages(resp.SessionID); len(msgs) >= 2 {
			break
		}
	}
	if len(msgs) != 2 || msgs[1].Role != "assistant" {
		t.Fatalf("pesan sesi: %+v", msgs)
	}
}

func TestChatRemember(t *testing.T) {
	s, st := testServer(t)
	rec := doReq(t, s, http.MethodPost, "/api/v1/chat", `{"message":"ingat: saya suka teh"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("chat ingat: %d: %s", rec.Code, rec.Body.String())
	}
	var resp chatResponse
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Reply == "" || resp.State != "completed" {
		t.Fatalf("respons ingat: %+v", resp)
	}
	mems, _ := st.ListMemories(10)
	if len(mems) != 1 {
		t.Fatalf("memori: %d", len(mems))
	}
}

func TestChatValidation(t *testing.T) {
	s, _ := testServer(t)
	rec := doReq(t, s, http.MethodPost, "/api/v1/chat", `{"message":""}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("pesan kosong seharusnya 422, dapat %d", rec.Code)
	}
}

func TestTasksAndCancel(t *testing.T) {
	s, st := testServer(t)
	rec := doReq(t, s, http.MethodPost, "/api/v1/chat", `{"message":"halo"}`)
	var resp chatResponse
	json.Unmarshal(rec.Body.Bytes(), &resp)
	waitTask(t, st, resp.TaskID)
	rec = doReq(t, s, http.MethodGet, "/api/v1/tasks", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list tasks: %d", rec.Code)
	}
	var list struct {
		Tasks []store.Task `json:"tasks"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Tasks) != 1 {
		t.Fatalf("jumlah task: %d", len(list.Tasks))
	}
	rec = doReq(t, s, http.MethodGet, "/api/v1/tasks/"+list.Tasks[0].ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get task: %d", rec.Code)
	}
	// Cancel task yang sudah terminal → 404.
	rec = doReq(t, s, http.MethodPost, "/api/v1/tasks/"+list.Tasks[0].ID+"/cancel", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cancel task terminal seharusnya 404, dapat %d", rec.Code)
	}
}

func TestCostsAndTools(t *testing.T) {
	s, st := testServer(t)
	rec := doReq(t, s, http.MethodPost, "/api/v1/chat", `{"message":"halo"}`)
	var resp chatResponse
	json.Unmarshal(rec.Body.Bytes(), &resp)
	waitTask(t, st, resp.TaskID)
	rec = doReq(t, s, http.MethodGet, "/api/v1/costs", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("costs: %d", rec.Code)
	}
	var costs struct {
		MonthTotal int `json:"month_total_idr"`
	}
	json.Unmarshal(rec.Body.Bytes(), &costs)
	if costs.MonthTotal != 0 {
		t.Fatalf("total bulan: %d", costs.MonthTotal)
	}
	rec = doReq(t, s, http.MethodGet, "/api/v1/tools", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("tools: %d", rec.Code)
	}
	var toolsResp struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	json.Unmarshal(rec.Body.Bytes(), &toolsResp)
	if len(toolsResp.Tools) != 2 {
		t.Fatalf("jumlah tool: %d", len(toolsResp.Tools))
	}
}

func TestSchedules(t *testing.T) {
	s, _ := testServer(t)
	rec := doReq(t, s, http.MethodPost, "/api/v1/schedules", `{"name":"tes","cron_expr":"0 9 * * *","prompt":"halo"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create schedule: %d: %s", rec.Code, rec.Body.String())
	}
	rec = doReq(t, s, http.MethodPost, "/api/v1/schedules", `{"name":"buruk","cron_expr":"xx","prompt":"halo"}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("cron tidak valid seharusnya 422, dapat %d", rec.Code)
	}
	rec = doReq(t, s, http.MethodGet, "/api/v1/schedules", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list schedules: %d", rec.Code)
	}
}

func TestMemoryAPI(t *testing.T) {
	s, _ := testServer(t)
	rec := doReq(t, s, http.MethodPost, "/api/v1/memory", `{"kind":"preference","content":"suka teh hangat"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create memory: %d: %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Memory store.Memory `json:"memory"`
	}
	json.Unmarshal(rec.Body.Bytes(), &created)
	rec = doReq(t, s, http.MethodPut, "/api/v1/memory/"+created.Memory.ID, `{"content":"suka teh dingin"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update memory: %d", rec.Code)
	}
	rec = doReq(t, s, http.MethodGet, "/api/v1/memory", "")
	var list struct {
		Memories []store.Memory `json:"memories"`
	}
	json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list.Memories) != 1 || list.Memories[0].Content != "suka teh dingin" {
		t.Fatalf("list memory: %+v", list.Memories)
	}
	rec = doReq(t, s, http.MethodDelete, "/api/v1/memory/"+created.Memory.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete memory: %d", rec.Code)
	}
	rec = doReq(t, s, http.MethodGet, "/api/v1/memory", "")
	json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list.Memories) != 0 {
		t.Fatalf("memori yang dihapus masih ada: %+v", list.Memories)
	}
}

func TestSessionsAndExport(t *testing.T) {
	s, st := testServer(t)
	rec := doReq(t, s, http.MethodPost, "/api/v1/chat", `{"message":"halo"}`)
	var resp chatResponse
	json.Unmarshal(rec.Body.Bytes(), &resp)
	waitTask(t, st, resp.TaskID)
	rec = doReq(t, s, http.MethodGet, "/api/v1/sessions", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("sessions: %d", rec.Code)
	}
	// Balasan asisten disimpan sesaat setelah task selesai — tunggu.
	var msgs struct {
		Messages []store.Message `json:"messages"`
	}
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		rec = doReq(t, s, http.MethodGet, "/api/v1/sessions/"+resp.SessionID+"/messages", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("session messages: %d", rec.Code)
		}
		json.Unmarshal(rec.Body.Bytes(), &msgs)
		if len(msgs.Messages) >= 2 || time.Now().After(deadline) {
			break
		}
	}
	if len(msgs.Messages) != 2 {
		t.Fatalf("pesan: %d", len(msgs.Messages))
	}
	rec = doReq(t, s, http.MethodGet, "/api/v1/export", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("export: %d", rec.Code)
	}
	var exp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &exp); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"memories", "sessions", "messages", "tasks", "cost_records", "schedules", "approvals", "audit"} {
		if _, ok := exp[key]; !ok {
			t.Fatalf("ekspor tidak memuat %s", key)
		}
	}
}

func TestAuditAndTelegramStatus(t *testing.T) {
	s, st := testServer(t)
	rec := doReq(t, s, http.MethodPost, "/api/v1/chat", `{"message":"jam berapa sekarang?"}`)
	var resp chatResponse
	json.Unmarshal(rec.Body.Bytes(), &resp)
	waitTask(t, st, resp.TaskID)
	rec = doReq(t, s, http.MethodGet, "/api/v1/audit", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("audit: %d", rec.Code)
	}
	var audit struct {
		Entries []store.AuditEntry `json:"entries"`
	}
	json.Unmarshal(rec.Body.Bytes(), &audit)
	found := false
	for _, e := range audit.Entries {
		if e.Action == "tool:time_now" {
			found = true
		}
	}
	if !found {
		t.Fatalf("audit tidak mencatat eksekusi tool: %+v", audit.Entries)
	}
	rec = doReq(t, s, http.MethodGet, "/api/v1/telegram/status", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("telegram status: %d", rec.Code)
	}
	var tg struct {
		Status string `json:"status"`
	}
	json.Unmarshal(rec.Body.Bytes(), &tg)
	if tg.Status != "not_configured" {
		t.Fatalf("status Telegram: %s", tg.Status)
	}
	if rec := doReq(t, s, http.MethodGet, "/api/v1/whatsapp/status", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("endpoint WhatsApp seharusnya sudah dihapus: %d", rec.Code)
	}
}

func TestAuth(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	reg := gateway.NewRegistry()
	reg.Register(gateway.MockProvider{})
	gw := gateway.NewGateway(reg, map[int]gateway.TierRoute{0: {Provider: "mock-local", Model: "mock"}}, gateway.RateTable{}, st, slog.Default())
	toolReg := tools.NewRegistry()
	tools.RegisterBuiltins(toolReg)
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	mem := memory.New(st)
	loop := agent.NewLoop(st, gw, ex, toolReg, mem, 100000, 500, 1500, slog.Default())
	s := New(st, loop, toolReg, mem, "rahasia", t.TempDir(), slog.Default())

	// Tanpa token → 401.
	rec := doReq(t, s, http.MethodGet, "/api/v1/tasks", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa token seharusnya 401, dapat %d", rec.Code)
	}
	// Token salah → 401.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Authorization", "Bearer salah")
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("token salah seharusnya 401, dapat %d", rec.Code)
	}
	// Token benar → 200.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Authorization", "Bearer rahasia")
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("token benar seharusnya 200, dapat %d", rec.Code)
	}
	// Halaman dashboard tampil tanpa token (berisi layar login, tanpa data).
	rec = doReq(t, s, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `id="login"`) {
		t.Fatalf("halaman dashboard harus tampil agar bisa login, dapat %d", rec.Code)
	}
	// Health tetap publik.
	rec = doReq(t, s, http.MethodGet, "/healthz", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health seharusnya publik, dapat %d", rec.Code)
	}
}

func TestBackup(t *testing.T) {
	s, st := testServer(t)
	// Isi data dulu.
	if _, err := memory.New(st).Save("fact", "data untuk backup"); err != nil {
		t.Fatal(err)
	}
	rec := doReq(t, s, http.MethodPost, "/api/v1/backup", "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("backup: %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Name      string `json:"name"`
		SizeBytes int64  `json:"size_bytes"`
	}
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.SizeBytes == 0 || !strings.HasSuffix(resp.Name, ".zip") {
		t.Fatalf("backup: %+v", resp)
	}
	// Isi cadangan dapat diperiksa dan memuat data.
	rec = doReq(t, s, http.MethodGet, "/api/v1/backups/"+resp.Name+"/info", "")
	var sum struct {
		Memories int `json:"memories"`
	}
	json.Unmarshal(rec.Body.Bytes(), &sum)
	if rec.Code != http.StatusOK || sum.Memories != 1 {
		t.Fatalf("info: %d %s", rec.Code, rec.Body.String())
	}
	// Unduh.
	rec = doReq(t, s, http.MethodGet, "/api/v1/backups/"+resp.Name, "")
	if rec.Code != http.StatusOK || int64(rec.Body.Len()) != resp.SizeBytes {
		t.Fatalf("unduh: %d %d", rec.Code, rec.Body.Len())
	}
	downloaded := rec.Body.Bytes()
	// Nama berbahaya ditolak.
	if rec = doReq(t, s, http.MethodGet, "/api/v1/backups/..%2Fidnbot.db", ""); rec.Code == http.StatusOK {
		t.Fatal("path traversal tidak ditolak")
	}
	// Unggah ulang berkas yang sama → diperiksa dan tercatat.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "cadangan.zip")
	fw.Write(downloaded)
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backups/upload", &buf)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", mw.FormDataContentType())
	up := httptest.NewRecorder()
	s.Handler().ServeHTTP(up, req)
	if up.Code != http.StatusCreated {
		t.Fatalf("unggah: %d %s", up.Code, up.Body.String())
	}
	// Daftar cadangan: buatan + unggahan.
	rec = doReq(t, s, http.MethodGet, "/api/v1/backups", "")
	var list struct {
		Backups []struct {
			Name string `json:"name"`
			Kind string `json:"kind"`
		} `json:"backups"`
	}
	json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list.Backups) != 2 {
		t.Fatalf("jumlah backup: %+v", list.Backups)
	}
	// Hapus.
	if rec = doReq(t, s, http.MethodDelete, "/api/v1/backups/"+resp.Name, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("hapus: %d", rec.Code)
	}
}

func TestMetrics(t *testing.T) {
	s, st := testServer(t)
	if _, err := memory.New(st).Save("fact", "metrik"); err != nil {
		t.Fatal(err)
	}
	rec := doReq(t, s, http.MethodGet, "/metrics", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("metrics: %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"idnbot_up 1", `idnbot_tasks_total{state="completed"}`, "idnbot_memories_total 1", "idnbot_cost_month_idr", "idnbot_uptime_seconds"} {
		if !strings.Contains(body, want) {
			t.Fatalf("metrik tidak memuat %q:\n%s", want, body)
		}
	}
}

func TestListSkills(t *testing.T) {
	s, _ := testServer(t)
	rec := doReq(t, s, "GET", "/api/v1/skills", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"skills":[]`) {
		t.Fatalf("tanpa skill: %d %s", rec.Code, rec.Body.String())
	}
	set, rejected, err := skills.Load("", nil)
	if err != nil {
		t.Fatal(err)
	}
	s.SetSkills(set, rejected)
	rec = doReq(t, s, "GET", "/api/v1/skills", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"name":"ringkasan-pagi"`) {
		t.Fatalf("daftar skill: %d %s", rec.Code, rec.Body.String())
	}
}

func TestEvalEndpoints(t *testing.T) {
	s, st := testServer(t)
	if rec := doReq(t, s, "POST", "/api/v1/evals/run", ""); rec.Code != 503 {
		t.Fatalf("tanpa evaluator: %d", rec.Code)
	}
	if rec := doReq(t, s, "GET", "/api/v1/evals", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"evals":[]`) {
		t.Fatalf("daftar kosong: %d %s", rec.Code, rec.Body.String())
	}
	st.CreateEvalRun("eval_x")
	st.FinishEvalRun("eval_x", "completed", "{}", "Tier 0 hanya lulus 0%")
	if rec := doReq(t, s, "GET", "/api/v1/evals/eval_x", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "pending") {
		t.Fatalf("detail: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(t, s, "POST", "/api/v1/evals/eval_x/decide", `{"decision":"mungkin"}`); rec.Code != 422 {
		t.Fatalf("keputusan tidak valid: %d", rec.Code)
	}
	if rec := doReq(t, s, "POST", "/api/v1/evals/eval_x/decide", `{"decision":"accepted"}`); rec.Code != 200 || !strings.Contains(rec.Body.String(), "accepted") {
		t.Fatalf("terima: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(t, s, "POST", "/api/v1/evals/eval_x/decide", `{"decision":"rejected"}`); rec.Code != 409 {
		t.Fatalf("putuskan ulang harus 409: %d", rec.Code)
	}
	if rec := doReq(t, s, "POST", "/api/v1/evals/tidak-ada/decide", `{"decision":"accepted"}`); rec.Code != 404 {
		t.Fatalf("tidak ada: %d", rec.Code)
	}

	// Dengan evaluator (provider mock): run dimulai async.
	s.SetEvaluator(eval.NewRunner(st, s.loop, []eval.Case{{ID: "a", Prompt: "halo", ExpectAny: []string{"halo"}}}, []int{0}, slog.Default()))
	rec := doReq(t, s, "POST", "/api/v1/evals/run", "")
	if rec.Code != 202 || !strings.Contains(rec.Body.String(), "eval_") {
		t.Fatalf("mulai evaluasi: %d %s", rec.Code, rec.Body.String())
	}
	var started struct {
		EvalID string `json:"eval_id"`
	}
	json.Unmarshal(rec.Body.Bytes(), &started)
	deadline := time.Now().Add(5 * time.Second)
	for {
		run, err := st.GetEvalRun(started.EvalID)
		if err == nil && run.Status == "completed" {
			if !strings.Contains(run.Report, `"passed":1`) {
				t.Fatalf("laporan: %s", run.Report)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("evaluasi tidak selesai")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestSkillProposalEndpoints(t *testing.T) {
	s, st := testServer(t)
	if rec := doReq(t, s, "POST", "/api/v1/skill-proposals/draft", ""); rec.Code != 503 {
		t.Fatalf("tanpa drafter: %d", rec.Code)
	}
	if rec := doReq(t, s, "GET", "/api/v1/skill-proposals", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"proposals":[]`) {
		t.Fatalf("daftar: %d %s", rec.Code, rec.Body.String())
	}
	dir := t.TempDir()
	d := evolve.New(st, nil, evolve.Config{SkillsDir: dir}, slog.Default())
	d.Current = func() *skills.Set { set, _, _ := skills.Load(dir, nil); return set }
	d.Tools = func() []string { return []string{"time_now"} }
	s.SetSkillDrafter(d)
	// Data belum cukup → 200 tanpa draf (model tidak dipanggil).
	if rec := doReq(t, s, "POST", "/api/v1/skill-proposals/draft", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "belum cukup") {
		t.Fatalf("draf tanpa data: %d %s", rec.Code, rec.Body.String())
	}
	st.CreateSkillProposal("skp_0123456789abcdef", "cek-cuaca", "---\nname: cek-cuaca\ndescription: Cuaca\ntriggers: cuaca hari ini\ntools: time_now\n---\n1. langkah\n", "uji")
	if rec := doReq(t, s, "POST", "/api/v1/skill-proposals/skp_0123456789abcdef/decide", `{"decision":"mungkin"}`); rec.Code != 422 {
		t.Fatalf("keputusan tidak valid: %d", rec.Code)
	}
	if rec := doReq(t, s, "POST", "/api/v1/skill-proposals/skp_0123456789abcdef/decide", `{"decision":"approved"}`); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"approved"`) {
		t.Fatalf("setujui: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(t, s, "POST", "/api/v1/skill-proposals/skp_0123456789abcdef/decide", `{"decision":"approved"}`); rec.Code != 409 {
		t.Fatalf("setujui ulang: %d", rec.Code)
	}
	if rec := doReq(t, s, "POST", "/api/v1/skill-proposals/skp_0123456789abcdef/revert", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"reverted"`) {
		t.Fatalf("nonaktifkan: %d %s", rec.Code, rec.Body.String())
	}
}

func TestHealthIdentifiesAndShutdown(t *testing.T) {
	s, _ := testServer(t)
	rec := doReq(t, s, http.MethodGet, "/healthz", "")
	if !strings.Contains(rec.Body.String(), `"app":"idnbot"`) {
		t.Fatalf("healthz harus mengenalkan diri: %s", rec.Body.String())
	}
	if rec := doReq(t, s, http.MethodPost, "/api/v1/shutdown", ""); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("tanpa fungsi shutdown: %d", rec.Code)
	}
	done := make(chan struct{})
	s.SetShutdown(func() { close(done) })
	if rec := doReq(t, s, http.MethodPost, "/api/v1/shutdown", ""); rec.Code != http.StatusAccepted {
		t.Fatalf("shutdown: %d", rec.Code)
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("fungsi shutdown tidak dipanggil")
	}
}

// fakeTG meniru kanal Telegram yang terhubung untuk uji masuk lewat kode.
type fakeTG struct{ sent []string }

func (f *fakeTG) Status() channel.TelegramStatus {
	return channel.TelegramStatus{Status: "connected", Bot: "@uji_bot", Owner: "777"}
}
func (f *fakeTG) SelfID() string { return "777" }
func (f *fakeTG) Send(_ context.Context, to, text string) error {
	f.sent = append(f.sent, to+"|"+text)
	return nil
}

func TestTelegramLogin(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	reg := gateway.NewRegistry()
	reg.Register(gateway.MockProvider{})
	gw := gateway.NewGateway(reg, map[int]gateway.TierRoute{0: {Provider: "mock-local", Model: "mock"}}, gateway.RateTable{}, st, slog.Default())
	toolReg := tools.NewRegistry()
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	mem := memory.New(st)
	loop := agent.NewLoop(st, gw, ex, toolReg, mem, 100000, 500, 1500, slog.Default())
	s := New(st, loop, toolReg, mem, "rahasia", t.TempDir(), slog.Default())
	do := func(method, path, body, bearer string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:12345"
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		return rec
	}
	// Tanpa Telegram: hanya token.
	if rec := do("GET", "/api/v1/auth/methods", "", ""); !strings.Contains(rec.Body.String(), `"telegram":false`) {
		t.Fatalf("methods tanpa telegram: %s", rec.Body.String())
	}
	if rec := do("POST", "/api/v1/auth/code", "", ""); rec.Code != http.StatusConflict {
		t.Fatalf("kode tanpa telegram: %d", rec.Code)
	}
	tg := &fakeTG{}
	s.SetTelegram(tg)
	if rec := do("POST", "/api/v1/auth/code", "", ""); rec.Code != http.StatusOK || len(tg.sent) != 1 {
		t.Fatalf("kirim kode: %d %s", rec.Code, rec.Body.String())
	}
	code := regexp.MustCompile(`\d{6}`).FindString(tg.sent[0])
	if !strings.HasPrefix(tg.sent[0], "777|") || code == "" {
		t.Fatalf("pesan kode: %q", tg.sent[0])
	}
	if rec := do("POST", "/api/v1/auth/verify", `{"code":"abc"}`, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("kode salah diterima: %d", rec.Code)
	}
	rec := do("POST", "/api/v1/auth/verify", `{"code":"`+code+`","remember":true}`, "")
	var out struct {
		Token string `json:"token"`
	}
	json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code != http.StatusOK || !strings.HasPrefix(out.Token, "s1.") {
		t.Fatalf("verifikasi: %d %s", rec.Code, rec.Body.String())
	}
	// Sesi membuka API yang dilindungi; kode tidak bisa dipakai ulang.
	if rec := do("GET", "/api/v1/tasks", "", out.Token); rec.Code != http.StatusOK {
		t.Fatalf("sesi ditolak: %d", rec.Code)
	}
	if rec := do("POST", "/api/v1/auth/verify", `{"code":"`+code+`"}`, ""); rec.Code != http.StatusUnauthorized {
		t.Fatal("kode dipakai dua kali")
	}
}
