# Thread 02 — Product Requirements & Strategy
Versi 2.0 — 22 November 2026. Perubahan v2: target angka sementara v0.1; 8 pertanyaan discovery (Q1–Q8) yang harus dijawab sebelum PRD final; format ID requirement; draf scope v0.1; definisi terukur ultralight/supersmart/effortless.

## Mandat
Menentukan untuk siapa IDNBot dibuat, masalah yang diselesaikan, kemampuan prioritas, batas rilis, dan ukuran keberhasilan.

## Product vision
IDNBot (My Independent Bot) adalah asisten/agen AI mandiri: ultralight (resource rendah), supersmart (strategi/model/tool sesuai tugas), effortless (mudah dipasang dan digunakan), adaptive (berkembang terkendali), independent (tidak terkunci provider).

### Definisi terukur (v2)
- **Ultralight:** berjalan dengan resource kecil (lihat target angka di bawah); instalasi tanpa dependensi berat; dapat jalan di perangkat berspesifikasi rendah.
- **Supersmart:** memilih model/tool/strategi yang tepat per tugas; memverifikasi hasil sendiri; tahu kapan harus eskalasi ke model lebih kuat atau meminta persetujuan manusia.
- **Effortless:** instalasi dan konfigurasi awal tanpa keahlian teknis mendalam; operasional sehari-hari lewat chat dan dashboard sederhana; error memberi langkah pemulihan yang jelas.

## Pertanyaan discovery — wajib dijawab sebelum PRD final (v2)
G0 tidak lulus sampai Q1–Q5 terjawab; Q6–Q8 boleh berlabel sementara.

| ID | Pertanyaan | Mengapa menentukan |
|---|---|---|
| Q1 | Siapa persona utama IDNBot? (satu persona primer + maksimal dua sekunder) | Menentukan use case, bahasa UI, dan prioritas fitur |
| Q2 | Untuk pemakaian pribadi saja, atau didistribusikan ke publik? | Mengubah model auth, multi-tenancy, distribusi, dukungan, dan keputusan lisensi |
| Q3 | Bahasa utama UI dan dokumentasi: Bahasa Indonesia, Inggris, atau keduanya? | Menentukan konten UI, dokumentasi, dan pengujian |
| Q4 | Tiga use case prioritas yang harus bekerja di v0.1? | Menentukan scope minimum dan benchmark task |
| Q5 | Platform target v0.1: VPS/server, desktop, perangkat kecil (mis. STB), atau kombinasi? | Menentukan target resource, packaging, dan deployment |
| Q6 | Anggaran bulanan maksimal untuk biaya model/API? | Menentukan strategi routing dan batas budget |
| Q7 | Apa yang secara eksplisit TIDAK dikerjakan IDNBot? (daftar out-of-scope awal) | Mencegah scope creep sejak awal |
| Q8 | Bagaimana keberhasilan v0.1 dinilai oleh pemilik proyek secara kualitatif? | Melengkapi metrik kuantitatif dengan penilaian manusia |

## Discovery
Definisikan persona, jobs-to-be-done, use case, journey, masalah prioritas, asumsi yang perlu diuji, dan hal yang sengaja tidak dikerjakan.

## Functional requirements
Chat/task execution; agent/session; model/provider; tools/skills; memory/context; multi-agent; scheduler/automation; token/cost visibility; approval/audit; REA/evolution; dashboard/API; backup/export/data lifecycle.
Setiap requirement memiliki ID, deskripsi, alasan, prioritas, acceptance criteria, dependensi, dan status.
Format ID (v2): `FR-001`, `FR-002`, … untuk functional; `NFR-001`, … untuk non-functional. ID tidak pernah dipakai ulang meski requirement dihapus.

## Non-functional requirements
Resource footprint, latency, reliability, security/privacy, portability, maintainability, usability, accessibility, dan biaya. Target angka harus berbasis baseline atau ditandai sementara.

### Target angka sementara v0.1 (v2 — SEMENTARA, validasi di Thread 01)
Nilai di bawah ini adalah titik awal diskusi, bukan komitmen. Thread 01 mengukur baseline dan mengoreksinya sebelum G1 (lihat D-007). Angka yang tidak terukur tetap berlabel sementara hingga ada baseline.

