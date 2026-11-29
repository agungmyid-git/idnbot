// Package memory mengelola memori persisten pengguna (FR-013): fakta,
// preferensi, dan instruksi yang tersimpan di SQLite, dapat dicari lewat
// FTS5, dilihat, dikoreksi, dan dihapus.
package memory

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/store"
)

// Embedder menghitung vektor embedding teks (M1 v0.2). Implementasi:
// gateway.OllamaEmbedder (lokal, Rp0, data tidak keluar dari server).
type Embedder interface {
	Model() string
	Embed(ctx context.Context, text string) ([]float32, error)
}

// Service adalah layanan memori.
type Service struct {
	store *store.Store
	// embedder opsional: nil = pencarian FTS5 saja.
	embedder Embedder
	// minSim adalah ambang kemiripan kosinus agar hasil vektor dipakai.
	minSim  float64
	timeout time.Duration
	log     *slog.Logger
}

// SetEmbedder mengaktifkan retrieval hybrid (FTS5 + vektor). minSim adalah
// ambang kemiripan kosinus (0–1) agar memori dianggap relevan secara makna.
func (s *Service) SetEmbedder(e Embedder, minSim float64, log *slog.Logger) {
	s.embedder, s.minSim, s.log = e, minSim, log
	if s.timeout == 0 {
		s.timeout = 20 * time.Second
	}
}

func (s *Service) embed(text string) ([]float32, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	return s.embedder.Embed(ctx, text)
}

func (s *Service) warn(msg string, args ...any) {
	if s.log != nil {
		s.log.Warn(msg, args...)
	}
}

// indexMemory menghitung dan menyimpan vektor satu memori. Kegagalan tidak
// menggagalkan penyimpanan — vektor yang hilang diisi oleh Backfill.
func (s *Service) indexMemory(id, content string) {
	if s.embedder == nil {
		return
	}
	vec, err := s.embed(content)
	if err != nil {
		s.warn("embedding memori gagal; akan dicoba lagi saat backfill", "memory_id", id, "error", err)
		return
	}
	if err := s.store.SetMemoryEmbedding(id, s.embedder.Model(), vec); err != nil {
		s.warn("gagal menyimpan embedding", "memory_id", id, "error", err)
	}
}

// Backfill menghitung vektor untuk memori yang belum punya (memori lama,
// atau yang gagal di-embed sebelumnya). Mengembalikan jumlah yang berhasil.
func (s *Service) Backfill(ctx context.Context) (int, error) {
	if s.embedder == nil {
		return 0, nil
	}
	done := 0
	for {
		batch, err := s.store.MemoriesWithoutEmbedding(s.embedder.Model(), 50)
		if err != nil || len(batch) == 0 {
			return done, err
		}
		progressed := false
		for _, m := range batch {
			if ctx.Err() != nil {
				return done, ctx.Err()
			}
			ectx, cancel := context.WithTimeout(ctx, s.timeout)
			vec, err := s.embedder.Embed(ectx, m.Content)
			cancel()
			if err != nil {
				// Embedder tidak tersedia: hentikan, coba lagi lain kali.
				return done, err
			}
			if err := s.store.SetMemoryEmbedding(m.ID, s.embedder.Model(), vec); err != nil {
				return done, err
			}
			done++
			progressed = true
		}
		if !progressed {
			return done, nil
		}
	}
}

// New membuat layanan memori.
func New(st *store.Store) *Service { return &Service{store: st} }

// ValidKind: jenis memori yang dikenal.
func ValidKind(k string) bool {
	return k == "fact" || k == "preference" || k == "instruction" || k == KindPerson
}

// Save menyimpan memori baru. kind: fact, preference, instruction, person.
func (s *Service) Save(kind, content string) (*store.Memory, error) {
	if !ValidKind(kind) {
		kind = "fact"
	}
	id := "mem_" + newID()
	if err := s.store.CreateMemory(id, kind, content, store.DefaultRetentionDays); err != nil {
		return nil, err
	}
	s.indexMemory(id, content)
	return s.store.GetMemory(id)
}

// Scope adalah lingkup memori agent yang sedang bekerja: pemilik memori yang
// boleh dibaca, tujuan simpan, atau memori mati.
type Scope struct {
	Read  []string
	Write string
	Off   bool
}

type scopeKey struct{}

// WithScope memasang lingkup memori agent pada context (dipakai tool memori).
func WithScope(ctx context.Context, sc Scope) context.Context {
	return context.WithValue(ctx, scopeKey{}, sc)
}

// ScopeFrom membaca lingkup memori dari context.
func ScopeFrom(ctx context.Context) (Scope, bool) {
	sc, ok := ctx.Value(scopeKey{}).(Scope)
	return sc, ok
}

// SaveFor menyimpan memori milik pemilik tertentu (lihat Scope.Write).
func (s *Service) SaveFor(owner, kind, content string) (*store.Memory, error) {
	if owner == "" || owner == "owner" {
		return s.Save(kind, content)
	}
	if !ValidKind(kind) {
		kind = "fact"
	}
	id := "mem_" + newID()
	if err := s.store.CreateMemoryFor(id, owner, kind, content, store.DefaultRetentionDays); err != nil {
		return nil, err
	}
	s.indexMemory(id, content)
	return s.store.GetMemory(id)
}

