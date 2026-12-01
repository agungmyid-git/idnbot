// Package memx menjaga pemakaian RAM IDNBot tetap kecil di perangkat
// mungil (STB 1–2 GB). Hanya memori kerja sementara yang dilepas — sisa
// pemrosesan foto, PDF, atau suara. Memori, riwayat, berkas, dan semua
// hasil kerja ada di database dan disk, tidak tersentuh.
package memx

import (
	"os"
	"runtime"
	"runtime/debug"
	"sync"
	"time"
)

// SoftLimit adalah batas memori lunak bawaan: mendekati batas ini Go
// membersihkan memori lebih rajin. Bukan batas keras — IDNBot tidak
// dihentikan bila sesaat melewatinya (mis. memproses PDF besar).
const SoftLimit = 64 << 20

// idleSlack: memori bebas yang masih dipegang proses sebelum dikembalikan
// ke sistem pada pemeriksaan berkala.
const idleSlack = 4 << 20

// Setup memasang batas lunak (kecuali GOMEMLIMIT diatur pengguna) dan
// pemeriksaan berkala tiap interval.
func Setup(interval time.Duration) {
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(SoftLimit)
	}
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for range t.C {
			var ms runtime.MemStats
			runtime.ReadMemStats(&ms)
			if ms.HeapIdle-ms.HeapReleased > idleSlack {
				debug.FreeOSMemory()
			}
		}
	}()
}

var (
	mu      sync.Mutex
	pending bool
)

// Soon meminta memori kerja dikembalikan ke sistem beberapa detik lagi —
// dipanggil setelah pekerjaan berat (foto, PDF, suara). Beberapa panggilan
// berdekatan digabung menjadi satu.
func Soon() {
	mu.Lock()
	defer mu.Unlock()
	if pending {
		return
	}
	pending = true
	time.AfterFunc(3*time.Second, func() {
		mu.Lock()
		pending = false
		mu.Unlock()
		debug.FreeOSMemory()
	})
}
