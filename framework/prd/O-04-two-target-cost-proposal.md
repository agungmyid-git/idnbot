# Usulan O-04: Dua Target Biaya per Task — DITUTUP

**Tanggal:** 23 November 2026
**Status:** DITUTUP — pemilik memilih **opsi A: Rp1.500/task** (23 Nov 2026
21:35 WIB, via opsi di chat). Diimplementasikan di repo (commit `d721584`):
`IDNBOT_COMPLEX_TASK_CAP` (default 1500) + logika tiga tingkat + approval
`budget:continue` + tes; FR-007 diperbarui di PRD.
**Konteks:** NFR-006 menetapkan plafon Rp500/task. Angka itu longgar untuk chat
kecil (Rp7–8) dan tugas agen sedang, tetapi terlalu ketat untuk tugas agen besar
(banyak konteks + banyak langkah). O-04 meminta target kedua khusus tugas kompleks.

## Angka dasar (tarif terverifikasi, bukan karangan)

- Vikey Terra (tier 4): input Rp5.400/1 jt token, output Rp36.000/1 jt token.
- Vikey Luna (tier 1): input Rp1.080/1 jt token.
- Direct Sol (fallback tier 3): $2/$10 per 1 jt token ≈ Rp36.600/Rp183.000
  (kurs Rp18.300/USD — kurs berubah; angka rupiah direct adalah perkiraan).

## Berapa biaya tugas agen nyata

| Tugas (contoh) | Token (in + out) | Biaya di Vikey Terra | Biaya di direct Sol |
|---|---|---|---|
| Sedang (riset singkat + balasan) | 20K + 5K | **Rp288** | Rp1.647 |
| Besar (baca banyak dokumen + laporan panjang) | 100K + 20K | **Rp1.260** | Rp7.320 |
| Sangat besar (analisis codebase + refactor) | 200K + 50K | **Rp2.880** | Rp14.640 |

Kesimpulan: plafon Rp500/task hanya muat sampai tugas sedang di Vikey. Tugas
besar/sangat besar — bahkan di tier termurah yang mampu — butuh plafon kedua.

## Opsi yang diusulkan (pilih satu)

| Opsi | Plafon tugas kompleks | Yang dicover | Batas bulanan |
|---|---|---|---|
| **A — Rp1.500/task** | Rp1.500 | Tugas besar di Terra (Rp1.260) | ±66 tugas kompleks/bln |
| **B — Rp3.000/task (REKOMENDASI)** | Rp3.000 | Tugas sangat besar di Terra (Rp2.880) + ruang kepala | ±33 tugas kompleks/bln |
| **C — Rp5.000/task** | Rp5.000 | Hampir semua tugas di tier Vikey | ±20 tugas kompleks/bln |

Rekomendasi B karena mencakup contoh tugas sangat besar dengan ruang kepala,
sementara plafon bulanan Rp100.000 tetap menjadi rem utama (33 tugas kompleks
penuh saja sudah menghabiskan plafon — dalam praktik, campuran tugas jauh
lebih murah).

## Aturan yang diusulkan (berlaku untuk opsi mana pun)

1. **Tugas standar** (estimasi ≤ Rp500): jalan seperti biasa, tanpa pemberitahuan
   khusus.
2. **Tugas kompleks** (estimasi Rp500–plafon kompleks): jalan, dengan catatan
   biaya di dashboard + estimasi ditampilkan sebelum eksekusi bila memungkinkan.
3. **Di atas plafon kompleks**: task berhenti dan meminta persetujuan pemilik
   (approval), sama seperti perilaku saat ini saat melewati plafon.
4. **Plafon bulanan Rp100.000 tidak berubah** dan tetap mengikat semua task.
   Alert 80% (Rp80.000) tetap berlaku.
5. **Fallback direct tetap mahal**: tugas besar di direct Sol (Rp7.320) melewati
   semua opsi plafon kompleks — bila Vikey tidak tersedia dan estimasi direct
   melewati plafon, task meminta persetujuan. Ini perilaku yang benar, bukan bug.
6. Estimasi biaya dihitung dari token aktual per langkah (bukan tebakan di muka);
   bila di tengah jalan biaya melewati plafon, task berhenti dan meminta
   persetujuan untuk lanjut.

## Yang terjadi setelah pemilik memilih

- Implementasi: satu konstanta baru (`IDNBOT_COMPLEX_TASK_CAP`, default sesuai
  opsi terpilih) + logika tiga tingkat di atas + tes. Perkiraan: satu commit kecil.
- FR-007 (plafon) diperbarui di PRD pada versi framework berikutnya.
- O-04 DITUTUP.
