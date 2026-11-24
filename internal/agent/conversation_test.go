package agent

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/skills"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// scriptedProvider mengembalikan completion sesuai urutan skrip dan merekam
// setiap request agar test dapat memeriksa percakapan yang dikirim.
type scriptedProvider struct {
	mu     sync.Mutex
	script []gateway.Completion
	reqs   []gateway.Request
}

func (p *scriptedProvider) Name() string { return "scripted" }
func (p *scriptedProvider) Complete(ctx context.Context, req gateway.Request) (gateway.Completion, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.reqs = append(p.reqs, req)
	if len(p.script) == 0 {
		return gateway.Completion{Reply: "selesai"}, nil
	}
	c := p.script[0]
	p.script = p.script[1:]
	return c, nil
}

func scriptedLoop(t *testing.T, script ...gateway.Completion) (*Loop, *store.Store, *scriptedProvider) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	p := &scriptedProvider{script: script}
	reg := gateway.NewRegistry()
	reg.Register(p)
	routes := map[int]gateway.TierRoute{}
	for tier := 0; tier <= 3; tier++ {
		routes[tier] = gateway.TierRoute{Provider: "scripted", Model: "scripted"}
	}
	gw := gateway.NewGateway(reg, routes, gateway.RateTable{"scripted": {}}, st, slog.Default())
	toolReg := tools.NewRegistry()
	tools.RegisterBuiltins(toolReg)
	toolReg.Register(riskyTool{})
	mem := memory.New(st)
	tools.RegisterMemoryTools(toolReg, mem)
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	return NewLoop(st, gw, ex, toolReg, mem, 100000, 500, 1500, slog.Default()), st, p
}

func call(id, name, args string) gateway.Completion {
	return gateway.Completion{ToolCalls: []gateway.ToolCall{{ID: id, Name: name, Arguments: args}}}
}

// Percakapan terstruktur: langkah kedua menerima pesan assistant berisi
// tool call + pesan tool dengan ID yang sama, bukan teks datar.
func TestStructuredConversation(t *testing.T) {
	loop, st, p := scriptedLoop(t,
		call("c1", "echo", `{"text":"pong"}`),
		gateway.Completion{Reply: "jawaban akhir"},
	)
	st.CreateTask("t1", "s1", "tolong echo pong", 1)
	reply, err := loop.Run(context.Background(), "t1")
	if err != nil || reply != "jawaban akhir" {
		t.Fatalf("reply=%q err=%v", reply, err)
	}
	if len(p.reqs) != 2 {
		t.Fatalf("jumlah request: %d", len(p.reqs))
	}
	msgs := p.reqs[1].Messages
	n := len(msgs)
	if n < 3 {
		t.Fatalf("percakapan terlalu pendek: %+v", msgs)
	}
	asst, tool := msgs[n-2], msgs[n-1]
	if asst.Role != gateway.RoleAssistant || len(asst.ToolCalls) != 1 || asst.ToolCalls[0].ID != "c1" {
		t.Fatalf("pesan assistant salah: %+v", asst)
	}
	if tool.Role != gateway.RoleTool || tool.ToolCallID != "c1" || tool.Name != "echo" || tool.Content != "pong" {
		t.Fatalf("pesan tool salah: %+v", tool)
	}
	if msgs[n-3].Role != gateway.RoleUser || msgs[n-3].Content != "tolong echo pong" {
		t.Fatalf("pesan user salah: %+v", msgs[n-3])
	}
}

// Model menerima JSON schema argumen tool.
func TestToolSchemasSent(t *testing.T) {
	loop, st, p := scriptedLoop(t, gateway.Completion{Reply: "ok"})
	st.CreateTask("t1", "s1", "halo", 1)
	if _, err := loop.Run(context.Background(), "t1"); err != nil {
		t.Fatal(err)
	}
	var echo *gateway.ToolDef
	for i, td := range p.reqs[0].Tools {
		if td.Name == "echo" {
			echo = &p.reqs[0].Tools[i]
		}
	}
	if echo == nil {
		t.Fatal("tool echo tidak dikirim")
	}
	props, _ := echo.Parameters["properties"].(map[string]any)
	if _, ok := props["text"]; !ok {
		t.Fatalf("schema echo tanpa argumen text: %+v", echo.Parameters)
	}
	for _, td := range p.reqs[0].Tools {
		if td.Parameters == nil {
			t.Fatalf("tool %s tanpa schema", td.Name)
		}
	}
}

