# CHANGELOG-v10.md — Perubahan Framework v10.0
Tanggal: 23 November 2026. Dasar: v9.0 + gate review G2 (23 Nov 2026, 15.36 WIB).

## Ringkasan
v10 mencatat gate review G2 yang lulus penuh: deliverable arsitektur & keamanan disetujui pemilik ("setuju, lanjutkan sampai tuntas", 23 Nov 2026, 15.36 WIB), keputusan D-G2-01–05 Berlaku, dan produk bergerak dari G1 ke G2 (architecture baseline). Tanpa kondisi.

## Perubahan per thread
- **Thread 00:** keputusan baru D-G2-01–D-G2-05 (satu proses Core Go + SQLite WAL; WhatsApp polling-first; API /api/v1 + event idnbot.*; matriks permission final; tanpa eksekusi kode arbitrer di v0.1); status proyek diperbarui ke G2 (PASS penuh); roadmap G1→G2 ditandai selesai + roadmap G2→G3 baru (repository, toolchain, CI, mock provider, developer guide).
- **Thread 01, 02, 04–08, TEMPLATES:** hanya header versi (isi tidak berubah).
- **Thread 03:** deliverable G2 dicatat disetujui (gate review G2 PASS); keputusan D-G2-01–05; koreksi F-01 (ERD 16 entitas, bukan 14).
- **IMPLEMENTATION-CHECKLIST-v10.md:** deliverable G2 + gate review G2 dicatat APPROVED/PASS; status board diperbarui (EX-004 APPROVED); O-09 ditutup sebagai tidak berlaku untuk v0.1.
- **README-INDEX-v10.md:** indeks 33 berkas; urutan penggunaan diperbarui (G0/G1/G2 PASS penuh; langkah berikutnya G3).

## Keputusan & bukti baru yang dilipat
- **D-G2-01–D-G2-05:** disetujui pemilik 23 Nov 2026, 15.36 WIB. Bukti: catatan gate review `gate-reviews/G2-2026-11-23.md`.
- **Gate review G2: PASS** (tanpa kondisi). Verifikasi yang dilakukan: seluruh 7 berkas G2 dibaca; traceability diverifikasi (25 FR + 10 NFR terpetakan); endpoint (24) dan event (10) dihitung dari tabel; 10 ancaman masing-masing punya ≥1 kontrol; 7 risiko residual masing-masing punya mitigasi + keputusan; angka "riwayat sesi 30 hari" ditelusuri ke PRD FR-004 (bukan karangan draf).
- **F-01 (koreksi):** ERD berisi 16 entitas, bukan 14 seperti tertulis di ringkasan penyampaian draf. Angka 14 keliru; 16 terverifikasi dengan menghitung blok entitas ERD.
- **F-02 (minor, kosmetik):** garis `Rel(gw, wa)` pada diagram C4 container menyatakan "tidak ada hubungan langsung" — kekhasan pemodelan, tidak menyesatkan; node Dashboard pada diagram deployment kosong. Tidak menghambat; perbaiki bila diagram direvisi.
- **O-09 ditutup** sebagai tidak berlaku untuk v0.1 — pertanyaan default sandbox Referensi D tidak relevan setelah keputusan BUILD Core Go (Referensi D hanya referensi perilaku).

## Audit konsistensi v10
- Semua header versi thread (00–08) + TEMPLATES menyebut 10.0 dan menggambarkan perubahan v10 sendiri.
- D-G2-01–D-G2-05 disebut di Thread 00 (decision log, status, roadmap), Thread 03 (header), checklist v10, README v10, dan catatan gate review G2.
- Status G2 konsisten: Thread 00 (status proyek + roadmap), Thread 03 (header), checklist v10 (EX-004 APPROVED), README v10.
- Angka G2 konsisten: ERD 16 entitas, 24 endpoint, 10 event, 6 sequence, 8 trust boundary, 10 ancaman, 7 risiko residual, 25 FR + 10 NFR.
- Paket: 33 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas kecuali dirinya sendiri.

## Isu yang masih terbuka
- Pilihan lisensi spesifik (MIT vs Apache-2.0) — diputuskan sebelum rilis publik pertama.
- Baseline lanjutan: kualitas tier murah, biaya per task pada task suite (menunggu API key); pengukuran di VPS target + ARM/STB (menunggu order VPS).
- Usulan dua target biaya (Rp500 standar + anggaran kompleks) belum diputuskan (NFR-006, O-04).
- Ambang sqlite-vec / throughput antrean (O-08) — benchmark di G3.
- Kebijakan retensi final — diputuskan sebelum G4.
- G3 belum dimulai: repository, toolchain terkunci, CI hijau, mock provider, developer guide.
- Harga model berubah cepat — tarif di laporan riset dan tarif Vikey berlaku per tanggal akses dan wajib diverifikasi ulang di baseline.
