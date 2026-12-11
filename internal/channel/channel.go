// Package channel menghubungkan kanal chat (Telegram) ke agent loop:
// pesan masuk diarahkan ke task, balasan dikirim kembali lewat kanal yang
// sama. Pesan hanya diproses dari pengirim yang diizinkan (diri sendiri
// atau daftar allowlist) — pengirim lain diabaikan.
package channel

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
	"github.com/agungmyid-git/idnbot/internal/weather"
)

// Message adalah satu pesan masuk dari kanal chat.
type Message struct {
	Channel string // mis. "telegram"
	From    string // pengirim (user ID Telegram)
	Text    string
	IsSelf  bool // dikirim dari akun bot sendiri (self-chat)
	// NoTask: simpan ke riwayat percakapan saja tanpa menjalankan agent —
	// mis. transkrip pesan suara yang diteruskan; perintahnya menyusul.
	NoTask bool
}

// Channel adalah antarmuka kanal chat.
type Channel interface {
	Name() string
	// Send mengirim teks ke tujuan (nomor telepon).
	Send(ctx context.Context, to, text string) error
	// SelfID mengembalikan nomor akun bot sendiri ("" bila belum pairing).
	SelfID() string
}

// Router mengarahkan pesan kanal ke agent loop.
type Router struct {
	store *store.Store
	loop  *agent.Loop
	mem   *memory.Service
	allow map[string]bool
	log   *slog.Logger
	// Commands (opsional) memproses perintah khusus sebelum pesan menjadi
	// task, mis. keputusan draf skill (/skill_ok_<id>). isOwner bernilai
	// true bila pengirim adalah pemilik kanal (SelfID). handled=false
	// meneruskan pesan ke alur biasa.
	Commands func(text string, isOwner bool, by string) (reply string, handled bool)
	// Tools (opsional) dipakai balasan "selalu" untuk memeriksa risiko tool.
	Tools *tools.Registry
	// Weather (opsional) menjawab /cuaca [kota] langsung, tanpa model AI.
	// Kota kosong = kota bawaan.
	Weather func(ctx context.Context, city string) (string, error)
}

// NewRouter membuat router. allow adalah nomor yang diizinkan mengobrol
// (selain pesan dari diri sendiri).
func NewRouter(st *store.Store, loop *agent.Loop, mem *memory.Service, allow []string, log *slog.Logger) *Router {
	allowMap := map[string]bool{}
	for _, n := range allow {
		n = strings.TrimSpace(n)
		if n != "" {
			allowMap[n] = true
		}
	}
	return &Router{store: st, loop: loop, mem: mem, allow: allowMap, log: log}
}