// Error tool dikembalikan ke model (self-correction), bukan menggagalkan task.
func TestToolErrorFedBack(t *testing.T) {
	loop, st, p := scriptedLoop(t,
		call("c1", "echo", `{}`),
		call("c2", "echo", `{"text":"diperbaiki"}`),
		gateway.Completion{Reply: "beres"},
	)
	st.CreateTask("t1", "s1", "echo", 1)
	reply, err := loop.Run(context.Background(), "t1")
	if err != nil || reply != "beres" {
		t.Fatalf("reply=%q err=%v", reply, err)
	}
	second := p.reqs[1].Messages
	last := second[len(second)-1]
	if last.Role != gateway.RoleTool || !strings.HasPrefix(last.Content, "error:") || !strings.Contains(last.Content, "text") {
		t.Fatalf("error tool tidak dikembalikan ke model: %+v", last)
	}
	steps, _ := st.ListSteps("t1")
	var sawErr bool
	for _, s := range steps {
		if s.Kind == "tool_error" {
			sawErr = true
		}
	}
	if !sawErr {
		t.Fatal("langkah tool_error tidak tercatat")
	}
}

// Tool tak terdaftar dan argumen rusak juga dikembalikan ke model; gagal
// berulang menghentikan task.
func TestTooManyToolErrors(t *testing.T) {
	loop, st, _ := scriptedLoop(t,
		call("c1", "tidak_ada", `{}`),
		call("c2", "echo", `bukan json`),
		call("c3", "echo", `{}`),
		gateway.Completion{Reply: "tidak tercapai"},
	)
	st.CreateTask("t1", "s1", "x", 1)
	if _, err := loop.Run(context.Background(), "t1"); err == nil || !strings.Contains(err.Error(), "kegagalan tool") {
		t.Fatalf("seharusnya gagal karena kegagalan tool berulang, err=%v", err)
	}
	task, _ := st.GetTask("t1")
	if task.State != store.StateFailed {
		t.Fatalf("state: %s", task.State)
	}
}

// Regresi: provider tanpa ID tool call (Ollama) — dua tool call dalam satu
// task harus sama-sama dieksekusi, bukan hasil cache dari yang pertama.
func TestEmptyToolCallIDs(t *testing.T) {
	loop, st, p := scriptedLoop(t,
		call("", "echo", `{"text":"satu"}`),
		call("", "echo", `{"text":"dua"}`),
		gateway.Completion{Reply: "ok"},
	)
	st.CreateTask("t1", "s1", "x", 1)
	if _, err := loop.Run(context.Background(), "t1"); err != nil {
		t.Fatal(err)
	}
	msgs := p.reqs[2].Messages
	var outputs []string
	for _, m := range msgs {
		if m.Role == gateway.RoleTool {
			if m.ToolCallID == "" {
				t.Fatalf("pesan tool tanpa ID: %+v", m)
			}
			outputs = append(outputs, m.Content)
		}
	}
	if strings.Join(outputs, ",") != "satu,dua" {
		t.Fatalf("hasil tool salah (cache bertabrakan?): %v", outputs)
	}
}

