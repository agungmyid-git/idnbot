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
	if err := reg.Register(syraLPReadTool{c}); err != nil {
		return err
	}
	return reg.Register(syraLPScanTool{c})
}

// syraLPScanTool memindai kolam panas dan menerapkan filter strategi di
// KODE (bukan oleh model): mode bayangan, hanya menilai dan melaporkan.
type syraLPScanTool struct{ c *syralp.Client }

func (syraLPScanTool) Name() string { return "syra_lp_scan" }
func (syraLPScanTool) Description() string {
	return "Pindai kolam panas Syra LP (jendela 1 jam) dan terapkan filter strategi: TVL, fee/TVL 24 jam (gerbang Syra), APR efektif, transaksi, volume, " +
		"hard skip, dan jumlah bin. MODE BAYANGAN: hanya menilai dan melaporkan kandidat, tidak membuka posisi apa pun. " +
		"Sampaikan hasilnya apa adanya; jangan mengarang angka."
}
func (syraLPScanTool) Risk() policy.Risk          { return policy.RiskLow }
func (syraLPScanTool) Timeout() time.Duration     { return 120 * time.Second }
func (syraLPScanTool) MaxOutputBytes() int        { return 8000 }
func (syraLPScanTool) Parameters() map[string]any { return ObjectSchema(map[string][2]string{}) }
func (t syraLPScanTool) Execute(ctx context.Context, _ map[string]any) (string, error) {
	vs, notes, err := syralp.ScanWith(ctx, t.c, syralp.NewDex(), syralp.DefaultConfig())
	if err != nil {
		return "", err
	}
	return clipText(syralp.Report(vs, notes, 8), 7800), nil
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

// RunSource mengambil riwayat pindai (keluaran syra_lp_scan) sejak waktu tertentu.
type RunSource func(since time.Time) ([]syralp.Run, error)

// TrackSource mengambil kandidat yang dilacak (beserta foto lanjutannya) sejak waktu tertentu.
type TrackSource func(since time.Time) ([]syralp.TrackRow, error)

// syraLPDailyTool meringkas pindai 24 jam terakhir dari riwayat tool call
// dan pekerja, ditambah hasil hipotetis pelacak kandidat bila tersedia.
type syraLPDailyTool struct {
	src   RunSource
	track TrackSource
	loc   *time.Location
	now   func() time.Time
}

// RegisterSyraLPDaily mendaftarkan tool ringkasan harian Syra LP. track boleh nil.
func RegisterSyraLPDaily(reg *Registry, src RunSource, loc *time.Location, track TrackSource) error {
	return reg.Register(syraLPDailyTool{src: src, track: track, loc: loc, now: time.Now})
}

func (syraLPDailyTool) Name() string { return "syra_lp_daily" }
func (syraLPDailyTool) Description() string {
	return "Ringkasan harian pindai Syra LP (24 jam terakhir) dari riwayat pindai tiap jam: jumlah pindai, kandidat yang pernah lolos, " +
		"alasan penolakan terbanyak, dan galat. Dihitung di kode dari data tercatat, termasuk hasil hipotetis pelacak kandidat (+1/+6/+24 jam). MODE BAYANGAN, tidak membuka posisi. " +
		"Sampaikan apa adanya; jangan mengarang angka."
}
func (syraLPDailyTool) Risk() policy.Risk          { return policy.RiskLow }
func (syraLPDailyTool) Timeout() time.Duration     { return 30 * time.Second }
func (syraLPDailyTool) MaxOutputBytes() int        { return 6000 }
func (syraLPDailyTool) Parameters() map[string]any { return ObjectSchema(map[string][2]string{}) }
func (t syraLPDailyTool) Execute(_ context.Context, _ map[string]any) (string, error) {
	const hours = 24
	now := t.now()
	runs, err := t.src(now.Add(-hours * time.Hour))
	if err != nil {
		return "", err
	}
	out := syralp.Summarize(runs, t.loc, now, hours)
	if t.track != nil {
		rows, terr := t.track(now.Add(-14 * 24 * time.Hour))
		if terr != nil {
			out += "Pelacak kandidat: gagal dibaca (" + terr.Error() + ").\n"
		} else {
			out += "\n" + syralp.SummarizeTracker(rows, 18.8)
		}
	}
	return clipText(out, 5800), nil
}
