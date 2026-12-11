package agent

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/store"
)

type notes struct {
	mu   sync.Mutex
	list []string
}

func (n *notes) notify(ctx context.Context, text string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.list = append(n.list, text)
	return nil
}

func (n *notes) all() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]string(nil), n.list...)
}

func lastAgentMessage(t *testing.T, st *store.Store, session string) store.Message {
	t.Helper()
	msgs, err := st.Messages(session)
	if err != nil || len(msgs) == 0 {
		t.Fatalf("tidak ada pesan di %s: %v", session, err)
	}
	return msgs[len(msgs)-1]
}

// mailLoop: IDNBot mengirim pesan ke Peneliti lalu langsung menjawab;
// Peneliti mengerjakannya di latar (lambat).
func mailLoop(t *testing.T) (*Loop, *store.Store, *notes, chan struct{}) {
	release := make(chan struct{})
	loop, st, _ := funcLoop(t, func(req gateway.Request) gateway.Completion {
		last := lastMsg(req)
		switch {
		case strings.Contains(last.Content, "[Pesan dari agent"):
			<-release
			return gateway.Completion{Reply: "laporan lengkap harga beras"}
		case last.Role == gateway.RoleTool:
			return gateway.Completion{Reply: "Peneliti sedang mengerjakannya, nanti balasannya masuk ke sini."}
		default:
			return call("m1", MessageAgentTool, `{"agent":"peneliti","message":"riset mendalam harga beras"}`)
		}
	})
	n := &notes{}
	loop.Notify = n.notify
	return loop, st, n, release
}