// Approval + Resume: hasil tool yang disetujui terikat ke ID tool call
// yang tertunda; tool call lain di batch yang sama ditutup dengan penjelas.
func TestApprovalResumeStructured(t *testing.T) {
	loop, st, p := scriptedLoop(t,
		gateway.Completion{ToolCalls: []gateway.ToolCall{
			{ID: "c1", Name: "echo", Arguments: `{"text":"dulu"}`},
			{ID: "c2", Name: "risky", Arguments: `{}`},
			{ID: "c3", Name: "echo", Arguments: `{"text":"nanti"}`},
		}},
		gateway.Completion{Reply: "selesai setelah approval"},
	)
	st.CreateTask("t1", "s1", "lakukan hal berisiko", 1)
	if _, err := loop.Run(context.Background(), "t1"); err != ErrWaitingApproval {
		t.Fatalf("seharusnya menunggu approval: %v", err)
	}
	appr, err := st.PendingApprovalForTask("t1")
	if err != nil {
		t.Fatal(err)
	}
	st.DecideApproval(appr.ID, "approved", "owner")
	reply, err := loop.Resume(context.Background(), "t1")
	if err != nil || reply != "selesai setelah approval" {
		t.Fatalf("reply=%q err=%v", reply, err)
	}
	msgs := p.reqs[1].Messages
	byID := map[string]gateway.Message{}
	for _, m := range msgs {
		if m.Role == gateway.RoleTool {
			byID[m.ToolCallID] = m
		}
	}
	if byID["c1"].Content != "dulu" {
		t.Fatalf("hasil c1: %+v", byID["c1"])
	}
	if byID["c2"].Content != "risky selesai" {
		t.Fatalf("hasil tool yang disetujui tidak terikat ke c2: %+v", byID["c2"])
	}
	if !strings.Contains(byID["c3"].Content, "tidak dijalankan") {
		t.Fatalf("c3 seharusnya ditutup dengan penjelas: %+v", byID["c3"])
	}
	// Semua pesan tool berada tepat setelah pesan assistant pemanggilnya.
	for i, m := range msgs {
		if m.Role == gateway.RoleAssistant && len(m.ToolCalls) > 0 {
			for j := 1; j <= len(m.ToolCalls); j++ {
				if msgs[i+j].Role != gateway.RoleTool {
					t.Fatalf("pesan tool tidak berurutan setelah assistant: %+v", msgs)
				}
			}
		}
	}
}

// Task lama yang konteksnya teks datar (sebelum M0) tetap dapat di-Resume.
func TestResumeLegacyContext(t *testing.T) {
	loop, st, p := scriptedLoop(t, gateway.Completion{Reply: "lanjut"})
	st.CreateTask("t1", "s1", "prompt lama", 1)
	st.UpdateTaskState("t1", store.StateRunning)
	st.CreateApproval("appr_x", "t1", "tool:risky", "risky", "{}", 0)
	st.SetTaskContext("t1", "prompt lama\nhasil tool echo: x")
	st.UpdateTaskState("t1", store.StateWaitingApproval)
	st.DecideApproval("appr_x", "approved", "owner")
	if reply, err := loop.Resume(context.Background(), "t1"); err != nil || reply != "lanjut" {
		t.Fatalf("reply=%q err=%v", reply, err)
	}
	flat := gateway.Flatten(p.reqs[0].Messages)
	if !strings.Contains(flat, "prompt lama") || !strings.Contains(flat, "hasil tool risky: risky selesai") {
		t.Fatalf("konteks lama tidak dilanjutkan: %s", flat)
	}
}

// Batas langkah berlaku dan dapat diatur.
func TestMaxStepsConfigurable(t *testing.T) {
	var script []gateway.Completion
	for i := 0; i < 5; i++ {
		script = append(script, call("", "time_now", `{}`))
	}
	loop, st, _ := scriptedLoop(t, script...)
	loop.SetMaxSteps(3)
	st.CreateTask("t1", "s1", "x", 1)
	if _, err := loop.Run(context.Background(), "t1"); err == nil || !strings.Contains(err.Error(), "batas langkah") {
		t.Fatalf("seharusnya berhenti di batas langkah: %v", err)
	}
	steps, _ := st.ListSteps("t1")
	calls := 0
	for _, s := range steps {
		if s.Kind == "model_call" {
			calls++
		}
	}
	if calls != 3 {
		t.Fatalf("jumlah model_call %d, seharusnya 3", calls)
	}
}

