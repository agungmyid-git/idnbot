package agent

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/agungmyid-git/idnbot/internal/gateway"
)

func TestSummarize(t *testing.T) {
	loop, st := testLoop(t)
	st.EnsureSession("s1", "dashboard")
	// Sedikit pesan: belum diringkas.
	for i := 0; i < 12; i++ {
		st.AddMessage(fmt.Sprintf("a%d", i), "s1", "user", fmt.Sprintf("pesan awal %d tentang proyek kebun", i))
	}
	if loop.summarize(context.Background(), "s1") {
		t.Fatal("2 pesan lama belum cukup untuk diringkas")
	}
	for i := 0; i < 10; i++ {
		st.AddMessage(fmt.Sprintf("b%d", i), "s1", "assistant", fmt.Sprintf("balasan %d", i))
	}
	if !loop.summarize(context.Background(), "s1") {
		t.Fatal("seharusnya diringkas")
	}
	sum, upto := st.SessionSummary("s1")
	if sum == "" || upto == 0 || !strings.Contains(sum, "proyek kebun") {
		t.Fatalf("ringkasan: %q %d", sum, upto)
	}
	// Tanpa pesan baru: tidak diringkas ulang.
	if loop.summarize(context.Background(), "s1") {
		t.Fatal("diringkas ulang tanpa pesan baru")
	}
	// Ringkasan ikut dikirim ke model untuk tugas berikutnya.
	st.AddMessage("q", "s1", "user", "lanjutkan")
	st.CreateTask("t9", "s1", "lanjutkan", 1)
	task, _ := st.GetTask("t9")
	msgs := loop.buildMessages(task, nil, nil)
	found := false
	for _, m := range msgs {
		if m.Role == gateway.RoleSystem && strings.Contains(m.Content, "Ringkasan percakapan sebelumnya") {
			found = true
		}
	}
	if !found {
		t.Fatal("ringkasan tidak masuk konteks")
	}
}

func TestTrimHistory(t *testing.T) {
	long := strings.Repeat("a", 3000) + "AKHIR"
	got := trimHistory(long)
	if len([]rune(got)) > historyMaxChars || !strings.HasSuffix(got, "AKHIR") || !strings.Contains(got, "dipotong") {
		t.Fatalf("trim: %d %q", len(got), got[len(got)-20:])
	}
	if trimHistory("pendek") != "pendek" {
		t.Fatal("pesan pendek berubah")
	}
}
