package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// MessageAgentTool adalah nama tool kotak pesan antar agent (asinkron).
const MessageAgentTool = "message_agent"

const (
	// maxMailPerTask: pesan yang boleh dikirim satu tugas.
	maxMailPerTask = 3
	// maxMailPending: pesan yang boleh menunggu/dikerjakan sekaligus
	// (seluruh IDNBot) agar pekerjaan latar tidak menumpuk.
	maxMailPending = 10
)

// RegisterMessageAgent mendaftarkan tool message_agent: agent mengirim pesan
// atau tugas ke agent lain tanpa menunggu. Penerima bekerja di latar (ikut
// batas IDNBOT_TEAM_PARALLEL) dan balasannya dikirim ke percakapan asal —
// pesan di Chat, dan kabar ke Telegram bila percakapannya bukan dashboard.
// Aturan penerima sama dengan ask_agent: hanya tool aman, tanpa persetujuan.
func RegisterMessageAgent(reg *tools.Registry, l *Loop) error {
	return reg.Register(messageAgentTool{l})
}

type messageAgentTool struct{ l *Loop }

func (messageAgentTool) Name() string           { return MessageAgentTool }
func (messageAgentTool) Risk() policy.Risk      { return policy.RiskLow }
func (messageAgentTool) Timeout() time.Duration { return 10 * time.Second }
func (messageAgentTool) MaxOutputBytes() int    { return 2000 }
func (messageAgentTool) Parameters() map[string]any {
	return tools.ObjectSchema(map[string][2]string{
		"agent":   {"string", "ID atau nama agent penerima, mis. \"peneliti\""},
		"message": {"string", "Pesan/tugas lengkap beserta konteks (agent itu tidak melihat percakapan ini) dan bentuk balasan yang diharapkan"},
	}, "agent", "message")
}

func (t messageAgentTool) Description() string {
	var b strings.Builder
	b.WriteString("Kirim pesan atau tugas ke agent lain TANPA menunggu: agent itu bekerja di latar, dan balasannya otomatis masuk ke percakapan ini saat selesai. " +
		"Pakai untuk pekerjaan panjang yang tidak perlu ditunggu pemilik (mis. riset mendalam, menyusun laporan). " +
		"Untuk jawaban yang dibutuhkan sekarang pakai ask_agent atau delegate. ")
	fmt.Fprintf(&b, "Maks %d pesan per tugas.", maxMailPerTask)
	if list, err := t.l.store.ListAgents(); err == nil {
		var team []string
		for _, a := range list {
			if a.Enabled && len(team) < 10 {
				team = append(team, a.ID)
			}
		}
		if len(team) > 1 {
			b.WriteString(" Agent tersedia: " + strings.Join(team, ", ") + ".")
		}
	}
	return b.String()
}

func (t messageAgentTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	l := t.l
	parentID := taskFrom(ctx)
	if parentID == "" {
		return "", errors.New("message_agent hanya bisa dipakai di dalam tugas agent")
	}
	if l.store.TaskUser(parentID) != "" {
		return "", errors.New("percakapan tamu tidak bisa mengirim pesan ke agent lain")
	}
	parent, err := l.store.GetTask(parentID)
	if err != nil {
		return "", err
	}
	who, _ := args["agent"].(string)
	msg, _ := args["message"].(string)
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return "", errors.New("argumen 'message' wajib diisi")
	}
	if utf8.RuneCountInString(msg) > 4000 {
		return "", errors.New("pesan terlalu panjang (maks 4000 karakter)")
	}
	target, err := l.findAgent(who)
	if err != nil {
		return "", err
	}
	caller := l.profileFor(parentID)
	if target.ID == caller.ID {
		return "", errors.New("tidak bisa mengirim pesan ke diri sendiri")
	}
	if l.store.CountPendingMail() >= maxMailPending {
		return "", fmt.Errorf("sudah ada %d pesan antar agent yang belum selesai — tunggu sebagian selesai", maxMailPending)
	}
	l.mu.Lock()
	if l.mails == nil {
		l.mails = map[string]int{}
	}
	if l.mails[parentID] >= maxMailPerTask {
		l.mu.Unlock()
		return "", fmt.Errorf("batas %d pesan untuk tugas ini sudah tercapai", maxMailPerTask)
	}
	l.mails[parentID]++
	l.mu.Unlock()

	subID := "task_" + newID()
	prompt := l.withGoal(parentID, fmt.Sprintf("[Pesan dari agent %s] %s\n\nKerjakan dan jawab lengkap; balasanmu dikirim langsung ke percakapan pemilik.", caller.Name, msg))
	if err := l.store.CreateTask(subID, "ask:"+parentID, prompt, 1); err != nil {
		return "", fmt.Errorf("gagal membuat tugas untuk %s: %w", target.Name, err)
	}
	l.store.SetTaskAgent(subID, target.ID)
	m := store.Mail{TaskID: subID, FromTask: parentID, FromAgent: caller.ID, ToAgent: target.ID, SessionID: parent.SessionID}
	if err := l.store.AddMail(m); err != nil {
		l.store.FinishTask(subID, store.StateFailed, "", "gagal mencatat pesan")
		return "", fmt.Errorf("gagal mencatat pesan: %w", err)
	}
	l.store.AddAuditEntry("agent", "agent:message", subID, caller.ID+" → "+target.ID, parentID)
	l.store.AddStep(parentID, l.nextStep(parentID), MessageAgentTool, target.Name)
	l.mailWG.Add(1)
	go l.runMail(m)
	return fmt.Sprintf("Pesan terkirim ke %s. %s bekerja di latar dan balasannya otomatis masuk ke percakapan ini saat selesai. "+
		"Jangan menunggu: beri tahu pemilik bahwa %s sedang mengerjakannya, lalu selesaikan jawabanmu.",
		strings.TrimSpace(target.Emoji+" "+target.Name), target.Name, target.Name), nil
}

