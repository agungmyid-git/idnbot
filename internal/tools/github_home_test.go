package tools

import (
	"testing"
)

func TestGitHubHomeRepo(t *testing.T) {
	old, oldParam := homeRepo, repoParam
	t.Cleanup(func() { homeRepo, repoParam = old, oldParam })
	SetGitHubHomeRepo("pemilik/bot-saya")
	if r, err := repoArg(map[string]any{}); err != nil || r != "pemilik/bot-saya" {
		t.Fatalf("repo kosong harus memakai repo sendiri: %q %v", r, err)
	}
	if r, _ := repoArg(map[string]any{"repo": "lain/repo"}); r != "lain/repo" {
		t.Fatalf("repo yang disebut harus dipakai: %q", r)
	}
	sch := ghFileTool{}.Parameters()
	if req, _ := sch["required"].([]string); len(req) != 0 {
		t.Fatalf("repo tidak wajib bila repo sendiri diketahui: %v", sch["required"])
	}
	desc := sch["properties"].(map[string]any)["repo"].(map[string]any)["description"].(string)
	if desc == "" || !contains(desc, "pemilik/bot-saya") {
		t.Fatalf("deskripsi harus menyebut repo sendiri: %q", desc)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
