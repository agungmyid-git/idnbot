package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// HandoffTool adalah nama tool untuk menyerahkan percakapan ke agent lain.
const HandoffTool = "handoff"

// RegisterHandoff mendaftarkan tool handoff: agent menyerahkan percakapan
// kepada agent lain yang lebih cocok. Agent penerima langsung menjawab
// pesan yang sama, dan pesan berikutnya di percakapan itu ditujukan
// kepadanya (sampai diserahkan lagi). Hanya untuk obrolan langsung pemilik
// (dashboard/Telegram/WhatsApp) — bukan grup, tamu, jadwal, misi, atau
// webhook — dan sekali per pesan.
func RegisterHandoff(reg *tools.Registry, l *Loop) error {
	return reg.Register(handoffTool{l})
}

type handoffTool struct{ l *Loop }

func (handoffTool) Name() string           { return HandoffTool }
func (handoffTool) Risk() policy.Risk      { return policy.RiskLow }
func (handoffTool) Timeout() time.Duration { return 10 * time.Second }
func (handoffTool) MaxOutputBytes() int    { return 2000 }
func (handoffTool) Parameters() map[string]any {
	return tools.ObjectSchema(map[string][2]string{
		"agent":  {"string", "ID atau nama agent penerima, mis. \"penulis\"; \"idnbot\" untuk kembali ke agent utama"},
		"reason": {"string", "Alasan singkat (dicatat di audit)"},
	}, "agent")
}

func (t handoffTool) Description() string {
	var b strings.Builder
	b.WriteString("Serahkan percakapan ini ke agent lain yang lebih cocok untuk permintaan pemilik. Agent penerima langsung menjawab pesan ini, " +
		"dan pesan berikutnya ditujukan kepadanya. Pakai bila seluruh percakapan lebih baik ditangani spesialis; " +
		"untuk satu pertanyaan pakai ask_agent, untuk membagi pekerjaan pakai delegate. Setelah memanggil tool ini, " +
		"jangan kerjakan permintaannya sendiri: tutup dengan 1–2 kalimat pengantar yang meringkas kebutuhan pemilik.")
	if list, err := t.l.store.ListAgents(); err == nil {
		var team []string
		for _, a := range list {
			if !a.Enabled || len(team) >= 10 {
				continue
			}
			team = append(team, a.ID)
		}
		if len(team) > 1 {
			b.WriteString(" Agent tersedia: " + strings.Join(team, ", ") + ".")
		}
	}
	return b.String()
}

func (t handoffTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	l := t.l
	taskID := taskFrom(ctx)
	if taskID == "" {
		return "", errors.New("handoff hanya bisa dipakai di dalam tugas agent")
	}
	task, err := l.store.GetTask(taskID)
	if err != nil {
		return "", err
	}
	if l.store.TaskUser(taskID) != "" {
		return "", errors.New("percakapan tamu tidak bisa diserahkan ke agent lain")
	}
	switch store.TaskSource(task.SessionID, "") {
	case store.SourceChat, store.SourceTelegram, store.SourceWhatsApp:
	default:
		return "", errors.New("handoff hanya untuk obrolan langsung dengan pemilik — di tugas latar pakai ask_agent atau delegate")
	}
	if info := l.store.GetSessionInfo(task.SessionID); info.Kind == "group" {
		return "", errors.New("di grup tidak ada serah-terima: minta pemilik menyebut @nama, atau pakai delegate ke anggota grup")
	}
	if l.store.HandoffFrom(taskID) != "" {
		return "", errors.New("pesan ini sudah diserahkan sekali — jawab sendiri sebaik mungkin")
	}
	if next, _ := l.store.HandoffOf(taskID); next != "" {
		return "", errors.New("percakapan ini sudah diserahkan di tugas ini")
	}
	who, _ := args["agent"].(string)
	target, err := l.findAgent(who)
	if err != nil {
		return "", err
	}
	caller := l.profileFor(taskID)
	if target.ID == caller.ID {
		return "", errors.New("tidak bisa menyerahkan ke diri sendiri")
	}
	nextID := "task_" + newID()
	if err := l.store.CreateHandoffTask(nextID, taskID, target.ID); err != nil {
		return "", fmt.Errorf("gagal menyiapkan serah-terima ke %s: %w", target.Name, err)
	}
	reason, _ := args["reason"].(string)
	l.store.AddAuditEntry("agent", "agent:handoff", nextID, caller.ID+" → "+target.ID+": "+truncate(reason, 200), taskID)
	l.store.AddStep(taskID, l.nextStep(taskID), HandoffTool, target.Name)
	label := strings.TrimSpace(target.Emoji + " " + target.Name)
	return fmt.Sprintf("Percakapan diserahkan ke %s. %s langsung menjawab pesan pemilik setelah kamu selesai dan membaca jawabanmu. "+
		"Tutup sekarang dengan 1–2 kalimat: beri tahu pemilik bahwa %s yang membantu, dan ringkas kebutuhannya. Jangan kerjakan permintaannya sendiri.",
		label, target.Name, target.Name), nil
}

// TakeHandoff mengambil tugas lanjutan serah-terima dari tugas yang baru
// selesai: bila tugas asal selesai, agent percakapan diganti ke penerima dan
// ID tugas lanjutan dikembalikan untuk dijalankan pemanggil. Bila tugas asal
// gagal/dibatalkan, serah-terima dibatalkan. Menunggu persetujuan = belum.
func (l *Loop) TakeHandoff(taskID string) (nextID, agentID string) {
	nextID, agentID = l.store.HandoffOf(taskID)
	if nextID == "" {
		return "", ""
	}
	next, err := l.store.GetTask(nextID)
	if err != nil || next.State != store.StateQueued {
		return "", ""
	}
	task, err := l.store.GetTask(taskID)
	if err != nil {
		return "", ""
	}
	switch task.State {
	case store.StateCompleted:
	case store.StateWaitingApproval, store.StateQueued, store.StateRunning:
		return "", ""
	default:
		l.store.FinishTask(nextID, store.StateCancelled, "", "serah-terima batal: tugas asal "+task.State)
		return "", ""
	}
	if err := l.store.SetSessionAgent(task.SessionID, agentID); err != nil {
		l.log.Error("gagal mengganti agent percakapan", "error", err)
	}
	return nextID, agentID
}

// RunHandoff menjalankan tugas lanjutan serah-terima (bila ada) dari tugas
// yang baru selesai. Mengembalikan ID tugas lanjutan dan agentnya; kosong
// bila tidak ada serah-terima.
func (l *Loop) RunHandoff(ctx context.Context, taskID string) (nextID, agentID string, err error) {
	nextID, agentID = l.TakeHandoff(taskID)
	if nextID == "" {
		return "", "", nil
	}
	_, err = l.Run(ctx, nextID)
	return nextID, agentID, err
}
