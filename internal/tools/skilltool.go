package tools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/skills"
)

// skillReadTool membaca bagian skill yang panjang sesuai kebutuhan agen
// (hanya cuplikan awal + daftar isi yang selalu dikirim ke model). Hanya
// membaca berkas skill terpasang — risiko rendah.
type skillReadTool struct{ current func() *skills.Set }

// NewSkillReadTool membuat tool skill_read; current mengembalikan skill yang
// sedang dimuat (ikut berubah saat skill dimuat ulang).
func NewSkillReadTool(current func() *skills.Set) Tool { return skillReadTool{current} }

const skillChunk = 6000

func (skillReadTool) Name() string { return skills.ReadToolName }
func (skillReadTool) Description() string {
	return "Baca bagian instruksi skill yang panjang. Isi section dengan judul bagian dari daftar bagian skill, " +
		"atau offset untuk melanjutkan bacaan."
}
func (skillReadTool) Risk() policy.Risk      { return policy.RiskLow }
func (skillReadTool) Timeout() time.Duration { return 5 * time.Second }
func (skillReadTool) MaxOutputBytes() int    { return skillChunk + 400 }
func (skillReadTool) Parameters() map[string]any {
	s := ObjectSchema(map[string][2]string{
		"name":    {"string", "Nama skill (tanpa /)"},
		"section": {"string", "Judul bagian yang ingin dibaca (boleh sebagian kata)"},
		"offset":  {"integer", "Posisi lanjutan dari bacaan sebelumnya (opsional)"},
	}, "name")
	return s
}

func (t skillReadTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	name, _ := args["name"].(string)
	name = strings.TrimPrefix(strings.TrimSpace(name), "/")
	sk := t.current().Get(name)
	if sk == nil {
		return "", fmt.Errorf("skill %q tidak ditemukan atau tidak aktif", name)
	}
	section, _ := args["section"].(string)
	offset := 0
	if f, ok := args["offset"].(float64); ok && f > 0 {
		offset = int(f)
	}
	text, next := sk.Section(section, offset, skillChunk)
	if text == "" {
		if section != "" {
			return "bagian " + section + " tidak ditemukan. Daftar bagian:\n- " + strings.Join(sk.Outline(), "\n- "), nil
		}
		return "(akhir isi skill)", nil
	}
	if next >= 0 {
		text += fmt.Sprintf("\n\n[bersambung — panggil lagi dengan offset=%d", next)
		if section != "" {
			text += fmt.Sprintf(" dan section=%q", section)
		}
		text += "]"
	}
	return text, nil
}
