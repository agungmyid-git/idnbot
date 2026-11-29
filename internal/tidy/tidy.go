// Package tidy merapikan memori setiap malam: memperbarui profil orang dari
// percakapan hari itu dan menggabungkan memori yang dobel. Ringan: dua
// panggilan model murah (tier 1) per malam, dan dilewati bila tidak ada
// bahan baru.
package tidy

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/agungmyid-git/idnbot/internal/agent"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// Batas agar biaya & konteks tetap kecil.
const (
	maxMessages   = 120
	maxMsgChars   = 9000
	maxMemories   = 250
	maxMemChars   = 12000
	maxMerges     = 20
	minForMerging = 6
)

// Report adalah hasil satu kali perapian.
type Report struct {
	At            time.Time `json:"at"`
	PeopleNew     int       `json:"people_new"`
	PeopleUpdated int       `json:"people_updated"`
	Merged        int       `json:"merged"`  // memori yang digabung ke memori lain
	Skipped       string    `json:"skipped"` // alasan bila tidak ada yang dikerjakan
	Error         string    `json:"error,omitempty"`
}

// Text meringkas laporan untuk Telegram.
func (r Report) Text() string {
	return fmt.Sprintf("🧹 Memori dirapikan: %d profil orang baru, %d diperbarui, %d memori dobel digabung.", r.PeopleNew, r.PeopleUpdated, r.Merged)
}

// Changed: ada yang berubah.
func (r Report) Changed() bool { return r.PeopleNew+r.PeopleUpdated+r.Merged > 0 }

// Tidier menjalankan perapian memori.
type Tidier struct {
	store *store.Store
	mem   *memory.Service
	loop  *agent.Loop
	log   *slog.Logger
	// Notify mengirim ringkasan (mis. ke Telegram) bila ada perubahan.
	Notify func(ctx context.Context, text string) error

	mu   sync.Mutex
	last *Report
}

// New membuat Tidier.
func New(st *store.Store, mem *memory.Service, loop *agent.Loop, log *slog.Logger) *Tidier {
	return &Tidier{store: st, mem: mem, loop: loop, log: log}
}

// Last mengembalikan laporan terakhir (nil bila belum pernah).
func (t *Tidier) Last() *Report {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.last
}

// Start menjalankan perapian setiap hari pada jam lokal hour:minute.
func (t *Tidier) Start(ctx context.Context, loc *time.Location, hour, minute int) {
	go func() {
		for {
			now := time.Now().In(loc)
			next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, loc)
			if !next.After(now) {
				next = next.AddDate(0, 0, 1)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Until(next)):
			}
			r := t.Run(ctx, 24*time.Hour)
			if r.Changed() && t.Notify != nil {
				if err := t.Notify(ctx, r.Text()); err != nil {
					t.log.Warn("gagal mengirim laporan perapian memori", "error", err)
				}
			}
		}
	}()
}

// Run merapikan memori sekarang. window = rentang pesan yang dibaca untuk
// profil orang.
func (t *Tidier) Run(ctx context.Context, window time.Duration) Report {
	r := Report{At: time.Now()}
	var errs []string
	if n, u, err := t.people(ctx, window); err != nil {
		errs = append(errs, "profil orang: "+err.Error())
	} else {
		r.PeopleNew, r.PeopleUpdated = n, u
	}
	if m, err := t.merge(ctx); err != nil {
		errs = append(errs, "gabung memori: "+err.Error())
	} else {
		r.Merged = m
	}
	r.Error = strings.Join(errs, "; ")
	if !r.Changed() && r.Error == "" {
		r.Skipped = "tidak ada yang perlu dirapikan"
	}
	t.store.AddAuditEntry("system", "memory:tidy", "", fmt.Sprintf("orang +%d ~%d, gabung %d", r.PeopleNew, r.PeopleUpdated, r.Merged), r.Error)
	t.mu.Lock()
	t.last = &r
	t.mu.Unlock()
	return r
}

