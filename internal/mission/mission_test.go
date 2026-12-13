package mission

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

type fakeProvider struct {
	mu      sync.Mutex
	replies []string
	prompts []string
}

func (p *fakeProvider) Name() string { return "fake" }
func (p *fakeProvider) Complete(ctx context.Context, req gateway.Request) (gateway.Completion, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.prompts = append(p.prompts, req.Messages[len(req.Messages)-1].Content)
	if len(p.replies) == 0 {
		return gateway.Completion{Reply: "ok"}, nil
	}
	r := p.replies[0]
	p.replies = p.replies[1:]
	return gateway.Completion{Reply: r}, nil
}

func setup(t *testing.T, replies ...string) (*Runner, *store.Store, *fakeProvider, *[]string) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	p := &fakeProvider{replies: replies}
	reg := gateway.NewRegistry()
	reg.Register(p)
	routes := map[int]gateway.TierRoute{}
	for tier := 0; tier <= 3; tier++ {
		routes[tier] = gateway.TierRoute{Provider: "fake", Model: "fake"}
	}
	gw := gateway.NewGateway(reg, routes, gateway.RateTable{"fake": {}}, st, slog.Default())
	treg := tools.NewRegistry()
	tools.RegisterBuiltins(treg)
	loop := agent.NewLoop(st, gw, tools.NewExecutor(st, treg, slog.Default()), treg, nil, 100000, 500, 1500, slog.Default())
	r := New(st, loop, slog.Default())
	var sent []string
	r.Notify = func(ctx context.Context, text string) error { sent = append(sent, text); return nil }
	return r, st, p, &sent
}

func TestMissionRunsToReport(t *testing.T) {
	r, st, p, sent := setup(t,
		"Rencana:\n```json\n[\"Kumpulkan data\", \"Bandingkan\"]\n```",
		"data A, B, C",
		"A paling cocok",
		"Laporan: pilih A.",
	)
	m, err := r.Start("Bandingkan tiga pilihan dan rekomendasikan satu", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	r.Wait()
	got, _ := st.GetMission(m.ID)
	if got.State != store.MissionDone || got.Result != "Laporan: pilih A." || len(got.Plan) != 2 {
		t.Fatalf("misi: %+v", got)
	}
	if got.Plan[0].Result != "data A, B, C" || got.Plan[1].State != "done" {
		t.Fatalf("langkah: %+v", got.Plan)
	}
	// Langkah 2 menerima hasil langkah 1; laporan menerima semua hasil.
	if !strings.Contains(p.prompts[2], "data A, B, C") || !strings.Contains(p.prompts[2], "langkah 2: Bandingkan") {
		t.Fatalf("prompt langkah 2: %s", p.prompts[2])
	}
	if !strings.Contains(p.prompts[3], "A paling cocok") {
		t.Fatalf("prompt laporan: %s", p.prompts[3])
	}
	if len(*sent) != 1 || !strings.Contains((*sent)[0], "Misi selesai") {
		t.Fatalf("kabar: %v", *sent)
	}
	var n int
	st.DB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE session_id = ?`, store.MissionSession(m.ID)).Scan(&n)
	if n != 2 {
		t.Fatalf("tugas langkah: %d", n)
	}
}

func TestMissionLimitsAndResume(t *testing.T) {
	r, st, _, _ := setup(t)
	if _, err := r.Start("pendek", "", 0); err != ErrGoal {
		t.Fatalf("tujuan pendek: %v", err)
	}
	if _, err := r.Start("tujuan yang cukup panjang", "tidak-ada", 0); err == nil {
		t.Fatal("agent tak dikenal seharusnya ditolak")
	}
	// Batas biaya 1 rupiah: gagal sebelum langkah pertama? Penyedia uji gratis,
	// jadi pakai misi terjeda buatan untuk menguji Lanjutkan.
	m := &store.Mission{ID: "mis_x", Title: "x", Goal: "tujuan yang cukup panjang", AgentID: "idnbot", State: store.MissionRunning,
		Plan: []store.MissionStep{{Title: "a", State: "done", Result: "hasil a"}, {Title: "b", State: "running"}}, Step: 1, CapIDR: 100}
	st.CreateMission(m)
	if n, _ := st.PauseInterruptedMissions(); n != 1 {
		t.Fatalf("jeda: %d", n)
	}
	if err := r.Resume("mis_x", 500); err != nil {
		t.Fatal(err)
	}
	r.Wait()
	got, _ := st.GetMission("mis_x")
	if got.State != store.MissionDone || got.CapIDR != 500 || got.Plan[0].Result != "hasil a" || got.Plan[1].State != "done" {
		t.Fatalf("lanjut: %+v", got)
	}
	if err := r.Resume("mis_x", 0); err != ErrNotPaused {
		t.Fatalf("misi selesai tidak bisa dilanjutkan: %v", err)
	}
}

// Sepuluh permintaan "lanjutkan" serentak: tepat satu yang menang, dan
// langkah misi hanya dikerjakan satu kali (tidak ada biaya ganda).
func TestMissionResumeIsAtomic(t *testing.T) {
	r, st, p, _ := setup(t)
	m := &store.Mission{ID: "mis_race", Title: "x", Goal: "tujuan yang cukup panjang", AgentID: "idnbot", State: store.MissionPaused,
		Plan: []store.MissionStep{{Title: "a", State: "done", Result: "hasil a"}, {Title: "b", State: "pending"}}, Step: 1, CapIDR: 100}
	if err := st.CreateMission(m); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, notPaused := 0, 0
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := r.Resume("mis_race", 0)
			mu.Lock()
			defer mu.Unlock()
			switch err {
			case nil:
				ok++
			case ErrNotPaused:
				notPaused++
			default:
				t.Errorf("galat tak terduga: %v", err)
			}
		}()
	}
	wg.Wait()
	r.Wait()
	if ok != 1 || notPaused != 9 {
		t.Fatalf("menang %d, ditolak %d — ingin 1 dan 9", ok, notPaused)
	}
	var n int
	st.DB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE session_id = ?`, store.MissionSession("mis_race")).Scan(&n)
	if n != 1 {
		t.Fatalf("langkah b dikerjakan %d kali, ingin 1", n)
	}
	// Langkah b + laporan = 2 panggilan model.
	if len(p.prompts) != 2 {
		t.Fatalf("panggilan model: %d, ingin 2", len(p.prompts))
	}
}

