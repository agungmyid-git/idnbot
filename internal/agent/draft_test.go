package agent

import "testing"

func TestParseDraft(t *testing.T) {
	d, ok := parseDraft("Berikut usulannya:\n```json\n{\"name\":\"Pencatat\",\"emoji\":\"📝\",\"role\":\"Merangkum rapat\",\"instructions\":\"- ringkas\\n- poin\",\"memory_mode\":\"aneh\"}\n```")
	if !ok || d.Name != "Pencatat" || d.Emoji != "📝" || d.MemoryMode != "shared" {
		t.Fatalf("draf salah: %+v %v", d, ok)
	}
	for _, bad := range []string{"", "tidak ada json", `{"name":""}`, `{"name":"A","role":""}`, "{rusak"} {
		if _, ok := parseDraft(bad); ok {
			t.Errorf("seharusnya gagal: %q", bad)
		}
	}
}
