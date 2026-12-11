package agentmd

import (
	"embed"
	"sort"
	"strings"

	"github.com/agungmyid-git/idnbot/internal/store"
)

//go:embed teams/*.md
var teamFS embed.FS

// Team adalah templat tim siap pakai: beberapa agent dan satu grup chat
// dengan pemimpin yang membagi pekerjaan.
type Team struct {
	ID          string        `json:"id"`
	Title       string        `json:"title"`
	Emoji       string        `json:"emoji"`
	Description string        `json:"description"`
	Flow        string        `json:"flow"` // alur kerja singkat, mis. "Riset → Tulis → Periksa"
	Lead        string        `json:"lead"`
	Agents      []store.Agent `json:"agents"`
}

var teamDefs = []struct {
	id, title, emoji, desc, flow, lead string
	members                            []string
}{
	{"konten", "Tim Konten", "✍️", "Menyiapkan artikel, caption, atau pengumuman dari bahan yang dicari sendiri, lalu diperiksa sebelum diserahkan.",
		"Riset → Tulis → Periksa", "penyunting", []string{"penyunting", "peneliti", "penulis"}},
	{"riset", "Tim Riset & Analisis", "📊", "Mengumpulkan informasi dan angka, menghitung, lalu merangkumnya menjadi laporan singkat.",
		"Cari → Hitung → Rangkum", "analis", []string{"analis", "peneliti", "penulis"}},
	{"guru", "Tim Guru", "🏫", "Membantu guru menyusun modul ajar, soal latihan, dan memeriksa kesesuaiannya dengan tujuan pembelajaran.",
		"Rencanakan → Buat soal → Periksa", "perencana-ajar", []string{"perencana-ajar", "pembuat-soal", "penyunting"}},
}

// Teams mengembalikan semua templat tim bawaan.
func Teams() []Team {
	out := make([]Team, 0, len(teamDefs))
	for _, d := range teamDefs {
		t := Team{ID: d.id, Title: d.title, Emoji: d.emoji, Description: d.desc, Flow: d.flow, Lead: d.lead}
		for _, id := range d.members {
			a, ok := TemplateAgent(id)
			if !ok {
				panic("agentmd: templat agent tidak ada: " + id)
			}
			t.Agents = append(t.Agents, a)
		}
		out = append(out, t)
	}
	return out
}

// TeamByID mencari satu templat tim.
func TeamByID(id string) (Team, bool) {
	for _, t := range Teams() {
		if t.ID == id {
			return t, true
		}
	}
	return Team{}, false
}

// TemplateAgent membaca satu agent bawaan (teams/<id>.md).
func TemplateAgent(id string) (store.Agent, bool) {
	b, err := teamFS.ReadFile("teams/" + id + ".md")
	if err != nil {
		return store.Agent{}, false
	}
	a, err := Parse(string(b))
	if err != nil {
		return store.Agent{}, false
	}
	a.ID = id
	return a, true
}

// TemplateIDs mengembalikan ID semua agent bawaan, terurut.
func TemplateIDs() []string {
	ents, _ := teamFS.ReadDir("teams")
	var out []string
	for _, e := range ents {
		out = append(out, strings.TrimSuffix(e.Name(), ".md"))
	}
	sort.Strings(out)
	return out
}
