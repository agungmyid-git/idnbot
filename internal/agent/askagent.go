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

// AskAgentTool adalah nama tool untuk bertanya ke agent lain.
const AskAgentTool = "ask_agent"

// maxAsksPerTask membatasi berapa kali satu tugas boleh bertanya ke agent
// lain — mencegah biaya berputar-putar.
const maxAsksPerTask = 3

type taskKey struct{}

func withTask(ctx context.Context, taskID string) context.Context {
	return context.WithValue(ctx, taskKey{}, taskID)
}

func taskFrom(ctx context.Context) string {
	id, _ := ctx.Value(taskKey{}).(string)
	return id
}

// RegisterAskAgent mendaftarkan tool ask_agent: agent meminta bantuan agent
// lain (mis. Penulis bertanya ke Peneliti). Agent yang ditanya menjawab
// dengan pengetahuan, memori, dan tool berisiko rendah miliknya; ia tidak
// bisa bertanya lagi ke agent lain dan tidak bisa memicu persetujuan.
func RegisterAskAgent(reg *tools.Registry, l *Loop) error {
	return reg.Register(askAgentTool{l})
}

type askAgentTool struct{ l *Loop }

func (askAgentTool) Name() string           { return AskAgentTool }
func (askAgentTool) Risk() policy.Risk      { return policy.RiskLow }
func (askAgentTool) Timeout() time.Duration { return 3 * time.Minute }
func (askAgentTool) MaxOutputBytes() int    { return 8000 }
func (askAgentTool) Parameters() map[string]any {
	return tools.ObjectSchema(map[string][2]string{
		"agent":    {"string", "ID atau nama agent yang ditanya, mis. \"peneliti\""},
		"question": {"string", "Pertanyaan/permintaan lengkap beserta konteks yang dibutuhkan (agent itu tidak melihat percakapan ini)"},
	}, "agent", "question")
}

func (t askAgentTool) Description() string {
	var b strings.Builder
	b.WriteString("Minta bantuan agent lain di tim IDNBot yang lebih ahli untuk satu bagian pekerjaan, lalu pakai jawabannya. " +
		"Tulis pertanyaan selengkap mungkin karena agent itu tidak melihat percakapan ini. Maksimal 3 kali per tugas.")
	if list, err := t.l.store.ListAgents(); err == nil {
		var team []string
		for _, a := range list {
			if !a.Enabled || len(team) >= 10 {
				continue
			}
			role := a.Role
			if r := []rune(role); len(r) > 60 {
				role = string(r[:60]) + "…"
			}
			team = append(team, fmt.Sprintf("%s (%s)", a.ID, role))
		}
		if len(team) > 1 {
			b.WriteString(" Agent tersedia: " + strings.Join(team, "; ") + ".")
		}
	}
	return b.String()
}

func (t askAgentTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	l := t.l
	parentID := taskFrom(ctx)
	if parentID == "" {
		return "", errors.New("ask_agent hanya bisa dipakai di dalam tugas agent")
	}
	who, _ := args["agent"].(string)
	question, _ := args["question"].(string)
	question = strings.TrimSpace(question)
	if question == "" {
		return "", errors.New("argumen 'question' wajib diisi")
	}
	if utf8.RuneCountInString(question) > 4000 {
		return "", errors.New("pertanyaan terlalu panjang (maks 4000 karakter)")
	}
	caller := l.profileFor(parentID)
	target, err := l.findAgent(who)
	if err != nil {
		return "", err
	}
	if target.ID == caller.ID {
		return "", errors.New("tidak bisa bertanya ke diri sendiri — pilih agent lain")
	}
	l.mu.Lock()
	if l.asks == nil {
		l.asks = map[string]int{}
	}
	if l.asks[parentID] >= maxAsksPerTask {
		l.mu.Unlock()
		return "", fmt.Errorf("batas %d pertanyaan ke agent lain untuk tugas ini sudah tercapai — selesaikan dengan informasi yang ada", maxAsksPerTask)
	}
	l.asks[parentID]++
	l.mu.Unlock()

	subID := "task_" + newID()
	prompt := l.withGoal(parentID, fmt.Sprintf("[Pertanyaan dari agent %s] %s\n\nJawab langsung dan ringkas; jawabanmu akan dipakai agent %s untuk melanjutkan pekerjaannya.",
		caller.Name, question, caller.Name))
	if err := l.store.CreateTask(subID, "ask:"+parentID, prompt, 1); err != nil {
		return "", fmt.Errorf("gagal membuat tugas untuk %s: %w", target.Name, err)
	}
	l.store.SetTaskAgent(subID, target.ID)
	l.store.AddAuditEntry("agent", "agent:ask", subID, caller.ID+" → "+target.ID, parentID)
	l.store.AddStep(parentID, l.nextStep(parentID), "ask_agent", target.Name)
	res, err := l.RunWith(ctx, subID, RunOptions{Delegate: true})
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", err
		}
		return "", fmt.Errorf("%s belum bisa menjawab: %v", target.Name, err)
	}
	label := strings.TrimSpace(target.Emoji + " " + target.Name)
	return fmt.Sprintf("Jawaban %s:\n%s", label, res), nil
}

// findAgent mencari agent aktif berdasarkan ID atau nama (tanpa @, tanpa
// membedakan huruf besar/kecil).
func (l *Loop) findAgent(who string) (*store.Agent, error) {
	key := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(who), "@"))
	list, err := l.store.ListAgents()
	if err != nil {
		return nil, err
	}
	var names []string
	for i := range list {
		a := &list[i]
		if !a.Enabled {
			continue
		}
		names = append(names, a.ID)
		if a.ID == key || strings.ToLower(a.Name) == key {
			return a, nil
		}
	}
	return nil, fmt.Errorf("agent %q tidak ditemukan atau nonaktif; pilih salah satu: %s", who, strings.Join(names, ", "))
}

// forgetAsks membersihkan hitungan pertanyaan saat tugas induk selesai.
func (l *Loop) forgetAsks(taskID string) {
	l.mu.Lock()
	delete(l.asks, taskID)
	l.mu.Unlock()
}
