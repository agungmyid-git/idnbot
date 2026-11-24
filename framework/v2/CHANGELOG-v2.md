# CHANGELOG — Framework IDNBot v2.0
Tanggal: 22 November 2026
Dasar: `IDNBot_Framework_Complete_Threads_00-08.zip` (v1, 9 dokumen, 22 Nov 2026 15.44 WIB)
Disusun oleh: Muse, atas permintaan Agung — berdasarkan review framework 22 Nov 2026 22.46 WIB.

## Prinsip v2
Tidak ada isi v1 yang dihapus — semua mandat, gerbang, dan kriteria asli dipertahankan. v2 menambahkan hal yang hilang agar framework dapat dieksekusi dan dinilai: angka, pemilik, bukti, dan format konkret. Semua nilai angka baru berlabel **sementara** hingga divalidasi baseline Thread 01.

## Perubahan per thread

### 00 — Project Control Center
- Gate evidence checklist G0–G7: artefak bukti wajib, verifikator, dan kriteria lulus per gerbang.
- Decision log terisi: D-001–D-007 (TEE wajib v0.1; core independen dari dashboard; larangan self-rewrite; provider-agnostic; kepemilikan REA/TEE; bahasa dokumen Indonesia; angka sementara hingga ada baseline).
- Risk register terisi: R-01–R-09 dengan probabilitas, dampak, mitigasi, pemilik, dan status.
- Kepemilikan lintas thread: REA milik 07; TEE dibangun 05, disempurnakan 07; kontrak mock provider milik 04.
- Bagian baru: lisensi & distribusi (belum diputuskan, batas sebelum G1); anggaran & jadwal target (belum diisi); pemilik & ritme kerja; kepatuhan UU PDP.
- Glosarium (REA, TEE, gerbang, handover, sandbox, MoSCoW/RICE, ADR, quality guardrail).
- Format handover konkret (6 butir).

### 01 — Research & Technical Audit
- Checklist audit per kandidat (9 aspek + rekomendasi build/reuse/integrate/reject).
- Protokol pengukuran baseline: lingkungan ukur, benchmark task, metrik, laporan baseline.
- Standar bukti klaim (terverifikasi/parsial/tidak tersedia/belum terverifikasi).
- Source registry (format pencatatan sumber).
- Penyerahan pipeline REA ke Thread 07 setelah G1.

### 02 — Product Requirements & Strategy
- Target angka sementara v0.1: RAM idle ≤256 MB, peak ≤1 GB, startup ≤3 dtk, latensi p95 ≤5 dtk, biaya ≤Rp500/task berhasil, task success ≥80%, setup ≤15 mnt, uptime ≥99%, WCAG 2.1 AA.
- 8 pertanyaan discovery Q1–Q8 (Q1–Q5 wajib dijawab sebelum G0 lulus).
- Definisi terukur ultralight/supersmart/effortless.
- Format ID requirement (FR-xxx / NFR-xxx, tidak dipakai ulang).
- Draf scope v0.1 (in-scope/out-of-scope, menunggu jawaban discovery).

### 03 — System Architecture & Security
- Format & indeks ADR (ADR-001–ADR-006).
- Opsi teknologi sandbox untuk dievaluasi + kriteria pilih.
- Template permission matrix (peran × aksi).
- Retensi default (usulan) + catatan UU PDP.
- Aturan versioning kontrak API/event + kepemilikan interface REA/TEE.

### 04 — Development Environment & Foundation
- Layout repo konkret (usulan 15 direktori).
- Strategi branch default (trunk-based) + versioning SemVer + changelog.
- Aturan secret lebih spesifik (secret manager/keyring, rotasi, tanpa kredensial default).
- Error taxonomy (7 kategori).
- Mock provider sebagai satu sumber kebenaran kontrak.
- Gate kritis CI (default) + target DX (hello task ≤30 menit).

### 05 — IDNBot Core Development
- Aturan dependensi modul (tanpa sirkular; core tidak impor dashboard).
- Batas loop & anggaran (25 langkah/task, delegasi 2 level, retry 3× backoff).
- Ambang quality guardrail sementara (70/100) + aturan pembatalan optimasi.
- Pertahanan prompt injection (pemisahan instruksi/data).

### 06 — Dashboard & User Experience
- Bahasa UI: default Indonesia, menunggu Q3; string terpisah agar mudah multi-bahasa.
- Dependensi layar REA proposals ke Thread 07.
- Baseline aksesibilitas WCAG 2.1 AA + uji usability (min. 3 sesi sebelum G5).

### 07 — Intelligence & Evolution Engine
- Kepemilikan tunggal REA + pembagian TEE dengan 05.
- Rubrik evaluasi kandidat (1–5, 9 aspek; skor <3 di keamanan/privasi/lisensi = tolak).
- Format proposal REA (11 field).
- Aturan cache/invalidation + larangan inferensi sensitif.
- Pemicu rollback kuantitatif (success −10pp, error 2×, biaya +50%, temuan keamanan).

### 08 — Testing, Deployment & Release
- Rubrik kualitas 0–100 (5 dimensi × 20) + ambang lulus 70/100 + kalibrasi human review.
- Ambang acceptance v0.1 terikat target angka Thread 02.
- Template go/no-go + checklist artefak rilis.
- Level severity insiden Sev-1–Sev-4.
- Jadwal backup (usulan): harian, retensi 30 hari, uji restore tiap rilis minor.

## Yang masih menunggu keputusan pengguna
1. Jawaban discovery Q1–Q8 (Thread 02) — terutama Q2 (pribadi vs publik) dan Q4 (tiga use case v0.1).
2. Lisensi & distribusi (Thread 00) — sebelum G1.
3. Anggaran pengembangan & jadwal target per gerbang (Thread 00).
4. Validasi target angka sementara lewat baseline Thread 01.

## Statistik
- v1: 9 berkas, ±18,7 KB.
- v2: 9 berkas + CHANGELOG ini, ±52 KB.
