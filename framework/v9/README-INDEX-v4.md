# IDNBot Framework v4.0 — Index & Cara Menggunakan

## Isi paket (14 berkas)
- `00-PROJECT-CONTROL-CENTER.md` — tata kelola, gerbang, keputusan, risiko, glosarium, kebijakan framework.
- `01-RESEARCH-AND-TECHNICAL-AUDIT.md` — bukti, audit, baseline.
- `02-PRODUCT-REQUIREMENTS-AND-STRATEGY.md` — discovery, PRD, requirement, target angka hipotesis.
- `03-SYSTEM-ARCHITECTURE-AND-SECURITY.md` — arsitektur, kontrak, trust boundary, privasi.
- `04-DEVELOPMENT-ENVIRONMENT-AND-FOUNDATION.md` — repo, toolchain, CI, supply-chain.
- `05-IDNBOT-CORE-DEVELOPMENT.md` — runtime, tools, budget, Token Efficiency Engine.
- `06-DASHBOARD-AND-USER-EXPERIENCE.md` — dashboard, approval UX, transparansi.
- `07-INTELLIGENCE-AND-EVOLUTION-ENGINE.md` — REA, evaluasi, self-improvement.
- `08-TESTING-DEPLOYMENT-AND-RELEASE.md` — QA, acceptance, deployment, operasi.
- `TEMPLATES.md` — template + contoh terisi (requirement, ADR, proposal REA, change request, traceability, gate review, runbook, RPO/RTO, klasifikasi data, handover).
- `README-INDEX-v4.md` — dokumen ini.
- `CHANGELOG-v4.md` — ringkasan perubahan v4 dan konflik yang diselesaikan.
- `CHANGELOG-v3.md` — riwayat v3 (disimpan untuk jejak).
- `CHANGELOG-v2.md` — riwayat v2 (disimpan untuk jejak).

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
10. Gunakan `TEMPLATES.md` setiap kali membuat requirement, ADR, proposal REA, atau change request — jangan mulai dari halaman kosong.

## Aturan penting
- Versi framework (v4) berbeda dari versi produk (v0.1). Jangan mencampur keduanya.
- Nilai angka adalah hipotesis sampai baseline dan persetujuan (D-007, D-010).
- Skor rata-rata tidak dapat mengalahkan hard blocker keamanan, privasi, atau lisensi.
- REA tidak boleh mengubah produksi secara langsung.
- Token Efficiency Engine wajib sejak v0.1; penghematan tidak boleh mengorbankan kualitas.
- Sinyal rollback adalah pemicu investigasi, bukan perintah rollback otomatis (D-009).
- Tidak ada thread yang dianggap selesai tanpa deliverables, bukti, reviewer, dan kriteria selesai.
- Perubahan framework berikutnya mengikuti kebijakan pemeliharaan di Thread 00: integrasi ke batang tubuh, bukan lampiran berlapis.
- Dokumen ini adalah framework kerja, bukan bukti bahwa audit, implementasi, atau kepatuhan hukum sudah dilakukan.

## Riwayat versi framework
| Versi | Tanggal | Ringkasan |
|---|---|---|
| v1 | 22 Nov 2026 | 9 mandat thread awal. |
| v2 | 22 Nov 2026 | Target angka sementara, decision log, risk register, gate checklist, glosarium. |
| v3 | 22 Nov 2026 | Klarifikasi operasional per thread (ditambahkan sebagai lampiran per berkas). |
| v4 | 22 Nov 2026 | Konsolidasi v2+v3 ke satu batang tubuh; 8 konflik diselesaikan; template + contoh; kebijakan pemeliharaan framework. |
