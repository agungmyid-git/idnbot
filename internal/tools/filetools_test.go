package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/files"
)

func TestFileReadTool(t *testing.T) {
	s := files.NewStore(t.TempDir())
	long := strings.Repeat("baris catatan rapat\n", 1000) // ±20 KB → dua bagian
	m, err := s.Save("rapat.txt", []byte(long), "uji")
	if err != nil {
		t.Fatal(err)
	}
	tool := fileReadTool{s}
	out, err := tool.Execute(context.Background(), map[string]any{"file": "file:" + m.ID})
	if err != nil || !strings.Contains(out, "rapat.txt") || !strings.Contains(out, "offset=") {
		t.Fatalf("bagian 1: %v %q", err, out[:120])
	}
	out2, _ := tool.Execute(context.Background(), map[string]any{"file": "file:" + m.ID, "offset": float64(12000)})
	if strings.Contains(out2, "offset=") || !strings.Contains(out2, "baris catatan") {
		t.Fatalf("bagian 2 harus terakhir: %q", out2[len(out2)-80:])
	}
	if _, err := tool.Execute(context.Background(), map[string]any{"file": "file:f_0000000000000000"}); err == nil {
		t.Fatal("berkas tak ada harus error")
	}
}
