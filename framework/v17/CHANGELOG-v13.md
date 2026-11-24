# CHANGELOG-v13.md — Perubahan Framework v13.0
Tanggal: 23 November 2026. Dasar: v12.0 + gate review G5 (23 Nov 2026, 18.18 WIB).

## Ringkasan
v13 mencatat gate review G5 yang lulus bersyarat: feature complete —
dashboard P0, memori persisten + retrieval FTS5, kanal WhatsApp, handler
async, audit trail, ekspor data. Semua FR Must v0.1 terimplementasi; FR
Should diputuskan ditunda ke v0.2 (D-G5-01). Satu kondisi baru: COND-G5-001
(verifikasi live WhatsApp — VM ini tidak dapat menjangkau web.whatsapp.com).
Produk bergerak dari G4 ke G5 (feature complete, bersyarat).

## Perubahan per thread
- **Thread 00:** status proyek diperbarui ke G5 bersyarat; roadmap G4→G5
  ditandai selesai + roadmap G5→G6 baru (validasi Thread 08, deployment
  VPS, penutupan COND-G3-001 + COND-G5-001, kebijakan retensi final).
- **Thread 06:** dashboard P0 + memori + WhatsApp dicatat selesai.
- **Thread 01–05, 07, 08, TEMPLATES:** hanya header versi (isi tidak berubah).
- **IMPLEMENTATION-CHECKLIST-v13.md:** feature complete + gate review G5
  dicatat; status board diperbarui (EX-007 APPROVED); D-G5-01 dicatat.
- **README-INDEX-v13.md:** indeks 42 berkas; urutan penggunaan diperbarui
  (G0/G1/G2/G4 PASS penuh; G3 + G5 bersyarat; langkah berikutnya G6).

## Bukti G5 yang dilipat
- **Repo:** `~/workspace/idnbot/` — commit `13a8ddd`, 42 berkas
  (+2015/-114 baris dari G4): `internal/{memory,channel}` baru; dashboard
  HTML terekam; API G5 (sessions, memory, export, audit, WhatsApp);
  skema SQLite v3 (memories + FTS5 + konteks task).
- **Verifikasi (23 Nov 2026):** `gofmt` bersih; `go vet` lulus; `go build`
  lulus; `go test ./...` lulus (11 paket); biner statis 28,5 MB terverifikasi.
- **Smoke test (23 Nov 2026, 18.30 WIB):** dashboard 200; chat async 202 →
  completed (tool time_now); perintah "ingat:" menyimpan memori; ekspor
  9 kunci; audit mencatat tool/memori/task/ekspor; RSS idle ~19,5 MB.
- **Smoke test WhatsApp (23 Nov 2026, 18.35 WIB):** server langsung siap;
  status pairing → gagal koneksi (TLS handshake timeout ke
  web.whatsapp.com) → retry 30 detik tercatat; session DB terbentuk;
  RSS ~21,7 MB. Pairing live TIDAK dapat diverifikasi di VM ini.
- **Verifikasi keamanan:** allowlist kanal (pengirim tak dikenal diabaikan,
  teruji); approval via WhatsApp memakai jalur decide yang sama (verifikasi
  ulang di DB); system prompt anti-injeksi (FR-022); audit trail (FR-018).
- **Koreksi F-G5-01:** flake sumdb saat `go mod tidy` (whatsmeow) — tidy
  ulang berhasil.
- **Koreksi F-G5-02:** status WhatsApp salah lapor "not_configured" saat
  koneksi gagal + startup tertunda 6 detik — status terekspos sejak awal,
  koneksi di-retry di latar.
- **Koreksi F-G5-03:** paragraf skema v2 usang di DEVELOPER.md dihapus.

## Audit konsistensi v13
- Semua header versi thread (00–08) + TEMPLATES menyebut 13.0 dan
  menggambarkan perubahan v13 sendiri.
- Status G5 konsisten: Thread 00 (status proyek + roadmap), Thread 06
  (header), checklist v13 (EX-007 APPROVED), README v13.
- COND-G3-001 + COND-G5-001 tercatat konsisten (Thread 00, checklist,
  README, catatan gate review G3/G5).
- D-G5-01 tercatat konsisten (Thread 00, checklist, catatan gate review G5).
- Paket: 42 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas
  kecuali dirinya sendiri.

## Isu yang masih terbuka
- COND-G3-001: push ke GitHub + Actions hijau (tenggat 30 Nov 2026).
- COND-G5-001: verifikasi live WhatsApp (tenggat 30 Nov 2026).
- Pilihan lisensi spesifik (MIT vs Apache-2.0) — diputuskan sebelum rilis
  publik pertama.
- Kebijakan retensi final — tenggat "sebelum G4" terlewat; diusulkan
  diputuskan sebelum G6. Angka berjalan bersifat PROVISIONAL (memori
  90 hari, pesan 30 hari).
- Provider nyata belum pernah dipanggil ke API live (belum ada API key);
  baseline kualitas tier murah + biaya per task (O-05/O-06) menunggu kunci.
- Klasifikasi TEE heuristik v1 — kualitasnya belum terukur (O-05).
- Dashboard tanpa autentikasi (bind localhost saja) — autentikasi di G6.
- Validasi G6: benchmark injeksi (FR-022), benchmark memori (FR-013),
  uji instalasi non-teknis (FR-021), uji jaringan 7 hari (FR-023),
  pengukuran laporan 30 hari (FR-015).
- FR Should ditunda ke v0.2 (D-G5-01): FR-011 skills Markdown, FR-014
  retrieval dokumen, FR-025 Telegram.
- Usulan dua target biaya (Rp500 standar + anggaran kompleks) belum diputuskan
  (NFR-006, O-04).
- Ambang sqlite-vec / throughput antrean (O-08) — benchmark di G6.
- G6 belum dimulai: release candidate + validasi + deployment VPS.
- Harga model berubah cepat — tarif di laporan riset dan tarif Vikey berlaku
  per tanggal akses dan wajib diverifikasi ulang di baseline.
