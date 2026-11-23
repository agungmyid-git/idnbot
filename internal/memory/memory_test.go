package memory

import (
	"testing"

	"github.com/agungmyid-git/idnbot/internal/store"
)

func testService(t *testing.T) *Service {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return New(st)
}

func TestSaveSearchDelete(t *testing.T) {
	svc := testService(t)
	m, err := svc.Save("fact", "pengguna suka kopi tubruk")
	if err != nil {
		t.Fatal(err)
	}
	if m.Kind != "fact" || m.Content != "pengguna suka kopi tubruk" {
		t.Fatalf("memori: %+v", m)
	}
	// Cari lewat FTS5.
	found, err := svc.Search("kopi", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].ID != m.ID {
		t.Fatalf("pencarian: %d hasil", len(found))
	}
	// Koreksi.
	ok, err := svc.Update(m.ID, "pengguna suka kopi susu")
	if err != nil || !ok {
		t.Fatal("update:", err, ok)
	}
	found, _ = svc.Search("susu", 5)
	if len(found) != 1 {
		t.Fatalf("pencarian setelah koreksi: %d hasil", len(found))
	}
	// Hapus — benar-benar hilang dari database dan indeks.
	ok, err = svc.Delete(m.ID)
	if err != nil || !ok {
		t.Fatal("delete:", err, ok)
	}
	found, _ = svc.Search("kopi", 5)
	if len(found) != 0 {
		t.Fatalf("memori yang dihapus masih ditemukan: %d", len(found))
	}
}

func TestParseRemember(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"ingat: saya alergi kacang", "saya alergi kacang", true},
		{"Ingat bahwa saya suka teh", "saya suka teh", true},
		{"halo apa kabar", "", false},
		{"ingat:", "", false},
	}
	for _, c := range cases {
		got, ok := ParseRemember(c.in)
		if ok != c.ok || got != c.want {
			t.Errorf("ParseRemember(%q) = (%q, %v), mau (%q, %v)", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestSaveInvalidKind(t *testing.T) {
	svc := testService(t)
	m, err := svc.Save("bukan-kind", "isi")
	if err != nil {
		t.Fatal(err)
	}
	if m.Kind != "fact" {
		t.Fatalf("kind tidak valid seharusnya menjadi fact, dapat %s", m.Kind)
	}
}
