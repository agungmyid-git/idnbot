# Thread 02 — Product Requirements & Strategy
Versi 9.0 — 23 November 2026. Perubahan v9: Q1–Q4 dan Q7–Q8 berstatus answered (dikonfirmasi pemilik 23 Nov 2026); PRD v0.1 disetujui sebagai baseline G1; G0/G1 kini PASS penuh; lisensi diputuskan open source (D-015).

## Mandat
Menentukan untuk siapa IDNBot dibuat, masalah yang diselesaikan, kemampuan prioritas, batas rilis, dan ukuran keberhasilan.

## Product vision
IDNBot (My Independent Bot) adalah asisten/agen AI mandiri: ultralight (resource rendah), supersmart (strategi/model/tool sesuai tugas), effortless (mudah dipasang dan digunakan), adaptive (berkembang terkendali), independent (tidak terkunci provider).

### Definisi terukur
- **Ultralight:** berjalan dengan resource kecil (lihat target angka di bawah); instalasi tanpa dependensi berat; dapat jalan di perangkat berspesifikasi rendah.
- **Supersmart:** memilih model/tool/strategi yang tepat per tugas; memverifikasi hasil sendiri; tahu kapan harus eskalasi ke model lebih kuat atau meminta persetujuan manusia.
- **Effortless:** instalasi dan konfigurasi awal tanpa keahlian teknis mendalam; operasional sehari-hari lewat chat dan dashboard sederhana; error memberi langkah pemulihan yang jelas.

## Pertanyaan discovery — wajib dijawab sebelum PRD final
G0 tidak lulus sampai Q1–Q5 terjawab; Q6–Q8 boleh berlabel sementara. Namun Q6 wajib memiliki angka batas bulanan sementara sebelum G1 agar eksperimen tidak berjalan tanpa plafon biaya. "Terjawab" berarti status `answered` atau `provisional`; status `open` berarti belum terjawab. Jawaban `provisional` wajib memiliki pemilik dan tanggal peninjauan ulang. Setiap jawaban dicatat dengan tanggal dan status: `answered`, `provisional`, atau `open`. Jika jawaban berubah, catat keputusan baru dan dampak ke requirement, arsitektur, biaya, serta jadwal. Jangan mengisi jawaban atas nama pengguna.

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

### Status jawaban discovery (per 22 November 2026)
Draf lengkap berlabel PROVISIONAL: `research-thread01/DISCOVERY-DRAF-PROVISIONAL.md` — draf tim riset berdasarkan konteks pemilik yang diketahui, BUKAN keputusan. Setiap baris di bawah menunggu konfirmasi, perubahan, atau penolakan pemilik, kecuali Q5.

| ID | Status | Catatan |
|---|---|---|
| Q1 | answered (dikonfirmasi pemilik 23 Nov 2026) | Agung sendiri (primer); keluarga + developer/homelabber (sekunder) |
| Q2 | answered (dikonfirmasi pemilik 23 Nov 2026) | Pribadi dulu, arsitektur siap publik; distribusi open source diputuskan (D-015) |
| Q3 | answered (dikonfirmasi pemilik 23 Nov 2026) | Bahasa Indonesia utama; Inggris bila didistribusikan |
| Q4 | answered (dikonfirmasi pemilik 23 Nov 2026) | Chat+eksekusi harian; otomasi terjadwal; memori pribadi — menentukan benchmark task |
| Q5 | answered | D-011: VPSHosting.id VPS Pro (utama); STB best effort |
| Q6 | provisional (diputuskan pemilik, D-014) | Rp100.000/bln, hybrid: Vikey.ai PAYG provider utama tier menengah, Luna/direct/lokal tier murah, API langsung fallback; alert 80%; ditinjau ulang setelah 30 hari pemakaian |
| Q7 | answered (dikonfirmasi pemilik 23 Nov 2026) | Out-of-scope awal (tanpa eksekusi finansial live, tanpa aksi tanpa approval, tanpa telemetri, dst.) |
| Q8 | answered (dikonfirmasi pemilik 23 Nov 2026) | 5 kriteria kualitatif 30 hari |

## Discovery
Definisikan persona, jobs-to-be-done, use case, journey, masalah prioritas, asumsi yang perlu diuji, dan hal yang sengaja tidak dikerjakan.

## Functional requirements
Chat/task execution; agent/session; model/provider; tools/skills; memory/context; multi-agent; scheduler/automation; token/cost visibility; approval/audit; REA/evolution; dashboard/API; backup/export/data lifecycle.

### Format requirement
Setiap requirement memiliki: ID permanen (format `FR-001`, `FR-002`, …; `NFR-001`, … untuk non-functional; ID tidak pernah dipakai ulang meski requirement dihapus); requirement statement tunggal; rationale; priority; source (persona/use case); acceptance criteria terukur; test method; owner; dependencies; status; release target. Hindari requirement yang menggabungkan beberapa perilaku berbeda. Contoh terisi: `TEMPLATES.md` (T1).

### Kualitas dan keamanan sebagai requirement
Tambahkan requirement eksplisit untuk:
- Pengguna dapat menghentikan task dan melihat statusnya.
- Batas biaya/token dan perilaku saat budget habis.
- Idempotency untuk tool yang dapat mengubah state.
- Approval yang tidak dapat dilewati melalui jalur API alternatif.
- Ekspor dan penghapusan data sesuai kebijakan retensi.
- Audit trail untuk tindakan dan perubahan konfigurasi.
- Fallback saat provider gagal tanpa retry loop tak terbatas.
- Prompt injection: konten eksternal diperlakukan sebagai data tak tepercaya.

