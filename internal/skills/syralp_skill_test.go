package skills

import (
	"os"
	"strings"
	"testing"
)

// Menjaga skill syra-lp di docs/ tetap valid dan tetap hanya boleh memakai
// tool baca Syra LP (tidak ada tool yang menggerakkan dana).
func TestSyraLPSkillFileIsValidAndReadOnly(t *testing.T) {
	b, err := os.ReadFile("../../docs/skills/syra-lp/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	sk, err := Parse("docs/skills/syra-lp/SKILL.md", string(b))
	if err != nil {
		t.Fatal(err)
	}
	if sk.Name != "syra-lp" || len(sk.Triggers) == 0 {
		t.Fatalf("front matter salah: %+v", sk)
	}
	allowed := map[string]bool{"syra_lp_read": true, "syra_lp_scan": true, "syra_lp_daily": true, "time_now": true}
	if len(sk.Tools) == 0 {
		t.Fatal("skill harus membatasi tool")
	}
	for _, tl := range sk.Tools {
		if !allowed[tl] {
			t.Errorf("tool %q tidak boleh ada di skill syra-lp", tl)
		}
	}
	// Pemicu tidak boleh cocok dengan prompt jadwal tiap jam/harian, agar
	// skill tidak dimuat (dan tidak menambah token) pada run otomatis.
	for _, prompt := range []string{
		"Panggil tool syra_lp_scan satu kali, jangan tool lain. Jika hasilnya 0 lolos filter dan tidak ada galat, balas PERSIS [SENYAP] tanpa tambahan teks apa pun. Jika ada KANDIDAT atau ada galat, lapor singkat Bahasa Indonesia dengan jam WIB: nama kolam, TVL, APR efektif 1 jam, fee24j/TVL, perubahan 1 jam, jumlah bin. Tegaskan ini mode bayangan (tidak ada posisi dibuka) dan LP bisa merugikan. Jangan mengarang angka.",
		"Panggil tool syra_lp_daily satu kali, jangan tool lain. Sampaikan hasilnya apa adanya dalam Bahasa Indonesia, ringkas, dengan jam WIB. Tegaskan ini mode bayangan (tidak ada posisi dibuka) dan LP bisa merugikan. Jangan mengarang angka.",
	} {
		low := strings.ToLower(prompt)
		for _, tr := range sk.Triggers {
			if strings.Contains(low, strings.ToLower(tr)) {
				t.Errorf("pemicu %q cocok dengan prompt jadwal otomatis", tr)
			}
		}
	}
}
