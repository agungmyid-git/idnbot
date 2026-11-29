package tools

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// ScheduleFuncs menghubungkan tool jadwal dengan penjadwal (diisi main agar
// paket tools tidak bergantung pada scheduler).
type ScheduleFuncs struct {
	// Resolve mengubah "when" (bahasa biasa) atau cron menjadi cron valid + jalan berikutnya.
	Resolve  func(when, cron string) (string, time.Time, error)
	Describe func(cron string) string
	Max      int
}

// RegisterScheduleTools mendaftarkan tool membuat, melihat, dan menghapus jadwal.
func RegisterScheduleTools(reg *Registry, st *store.Store, f ScheduleFuncs) error {
	for _, t := range []Tool{scheduleCreateTool{st, f}, scheduleListTool{st, f}, scheduleDeleteTool{st}} {
		if err := reg.Register(t); err != nil {
			return err
		}
	}
	return nil
}

type scheduleCreateTool struct {
	st *store.Store
	f  ScheduleFuncs
}

func (scheduleCreateTool) Name() string { return "schedule_create" }
func (scheduleCreateTool) Description() string {
	return "Buat jadwal berulang: IDNBot menjalankan 'prompt' pada waktu itu dan mengirim hasilnya ke pemilik (Telegram). " +
		"Pakai untuk pengingat dan laporan rutin, mis. \"ingatkan saya tiap Senin jam 7 untuk rapat\". " +
		"Isi 'when' dengan bahasa biasa (\"setiap Senin jam 7\", \"tiap hari kerja pukul 06.30\", \"setiap 2 jam\", " +
		"\"tanggal 1 setiap bulan jam 9\") atau ekspresi cron 5 kolom. 'prompt' ditulis sebagai perintah untuk asisten " +
		"di masa depan, mis. \"Ingatkan pemilik: rapat koordinasi jam 8.\""
}
func (scheduleCreateTool) Risk() policy.Risk      { return policy.RiskLow }
func (scheduleCreateTool) Timeout() time.Duration { return 10 * time.Second }
func (scheduleCreateTool) MaxOutputBytes() int    { return 1024 }
func (scheduleCreateTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{
		"when":   {"string", "Kapan berjalan, bahasa biasa atau cron 5 kolom"},
		"prompt": {"string", "Perintah yang dijalankan saat jadwal tiba"},
		"name":   {"string", "Nama singkat jadwal (opsional)"},
	}, "when", "prompt")
}
func (t scheduleCreateTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	when, _ := args["when"].(string)
	prompt, _ := args["prompt"].(string)
	name, _ := args["name"].(string)
	prompt, name = strings.TrimSpace(prompt), strings.TrimSpace(name)
	if prompt == "" || strings.TrimSpace(when) == "" {
		return "", fmt.Errorf("argumen 'when' dan 'prompt' wajib diisi")
	}
	if len([]rune(prompt)) > 1000 {
		return "", fmt.Errorf("prompt terlalu panjang (maks 1000 karakter)")
	}
	if t.f.Max > 0 && t.st.CountScheduledTasks() >= t.f.Max {
		return "", fmt.Errorf("jumlah jadwal sudah maksimal (%d) — hapus yang tidak dipakai", t.f.Max)
	}
	cron, next, err := t.f.Resolve(when, "")
	if err != nil {
		return "", err
	}
	if name == "" {
		name = prompt
		if r := []rune(name); len(r) > 40 {
			name = string(r[:40]) + "…"
		}
	}
	b := make([]byte, 8)
	rand.Read(b)
	id := "sched_" + hex.EncodeToString(b)
	if err := t.st.CreateScheduledTask(id, name, cron, prompt, next); err != nil {
		return "", err
	}
	t.st.AddAuditEntry("agent", "schedule:create", id, cron, "")
	return fmt.Sprintf("Jadwal dibuat (id %s): %s. Jalan berikutnya %s. Bisa dilihat & dihapus di dashboard → Beranda → Jadwal.",
		id, t.f.Describe(cron), next.Format("Mon 2 Jan 15:04")), nil
}

type scheduleListTool struct {
	st *store.Store
	f  ScheduleFuncs
}

func (scheduleListTool) Name() string { return "schedule_list" }
func (scheduleListTool) Description() string {
	return "Lihat semua jadwal berulang yang ada (id, kapan, perintah, aktif/tidak)."
}
func (scheduleListTool) Risk() policy.Risk          { return policy.RiskLow }
func (scheduleListTool) Timeout() time.Duration     { return 5 * time.Second }
func (scheduleListTool) MaxOutputBytes() int        { return 6000 }
func (scheduleListTool) Parameters() map[string]any { return ObjectSchema(map[string][2]string{}) }
func (t scheduleListTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	list, err := t.st.ListScheduledTasks()
	if err != nil {
		return "", err
	}
	if len(list) == 0 {
		return "belum ada jadwal", nil
	}
	var b strings.Builder
	for _, s := range list {
		state := "aktif"
		if !s.Enabled {
			state = "nonaktif"
		}
		fmt.Fprintf(&b, "- %s · %s · %s · %s\n", s.ID, t.f.Describe(s.CronExpr), state, s.Prompt)
	}
	return b.String(), nil
}

type scheduleDeleteTool struct{ st *store.Store }

func (scheduleDeleteTool) Name() string { return "schedule_delete" }
func (scheduleDeleteTool) Description() string {
	return "Hapus satu jadwal berulang berdasarkan id-nya (lihat schedule_list). Meminta persetujuan pemilik."
}
func (scheduleDeleteTool) Risk() policy.Risk      { return policy.RiskMedium }
func (scheduleDeleteTool) Timeout() time.Duration { return 5 * time.Second }
func (scheduleDeleteTool) MaxOutputBytes() int    { return 512 }
func (scheduleDeleteTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{"id": {"string", "id jadwal, mis. sched_…"}}, "id")
}
func (t scheduleDeleteTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	id, _ := args["id"].(string)
	ok, err := t.st.DeleteScheduledTask(strings.TrimSpace(id))
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("jadwal %q tidak ditemukan", id)
	}
	t.st.AddAuditEntry("agent", "schedule:delete", id, "deleted", "")
	return "jadwal dihapus", nil
}
