# CHANGELOG-v16.md — Perubahan Framework v16.0
Tanggal: 23 November 2026. Dasar: v15.0 + penutupan COND-G3-001
(23 Nov 2026 19:47 WIB).

## Ringkasan
v16 mencatat penutupan kondisi pertama dari tiga kondisi terbuka: COND-G3-001
(push GitHub + Actions hijau). Repo `agungmyid-git/idnbot` kini terisi dan CI
hijau. G7 sendiri tetap BELUM LULUS — yang berubah adalah satu kondisi
tertutup dan pengaturan push ke depan (Muse yang mengurus semuanya).

## Perubahan per thread
- **Thread 00:** COND-G3-001 CLOSED di register (dengan bukti + tautan run);
  status proyek diperbarui (dua kondisi terbuka tersisa); roadmap G6→G7:
  item push ditandai selesai.
- **Thread 08:** CI GitHub hijau (run #1, 2 mnt 3 dtk).
- **Thread 01–07, TEMPLATES:** hanya header versi (isi tidak berubah).
- **IMPLEMENTATION-CHECKLIST-v16.md:** EX-005 diperbarui (CI hijau di GitHub);
  kondisi G6 diperbarui (COND-G3-001 ditutup).
- **README-INDEX-v16.md:** indeks 51 berkas; status penutupan COND-G3-001.

## Bukti penutupan COND-G3-001 yang dilipat
- **Snapshot push** 23 Nov 2026 19:42 WIB — commit GitHub `e51824f`, 50 berkas,
  dasar lokal `192ea0b`. Percobaan pertama gagal 403: penyebabnya berkas
  `.github/workflows/ci.yml` (GitHub App Muse tidak punya izin `workflows`).
- **Workflow CI** 23 Nov 2026 19:44 WIB — commit `f3db0b1` via antarmuka web
  GitHub (Chrome pemilik); isi diverifikasi sama persis dengan lokal.
- **Run CI #1 HIJAU** — 2 mnt 3 dtk (job build 1 mnt 57 dtk); Format, Vet,
  Build, Test lolos. Tautan:
  https://github.com/agungmyid-git/idnbot/actions/runs/45177215251
  Peringatan non-gagal: Node.js 20 deprecated.
- **Catatan penutupan:** `gate-reviews/COND-G3-001-CLOSURE-2026-11-23.md`;
  aturan push: `github-push-notes.md`.
- **Pengaturan baru (keputusan pemilik 23 Nov 2026 19:38 WIB):** Muse mengurus
  semua push ke GitHub tiap tonggak selesai; pemilik tidak perlu git.

## Audit konsistensi v16
- Semua header versi thread (00–08) + TEMPLATES menyebut 16.0 dan
  menggambarkan perubahan v16 sendiri.
- Status COND-G3-001 konsisten: Thread 00 (register + status + roadmap),
  checklist v16 (EX-005), README v16, catatan penutupan, `github-push-notes.md`.
- COND-G5-001 + COND-G6-001 tetap OPEN dan konsisten di semua tempat.
- Paket: 51 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas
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
- Usulan dua target biaya (Rp500 standar + anggaran kompleks) belum diputuskan
  (NFR-006, O-04).
- Ambang sqlite-vec / throughput antrean (O-08) — benchmark di G6/G7.
- G7 belum lulus: gate review final setelah ≥7 hari observasi di VPS (paling
  cepat awal Des 2026).
- Harga model berubah cepat — tarif di laporan riset dan tarif Vikey berlaku
  per tanggal akses dan wajib diverifikasi ulang di baseline.
