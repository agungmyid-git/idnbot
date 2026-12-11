// Package agentmd menulis dan membaca agent sebagai berkas Markdown: kepala
// sederhana "kunci: nilai" di antara dua garis "---", lalu instruksi agent
// sebagai isi. Berkas ini mudah disunting, dibagikan, dan disimpan di Git.
//
//	---
//	name: Peneliti
//	emoji: 🔎
//	role: Mencari dan merangkum informasi
//	memory: shared
//	tools: web_search, web_fetch
//	---
//	Rangkum poin penting secara terstruktur...
package agentmd

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/agungmyid-git/idnbot/internal/store"
)

// MaxSize adalah batas ukuran satu berkas agent.
const MaxSize = 16 << 10

// Format menulis agent sebagai Markdown. Kunci kosong tidak ditulis.
func Format(a store.Agent) string {
	var b strings.Builder
	b.WriteString("---\n")
	put := func(k, v string) {
		if v = oneLine(v); v != "" {
			b.WriteString(k + ": " + v + "\n")
		}
	}
	put("id", a.ID)
	put("name", a.Name)
	put("emoji", a.Emoji)
	put("role", a.Role)
	put("model", a.Model)
	mem := a.MemoryMode
	if mem == "" {
		mem = store.MemoryShared
	}
	put("memory", mem)
	put("tools", strings.Join(a.Tools, ", "))
	put("skills", strings.Join(a.Skills, ", "))
	if a.MonthlyCapIDR > 0 {
		put("monthly_cap_idr", strconv.Itoa(a.MonthlyCapIDR))
	}
	b.WriteString("---\n")
	if s := strings.TrimSpace(a.Instructions); s != "" {
		b.WriteString(s + "\n")
	}
	return b.String()
}

func oneLine(s string) string {
	return strings.TrimSpace(strings.Join(strings.Fields(s), " "))
}

// Parse membaca agent dari Markdown. Hasilnya belum divalidasi penuh
// (panjang nama, tool yang dikenal, dsb.): itu tugas pemanggil.
func Parse(text string) (store.Agent, error) {
	a := store.Agent{MemoryMode: store.MemoryShared, Enabled: true}
	if len(text) > MaxSize {
		return a, errors.New("berkas agent terlalu besar (maks 16 KB)")
	}
	text = strings.TrimPrefix(strings.ReplaceAll(text, "\r\n", "\n"), "\ufeff")
	text = strings.TrimLeft(text, " \t\n")
	if !strings.HasPrefix(text, "---\n") {
		return a, errors.New("berkas agent harus diawali kepala --- name: ... ---")
	}
	rest := text[4:]
	end := strings.Index(rest, "\n---")
	if strings.HasPrefix(rest, "---") {
		end = -1 // kepala kosong
	}
	if end < 0 {
		return a, errors.New("kepala berkas agent tidak ditutup dengan ---")
	}
	head, body := rest[:end], rest[end+4:]
	if i := strings.IndexByte(body, '\n'); i >= 0 {
		body = body[i+1:]
	} else {
		body = ""
	}
	for n, line := range strings.Split(head, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			return a, fmt.Errorf("baris kepala %d tidak berbentuk kunci: nilai", n+1)
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		if k != "name" && k != "nama" && k != "role" && k != "peran" && k != "description" {
			// komentar di ujung baris, mis. "memory: shared  # shared | private | off"
			if strings.HasPrefix(v, "#") {
				v = ""
			} else if i := strings.Index(v, " #"); i >= 0 {
				v = strings.TrimSpace(v[:i])
			}
		}
		v = unquote(v)
		switch k {
		case "id":
			a.ID = v
		case "name", "nama":
			a.Name = v
		case "emoji", "ikon":
			a.Emoji = v
		case "role", "description", "peran":
			a.Role = v
		case "model":
			a.Model = v
		case "memory", "memory_mode", "memori":
			a.MemoryMode = strings.ToLower(v)
		case "tools":
			a.Tools = list(v)
		case "skills":
			a.Skills = list(v)
		case "monthly_cap_idr", "plafon":
			c, err := strconv.Atoi(strings.NewReplacer(".", "", "_", "", ",", "").Replace(v))
			if err != nil {
				return a, errors.New("monthly_cap_idr harus berupa angka")
			}
			a.MonthlyCapIDR = c
		}
		// kunci lain diabaikan agar berkas dari alat lain tetap terbaca
	}
	a.Instructions = strings.TrimSpace(body)
	if strings.TrimSpace(a.Name) == "" {
		return a, errors.New("kepala berkas agent wajib memuat name")
	}
	return a, nil
}

func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
		return v[1 : len(v)-1]
	}
	return v
}

func list(v string) []string {
	v = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(v), "["), "]")
	out := []string{}
	for _, x := range strings.Split(v, ",") {
		if x = unquote(strings.TrimSpace(x)); x != "" {
			out = append(out, x)
		}
	}
	return out
}
