package agentmd

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/store"
)

func TestRoundTrip(t *testing.T) {
	in := store.Agent{ID: "peneliti", Name: "Peneliti", Emoji: "🔎", Role: "Mencari\ninfo", Model: "openrouter/x",
		Skills: []string{"a"}, Tools: []string{"web_search", "web_fetch"}, MemoryMode: store.MemoryPrivate,
		MonthlyCapIDR: 50000, Instructions: "Baris satu.\n\n---\nBaris dua."}
	md := Format(in)
	out, err := Parse(md)
	if err != nil {
		t.Fatal(err, md)
	}
	in.Role = "Mencari info"
	in.Enabled = true
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("beda:\n%+v\n%+v\n%s", in, out, md)
	}
}

func TestParseVariants(t *testing.T) {
	a, err := Parse("\xef\xbb\xbf\r\n---\r\nnama: \"Ahli Hukum\"\r\ndescription: Menjawab pertanyaan hukum\r\ntools: [web_search, 'web_fetch']\r\nplafon: 25.000\r\nfoo: bar\r\n---\r\nJawab singkat.\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if a.Name != "Ahli Hukum" || a.Role != "Menjawab pertanyaan hukum" || a.MonthlyCapIDR != 25000 ||
		!reflect.DeepEqual(a.Tools, []string{"web_search", "web_fetch"}) || a.Instructions != "Jawab singkat." || a.MemoryMode != store.MemoryShared {
		t.Fatalf("%+v", a)
	}
	a, err = Parse("---\nname: Tim #1\nrole: Nomor #2\nmemory: off          # shared | private | off\ntools:   # kosong = semua\n---\n")
	if err != nil || a.Name != "Tim #1" || a.Role != "Nomor #2" || a.MemoryMode != "off" || len(a.Tools) != 0 {
		t.Fatalf("komentar: %v %+v", err, a)
	}
	for _, bad := range []string{"", "name: x", "---\nname: x\n", "---\nrole: y\n---\n", "---\nname x\n---\n", "---\nname: x\nplafon: banyak\n---\n", "---\nname: x\n---\n" + strings.Repeat("a", MaxSize)} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("harusnya gagal: %q", bad[:min(len(bad), 40)])
		}
	}
}

func TestTeams(t *testing.T) {
	ts := Teams()
	if len(ts) < 3 {
		t.Fatal(len(ts))
	}
	for _, tm := range ts {
		found := false
		for _, a := range tm.Agents {
			if a.Name == "" || a.Role == "" || a.Instructions == "" || a.Emoji == "" {
				t.Errorf("%s/%s kurang lengkap", tm.ID, a.ID)
			}
			found = found || a.ID == tm.Lead
		}
		if !found || len(tm.Agents) < 2 {
			t.Errorf("tim %s: pemimpin bukan anggota", tm.ID)
		}
	}
	if _, ok := TeamByID("konten"); !ok {
		t.Fatal("konten")
	}
	if len(TemplateIDs()) != 6 {
		t.Fatal(TemplateIDs())
	}
}
