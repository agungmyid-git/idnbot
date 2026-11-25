package channel

import (
	"html"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Konversi Markdown (gaya balasan model) ke HTML yang didukung Telegram:
// <b>, <i>, <s>, <code>, <pre>, <a>, <blockquote>. Judul → tebal, daftar →
// "•", tabel → blok monospace, garis → "──────". Teks selalu di-escape.

var (
	mdCodeSpan = regexp.MustCompile("`([^`\n]+)`")
	mdLink     = regexp.MustCompile(`\[([^\]\n]+)\]\(\s*(https?://[^\s)]+|mailto:[^\s)]+)\s*\)`)
	mdBoldIt   = regexp.MustCompile(`\*\*\*([^*\n]+?)\*\*\*`)
	mdBold     = regexp.MustCompile(`\*\*([^*\n]+?)\*\*`)
	mdBoldU    = regexp.MustCompile(`(^|[^\w])__([^_\n]+?)__([^\w]|$)`)
	mdItal     = regexp.MustCompile(`(^|[^\w*])\*([^*\s](?:[^*\n]*[^*\s])?)\*([^\w*]|$)`)
	mdItalU    = regexp.MustCompile(`(^|[^\w])_([^_\s](?:[^_\n]*[^_\s])?)_([^\w]|$)`)
	mdStrike   = regexp.MustCompile(`~~([^~\n]+?)~~`)
	mdHead     = regexp.MustCompile(`^\s*#{1,6}\s+(.*?)\s*#*\s*$`)
	mdHR       = regexp.MustCompile(`^\s*([-*_])(\s*[-*_]){2,}\s*$`)
	mdList     = regexp.MustCompile(`^(\s*)([-*+]|\d+[.)])\s+(.*)$`)
	mdTableSep = regexp.MustCompile(`^\s*\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?\s*$`)
	mdHold     = regexp.MustCompile("\x00(\\d+)\x00")
)

func tgInline(raw string) string {
	var keep []string
	hold := func(s string) string {
		keep = append(keep, s)
		return "\x00" + itoa(len(keep)-1) + "\x00"
	}
	s := mdCodeSpan.ReplaceAllStringFunc(raw, func(m string) string {
		return hold("<code>" + html.EscapeString(mdCodeSpan.FindStringSubmatch(m)[1]) + "</code>")
	})
	s = mdLink.ReplaceAllStringFunc(s, func(m string) string {
		p := mdLink.FindStringSubmatch(m)
		return hold(`<a href="` + html.EscapeString(p[2]) + `">` + tgInline(p[1]) + "</a>")
	})
	s = html.EscapeString(s)
	s = mdBoldIt.ReplaceAllString(s, "<b><i>$1</i></b>")
	s = mdBold.ReplaceAllString(s, "<b>$1</b>")
	s = mdBoldU.ReplaceAllString(s, "$1<b>$2</b>$3")
	s = mdItal.ReplaceAllString(s, "$1<i>$2</i>$3")
	s = mdItalU.ReplaceAllString(s, "$1<i>$2</i>$3")
	s = mdStrike.ReplaceAllString(s, "<s>$1</s>")
	return mdHold.ReplaceAllStringFunc(s, func(m string) string {
		i := 0
		for _, c := range mdHold.FindStringSubmatch(m)[1] {
			i = i*10 + int(c-'0')
		}
		if i < len(keep) {
			return keep[i]
		}
		return ""
	})
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for ; i > 0; i /= 10 {
		b = append([]byte{byte('0' + i%10)}, b...)
	}
	return string(b)
}

func tableCells(l string) []string {
	l = strings.TrimSpace(l)
	l = strings.TrimSuffix(strings.TrimPrefix(l, "|"), "|")
	parts := strings.Split(l, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// TelegramHTML mengubah Markdown menjadi HTML Telegram.
func TelegramHTML(md string) string {
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var out []string
	for i := 0; i < len(lines); {
		line := lines[i]
		trim := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trim, "```"):
			var code []string
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```"); i++ {
				code = append(code, lines[i])
			}
			i++
			out = append(out, "<pre>"+html.EscapeString(strings.Join(code, "\n"))+"</pre>")
		case mdHead.MatchString(line):
			out = append(out, "<b>"+tgInline(mdHead.FindStringSubmatch(line)[1])+"</b>")
			i++
		case mdHR.MatchString(line):
			out = append(out, "──────────")
			i++
		case strings.HasPrefix(trim, ">"):
			var q []string
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">"); i++ {
				q = append(q, strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">"), " "))
			}
			out = append(out, "<blockquote>"+TelegramHTML(strings.Join(q, "\n"))+"</blockquote>")
		case strings.Contains(line, "|") && i+1 < len(lines) && mdTableSep.MatchString(lines[i+1]) && strings.Contains(lines[i+1], "-"):
			rows := [][]string{tableCells(line)}
			for i += 2; i < len(lines) && strings.Contains(lines[i], "|") && strings.TrimSpace(lines[i]) != ""; i++ {
				rows = append(rows, tableCells(lines[i]))
			}
			widths := map[int]int{}
			for _, r := range rows {
				for c, v := range r {
					if n := utf8.RuneCountInString(stripMD(v)); n > widths[c] {
						widths[c] = n
					}
				}
			}
			var b strings.Builder
			for ri, r := range rows {
				for c, v := range r {
					v = stripMD(v)
					if c > 0 {
						b.WriteString(" │ ")
					}
					b.WriteString(v + strings.Repeat(" ", widths[c]-utf8.RuneCountInString(v)))
				}
				b.WriteString("\n")
				if ri == 0 {
					for c := 0; c < len(r); c++ {
						if c > 0 {
							b.WriteString("─┼─")
						}
						b.WriteString(strings.Repeat("─", widths[c]))
					}
					b.WriteString("\n")
				}
			}
			out = append(out, "<pre>"+html.EscapeString(strings.TrimRight(b.String(), "\n"))+"</pre>")
		case mdList.MatchString(line):
			m := mdList.FindStringSubmatch(line)
			indent := strings.Repeat("  ", len(strings.ReplaceAll(m[1], "\t", "    "))/2)
			bullet := m[2]
			if !strings.ContainsAny(bullet, "0123456789") {
				bullet = "•"
				if indent != "" {
					bullet = "◦"
				}
			}
			item := m[3]
			if strings.HasPrefix(item, "[ ] ") {
				item = "☐ " + item[4:]
			} else if strings.HasPrefix(item, "[x] ") || strings.HasPrefix(item, "[X] ") {
				item = "☑ " + item[4:]
			}
			out = append(out, indent+bullet+" "+tgInline(item))
			i++
		default:
			out = append(out, tgInline(line))
			i++
		}
	}
	return strings.Join(out, "\n")
}

var tagRe = regexp.MustCompile(`<[^>]+>`)

// stripMD membuang tanda Markdown (untuk teks polos/sel tabel).
func stripMD(s string) string {
	return html.UnescapeString(tagRe.ReplaceAllString(tgInline(s), ""))
}

// PlainText membuang semua format Markdown (cadangan bila HTML ditolak).
func PlainText(md string) string {
	return html.UnescapeString(tagRe.ReplaceAllString(TelegramHTML(md), ""))
}
