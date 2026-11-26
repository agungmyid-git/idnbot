// Package idnbot menyimpan berkas tingkat-atas yang ikut ditanam ke program.
package idnbot

import (
	_ "embed"
	"strings"
)

// Changelog adalah isi CHANGELOG.md yang ditanam saat build.
//
//go:embed CHANGELOG.md
var Changelog string

// ReleaseNotes mengembalikan bagian "## <versi>" dari CHANGELOG.md (tanpa
// judulnya), atau "" bila versi itu belum dicatat.
func ReleaseNotes(ver string) string {
	lines := strings.Split(strings.ReplaceAll(Changelog, "\r\n", "\n"), "\n")
	var out []string
	in := false
	for _, l := range lines {
		if strings.HasPrefix(l, "## ") {
			if in {
				break
			}
			in = strings.TrimSpace(strings.TrimPrefix(l, "## ")) == ver
			continue
		}
		if in {
			out = append(out, l)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}
