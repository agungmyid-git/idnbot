# CHANGELOG-v17.md — Perubahan Framework v17.0
Tanggal: 23 November 2026. Dasar: v16.0 + penutupan DEF-004/DEF-006 + usulan
O-04 + peta jalan v0.2 (23 Nov 2026, ~21:00–21:20 WIB).

## Ringkasan
v17 melipat pengerasan keamanan pasca-G6: rate limit API dan penguncian izin
berkas sesi WhatsApp — dua defect dari register G6 kini ditutup. Di luar kode:
usulan dua target biaya (O-04) siap diputuskan pemilik, dan peta jalan v0.2
menuju harness yang berevolusi ditulis sebagai draf. G7 tetap belum lulus.

## Perubahan per thread
- **Thread 00:** status proyek diperbarui (repo commit `76a6d5d`, 53 berkas;
  snapshot ke-3 `601a94a`); langkah berikutnya diperbarui (pilihan O-04 +
  peta jalan v0.2).
- **Thread 03:** rate limit API + izin berkas sesi WhatsApp 0600.
- **Thread 07:** peta jalan v0.2 harness (draf) — REA v1 menjadi tonggak M3.
- **Thread 01, 02, 04–06, 08, TEMPLATES:** hanya header versi (isi tidak berubah).
- **IMPLEMENTATION-CHECKLIST-v17.md:** EX-005 + EX-008 diperbarui.
- **README-INDEX-v17.md:** indeks 54 berkas.

## Bukti yang dilipat
- **Repo:** `~/workspace/idnbot/` — commit `76a6d5d` (5 berkas, +223/-27):
  `internal/api/ratelimit.go` + tes baru; `internal/channel/whatsapp.go`
  (chmod 0600 berkas sesi); `docs/DEVELOPER.md` (catatan rate limit +
  koreksi: `/metrics` butuh auth sejak persiapan G7).
- **Rate limit (DEF-004 DITUTUP):** token bucket per IP, isi ulang 2/detik,
  burst 120; 429 `RATE_LIMITED` + `Retry-After`; `/healthz` tidak dibatasi;
  X-Forwarded-For sengaja tidak dipercaya. Tes: burst habis → 429 → isi
  ulang → lolos; IP lain punya bucket sendiri; `/healthz` tak terbatas.
- **Izin sesi WhatsApp (DEF-006 DITUTUP):** `restrictSessionFiles` mengunci
  0600 berkas DB sesi (+ `-wal`/`-shm` bila ada), best-effort dengan log
  peringatan bila gagal.
- **Verifikasi:** `gofmt` bersih; `go vet` lulus; `go build` lulus;
  `go test ./...` lulus (12 paket).
- **Push:** snapshot ke-3 `601a94a` (53 berkas, tanpa ci.yml). Run CI dari
  push ini belum diverifikasi (butuh browser).
- **Usulan O-04:** `prd/O-04-two-target-cost-proposal.md` — opsi plafon tugas
  kompleks Rp1.500/Rp3.000/Rp5.000 (rekomendasi Rp3.000), hitungan dari tarif
  terverifikasi; menunggu pilihan pemilik.
- **Peta jalan v0.2:** `release/ROADMAP-v0.2-harness.md` (DRAF) — M1 retrieval
  vektor, M2 skills, M3 REA v1, M4 Telegram, M5 sandbox (keputusan terpisah),
  M6 pengerasan; diputuskan setelah v0.1 lulus G7.

## Audit konsistensi v17
- Semua header versi thread (00–08) + TEMPLATES menyebut 17.0 dan
  menggambarkan perubahan v17 sendiri.
- Status DEF-004 + DEF-006 konsisten: Thread 00 (status proyek), Thread 03
  (header), checklist v17 (EX-005), README v17.
- COND-G5-001 + COND-G6-001 tetap OPEN dan konsisten di semua tempat.
- Paket: 54 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas
  kecuali dirinya sendiri.

## Isu yang masih terbuka
- COND-G5-001: verifikasi live WhatsApp (tenggat 30 Nov 2026) — butuh HP
  pemilik + jaringan target.
- COND-G6-001: keputusan retensi final + API key Vikey (tenggat 30 Nov 2026)
  — butuh keputusan pemilik.
- O-04: pilihan plafon tugas kompleks — menunggu pemilik.
- Tier berbayar (Vikey/direct) belum pernah dipanggil live — baseline
  kualitas + biaya per task (O-05/O-06) menunggu API key.
- VPS belum dipesan — deployment belum pernah dilakukan ke target nyata;
  baseline qwen3:4b di VPS (2 vCPU) belum diukur (DEF-008).
- Validasi G7: pengukuran laporan 30 hari (FR-015), uji jaringan 7 hari
  (FR-023), uji instalasi non-teknis (FR-021).
- FR Should ditunda ke v0.2 (D-G5-01): FR-011 skills Markdown, FR-014
  retrieval dokumen, FR-025 Telegram.
- Ambang sqlite-vec (sisa O-08) — ikut FR-014 ke v0.2.
- Defect tersisa: DEF-001 (FTS5 80% — perbaikan nyata via vektor di v0.2),
  DEF-002 (WhatsApp live), DEF-003-sisa (tier berbayar belum live), DEF-005
  (token tunggal), DEF-007 (biner 28,5 MB), DEF-008 (latensi/kualitas 1,7B).
- Run CI dari push ke-2/ke-3 belum diverifikasi (butuh browser).
- G7 belum lulus: gate review final setelah ≥7 hari observasi di VPS (paling
  cepat awal Des 2026).
- Harga model berubah cepat — tarif di laporan riset dan tarif Vikey berlaku
  per tanggal akses dan wajib diverifikasi ulang di baseline.
