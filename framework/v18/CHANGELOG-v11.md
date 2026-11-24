# CHANGELOG-v11.md — Perubahan Framework v11.0
Tanggal: 23 November 2026. Dasar: v10.0 + gate review G3 (23 Nov 2026, 17.17 WIB).

## Ringkasan
v11 mencatat gate review G3 yang lulus bersyarat: kerangka repo IDNBot selesai
dan terverifikasi (Go 1.27.4, SQLite, mock provider, CI, developer guide,
smoke test lulus), dengan satu kondisi COND-G3-001 — push ke GitHub dan
GitHub Actions hijau (tenggat 30 Nov 2026). Produk bergerak dari G2 ke G3
(engineering ready, bersyarat). Untuk pertama kalinya, IDNBot bukan hanya
dokumen: ada kode yang berjalan.

## Perubahan per thread
- **Thread 00:** kondisi baru COND-G3-001 di register kondisi gerbang; status
  proyek diperbarui ke G3 bersyarat; roadmap G2→G3 ditandai selesai + roadmap
  G3→G4 baru (agent loop, TEE, provider nyata, tool + scheduler).
- **Thread 04:** engineering foundation dicatat selesai (repo, toolchain,
  CI, mock provider, developer guide, smoke test).
- **Thread 01, 02, 03, 05–08, TEMPLATES:** hanya header versi (isi tidak berubah).
- **IMPLEMENTATION-CHECKLIST-v11.md:** kerangka repo + gate review G3 dicatat;
  status board diperbarui (EX-005 APPROVED, COND-G3-001 OPEN).
- **README-INDEX-v11.md:** indeks 36 berkas; urutan penggunaan diperbarui
  (G0/G1/G2 PASS penuh; G3 bersyarat; langkah berikutnya G4 + COND-G3-001).

## Bukti G3 yang dilipat
- **Repo:** `~/workspace/idnbot/` — git, branch main, commit awal `012ffff`,
  17 berkas: `cmd/idnbot/main.go`, `internal/{api,config,gateway,
  observability,store}`, `Makefile`, `.github/workflows/ci.yml`,
  `README.md`, `docs/DEVELOPER.md`, `.gitignore`, `go.mod`, `go.sum`.
- **Toolchain:** Go 1.27.4 dipin (`go` + `toolchain` di go.mod);
  satu-satunya dependensi langsung `modernc.org/sqlite v1.63.0` (pure Go).
- **Verifikasi lokal (23 Nov 2026):** `gofmt` bersih; `go vet` lulus;
  `go build` lulus; `go test ./...` lulus (api, config, gateway, store).
- **Smoke test (23 Nov 2026, 17.20 WIB):** `/healthz` ok; `POST /api/v1/chat`
  200 dengan balasan mock + biaya tier 0 Rp0; `/metrics` stub ok; RSS idle
  ~12 MB; startup <1 detik; graceful shutdown tercatat.
- **Koreksi selama G3:** build pertama menghasilkan biner dynamic-linked
  (CGO default aktif); diperbaiki dengan `CGO_ENABLED=0` di Makefile dan CI
  (ADR-005: biner statis) — diverifikasi ulang (`file`: statically linked),
  test tetap lulus.
- **Repo masih lokal** (belum ada remote; belum ada yang di-push). Tidak ada
  berkas LICENSE — pilihan MIT vs Apache-2.0 masih terbuka (D-015).

## Audit konsistensi v11
- Semua header versi thread (00–08) + TEMPLATES menyebut 11.0 dan
  menggambarkan perubahan v11 sendiri.
- COND-G3-001 disebut di Thread 00 (register, status, roadmap), Thread 04
  (header), checklist v11, README v11, dan catatan gate review G3.
- Status G3 konsisten: Thread 00 (status proyek + roadmap), Thread 04
  (header), checklist v11 (EX-005 APPROVED + kondisi), README v11.
- Paket: 36 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas
  kecuali dirinya sendiri.

## Isu yang masih terbuka
- COND-G3-001: push ke GitHub + Actions hijau (tenggat 30 Nov 2026).
- Pilihan lisensi spesifik (MIT vs Apache-2.0) — diputuskan sebelum rilis
  publik pertama (menjadi keharusan bila repo dibuat publik).
- Baseline lanjutan: kualitas tier murah, biaya per task pada task suite
  (menunggu API key); pengukuran di VPS target + ARM/STB (menunggu order VPS).
- Usulan dua target biaya (Rp500 standar + anggaran kompleks) belum diputuskan
  (NFR-006, O-04).
- Ambang sqlite-vec / throughput antrean (O-08) — benchmark di G3/G4.
- Kebijakan retensi final — diputuskan sebelum G4.
- G4 belum dimulai: agent loop, TEE, provider nyata, tool + scheduler.
- Harga model berubah cepat — tarif di laporan riset dan tarif Vikey berlaku
  per tanggal akses dan wajib diverifikasi ulang di baseline.
