# TEMPLATES.md — Template & Contoh Kerja IDNBot
Versi 8.0 — 23 November 2026. Perubahan v8: catatan T11 ditambah (opsi add-on IPv4 dedicated +Rp20.000/bln, tidak dipakai di awal per ADR-005; tarif Vikey.ai sebagai acuan baris Model/provider — D-014). Dokumen pendukung framework (bukan thread). Pemilik: Thread 00.
Semua contoh di bawah ini berlabel **CONTOH** — isinya ilustratif untuk menunjukkan cara mengisi template, bukan keputusan produk. Jangan menyalin angka/nama contoh ke dokumen resmi tanpa verifikasi.

## T1 — Requirement (contoh terisi)
Format wajib Thread 02: ID permanen; statement tunggal; rationale; priority; source; acceptance criteria terukur; test method; owner; dependencies; status; release target.

| Field | Isi (CONTOH) |
|---|---|
| ID | FR-001 |
| Statement | Pengguna dapat menghentikan task yang sedang berjalan dan melihat status akhirnya. |
| Rationale | Pengguna harus selalu memegang kendali; task tanpa tombol berhenti melanggar prinsip approval/audit. |
| Priority | Must-have (MoSCoW) |
| Source | Persona primer (Q1); journey "menghentikan task" (Thread 06) |
| Acceptance criteria | (1) Tombol berhenti tersedia untuk setiap task berstatus `running`/`waiting_approval`; (2) task berhenti ≤ 5 detik setelah perintah; (3) status akhir `cancelled` tercatat di riwayat beserta timestamp dan actor. |
| Test method | Integration test: jalankan task panjang, kirim perintah berhenti, verifikasi status + waktu henti + entri audit. |
| Owner | (diisi saat Thread 05 dimulai) |
| Dependencies | Task state machine (Thread 05); UI task status (Thread 06) |
| Status | PROPOSED |
| Release target | v0.1 |

## T2 — ADR (contoh terisi)
Format Thread 03: `ADR-NNN | tanggal | judul | konteks | keputusan | konsekuensi | status`.

| Field | Isi (CONTOH) |
|---|---|
| ID | ADR-000 |
| Tanggal | 2026-11-22 |
| Judul | Format dokumen framework memakai Markdown |
| Konteks | Dokumen framework perlu dibaca manusia dan mesin, mudah di-diff di version control, dan tanpa tool khusus. |
| Keputusan | Seluruh dokumen framework ditulis dalam Markdown (.md), satu thread per berkas. |
| Konsekuensi | Positif: mudah di-review, di-diff, dan di-render di mana saja. Negatif: diagram harus ditulis sebagai teks (tabel/Mermaid) atau berkas terpisah. |
| Status | Diterima |

## T3 — Proposal REA (contoh terisi)
Format Thread 07 (field lengkap). Kandidat di bawah ini fiktif dan hanya menunjukkan cara mengisi.

| Field | Isi (CONTOH) |
|---|---|
| ID | REA-001 |
| Tanggal | 2026-11-22 |
| Kandidat + versi | `contoh-cache-lib` v1.2.0 (fiktif) |
| Masalah | Cache respons model saat ini tidak memiliki TTL per kategori; risiko jawaban basi. |
| Bukti evaluasi | Rubrik: kapabilitas 4, kematangan 4, keamanan 4, privasi 4, lisensi 5 (MIT), biaya 4, latensi 4, resource 4, effort integrasi 3. Hard gates: lulus semua. Benchmark: hit rate +18pp pada task suite baseline (n=50, median). |
| Risiko & mitigasi | Risiko: dependensi baru. Mitigasi: pin versi, lockfile, evaluasi ulang tiap rilis minor. |
| Rencana eksperimen | Branch `exp/rea-001`; sandbox; regression + security + performance tests; canary 10% selama 7 hari. |
| Kriteria sukses/gagal | Sukses: hit rate naik ≥ 10pp tanpa penurunan skor kualitas. Gagal: skor kualitas turun > 3 poin atau error naik. |
| Dampak | Biaya: nol (library lokal). Resource: +12 MB RAM (diukur). Dependensi: +1. |
| Rekomendasi | Adopsi setelah eksperimen lulus. |
| Status | Diajukan |
| Owner | (pemilik Thread 07) |
| Requirement/roadmap | Mendukung NFR biaya/token (Thread 02). |
| Dependency changes | +1 dependency langsung (MIT). |
| Data access required | Tidak ada akses data baru. |
| Rollback plan | Hapus dependency, kembali ke cache lama; rollback teruji di staging. |
| Monitoring window | 14 hari setelah deploy. |
| Approval authority | Pemilik proyek (Agung). |
| Link eksperimen | (tautan ke artefak eksperimen saat tersedia) |

