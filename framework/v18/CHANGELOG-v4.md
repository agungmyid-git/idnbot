# CHANGELOG — IDNBot Framework v4.0
Tanggal: 22 November 2026
Dasar: `IDNBot_Framework_v3_Complete_Threads_00-08.zip` (12 berkas, diterima 22 Nov 2026 22.53 WIB). v3 sendiri dibangun di atas v2 (CHANGELOG-v2.md dalam paket v3 terverifikasi identik dengan v2).
Disusun oleh: Muse, atas permintaan Agung ("coba sempurnakan lagi").

## Audit v3 sebelum penyempurnaan
- **Verifikasi diff v2→v3:** seluruh perubahan v3 bersifat penambahan murni (tidak ada isi v2 yang diubah atau dihapus); tiap berkas mendapat satu seksi lampiran "Penyempurnaan v3".
- **Referensi silang:** semua rujukan "Thread 0X" menunjuk ke thread yang ada; tidak ada referensi menggantung.
- **Konsistensi angka:** angka kunci (256 MB, 70/100, 25 langkah, 15 menit, 30/90 hari, 3 sesi, 10 poin, 50%, 99%) masing-masing muncul di 1–2 berkas sesuai perannya; tidak ada angka yang saling bertentangan secara langsung.
- **Temuan utama:** struktur berlapis (batang tubuh v2 + lampiran v3) menciptakan 8 konflik lunak — aturan yang sama dinyatakan dua kali dengan nuansa berbeda, sehingga pembaca harus merekonsiliasi sendiri. Selain itu README v3 tidak mencantumkan CHANGELOG-v2.md padahal berkasnya ada di dalam ZIP.

## Pendekatan v4: konsolidasi, bukan penambahan lapisan
Seluruh isi v2 dan tambahan v3 dilebur ke dalam satu batang tubuh per thread. Tidak ada lagi seksi "Penyempurnaan vX". Bila v2 dan v3 berbeda nuansa, v4 memilih satu rumusan dan mencatat resolusinya di bawah. Tidak ada isi substantif v2/v3 yang dihapus.

## Konflik v2↔v3 yang diselesaikan
| # | Topik | Rumusan v4 | Lokasi |
|---|---|---|---|
| 1 | Rollback | Sinyal ambang (success −10pp, error 2×, biaya +50%) adalah pemicu investigasi; keputusan rollback oleh operator sesuai runbook; containment segera hanya untuk Sev-1 (D-009) | 00 (D-009), 07, 08 |
| 2 | Latensi | Dua metrik dilaporkan: latensi internal (target hipotesis ≤5 dtk p95) dan latensi end-to-end (dilaporkan, tanpa target); dilarang menyebut angka internal sebagai pengalaman pengguna | 02 |
| 3 | RAM 256 MB | Berlaku untuk proses Core saja, bukan seluruh stack; laporkan idle/typical/peak | 02 |
| 4 | Skor 70/100 | Lantai eksperimen awal; guardrail produksi per kategori task ditetapkan setelah baseline | 05, 08 |
| 5 | Batas loop (25/2/3) | Default konfigurabel dengan hard ceiling; wajib diuji pada workload representatif sebelum jadi default rilis | 05 |
| 6 | Retensi (30/90 hari) | Angka v2 berstatus contoh ilustratif di TEMPLATES.md (T9), bukan kebijakan; kebijakan memakai tabel per kategori | 03, T9 |
| 7 | Jadwal backup | Jadwal diturunkan dari RPO/RTO yang disetujui (worksheet T8), bukan dari jadwal generik; ditambah proses penghapusan backup selaras hak hapus UU PDP | 08, T8 |
| 8 | Uji usability 3 sesi | Ditegaskan sebagai smoke test awal, bukan bukti statistik | 06 |