// SearchIn mencari memori yang pemiliknya termasuk owners.
func (s *Service) SearchIn(query string, limit int, owners []string) ([]store.Memory, error) {
	all, err := s.Search(query, limit*4)
	if err != nil {
		return nil, err
	}
	var out []store.Memory
	for _, m := range all {
		owner := m.UserID
		if owner == "" {
			owner = "owner"
		}
		if slices.Contains(owners, owner) {
			out = append(out, m)
			if len(out) == limit {
				break
			}
		}
	}
	return out, nil
}

// List mengembalikan memori terbaru.
func (s *Service) List(limit int) ([]store.Memory, error) {
	return s.store.ListMemories(limit)
}

// Search mencari memori yang relevan dengan query. Tanpa embedder: FTS5
// (kata persis). Dengan embedder: hybrid — hasil FTS5 dan hasil vektor
// (kemiripan makna, mis. "pekerjaan" ↔ "pengembang perangkat lunak")
// digabung dengan reciprocal rank fusion. Embedder gagal → FTS5 saja
// (degradasi anggun).
func (s *Service) Search(query string, limit int) ([]store.Memory, error) {
	if strings.TrimSpace(query) == "" {
		return nil, nil
	}
	fts, err := s.store.SearchMemories(query, limit*2)
	if err != nil {
		return nil, err
	}
	if s.embedder == nil {
		return capList(fts, limit), nil
	}
	vec, err := s.vectorSearch(query, limit*2)
	if err != nil {
		s.warn("retrieval vektor gagal; memakai FTS5 saja", "error", err)
		return capList(fts, limit), nil
	}
	return fuse(limit, fts, vec), nil
}

// vectorSearch mengembalikan memori dengan kemiripan kosinus ≥ minSim,
// terurut dari yang paling mirip (brute force — cukup untuk skala memori
// pribadi; sqlite-vec dipertimbangkan bila skala menuntut, O-08).
func (s *Service) vectorSearch(query string, k int) ([]store.Memory, error) {
	q, err := s.embed(query)
	if err != nil {
		return nil, err
	}
	all, err := s.store.MemoryVectors(s.embedder.Model())
	if err != nil {
		return nil, err
	}
	type scored struct {
		m   store.Memory
		sim float64
	}
	var hits []scored
	for _, mv := range all {
		if sim := Cosine(q, mv.Vec); sim >= s.minSim {
			hits = append(hits, scored{mv.Memory, sim})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].sim > hits[j].sim })
	out := make([]store.Memory, 0, k)
	for i := 0; i < len(hits) && i < k; i++ {
		out = append(out, hits[i].m)
	}
	return out, nil
}

// Cosine menghitung kemiripan kosinus dua vektor (0 bila dimensi berbeda
// atau salah satunya nol).
func Cosine(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dot += x * y
		na += x * x
		nb += y * y
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// fuse menggabungkan beberapa daftar peringkat dengan reciprocal rank
// fusion (k=60) dan deduplikasi berdasarkan ID.
func fuse(limit int, lists ...[]store.Memory) []store.Memory {
	const k = 60.0
	score := map[string]float64{}
	byID := map[string]store.Memory{}
	var order []string
	for _, list := range lists {
		for rank, m := range list {
			if _, seen := byID[m.ID]; !seen {
				byID[m.ID] = m
				order = append(order, m.ID)
			}
			score[m.ID] += 1 / (k + float64(rank+1))
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return score[order[i]] > score[order[j]] })
	out := make([]store.Memory, 0, limit)
	for i := 0; i < len(order) && i < limit; i++ {
		out = append(out, byID[order[i]])
	}
	return out
}

func capList(l []store.Memory, n int) []store.Memory {
	if len(l) > n {
		return l[:n]
	}
	return l
}

// Update mengoreksi isi memori. Vektor lama dibuang oleh trigger database
// dan dihitung ulang di sini.
func (s *Service) Update(id, content string) (bool, error) {
	ok, err := s.store.UpdateMemory(id, content)
	if err == nil && ok {
		s.indexMemory(id, content)
	}
	return ok, err
}

// Delete menghapus memori.
func (s *Service) Delete(id string) (bool, error) {
	return s.store.DeleteMemory(id)
}

// ParseRemember mengenali perintah ingat dari pesan pengguna:
// "ingat: ..." atau "ingat bahwa ..." → mengembalikan isi yang harus
// diingat dan true. Selain itu mengembalikan false.
func ParseRemember(message string) (string, bool) {
	lower := strings.ToLower(strings.TrimSpace(message))
	for _, prefix := range []string{"ingat:", "ingat bahwa", "ingat ya:"} {
		if strings.HasPrefix(lower, prefix) {
			rest := strings.TrimSpace(message[len(prefix):])
			if rest != "" {
				return rest, true
			}
			return "", false
		}
	}
	return "", false
}

// FormatContext memformat memori relevan menjadi konteks untuk prompt.
func FormatContext(mems []store.Memory) string {
	if len(mems) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Yang diingat tentang pengguna:\n")
	for _, m := range mems {
		b.WriteString("- [")
		if m.Kind == KindPerson {
			b.WriteString("orang")
		} else {
			b.WriteString(m.Kind)
		}
		b.WriteString("] ")
		b.WriteString(m.Content)
		b.WriteString("\n")
	}
	return b.String()
}

func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("20060102150405.000000")
	}
	return hex.EncodeToString(b)
}
