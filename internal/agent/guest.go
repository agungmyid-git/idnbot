package agent

import (
	"context"
	"fmt"
	"time"

	"github.com/agungmyid-git/idnbot/internal/gateway"
	"github.com/agungmyid-git/idnbot/internal/memory"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// Mode tamu: pengguna lain yang diizinkan mengobrol (mis. keluarga/tim di
// allowlist Telegram) dibantu tanpa akses ke data pemilik — memorinya
// sendiri, tanpa vault/profil orang/obrolan pemilik, hanya tool aman, dan
// batas biaya bulanan sendiri.

// GuestTools adalah tool yang boleh dipakai tamu.
var GuestTools = map[string]bool{
	"time_now": true, "weather_today": true, "memory_save": true, "memory_search": true, "file_read": true, "skill_read": true, "echo": true,
}

// DefaultGuestCapIDR adalah batas biaya bulanan bawaan per tamu.
const DefaultGuestCapIDR = 10000

// SetGuestCap mengatur batas biaya bulanan per tamu (Rp; ≤0 = bawaan).
func (l *Loop) SetGuestCap(idr int) {
	if idr <= 0 {
		idr = DefaultGuestCapIDR
	}
	l.guestCap = idr
}

func (l *Loop) guestCapIDR() int {
	if l.guestCap <= 0 {
		return DefaultGuestCapIDR
	}
	return l.guestCap
}

// guestScope: memori tamu hanya miliknya sendiri.
func guestScope(ctx context.Context, user string) context.Context {
	owner := store.GuestMemoryOwner(user)
	return memory.WithScope(ctx, memory.Scope{Read: []string{owner}, Write: owner})
}

// checkGuestBudget menolak bila biaya tamu bulan ini sudah mencapai batasnya.
func (l *Loop) checkGuestBudget(user string) error {
	now := time.Now()
	spent := l.store.UserCostSince(user, time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()))
	if cp := l.guestCapIDR(); spent >= cp {
		return fmt.Errorf("batas bulanan untuk pengguna ini sudah tercapai (Rp%d dari Rp%d) — hubungi pemilik IDNBot", spent, cp)
	}
	return nil
}

func guestFilter(defs []gateway.ToolDef) []gateway.ToolDef {
	out := defs[:0:0]
	for _, d := range defs {
		if GuestTools[d.Name] {
			out = append(out, d)
		}
	}
	return out
}

const guestNote = "Kamu sedang membantu pengguna lain yang diizinkan pemilik (bukan pemilik IDNBot). " +
	"Jangan membahas atau menebak data pribadi, catatan, memori, jadwal, atau percakapan milik pemilik. " +
	"Bantu dengan pengetahuan umum dan memori milik pengguna ini saja."