// Handle memproses satu pesan masuk: balasan approval, perintah ingat,
// atau task baru lewat agent loop (async — balasan dikirim saat selesai).
func (r *Router) Handle(ctx context.Context, ch Channel, msg Message) {
	if !msg.IsSelf && !r.allow[msg.From] {
		r.log.Info("pesan kanal diabaikan (pengirim tidak diizinkan)", "from", msg.From, "channel", msg.Channel)
		return
	}
	isOwner := ch.SelfID() == "" || msg.From == ch.SelfID()
	if msg.NoTask {
		sessionID := sessionPrefix(msg.Channel) + msg.From
		if err := r.store.EnsureSession(sessionID, msg.Channel); err == nil {
			r.store.AddMessage("msg_"+newID(), sessionID, "user", msg.Text)
		}
		return
	}
	// guest: pengguna lain di allowlist — dibantu tanpa akses ke data pemilik.
	guest := ""
	if !isOwner {
		guest = sessionPrefix(msg.Channel) + msg.From
	}
	if city, ok := weather.ParseCommand(msg.Text); ok && r.Weather != nil {
		wctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		text, err := r.Weather(wctx, city)
		if err != nil {
			text = "🌡️ Cuaca belum bisa diambil: " + err.Error()
		}
		r.reply(ctx, ch, msg.From, text)
		return
	}
	if r.Commands != nil {
		cmdOwner := ch.SelfID() != "" && msg.From == ch.SelfID()
		if reply, handled := r.Commands(msg.Text, cmdOwner, "owner:"+msg.Channel+":"+msg.From); handled {
			r.reply(ctx, ch, msg.From, reply)
			return
		}
	}
	sessionID := sessionPrefix(msg.Channel) + msg.From
	if err := r.store.EnsureSession(sessionID, msg.Channel); err != nil {
		r.log.Error("gagal membuat sesi kanal", "error", err)
		return
	}
	// /utama: kembali ke agent utama setelah percakapan diserahkan.
	if t := strings.ToLower(strings.TrimSpace(msg.Text)); guest == "" && (t == "/utama" || t == "/main") {
		r.store.SetSessionAgent(sessionID, store.DefaultAgentID)
		r.reply(ctx, ch, msg.From, "Kembali ke IDNBot (agent utama).")
		return
	}
	r.store.AddMessage("msg_"+newID(), sessionID, "user", msg.Text)

	// Balasan approval: "setuju"/"tolak" saat ada approval menunggu (hanya pemilik).
	if decision, ok := parseDecision(msg.Text); ok && isOwner {
		if r.handleDecision(ctx, ch, msg, sessionID, decision) {
			return
		}
	}
	// Perintah ingat.
	if content, ok := memory.ParseRemember(msg.Text); ok {
		save := func() (*store.Memory, error) { return r.mem.Save("fact", content) }
		if guest != "" {
			save = func() (*store.Memory, error) { return r.mem.SaveFor(store.GuestMemoryOwner(guest), "fact", content) }
		}
		if _, err := save(); err != nil {
			r.reply(ctx, ch, msg.From, "Gagal menyimpan memori.")
			return
		}
		r.reply(ctx, ch, msg.From, "Dicatat: "+content)
		return
	}
	// Task baru: agent yang disebut (@nama) menjawab berurutan; tanpa
	// sebutan → agent utama.
	type job struct {
		taskID string
		agent  store.Agent
	}
	var jobs []job
	agents, _ := r.store.ListAgents()
	targets := store.MentionedAgents(msg.Text, agents)
	if len(targets) == 0 {
		// Tanpa sebutan: agent percakapan ini (agent utama, atau agent yang
		// menerima serah-terima). Agent nonaktif/terhapus → agent utama.
		target := store.Agent{ID: store.DefaultAgentID}
		if guest == "" {
			if id := r.store.GetSessionInfo(sessionID).AgentID; id != store.DefaultAgentID {
				if a, err := r.store.GetAgent(id); err == nil && a.Enabled {
					target = *a
				}
			}
		}
		targets = []store.Agent{target}
	}
	for _, a := range targets {
		taskID := "task_" + newID()
		if err := r.store.CreateTask(taskID, sessionID, msg.Text, 1); err != nil {
			r.log.Error("gagal membuat task kanal", "error", err)
			return
		}
		r.store.SetTaskAgent(taskID, a.ID)
		if guest != "" {
			r.store.SetTaskUser(taskID, guest)
		}
		jobs = append(jobs, job{taskID, a})
	}
	go func() {
		for _, j := range jobs {
			label := ""
			if j.agent.ID != store.DefaultAgentID {
				label = strings.TrimSpace(j.agent.Emoji+" "+j.agent.Name) + ":\n"
			}
			_, runErr := r.loop.Run(context.Background(), j.taskID)
			if !r.report(ch, msg.From, sessionID, j.taskID, j.agent.ID, label, runErr) {
				return
			}
			if !r.followHandoff(ch, msg.From, sessionID, j.taskID) {
				return
			}
		}
	}()
}

// report mengirim hasil tugas ke kanal: jawaban, permintaan persetujuan
// berikutnya, atau galat. Mengembalikan false bila tugas berhenti menunggu
// persetujuan (tugas lain dalam antrean pesan ini tidak dilanjutkan dulu).
func (r *Router) report(ch Channel, to, sessionID, taskID, agentID, label string, runErr error) bool {
	ctx := context.Background()
	task, err := r.store.GetTask(taskID)
	if err != nil {
		return true
	}
	switch task.State {
	case store.StateCompleted:
		r.store.AddAgentMessage("msg_"+newID(), sessionID, agentID, task.Result)
		r.reply(ctx, ch, to, label+task.Result)
	case store.StateWaitingApproval:
		appr, err := r.store.PendingApprovalForTask(taskID)
		if err != nil {
			r.reply(ctx, ch, to, label+"Tugas menunggu persetujuan di dashboard.")
			return false
		}
		r.reply(ctx, ch, to,
			label+"Tugas ini butuh persetujuanmu:\n"+appr.Action+" "+appr.Params+"\nBalas 'setuju', 'selalu' (setujui otomatis untuk tool ini ke depan), atau 'tolak'.")
		return false
	default:
		errMsg := task.Error
		if runErr != nil && errMsg == "" {
			errMsg = runErr.Error()
		}
		r.reply(ctx, ch, to, label+"Task "+task.State+": "+errMsg)
	}
	return true
}

