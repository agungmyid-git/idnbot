package idnbot

import (
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/version"
)

func TestReleaseNotesCurrentVersion(t *testing.T) {
	n := ReleaseNotes(version.Number)
	if n == "" {
		t.Fatalf("CHANGELOG.md belum punya bagian ## %s", version.Number)
	}
	if strings.Contains(n, "\n## ") {
		t.Fatal("bagian versi ikut memuat versi lain")
	}
	if ReleaseNotes("0.0.0-tidak-ada") != "" {
		t.Fatal("versi tak dikenal harus kosong")
	}
}
