# IDNBot Framework v19.0 — Index & Cara Menggunakan
Tanggal: 24 November 2026

## Status dokumen
v19.0 mencatat penutupan COND-G6-001(a): pemilik menyetujui kebijakan retensi
final (24 Nov 2026 06:15 WIB) — memori tanpa auto-hapus, pesan 30 hari,
task/audit/approval 90 hari, biaya 365 hari. Sudah diimplementasikan (commit
lokal `77605ea`, di-push ke GitHub `79b0853`) + dites. Uji E2E O-04 via API
live lulus dan desain M1 retrieval vektor (draf) ditulis. G7 tetap BELUM
LULUS — deployment nyata + periode observasi belum terjadi. Yang masih
terbuka (tenggat 30 Nov 2026): COND-G5-001 (WhatsApp live) dan COND-G6-001(b)
(API key Vikey). Langkah berikutnya: API key, pemesanan VPS, lalu gate
review G7 final setelah ≥7 hari observasi.

Dokumen ini adalah framework kerja. Ia bukan bukti bahwa implementasi, audit keamanan, kepatuhan hukum, atau target performa telah tercapai.

## Isi paket (60 berkas)
- `00-PROJECT-CONTROL-CENTER.md` — tata kelola, gerbang, keputusan (D-G2-01–05, D-G5-01, D-G6-01–03; repo PRIVAT), risiko (R-11 tertutup; R-13), register kondisi gerbang (COND-001–COND-004 + COND-G3-001 CLOSED; COND-G5-001 + COND-G6-001 OPEN), status proyek G7 persiapan (G7 belum lulus), glosarium, pemeliharaan framework.
- `01-RESEARCH-AND-TECHNICAL-AUDIT.md` — riset, sumber, bukti, baseline, handover REA; hasil riset Thread 01 + koreksi K-01–K-05 + audit ekosistem agen Go + baseline lanjutan (Go, Referensi D, R-11, tarif Vikey); D-015 mengonfirmasi asumsi distribusi publik.
- `02-PRODUCT-REQUIREMENTS-AND-STRATEGY.md` — discovery, PRD, requirement, scope, target hipotesis; status jawaban Q1–Q8 (semua terjawab; Q6 provisional, D-014); O-04 DITUTUP (opsi A Rp1.500/task), FR-007 diperbarui; retensi final diputuskan 24 Nov 2026.
- `03-SYSTEM-ARCHITECTURE-AND-SECURITY.md` — arsitektur, kontrak, trust boundary, security baseline, pemetaan ancaman → kontrol, privasi; ADR-001 DITERIMA, ADR-003 diamendemen (Vikey), platform deployment VPSHosting.id (R-11 tertutup), D-015, deliverable G2 disetujui (D-G2-01–05); rate limit API + izin sesi WA 0600 (DEF-004 + DEF-006 ditutup).
- `04-DEVELOPMENT-ENVIRONMENT-AND-FOUNDATION.md` — repo, toolchain (Go 1.27.4 dipin), CI, supply-chain, platform support (VPS Pro utama, STB best effort); engineering foundation selesai (G3).
- `05-IDNBOT-CORE-DEVELOPMENT.md` — runtime, task lifecycle kanonis, budget, approval, tools, Token Efficiency Engine; Core Go tanpa framework berat (dikunci); core alpha selesai (G4); dua target biaya O-04 + approval budget:continue; CleanupExpired retensi final.
- `06-DASHBOARD-AND-USER-EXPERIENCE.md` — dashboard, approval UX, transparansi, privasi dan aksesibilitas; dashboard P0 + memori + WhatsApp selesai (G5); autentikasi + backup selesai (G6); metrik + alert plafon 80% (persiapan G7).
- `07-INTELLIGENCE-AND-EVOLUTION-ENGINE.md` — REA, evaluasi, source integrity, model lifecycle, self-improvement; daftar pantau awal (ditambah Vikey); peta jalan v0.2 harness (draf) — REA v1 menjadi tonggak M3; spike sqlite-vec M1 terbukti; desain M1 ditulis.
- `08-TESTING-DEPLOYMENT-AND-RELEASE.md` — QA, acceptance, release gate, deployment (target VPS Pro, R-11 tertutup), operasi; panggilan live pertama (Ollama) + penilaian kesiapan G7; DEF-003 tertutup sebagian, DEF-008 baru; CI GitHub hijau (COND-G3-001 ditutup); uji E2E O-04 lulus.
- `TEMPLATES.md` — 11 template kerja dengan contoh ilustratif (T11: baris VPS memakai harga nyata VPSHosting.id; catatan D-014 + opsi IPv4).
- `IMPLEMENTATION-CHECKLIST-v19.md` — checklist eksekusi G0–G7 dan status board.
- `README-INDEX-v19.md` — dokumen ini.
- `CHANGELOG-v19.md` — perubahan v19 dan catatan audit.
- `SHA256SUMS.txt` — checksum SHA-256 seluruh berkas paket kecuali dirinya sendiri; verifikasi dengan `sha256sum -c SHA256SUMS.txt`.
- `IMPLEMENTATION-CHECKLIST-v13.md`, `IMPLEMENTATION-CHECKLIST-v12.md`, `IMPLEMENTATION-CHECKLIST-v11.md`, `IMPLEMENTATION-CHECKLIST-v10.md`, `IMPLEMENTATION-CHECKLIST-v9.md`, `IMPLEMENTATION-CHECKLIST-v8.md`, `IMPLEMENTATION-CHECKLIST-v7.md`, `IMPLEMENTATION-CHECKLIST-v6.md`, `IMPLEMENTATION-CHECKLIST-v5.md`, `README-INDEX-v13.md`, `README-INDEX-v12.md`, `README-INDEX-v11.md`, `README-INDEX-v10.md`, `README-INDEX-v9.md`, `README-INDEX-v8.md`, `README-INDEX-v7.md`, `README-INDEX-v6.md`, `README-INDEX-v5.md`, `README-INDEX-v4.md`, `CHANGELOG-v13.md`, `CHANGELOG-v12.md`, `CHANGELOG-v11.md`, `CHANGELOG-v10.md`, `CHANGELOG-v9.md`, `CHANGELOG-v8.md`, `CHANGELOG-v7.md`, `CHANGELOG-v6.md`, `CHANGELOG-v5.md`, `CHANGELOG-v4.md`, `CHANGELOG-v3.md`, `CHANGELOG-v2.md` — arsip riwayat.

