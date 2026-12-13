package agent

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// funcProvider menjawab lewat fungsi — aman dipanggil bersamaan, sehingga
// cocok untuk menguji agent yang bekerja paralel (urutan tidak tetap).
type funcProvider struct {
	mu   sync.Mutex
	reqs []gateway.Request
	fn   func(req gateway.Request) gateway.Completion
	// slow (opsional) menunda jawaban bagian; seperti provider sungguhan,
	// berhenti dengan galat begitu ctx dibatalkan.
	slow time.Duration
}

func (p *funcProvider) Name() string { return "scripted" }
func (p *funcProvider) Complete(ctx context.Context, req gateway.Request) (gateway.Completion, error) {
	p.mu.Lock()
	p.reqs = append(p.reqs, req)
	p.mu.Unlock()
	if p.slow > 0 && strings.Contains(lastMsg(req).Content, "[Tugas dari agent") {
		select {
		case <-time.After(p.slow):
		case <-ctx.Done():
			return gateway.Completion{}, ctx.Err()
		}
	}
	return p.fn(req), nil
}

func funcLoop(t *testing.T, fn func(gateway.Request) gateway.Completion) (*Loop, *store.Store, *funcProvider) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	p := &funcProvider{fn: fn}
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
	ex := tools.NewExecutor(st, toolReg, slog.Default())
	l := NewLoop(st, gw, ex, toolReg, mem, 100000, 500, 1500, slog.Default())
	l.noSummary = true
	if err := RegisterDelegate(toolReg, l); err != nil {
		t.Fatal(err)
	}
	if err := RegisterAskAgent(toolReg, l); err != nil {
		t.Fatal(err)
	}
	if err := RegisterHandoff(toolReg, l); err != nil {
		t.Fatal(err)
	}
	if err := RegisterMessageAgent(toolReg, l); err != nil {
		t.Fatal(err)
	}
	for _, a := range []store.Agent{
		{ID: "peneliti", Name: "Peneliti", Emoji: "🔎", Role: "riset", MemoryMode: store.MemoryShared, Enabled: true},
		{ID: "analis", Name: "Analis", Emoji: "📊", Role: "angka", MemoryMode: store.MemoryShared, Enabled: true},
		{ID: "penulis", Name: "Penulis", Emoji: "✍️", Role: "tulisan", MemoryMode: store.MemoryShared, Enabled: true},
	} {
		st.SaveAgent(a)
	}
	return l, st, p
}

func lastMsg(req gateway.Request) gateway.Message { return req.Messages[len(req.Messages)-1] }

func hasTool(req gateway.Request, name string) bool {
	for _, td := range req.Tools {
		if td.Name == name {
			return true
		}
	}
	return false
}

