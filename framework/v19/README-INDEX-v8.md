# IDNBot Framework v8.0 — Index & Cara Menggunakan
Tanggal: 23 November 2026

## Status dokumen
v8.0 melipat hasil eksekusi 23 November 2026 ke dalam framework: keputusan D-014 (Q6 Rp100.000/bln provisional, hybrid Vikey PAYG + direct), penguncian ADR-001 (D-013 Berlaku — Core Go tanpa framework berat, dari baseline terukur), penutupan R-11 (IPv4 VPSHosting.id terverifikasi), risiko baru R-13 (ketergantungan reseller Vikey), dan register kondisi gerbang COND-001–COND-004 dari gate review G0/G1 (keduanya PASS WITH CONDITIONS). Produk kini di G1 (product baseline, bersyarat).

Dokumen ini adalah framework kerja. Ia bukan bukti bahwa implementasi, audit keamanan, kepatuhan hukum, atau target performa telah tercapai.

## Isi paket (27 berkas)
- `00-PROJECT-CONTROL-CENTER.md` — tata kelola, gerbang, keputusan (D-014 baru; D-013 Berlaku), risiko (R-11 tertutup; R-13 baru), register kondisi gerbang (COND-001–COND-004), status proyek G1 bersyarat, glosarium, pemeliharaan framework.
- `01-RESEARCH-AND-TECHNICAL-AUDIT.md` — riset, sumber, bukti, baseline, handover REA; hasil riset Thread 01 + koreksi K-01–K-05 + audit ekosistem agen Go + baseline lanjutan (Go, Referensi D, R-11, tarif Vikey).
- `02-PRODUCT-REQUIREMENTS-AND-STRATEGY.md` — discovery, PRD, requirement, scope, target hipotesis; status jawaban Q1–Q8 (Q6 provisional, D-014).
- `03-SYSTEM-ARCHITECTURE-AND-SECURITY.md` — arsitektur, kontrak, trust boundary, security baseline, pemetaan ancaman → kontrol, privasi; ADR-001 DITERIMA, ADR-003 diamendemen (Vikey), platform deployment VPSHosting.id (R-11 tertutup).
- `04-DEVELOPMENT-ENVIRONMENT-AND-FOUNDATION.md` — repo, toolchain (Go, ADR-001 DITERIMA), CI, supply-chain, platform support (VPS Pro utama, STB best effort).
- `05-IDNBOT-CORE-DEVELOPMENT.md` — runtime, task lifecycle kanonis, budget, approval, tools, Token Efficiency Engine; Core Go tanpa framework berat (dikunci).
- `06-DASHBOARD-AND-USER-EXPERIENCE.md` — dashboard, approval UX, transparansi, privasi dan aksesibilitas.
- `07-INTELLIGENCE-AND-EVOLUTION-ENGINE.md` — REA, evaluasi, source integrity, model lifecycle, self-improvement; daftar pantau awal (ditambah Vikey).
- `08-TESTING-DEPLOYMENT-AND-RELEASE.md` — QA, acceptance, release gate, deployment (target VPS Pro, R-11 tertutup), operasi.
- `TEMPLATES.md` — 11 template kerja dengan contoh ilustratif (T11: baris VPS memakai harga nyata VPSHosting.id; catatan D-014 + opsi IPv4).
- `IMPLEMENTATION-CHECKLIST-v8.md` — checklist eksekusi G0–G7 dan status board.
- `README-INDEX-v8.md` — dokumen ini.
- `CHANGELOG-v8.md` — perubahan v8 dan catatan audit.
- `SHA256SUMS.txt` — checksum SHA-256 seluruh berkas paket kecuali dirinya sendiri; verifikasi dengan `sha256sum -c SHA256SUMS.txt`.
- `IMPLEMENTATION-CHECKLIST-v7.md`, `IMPLEMENTATION-CHECKLIST-v6.md`, `IMPLEMENTATION-CHECKLIST-v5.md`, `README-INDEX-v7.md`, `README-INDEX-v6.md`, `README-INDEX-v5.md`, `README-INDEX-v4.md`, `CHANGELOG-v7.md`, `CHANGELOG-v6.md`, `CHANGELOG-v5.md`, `CHANGELOG-v4.md`, `CHANGELOG-v3.md`, `CHANGELOG-v2.md` — arsip riwayat.

## Urutan penggunaan
1. Baca Thread 00 dan checklist eksekusi.
2. Thread 01 riset + audit selesai (22 Nov 2026) — baca ringkasan di Thread 01 v8 dan laporan lengkap di `research-thread01/`; baseline footprint Go + Referensi D terukur 23 Nov 2026; kualitas tier murah + biaya per task menyusul setelah Q4 terjawab dan API key tersedia.
3. Jawab discovery Thread 02; Q1–Q5 harus terjawab (`answered`/`provisional`) sebelum G0 (Q5 sudah terjawab via D-011), Q6 harus memiliki plafon sementara sebelum G1 — ditetapkan pemilik, bukan dikarang (D-012). Q6 kini provisional (D-014: Rp100.000/bln hybrid). G0/G1 lulus bersyarat — tutup COND-001–COND-004 sebelum G2.
4. Selesaikan PRD/scope dan G1 sebelum mengunci arsitektur Thread 03.
5. Selesaikan G2 sebelum fondasi engineering Thread 04.
6. Bangun Core dan TEE di Thread 05; dashboard P0 di Thread 06 mengikuti kontrak API.
7. Kembangkan REA di Thread 07 setelah handover Thread 01 dan fondasi yang dibutuhkan siap.
8. Verifikasi dan rilis melalui Thread 08.
9. Perbarui status board dan evidence pada setiap gate; catat gate review dengan template T6.

## Aturan penting
- Framework v8 berbeda dari versi produk (v0.1/v0.x/v1.0).
- Jangan menganggap pertanyaan discovery yang belum dijawab sebagai keputusan.
- Angka target tetap hipotesis sampai baseline dan persetujuan.
- Angka anggaran tidak boleh dikarang — bila pemilik belum menetapkan, status OPEN + worksheet (D-012).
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
| v7 | 22 Nov 2026 | Integrasi hasil riset Thread 01 + koreksi K-01–K-05; audit ekosistem agen Go; D-011 platform VPSHosting.id, D-012 larangan mengarang angka anggaran, D-013 ADR-001 diusulkan (Core Go tanpa framework berat). |
| v8 | 23 Nov 2026 | Lipat eksekusi 23 Nov: D-014 (Q6 Rp100.000/bln hybrid Vikey + direct), ADR-001 dikunci (D-013 Berlaku), R-11 ditutup, R-13 (reseller Vikey), COND-001–COND-004 dari gate review G0/G1 (PASS WITH CONDITIONS), baseline Go + Referensi D, tarif Vikey terverifikasi. Produk di G1 bersyarat. |

## Prinsip pemeliharaan
Kebijakan pemeliharaan framework yang otoritatif ada di Thread 00 ("Kebijakan pemeliharaan framework"). Ringkasnya: perubahan berikutnya memperbaiki batang tubuh terkait, memperbarui checklist/index/changelog, memeriksa referensi silang, menjalankan validasi konsistensi dengan temuan tercatat, dan membuat ulang `SHA256SUMS.txt`. Hindari lampiran koreksi berlapis.
