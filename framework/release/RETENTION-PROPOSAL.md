# Usulan Kebijakan Retensi Final — IDNBot
Status: **DITUTUP — pemilik menyetujui usulan apa adanya** (24 Nov 2026
06:15 WIB, via opsi di chat). Diimplementasikan di repo (commit `77605ea`):
`CleanupExpired()` ditulis ulang — memori tidak pernah auto-hapus; pesan 30
hari; task terminal (+ anak) 90 hari; cost record 365 hari; audit + approval
90 hari. Menutup COND-G6-001(a); COND-G6-001(b) (API key Vikey) tetap terbuka.
Tanggal: 23 November 2026. Penulis: Muse.

## Angka yang berjalan saat ini (PROVISIONAL)
- Memori pengguna: 90 hari (auto-hapus).
- Pesan chat: 30 hari (auto-hapus).
- Angka ini mengikuti contoh ilustratif di deliverable G2, BUKAN kebijakan
  yang diputuskan.

## Masalah dengan angka provisional
Memori yang disimpan pengguna secara eksplisit ("ingat: ...") adalah data
yang ia minta untuk diingat. Menghapusnya otomatis setelah 90 hari tanpa
ia minta adalah perilaku yang mengejutkan dan merusak kepercayaan — ia
tidak akan tahu kenapa bot "lupa".

## Usulan

| Data | Retensi yang diusulkan | Alasan |
|---|---|---|
| Memori eksplisit (fakta/preferensi/instruksi) | **Sampai pengguna menghapus** (tanpa auto-hapus) | Pengguna yang meminta diingat; ia yang memutuskan kapan dilupakan. Sesuai FR-013 (lihat/koreksi/hapus). |
| Pesan chat sesi | 30 hari | Sesuai FR-004 ("riwayat 30 hari terakhir dapat dibuka kembali"). |
| Task + langkah + tool call | 90 hari | Cukup untuk audit dan debugging; riwayat lama tidak berguna. |
| Cost record | 365 hari | Catatan keuangan — berguna untuk evaluasi tahunan biaya API. |
| Audit entry | 90 hari | Sejalan dengan task. |
| Approval | 90 hari | Sejalan dengan task. |
| Backup database | 7 terbaru | Sudah diimplementasikan di G6. |
| Database sesi WhatsApp | Sampai logout | Bukan data retensi; sesi perangkat. |

## Yang perlu diputuskan pemilik
1. Terima usulan di atas apa adanya?
2. Atau ubah angka-angkanya (sebutkan yang diubah)?
3. Atau pendekatan lain (mis. memori juga auto-hapus, tetapi dengan
   pemberitahuan dulu)?

## Dampak implementasi
Setelah diputuskan: ubah `CleanupExpired()` di `internal/store` (satu
fungsi) + perbarui dokumen + test. Tidak ada perubahan skema.