// runMail mengerjakan satu pesan di latar (ikut batas agent bersamaan) lalu
// mengirim balasannya.
func (l *Loop) runMail(m store.Mail) {
	defer l.mailWG.Done()
	if t, err := l.store.GetTask(m.TaskID); err == nil && t.State == store.StateQueued {
		if sem := l.teamSem; sem != nil {
			sem <- struct{}{}
			defer func() { <-sem }()
		}
		if _, err := l.RunWith(context.Background(), m.TaskID, RunOptions{Delegate: true}); err != nil {
			l.log.Warn("pesan antar agent gagal", "task_id", m.TaskID, "error", err)
		}
	}
	l.deliverMail(m)
}

// deliverMail mengirim balasan (atau kabar gagal) ke percakapan asal, sekali.
func (l *Loop) deliverMail(m store.Mail) {
	task, err := l.store.GetTask(m.TaskID)
	if err != nil || !store.IsTerminal(task.State) {
		return
	}
	if !l.store.MarkMailDelivered(m.TaskID) {
		return
	}
	from, to := m.FromAgent, m.ToAgent
	if a, err := l.store.GetAgent(from); err == nil {
		from = a.Name
	}
	label := to
	if a, err := l.store.GetAgent(to); err == nil {
		label = strings.TrimSpace(a.Emoji + " " + a.Name)
	}
	var text string
	if task.State == store.StateCompleted {
		text = fmt.Sprintf("✉️ Balasan untuk %s:\n%s", from, strings.TrimSpace(task.Result))
	} else {
		why := task.Error
		if why == "" {
			why = task.State
		}
		text = fmt.Sprintf("✉️ Pesan dari %s tidak selesai: %s", from, why)
	}
	src := store.TaskSource(m.SessionID, "")
	switch src {
	case store.SourceChat, store.SourceTelegram, store.SourceWhatsApp:
		if err := l.store.AddAgentMessage("msg_"+newID(), m.SessionID, m.ToAgent, text); err != nil {
			l.log.Error("gagal menyimpan balasan pesan antar agent", "error", err)
		}
	}
	// Di luar dashboard (Telegram, jadwal, misi, webhook) pemilik dikabari.
	if src != store.SourceChat && l.Notify != nil {
		if err := l.Notify(context.Background(), label+":\n"+text); err != nil {
			l.log.Warn("gagal mengabari balasan pesan antar agent", "error", err)
		}
	}
}

// ResumeMail melanjutkan kotak pesan setelah IDNBot dijalankan ulang: pesan
// yang masih antre dikerjakan, yang sudah selesai (atau terputus) dikirim
// balasannya. Dipanggil sekali saat mulai, setelah Notify terpasang.
func (l *Loop) ResumeMail() int {
	list, err := l.store.PendingMail()
	if err != nil {
		l.log.Error("gagal membaca kotak pesan", "error", err)
		return 0
	}
	for _, m := range list {
		l.mailWG.Add(1)
		go l.runMail(m)
	}
	return len(list)
}

// WaitMail menunggu semua pesan latar selesai (untuk uji dan saat berhenti).
func (l *Loop) WaitMail() { l.mailWG.Wait() }

func (l *Loop) forgetMails(taskID string) {
	l.mu.Lock()
	delete(l.mails, taskID)
	l.mu.Unlock()
}
