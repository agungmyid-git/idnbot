package store

import (
	"strings"
	"testing"
)

func TestSearchMessagesAndSummary(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	st.EnsureSession("s1", "dashboard")
	st.AddMessage("m1", "s1", "user", "Tolong ingat rapat koperasi hari Kamis")
	st.AddMessage("m2", "s1", "assistant", "Baik, rapat koperasi dicatat.")
	st.AddMessage("m3", "s1", "user", "Bagaimana cuaca?")
	hits, err := st.SearchMessages("koperasi", 10)
	if err != nil || len(hits) != 2 || !strings.Contains(hits[0].Snippet, "[[koperasi]]") {
		t.Fatalf("hits: %+v %v", hits, err)
	}
	// Ubah & hapus ikut memperbarui indeks.
	st.DB.Exec(`UPDATE messages SET content = 'rapat arisan' WHERE id = 'm1'`)
	st.DB.Exec(`DELETE FROM messages WHERE id = 'm2'`)
	if hits, _ := st.SearchMessages("koperasi", 10); len(hits) != 0 {
		t.Fatalf("indeks tidak diperbarui: %+v", hits)
	}
	if hits, _ := st.SearchMessages("arisan", 10); len(hits) != 1 {
		t.Fatalf("update tidak terindeks: %+v", hits)
	}
	msgs, _ := st.Messages("s1")
	if len(msgs) != 2 || msgs[0].Seq == 0 || msgs[1].Seq <= msgs[0].Seq {
		t.Fatalf("seq: %+v", msgs)
	}
	if sum, upto := st.SessionSummary("s1"); sum != "" || upto != 0 {
		t.Fatal("ringkasan seharusnya kosong")
	}
	st.SetSessionSummary("s1", "ringkasan 1", 5)
	st.SetSessionSummary("s1", "ringkasan 2", 9)
	if sum, upto := st.SessionSummary("s1"); sum != "ringkasan 2" || upto != 9 {
		t.Fatalf("ringkasan: %q %d", sum, upto)
	}
}
