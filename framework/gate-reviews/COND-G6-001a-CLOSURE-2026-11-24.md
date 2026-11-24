# Penutupan COND-G6-001(a): Kebijakan Retensi Final — 24 November 2026

**Kondisi:** G6 PASS WITH CONDITIONS — pemilik memutuskan kebijakan retensi
final (bagian (a) dari COND-G6-001; bagian (b) API key Vikey tetap terbuka).
**Status: DITUTUP 24 Nov 2026 06:15 WIB.**

## Keputusan pemilik
Pemilik menyetujui usulan retensi apa adanya (via opsi "Setuju retensi" di
chat, 24 Nov 2026 06:15 WIB):
- Memori eksplisit: sampai pengguna menghapus (tanpa auto-hapus).
- Pesan chat sesi: 30 hari.
- Task terminal + langkah + tool call: 90 hari.
- Cost record: 365 hari.
- Audit entry + approval: 90 hari.
- Backup database: 7 terbaru (sudah diimplementasikan di G6).
- Database sesi WhatsApp: sampai logout.

## Bukti implementasi
- Repo commit retensi `77605ea` (3 berkas, +219/-29): `CleanupExpired()` ditulis ulang di
  `internal/store/memory.go` — mengembalikan `CleanupReport` (pesan, task,
  cost record, audit, approval); memori tidak pernah dihapus otomatis;
  task hanya dihapus bila terminal; cost record tidak ikut terhapus bersama
  task-nya (retensi 365 hari, independen).
- Konstanta retensi final di `internal/store/memory.go`:
  `DefaultRetentionDays = 0` (tanpa kedaluwarsa),
  `DefaultMessageRetentionDays = 30`, `TaskRetentionDays = 90`,
  `CostRetentionDays = 365`, `AuditRetentionDays = 90`,
  `ApprovalRetentionDays = 90`. Tanpa perubahan skema.
- Tes `TestCleanupExpired` (`internal/store/store_test.go`): memori 200 hari
  bertahan; pesan 40 hari terhapus; task terminal 100 hari + langkah + tool
  call + approval terhapus; task non-terminal 100 hari bertahan; cost record
  400 hari terhapus, 100 hari bertahan; audit 100 hari terhapus.
- Verifikasi: `gofmt` bersih; `go vet` lulus; `go build` lulus;
  `go test ./...` lulus (12 paket).
- Di-push ke GitHub via snapshot (lihat `github-push-notes.md`).

## Sisa COND-G6-001
- (b) API key Vikey untuk baseline live tier berbayar — tetap OPEN
  (tenggat 30 Nov 2026).
