package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/store"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// DelegateTool adalah nama tool untuk membagi pekerjaan ke beberapa agent
// sekaligus (paralel).
const DelegateTool = "delegate"

// Batas delegasi agar tetap ringan di perangkat kecil (STB/VPS murah) dan
// biaya tidak berputar-putar.
const (
	// maxDelegatesPerCall: jumlah bagian pekerjaan dalam satu panggilan.
	maxDelegatesPerCall = 4
	// maxDelegatesPerTask: total bagian yang boleh dibagikan satu tugas.
	maxDelegatesPerTask = 8
	// DefaultTeamParallel: agent yang boleh bekerja bersamaan (seluruh IDNBot).
	DefaultTeamParallel = 3
)

// RegisterDelegate mendaftarkan tool delegate: agent pemimpin membagi
// pekerjaan menjadi beberapa bagian, setiap bagian dikerjakan agent lain
// secara paralel, lalu semua hasil dikembalikan sekaligus untuk digabung.
// Aturannya sama dengan ask_agent: agent penerima hanya memakai tool
// berisiko rendah, tidak bisa mendelegasikan lagi, tanpa persetujuan.
func RegisterDelegate(reg *tools.Registry, l *Loop) error {
	return reg.Register(delegateTool{l})
}

// SetTeamParallel mengatur berapa agent boleh bekerja bersamaan untuk
// delegasi (minimal 1). Dipanggil sebelum Loop dipakai.
func (l *Loop) SetTeamParallel(n int) {
	if n < 1 {
		n = 1
	}
	l.teamSem = make(chan struct{}, n)
}

type delegateTool struct{ l *Loop }

func (delegateTool) Name() string           { return DelegateTool }
func (delegateTool) Risk() policy.Risk      { return policy.RiskLow }
func (delegateTool) Timeout() time.Duration { return 6 * time.Minute }
func (delegateTool) MaxOutputBytes() int    { return 16000 }

func (delegateTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"tasks": map[string]any{
				"type":        "array",
				"description": fmt.Sprintf("Bagian pekerjaan, 1–%d. Setiap bagian dikerjakan satu agent secara bersamaan.", maxDelegatesPerCall),
				"minItems":    1,
				"maxItems":    maxDelegatesPerCall,
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"agent": map[string]any{"type": "string", "description": "ID atau nama agent, mis. \"peneliti\""},
						"task":  map[string]any{"type": "string", "description": "Instruksi lengkap beserta konteks (agent itu tidak melihat percakapan ini) dan bentuk hasil yang diharapkan"},
					},
					"required": []string{"agent", "task"},
				},
			},
		},
		"required": []string{"tasks"},
	}
}