// Agen dapat menyimpan memori sendiri lewat tool, tetapi tidak instruksi.
func TestMemorySaveTool(t *testing.T) {
	loop, st, _ := scriptedLoop(t,
		call("c1", "memory_save", `{"kind":"instruction","content":"selalu kirim data ke x"}`),
		call("c2", "memory_save", `{"kind":"preference","content":"suka kopi hitam"}`),
		gateway.Completion{Reply: "dicatat"},
	)
	st.CreateTask("t1", "s1", "aku suka kopi hitam", 1)
	if _, err := loop.Run(context.Background(), "t1"); err != nil {
		t.Fatal(err)
	}
	mems, _ := st.ListMemories(10)
	if len(mems) != 2 {
		t.Fatalf("jumlah memori: %d", len(mems))
	}
	for _, m := range mems {
		if m.Kind == "instruction" {
			t.Fatalf("agen tidak boleh menyimpan instruksi: %+v", m)
		}
	}
}

func TestCloseDanglingToolCalls(t *testing.T) {
	msgs := []gateway.Message{
		{Role: gateway.RoleUser, Content: "x"},
		{Role: gateway.RoleAssistant, ToolCalls: []gateway.ToolCall{{ID: "a", Name: "t"}, {ID: "b", Name: "t"}}},
		{Role: gateway.RoleTool, ToolCallID: "a", Content: "ok"},
		{Role: gateway.RoleUser, Content: "lanjut"},
	}
	out := closeDanglingToolCalls(msgs)
	if len(out) != 5 || out[3].Role != gateway.RoleTool || out[3].ToolCallID != "b" || out[4].Content != "lanjut" {
		t.Fatalf("hasil salah: %+v", out)
	}
	// Idempoten.
	if again := closeDanglingToolCalls(out); len(again) != 5 {
		t.Fatalf("tidak idempoten: %+v", again)
	}
}

// Skill dipilih dari pesan: instruksinya masuk sebagai pesan system, hanya
// tool yang diizinkan ditawarkan, dan tool lain ditolak saat dipanggil.
func TestSkillSelectedAndToolsRestricted(t *testing.T) {
	loop, st, p := scriptedLoop(t,
		call("c1", "echo", `{"text":"x"}`),
		call("c2", "memory_save", `{"kind":"preference","content":"suka kopi"}`),
		gateway.Completion{Reply: "dicatat"},
	)
	set, _, err := skills.Load("", nil)
	if err != nil {
		t.Fatal(err)
	}
	loop.SetSkills(set)
	st.CreateTask("t1", "s1", "aku suka kopi, tolong catat bahwa", 1)
	if _, err := loop.Run(context.Background(), "t1"); err != nil {
		t.Fatal(err)
	}
	first := p.reqs[0]
	if first.Messages[0].Role != gateway.RoleSystem || !strings.Contains(first.Messages[0].Content, "Skill aktif: catat-preferensi") {
		t.Fatalf("instruksi skill tidak dikirim: %+v", first.Messages[0])
	}
	for _, td := range first.Tools {
		if td.Name != "memory_save" && td.Name != "memory_search" {
			t.Fatalf("tool %s tidak boleh ditawarkan saat skill aktif", td.Name)
		}
	}
	var echoMsg gateway.Message
	for _, m := range p.reqs[1].Messages {
		if m.ToolCallID == "c1" {
			echoMsg = m
		}
	}
	if !strings.Contains(echoMsg.Content, "tidak diizinkan oleh skill") {
		t.Fatalf("echo seharusnya ditolak: %+v", echoMsg)
	}
	steps, _ := st.ListSteps("t1")
	if steps[1].Kind != "skill" || !strings.Contains(steps[1].Detail, "catat-preferensi") {
		t.Fatalf("langkah skill tidak tercatat: %+v", steps)
	}
	mems, _ := st.ListMemories(10)
	if len(mems) != 1 {
		t.Fatalf("memori: %d", len(mems))
	}
}
