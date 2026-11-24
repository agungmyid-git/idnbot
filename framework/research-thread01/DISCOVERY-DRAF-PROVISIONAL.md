# DRAF JAWABAN DISCOVERY Q1–Q8 — PROVISIONAL
Proyek: IDNBot (My Independent Bot)
Tanggal draf: 23 November 2026 (WIB)
Status: **SELURUH JAWABAN DI BAWAH INI BERSTATUS PROVISIONAL** — draf tim riset berdasarkan konteks pengguna yang diketahui, BUKAN keputusan. Setiap jawaban wajib dikonfirmasi, diubah, atau ditolak oleh pemilik proyek (Agung) sebelum G0/G1. Framework melarang mengisi jawaban atas nama pengguna (Thread 02 v6); dokumen ini ada agar pengguna dapat mengoreksi draf, bukan menyetujui mentah-mentah.

## Catatan revisi dari pemilik proyek (22 Nov 2026, 23.38 WIB)
- **Q5 (Contabo): DITOLAK sebagai asumsi.** Pemilik proyek menanyakan kenapa harus Contabo dan menyatakan ingin memakai VPS lokal yang jauh lebih murah. Contabo TIDAK PERNAH menjadi persyaratan framework — ia muncul di draf hanya karena itu VPS yang sudah dipakai pengguna. Platform target v0.1 perlu direvisi: VPS lokal (penyedia + spesifikasi TBD) sebagai platform utama, STB tetap sekunder.
- **Q6 (Rp150.000/bulan): DIPERTANYAKAN, belum diterima.** Pemilik proyek menanyakan dasar angka tersebut. Angka itu murni usulan tim riset (lihat alasan di Q6) — pemilik proyek menetapkan sendiri plafonnya.

## Keputusan pemilik proyek (23 Nov 2026, 01.05 WIB) — D-014
- **Q6 DIPUTUSKAN: Rp100.000/bulan (provisional), bentuk hybrid.** Vikey.ai pay-as-you-go sebagai provider utama tier menengah (API OpenAI-compatible, bayar QRIS; tarif terverifikasi 23 Nov 2026: Terra Rp5.400 masuk/Rp36.000 keluar per 1 jt token, Luna Rp1.080 masuk), tier murah via Luna (Vikey/direct) atau lokal, API langsung sebagai fallback. Token Plan Vikey (Rp100.000/30 hari, satu model id, kuota fair-use tidak dipublikasikan) TIDAK dipilih sebagai jalur utama — dapat diuji satu bulan bila pemilik menginginkannya. Angka provisional; ditinjau ulang setelah 30 hari pemakaian atau bila tarif berubah material.

## Konfirmasi pemilik proyek (23 Nov 2026, 07.34 WIB) — COND-001 DITUTUP
Pemilik proyek menyatakan **setuju** atas seluruh jawaban draf Q1–Q4 dan Q7–Q8. Status jawaban berubah dari PROVISIONAL menjadi ANSWERED. Q6 tetap PROVISIONAL (angka diputuskan, ditinjau ulang setelah 30 hari pemakaian).

## Konteks pengguna yang dipakai sebagai dasar draf
- Developer IT (IT Developer di Servitium), berpengalaman teknis, membangun sendiri portal keluarga di STB bekas modem IndiHome memakai [tautan dihapus].
- Infrastruktur: VPS Contabo (spesifikasi belum diketahui) + server rumah STB (HG680P-class, 2 GB RAM).
- Berbahasa Indonesia; seluruh komunikasi dan dokumentasi proyek dalam Bahasa Indonesia.
- Sensitif biaya: investor SIP reksa dana Rp1 jt/bln, pantau harga saham, usaha web Rp100 ribu; target biaya IDNBot ≤Rp500/task.
- Pola pemakaian agen yang sudah berjalan: pantauan saham/berita, pengingat sholat/tahfidz, tagihan, riset harian — semuanya lewat agen terjadwal yang melapor ke WhatsApp.
- Membangun produk untuk dipakai sendiri dulu (portal keluarga, game 1000 Kata, tema Blogger) dan kadang didistribusikan kemudian (web100rb.web.id).
- Aturan kerja yang dipegang: tanpa trade/transfer/mint live tanpa persetujuan per aksi; verifikasi live sebelum menyatakan selesai; perintah luas dibatasi ke langkah aman yang dapat diverifikasi.

## Q1 — Siapa persona utama IDNBot?
**Draf PROVISIONAL:**
- **Primer:** Agung sendiri — developer IT Indonesia, power user, pemilik VPS + server rumah, yang ingin satu asisten AI pribadi yang ringan, murah, dan dapat dipercaya menjalankan tugas terjadwal dan harian.
- **Sekunder (1):** Anggota keluarga (portal Keluarga Cemari) — pengguna non-teknis yang berinteraksi lewat chat/WhatsApp dan butuh jawaban sederhana.
- **Sekunder (2):** Developer/homelabber Indonesia lain yang ingin agen AI self-hosted ringan — hanya bila Q2 mengarah ke distribusi publik.
**Alasan:** v0.1 dibangun untuk pemakaian pribadi pemilik proyek; persona sekunder keluarga selaras dengan portal keluarga yang sudah berjalan; persona developer adalah pasar alami bila didistribusikan.
**Yang perlu dikonfirmasi:** Apakah keluarga benar-benar pengguna v0.1 (berdampak pada multi-user/auth), atau v0.1 murni satu pengguna? Apakah persona developer memang diinginkan, atau sengaja dikecualikan?

