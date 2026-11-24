# CHANGELOG-v12.md — Perubahan Framework v12.0
Tanggal: 23 November 2026. Dasar: v11.0 + gate review G4 (23 Nov 2026, 17.22 WIB).

## Ringkasan
v12 mencatat gate review G4 yang lulus penuh tanpa kondisi baru: core alpha
selesai — agent loop end-to-end, Token Efficiency Engine, provider nyata,
tools + policy, scheduler, API G4, skema SQLite v2. Produk bergerak dari G3
ke G4 (core alpha). Untuk pertama kalinya IDNBot menjalankan tugas
multi-langkah sungguhan: chat → klasifikasi → provider → tool → jawaban.

## Perubahan per thread
- **Thread 00:** status proyek diperbarui ke G4 (PASS penuh); roadmap
  G3→G4 ditandai selesai + roadmap G4→G5 baru (dashboard P0, WhatsApp,
  memori/retrieval, async).
- **Thread 05:** core alpha dicatat selesai (agent loop, TEE, provider,
  tools, scheduler, API G4, skema v2; koreksi F-G4-01–03).
- **Thread 01, 02, 03, 04, 06–08, TEMPLATES:** hanya header versi
  (isi tidak berubah).
- **IMPLEMENTATION-CHECKLIST-v12.md:** core alpha + gate review G4 dicatat;
  status board diperbarui (EX-006 APPROVED).
- **README-INDEX-v12.md:** indeks 39 berkas; urutan penggunaan diperbarui
  (G0/G1/G2/G4 PASS penuh; G3 bersyarat; langkah berikutnya G5 + COND-G3-001).

## Bukti G4 yang dilipat
- **Repo:** `~/workspace/idnbot/` — commit `aa2d3e5`, 35 berkas
  (+3030/-110 baris dari G3): `internal/{agent,tee,tools,policy,scheduler}`
  baru; gateway diperluas (OpenAI-compatible, Ollama, routing tier,
  failover, redaksi PII, tarif fail-closed, mode terdegradasi); API G4
  (chat, tasks, approvals, costs, tools, schedules); skema SQLite v2.
- **Verifikasi (23 Nov 2026):** `gofmt` bersih; `go vet` lulus; `go build`
  lulus; `go test ./...` lulus (9 paket); biner statis terverifikasi.
- **Smoke test (23 Nov 2026, 17.29 WIB):** "jam berapa sekarang?" → tier 1
  → tool call time_now → jawaban akhir memuat waktu aktual (17:29:17 WIB)
  → completed; jejak langkah lengkap; RSS idle ~12 MB.
- **Verifikasi keamanan:** FR-017 (tool berisiko tidak jalan sebelum
  approval; ExecuteApproved verifikasi ulang status di DB); FR-010
  (idempotency); tarif fail-closed (D-012); redaksi PII; budget stop aman.
- **Koreksi F-G4-01:** mode terdegradasi — tanpa API key, tier 1+ memakai
  mock-local dengan balasan ditandai `[mock-local]` (bukan failover).
- **Koreksi F-G4-02:** waktu DB disimpan UTC (driver modernc mengembalikan
  DATETIME sebagai RFC3339; format tercampur merusak perbandingan SQL).
- **Koreksi F-G4-03:** `ExecuteApproved` — Resume memakai jalur eksekusi
  khusus yang memverifikasi approval di DB sebelum menjalankan tool.

## Audit konsistensi v12
- Semua header versi thread (00–08) + TEMPLATES menyebut 12.0 dan
  menggambarkan perubahan v12 sendiri.
- Status G4 konsisten: Thread 00 (status proyek + roadmap), Thread 05
  (header), checklist v12 (EX-006 APPROVED), README v12.
- COND-G3-001 tetap OPEN dan tercatat konsisten (Thread 00, checklist,
  README, catatan gate review G3).
- Paket: 39 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas
  kecuali dirinya sendiri.

## Isu yang masih terbuka
- COND-G3-001: push ke GitHub + Actions hijau (tenggat 30 Nov 2026).
- Pilihan lisensi spesifik (MIT vs Apache-2.0) — diputuskan sebelum rilis
  publik pertama.
- Provider nyata belum pernah dipanggil ke API live (belum ada API key);
  baseline kualitas tier murah + biaya per task (O-05/O-06) menunggu kunci.
- Klasifikasi TEE heuristik v1 — kualitasnya belum terukur (O-05).
- `Resume` merekonstruksi riwayat dari prompt + hasil tool terakhir
  (riwayat penuh — G5); handler chat/decide masih sinkron (async — G5).
- Usulan dua target biaya (Rp500 standar + anggaran kompleks) belum diputuskan
  (NFR-006, O-04).
- Ambang sqlite-vec / throughput antrean (O-08) — benchmark di G5.
- Kebijakan retensi final — tenggat awal "sebelum G4" (dari traceability G2)
  TERLEWAT: G4 lulus tanpa kebijakan retensi karena kriteria gerbang G4
  tidak mencakup retensi. Diusulkan tenggat baru: sebelum G5 (dashboard +
  memori akan menyimpan data pengguna lebih banyak). Perlu keputusan pemilik.
- G5 belum dimulai: dashboard P0, kanal WhatsApp, memori/retrieval, async.
- Harga model berubah cepat — tarif di laporan riset dan tarif Vikey berlaku
  per tanggal akses dan wajib diverifikasi ulang di baseline.
