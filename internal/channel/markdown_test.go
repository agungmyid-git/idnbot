package channel

import (
	"strings"
	"testing"
)

func TestTelegramHTML(t *testing.T) {
	in := "Jujur, **tidak bisa** — *contoh* bagus.\n### Yang dicek:\n1. **Memori** — `kosong`\n- item <b>x</b> & y\n  - sub\n> kutipan *miring*\n\n| A | B |\n|---|---|\n| 1 | **dua** |\n```\nkode <i>\n```\n---\n[situs](https://agung.my.id) nama_file 2*3*4 ~~coret~~"
	got := TelegramHTML(in)
	for _, want := range []string{
		"<b>tidak bisa</b>", "<i>contoh</i>", "<b>Yang dicek:</b>", "1. <b>Memori</b> — <code>kosong</code>",
		"• item &lt;b&gt;x&lt;/b&gt; &amp; y", "  ◦ sub", "<blockquote>kutipan <i>miring</i></blockquote>",
		"<pre>A │ B  \n──┼────\n1 │ dua</pre>", "<pre>kode &lt;i&gt;</pre>", "──────────",
		`<a href="https://agung.my.id">situs</a>`, "nama_file 2*3*4", "<s>coret</s>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("tidak memuat %q\n---\n%s", want, got)
		}
	}
	if strings.Contains(got, "**") || strings.Contains(got, "###") {
		t.Errorf("tanda Markdown tersisa:\n%s", got)
	}
	if p := PlainText("**tebal** dan `kode` & <x>"); p != "tebal dan kode & <x>" {
		t.Errorf("teks polos: %q", p)
	}
}