// Pekerjaan dibagi ke tiga agent, dikerjakan bersamaan, hasilnya kembali
// berurutan ke agent pemimpin.
func TestDelegateParallel(t *testing.T) {
	var cur, peak int32
	loop, st, p := funcLoop(t, func(req gateway.Request) gateway.Completion {
		last := lastMsg(req)
		switch {
		case strings.Contains(last.Content, "[Tugas dari agent"):
			n := atomic.AddInt32(&cur, 1)
			for {
				old := atomic.LoadInt32(&peak)
				if n <= old || atomic.CompareAndSwapInt32(&peak, old, n) {
					break
				}
			}
			time.Sleep(300 * time.Millisecond)
			atomic.AddInt32(&cur, -1)
			if hasTool(req, DelegateTool) || hasTool(req, AskAgentTool) || hasTool(req, "risky") {
				return gateway.Completion{Reply: "BOCOR: tool terlarang ditawarkan"}
			}
			part := strings.SplitN(strings.TrimPrefix(last.Content, "[Tugas dari agent IDNBot] "), "\n", 2)[0]
			return gateway.Completion{Reply: "hasil " + part}
		case last.Role == gateway.RoleTool:
			return gateway.Completion{Reply: "Gabungan:\n" + last.Content}
		default:
			return call("d1", DelegateTool, `{"tasks":[
				{"agent":"@Peneliti","task":"cari data A"},
				{"agent":"analis","task":"hitung B"},
				{"agent":"Penulis","task":"tulis C"}]}`)
		}
	})
	st.CreateTask("t1", "s1", "kerjakan A, B, C", 1)
	start := time.Now()
	reply, err := loop.Run(context.Background(), "t1")
	if err != nil {
		t.Fatalf("err=%v", err)
	}
	if atomic.LoadInt32(&peak) < 2 {
		t.Fatalf("bagian tidak dikerjakan bersamaan (puncak %d)", peak)
	}
	// Tiga bagian @300 ms: berurutan ≥900 ms, bersamaan ±300 ms. Batas 700 ms
	// memberi ruang untuk CI yang lambat (pendeteksi race) tanpa meloloskan
	// eksekusi berurutan.
	if time.Since(start) > 700*time.Millisecond {
		t.Fatalf("terlalu lama untuk paralel: %v", time.Since(start))
	}
	if strings.Contains(reply, "BOCOR") {
		t.Fatalf("agent penerima ditawari tool terlarang: %s", reply)
	}
	for i, want := range []string{"### 1. 🔎 Peneliti\nhasil cari data A", "### 2. 📊 Analis\nhasil hitung B", "### 3. ✍️ Penulis\nhasil tulis C"} {
		if !strings.Contains(reply, want) {
			t.Fatalf("bagian %d hilang/salah urut: %q", i+1, reply)
		}
	}
	var n int
	st.DB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE session_id = 'ask:t1' AND state = 'completed'`).Scan(&n)
	if n != 3 {
		t.Fatalf("tugas bagian selesai: %d", n)
	}
	st.DB.QueryRow(`SELECT COUNT(*) FROM approvals`).Scan(&n)
	if n != 0 {
		t.Fatalf("delegasi tidak boleh memicu persetujuan: %d", n)
	}
	_ = p

	// Papan tim menampilkan pekerjaan ini dengan tiga bagian.
	board, err := st.TeamBoard(10)
	if err != nil || len(board) != 1 {
		t.Fatalf("papan tim: %+v err=%v", board, err)
	}
	w := board[0]
	if w.ParentID != "t1" || w.State != store.StateCompleted || w.Prompt != "kerjakan A, B, C" || len(w.Parts) != 3 {
		t.Fatalf("pekerjaan tim: %+v", w)
	}
	if w.Parts[0].Agent != "peneliti" || w.Parts[0].Prompt != "cari data A" || w.Parts[0].Result != "hasil cari data A" {
		t.Fatalf("bagian 1: %+v", w.Parts[0])
	}
	// Sub-tugas membawa tujuan besar dari permintaan induk (goal ancestry).
	if sub, _ := st.GetTask(w.Parts[0].ID); !strings.Contains(sub.Prompt, "Permintaan awal di percakapan: kerjakan A, B, C") {
		t.Fatalf("konteks tujuan tidak ikut: %q", sub.Prompt)
	}
}

// Batas paralel dipatuhi: dengan SetTeamParallel(1) bagian dikerjakan satu-satu.
func TestDelegateRespectsParallelLimit(t *testing.T) {
	var cur, peak int32
	loop, st, _ := funcLoop(t, func(req gateway.Request) gateway.Completion {
		last := lastMsg(req)
		switch {
		case strings.Contains(last.Content, "[Tugas dari agent"):
			n := atomic.AddInt32(&cur, 1)
			if n > atomic.LoadInt32(&peak) {
				atomic.StoreInt32(&peak, n)
			}
			time.Sleep(40 * time.Millisecond)
			atomic.AddInt32(&cur, -1)
			return gateway.Completion{Reply: "ok"}
		case last.Role == gateway.RoleTool:
			return gateway.Completion{Reply: "selesai"}
		default:
			return call("d1", DelegateTool, `{"tasks":[{"agent":"peneliti","task":"a"},{"agent":"analis","task":"b"}]}`)
		}
	})
	loop.SetTeamParallel(1)
	st.CreateTask("t1", "s1", "x", 1)
	if _, err := loop.Run(context.Background(), "t1"); err != nil {
		t.Fatal(err)
	}
	if peak != 1 {
		t.Fatalf("puncak bersamaan %d, seharusnya 1", peak)
	}
}

func TestDelegateLimits(t *testing.T) {
	loop, st, _ := funcLoop(t, func(gateway.Request) gateway.Completion { return gateway.Completion{Reply: "ok"} })
	tool, _ := loop.toolReg.Get(DelegateTool)
	ctx := withTask(context.Background(), "t1")
	st.CreateTask("t1", "s1", "x", 1)
	parts := func(n int, who string) map[string]any {
		var list []any
		for i := 0; i < n; i++ {
			list = append(list, map[string]any{"agent": who, "task": fmt.Sprintf("bagian %d", i)})
		}
		return map[string]any{"tasks": list}
	}
	cases := []struct {
		ctx  context.Context
		args map[string]any
		want string
	}{
		{context.Background(), parts(1, "peneliti"), "di dalam tugas"},
		{ctx, map[string]any{}, "minimal 1"},
		{ctx, parts(5, "peneliti"), "maks 4"},
		{ctx, parts(1, "idnbot"), "diri sendiri"},
		{ctx, parts(1, "tidak-ada"), "tidak ditemukan"},
		{ctx, map[string]any{"tasks": []any{map[string]any{"agent": "peneliti", "task": " "}}}, "wajib diisi"},
	}
	for i, c := range cases {
		if _, err := tool.Execute(c.ctx, c.args); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("kasus %d: err=%v, ingin %q", i, err, c.want)
		}
	}
	// Kuota per tugas: 4 + 4 boleh, bagian ke-9 ditolak.
	for i := 0; i < 2; i++ {
		if _, err := tool.Execute(ctx, parts(4, "peneliti")); err != nil {
			t.Fatalf("putaran %d: %v", i, err)
		}
	}
	if _, err := tool.Execute(ctx, parts(1, "analis")); err == nil || !strings.Contains(err.Error(), "batas 8") {
		t.Fatalf("kuota per tugas: %v", err)
	}
	loop.forgetDelegs("t1")
	if _, err := tool.Execute(ctx, parts(1, "analis")); err != nil {
		t.Fatalf("setelah tugas selesai kuota direset: %v", err)
	}
}

// Membatalkan tugas induk ikut menghentikan semua bagian.
func TestDelegateCancel(t *testing.T) {
	loop, st, p := funcLoop(t, func(req gateway.Request) gateway.Completion {
		last := lastMsg(req)
		if strings.Contains(last.Content, "[Tugas dari agent") {
			return gateway.Completion{Reply: "telat"}
		}
		if last.Role == gateway.RoleTool {
			return gateway.Completion{Reply: "selesai"}
		}
		return call("d1", DelegateTool, `{"tasks":[{"agent":"peneliti","task":"a"},{"agent":"analis","task":"b"}]}`)
	})
	p.slow = 5 * time.Second
	st.CreateTask("t1", "s1", "x", 1)
	done := make(chan error, 1)
	go func() { _, err := loop.Run(context.Background(), "t1"); done <- err }()
	waitRunning(t, st, 2)
	loop.Cancel("t1")
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("tugas induk tidak berhenti setelah dibatalkan")
	}
	task, _ := st.GetTask("t1")
	if task.State != store.StateCancelled {
		t.Fatalf("state induk: %s", task.State)
	}
	var running int
	st.DB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE session_id = 'ask:t1' AND state NOT IN ('cancelled','failed')`).Scan(&running)
	if running != 0 {
		t.Fatalf("%d bagian masih tertinggal setelah dibatalkan", running)
	}
}

// waitRunning menunggu sampai n bagian delegasi sedang berjalan.
func waitRunning(t *testing.T, st *store.Store, n int) {
	t.Helper()
	for i := 0; i < 200; i++ {
		var c int
		st.DB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE session_id LIKE 'ask:%' AND state = 'running'`).Scan(&c)
		if c >= n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("bagian tidak mulai berjalan")
}
