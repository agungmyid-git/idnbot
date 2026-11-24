# CHANGELOG — IDNBot Framework v6.0
Tanggal: 22 November 2026
Basis: `IDNBot_Framework_v5_Complete_Threads_00-08.zip` (18 berkas, 117.889 byte; diterima 22 Nov 2026 23.08 WIB).
Disusun oleh: Muse, atas permintaan Agung ("sempurnakan lagi").

## Audit v5 sebelum penyempurnaan (temuan tercatat dengan bukti)
- **Integritas paket:** `sha256sum -c SHA256SUMS.txt` pada paket v5 — seluruh 17 entri cocok, 0 gagal. `SHA256SUMS.txt` mencakup semua berkas kecuali dirinya sendiri.
- **Diff v4→v5:** 9 thread berubah (5–34 baris per berkas, terintegrasi ke batang tubuh — kebijakan konsolidasi v4 dipatuhi); `TEMPLATES.md` hanya berubah baris versinya; `CHANGELOG-v2/v3/v4.md` dan `README-INDEX-v4.md` identik dengan v4.
- **Penanda versi:** klaim CHANGELOG-v5 "seluruh 9 thread memiliki penanda versi framework v5.0" terverifikasi benar (9/9).
- **Referensi silang:** semua rujukan "Thread 0X" menunjuk ke thread yang ada; semua rujukan template (T1–T5, T7–T9) mengarah ke template yang ada. T6 dan T10 tidak dirujuk dari thread manapun pada v5 — T6 kini dirujuk dari checklist v6.
- **Klaim validasi v5 yang tidak dapat diverifikasi:** CHANGELOG-v5 menyatakan "referensi lintas dokumen diperiksa secara otomatis; temuan akhir dicatat pada proses pembuatan paket" — tidak ada temuan yang dicatat di dokumen manapun. Audit v6 mencatat temuannya di bawah ini.

## Temuan v5 yang diperbaiki di v6
| # | Temuan | Bukti | Perbaikan v6 |
|---|---|---|---|
| 1 | Header versi 9 thread keliru: semuanya mengulang uraian perubahan v4 dengan label v5 | Bandingkan baris 2 tiap thread v5 dengan CHANGELOG-v4 | Header ditulis ulang; tiap header kini menggambarkan perubahan versinya sendiri; aturan header ditambahkan ke kebijakan pemeliharaan (00) |
| 2 | Hierarki heading rusak di 00 | `#### Aturan keputusan gerbang` (baris 60) di antara `###` dan `## Traceability wajib` (baris 66) | Aturan gerbang menjadi `###`; Traceability kembali `###` — semua sub-bagian gerbang kini sejajar |
| 3 | Kosakata status ganda | Checklist memakai `OPEN`/`DONE`, padahal Thread 00 hanya mengizinkan `PROPOSED`…`DEPRECATED` | Checklist v6 memakai kosakata Thread 00 (`PROPOSED`/`APPROVED`); pemetaan dicatat di 00; `N/A` masuk daftar status checklist |
| 4 | Template gate review kedaluwarsa | T6 memakai `LULUS / TIDAK LULUS`, sementara aturan gerbang v5 memakai `PASS / PASS WITH CONDITIONS / FAIL` | T6 diperbarui + field kondisi yang disalin ke register kondisi gerbang |
| 5 | State `rejected` hanya disebut di prosa | 05 v5: `rejected` tidak ada dalam rantai state | Himpunan state kanonis (8 state) + tabel transisi di 05; 06 merujuk ke himpunan kanonis |
| 6 | Glosarium tertinggal istilah v5 | `PASS WITH CONDITIONS`, `best effort`, `idempotency key`, reservasi budget atomik, kontaminasi benchmark tidak ada di glosarium | 5 istilah ditambahkan ke glosarium 00 |
| 7 | Indeks v5 salah hitung | README-v5 mengklaim "17 berkas"; ZIP berisi 18 (`SHA256SUMS.txt` tidak tercantum) | README-v6 mencantumkan seluruh 21 berkas termasuk `SHA256SUMS.txt` |
| 8 | Nama berkas konkret di 00 cepat usang | 00 v5 menyebut `README-INDEX-v5.md`/`CHANGELOG-v5.md` | Kembali ke pola generik `vX` dengan penjelasan |
| 9 | Kebijakan pemeliharaan ganda | Pernyataan di 00 dan di README-v5 ("Prinsip pemeliharaan") | README-v6 menunjuk 00 sebagai otoritatif |
| 10 | "Terjawab" tidak terdefinisi | Checklist membolehkan Q3 `provisional` sementara 02 menuntut Q1–Q5 "terjawab" | Definisi: `answered`/`provisional` = terjawab, `open` = belum; jawaban provisional wajib ada pemilik + tanggal tinjauan ulang |
| 11 | GO/NO-GO vs PASS/FAIL tidak dibedakan | 08 memakai GO/NO-GO tanpa relasi ke status gerbang | Ditegaskan: GO hanya bila gate PASS atau PASS WITH CONDITIONS dengan kondisi tertutup/diterima ulang |