## T4 — Change request (template + contoh mini)
Field wajib Thread 00: alasan, alternatif, dampak biaya/resource/security, thread terdampak, keputusan, tanggal berlaku.

**Template kosong:**
```
CR-ID: CR-___
Tanggal: ___
Perubahan yang diminta: ___
Alasan: ___
Alternatif yang dipertimbangkan: ___
Dampak (biaya / resource / security / jadwal): ___
Thread terdampak: ___
Keputusan: ___ (oleh ___ pada ___)
Tanggal berlaku: ___
```

**Contoh mini (CONTOH):** CR-001 — mempersempit ruang lingkup target RAM 256 MB dari "seluruh stack" menjadi "proses Core saja", karena baseline Thread 01 menunjukkan stack penuh tidak dapat memenuhi angka itu. Alternatif: menaikkan target menjadi 512 MB (ditolak — mengubah definisi ultralight tanpa data). Dampak: tidak ada dampak biaya; Thread 02 dan 08 diperbarui. Keputusan: disetujui pemilik proyek, berlaku sejak dicatat.

## T5 — Matriks traceability (template + contoh baris)
Satu baris per requirement. Requirement tanpa test atau alasan pengecualian tidak boleh dianggap terpenuhi.

| Requirement ID | Desain/ADR | Modul/PR | Test case | Hasil/bukti | Status release |
|---|---|---|---|---|---|
| FR-001 (CONTOH) | State machine (Thread 05) | `core/task` / PR #__ | TC-001 stop task | (tautan laporan test) | PROPOSED |

## T6 — Catatan gate review (template)
```
Gerbang: G_ — Tanggal review: ___
Verifikator: ___ (pemilik thread) + ___ (Thread 00)
Artefak bukti: (daftar + lokasi)
Hasil per kriteria: (pass/fail + bukti singkat per baris)
Defect/risiko terbuka: ___
Keputusan: PASS / PASS WITH CONDITIONS / FAIL
Kondisi (bila PASS WITH CONDITIONS): (daftar kondisi + pemilik + tenggat — salin ke register kondisi gerbang Thread 00)
Syarat pengajuan ulang (bila FAIL): ___
```

## T7 — Incident runbook (template)
Setiap runbook memuat: deteksi, containment, komunikasi, pemulihan, bukti, postmortem, tindak lanjut.
```
Insiden: ___ | Severity: Sev-_
Deteksi: (sinyal/monitor apa yang menandainya)
Containment: (langkah segera menghentikan dampak)
Komunikasi: (siapa diberitahu, lewat apa, kapan)
Pemulihan: (langkah kembali normal + verifikasi)
Bukti: (log/manifest yang disimpan)
Postmortem: (tanggal target, penyebab, tindak lanjut + pemilik)
```

## T8 — Worksheet RPO/RTO (template + nilai contoh)
Nilai di bawah ini CONTOH untuk menunjukkan cara mengisi — bukan keputusan. RPO/RTO final ditetapkan dari kebutuhan produk (Thread 08).