## Urutan penggunaan
1. Baca Thread 00 dan checklist eksekusi.
2. Thread 01 riset + audit selesai (22 Nov 2026) — baca ringkasan di Thread 01 v19 dan laporan lengkap di `research-thread01/`; baseline footprint Go + Referensi D terukur 23 Nov 2026; kualitas tier murah + biaya per task menyusul setelah API key tersedia.
3. Discovery Thread 02 selesai — Q1–Q8 terjawab (Q6 provisional, D-014). G0/G1/G2/G4 PASS penuh; G3, G5, dan G6 PASS WITH CONDITIONS (COND-G3-001 + COND-G5-001 + COND-G6-001 OPEN). Langkah berikutnya: G7 (production release) + penutupan ketiga kondisi.
4. Selesaikan PRD/scope dan G1 sebelum mengunci arsitektur Thread 03.
5. Selesaikan G2 sebelum fondasi engineering Thread 04.
6. Bangun Core dan TEE di Thread 05; dashboard P0 di Thread 06 mengikuti kontrak API.
7. Kembangkan REA di Thread 07 setelah handover Thread 01 dan fondasi yang dibutuhkan siap.
8. Verifikasi dan rilis melalui Thread 08.
9. Perbarui status board dan evidence pada setiap gate; catat gate review dengan template T6.

## Aturan penting
- Framework v19 berbeda dari versi produk (v0.1/v0.x/v1.0).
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
| v9 | 23 Nov 2026 | Penutupan COND-001–COND-004 oleh pemilik (07.34 WIB) — G0/G1 kini PASS penuh; D-015 (open source, lisensi permissive); PRD v0.1 disetujui; discovery Q1–Q8 terjawab. Produk di G1 tanpa syarat. |
| v10 | 23 Nov 2026 | Gate review G2 PASS penuh — D-G2-01–05 disetujui pemilik dan Berlaku; deliverable G2 (C4, 6 sequence, ERD 16 entitas, 24 endpoint + 10 event, threat model, permission matrix, traceability) disetujui; koreksi F-01 (ERD 16 entitas, bukan 14); O-09 ditutup sebagai tidak berlaku untuk v0.1. Produk di G2. |
| v11 | 23 Nov 2026 | Gate review G3 PASS WITH CONDITIONS — kerangka repo selesai (Go 1.27.4, SQLite, mock provider, CI, developer guide; smoke test lulus); COND-G3-001 (push ke GitHub + Actions hijau, tenggat 30 Nov 2026). Produk di G3 bersyarat. |
| v12 | 23 Nov 2026 | Gate review G4 PASS penuh — core alpha selesai (agent loop, TEE, provider nyata, tools, scheduler, API G4, skema v2; 9 paket test lulus; smoke test end-to-end lulus); koreksi F-G4-01–03. Produk di G4. |
| v13 | 23 Nov 2026 | Gate review G5 PASS WITH CONDITIONS — feature complete (dashboard P0, memori + FTS5, kanal WhatsApp, handler async, audit, ekspor; 11 paket test lulus); D-G5-01 (FR Should ditunda ke v0.2); COND-G5-001 (verifikasi live WhatsApp, tenggat 30 Nov 2026). Produk di G5 bersyarat. |
| v19 | 23 Nov 2026 | Gate review G6 PASS WITH CONDITIONS — release candidate v0.1-rc1 (autentikasi Bearer, backup/restore, benchmark injeksi + memori, artefak deployment VPS, penilaian keamanan, defect register; 12 paket test lulus; govulncheck bersih); D-G6-01–03; COND-G6-001 (keputusan retensi + API key + publik/privat + lisensi, tenggat 30 Nov 2026). Produk di G6 bersyarat. |

## Prinsip pemeliharaan
Kebijakan pemeliharaan framework yang otoritatif ada di Thread 00 ("Kebijakan pemeliharaan framework"). Ringkasnya: perubahan berikutnya memperbaiki batang tubuh terkait, memperbarui checklist/index/changelog, memeriksa referensi silang, menjalankan validasi konsistensi dengan temuan tercatat, dan membuat ulang `SHA256SUMS.txt`. Hindari lampiran koreksi berlapis.
