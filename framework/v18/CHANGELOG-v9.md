# CHANGELOG-v9.md — Perubahan Framework v9.0
Tanggal: 23 November 2026. Dasar: v8.0 + keputusan pemilik 23 Nov 2026, 07.34 WIB (penutupan COND-001–COND-004).

## Ringkasan
v9 mencatat penutupan keempat kondisi gerbang oleh pemilik proyek dalam satu jawaban ("1. setuju / 2. setuju / 3. opensource / 4. ok terima semua"): discovery dikonfirmasi, PRD disetujui, lisensi diputuskan open source (D-015), dan interpretasi lisensi ditutup via risk acceptance tertulis. G0 dan G1 kini PASS penuh; produk di G1 tanpa syarat.

## Perubahan per thread
- **Thread 00:** register kondisi gerbang — COND-001–COND-004 CLOSED (bukti penutupan + tanggal); keputusan baru D-015 (open source, lisensi permissive; pilihan MIT vs Apache-2.0 menyusul sebelum rilis publik pertama); seksi Lisensi ditulis ulang sebagai keputusan; status proyek diperbarui ke G1 (PASS penuh); roadmap G0→G1 ditandai PASS penuh + roadmap G1→G2 diperbarui (kondisi sudah ditutup, deliverable G2 menjadi langkah berikutnya).
- **Thread 01:** D-015 mengonfirmasi asumsi "distribusi publik mungkin" — rekomendasi lisensi kandidat tidak berubah; sisa terbuka diperbarui (discovery + lisensi sudah diputuskan).
- **Thread 02:** status jawaban Q1–Q4, Q7–Q8 berubah provisional → answered (dikonfirmasi pemilik 23 Nov 2026); Q6 tetap provisional (D-014); PRD v0.1 disetujui.
- **Thread 03:** D-015 dicatat — evaluasi lisensi dependensi kini berlandaskan keputusan, bukan asumsi.
- **Thread 04–08, TEMPLATES:** hanya header versi (isi tidak berubah).
- **IMPLEMENTATION-CHECKLIST-v9.md:** PRD APPROVED (baseline G1); gate review dicatat PASS penuh; keputusan lisensi APPROVED (D-015); status board diperbarui (EX-001 APPROVED, EX-003 APPROVED, EX-004 IN REVIEW — tinjau formal di G2).
- **README-INDEX-v9.md:** indeks 30 berkas; urutan penggunaan diperbarui (discovery selesai, G0/G1 PASS penuh, langkah berikutnya deliverable G2).

## Keputusan & bukti baru yang dilipat
- **COND-001 CLOSED:** pemilik menyatakan "setuju" atas draf jawaban Q1–Q4, Q7–Q8 (23 Nov 2026, 07.34 WIB). Status jawaban di `DISCOVERY-DRAF-PROVISIONAL.md` berubah menjadi ANSWERED.
- **COND-002 CLOSED:** pemilik menyatakan "setuju" atas PRD (23 Nov 2026, 07.34 WIB). PRD naik dari 0.1-draf-02 ke 0.1 (baseline G1).
- **D-015 (COND-003 CLOSED):** open source, lisensi permissive. Pilihan MIT vs Apache-2.0 menyusul sebelum rilis publik pertama. Riset Thread 01 sudah menilai kandidat dengan asumsi distribusi publik, jadi tidak ada dampak mendesak ke dependensi.
- **COND-004 CLOSED:** pemilik menyatakan "ok terima semua" (23 Nov 2026, 07.34 WIB) — risk acceptance tertulis atas interpretasi lisensi (FSL/AGPL/SSPL). Review eksternal tetap dapat dilakukan sukarela di kemudian hari.

## Audit konsistensi v9
- Semua header versi thread (00–08) + TEMPLATES menyebut 9.0 dan menggambarkan perubahan v9 sendiri.
- D-015 disebut di Thread 00 (decision log, lisensi, status, roadmap), 01 (sisa terbuka), 02 (status Q2), 03 (header), checklist v9, README v9.
- COND-001–COND-004 berstatus CLOSED di Thread 00 (register), checklist v9, README v9, dan catatan gate review (`gate-reviews/G0-G1-2026-11-23.md`, seksi "Penutupan kondisi").
- Status jawaban discovery konsisten antara Thread 02 v9 dan `DISCOVERY-DRAF-PROVISIONAL.md`: Q1–Q5 answered, Q6 provisional (D-014), Q7–Q8 answered.
- PRD v0.1 (disetujui) konsisten dengan Thread 00 v9 (status proyek), Thread 02 v9 (header), dan checklist v9 (EX-003 APPROVED).
- Paket: 30 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas kecuali dirinya sendiri.

## Isu yang masih terbuka
- Pilihan lisensi spesifik (MIT vs Apache-2.0) — diputuskan sebelum rilis publik pertama.
- Baseline lanjutan: kualitas tier murah, biaya per task pada task suite (menunggu API key); pengukuran di VPS target + ARM/STB (menunggu order VPS).
- Usulan dua target biaya (Rp500 standar + anggaran kompleks) belum diputuskan (NFR-006).
- Deliverable G2 belum disusun: diagram C4/sequence/deployment, ERD, kontrak API/event, threat model, matriks permission.
- Harga model berubah cepat — tarif di laporan riset dan tarif Vikey berlaku per tanggal akses dan wajib diverifikasi ulang di baseline.
