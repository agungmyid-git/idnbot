package agent

import (
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/store"
)

func TestGoalContext(t *testing.T) {
	l, st := testLoop(t)
	mk := func(id, session, prompt string) {
		t.Helper()
		if err := st.CreateTask(id, session, prompt, 1); err != nil {
			t.Fatal(err)
		}
	}
	// Percakapan biasa → delegasi → delegasi lagi: konteks = permintaan awal.
	mk("root", "s1", "Susun rencana konten bulan depan untuk toko kopi")
	mk("sub1", "ask:root", "[Tugas dari agent IDNBot] riset tren")
	mk("sub2", "ask:sub1", "[Pertanyaan dari agent Peneliti] cari angka")
	for _, id := range []string{"root", "sub1", "sub2"} {
		if g := l.goalContext(id); g != "Permintaan awal di percakapan: Susun rencana konten bulan depan untuk toko kopi" {
			t.Fatalf("%s: %q", id, g)
		}
	}
	// Langkah misi → tujuan misi.
	st.CreateMission(&store.Mission{ID: "mis_1", Title: "x", Goal: "Naikkan penjualan 20%", AgentID: "idnbot", State: store.MissionRunning})
	mk("step", store.MissionSession("mis_1"), "Kamu sedang mengerjakan MISI …")
	mk("sub3", "ask:step", "[Tugas dari agent IDNBot] analisis")
	if g := l.goalContext("sub3"); g != "Tujuan misi: Naikkan penjualan 20%" {
		t.Fatalf("misi: %q", g)
	}
	// Jadwal → perintah jadwal; webhook → tanpa konteks (isinya data luar).
	mk("sch", "scheduler", "kirim ringkasan berita pagi")
	if g := l.goalContext("sch"); g != "Tugas terjadwal: kirim ringkasan berita pagi" {
		t.Fatalf("jadwal: %q", g)
	}
	mk("hook", "hook:abc", "isi dari layanan luar")
	mk("sub4", "ask:hook", "[Tugas dari agent IDNBot] olah")
	if g := l.goalContext("sub4"); g != "" {
		t.Fatalf("webhook harus kosong: %q", g)
	}
	// Rantai yang putus (induk tidak ada) → kosong; prompt panjang dipotong.
	mk("orphan", "ask:hilang", "x")
	if g := l.goalContext("orphan"); g != "" {
		t.Fatalf("yatim: %q", g)
	}
	mk("long", "s2", strings.Repeat("panjang ", 300))
	if g := l.goalContext("long"); len([]rune(g)) > goalContextMax+60 {
		t.Fatalf("tidak dipotong: %d", len([]rune(g)))
	}
	// withGoal menempelkan penanda yang dibuang lagi oleh papan tim.
	p := l.withGoal("sub1", "[Tugas dari agent IDNBot] riset tren\n\nKerjakan bagianmu saja.")
	if !strings.Contains(p, store.GoalContextMarker) || !strings.HasSuffix(p, "toko kopi") {
		t.Fatalf("withGoal: %q", p)
	}
	if l.withGoal("sub4", "apa adanya") != "apa adanya" {
		t.Fatal("tanpa konteks, prompt tidak berubah")
	}
}
