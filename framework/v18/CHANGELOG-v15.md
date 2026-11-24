# CHANGELOG-v15.md — Perubahan Framework v15.0
Tanggal: 23 November 2026. Dasar: v14.0 + persiapan G7 + penilaian kesiapan G7
(23 Nov 2026, 18:51–19:30 WIB).

## Ringkasan
v15 mencatat persiapan G7 yang selesai dan penilaian kesiapan G7 yang
menyatakan **G7 BELUM DAPAT LULUS**: metrik Prometheus nyata, alert plafon
80%, uji rollback, draf release notes, checklist UAT, dan — yang terpenting —
**panggilan provider live pertama IDNBot berhasil** melalui Ollama lokal
(qwen3:1.7b, gratis, Rp0). Repo diputuskan PRIVAT selama pengembangan
(lisensi ditunda ke rilis publik); repo GitHub sudah dibuat pemilik, tetapi
push via konektor Muse gagal 403 karena GitHub App hanya punya akses baca —
pemilik push manual dari komputernya. Tiga kondisi (COND-G3-001, COND-G5-001,
COND-G6-001) tetap terbuka dengan tenggat 30 Nov 2026.

## Perubahan per thread
- **Thread 00:** status proyek diperbarui ke G7 persiapan (G7 belum lulus);
  roadmap G6→G7 ditandai persiapan selesai + 6 item tersisa (VPS, WhatsApp
  live, push GitHub, retensi + API key, observasi, gate review final);
  register kondisi dilengkapi (COND-G5-001 + COND-G6-001 ditambahkan —
  sebelumnya hanya COND-G3-001 yang tercatat di tabel); D-015 diperjelas
  (lisensi ditunda, repo PRIVAT).
- **Thread 06:** metrik Prometheus nyata + alert plafon 80%.
- **Thread 08:** panggilan live pertama + penilaian kesiapan G7 + DEF-003
  tertutup sebagian + DEF-008 baru.
- **Thread 01–05, 07, TEMPLATES:** hanya header versi (isi tidak berubah).
- **IMPLEMENTATION-CHECKLIST-v15.md:** item G6 ditandai APPROVED dengan bukti;
  EX-009 IN PROGRESS; EX-011 diperbarui (panggilan live Ollama).
- **README-INDEX-v15.md:** indeks 48 berkas; status G7 persiapan.

## Bukti persiapan G7 yang dilipat
- **Repo:** `~/workspace/idnbot/` — commit `192ea0b`, 51 berkas:
  `7f8dbfc` (metrik + alert + rollback + release notes + UAT) dan `192ea0b`
  (model Ollama tier 0 dapat diatur via `IDNBOT_OLLAMA_MODEL`; biaya Rp0
  untuk semua model provider ollama — sebelumnya hanya `qwen3:4b` yang
  di-hardcode).
- **Metrik:** `/metrics` format Prometheus (uptime, tasks per state, biaya
  bulan ini, pending approvals, memori); kini berada di balik auth (hanya
  `/healthz` publik). Tes `TestMetrics` lulus.
- **Alert plafon 80%:** setelah tiap pencatatan biaya, bila total bulan ini
  ≥ 80% plafon dan belum ada entri audit `budget:alert_80` bulan ini →
  entri audit + log + callback WhatsApp self-chat. Tes `TestBudgetAlert`
  lulus (sekali per bulan, dedup terverifikasi).
- **Uji rollback:** biner G5 berjalan terhadap backup dari biner G7-prep —
  healthz OK, memori utuh.
- **Panggilan live pertama (Ollama):** instalasi Ollama di VM (zstd dulu,
  lalu pull lewat `ollama serve` dari shell karena daemon systemd tidak
  mewarisi proxy egress); model qwen3:1.7b (1,4 GB). Panggilan #1 "Ceritakan
  satu kalimat tentang kucing." → 37 dtk, jawaban model asli Bahasa
  Indonesia, biaya Rp0 (108 in / 122 out token — output mencakup token
  penalaran). Panggilan #2 "Sebutkan warna langit siang hari." → 73 dtk,
  jawaban panjang tapi berhalusinasi ("umumnya hijau atau biru").
  Baseline: `research-thread01/notes/baseline-ollama-live-2026-11-23.md`.
- **Verifikasi:** `gofmt` bersih; `go vet` lulus; `go build` lulus;
  `go test ./...` lulus (12 paket).
- **Koreksi F-G7-01:** prompt uji pertama ("halo, siapa kamu?") terklasifikasi
  tier 1 (kata tanya) sehingga jatuh ke mock-local — bukan bug, klasifikasi
  bekerja sesuai desain; uji diulang dengan prompt tier 0.

## Audit konsistensi v15
- Semua header versi thread (00–08) + TEMPLATES menyebut 15.0 dan
  menggambarkan perubahan v15 sendiri.
- Status G7 konsisten: Thread 00 (status proyek + roadmap), Thread 08
  (header), checklist v15 (EX-009 IN PROGRESS), README v15, catatan gate
  review G7.
- COND-G3-001 + COND-G5-001 + COND-G6-001 tercatat konsisten (Thread 00
  register + status + roadmap, checklist, README, catatan gate review
  G3/G5/G6/G7).
- Repo PRIVAT + lisensi ditunda konsisten (Thread 00 D-015 + status + roadmap,
  checklist, README, catatan gate review G7).
- Paket: 48 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas
  kecuali dirinya sendiri.

## Isu yang masih terbuka
- COND-G3-001: push ke GitHub + Actions hijau (tenggat 30 Nov 2026) — repo
  dibuat pemilik 23 Nov 19:15 WIB; push manual oleh pemilik (konektor gagal
  403); ZIP repo G7: `IDNBot_Repo_G7.zip` (md5 b4b1215b5d6b7e1e9c6003eebd63569d).
- COND-G5-001: verifikasi live WhatsApp (tenggat 30 Nov 2026).
- COND-G6-001: keputusan retensi final + API key Vikey (tenggat 30 Nov 2026);
  visibilitas repo sudah diputuskan PRIVAT; lisensi ditunda.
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
