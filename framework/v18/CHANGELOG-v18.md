# CHANGELOG-v18.md — Perubahan Framework v18.0
Tanggal: 23 November 2026. Dasar: v17.0 + penutupan O-04 + biner strip +
spike sqlite-vec M1 (23 Nov 2026, ~21:30–21:55 WIB).

## Ringkasan
v18 melipat keputusan pemilik atas O-04 (opsi A: plafon tugas kompleks
Rp1.500/task) beserta implementasinya yang sudah di-push ke GitHub. Dua
perbaikan lain ikut dilipat: biner rilis mengecil (strip) dan spike
sqlite-vec M1 yang membuktikan v0.2 tidak perlu pindah driver. G7 tetap
belum lulus.

## Perubahan per thread
- **Thread 00:** status proyek diperbarui (repo commit `d721584`, 53 berkas;
  snapshot ke-5 `0da2de7`); langkah berikutnya diperbarui (O-04 ditutup,
  tersisa retensi + API key + VPS).
- **Thread 02:** O-04 DITUTUP; FR-007 diperbarui (dua target biaya +
  approval budget:continue).
- **Thread 05:** logika tiga tingkat budget + approval budget:continue.
- **Thread 07:** spike sqlite-vec M1 terbukti (modernc murni-Go, tanpa CGO).
- **Thread 01, 03, 04, 06, 08, TEMPLATES:** hanya header versi (isi tidak berubah).
- **IMPLEMENTATION-CHECKLIST-v18.md:** EX-005 + EX-008 diperbarui.
- **README-INDEX-v18.md:** indeks 54 berkas.

## Bukti yang dilipat
- **Keputusan O-04:** pemilik memilih opsi A Rp1.500/task, 23 Nov 2026
  21:35 WIB (via opsi di chat). Usulan di `prd/O-04-two-target-cost-proposal.md`
  ditandai DITUTUP; FR-007 diperbarui di `prd/PRD-v0.1.md`.
- **Repo:** `~/workspace/idnbot/` — commit `d721584` (14 berkas, +267/-27):
  `IDNBOT_COMPLEX_TASK_CAP` (default 1500) di config; `tee.TaskBudgetLevel`
  (tiga tingkat); `store.HasAuditEntry` (dedup catatan) +
  `store.LatestApprovedBudgetApproval` (plafon yang disetujui pemilik);
  loop agen: level kompleks → audit `budget:complex_task` sekali per task +
  log; level terlampaui → approval `budget:continue` (plafon diusulkan = 2×
  plafon berlaku; setiap kelipatan berikutnya butuh approval lagi);
  `Resume` menangani approval budget tanpa eksekusi tool (plafon naik via
  approval yang disetujui). Tes baru: `TestTaskBudgetLevel`,
  `TestComplexBudgetContinues`, `TestComplexBudgetApproval`.
- **Koreksi atas usulan O-04:** usulan menyebut perilaku saat ini saat
  melewati plafon adalah "meminta approval" — kenyataannya kode lama
  MENGGAGALKAN task (failed). Implementasi v18 memperbaiki ini sesuai
  aturan yang disetujui: di atas plafon kompleks task kini benar-benar
  meminta approval, bukan gagal.
- **Biner strip (DEF-007 membaik):** Makefile build memakai
  `-trimpath -ldflags="-s -w"`; 28,5 MB → 19,5 MB (terukur, tetap statis).
- **Smoke test rate limit live:** 130 request cepat → 121× 200 + 9× 429
  (sesuai desain burst 120 + isi ulang).
- **Spike M1:** sqlite-vec bekerja dengan modernc.org/sqlite v1.63.0
  murni-Go tanpa CGO (blank import `modernc.org/sqlite/vec`, tabel vec0 +
  kueri MATCH benar); catatan di
  `research-thread01/notes/spike-sqlite-vec-2026-11-23.md`.
- **Verifikasi:** `gofmt` bersih; `go vet` lulus; `go build` lulus;
  `go test ./...` lulus (12 paket).
- **Push:** snapshot ke-5 `0da2de7` (53 berkas, tanpa ci.yml). Run CI dari
  push ini belum diverifikasi (butuh browser).

## Audit konsistensi v18
- Semua header versi thread (00–08) + TEMPLATES menyebut 18.0 dan
  menggambarkan perubahan v18 sendiri.
- Status O-04 konsisten: Thread 00 (status proyek), Thread 02 (header +
  FR-007), Thread 05 (header), checklist v18 (EX-005), README v18, dokumen
  usulan O-04 (DITUTUP), PRD (FR-007).
- COND-G5-001 + COND-G6-001 tetap OPEN dan konsisten di semua tempat.
- Paket: 57 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas
  kecuali dirinya sendiri.

## Isu yang masih terbuka
- COND-G5-001: verifikasi live WhatsApp (tenggat 30 Nov 2026) — butuh HP
  pemilik + jaringan target.
- COND-G6-001: keputusan retensi final + API key Vikey (tenggat 30 Nov 2026)
  — butuh keputusan pemilik.
- Tier berbayar (Vikey/direct) belum pernah dipanggil live — baseline
  kualitas + biaya per task (O-05/O-06) menunggu API key.
- VPS belum dipesan — deployment belum pernah dilakukan ke target nyata;
  baseline qwen3:4b di VPS (2 vCPU) belum diukur (DEF-008).
- Validasi G7: pengukuran laporan 30 hari (FR-015), uji jaringan 7 hari
  (FR-023), uji instalasi non-teknis (FR-021).
- FR Should ditunda ke v0.2 (D-G5-01): FR-011 skills Markdown, FR-014
  retrieval dokumen, FR-025 Telegram.
- Ambang sqlite-vec (sisa O-08) — ikut FR-014 ke v0.2 (spike membuktikan
  mekanismenya; ambang skala tetap diukur di M1).
- Defect tersisa: DEF-001 (FTS5 80% — perbaikan nyata via vektor di v0.2),
  DEF-002 (WhatsApp live), DEF-003-sisa (tier berbayar belum live), DEF-005
  (token tunggal), DEF-007 (biner 19,5 MB — membaik, tetap dicatat low),
  DEF-008 (latensi/kualitas 1,7B).
- Run CI dari push ke-2 s.d. ke-5 belum diverifikasi (butuh browser).
- G7 belum lulus: gate review final setelah ≥7 hari observasi di VPS (paling
  cepat awal Des 2026).
- Harga model berubah cepat — tarif di laporan riset dan tarif Vikey berlaku
  per tanggal akses dan wajib diverifikasi ulang di baseline.
