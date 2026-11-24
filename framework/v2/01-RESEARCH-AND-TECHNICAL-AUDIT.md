# Thread 01 — Research & Technical Audit
Versi 2.0 — 22 November 2026. Perubahan v2: protokol pengukuran baseline (untuk validasi target angka Thread 02); checklist audit per kandidat; standar bukti klaim; format source registry; penyerahan pipeline REA ke Thread 07.

## Mandat
Menyediakan dasar berbukti untuk keputusan produk, stack, arsitektur, dan strategi IDNBot.

## Area riset
1. Kebutuhan pengguna, use case, dan definisi terukur ultralight/supersmart/effortless.
2. Audit Referensi A, Referensi B, Referensi E, Referensi C, Referensi D, serta alternatif relevan: arsitektur, agent loop, tools, memory, scheduler, multi-agent, API/UI, keamanan, lisensi, komunitas, resource, token, biaya.
3. Evaluasi model/provider: kualitas, harga, latency, context, tool calling, structured output, multimodal, rate limit, privasi, stabilitas.
4. Evaluasi framework, bahasa, database, queue, observability, packaging, dan infrastruktur.
5. REA (Research, Evaluation & Adaptation): pantau perkembangan, temukan kandidat, deduplikasi, nilai relevansi/risiko/biaya/lisensi, benchmark di sandbox, bandingkan baseline, hasilkan rekomendasi. **Rancangan pipeline REA dibuat di sini, lalu dimiliki Thread 07 setelah G1.**
6. Continuous improvement: pembelajaran skill dan penyempurnaan workflow melalui eksperimen terisolasi, versioning, review, approval, dan rollback.

## Checklist audit per kandidat (v2)
Setiap kandidat (framework/bot/model/provider) dinilai dengan checklist yang sama agar dapat dibandingkan:
- Arsitektur & agent loop; tools & skill system; memory/context; scheduler; multi-agent.
- API/UI yang tersedia; keamanan & permission model.
- Lisensi (dan kompatibilitasnya dengan ketiga opsi lisensi IDNBot — lihat Thread 00).
- Komunitas & pemeliharaan (rilis terakhir, jumlah kontributor, isu terbuka).
- Resource footprint (RAM/CPU idle & peak, ukuran instalasi) — ukur bila memungkinkan.
- Token & biaya (pola pemakaian token per task sejenis, bila dapat diukur).
- Kematangan & risiko (status proyek, dependensi kritis, riwayat insiden keamanan).
- Rekomendasi: **build** (buat sendiri) / **reuse** (pakai apa adanya) / **integrate** (adaptasi) / **reject** (tolak, beserta alasan).

## Protokol pengukuran baseline (v2)
Thread 01 mengukur baseline yang memvalidasi (atau mengoreksi) target angka sementara di Thread 02:
1. **Lingkungan ukur:** catat hardware/OS/runtime yang dipakai; baseline harus dapat diulang di lingkungan yang sama.
2. **Benchmark task:** tetapkan 5–10 task referensi (mis. jawab pertanyaan, jalankan tool, tugas multi-langkah) yang dipakai konsisten di semua pengukuran.
3. **Metrik yang diukur:** RAM/CPU idle & peak, waktu startup, latensi per task (median/p95), token input/output per task, biaya per task berhasil.
4. **Hasil:** laporan baseline berisi angka mentah + kondisi ukur + keterbatasan. Target angka Thread 02 diperbarui dari baseline ini sebelum G1; angka yang tidak terukur tetap berlabel sementara.
5. **Perbandingan adil:** kandidat dibandingkan pada task, hardware, dan konfigurasi yang setara; perbedaan kondisi dicatat eksplisit.

## Standar bukti klaim (v2)
- **Terverifikasi:** sumber primer (dokumentasi resmi, repository, release notes) + tanggal akses + kutipan/lokasi bukti.
- **Parsial:** sebagian aspek terverifikasi; bagian yang belum jelas disebut eksplisit.
- **Tidak tersedia:** sudah dicari di sumber primer dan tidak ditemukan; catat apa yang dicari dan di mana.
- **Belum terverifikasi:** klaim dari sumber sekunder (artikel, utas, video) yang belum dicek ke sumber primer.
- Klaim tanpa label dianggap belum terverifikasi. Klaim harga/lisensi selalu dicantumkan tanggalnya karena cepat berubah.

## Metode
Gunakan dokumentasi primer, repository, release notes, dan pengujian yang dapat diulang. Tandai tiap klaim: terverifikasi, parsial, tidak tersedia, atau belum terverifikasi. Catat tanggal dan sumber.

## Source registry (v2)
Semua sumber riset dicatat dalam registry dengan format: `ID | sumber | jenis (dok/repo/rilis/benchmark) | tanggal akses | klaim yang didukung | label verifikasi`. Registry ini menjadi rujukan Thread 07 untuk pemantauan berkelanjutan.

## Deliverables
Laporan riset; matriks pembanding; peta gap; evaluasi model/provider; rekomendasi build/reuse/integrate/reject; rancangan REA; kebijakan self-improvement; risiko/asumsi; masukan untuk Thread 02–03; **laporan baseline + source registry (v2)**.

## Kriteria selesai
Semua area utama memiliki bukti atau label ketidakpastian; rekomendasi memiliki alasan dan trade-off; hasil cukup untuk menyusun PRD dan arsitektur. Tidak membangun produksi di thread ini.
