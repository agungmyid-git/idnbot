package memory

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/store"
)

// conceptEmbedder adalah embedder palsu: setiap dimensi = satu konsep;
// kata yang termasuk konsep menyalakan dimensinya. Cukup untuk menguji
// bahwa retrieval vektor menjembatani sinonim yang tidak bisa FTS5.
type conceptEmbedder struct {
	fail  bool
	calls int
}

var concepts = [][]string{
	{"pekerjaan", "bekerja", "pengembang", "profesi"},
	{"hobi", "mendaki", "gunung"},
	{"minuman", "teh", "kopi"},
}

func (e *conceptEmbedder) Model() string { return "konsep" }
func (e *conceptEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	e.calls++
	if e.fail {
		return nil, errors.New("ollama mati")
	}
	v := make([]float32, len(concepts))
	lower := strings.ToLower(text)
	for i, words := range concepts {
		for _, w := range words {
			if strings.Contains(lower, w) {
				v[i]++
			}
		}
	}
	return v, nil
}

func newSvc(t *testing.T) (*Service, *store.Store) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return New(st), st
}

func TestHybridFindsSynonyms(t *testing.T) {
	svc, _ := newSvc(t)
	e := &conceptEmbedder{}
	svc.SetEmbedder(e, 0.5, nil)
	svc.Save("fact", "pengguna bekerja sebagai pengembang perangkat lunak")
	svc.Save("fact", "pengguna suka mendaki gunung")
	svc.Save("fact", "pengguna tinggal di Ciputat")

	got, err := svc.Search("apa pekerjaan saya?", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !strings.Contains(got[0].Content, "pengembang") {
		t.Fatalf("hybrid seharusnya menemukan pekerjaan (dan hanya itu): %+v", got)
	}
	got, _ = svc.Search("apa hobi saya?", 5)
	if len(got) != 1 || !strings.Contains(got[0].Content, "mendaki") {
		t.Fatalf("hobi: %+v", got)
	}
	// Kata persis tetap ditemukan lewat FTS5.
	got, _ = svc.Search("Ciputat", 5)
	if len(got) != 1 || !strings.Contains(got[0].Content, "Ciputat") {
		t.Fatalf("FTS5: %+v", got)
	}
}

func TestHybridWithoutEmbedderIsFTSOnly(t *testing.T) {
	svc, _ := newSvc(t)
	svc.Save("fact", "pengguna bekerja sebagai pengembang perangkat lunak")
	got, _ := svc.Search("apa pekerjaan saya?", 5)
	if len(got) != 0 {
		t.Fatalf("tanpa embedder, sinonim tidak ditemukan (perilaku FTS5): %+v", got)
	}
}

// Embedder mati: simpan tetap berhasil, pencarian jatuh ke FTS5, dan
// backfill mengisi vektor setelah embedder pulih.
func TestEmbedderDownDegradesAndBackfills(t *testing.T) {
	svc, st := newSvc(t)
	e := &conceptEmbedder{fail: true}
	svc.SetEmbedder(e, 0.5, nil)
	if _, err := svc.Save("fact", "pengguna bekerja sebagai pengembang"); err != nil {
		t.Fatalf("simpan harus tetap berhasil: %v", err)
	}
	if got, err := svc.Search("pengembang", 5); err != nil || len(got) != 1 {
		t.Fatalf("FTS5 harus tetap jalan: %+v %v", got, err)
	}
	missing, _ := st.MemoriesWithoutEmbedding("konsep", 10)
	if len(missing) != 1 {
		t.Fatalf("seharusnya 1 memori tanpa vektor, dapat %d", len(missing))
	}
	if _, err := svc.Backfill(context.Background()); err == nil {
		t.Fatal("backfill dengan embedder mati harus error")
	}
	e.fail = false
	n, err := svc.Backfill(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("backfill: n=%d err=%v", n, err)
	}
	if got, _ := svc.Search("apa pekerjaan saya?", 5); len(got) != 1 {
		t.Fatalf("setelah backfill, sinonim ditemukan: %+v", got)
	}
}

// Ubah isi → vektor dihitung ulang; hapus → vektor ikut terhapus.
func TestEmbeddingFollowsUpdateAndDelete(t *testing.T) {
	svc, st := newSvc(t)
	svc.SetEmbedder(&conceptEmbedder{}, 0.5, nil)
	m, _ := svc.Save("fact", "pengguna suka teh")
	svc.Update(m.ID, "pengguna bekerja sebagai guru")
	vecs, _ := st.MemoryVectors("konsep")
	if len(vecs) != 1 || vecs[0].Vec[0] != 1 || vecs[0].Vec[2] != 0 {
		t.Fatalf("vektor tidak dihitung ulang: %+v", vecs)
	}
	svc.Delete(m.ID)
	var n int
	st.DB.QueryRow(`SELECT COUNT(*) FROM memory_embeddings`).Scan(&n)
	if n != 0 {
		t.Fatalf("vektor tidak ikut terhapus: %d", n)
	}
}

func TestCosineAndFuse(t *testing.T) {
	if c := Cosine([]float32{1, 0}, []float32{1, 0}); c < 0.999 {
		t.Fatalf("cosine identik: %f", c)
	}
	if Cosine([]float32{1}, []float32{1, 0}) != 0 || Cosine([]float32{0, 0}, []float32{1, 0}) != 0 {
		t.Fatal("dimensi beda/vektor nol harus 0")
	}
	a := []store.Memory{{ID: "x"}, {ID: "y"}}
	b := []store.Memory{{ID: "y"}, {ID: "z"}}
	got := fuse(3, a, b)
	if len(got) != 3 || got[0].ID != "y" {
		t.Fatalf("RRF: y muncul di kedua daftar → peringkat 1: %+v", got)
	}
}

func TestVectorRoundTrip(t *testing.T) {
	v := []float32{0.5, -1.25, 3}
	got, err := store.DecodeVector(store.EncodeVector(v))
	if err != nil || len(got) != 3 || got[1] != -1.25 {
		t.Fatalf("%v %v", got, err)
	}
	if _, err := store.DecodeVector([]byte{1, 2, 3}); err == nil {
		t.Fatal("BLOB rusak harus error")
	}
}
