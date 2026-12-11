package channel

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// fakeChannel adalah kanal tiruan untuk pengujian router.
// Send dipanggil dari goroutine router, jadi akses ke sent dilindungi mutex.
type fakeChannel struct {
	mu     sync.Mutex
	sent   []sentMessage
	selfID string
}

// Sent mengembalikan salinan pesan terkirim (aman dibaca dari goroutine
// test selagi router mengirim dari goroutine lain).
func (f *fakeChannel) Sent() []sentMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sentMessage(nil), f.sent...)
}

type sentMessage struct {
	to, text string
}

func (f *fakeChannel) Name() string   { return "fake" }
func (f *fakeChannel) SelfID() string { return f.selfID }
func (f *fakeChannel) Send(ctx context.Context, to, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, sentMessage{to, text})
	return nil
}

func testRouter(t *testing.T, allow []string) (*Router, *store.Store, *fakeChannel) {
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
	fake := &fakeChannel{selfID: "628000000001"}
	return NewRouter(st, loop, mem, allow, slog.Default()), st, fake
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("waktu habis menunggu kondisi")
}

func TestRouterSelfMessage(t *testing.T) {
	r, _, fake := testRouter(t, nil)
	r.Handle(context.Background(), fake, Message{Channel: "fake", From: "628000000001", Text: "halo", IsSelf: true})
	waitFor(t, func() bool { return len(fake.Sent()) == 1 })
	if !strings.Contains(fake.Sent()[0].text, "gema") {
		t.Fatalf("balasan: %s", fake.Sent()[0].text)
	}
}

func TestRouterUnknownSenderIgnored(t *testing.T) {
	r, st, fake := testRouter(t, nil)
	r.Handle(context.Background(), fake, Message{Channel: "fake", From: "628999999999", Text: "halo", IsSelf: false})
	time.Sleep(200 * time.Millisecond)
	if len(fake.Sent()) != 0 {
		t.Fatal("pengirim tak diizinkan seharusnya diabaikan")
	}
	tasks, _ := st.ListTasks(10)
	if len(tasks) != 0 {
		t.Fatal("pengirim tak diizinkan seharusnya tidak membuat task")
	}
}

func TestRouterAllowlist(t *testing.T) {
	r, _, fake := testRouter(t, []string{"628111111111"})
	r.Handle(context.Background(), fake, Message{Channel: "fake", From: "628111111111", Text: "halo", IsSelf: false})
	waitFor(t, func() bool { return len(fake.Sent()) == 1 })
}

func TestRouterRemember(t *testing.T) {
	r, st, fake := testRouter(t, nil)
	r.Handle(context.Background(), fake, Message{Channel: "fake", From: "628000000001", Text: "ingat: saya suka teh", IsSelf: true})
	waitFor(t, func() bool { return len(fake.Sent()) == 1 })
	if !strings.Contains(fake.Sent()[0].text, "Dicatat") {
		t.Fatalf("balasan ingat: %s", fake.Sent()[0].text)
	}
	mems, _ := st.ListMemories(10)
	if len(mems) != 1 || mems[0].Content != "saya suka teh" {
		t.Fatalf("memori: %+v", mems)
	}
}

func TestParseDecision(t *testing.T) {
	if d, ok := parseDecision("setuju"); !ok || d != "approved" {
		t.Errorf("setuju: %q %v", d, ok)
	}
	if d, ok := parseDecision("TOLAK"); !ok || d != "rejected" {
		t.Errorf("tolak: %q %v", d, ok)
	}
	if _, ok := parseDecision("halo"); ok {
		t.Error("halo bukan keputusan")
	}
}

// Perintah khusus (mis. /skill_ok_<id>) diproses sebelum menjadi task;
// isOwner hanya benar untuk pemilik kanal.
func TestRouterCommands(t *testing.T) {
	router, st, fake := testRouter(t, []string{"628111"})
	var gotOwner []bool
	router.Commands = func(text string, isOwner bool, by string) (string, bool) {
		if !strings.HasPrefix(text, "/skill_") {
			return "", false
		}
		gotOwner = append(gotOwner, isOwner)
		return "diproses", true
	}
	router.Handle(context.Background(), fake, Message{Channel: "fake", From: fake.selfID, Text: "/skill_ok_abc", IsSelf: true})
	router.Handle(context.Background(), fake, Message{Channel: "fake", From: "628111", Text: "/skill_ok_abc"})
	if len(gotOwner) != 2 || !gotOwner[0] || gotOwner[1] {
		t.Fatalf("isOwner: %v", gotOwner)
	}
	if sent := fake.Sent(); len(sent) != 2 || sent[0].text != "diproses" {
		t.Fatalf("balasan: %+v", sent)
	}
	if tasks, _ := st.ListTasks(10); len(tasks) != 0 {
		t.Fatal("perintah tidak boleh menjadi task")
	}
}

func TestRouterGuest(t *testing.T) {
	r, st, fake := testRouter(t, []string{"628111111111"})
	guest := Message{Channel: "fake", From: "628111111111", IsSelf: true}
	guest.Text = "ingat: saya alergi kacang"
	r.Handle(context.Background(), fake, guest)
	waitFor(t, func() bool { return len(fake.Sent()) == 1 })
	mems, _ := st.ListMemories(10)
	if len(mems) != 1 || mems[0].UserID != store.GuestMemoryOwner("fake:628111111111") {
		t.Fatalf("memori tamu harus terpisah: %+v", mems)
	}
	guest.Text = "halo"
	r.Handle(context.Background(), fake, guest)
	waitFor(t, func() bool { return len(fake.Sent()) == 2 })
	tasks, _ := st.ListTasks(10)
	if len(tasks) != 1 || st.TaskUser(tasks[0].ID) != "fake:628111111111" {
		t.Fatalf("tugas tamu harus ditandai: %+v", tasks)
	}
	// Pemilik tetap tanpa tanda tamu.
	r.Handle(context.Background(), fake, Message{Channel: "fake", From: "628000000001", Text: "halo", IsSelf: true})
	waitFor(t, func() bool { return len(fake.Sent()) == 3 })
	tasks, _ = st.ListTasks(10)
	owners := 0
	for _, tk := range tasks {
		if st.TaskUser(tk.ID) == "" {
			owners++
		}
	}
	if owners != 1 {
		t.Fatalf("tugas pemilik: %d", owners)
	}
}
