package tools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/syralp"
)

// syraLPReadTool membaca status wallet/posisi/kolam dari Syra LP (baca-saja).
// Tidak ada tool di sini yang membuka/menutup posisi atau menggerakkan dana;
// daftar tool yang boleh dipanggil dikunci di package syralp.
type syraLPReadTool struct{ c *syralp.Client }

// RegisterSyraLPTools mendaftarkan tool baca Syra LP.
func RegisterSyraLPTools(reg *Registry, c *syralp.Client) error {
	return reg.Register(syraLPReadTool{c})
}

func (syraLPReadTool) Name() string { return "syra_lp_read" }
func (syraLPReadTool) Description() string {
	return "Baca-saja untuk bot LP Syra (Solana): saldo & alamat wallet, posisi terbuka/tertutup, pindai kolam panas, ringkasan PnL. " +
		"Tidak bisa membuka/menutup posisi atau memindahkan dana. Tool: " + strings.Join(syralp.AllowedTools(), ", ") + ". " +
		"Jangan mengarang saldo, APR, atau hasil; kutip apa adanya dari keluaran."
}
func (syraLPReadTool) Risk() policy.Risk      { return policy.RiskLow }
func (syraLPReadTool) Timeout() time.Duration { return 60 * time.Second }
func (syraLPReadTool) MaxOutputBytes() int    { return 8000 }
func (syraLPReadTool) Parameters() map[string]any {
	s := ObjectSchema(map[string][2]string{
		"tool":   {"string", "Nama tool Syra LP (baca-saja)."},
		"params": {"object", "Parameter tool, mis. {\"limit\":10,\"window\":\"1h\"} untuk lpbot-hot. Kosongkan bila tidak perlu."},
	}, "tool")
	p := s["properties"].(map[string]any)
	p["tool"].(map[string]any)["enum"] = syralp.AllowedTools()
	return s
}
func (t syraLPReadTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	tool := argStr(args, "tool")
	if tool == "" {
		return "", fmt.Errorf("isi argumen tool")
	}
	params, _ := args["params"].(map[string]any)
	out, err := t.c.Call(ctx, tool, params)
	if err != nil {
		return "", err
	}
	return clipText(out, 7800), nil
}
