package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/store"
)

func TestGuestMode(t *testing.T) {
	loop, st, p := scriptedLoop(t,
		call("c1", "risky", `{}`), // tamu mencoba tool berisiko
		gateway.Completion{Reply: "halo tamu"},
	)
	loop.noSummary = true
	loop.mem.Save("fact", "rahasia pemilik: nomor rekening 12345")
	loop.mem.SaveFor(store.GuestMemoryOwner("tg:9"), "fact", "tamu suka kopi")
	st.CreateTask("g1", "tg:9", "apa yang aku suka? kopi atau rekening", 1)
	st.SetTaskUser("g1", "tg:9")
	reply, err := loop.Run(context.Background(), "g1")
	if err != nil || reply != "halo tamu" {
		t.Fatalf("%q %v", reply, err)
	}
	var all strings.Builder
	for _, m := range p.reqs[0].Messages {
		all.WriteString(m.Content + "\n")
	}
	if strings.Contains(all.String(), "rekening 12345") || !strings.Contains(all.String(), "tamu suka kopi") || !strings.Contains(all.String(), "bukan pemilik") {
		t.Fatalf("konteks tamu bocor/kurang:\n%s", all.String())
	}
	for _, td := range p.reqs[0].Tools {
		if !GuestTools[td.Name] {
			t.Fatalf("tool %s tidak boleh ditawarkan ke tamu", td.Name)
		}
	}
	last := p.reqs[1].Messages[len(p.reqs[1].Messages)-1]
	if !strings.Contains(last.Content, "tidak tersedia untuk pengguna ini") {
		t.Fatalf("tool berisiko harus ditolak: %+v", last)
	}
	var n int
	st.DB.QueryRow(`SELECT COUNT(*) FROM approvals`).Scan(&n)
	if n != 0 {
		t.Fatal("tamu tidak boleh memicu persetujuan")
	}

	// Batas biaya per tamu.
	loop.SetGuestCap(100)
	st.DB.Exec(`INSERT INTO cost_records (id, task_id, provider, tier, model, input_tokens, output_tokens, cost_idr) VALUES ('c9','g1','x',1,'m',1,1,150)`)
	st.CreateTask("g2", "tg:9", "lagi", 1)
	st.SetTaskUser("g2", "tg:9")
	if _, err := loop.Run(context.Background(), "g2"); err == nil || !strings.Contains(err.Error(), "batas bulanan untuk pengguna ini") {
		t.Fatalf("batas tamu: %v", err)
	}
	// Pemilik tidak terkena batas tamu.
	st.CreateTask("o1", "s1", "halo", 1)
	if _, err := loop.Run(context.Background(), "o1"); err != nil {
		t.Fatalf("pemilik: %v", err)
	}
}