## Q2 — Pemakaian pribadi saja, atau didistribusikan ke publik?
**Draf PROVISIONAL:** **Pribadi dulu (v0.1), arsitektur siap publik.** v0.1 dibangun dan diuji untuk satu pengguna (Agung); arsitektur (provider-agnostic, lisensi permisif, tanpa dependensi FSL/AGPL di jalur default) dirancang agar distribusi publik tetap mungkin tanpa refactor besar. Keputusan distribusi ditunda sampai v0.1 terbukti dipakai harian.
**Alasan:** seluruh proyek pribadi pengguna dimulai dari pemakaian sendiri; memaksa multi-tenancy di v0.1 akan membebani scope dan bertentangan dengan target ultralight; tetapi riset lisensi Thread 01 sudah berasumsi distribusi publik mungkin terjadi.
**Yang perlu dikonfirmasi:** Apakah "siap publik" cukup sebagai sikap v0.1, atau pengguna sudah yakin IDNBot tidak akan pernah didistribusikan (yang akan menyederhanakan auth/isolasi)? Bila akan didistribusikan: open source, freemium, atau tertutup (menentukan lisensi, Thread 00)?

## Q3 — Bahasa utama UI dan dokumentasi?
**Draf PROVISIONAL:** **Bahasa Indonesia sebagai bahasa utama UI dan dokumentasi; Bahasa Inggris sebagai bahasa kedua bila didistribusikan ke publik.** String UI dipisah dari kode sejak awal (sesuai Thread 06) agar penambahan bahasa tidak butuh refactor.
**Alasan:** pengguna berkomunikasi selalu dalam Bahasa Indonesia; keluarga sebagai persona sekunder juga berbahasa Indonesia; dokumentasi framework sudah berbahasa Indonesia (D-006).
**Yang perlu dikonfirmasi:** Apakah dokumentasi teknis (README, API docs) juga Indonesia, atau Inggris untuk jangkauan developer? Apakah agen harus merespons dalam Bahasa Indonesia secara default?

## Q4 — Tiga use case prioritas v0.1?
**Draf PROVISIONAL:**
1. **Asisten chat + eksekusi tugas harian** — tanya-jawab, ringkasan, draf tulisan, pencarian info, eksekusi perintah/tool terkontrol dengan approval. (Cerminan pemakaian Muse saat ini.)
2. **Otomasi terjadwal + pemantauan** — tugas berkala (pantauan saham/berita, pengingat, riset harian) dengan laporan ke chat/WhatsApp. (Cerminan seluruh agen terjadwal pengguna saat ini.)
3. **Memori + pengetahuan pribadi** — menyimpan fakta/preferensi/instruksi, menjawab dari memori dan dokumen pengguna, dengan ekspor/hapus penuh.
**Alasan:** ketiganya adalah pola pemakaian agen pengguna yang sudah berjalan dan terbukti bernilai; ketiganya memiliki pembanding yang sudah terbukti di kandidat yang diaudit (Referensi A, Referensi D, Referensi B); ketiganya dapat diuji dengan task suite baseline.
**Yang perlu dikonfirmasi:** Apakah urutan prioritas ini benar? Apakah ada use case yang lebih penting (mis. coding assistant, manajemen server/VPS, otomasi rumah)? Use case Q4 menentukan benchmark task — perubahan di sini mengubah baseline.

## Q5 — Platform target v0.1?
**Draf PROVISIONAL:** **Kombinasi: VPS Contabo sebagai platform utama (supported) + STB/server rumah sebagai platform sekunder (best effort).** Core harus berjalan di keduanya; model lokal (Ollama) hanya di VPS; STB memakai API cloud untuk model.
**Alasan:** pengguna memiliki keduanya; VPS memberi RAM/CPU untuk model lokal kecil; STB membuktikan klaim ultralight dan memberi kedaulatan data di rumah; riset menunjukkan STB tidak layak untuk LLM lokal tetapi layak untuk Core ringan (perlu pengukuran ARM).
**Yang perlu dikonfirmasi:** Spesifikasi VPS Contabo (vCPU/RAM) — menentukan ukuran model lokal dan target resource. Apakah STB benar-benar target v0.1 atau ditunda ke v0.x? Arsitektur CPU STB (ARM64, perlu verifikasi)?