| Data / layanan | RPO (contoh) | RTO (contoh) | Alasan (contoh) | Jadwal backup turunan (contoh) |
|---|---|---|---|---|
| Konfigurasi & kredensial referensi | 24 jam | 4 jam | Konfigurasi berubah jarang; dapat dibangun ulang dari repo + secret manager | Harian |
| Memori & riwayat task | 1 jam | 8 jam | Kehilangan 1 jam riwayat dapat diterima; pemulihan tidak mendesak | Per jam (incremental) |
| Audit/security log | 0 (tidak boleh hilang) | 24 jam | Bukti audit tidak boleh berlubang | Real-time replikasi / append-only |

## T9 — Tabel klasifikasi data (template + baris contoh)
Kolom wajib Thread 03: kategori, lokasi, enkripsi, akses, logging/redaction, retensi, ekspor, penghapusan, backup. Angka retensi di bawah ini CONTOH (angka generik v2 yang kini berstatus contoh, bukan kebijakan).

| Jenis data | Kategori (contoh) | Retensi (contoh) | Penghapusan (contoh) | Catatan |
|---|---|---|---|---|
| Audit/security log | Confidential | 90 hari | Hapus otomatis + bukti hapus | Jangan dipersingkat tanpa risk acceptance |
| Operational log | Internal | 30 hari | Hapus otomatis | Redaction secret/nama lengkap |
| Task history | Personal data | 90 hari | Hapus atas permintaan pengguna | Termasuk dalam backup — selaraskan penghapusan backup |
| Memory pengguna | Personal data | Hingga dihapus pemiliknya | Hapus penuh + verifikasi | Termasuk turunan/embedding bila ada |
| Credentials | Secret | Hingga dirotasi/dicabut | Cabut + hapus dari semua store | Tidak pernah di log atau backup tanpa enkripsi |
| Backup | Sesuai isi terpeka | 30 hari | Hapus sesuai jadwal + bukti | Penghapusan data pengguna harus menjalar ke backup |

## T10 — Handover (format ringkas)
Lihat format lengkap 6 butir di Thread 00. Inti: konteks + keputusan + pekerjaan selesai/bukti + pekerjaan berjalan + risiko/asumsi terbuka + file terkait.

## T11 — Worksheet anggaran biaya (template + nilai contoh)
Sesuai Thread 02: pisahkan biaya variabel task dari biaya tetap infrastruktur. Nilai di bawah ini CONTOH untuk menunjukkan cara mengisi — bukan keputusan.

| Pos | Jenis | Plafon/bulan (contoh) | Alert pada (contoh) | Perilaku saat limit (contoh) | Otoritas menaikkan |
|---|---|---|---|---|---|
| Model/provider (eksperimen) | Variabel | Rp500.000 | 80% | Hentikan eksperimen, minta approval | Pemilik proyek |
| Model/provider (produksi) | Variabel | Rp1.000.000 | 80% | Fallback ke model murah, lalu hentikan | Pemilik proyek |
| VPS (VPSHosting.id VPS Pro — harga nyata, terverifikasi 22 Nov 2026) | Tetap | Rp32.000 | — | — | Pemilik proyek |
| Domain + storage + monitoring | Tetap | Rp100.000 | — | — | Pemilik proyek |
| Total | — | Rp1.632.000 | — | — | — |

Catat mata uang, periode, pajak/biaya tambahan, dan tanggal penetapan. Plafon Q6 (Thread 02) adalah baris "Model/provider" di atas; angka final ditetapkan sebelum G1.

Catatan v7: baris VPS memakai harga nyata (D-011); baris Model/provider dan Domain + storage + monitoring tetap CONTOH ilustratif — plafon Q6 ditetapkan pemilik (D-012), bukan disalin dari contoh ini.

Catatan v8: plafon Q6 kini DIPUTUSKAN (D-014): Rp100.000/bln provisional, hybrid Vikey PAYG + direct — baris Model/provider pada worksheet nyata diisi Rp100.000, bukan angka contoh di atas. Opsi add-on IPv4 dedicated VPSHosting.id +Rp20.000/bln tidak dipakai di awal (ADR-005); bila suatu saat dibutuhkan, tambahkan sebagai baris tetap dan sesuaikan total.