func TestMissionActiveLimitIsAtomic(t *testing.T) {
	_, st, _, _ := setup(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	created := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			m := &store.Mission{ID: "mis_" + string(rune('a'+i)), Title: "x", Goal: "g", AgentID: "idnbot", State: store.MissionPlanning}
			if st.CreateMissionLimited(m, MaxActive) == nil {
				mu.Lock()
				created++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if created != MaxActive {
		t.Fatalf("misi aktif dibuat %d, batas %d", created, MaxActive)
	}
	// Misi aktif penuh: misi terjeda tidak bisa diklaim (ErrMissionLimit).
	st.CreateMission(&store.Mission{ID: "mis_p", Title: "x", Goal: "g", AgentID: "idnbot", State: store.MissionPaused})
	if err := st.ClaimMissionResume("mis_p", MaxActive); err != store.ErrMissionLimit {
		t.Fatalf("klaim saat penuh: %v", err)
	}
	if err := st.ClaimMissionResume("tidak-ada", MaxActive); err != store.ErrMissionNotFound {
		t.Fatalf("misi tidak ada: %v", err)
	}
	if err := st.CancelIdleMission("mis_p", "x"); err != store.ErrMissionNotActive {
		t.Fatalf("batalkan misi terjeda: %v", err)
	}
}

// Batal yang datang di antara klaim "lanjutkan" dan mulainya pekerja: misi
// tetap dibatalkan dan tidak ada langkah yang dikerjakan.
func TestMissionCancelBetweenClaimAndLaunch(t *testing.T) {
	r, st, p, _ := setup(t)
	m := &store.Mission{ID: "mis_c", Title: "x", Goal: "tujuan yang cukup panjang", AgentID: "idnbot", State: store.MissionPaused,
		Plan: []store.MissionStep{{Title: "a", State: "pending"}}, CapIDR: 100}
	st.CreateMission(m)
	if err := st.ClaimMissionResume("mis_c", MaxActive); err != nil {
		t.Fatal(err)
	}
	if err := r.Cancel("mis_c"); err != nil { // belum ada pekerja → batal langsung di database
		t.Fatal(err)
	}
	got, _ := st.GetMission("mis_c")
	got.CapIDR = 500
	st.ResetMissionPlan(got) // langkah Resume berikutnya tidak boleh menimpa status
	r.launch("mis_c")
	r.Wait()
	got, _ = st.GetMission("mis_c")
	if got.State != store.MissionCancelled || got.CapIDR != 500 {
		t.Fatalf("misi: %+v", got)
	}
	if len(p.prompts) != 0 {
		t.Fatalf("misi batal tidak boleh dikerjakan: %d panggilan model", len(p.prompts))
	}
}
