// Package i18n menerjemahkan pesan galat server ke bahasa Inggris bila
// dashboard memakai bahasa Inggris (header X-IDNBot-Lang: en). Pesan sumber
// ditulis dalam bahasa Indonesia; terjemahan dicocokkan per pola format
// (%s, %d, %q, %v, %w → bagian dinamis yang ikut diterjemahkan secara
// rekursif), sehingga galat bersusun seperti "gagal X: gagal Y: …" ikut
// berbahasa Inggris. Pesan yang tidak dikenal dibiarkan apa adanya.
package i18n

import (
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Header adalah header permintaan yang membawa bahasa antarmuka.
const Header = "X-IDNBot-Lang"

type rule struct {
	re  *regexp.Regexp
	out string // format bahasa Inggris dengan verb yang sama urutannya
	n   int    // jumlah bagian dinamis
	lit int    // panjang bagian tetap (untuk urutan: paling spesifik dulu)
}

var (
	once  sync.Once
	rules []rule
	verb  = regexp.MustCompile(`%[sdqvw]`)
)

func compile() {
	for id, en := range catalog {
		parts := verb.Split(id, -1)
		var b strings.Builder
		b.WriteString("^")
		for i, p := range parts {
			if i > 0 {
				b.WriteString("(.+?)")
			}
			b.WriteString(regexp.QuoteMeta(p))
		}
		b.WriteString("$")
		re := regexp.MustCompile("(?s)" + b.String())
		rules = append(rules, rule{re: re, out: en, n: len(parts) - 1, lit: len(id) - 2*(len(parts)-1)})
	}
	sort.Slice(rules, func(i, j int) bool {
		if rules[i].lit != rules[j].lit {
			return rules[i].lit > rules[j].lit
		}
		return rules[i].re.String() < rules[j].re.String()
	})
}

// EN menerjemahkan satu pesan ke bahasa Inggris (bila dikenal).
func EN(msg string) string {
	once.Do(compile)
	return translate(msg, 0)
}

func translate(msg string, depth int) string {
	if msg == "" || depth > 6 {
		return msg
	}
	for _, r := range rules {
		m := r.re.FindStringSubmatch(msg)
		if m == nil {
			continue
		}
		args := m[1:]
		i := 0
		return verb.ReplaceAllStringFunc(r.out, func(v string) string {
			if i >= len(args) {
				return v
			}
			a := args[i]
			i++
			if v == "%d" || v == "%q" {
				return a
			}
			return translate(a, depth+1)
		})
	}
	return msg
}

// Middleware menandai permintaan berbahasa Inggris agar penulis galat
// (lihat Translate) bisa menerjemahkan pesannya.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(strings.ToLower(r.Header.Get(Header)), "en") {
			w = &langWriter{ResponseWriter: w}
		}
		next.ServeHTTP(w, r)
	})
}

type langWriter struct{ http.ResponseWriter }

func (l *langWriter) Flush() {
	if f, ok := l.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap mendukung http.ResponseController.
func (l *langWriter) Unwrap() http.ResponseWriter { return l.ResponseWriter }

// Translate mengembalikan msg dalam bahasa antarmuka permintaan yang ditulis
// ke w (Inggris bila permintaannya ditandai Middleware).
func Translate(w http.ResponseWriter, msg string) string {
	for w != nil {
		if _, ok := w.(*langWriter); ok {
			return EN(msg)
		}
		u, ok := w.(interface{ Unwrap() http.ResponseWriter })
		if !ok {
			break
		}
		w = u.Unwrap()
	}
	return msg
}
