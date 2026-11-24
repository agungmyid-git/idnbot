# IDNBot Framework v6.0 — Index & Cara Menggunakan
Tanggal: 22 November 2026

## Status dokumen
v6.0 adalah audit dan perbaikan konsistensi atas v5.0. Seluruh isi v5 dipertahankan sebagai basis; perubahan v6 memperbaiki header versi yang keliru mengulang uraian v4, hierarki heading, kosakata status, template gate review, dan kelengkapan indeks, serta menambahkan pemetaan ancaman → kontrol, register kondisi gerbang, state machine kanonis, dan worksheet anggaran biaya.

Dokumen ini adalah framework kerja. Ia bukan bukti bahwa implementasi, audit keamanan, kepatuhan hukum, atau target performa telah tercapai.

## Isi paket (21 berkas)
- `00-PROJECT-CONTROL-CENTER.md` — tata kelola, gerbang, keputusan, risiko, glosarium, pemeliharaan framework.
- `01-RESEARCH-AND-TECHNICAL-AUDIT.md` — riset, sumber, bukti, baseline, handover REA.
- `02-PRODUCT-REQUIREMENTS-AND-STRATEGY.md` — discovery, PRD, requirement, scope, target hipotesis.
- `03-SYSTEM-ARCHITECTURE-AND-SECURITY.md` — arsitektur, kontrak, trust boundary, security baseline, pemetaan ancaman → kontrol, privasi.
- `04-DEVELOPMENT-ENVIRONMENT-AND-FOUNDATION.md` — repo, toolchain, CI, supply-chain, platform support.
- `05-IDNBOT-CORE-DEVELOPMENT.md` — runtime, task lifecycle kanonis, budget, approval, tools, Token Efficiency Engine.
- `06-DASHBOARD-AND-USER-EXPERIENCE.md` — dashboard, approval UX, transparansi, privasi dan aksesibilitas.
- `07-INTELLIGENCE-AND-EVOLUTION-ENGINE.md` — REA, evaluasi, source integrity, model lifecycle, self-improvement.
- `08-TESTING-DEPLOYMENT-AND-RELEASE.md` — QA, acceptance, release gate, deployment, operasi.
- `TEMPLATES.md` — 11 template kerja dengan contoh ilustratif.
- `IMPLEMENTATION-CHECKLIST-v6.md` — checklist eksekusi G0–G7 dan status board.
- `README-INDEX-v6.md` — dokumen ini.
- `CHANGELOG-v6.md` — perubahan v6 dan catatan audit.
- `SHA256SUMS.txt` — checksum SHA-256 seluruh berkas paket kecuali dirinya sendiri; verifikasi dengan `sha256sum -c SHA256SUMS.txt`.
- `IMPLEMENTATION-CHECKLIST-v5.md`, `README-INDEX-v5.md`, `README-INDEX-v4.md`, `CHANGELOG-v5.md`, `CHANGELOG-v4.md`, `CHANGELOG-v3.md`, `CHANGELOG-v2.md` — arsip riwayat.

## Urutan penggunaan
1. Baca Thread 00 dan checklist eksekusi.
2. Kerjakan Thread 01 untuk riset dan baseline berbukti.
3. Jawab discovery Thread 02; Q1–Q5 harus terjawab (`answered`/`provisional`) sebelum G0, Q6 harus memiliki plafon sementara sebelum G1.
4. Selesaikan PRD/scope dan G1 sebelum mengunci arsitektur Thread 03.
5. Selesaikan G2 sebelum fondasi engineering Thread 04.
6. Bangun Core dan TEE di Thread 05; dashboard P0 di Thread 06 mengikuti kontrak API.
7. Kembangkan REA di Thread 07 setelah handover Thread 01 dan fondasi yang dibutuhkan siap.
8. Verifikasi dan rilis melalui Thread 08.
9. Perbarui status board dan evidence pada setiap gate; catat gate review dengan template T6.

## Aturan penting
- Framework v6 berbeda dari versi produk (v0.1/v0.x/v1.0).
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
| v5 | 22 Nov 2026 | Kontrol gate, biaya, benchmark, security baseline, approval/budget safety, REA integrity, release blockers, execution checklist, SHA256SUMS. |
| v6 | 22 Nov 2026 | Audit v5: perbaikan header versi, hierarki heading, kosakata status, template gate, pemetaan ancaman → kontrol, register kondisi gerbang, state machine kanonis, worksheet biaya. |

## Prinsip pemeliharaan
Kebijakan pemeliharaan framework yang otoritatif ada di Thread 00 ("Kebijakan pemeliharaan framework"). Ringkasnya: perubahan berikutnya memperbaiki batang tubuh terkait, memperbarui checklist/index/changelog, memeriksa referensi silang, menjalankan validasi konsistensi dengan temuan tercatat, dan membuat ulang `SHA256SUMS.txt`. Hindari lampiran koreksi berlapis.
