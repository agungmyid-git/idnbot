package tools

import (
	"context"
	"fmt"
	"time"

	"github.com/agungmyid-git/idnbot/internal/policy"
)

// timeNowTool mengembalikan waktu saat ini (zona Asia/Jakarta). Risiko rendah.
type timeNowTool struct{}

func (timeNowTool) Name() string           { return "time_now" }
func (timeNowTool) Description() string    { return "Waktu saat ini (WIB)" }
func (timeNowTool) Risk() policy.Risk      { return policy.RiskLow }
func (timeNowTool) Timeout() time.Duration { return 5 * time.Second }
func (timeNowTool) MaxOutputBytes() int    { return 1024 }
func (timeNowTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.UTC
	}
	return time.Now().In(loc).Format("2006-01-02 15:04:05 WIB"), nil
}

// echoTool mengembalikan teks yang diberikan (untuk pengujian loop).
type echoTool struct{}

func (echoTool) Name() string           { return "echo" }
func (echoTool) Description() string    { return "Mengembalikan teks yang diberikan" }
func (echoTool) Risk() policy.Risk      { return policy.RiskLow }
func (echoTool) Timeout() time.Duration { return 5 * time.Second }
func (echoTool) MaxOutputBytes() int    { return 4096 }
func (echoTool) Parameters() map[string]any {
	return ObjectSchema(map[string][2]string{"text": {"string", "Teks yang dikembalikan"}}, "text")
}
func (echoTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	text, ok := args["text"].(string)
	if !ok {
		return "", fmt.Errorf("argumen 'text' wajib diisi")
	}
	return text, nil
}

// RegisterBuiltins mendaftarkan tool bawaan v0.1.
func RegisterBuiltins(reg *Registry) error {
	for _, t := range []Tool{timeNowTool{}, echoTool{}} {
		if err := reg.Register(t); err != nil {
			return err
		}
	}
	return nil
}