func TestMessageAgentAsync(t *testing.T) {
	loop, st, n, release := mailLoop(t)
	st.EnsureSession("sess_a", "dashboard")
	st.CreateTask("t1", "sess_a", "tolong riset harga beras", 1)
	done := make(chan string, 1)
	go func() { r, _ := loop.Run(context.Background(), "t1"); done <- r }()
	select {
	case r := <-done:
		if !strings.Contains(r, "sedang mengerjakannya") {
			t.Fatalf("jawaban induk: %q", r)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("pengirim tidak boleh menunggu balasan")
	}
	if st.CountPendingMail() != 1 {
		t.Fatalf("pesan tertunda: %d", st.CountPendingMail())
	}
	close(release)
	loop.WaitMail()
	m := lastAgentMessage(t, st, "sess_a")
	if m.AgentID != "peneliti" || m.Content != "✉️ Balasan untuk IDNBot:\nlaporan lengkap harga beras" {
		t.Fatalf("balasan di percakapan: %+v", m)
	}
	if len(n.all()) != 0 {
		t.Fatalf("percakapan dashboard tidak perlu kabar Telegram: %v", n.all())
	}
	if st.CountPendingMail() != 0 {
		t.Fatal("pesan harus tertandai terkirim")
	}
	// Tampil di papan tim sebagai bagian pekerjaan t1.
	board, _ := st.TeamBoard(5)
	if len(board) != 1 || board[0].Parts[0].Prompt != "riset mendalam harga beras" {
		t.Fatalf("papan tim: %+v", board)
	}
}

func TestMessageAgentTelegramNotify(t *testing.T) {
	loop, st, n, release := mailLoop(t)
	close(release)
	st.EnsureSession("tg:1", "telegram")
	st.CreateTask("t1", "tg:1", "riset", 1)
	if _, err := loop.Run(context.Background(), "t1"); err != nil {
		t.Fatal(err)
	}
	loop.WaitMail()
	got := n.all()
	if len(got) != 1 || got[0] != "🔎 Peneliti:\n✉️ Balasan untuk IDNBot:\nlaporan lengkap harga beras" {
		t.Fatalf("kabar Telegram: %q", got)
	}
	if m := lastAgentMessage(t, st, "tg:1"); m.AgentID != "peneliti" {
		t.Fatalf("riwayat Telegram: %+v", m)
	}
}

// Setelah restart: pesan antre dikerjakan, pesan terputus dikabarkan gagal,
// dan balasan tidak pernah terkirim dua kali.
func TestResumeMail(t *testing.T) {
	loop, st, n, release := mailLoop(t)
	close(release)
	st.EnsureSession("sess_a", "dashboard")
	st.CreateTask("q", "ask:x", "[Pesan dari agent IDNBot] riset\n\nKerjakan.", 1)
	st.SetTaskAgent("q", "peneliti")
	st.AddMail(store.Mail{TaskID: "q", FromTask: "x", FromAgent: "idnbot", ToAgent: "peneliti", SessionID: "sess_a"})
	st.CreateTask("f", "ask:x", "[Pesan dari agent IDNBot] hitung\n\nKerjakan.", 1)
	st.SetTaskAgent("f", "analis")
	st.FinishTask("f", store.StateFailed, "", "terhenti karena restart")
	st.AddMail(store.Mail{TaskID: "f", FromTask: "x", FromAgent: "idnbot", ToAgent: "analis", SessionID: "scheduler"})
	if got := loop.ResumeMail(); got != 2 {
		t.Fatalf("dilanjutkan %d, ingin 2", got)
	}
	loop.WaitMail()
	if m := lastAgentMessage(t, st, "sess_a"); !strings.Contains(m.Content, "laporan lengkap") {
		t.Fatalf("pesan antre: %+v", m)
	}
	if got := n.all(); len(got) != 1 || got[0] != "📊 Analis:\n✉️ Pesan dari IDNBot tidak selesai: terhenti karena restart" {
		t.Fatalf("kabar pesan terputus: %q", got)
	}
	if loop.ResumeMail() != 0 {
		t.Fatal("tidak boleh ada yang tertunda lagi")
	}
	loop.deliverMail(store.Mail{TaskID: "q", FromAgent: "idnbot", ToAgent: "peneliti", SessionID: "sess_a"})
	msgs, _ := st.Messages("sess_a")
	if len(msgs) != 1 {
		t.Fatalf("balasan terkirim dua kali: %d pesan", len(msgs))
	}
}

// Pesan yang dibatalkan sebelum dikerjakan dikabarkan tidak selesai.
func TestMessageAgentCancelled(t *testing.T) {
	loop, st, _, release := mailLoop(t)
	close(release)
	st.EnsureSession("sess_a", "dashboard")
	st.CreateTask("q", "ask:x", "[Pesan dari agent IDNBot] riset\n\nKerjakan.", 1)
	st.AddMail(store.Mail{TaskID: "q", FromTask: "x", FromAgent: "idnbot", ToAgent: "peneliti", SessionID: "sess_a"})
	loop.Cancel("q")
	loop.ResumeMail()
	loop.WaitMail()
	if m := lastAgentMessage(t, st, "sess_a"); !strings.HasPrefix(m.Content, "✉️ Pesan dari IDNBot tidak selesai") {
		t.Fatalf("kabar batal: %+v", m)
	}
}

func TestMessageAgentLimits(t *testing.T) {
	loop, st, _, release := mailLoop(t)
	close(release)
	tool, _ := loop.toolReg.Get(MessageAgentTool)
	st.CreateTask("t1", "sess_a", "x", 1)
	st.CreateTask("tamu", "tg:9", "x", 1)
	st.SetTaskUser("tamu", "9")
	ctx := withTask(context.Background(), "t1")
	send := func(ctx context.Context, who string) error {
		_, err := tool.Execute(ctx, map[string]any{"agent": who, "message": "tolong"})
		return err
	}
	if err := send(context.Background(), "peneliti"); err == nil {
		t.Fatal("tanpa tugas induk harus ditolak")
	}
	if err := send(withTask(context.Background(), "tamu"), "peneliti"); err == nil || !strings.Contains(err.Error(), "tamu") {
		t.Fatalf("tamu: %v", err)
	}
	if err := send(ctx, "idnbot"); err == nil || !strings.Contains(err.Error(), "diri sendiri") {
		t.Fatalf("diri sendiri: %v", err)
	}
	for i := 0; i < maxMailPerTask; i++ {
		if err := send(ctx, "peneliti"); err != nil {
			t.Fatalf("pesan %d: %v", i+1, err)
		}
	}
	if err := send(ctx, "analis"); err == nil || !strings.Contains(err.Error(), "batas") {
		t.Fatalf("batas per tugas: %v", err)
	}
	loop.WaitMail()
	// Batas pesan tertunda seluruh IDNBot.
	for i := 0; i < maxMailPending; i++ {
		id := fmt.Sprintf("p%d", i)
		st.AddMail(store.Mail{TaskID: id, FromTask: "z", FromAgent: "idnbot", ToAgent: "peneliti", SessionID: "s"})
	}
	st.CreateTask("t2", "sess_a", "x", 1)
	if err := send(withTask(context.Background(), "t2"), "peneliti"); err == nil || !strings.Contains(err.Error(), "belum selesai") {
		t.Fatalf("batas tertunda: %v", err)
	}
}
