// Package memory mengelola memori persisten pengguna (FR-013): fakta,
// preferensi, dan instruksi yang tersimpan di SQLite, dapat dicari lewat
// FTS5, dilihat, dikoreksi, dan dihapus.
package memory

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/store"
)

// Service adalah layanan memori.
type Service struct {
	store *store.Store
}

// New membuat layanan memori.
func New(st *store.Store) *Service { return &Service{store: st} }

// Save menyimpan memori baru. kind: fact, preference, instruction.
func (s *Service) Save(kind, content string) (*store.Memory, error) {
	if kind != "fact" && kind != "preference" && kind != "instruction" {
		kind = "fact"
	}
	id := "mem_" + newID()
	if err := s.store.CreateMemory(id, kind, content, store.DefaultRetentionDays); err != nil {
		return nil, err
	}
	return s.store.GetMemory(id)
}

// List mengembalikan memori terbaru.
func (s *Service) List(limit int) ([]store.Memory, error) {
	return s.store.ListMemories(limit)
}

// Search mencari memori yang relevan dengan query.
func (s *Service) Search(query string, limit int) ([]store.Memory, error) {
	if strings.TrimSpace(query) == "" {
		return nil, nil
	}
	return s.store.SearchMemories(query, limit)
}

// Update mengoreksi isi memori.
func (s *Service) Update(id, content string) (bool, error) {
	return s.store.UpdateMemory(id, content)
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
		b.WriteString(m.Kind)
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
