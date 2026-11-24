# IDNBot Framework v3.0 — Index & Cara Menggunakan

## Isi paket
Paket ini menyempurnakan framework v2 yang diberikan pengguna. Seluruh isi v2 dipertahankan, lalu ditambahkan klarifikasi v3 pada setiap thread. Dokumen:
- `00-PROJECT-CONTROL-CENTER.md` — tata kelola, gate, keputusan, risiko.
- `01-RESEARCH-AND-TECHNICAL-AUDIT.md` — bukti, audit, baseline.
- `02-PRODUCT-REQUIREMENTS-AND-STRATEGY.md` — discovery, PRD, requirement.
- `03-SYSTEM-ARCHITECTURE-AND-SECURITY.md` — arsitektur, kontrak, threat model.
- `04-DEVELOPMENT-ENVIRONMENT-AND-FOUNDATION.md` — repo, toolchain, CI.
- `05-IDNBOT-CORE-DEVELOPMENT.md` — runtime, tools, budget, TEE.
- `06-DASHBOARD-AND-USER-EXPERIENCE.md` — dashboard, approval UX, transparansi.
- `07-INTELLIGENCE-AND-EVOLUTION-ENGINE.md` — REA, evaluasi, self-improvement.
- `08-TESTING-DEPLOYMENT-AND-RELEASE.md` — QA, acceptance, deployment, operasi.
- `CHANGELOG-v3.md` — ringkasan perubahan dan isu yang masih perlu keputusan.

## Urutan penggunaan
1. Baca Thread 00 untuk aturan tata kelola dan gerbang.
2. Kerjakan Thread 01 untuk riset dan baseline.
3. Jawab discovery Thread 02; jangan menganggap jawaban yang belum diberikan sebagai keputusan.
4. Selesaikan Thread 02 sebelum mengunci arsitektur Thread 03.
5. Thread 04 menyiapkan fondasi berdasarkan ADR yang disetujui.
6. Thread 05 membangun Core dan Token Efficiency Engine.
7. Thread 06 membangun UX sesuai PRD dan API.
8. Thread 07 mengembangkan REA dan intelligence secara terkontrol.
9. Thread 08 memverifikasi dan merilis sistem.

## Aturan penting
- Nilai angka v2 adalah hipotesis/provisional sampai baseline dan persetujuan.
- Skor rata-rata tidak dapat mengalahkan hard blocker keamanan, privasi, atau lisensi.
- REA tidak boleh mengubah produksi secara langsung.
- Token Efficiency Engine wajib sejak v0.1; penghematan tidak boleh mengorbankan kualitas.
- Tidak ada thread yang dianggap selesai tanpa deliverables, bukti, reviewer, dan kriteria selesai.
- Dokumen ini adalah framework kerja, bukan bukti bahwa audit, implementasi, atau kepatuhan hukum sudah dilakukan.
