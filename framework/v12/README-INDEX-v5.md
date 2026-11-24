# IDNBot Framework v5.0 — Index & Cara Menggunakan
Tanggal: 22 November 2026

## Status dokumen
v5.0 adalah penyempurnaan terintegrasi atas v4.0. Isi v2–v4 dipertahankan sebagai basis; perubahan v5 memperjelas kontrol keputusan gate, plafon biaya sebelum G1, fairness benchmark, security baseline minimum, environment support, approval race-safety, budget accounting, integrity sumber REA, dan release-blocking policy.

Dokumen ini adalah framework kerja. Ia bukan bukti bahwa implementasi, audit keamanan, kepatuhan hukum, atau target performa telah tercapai.

## Isi paket (17 berkas)
- `00-PROJECT-CONTROL-CENTER.md` — tata kelola, gerbang, keputusan, risiko, glosarium, pemeliharaan framework.
- `01-RESEARCH-AND-TECHNICAL-AUDIT.md` — riset, sumber, bukti, baseline, handover REA.
- `02-PRODUCT-REQUIREMENTS-AND-STRATEGY.md` — discovery, PRD, requirement, scope, target hipotesis.
- `03-SYSTEM-ARCHITECTURE-AND-SECURITY.md` — arsitektur, kontrak, trust boundary, security baseline, privasi.
- `04-DEVELOPMENT-ENVIRONMENT-AND-FOUNDATION.md` — repo, toolchain, CI, supply-chain, platform support.
- `05-IDNBOT-CORE-DEVELOPMENT.md` — runtime, task lifecycle, budget, approval, tools, Token Efficiency Engine.
- `06-DASHBOARD-AND-USER-EXPERIENCE.md` — dashboard, approval UX, transparansi, privasi dan aksesibilitas.
- `07-INTELLIGENCE-AND-EVOLUTION-ENGINE.md` — REA, evaluasi, source integrity, model lifecycle, self-improvement.
- `08-TESTING-DEPLOYMENT-AND-RELEASE.md` — QA, acceptance, release gate, deployment, operasi.
- `TEMPLATES.md` — 10 template kerja dengan contoh ilustratif.
- `IMPLEMENTATION-CHECKLIST-v5.md` — checklist eksekusi G0–G7 dan status board.
- `README-INDEX-v5.md` — dokumen ini.
- `CHANGELOG-v5.md` — perubahan v5 dan catatan validasi.
- `README-INDEX-v4.md`, `CHANGELOG-v4.md`, `CHANGELOG-v3.md`, `CHANGELOG-v2.md` — arsip riwayat.

## Urutan penggunaan
1. Baca Thread 00 dan checklist eksekusi.
2. Kerjakan Thread 01 untuk riset dan baseline berbukti.
3. Jawab discovery Thread 02; Q1–Q5 harus terjawab sebelum G0, Q6 harus memiliki plafon sementara sebelum G1.
4. Selesaikan PRD/scope dan G1 sebelum mengunci arsitektur Thread 03.
5. Selesaikan G2 sebelum fondasi engineering Thread 04.
6. Bangun Core dan TEE di Thread 05; dashboard P0 di Thread 06 mengikuti kontrak API.
7. Kembangkan REA di Thread 07 setelah handover Thread 01 dan fondasi yang dibutuhkan siap.
8. Verifikasi dan rilis melalui Thread 08.
9. Perbarui status board dan evidence pada setiap gate.

## Aturan penting
- Framework v5 berbeda dari versi produk (v0.1/v0.x/v1.0).
- Jangan menganggap pertanyaan discovery yang belum dijawab sebagai keputusan.
- Angka target tetap hipotesis sampai baseline dan persetujuan.
- Plafon biaya eksperimen wajib ada sebelum G1; sistem berhenti atau meminta approval saat limit tercapai.
- Security, privacy, license, provenance, dan approval adalah hard gates, bukan skor rata-rata.
- TEE wajib sejak v0.1; penghematan tidak boleh mengorbankan kualitas.
- REA boleh meneliti dan bereksperimen di sandbox, bukan mengubah produksi langsung.
- Tidak ada thread/gate selesai tanpa bukti yang dapat diperiksa.
- Checklist eksekusi adalah alat bantu; isi thread tetap sumber otoritatif untuk mandat dan kriteria.

## Riwayat versi framework
| Versi | Tanggal | Ringkasan |
|---|---|---|
| v1 | 22 Nov 2026 | Mandat awal 9 thread. |
| v2 | 22 Nov 2026 | Target angka sementara, decision log, risk register, gate checklist, glosarium. |
| v3 | 22 Nov 2026 | Klarifikasi operasional per thread. |
| v4 | 22 Nov 2026 | Konsolidasi v2+v3, penyelesaian konflik, template, kebijakan pemeliharaan. |
| v5 | 22 Nov 2026 | Kontrol gate, biaya, benchmark, security baseline, approval/budget safety, REA integrity, release blockers, execution checklist. |

## Prinsip pemeliharaan
Perubahan berikutnya harus memperbaiki batang tubuh terkait, memperbarui checklist/index/changelog, memeriksa referensi silang, dan menjalankan validasi konsistensi. Hindari membuat lampiran koreksi berlapis.