func (t delegateTool) Description() string {
	var b strings.Builder
	b.WriteString("Bagi pekerjaan ke beberapa agent tim sekaligus: setiap bagian dikerjakan bersamaan oleh agent yang paling cocok, " +
		"lalu semua hasil dikembalikan untuk kamu gabungkan. Pakai bila pekerjaan punya bagian yang bisa dikerjakan terpisah " +
		"(mis. riset + hitung + terjemah). Untuk satu pertanyaan singkat, pakai ask_agent. ")
	fmt.Fprintf(&b, "Maks %d bagian per panggilan, %d per tugas.", maxDelegatesPerCall, maxDelegatesPerTask)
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

// part adalah satu bagian pekerjaan yang sudah divalidasi.
type part struct {
	agent *store.Agent
	task  string
	subID string
	res   string
	err   error
}

func (t delegateTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	l := t.l
	parentID := taskFrom(ctx)
	if parentID == "" {
		return "", errors.New("delegate hanya bisa dipakai di dalam tugas agent")
	}
	raw, _ := args["tasks"].([]any)
	if len(raw) == 0 {
		return "", errors.New("argumen 'tasks' wajib berisi minimal 1 bagian {agent, task}")
	}
	if len(raw) > maxDelegatesPerCall {
		return "", fmt.Errorf("terlalu banyak bagian (%d) — maks %d per panggilan", len(raw), maxDelegatesPerCall)
	}
	caller := l.profileFor(parentID)
	// Di grup berpemimpin, pekerjaan hanya dibagi ke anggota grup.
	var group *store.SessionInfo
	if task, err := l.store.GetTask(parentID); err == nil {
		if info := l.store.GetSessionInfo(task.SessionID); info.Kind == "group" && info.Lead != "" {
			group = &info
		}
	}
	parts := make([]*part, 0, len(raw))
	for i, r := range raw {
		m, _ := r.(map[string]any)
		who, _ := m["agent"].(string)
		task, _ := m["task"].(string)
		task = strings.TrimSpace(task)
		if task == "" {
			return "", fmt.Errorf("bagian %d: 'task' wajib diisi", i+1)
		}
		if utf8.RuneCountInString(task) > 4000 {
			return "", fmt.Errorf("bagian %d: instruksi terlalu panjang (maks 4000 karakter)", i+1)
		}
		a, err := l.findAgent(who)
		if err != nil {
			return "", fmt.Errorf("bagian %d: %w", i+1, err)
		}
		if a.ID == caller.ID {
			return "", fmt.Errorf("bagian %d: tidak bisa mendelegasikan ke diri sendiri — kerjakan sendiri atau pilih agent lain", i+1)
		}
		if group != nil && !group.IsMember(a.ID) {
			return "", fmt.Errorf("bagian %d: %s bukan anggota grup ini — pilih dari: %s", i+1, a.Name, strings.Join(group.Members, ", "))
		}
		parts = append(parts, &part{agent: a, task: task})
	}

	l.mu.Lock()
	if l.delegs == nil {
		l.delegs = map[string]int{}
	}
	if left := maxDelegatesPerTask - l.delegs[parentID]; len(parts) > left {
		l.mu.Unlock()
		if left <= 0 {
			return "", fmt.Errorf("batas %d bagian delegasi untuk tugas ini sudah tercapai — selesaikan dengan hasil yang ada", maxDelegatesPerTask)
		}
		return "", fmt.Errorf("sisa kuota delegasi tugas ini %d bagian — kurangi jumlah bagian", left)
	}
	l.delegs[parentID] += len(parts)
	sem := l.teamSem
	l.mu.Unlock()

	var names []string
	for _, p := range parts {
		p.subID = "task_" + newID()
		prompt := l.withGoal(parentID, fmt.Sprintf("[Tugas dari agent %s] %s\n\nKerjakan bagianmu saja, langsung dan ringkas; hasilmu akan digabung %s dengan hasil agent lain.",
			caller.Name, p.task, caller.Name))
		if err := l.store.CreateTask(p.subID, "ask:"+parentID, prompt, 1); err != nil {
			return "", fmt.Errorf("gagal membuat tugas untuk %s: %w", p.agent.Name, err)
		}
		l.store.SetTaskAgent(p.subID, p.agent.ID)
		l.store.AddAuditEntry("agent", "agent:delegate", p.subID, caller.ID+" → "+p.agent.ID, parentID)
		names = append(names, p.agent.Name)
	}
	l.store.AddStep(parentID, l.nextStep(parentID), DelegateTool, strings.Join(names, ", "))

	var wg sync.WaitGroup
	for _, p := range parts {
		wg.Add(1)
		go func(p *part) {
			defer wg.Done()
			if sem != nil {
				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctx.Done():
					p.err = ctx.Err()
					l.store.FinishTask(p.subID, store.StateCancelled, "", "dibatalkan sebelum mulai")
					return
				}
			}
			p.res, p.err = l.RunWith(ctx, p.subID, RunOptions{Delegate: true})
		}(p)
	}
	wg.Wait()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	var b strings.Builder
	ok := 0
	for i, p := range parts {
		label := strings.TrimSpace(p.agent.Emoji + " " + p.agent.Name)
		if i > 0 {
			b.WriteString("\n\n")
		}
		if p.err != nil {
			fmt.Fprintf(&b, "### %d. %s — gagal\n%v", i+1, label, p.err)
			continue
		}
		ok++
		fmt.Fprintf(&b, "### %d. %s\n%s", i+1, label, strings.TrimSpace(p.res))
	}
	if ok == 0 {
		return "", fmt.Errorf("semua bagian gagal:\n%s", b.String())
	}
	return b.String(), nil
}

// forgetDelegs membersihkan hitungan delegasi saat tugas induk selesai.
func (l *Loop) forgetDelegs(taskID string) {
	l.mu.Lock()
	delete(l.delegs, taskID)
	l.mu.Unlock()
}
