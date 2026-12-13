package store

import (
	"strings"
	"testing"
)

func TestAgentRevisions(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	// Agent utama sudah ada sejak migrasi tanpa riwayat: perubahan pertama
	// mencatat keadaan awal lebih dulu.
	main, _ := st.GetAgent(DefaultAgentID)
	if revs, _ := st.ListAgentRevisions(DefaultAgentID); len(revs) != 0 {
		t.Fatalf("agent utama belum boleh punya riwayat: %d", len(revs))
	}
	main.Instructions = "Jawab singkat."
	if err := st.SaveAgent(*main); err != nil {
		t.Fatal(err)
	}
	revs, _ := st.ListAgentRevisions(DefaultAgentID)
	if len(revs) != 2 || revs[1].Source != RevSourceBaseline || revs[0].Source != RevSourceEdit ||
		strings.Join(revs[0].Changed, ",") != "instructions" || revs[1].Agent.Instructions != "" {
		t.Fatalf("riwayat agent utama: %+v", revs)
	}

	a := Agent{ID: "penulis", Name: "Penulis", Role: "menulis", MemoryMode: MemoryShared, Enabled: true}
	if err := st.SaveAgent(a); err != nil {
		t.Fatal(err)
	}
	// Simpan ulang tanpa perubahan: tidak menambah revisi.
	st.SaveAgent(a)
	a.Model, a.Tools = "vikey/deepseek", []string{"web_fetch"}
	st.SaveAgentFrom(a, RevSourceImport)
	revs, _ = st.ListAgentRevisions("penulis")
	if len(revs) != 2 || revs[1].Source != RevSourceCreate || revs[0].Source != RevSourceImport ||
		strings.Join(revs[0].Changed, ",") != "model,tools" {
		t.Fatalf("riwayat penulis: %+v", revs)
	}

	// Pulihkan versi pertama → revisi baru bertanda restore.
	first, err := st.GetAgentRevision("penulis", revs[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.RestoreAgentRevision(first.Agent, first.ID); err != nil {
		t.Fatal(err)
	}
	cur, _ := st.GetAgent("penulis")
	revs, _ = st.ListAgentRevisions("penulis")
	if cur.Model != "" || len(cur.Tools) != 0 || len(revs) != 3 || revs[0].Source != RevSourceRestore || revs[0].RestoreOf != first.ID {
		t.Fatalf("pulihkan: %+v %+v", cur, revs[0])
	}
	if _, err := st.GetAgentRevision(DefaultAgentID, first.ID); err == nil {
		t.Fatal("revisi agent lain tidak boleh terbaca")
	}

	// Batas jumlah revisi.
	for i := 0; i < maxAgentRevisions+5; i++ {
		a.Role = "peran " + strings.Repeat("x", i+1)
		st.SaveAgent(a)
	}
	if revs, _ = st.ListAgentRevisions("penulis"); len(revs) != maxAgentRevisions {
		t.Fatalf("batas revisi: %d", len(revs))
	}

	// Hapus agent ikut menghapus riwayatnya.
	if err := st.DeleteAgent("penulis"); err != nil {
		t.Fatal(err)
	}
	if revs, _ = st.ListAgentRevisions("penulis"); len(revs) != 0 {
		t.Fatalf("riwayat harus terhapus: %d", len(revs))
	}
}