## Q6 — Anggaran bulanan maksimal untuk biaya model/API?
**DIPUTUSKAN pemilik proyek, 23 Nov 2026 (D-014) — status PROVISIONAL:** **Rp100.000/bulan**, bentuk **hybrid**: Vikey.ai pay-as-you-go sebagai provider utama tier menengah (tarif terverifikasi 23 Nov 2026 dari vikey.ai: Terra Rp5.400 masuk/Rp36.000 keluar per 1 jt token; Luna Rp1.080 masuk; Sonnet 5.5 Rp18.000 masuk), tier murah via Luna (Vikey/direct) atau lokal (Ollama), API provider langsung sebagai fallback. Alert pada 80% (Rp80.000); saat limit tercapai, tugas berhenti atau meminta approval (FR-007). Token Plan Vikey (Rp100.000/30 hari) tidak dipilih sebagai jalur utama — satu model id pilihan Vikey, kuota fair-use tidak dipublikasikan, dan routing 5 tier tidak dapat berfungsi melaluinya.
**Daya beli (tarif terverifikasi, kurs Rp18.300/USD):** ±13.000 task chat kecil atau ±1.800 task agen sedang per bulan pada tier murah; satu task agen sedang (20K input + 5K output) sekitar Rp288 via Vikey Terra (vs ~Rp1.647 via Sol langsung).
**Draf lama (DITARIK per D-012):** Rp150.000/bulan usulan tim riset — angka karangan, ditolak pemilik 22 Nov 2026.
**Yang perlu dikonfirmasi:** Tinjau ulang angka setelah 30 hari pemakaian aktual; apakah anggaran development dan produksi dipisah? Siapa yang berwenang menaikkan limit (default: pemilik proyek)?

## Q7 — Apa yang secara eksplisit TIDAK dikerjakan IDNBot?
**Draf PROVISIONAL (out-of-scope awal):**
- Eksekusi finansial live (trading, transfer, pembayaran) tanpa persetujuan eksplisit per aksi — dan di v0.1: tidak sama sekali.
- Mengakses/mengubah kredensial, menghapus data, memublikasikan sesuatu, atau mengubah produksi tanpa approval.
- Multi-tenancy publik / SaaS di v0.1.
- Inferensi LLM lokal di STB (tidak layak secara hardware).
- Pengganti manusia untuk keputusan hukum/medis/keuangan.
- Mengumpulkan data pengguna lain tanpa persetujuan; telemetri apa pun yang "phone home".
**Alasan:** selaras dengan aturan kerja pengguna (tanpa aksi live tanpa persetujuan per aksi), larangan otonomi Thread 03/07, dan temuan riset (STB tidak layak untuk LLM; telemetri default industri harus dimatikan).
**Yang perlu dikonfirmasi:** Apakah daftar ini sudah lengkap? Apakah ada larangan lain (mis. akses kamera/mikrofon, pesan atas nama pengguna ke pihak ketiga)?

## Q8 — Bagaimana keberhasilan v0.1 dinilai secara kualitatif?
**Draf PROVISIONAL:** v0.1 berhasil bila, setelah 30 hari pemakaian:
1. Agung memakainya setiap hari untuk sedikitnya satu tugas nyata (bukan sekadar demo).
2. Tugas terjadwal berjalan tanpa intervensi dan laporannya dapat dipercaya (tidak ada laporan palsu/hoax yang lolos).
3. Biaya bulanan aktual berada dalam plafon Q6 tanpa mengorbankan kualitas jawaban yang dirasakan.
4. Tidak ada satu pun insiden keamanan (aksi tanpa approval, kebocoran data/kredensial, biaya tak terkendali).
5. Setup ulang dari nol (instalasi di perangkat baru) dapat dilakukan dalam ≤15 menit mengikuti dokumentasi.
**Alasan:** menggabungkan adopsi nyata, kepercayaan, biaya, keamanan, dan effortless — lima nilai inti produk; dapat dinilai manusia tanpa tooling khusus; melengkapi metrik kuantitatif Thread 02.
**Yang perlu dikonfirmasi:** Apakah kriteria ini sesuai dengan harapan pengguna? Apakah ada kriteria lain (mis. kecepatan respons yang dirasakan, kualitas Bahasa Indonesia)?

## Status & tindak lanjut
| ID | Status draf | Pemilik | Tanggal peninjauan ulang |
|---|---|---|---|
| Q1–Q4 | ANSWERED (dikonfirmasi pemilik 23 Nov 2026) | Pemilik proyek (Agung) | — |
| Q5 | ANSWERED (D-011, 22 Nov 2026) | Pemilik proyek (Agung) | — |
| Q6 | PROVISIONAL — diputuskan pemilik 23 Nov 2026 (D-014): Rp100.000/bln, hybrid Vikey PAYG + direct | Pemilik proyek (Agung) | Setelah 30 hari pemakaian / bila tarif berubah material |
| Q7–Q8 | ANSWERED (dikonfirmasi pemilik 23 Nov 2026) | Pemilik proyek (Agung) | — |

Perubahan jawaban setelah konfirmasi dicatat sebagai keputusan baru beserta dampaknya ke requirement, arsitektur, biaya, dan jadwal (Thread 02 v6).