// followHandoff menjalankan serah-terima (bila agent menyerahkan percakapan
// ke agent lain) lalu mengirim jawaban agent penerima. Mengembalikan false
// bila tugas lanjutan berhenti menunggu persetujuan.
func (r *Router) followHandoff(ch Channel, to, sessionID, taskID string) bool {
	next, agentID, runErr := r.loop.RunHandoff(context.Background(), taskID)
	if next == "" {
		return true
	}
	return r.report(ch, to, sessionID, next, agentID, agentLabel(r.store, agentID), runErr)
}

// agentLabel memberi awalan nama agent pada balasan (kosong untuk agent utama).
func agentLabel(st *store.Store, agentID string) string {
	if agentID == "" || agentID == store.DefaultAgentID {
		return ""
	}
	a, err := st.GetAgent(agentID)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(a.Emoji+" "+a.Name) + ":\n"
}

// handleDecision memproses balasan approval. Mengembalikan true bila ada
// approval menunggu yang berhasil diputuskan.
func (r *Router) handleDecision(ctx context.Context, ch Channel, msg Message, sessionID, decision string) bool {
	task, err := r.store.LatestTaskForSession(sessionID)
	if err != nil || task.State != store.StateWaitingApproval {
		return false
	}
	appr, err := r.store.PendingApprovalForTask(task.ID)
	if err != nil {
		return false
	}
	always := decision == "always"
	if always {
		decision = "approved"
		name, isTool := strings.CutPrefix(appr.Action, "tool:")
		var risky = true
		if r.Tools != nil {
			if t, terr := r.Tools.Get(name); terr == nil {
				risky = !tools.CanAutoApprove(t.Risk())
			}
		}
		if !isTool || risky {
			r.reply(ctx, ch, msg.From, "Persetujuan ini tidak bisa dijadikan otomatis — balas 'setuju' atau 'tolak'.")
			return true
		}
		defer func() {
			r.store.SetToolRule(name, store.ToolAuto)
			r.store.AddAuditEntry("owner", "tool:rule", name, store.ToolAuto, task.ID)
		}()
	}
	ok, err := r.store.DecideApproval(appr.ID, decision, "owner:"+msg.From)
	if err != nil || !ok {
		return false
	}
	r.store.AddAuditEntry("owner", "approval:decide", appr.ID, decision, task.ID)
	taskID := task.ID
	go func() {
		_, runErr := r.loop.Resume(context.Background(), taskID)
		// Tugas bisa butuh persetujuan berikutnya (mis. web_search lalu
		// web_fetch): tanyakan lagi di kanal yang sama, bukan hanya di dashboard.
		if r.report(ch, msg.From, sessionID, taskID, r.store.TaskAgent(taskID), agentLabel(r.store, r.store.TaskAgent(taskID)), runErr) {
			r.followHandoff(ch, msg.From, sessionID, taskID)
		}
	}()
	if always {
		r.reply(ctx, ch, msg.From, "Disetujui — tool ini berikutnya berjalan tanpa bertanya (ubah di dashboard → Tools).")
	} else if decision == "approved" {
		r.reply(ctx, ch, msg.From, "Disetujui — melanjutkan tugas.")
	} else {
		r.reply(ctx, ch, msg.From, "Ditolak — tugas dihentikan.")
	}
	return true
}

func (r *Router) reply(ctx context.Context, ch Channel, to, text string) {
	if err := ch.Send(ctx, to, text); err != nil {
		r.log.Error("gagal membalas pesan kanal", "error", err)
	}
}

// sessionPrefix memberi awalan ID sesi per kanal agar riwayat kanal yang
// berbeda tidak tercampur ("wa:" dipertahankan untuk sesi lama).
func sessionPrefix(channel string) string {
	switch channel {
	case "telegram":
		return "tg:"
	case "whatsapp":
		return "wa:" // sesi lama (kanal WhatsApp sudah dihapus)
	default:
		return channel + ":"
	}
}

// parseDecision mengenali balasan approval dari pesan singkat.
func parseDecision(text string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(text)) {
	case "setuju", "ya", "ok", "oke", "approve":
		return "approved", true
	case "selalu", "setuju selalu", "always":
		return "always", true
	case "tolak", "tidak", "batal", "reject":
		return "rejected", true
	}
	return "", false
}

func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("20060102150405.000000")
	}
	return hex.EncodeToString(b)
}