## Perubahan per thread
- **00:** tabel gerbang kini menggabungkan definisi v3 + bukti/kriteria v2; decision log +D-008 (versi framework vs produk), D-009 (rollback), D-010 (syarat target final); risk register +R-10 (framework bloat/drift); RACI mode solo; definisi reviewer proyek solo + kapan wajib review eksternal; roadmap eksekusi G0→G1; glosarium +9 istilah (trust boundary, hard gate, change request, traceability, canary, RPO/RTO, evidence bundle, smoke test, reviewer); kebijakan pemeliharaan framework (penomoran, aturan konsolidasi, changelog, audit konsistensi).
- **01:** checklist audit dan kolom matriks digabung; 7 butir prasyarat ukur baseline terintegrasi; pemisahan jenis bukti + label klaim dalam satu bagian; paket handover REA dirinci.
- **02:** status jawaban discovery (`answered`/`provisional`/`open`) + aturan perubahan jawaban; format requirement 11 field terintegrasi; daftar requirement kualitas/keamanan; tabel target dengan ruang lingkup yang diselesaikan (konflik 2–3); status scope (`must-have`/`should-have`/`later`/`excluded`).
- **03:** kontrak antarmodul + trust boundaries terintegrasi; klasifikasi data + retensi per kategori; aturan keputusan sandbox (nonaktifkan eksekusi kode bila isolasi tak memadai); catatan UU PDP dengan batas klaim.
- **04:** layout repo ditegaskan sebagai usulan; reproducibility (bootstrap idempotent, quick start dari environment bersih); supply-chain controls; skenario simulasi mock dirinci; aturan coverage bertahap + flaky test.
- **05:** task state machine; budget berlapis; tool safety (deklarasi + idempotency); aturan error handling (tanpa kebocoran, backoff + jitter, tanpa retry validation/policy); guardrail 70/100 sebagai lantai eksperimen (konflik 4–5).
- **06:** transparansi task; approval UX (isi dialog + enforcement backend); pengaturan biaya (estimasi vs aktual, periode/mata uang/zona waktu); audit aksesibilitas dirinci; 3 sesi sebagai smoke test (konflik 8).
- **07:** hard gates REA (keamanan/privasi/lisensi/provenance bukan rata-rata); eksperimen reproducible (14 field); format proposal lengkap (11 + 8 field); aturan cache digabung (isolasi tenant, TTL, bypass); batas self-improvement (agen tak boleh menyetujui proposal sendiri); sinyal rollback (konflik 1).
- **08:** definisi pengukuran per metrik; kalibrasi human evaluation + disagreement; security release gate (critical tak boleh di-waive informal); canary/observasi; RPO/RTO + worksheet; uji restore + penghapusan backup; evidence bundle.

## Berkas baru
- **`TEMPLATES.md`** — 10 template dengan contoh terisi: requirement (T1), ADR (T2), proposal REA (T3), change request (T4), matriks traceability (T5), catatan gate review (T6), incident runbook (T7), worksheet RPO/RTO (T8), tabel klasifikasi data (T9), handover (T10). Semua contoh berlabel CONTOH dan tidak boleh disalin sebagai keputusan.
- **`README-INDEX-v4.md`** — menggantikan indeks v3; mencantumkan seluruh 14 berkas (v3 tidak mencantumkan CHANGELOG-v2.md) dan tabel riwayat versi framework.
- **`CHANGELOG-v2.md` dan `CHANGELOG-v3.md`** dipertahankan dalam paket sebagai jejak riwayat.

## Isu yang tetap harus diputuskan
1. Jawaban Q1–Q8 pada Thread 02 (terutama Q2 pribadi vs publik, Q4 tiga use case v0.1).
2. Lisensi/distribusi, target platform, dan anggaran — sebelum G1.
3. Baseline perangkat dan konfigurasi yang benar-benar akan didukung.
4. Target angka final berdasarkan hasil ukur, bukan asumsi (D-010).
5. ADR stack, database, sandbox, deployment, dan observability.
6. RPO/RTO, retensi per kategori data, serta proses penghapusan backup (worksheet kini tersedia di T8/T9).
7. Model operasional saat tim terbentuk (RACI mode solo kini menjadi default).

## Batas klaim
Framework ini tidak menyatakan bahwa IDNBot telah dibangun, telah lulus audit keamanan, telah memenuhi UU PDP, atau telah mencapai target performa. Semua itu memerlukan implementasi dan bukti pengujian.

## Statistik
- v3: 12 berkas, ±74 KB.
- v4: 14 berkas (9 thread + TEMPLATES + README-INDEX-v4 + CHANGELOG-v4 + CHANGELOG-v3 + CHANGELOG-v2), 93.684 byte (±94 KB).