// people memperbarui profil orang dari pesan pemilik dalam rentang window.
func (t *Tidier) people(ctx context.Context, window time.Duration) (created, updated int, err error) {
	msgs, err := t.store.UserMessagesSince(time.Now().Add(-window), maxMessages)
	if err != nil || len(msgs) == 0 {
		return 0, 0, err
	}
	var b strings.Builder
	for _, m := range msgs {
		if b.Len() > maxMsgChars {
			break
		}
		b.WriteString("- " + clip(strings.ReplaceAll(m, "\n", " "), 400) + "\n")
	}
	var known strings.Builder
	for _, p := range t.mem.People() {
		known.WriteString("- " + p.Content + "\n")
	}
	if known.Len() == 0 {
		known.WriteString("(belum ada)\n")
	}
	prompt := `Dari pesan-pesan pemilik di bawah, temukan ORANG NYATA yang ia sebut (rekan, keluarga, teman, klien, dsb. — bukan dirinya sendiri, bukan tokoh publik, bukan agent/bot) beserta hal penting tentang mereka: hubungan dengan pemilik, peran, kebiasaan/preferensi, hal yang perlu diingat.
Gabungkan dengan profil yang sudah ada: tulis ringkasan LENGKAP terbaru per orang (info lama yang masih berlaku tetap dimuat), maks 300 karakter, dalam bahasa pesan.
Hanya orang yang infonya bermakna. Bila tidak ada, balas [].
Balas HANYA JSON: [{"name": "Nama", "summary": "…"}]

Profil yang sudah ada:
` + known.String() + `
Pesan pemilik:
` + b.String()
	out, err := t.loop.Ask(ctx, "memory-tidy", 1, "", prompt)
	if err != nil {
		return 0, 0, err
	}
	var list []struct {
		Name    string `json:"name"`
		Summary string `json:"summary"`
	}
	if err := json.Unmarshal([]byte(jsonPart(out, '[', ']')), &list); err != nil {
		return 0, 0, nil // balasan tidak terbaca: lewati tanpa mengubah apa pun
	}
	for i, p := range list {
		if i >= 15 {
			break
		}
		name := clip(strings.TrimSpace(p.Name), 60)
		if name == "" || strings.TrimSpace(p.Summary) == "" {
			continue
		}
		isNew, changed, err := t.mem.UpsertPerson(name, clip(p.Summary, 400), true)
		if err != nil {
			return created, updated, err
		}
		if isNew {
			created++
		} else if changed {
			updated++
		}
	}
	return created, updated, nil
}

// merge menggabungkan memori utama yang dobel/tumpang tindih.
func (t *Tidier) merge(ctx context.Context) (int, error) {
	all, err := t.store.OwnerMemories(maxMemories)
	if err != nil || len(all) < minForMerging {
		return 0, err
	}
	byID := map[string]store.Memory{}
	var b strings.Builder
	for i, m := range all {
		if b.Len() > maxMemChars {
			break
		}
		key := fmt.Sprintf("m%d", i+1)
		byID[key] = m
		fmt.Fprintf(&b, "%s [%s] %s\n", key, m.Kind, clip(strings.ReplaceAll(m.Content, "\n", " "), 300))
	}
	prompt := `Berikut memori asisten tentang pemiliknya. Cari kelompok memori yang DOBEL atau membahas hal yang SAMA (mis. dua preferensi yang sama, atau fakta lama dan versi barunya). Untuk tiap kelompok tulis satu isi gabungan yang memuat semua info yang masih berlaku (bila bertentangan, pakai yang lebih baru = nomor lebih besar).
Jangan gabungkan memori yang hanya mirip topiknya tetapi isinya berbeda. Jenis harus sama. Bila tidak ada yang dobel, balas [].
Balas HANYA JSON: [{"ids": ["m3", "m9"], "content": "isi gabungan"}]

` + b.String()
	out, err := t.loop.Ask(ctx, "memory-tidy", 1, "", prompt)
	if err != nil {
		return 0, err
	}
	var groups []struct {
		IDs     []string `json:"ids"`
		Content string   `json:"content"`
	}
	if err := json.Unmarshal([]byte(jsonPart(out, '[', ']')), &groups); err != nil {
		return 0, nil
	}
	merged := 0
	used := map[string]bool{}
	for _, g := range groups {
		content := strings.TrimSpace(g.Content)
		if len(g.IDs) < 2 || content == "" || len([]rune(content)) > 700 {
			continue
		}
		var ms []store.Memory
		ok := true
		for _, k := range g.IDs {
			m, found := byID[k]
			if !found || used[k] || (len(ms) > 0 && m.Kind != ms[0].Kind) {
				ok = false
				break
			}
			ms = append(ms, m)
		}
		if !ok || merged+len(ms)-1 > maxMerges {
			continue
		}
		// Simpan ke memori terbaru dalam kelompok, hapus sisanya.
		keep := ms[len(ms)-1]
		if keep.Kind == memory.KindPerson && memory.PersonName(content) == "" {
			continue
		}
		if _, err := t.store.UpdateMemory(keep.ID, content); err != nil {
			return merged, err
		}
		for _, m := range ms[:len(ms)-1] {
			if okDel, _ := t.store.DeleteMemory(m.ID); okDel {
				merged++
				t.store.AddAuditEntry("system", "memory:merge", m.ID, "→ "+keep.ID+": "+clip(m.Content, 120), "")
			}
		}
		for _, k := range g.IDs {
			used[k] = true
		}
	}
	return merged, nil
}

func jsonPart(s string, open, close byte) string {
	i, j := strings.IndexByte(s, open), strings.LastIndexByte(s, close)
	if i < 0 || j <= i {
		return ""
	}
	return s[i : j+1]
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
