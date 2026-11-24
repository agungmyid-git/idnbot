package store

import (
	"encoding/binary"
	"fmt"
	"math"
)

// MemoryVector adalah memori beserta vektor embedding-nya.
type MemoryVector struct {
	Memory Memory
	Vec    []float32
}

// EncodeVector mengubah vektor float32 menjadi BLOB little-endian.
func EncodeVector(v []float32) []byte {
	b := make([]byte, 4*len(v))
	for i, f := range v {
		binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(f))
	}
	return b
}

// DecodeVector mengubah BLOB little-endian menjadi vektor float32.
func DecodeVector(b []byte) ([]float32, error) {
	if len(b)%4 != 0 {
		return nil, fmt.Errorf("panjang BLOB vektor %d bukan kelipatan 4", len(b))
	}
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return v, nil
}

// SetMemoryEmbedding menyimpan (atau mengganti) vektor satu memori.
func (s *Store) SetMemoryEmbedding(memoryID, model string, vec []float32) error {
	_, err := s.DB.Exec(
		`INSERT INTO memory_embeddings (memory_id, model, dims, vec) VALUES (?, ?, ?, ?)
		 ON CONFLICT(memory_id) DO UPDATE SET model = excluded.model, dims = excluded.dims,
		 vec = excluded.vec, created_at = CURRENT_TIMESTAMP`,
		memoryID, model, len(vec), EncodeVector(vec),
	)
	return err
}

// MemoryVectors mengembalikan semua memori yang memiliki vektor dari model
// tertentu (vektor antar-model tidak sebanding).
func (s *Store) MemoryVectors(model string) ([]MemoryVector, error) {
	rows, err := s.DB.Query(
		`SELECT m.id, m.user_id, m.kind, m.content, m.retention_days, m.created_at, m.updated_at, e.vec
		 FROM memories m JOIN memory_embeddings e ON e.memory_id = m.id
		 WHERE e.model = ?`, model,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MemoryVector
	for rows.Next() {
		var mv MemoryVector
		var blob []byte
		m := &mv.Memory
		if err := rows.Scan(&m.ID, &m.UserID, &m.Kind, &m.Content, &m.RetentionDays, &m.CreatedAt, &m.UpdatedAt, &blob); err != nil {
			return nil, err
		}
		if mv.Vec, err = DecodeVector(blob); err != nil {
			return nil, err
		}
		out = append(out, mv)
	}
	return out, rows.Err()
}

// MemoriesWithoutEmbedding mengembalikan memori yang belum punya vektor
// dari model tertentu (untuk backfill), terlama dulu.
func (s *Store) MemoriesWithoutEmbedding(model string, limit int) ([]Memory, error) {
	rows, err := s.DB.Query(
		`SELECT m.id, m.user_id, m.kind, m.content, m.retention_days, m.created_at, m.updated_at
		 FROM memories m LEFT JOIN memory_embeddings e ON e.memory_id = m.id AND e.model = ?
		 WHERE e.memory_id IS NULL ORDER BY m.rowid LIMIT ?`, model, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Memory
	for rows.Next() {
		var m Memory
		if err := rows.Scan(&m.ID, &m.UserID, &m.Kind, &m.Content, &m.RetentionDays, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