| Metrik | Target sementara v0.1 | Cara ukur |
|---|---|---|
| RAM idle | ≤ 256 MB | Diukur di lingkungan baseline Thread 01 |
| RAM peak (task aktif) | ≤ 1 GB | Diukur pada benchmark task Thread 01 |
| Waktu startup | ≤ 3 detik | Hingga siap menerima task pertama |
| Latensi chat p95 | ≤ 5 detik di luar waktu respons model | Diukur end-to-end dikurangi waktu tunggu provider |
| Biaya per task berhasil | ≤ Rp500 (kurs saat ukur) | Total biaya model dibagi task berhasil |
| Task success rate | ≥ 80% pada benchmark task internal | Sesuai rubrik Thread 08 |
| Setup awal | ≤ 15 menit oleh pengguna non-teknis | Uji usability Thread 06/08 |
| Uptime (self-hosted) | ≥ 99% per bulan, best effort | Monitoring Thread 08 |
| Aksesibilitas UI | WCAG 2.1 AA untuk alur utama | Audit Thread 06/08 |

## Scope
Definisikan v0.1 sebagai minimum useful and safe product; v0.x untuk peningkatan tervalidasi; v1.0 untuk kapabilitas stabil. Cantumkan in-scope/out-of-scope.

### Draf scope v0.1 (v2 — menunggu jawaban Q1–Q5)
- **In-scope (diusulkan):** chat/task execution satu agen; model gateway multi-provider + fallback; tools terkontrol dengan approval; memory sesi; scheduler dasar; Token Efficiency Engine; dashboard P0 (overview, chat, task status, biaya, approval queue, settings dasar); backup/export data.
- **Out-of-scope v0.1 (diusulkan):** multi-agent penuh (delegasi antar-agen); REA otomatis penuh (pipeline manual dulu); UI P2 (analytics lanjutan, manajemen memori mendalam); publikasi/distribusi massal.
- Draf ini dikonfirmasi atau diubah setelah jawaban discovery; perubahan dicatat di decision log.

## Prioritas dan metrik
Gunakan MoSCoW/RICE. Ukur task success, quality score, biaya per task berhasil, latency median/p95, CPU/RAM, uptime, setup success, error rate, intervensi manual, dan hasil proposal REA.

## Deliverables
Product vision; persona/use case; user journey; PRD; requirement register; scope rilis; prioritization matrix; roadmap; success metrics; acceptance criteria.

## Kriteria selesai
PRD dapat dipakai engineering dan QA tanpa menebak maksud requirement; prioritas, batas scope, dan cara mengukur keberhasilan jelas.

## Penyempurnaan v3 — requirement yang dapat diuji

### Status target angka
Semua target angka v2 adalah **hipotesis target**, bukan komitmen produk. Jangan menjadikan angka RAM, startup, latency, biaya, uptime, atau setup sebagai acceptance final sebelum:
1. Q1–Q5 dijawab;
2. platform dan konfigurasi deployment dipilih;
3. Thread 01 menghasilkan baseline yang dapat diulang;
4. pemilik proyek menyetujui target final atau menerima pengecualian.

Khusus latency, laporkan terpisah:
- **internal orchestration latency** (waktu IDNBot sebelum/sesudah provider);
- **provider/model latency**;
- **end-to-end latency**.
Jangan mengurangi waktu provider lalu menyebut hasilnya sebagai pengalaman latency pengguna. Tampilkan kedua metrik internal dan end-to-end.

Khusus RAM, definisikan apakah angka berlaku untuk Core process saja atau seluruh stack. Laporkan idle, typical task, dan peak. Target 256 MB tidak boleh diterapkan ke seluruh stack tanpa bukti baseline.

### Format requirement yang diperketat
Setiap FR/NFR wajib memiliki: ID permanen; requirement statement tunggal; rationale; priority; source (persona/use case); acceptance criteria terukur; test method; owner; dependencies; status; release target. Hindari requirement yang menggabungkan beberapa perilaku berbeda.

### Kualitas dan keamanan sebagai requirement
Tambahkan requirement eksplisit untuk:
- pengguna dapat menghentikan task dan melihat status;
- batas biaya/token dan perilaku saat budget habis;
- idempotency untuk tool yang dapat mengubah state;
- approval yang tidak dapat dilewati melalui jalur API alternatif;
- ekspor dan penghapusan data sesuai kebijakan retensi;
- audit trail untuk tindakan dan perubahan konfigurasi;
- fallback saat provider gagal tanpa retry loop tak terbatas;
- prompt injection dan konten eksternal diperlakukan sebagai data tak tepercaya.

### Discovery Q1–Q8
Jawaban discovery dicatat dengan tanggal dan status: `answered`, `provisional`, atau `open`. Jika jawaban berubah, catat keputusan baru dan dampak ke requirement, arsitektur, biaya, serta jadwal. Jangan mengisi jawaban atas nama pengguna.

### Scope v0.1
Setiap fitur draf diberi salah satu status: `must-have`, `should-have`, `later`, `excluded`. Fitur yang belum memiliki acceptance criteria dan owner tidak masuk komitmen v0.1.
