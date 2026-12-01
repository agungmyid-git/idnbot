package agent

import (
	"testing"

	"github.com/agungmyid-git/idnbot/internal/gateway"
)

func TestAttachImages(t *testing.T) {
	l := &Loop{}
	prompt := "apa isi struk ini?\n\n[Gambar dari pemilik: foto.jpg — file:f_00000000000000aa]"
	msgs := []gateway.Message{
		{Role: gateway.RoleUser, Content: "pesan lama [Gambar dari pemilik: a.jpg — file:f_00000000000000bb]"},
		{Role: gateway.RoleAssistant, Content: "ok"},
		{Role: gateway.RoleUser, Content: prompt},
	}
	if out := l.attachImages(msgs, prompt); gateway.HasImages(out) {
		t.Fatal("tanpa pembaca gambar tidak boleh melampirkan")
	}
	var asked []string
	l.SetImages(func(ref string) ([]gateway.Image, error) {
		asked = append(asked, ref)
		return []gateway.Image{{MIME: "image/jpeg", Data: []byte{1, 2}}}, nil
	})
	out := l.attachImages(msgs, prompt)
	if len(out[2].Images) != 1 || len(out[0].Images) != 0 || len(asked) != 1 || asked[0] != "f_00000000000000aa" {
		t.Fatalf("lampiran: %+v %v", out, asked)
	}
}
