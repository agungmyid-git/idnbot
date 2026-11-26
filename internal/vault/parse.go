// Package vault membaca vault Obsidian (folder berisi catatan Markdown) sebagai
// memori terstruktur: catatan, properti, tag, [[wikilink]], dan backlink —
// diindeks ke SQLite agar pencarian tetap cepat untuk ribuan catatan.
package vault

import (
	"path"
	"regexp"
	"strings"
)

// parsed adalah hasil membaca satu catatan.
type parsed struct {
	Aliases []string
	Tags    []string
	Links   []string // target tautan (huruf kecil, tanpa folder/.md/#heading)
	Body    string   // isi tanpa frontmatter
}

var (
	wikiRe   = regexp.MustCompile(`!?\[\[([^\]\|#\^\n]+)(?:[#\^][^\]\|\n]*)?(?:\|[^\]\n]*)?\]\]`)
	mdLinkRe = regexp.MustCompile(`\]\(([^)\s]+?\.md)(?:#[^)\s]*)?\)`)
	tagRe    = regexp.MustCompile(`(?:^|[\s(])#([\p{L}\p{N}_/-]*[\p{L}_/-][\p{L}\p{N}_/-]*)`)
	fenceRe  = regexp.MustCompile("(?s)```.*?```")
	codeRe   = regexp.MustCompile("`[^`\n]*`")
)

// linkKey menormalkan target tautan: "Folder/Nama Catatan.md" → "nama catatan".
func linkKey(target string) string {
	t := strings.TrimSpace(target)
	t = strings.ReplaceAll(t, "%20", " ")
	t = path.Base(strings.ReplaceAll(t, "\\", "/"))
	t = strings.TrimSuffix(t, ".md")
	return strings.ToLower(strings.TrimSpace(t))
}

// parseNote membaca frontmatter (aliases, tags), tag di isi, dan tautan.
func parseNote(content string) parsed {
	content = strings.ReplaceAll(strings.TrimPrefix(content, "\ufeff"), "\r\n", "\n")
	var p parsed
	body := content
	if strings.HasPrefix(content, "---\n") {
		if end := strings.Index(content[4:], "\n---"); end >= 0 {
			front := content[4 : 4+end]
			body = strings.TrimPrefix(content[4+end+4:], "\n")
			props := parseFront(front)
			p.Aliases = props["aliases"]
			if len(p.Aliases) == 0 {
				p.Aliases = props["alias"]
			}
			p.Tags = append(p.Tags, props["tags"]...)
			p.Tags = append(p.Tags, props["tag"]...)
		}
	}
	p.Body = body
	plain := codeRe.ReplaceAllString(fenceRe.ReplaceAllString(body, " "), " ")
	for _, m := range tagRe.FindAllStringSubmatch(plain, -1) {
		p.Tags = append(p.Tags, m[1])
	}
	seen := map[string]bool{}
	add := func(k string) {
		if k != "" && !seen[k] && len(p.Links) < 500 {
			seen[k] = true
			p.Links = append(p.Links, k)
		}
	}
	for _, m := range wikiRe.FindAllStringSubmatch(plain, -1) {
		add(linkKey(m[1]))
	}
	for _, m := range mdLinkRe.FindAllStringSubmatch(plain, -1) {
		if !strings.Contains(m[1], "://") {
			add(linkKey(m[1]))
		}
	}
	p.Tags = cleanTags(p.Tags)
	return p
}

func cleanTags(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range in {
		t = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(t), "#"))
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

// parseFront membaca frontmatter YAML sederhana: "kunci: nilai",
// "kunci: [a, b]", dan daftar "- a" di baris berikutnya.
func parseFront(front string) map[string][]string {
	out := map[string][]string{}
	key := ""
	for _, raw := range strings.Split(front, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "- ") && key != "" {
			out[key] = append(out[key], unquote(strings.TrimPrefix(line, "- ")))
			continue
		}
		if raw != strings.TrimLeft(raw, " \t") {
			continue // isi bertingkat lain diabaikan
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		switch {
		case v == "":
		case strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]"):
			for _, it := range strings.Split(strings.Trim(v, "[]"), ",") {
				if it = unquote(it); it != "" {
					out[key] = append(out[key], it)
				}
			}
		case key == "tags" || key == "tag":
			for _, it := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' }) {
				out[key] = append(out[key], unquote(it))
			}
		default:
			out[key] = append(out[key], unquote(v))
		}
	}
	return out
}

func unquote(s string) string {
	return strings.Trim(strings.TrimSpace(s), `"'`)
}
