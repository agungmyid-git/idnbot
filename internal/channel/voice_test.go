package channel

import (
	"context"
	"strings"
	"testing"
)

func TestVoiceMode(t *testing.T) {
	cases := []struct {
		fwd, audio bool
		sec        int
		caption    string
		want       voiceKind
	}{
		{false, false, 8, "", voiceCommand},
		{false, false, 60, "", voiceCommand},
		{false, false, 61, "", voiceContent},
		{true, false, 5, "", voiceContent},
		{false, true, 5, "", voiceContent},
		{true, false, 300, "ringkas jadi 3 poin", voiceWithCaption},
	}
	for _, c := range cases {
		if got := voiceMode(c.fwd, c.audio, c.sec, c.caption); got != c.want {
			t.Errorf("voiceMode(%v,%v,%d,%q) = %v, mau %v", c.fwd, c.audio, c.sec, c.caption, got, c.want)
		}
	}
}

// Transkrip "isi rekaman" disimpan ke riwayat tanpa dijawab; perintah
// berikutnya ("ringkas") melihat transkrip itu.
func TestRouterNoTaskThenCommand(t *testing.T) {
	r, st, fake := testRouter(t, nil)
	owner := Message{Channel: "fake", From: "628000000001", IsSelf: true}
	r.Handle(context.Background(), fake, Message{Channel: "fake", From: owner.From, IsSelf: true, NoTask: true,
		Text: "[Transkrip pesan suara — isi rekaman, belum ada perintah]\nrapat besok pindah ke ruang dua jam sembilan"})
	if tasks, _ := st.ListTasks(10); len(tasks) != 0 || len(fake.Sent()) != 0 {
		t.Fatalf("transkrip tidak boleh dijawab: tasks=%d sent=%d", len(tasks), len(fake.Sent()))
	}
	owner.Text = "ringkas"
	r.Handle(context.Background(), fake, owner)
	waitFor(t, func() bool { return len(fake.Sent()) == 1 })
	if s := fake.Sent()[0].text; !strings.Contains(s, "ruang dua jam sembilan") {
		t.Fatalf("perintah harus melihat transkrip: %q", s)
	}
}

// /cuaca dijawab langsung tanpa tugas/model.
func TestRouterWeatherCommand(t *testing.T) {
	r, st, fake := testRouter(t, nil)
	var asked []string
	r.Weather = func(ctx context.Context, city string) (string, error) {
		asked = append(asked, city)
		return "☀️ Cuaca " + city + " cerah", nil
	}
	r.Handle(context.Background(), fake, Message{Channel: "fake", From: "628000000001", IsSelf: true, Text: "/cuaca Bandung"})
	r.Handle(context.Background(), fake, Message{Channel: "fake", From: "628000000001", IsSelf: true, Text: "/cuaca"})
	if len(asked) != 2 || asked[0] != "Bandung" || asked[1] != "" {
		t.Fatalf("kota: %v", asked)
	}
	if s := fake.Sent(); len(s) != 2 || !strings.Contains(s[0].text, "Bandung cerah") {
		t.Fatalf("balasan: %+v", s)
	}
	if tasks, _ := st.ListTasks(10); len(tasks) != 0 {
		t.Fatalf("/cuaca tidak boleh membuat tugas: %d", len(tasks))
	}
}
