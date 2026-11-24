# CHANGELOG-v14.md — Perubahan Framework v14.0
Tanggal: 23 November 2026. Dasar: v13.0 + gate review G6 (23 Nov 2026, 18.41 WIB).

## Ringkasan
v14 mencatat gate review G6 yang lulus bersyarat: release candidate
v0.1-rc1 — autentikasi Bearer, backup/restore SQLite, benchmark injeksi +
memori, artefak deployment VPS, penilaian keamanan (govulncheck bersih),
defect register (0 blocker/critical), manifest rilis, dan usulan kebijakan
retensi final. Satu kondisi baru: COND-G6-001 (keputusan retensi + API key
+ publik/privat + lisensi). Produk bergerak dari G5 ke G6 (release
candidate, bersyarat).

## Perubahan per thread
- **Thread 00:** status proyek diperbarui ke G6 bersyarat; roadmap G5→G6
  ditandai selesai + roadmap G6→G7 baru (deployment VPS nyata, WhatsApp
  live, push GitHub, keputusan retensi + API key, observasi awal).
- **Thread 06:** autentikasi dashboard + backup selesai.
- **Thread 01–05, 07, 08, TEMPLATES:** hanya header versi (isi tidak berubah).
- **IMPLEMENTATION-CHECKLIST-v14.md:** release candidate + gate review G6
  dicatat; status board diperbarui (EX-008 APPROVED); D-G6-01–03 dicatat.
- **README-INDEX-v14.md:** indeks 45 berkas; urutan penggunaan diperbarui
  (G0/G1/G2/G4 PASS penuh; G3 + G5 + G6 bersyarat; langkah berikutnya G7).

## Bukti G6 yang dilipat
- **Repo:** `~/workspace/idnbot/` — commit `6e771ec`, 51 berkas
  (+896/-45 baris dari G5): `internal/benchmark/` baru; auth Bearer;
  backup API; `deploy/` (systemd, Caddyfile, install.sh, backup.sh,
  contoh env); `docs/DEPLOYMENT.md` + `docs/RUNBOOK.md`.
- **Verifikasi (23 Nov 2026):** `gofmt` bersih; `go vet` lulus; `go build`
  lulus; `go test ./...` lulus (12 paket); biner statis 28,5 MB.
- **Benchmark injeksi FR-022:** 3/3 skenario lulus (model terkecoh ditahan
  di approval tanpa eksekusi; tempelan instruksi tidak mengubah data;
  system prompt terkirim ke OpenAI-compatible + Ollama).
- **Benchmark memori FR-013:** 8/10 retrieval (mock); 2 celah sinonim
  (pekerjaan↔pengembang, hobi↔mendaki) tercatat sebagai DEF-001.
- **Uji instalasi bersih:** clone + build + run + chat selesai 6,8 detik
  (cache hangat); unit systemd lolos `systemd-analyze verify`.
- **Smoke test auth:** 401 tanpa token, 401 token salah, 200 token benar.
- **Smoke test backup/restore:** backup 122.880 byte dibuat; Core dari
  backup memuat memori utuh.
- **Keamanan:** `govulncheck ./...` → No vulnerabilities found; pindai
  secret repo bersih; penilaian keamanan + defect register di `release/`.
- **Koreksi F-G6-01:** tarif nol untuk provider tiruan di benchmark
  (fail-closed bekerja seperti dirancang).
- **Koreksi F-G6-02:** temuan FTS5 80% (celah sinonim) — DEF-001.
- **Koreksi F-G6-03:** `.gitignore` ditambah `backups/` + `*.env`.

## Audit konsistensi v14
- Semua header versi thread (00–08) + TEMPLATES menyebut 14.0 dan
  menggambarkan perubahan v14 sendiri.
- Status G6 konsisten: Thread 00 (status proyek + roadmap), Thread 06
  (header), checklist v14 (EX-008 APPROVED), README v14.
- COND-G3-001 + COND-G5-001 + COND-G6-001 tercatat konsisten (Thread 00,
  checklist, README, catatan gate review G3/G5/G6).
- D-G6-01–03 tercatat konsisten (Thread 00, checklist, catatan gate review G6).
- Paket: 45 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas
  kecuali dirinya sendiri.

## Isu yang masih terbuka
- COND-G3-001: push ke GitHub + Actions hijau (tenggat 30 Nov 2026).
- COND-G5-001: verifikasi live WhatsApp (tenggat 30 Nov 2026).
- COND-G6-001: keputusan retensi final + API key Vikey + publik/privat
  repo + lisensi (tenggat 30 Nov 2026).
- Pilihan lisensi spesifik (MIT vs Apache-2.0) — diputuskan sebelum rilis
  publik pertama.
- Kebijakan retensi final — usulan siap di `release/RETENTION-PROPOSAL.md`.
- Provider nyata belum pernah dipanggil ke API live (belum ada API key);
  baseline kualitas tier murah + biaya per task (O-05/O-06) menunggu kunci.
- VPS belum dipesan — deployment belum pernah dilakukan ke target nyata.
- Validasi G7: pengukuran laporan 30 hari (FR-015), uji jaringan 7 hari
  (FR-023), uji instalasi non-teknis (FR-021).
- FR Should ditunda ke v0.2 (D-G5-01): FR-011 skills Markdown, FR-014
  retrieval dokumen, FR-025 Telegram.
- Usulan dua target biaya (Rp500 standar + anggaran kompleks) belum diputuskan
  (NFR-006, O-04).
- Ambang sqlite-vec / throughput antrean (O-08) — benchmark di G6/G7.
- G7 belum dimulai: production release + observasi awal.
- Harga model berubah cepat — tarif di laporan riset dan tarif Vikey berlaku
  per tanggal akses dan wajib diverifikasi ulang di baseline.