## Non-functional requirements
Resource footprint, latency, reliability, security/privacy, portability, maintainability, usability, accessibility, dan biaya. Target angka harus berbasis baseline atau ditandai sementara.

### Target angka v0.1 — HIPOTESIS, bukan komitmen (D-007, D-010)
Semua angka di bawah ini adalah hipotesis target. Angka menjadi acceptance final hanya setelah: (1) Q1–Q5 dijawab; (2) platform dan konfigurasi deployment dipilih; (3) Thread 01 menghasilkan baseline yang dapat diulang; (4) pemilik proyek menyetujui target final atau menerima pengecualian.

| Metrik | Target hipotesis v0.1 | Ruang lingkup & cara ukur |
|---|---|---|
| RAM idle | ≤ 256 MB | **Proses Core saja** (bukan seluruh stack); diukur di lingkungan baseline Thread 01 |
| RAM peak (task aktif) | ≤ 1 GB | Proses Core saja; diukur pada benchmark task Thread 01. Laporkan idle, typical task, dan peak |
| Waktu startup | ≤ 3 detik | Hingga siap menerima task pertama; bedakan cold start dan warm start |
| Latensi internal | ≤ 5 detik (p95) | Waktu orkestrasi IDNBot sebelum/sesudah provider |
| Latensi end-to-end | Dilaporkan, tanpa target | Waktu total yang dirasakan pengguna; **jangan** mengurangi waktu provider lalu menyebut hasilnya sebagai pengalaman pengguna — tampilkan kedua metrik |
| Biaya per task berhasil | ≤ Rp500 (kurs saat ukur) | Total biaya variabel yang dapat diatribusikan ke task (model/provider dan layanan berbayar terkait) dibagi jumlah task berhasil; laporkan biaya tetap infrastruktur terpisah |
| Task success rate | ≥ 80% pada benchmark task internal | Satu task dinyatakan berhasil hanya bila acceptance criteria task terpenuhi; dinilai per kategori (Thread 08), dengan denominator dan pengecualian dilaporkan; angka agregat tidak menyembunyikan kegagalan kategori kritis |
| Setup awal | ≤ 15 menit oleh pengguna non-teknis | Uji usability Thread 06/08 |
| Uptime (self-hosted) | ≥ 99% per bulan, best effort | Monitoring Thread 08 |
| Aksesibilitas UI | WCAG 2.1 AA untuk alur utama | Audit Thread 06/08 |

Worksheet anggaran biaya (pemisahan biaya variabel vs tetap, plafon, alert, perilaku saat limit): `TEMPLATES.md` (T11).

Hasil riset Thread 01 (22 Nov 2026): pada tarif terverifikasi, Rp500/task sangat longgar untuk task chat kecil (Rp7–8 pada tier murah) tetapi ketat untuk task agen besar — hanya tier 0–2 yang lolos. Usulan riset: dua target (Rp500 untuk task standar + anggaran terpisah untuk task kompleks/flagship). Usulan ini BELUM DIPUTUSKAN — menunggu konfirmasi pemilik bersama jawaban discovery.

## Scope
Definisikan v0.1 sebagai minimum useful and safe product; v0.x untuk peningkatan tervalidasi; v1.0 untuk kapabilitas stabil. Cantumkan in-scope/out-of-scope.

### Draf scope v0.1 (menunggu jawaban Q1–Q5)
Setiap fitur draf diberi salah satu status: `must-have`, `should-have`, `later`, `excluded`. Fitur yang belum memiliki acceptance criteria dan owner tidak masuk komitmen v0.1.
- **In-scope (diusulkan, must-have):** chat/task execution satu agen; model gateway multi-provider + fallback; tools terkontrol dengan approval; memory sesi; scheduler dasar; Token Efficiency Engine; dashboard P0 (overview, chat, task status, biaya, approval queue, settings dasar); backup/export data.
- **Out-of-scope v0.1 (diusulkan, excluded/later):** multi-agent penuh (delegasi antar-agen); REA otomatis penuh (pipeline manual dulu); UI P2 (analytics lanjutan, manajemen memori mendalam); publikasi/distribusi massal.
- Draf ini dikonfirmasi atau diubah setelah jawaban discovery; perubahan dicatat di decision log.

## Prioritas dan metrik
Satu task benchmark harus memiliki input, konteks awal, kondisi lingkungan, expected outcome/acceptance criteria, aturan penilaian, dan klasifikasi dampak kesalahan. Task yang tidak dapat dinilai secara objektif diberi label `human-judged` dan dinilai dengan rubrik Thread 08. Jangan menghitung task yang dibatalkan oleh pengguna atau gagal karena dataset rusak sebagai kegagalan model tanpa menjelaskan pengecualiannya.
Gunakan MoSCoW/RICE. Ukur task success, quality score, biaya per task berhasil, latency median/p95, CPU/RAM, uptime, setup success, error rate, intervensi manual, dan hasil proposal REA.

## Deliverables
Product vision; persona/use case; user journey; PRD; requirement register; scope rilis; prioritization matrix; roadmap; success metrics; acceptance criteria.

## Kriteria selesai
PRD dapat dipakai engineering dan QA tanpa menebak maksud requirement; prioritas, batas scope, dan cara mengukur keberhasilan jelas.