## Perubahan per thread
- **00:** header ditulis ulang; penanda versi dihapus dari judul seksi; dokumen pendukung memakai pola `vX` + `SHA256SUMS.txt`; pemetaan status checklist; register kondisi gerbang; glosarium +5 istilah; kebijakan pemeliharaan +aturan header, penanda heading, dan penamaan berkas berversi vs evergreen.
- **01:** header ditulis ulang; isi tidak berubah.
- **02:** header ditulis ulang; definisi "terjawab" + aturan jawaban provisional.
- **03:** header ditulis ulang; pemetaan ancaman → kontrol baseline (10 ancaman × 10 kontrol).
- **04:** header ditulis ulang; isi tidak berubah.
- **05:** header ditulis ulang; state machine kanonis (8 state, 8 transisi, 5 terminal).
- **06:** header ditulis ulang; status task merujuk himpunan kanonis 05.
- **07:** header ditulis ulang; isi tidak berubah.
- **08:** header ditulis ulang; relasi GO/NO-GO dengan status gerbang ditegaskan.

## Berkas pendukung
- **`TEMPLATES.md` (v6.0):** T6 diperbarui (status gerbang + field kondisi); template baru **T11 worksheet anggaran biaya** (variabel vs tetap, plafon, alert, perilaku saat limit). Total kini 11 template.
- **`IMPLEMENTATION-CHECKLIST-v6.md`:** kosakata status selaras Thread 00; catatan gate G0–G7 memakai template T6; item baru: worksheet biaya (G1), pemetaan ancaman → kontrol (G2), state machine kanonis (G4), penutupan kondisi gerbang (G6), catatan gate G7. Checklist v5 disimpan sebagai arsip.
- **`README-INDEX-v6.md`:** daftar lengkap 21 berkas; riwayat versi +v6; prinsip pemeliharaan menunjuk Thread 00.
- **`SHA256SUMS.txt`:** dibuat ulang untuk paket v6 (mencakup semua berkas kecuali dirinya sendiri).

## Isu yang tetap harus diputuskan
1. Jawaban Q1–Q8 pada Thread 02 (terutama Q2 pribadi vs publik, Q4 tiga use case v0.1).
2. Lisensi/distribusi, target platform, dan anggaran — sebelum G1.
3. Baseline perangkat dan konfigurasi yang benar-benar akan didukung.
4. Target angka final berdasarkan hasil ukur, bukan asumsi (D-010).
5. ADR stack, database, sandbox, deployment, dan observability.
6. RPO/RTO, retensi per kategori data, serta proses penghapusan backup (worksheet tersedia di T8/T9).
7. Model operasional saat tim terbentuk (RACI mode solo kini menjadi default).

## Batas klaim
Framework ini tidak menyatakan bahwa IDNBot telah dibangun, telah lulus audit keamanan, telah memenuhi UU PDP, atau telah mencapai target performa. Semua itu memerlukan implementasi dan bukti pengujian.

## Statistik
- v5: 18 berkas, 117.889 byte.
- v6: 21 berkas (9 thread + TEMPLATES + 2 checklist + 3 indeks + 5 changelog + SHA256SUMS), 143.439 byte.
