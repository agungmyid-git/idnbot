package mission

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/tools"
)

// RegisterTool mendaftarkan tool mission_start: agent bisa memulai misi dari
// chat/Telegram ("kerjakan riset X sampai selesai, kabari saya").
func RegisterTool(reg *tools.Registry, r *Runner) error { return reg.Register(startTool{r}) }

type startTool struct{ r *Runner }

func (startTool) Name() string { return agent.MissionStartTool }
func (startTool) Description() string {
	return "Mulai MISI: pekerjaan besar yang dikerjakan IDNBot sampai selesai di latar (dipecah menjadi beberapa langkah, " +
		"lalu laporan akhir dikirim ke Telegram dan tampil di menu Misi). Pakai bila pemilik meminta pekerjaan panjang/bertahap, " +
		"mis. \"riset dan bandingkan 5 laptop di bawah 8 juta lalu buat rekomendasi\", atau berkata \"kerjakan di latar\". " +
		"Jangan pakai untuk pertanyaan yang bisa dijawab langsung. 'goal' ditulis lengkap beserta konteksnya."
}
func (startTool) Risk() policy.Risk      { return policy.RiskLow }
func (startTool) Timeout() time.Duration { return 10 * time.Second }
func (startTool) MaxOutputBytes() int    { return 1024 }
func (startTool) Parameters() map[string]any {
	return tools.ObjectSchema(map[string][2]string{
		"goal":  {"string", "Tujuan misi yang lengkap dan jelas"},
		"agent": {"string", "ID agent yang mengerjakan (opsional, bawaan idnbot)"},
	}, "goal")
}
func (t startTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	goal, _ := args["goal"].(string)
	agentID, _ := args["agent"].(string)
	m, err := t.r.Start(goal, strings.TrimPrefix(strings.TrimSpace(agentID), "@"), 0)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Misi dimulai (id %s, batas biaya Rp%d): %q. Beri tahu pemilik bahwa misi dikerjakan di latar; "+
		"laporan akhir dikirim ke Telegram dan bisa dipantau di menu Misi di dashboard.", m.ID, m.CapIDR, m.Title), nil
}
