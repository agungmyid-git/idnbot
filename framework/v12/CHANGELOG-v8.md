# CHANGELOG-v8.md — Perubahan Framework v8.0
Tanggal: 23 November 2026. Dasar: v7.0 + eksekusi 23 Nov 2026 (baseline lanjutan, PRD, ADR, gate review G0/G1, keputusan pemilik D-014).

## Ringkasan
v8 melipat seluruh hasil eksekusi 23 November 2026 ke dalam framework: keputusan Q6 (D-014), penguncian ADR-001 dari baseline terukur, penutupan R-11, risiko reseller baru (R-13), dan register kondisi gerbang COND-001–COND-004 dari gate review G0/G1 (keduanya PASS WITH CONDITIONS). Produk bergerak dari G0 ke G1 (bersyarat).

## Perubahan per thread
- **Thread 00:** keputusan baru D-014 (Q6 Rp100.000/bln provisional, hybrid Vikey PAYG + direct); D-013 berubah Diusulkan → Berlaku (ADR-001 dikunci dari baseline); R-11 Tertutup (IPv4 terverifikasi); risiko baru R-13 (ketergantungan reseller Vikey); register kondisi gerbang diisi COND-001–COND-004 (tenggat 30 Nov / 7 Des 2026); seksi Lisensi ditandai COND-003; seksi Anggaran diisi (Q6 + biaya infrastruktur); status proyek diperbarui ke G1 bersyarat; roadmap G0→G1 ditandai selesai + roadmap G1→G2 baru.
- **Thread 01:** rekomendasi Referensi D diperbarui (INTEGRATE → BUILD: fork utuh ditolak setelah pengukuran 4,2 dtk / 159–172 MB); pengukuran Go dicatat (8 ms / 5,7 MB); sisa terbuka diperbarui (kualitas tier murah, biaya/task, VPS target + ARM/STB); seksi baru "Baseline lanjutan (v8)" — Go 1.27.4, Referensi D 0.4.2, penutupan R-11, tarif Vikey terverifikasi.
- **Thread 02:** Q6 berstatus provisional (D-014); header mencatat PRD v0.1-draf-02 + gate G0/G1 lulus bersyarat.
- **Thread 03:** ADR-001 DITERIMA (dikunci dari baseline); ADR-003 diamendemen (Vikey PAYG provider utama tier menengah, D-014); R-11 ditutup di seksi platform deployment.
- **Thread 04:** toolchain Go dicatat DITERIMA (D-013 Berlaku); isi lain tidak berubah.
- **Thread 05:** seksi bahasa/runtime Core berstatus DITERIMA (dikunci dari baseline); isi lain tidak berubah.
- **Thread 06:** hanya header versi (isi tidak berubah).
- **Thread 07:** daftar pantau REA ditambah (tarif/ketentuan Vikey.ai — R-13).
- **Thread 08:** R-11 ditutup di verifikasi pra-deploy; baseline Go + Referensi D dicatat sebagai bukti NFR-001/NFR-003.
- **TEMPLATES.md:** catatan T11 ditambah (opsi add-on IPv4 +Rp20.000/bln, tidak dipakai di awal; Q6 diputuskan D-014 — baris Model/provider worksheet nyata diisi Rp100.000).
- **IMPLEMENTATION-CHECKLIST-v8.md:** Q6 APPROVED provisional (D-014); R-11 tertutup; PRD + ADR ditandai selesai (IN REVIEW — approval pemilik COND-002); gate review G0/G1 dicatat; status board diperbarui (EX-003/EX-004 IN REVIEW; EX-010 verifikasi selesai, order tertunda; EX-011 IN PROGRESS).
- **README-INDEX-v8.md:** indeks 27 berkas; urutan penggunaan diperbarui (G0/G1 lulus bersyarat; tutup COND-001–COND-004 sebelum G2).

## Keputusan & bukti baru yang dilipat
- **D-014 (Q6):** Rp100.000/bln provisional, hybrid Vikey PAYG + direct. Diputuskan pemilik 23 Nov 2026, 01.05 WIB. Tarif Vikey terverifikasi dari vikey.ai (Terra Rp5.400 masuk/Rp36.000 keluar per 1 jt token; Luna Rp1.080 masuk; Sonnet 5.5 Rp18.000 masuk; Sol Rp10.800 masuk; Astra Rp72.000 masuk). Token Plan tidak dipilih sebagai jalur utama (satu model id, kuota fair-use tidak dipublikasikan).
- **ADR-001 dikunci:** Go 1.27.4 terukur 8 ms startup / 5,7 MB RSS idle; Referensi D 0.4.2 gateway 4.238 ms (melewati target ≤3 dtk) / 159–172 MB. Keputusan fork vs build: BUILD Core tipis Go.
- **R-11 tertutup:** FAQ vpshosting.id/vps — port forwarding (SSH + 40 port bebas); IPv4 dedicated add-on +Rp20.000/bln; mulai tanpa add-on (ADR-005).
- **Gate review G0/G1 (23 Nov 2026):** keduanya PASS WITH CONDITIONS; COND-001–COND-004 OPEN (tenggat 30 Nov / 7 Des 2026). Catatan: `gate-reviews/G0-G1-2026-11-23.md`.

## Audit konsistensi v8
- Semua header versi thread (00–08) + TEMPLATES menyebut 8.0 dan menggambarkan perubahan v8 sendiri.
- D-014 disebut di Thread 00 (decision log, anggaran), 01 (baseline lanjutan), 02 (status Q6), 03 (ADR-003), 07 (daftar pantau — via R-13), TEMPLATES (catatan T11), checklist v8, README v8.
- R-11 berstatus Tertutup di Thread 00 (risk register), 01 (baseline lanjutan), 03 (platform deployment), 08 (verifikasi pra-deploy), checklist v8.
- ADR-001 berstatus DITERIMA di Thread 00 (D-013 Berlaku), 01 (kesimpulan audit + baseline lanjutan), 03 (indeks ADR), 04 (toolchain), 05 (seksi runtime), checklist v8.
- Angka Vikey konsisten di semua dokumen: Terra Rp5.400/Rp36.000, Luna Rp1.080, Sonnet Rp18.000, Sol Rp10.800, Astra Rp72.000 (per 1 jt token; masuk/keluar sesuai konteks). Sumber: vikey.ai, diakses 23 Nov 2026.
- Angka baseline konsisten: Go 8 ms / 5,7 MB; Referensi D 4.238 ms / 159–172 MB. Sumber: `research-thread01/notes/baseline-go-r11-2026-11-23.md`, `notes/baseline-refd-2026-11-23.md`.
- Paket: 27 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas kecuali dirinya sendiri.

## Isu yang masih terbuka
- COND-001–COND-004 (konfirmasi discovery, approval PRD, keputusan lisensi, review lisensi) — tenggat 30 Nov / 7 Des 2026; kondisi yang lewat tenggat mengubah gate terkait menjadi FAIL.
- Baseline lanjutan: kualitas tier murah, biaya per task pada task suite (menunggu konfirmasi Q4 + API key); pengukuran di VPS target + ARM/STB (menunggu order VPS).
- Usulan dua target biaya (Rp500 standar + anggaran kompleks) belum diputuskan (NFR-006).
- Sinyal pemeliharaan Referensi F bertentangan antar-sumber — tidak memengaruhi keputusan (Referensi F ditolak atas dasar bobot dependensi).
- Harga model berubah cepat — tarif di laporan riset dan tarif Vikey berlaku per tanggal akses dan wajib diverifikasi ulang di baseline.
