# CHANGELOG — IDNBot Framework v3.0

## Dasar
Disusun dengan meninjau ZIP v2 yang diunggah pengguna (`IDNBot_Framework_v2_Threads_00-08.zip`). Isi v2 dipertahankan; v3 menambahkan klarifikasi operasional dan pengamanan agar angka, skor, dan aturan tidak disalahartikan sebagai fakta atau keputusan final.

## Perbaikan utama
- Memperjelas otoritas dokumen, status keputusan, Definition of Done, traceability requirement, dan perubahan scope di Thread 00.
- Memperketat metodologi baseline: konfigurasi yang diukur, warm/cold start, definisi latency, biaya, sampel, dan keterbandingan di Thread 01.
- Menegaskan target angka v2 sebagai hipotesis; membedakan internal/provider/end-to-end latency; memperjelas requirement yang dapat diuji di Thread 02.
- Menambahkan kontrak antarmodul, trust boundaries, klasifikasi data, dan retensi per kategori di Thread 03.
- Menambahkan reproducibility dan supply-chain hygiene di Thread 04.
- Menambahkan task state machine, budget enforcement, idempotency, retry semantics, dan batas loop yang dapat dikonfigurasi di Thread 05.
- Memperjelas approval UX, transparansi biaya, dan keterbatasan uji usability di Thread 06.
- Menjadikan keamanan/privasi/lisensi sebagai hard gates REA; memperjelas eksperimen reproducible, cache isolation, dan rollback di Thread 07.
- Menambahkan definisi metrik, kalibrasi human evaluation, security release gate, canary, RPO/RTO, dan release evidence bundle di Thread 08.

## Isu yang tetap harus diputuskan
1. Jawaban Q1–Q8 pada Thread 02.
2. Lisensi/distribusi, target platform, dan anggaran.
3. Baseline perangkat dan konfigurasi yang benar-benar akan didukung.
4. Target angka final berdasarkan hasil ukur, bukan asumsi.
5. ADR stack, database, sandbox, deployment, dan observability.
6. RPO/RTO, retensi per kategori data, serta proses penghapusan backup.
7. Model operasional: siapa yang menyetujui perubahan dan menangani insiden.

## Batas klaim
Framework ini tidak menyatakan bahwa IDNBot telah dibangun, telah lulus audit keamanan, telah memenuhi UU PDP, atau telah mencapai target performa. Semua itu memerlukan implementasi dan bukti pengujian.
