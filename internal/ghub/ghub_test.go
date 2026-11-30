package ghub

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRepo(t *testing.T) {
	for in, want := range map[string]string{"https://github.com/obsidianmd/obsidian-skills/tree/main": "obsidianmd/obsidian-skills", "a/b.git": "a/b"} {
		if got, err := Repo(in); err != nil || got != want {
			t.Errorf("%s → %s %v", in, got, err)
		}
	}
	if _, err := Repo("bukan repo"); err == nil {
		t.Fatal("harus ditolak")
	}
}

func TestClient(t *testing.T) {
	var gotAuth, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		switch {
		case r.URL.Path == "/repos/o/r/issues" && r.Method == "GET":
			w.Write([]byte(`[{"number":1,"title":"Bug","state":"open","user":{"login":"a"}},{"number":2,"title":"Fitur","state":"open","user":{"login":"b"},"pull_request":{}}]`))
		case r.URL.Path == "/repos/o/r/issues" && r.Method == "POST":
			b := make([]byte, 200)
			n, _ := r.Body.Read(b)
			gotBody = string(b[:n])
			w.WriteHeader(201)
			w.Write([]byte(`{"number":3,"html_url":"https://github.com/o/r/issues/3"}`))
		case r.URL.Path == "/repos/o/r/contents/README.md":
			w.Write([]byte(`{"type":"file","encoding":"base64","content":"` + base64.StdEncoding.EncodeToString([]byte("# Halo")) + `"}`))
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"message":"Not Found"}`))
		}
	}))
	defer srv.Close()
	c := New("tok")
	c.Base = srv.URL
	ctx := context.Background()
	issues, err := c.List(ctx, "o/r", "issues", "")
	if err != nil || len(issues) != 1 || issues[0].Number != 1 || gotAuth != "Bearer tok" {
		t.Fatalf("issues: %+v %v %s", issues, err, gotAuth)
	}
	prs, _ := c.List(ctx, "o/r", "pulls", "")
	if len(prs) != 1 || prs[0].Number != 2 {
		t.Fatalf("pulls: %+v", prs)
	}
	it, err := c.CreateIssue(ctx, "o/r", "Judul", "Isi", nil)
	if err != nil || it.Number != 3 || !strings.Contains(gotBody, `"title":"Judul"`) {
		t.Fatalf("buat: %+v %v %s", it, err, gotBody)
	}
	if txt, err := c.ReadFile(ctx, "o/r", "README.md", ""); err != nil || txt != "# Halo" {
		t.Fatalf("berkas: %q %v", txt, err)
	}
	if _, err := c.ReadFile(ctx, "o/r", "tidak-ada", ""); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("404: %v", err)
	}
}

func TestRepoAccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/saya/rahasia":
			w.Write([]byte(`{"private":true,"permissions":{"pull":true,"push":true}}`))
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"message":"Not Found"}`))
		}
	}))
	defer srv.Close()
	c := New("tok")
	c.Base = srv.URL
	if ok, private, push, err := c.RepoAccess(context.Background(), "saya/rahasia"); err != nil || !ok || !private || !push {
		t.Fatalf("akses: %v %v %v %v", ok, private, push, err)
	}
	if ok, _, _, err := c.RepoAccess(context.Background(), "saya/tak-terlihat"); err != nil || ok {
		t.Fatalf("repo tak terlihat harus ok=false tanpa galat: %v %v", ok, err)
	}
}
