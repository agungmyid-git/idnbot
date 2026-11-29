package tidy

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

type fake struct {
	mu      sync.Mutex
	replies []string
	prompts []string
}

func (f *fake) Name() string { return "fake" }
func (f *fake) Complete(ctx context.Context, req gateway.Request) (gateway.Completion, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.prompts = append(f.prompts, req.Messages[len(req.Messages)-1].Content)
	if len(f.replies) == 0 {
		return gateway.Completion{Reply: "[]"}, nil
	}
	r := f.replies[0]
	f.replies = f.replies[1:]
	return gateway.Completion{Reply: r}, nil
}

func setup(t *testing.T, replies ...string) (*Tidier, *store.Store, *memory.Service, *fake) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	f := &fake{replies: replies}
	reg := gateway.NewRegistry()
	reg.Register(f)
	routes := map[int]gateway.TierRoute{}
	for i := 0; i <= 3; i++ {
		routes[i] = gateway.TierRoute{Provider: "fake", Model: "fake"}
	}
	gw := gateway.NewGateway(reg, routes, gateway.RateTable{"fake": {}}, st, slog.Default())
	treg := tools.NewRegistry()
	mem := memory.New(st)
	loop := agent.NewLoop(st, gw, tools.NewExecutor(st, treg, slog.Default()), treg, mem, 100000, 500, 1500, slog.Default())
	return New(st, mem, loop, slog.Default()), st, mem, f
}

func TestTidyPeopleAndMerge(t *testing.T) {
	td, st, mem, f := setup(t,
		`[{"name":"Rina","summary":"rekan kerja, mengurus laporan bulanan, suka rapat pagi"}, {"name":"Budi","summary":"adik pemilik"}]`,
		"", // diisi setelah memori dibuat
	)
	mem.Save(memory.KindPerson, "Rina: rekan kerja")
	st.AddMessage("m1", "s1", "user", "tolong ingatkan Rina soal laporan bulanan, dia suka rapat pagi")
	st.AddMessage("m2", "s1", "user", "Budi adik saya mau datang")
	for _, c := range []string{"suka kopi tanpa gula", "jawaban singkat", "tinggal di Bandung", "suka kopi hitam tanpa gula", "pakai bahasa santai"} {
		mem.Save("preference", c)
	}
	// m-nomor mengikuti urutan dibuat: m1 = Rina, m2..m6 = preferensi.
	f.replies[1] = `Hasil: [{"ids":["m2","m5"],"content":"suka kopi hitam tanpa gula"}, {"ids":["m3","m99"],"content":"x"}]`

	r := td.Run(context.Background(), 24*time.Hour)
	if r.Error != "" || r.PeopleNew != 1 || r.PeopleUpdated != 1 || r.Merged != 1 {
		t.Fatalf("laporan: %+v", r)
	}
	people := mem.People()
	if len(people) != 2 {
		t.Fatalf("profil: %+v", people)
	}
	got := mem.PeopleIn("jadwalkan rapat dengan rina besok", 3)
	if len(got) != 1 || !strings.Contains(got[0].Content, "laporan bulanan") {
		t.Fatalf("PeopleIn: %+v", got)
	}
	if len(mem.PeopleIn("katarina datang", 3)) != 0 {
		t.Fatal("nama di dalam kata lain tidak boleh cocok")
	}
	all, _ := st.OwnerMemories(50)
	var kopi int
	for _, m := range all {
		if strings.Contains(m.Content, "kopi") {
			kopi++
		}
	}
	if kopi != 1 || len(all) != 6 {
		t.Fatalf("gabung: %d kopi, %d memori", kopi, len(all))
	}
	if !strings.Contains(f.prompts[0], "Rina: rekan kerja") {
		t.Fatal("profil lama harus ikut dikirim")
	}
}

func TestTidySkipsWithoutMaterial(t *testing.T) {
	td, _, _, f := setup(t)
	r := td.Run(context.Background(), 24*time.Hour)
	if r.Changed() || r.Skipped == "" || len(f.prompts) != 0 {
		t.Fatalf("tanpa bahan harus dilewati tanpa memanggil model: %+v, %d panggilan", r, len(f.prompts))
	}
}
