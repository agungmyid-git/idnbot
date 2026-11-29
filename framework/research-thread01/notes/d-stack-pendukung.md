# Thread 01 — Riset Trek (d): Datastore / Memory / Queue / Observability & Stack Pendukung

- **Proyek:** IDNBot (My Independent Bot)
- **Tanggal riset:** 23 November 2026 (WIB)
- **Tanggal akses sumber aktual:** 22–23 November 2026 (akses dilakukan 22 Nov 2026 pk. 23.17 WIB s.d. 23 Nov 2026 dini hari WIB)
- **Peneliti:** Trek (d) Thread 01
- **Dokumen acuan:** `~/workspace/idnbot-framework/v6/01-RESEARCH-AND-TECHNICAL-AUDIT.md` (standar label klaim & source registry), `~/workspace/idnbot-framework/v6/03-SYSTEM-ARCHITECTURE-AND-SECURITY.md` (prinsip modular/ringan, security baseline v0.1, ADR-001/002/005/006)
- **Konteks target:** Core ultralight — RAM idle ≤256 MB (proses Core saja, target sementara Thread 02); jalan di VPS kecil atau perangkat kecil (mis. STB); provider-agnostic; hemat biaya; effortless (minim operasi).

## Cara membaca laporan ini

- Setiap klaim faktual memakai label sesuai Thread 01: **Terverifikasi** (sumber primer + tanggal akses + lokasi bukti), **Parsial** (sebagian terverifikasi; bagian yang belum jelas disebut eksplisit), **Tidak tersedia** (sudah dicari di sumber primer dan tidak ditemukan; dicatat apa yang dicari dan di mana), **Belum terverifikasi** (sumber sekunder, belum dicek ke primer).
- Angka footprint/benchmark yang dikutip dari pihak ketiga selalu diberi label **Belum terverifikasi** dan dicantumkan kondisi pengukurannya bila diketahui. Angka-angka itu BUKAN hasil pengukuran IDNBot; baseline resmi harus diukur di sandbox Thread 01 dengan protokol di Thread 01 sebelum G1.
- Rekomendasi diberi label **[Analisis]** — interpretasi peneliti, bukan fakta vendor.
- Klaim lisensi dicantumkan tanggalnya karena cepat berubah. Ringkasan lisensi di sini bukan nasihat hukum.
- "Tidak ditemukan" berarti tidak ditemukan pada pencarian yang dilakukan untuk riset ini (browser.search + browser.open ke sumber primer/sekunder yang tercantum di registry), bukan bukti tidak ada.

## Profil deployment yang dipakai sebagai lensa evaluasi

**[Analisis]** Karena satu stack tidak cocok untuk semua target, evaluasi memakai dua profil:

| Profil | Deskripsi | Batasan |
|---|---|---|
| **Minimal / STB** | Satu perangkat kecil, satu pengguna/keluarga, tanpa operator khusus | Tanpa proses server tambahan bila memungkinkan; total footprint di luar Core seminimal mungkin; instalasi = salin binary + jalankan |
| **VPS standar** | VPS kecil (1–2 vCPU, 1–4 GB RAM), satu pengguna/keluarga | Boleh ada 1–3 layanan pendamping ringan bila manfaatnya jelas; tetap tanpa klaster |

Rekomendasi "utama" per kategori dipilih agar lolos profil Minimal/STB; "alternatif" dipilih untuk profil VPS standar atau kebutuhan skala lebih besar.

---

## A. Database / Penyimpanan Embedded

### A.1 SQLite (+ sqlite-vec)

**Fungsi & arsitektur.** Mesin basis data relasional SQL yang tertanam (embedded) di dalam proses aplikasi; seluruh basis data disimpan sebagai satu berkas lintas-platform; transaksi ACID; zero-configuration — tidak ada proses server, instalasi, atau administrasi. **Terverifikasi** — sqlite.org/about.html (diakses 22–23 Nov 2026): "Transactions are ACID even if interrupted by system crashes or power failures"; kode public domain. Satu penulis pada satu waktu (single-writer); pembaca dapat berjalan bersamaan, terutama dengan mode WAL. **Belum terverifikasi** (pengetahuan umum arsitektur SQLite; halaman WAL sqlite.org tidak dibuka pada riset ini — perlu cek primer bila keputusan bertumpu padanya).

**Lisensi.** Public domain — tanpa kewajiban atribusi, tanpa royalti, tanpa copyleft; boleh dipakai, dimodifikasi, dijual, didistribusikan untuk tujuan apa pun, komersial maupun non-komersial. **Terverifikasi** — sqlite.org/src/doc/tip/LICENSE.md dan sqlite.org/copyright.html (diakses 22–23 Nov 2026). Pengecualian: sebagian kecil skrip build non-public-domain berlisensi BSD-style, tetapi tidak masuk ke produk build (`sqlite3.c`), sehingga tidak ada kewajiban atribusi untuk memakai SQLite itu sendiri. **Terverifikasi** — halaman lisensi yang sama. Ekstensi enkripsi resmi (SEE) adalah produk komersial terpisah (US$2.000, lisensi perpetual) — **Terverifikasi** — sqlite.org/prosupport.html.

**Resource footprint.** Ukuran library umumnya <1 MB. **Terverifikasi** — sqlite.org/footprint.html (dibuka 22 Nov 2026; angka per 2023-07-04, dikompilasi `-Os`): gcc 10.2.1 di Raspberry Pi 4 64-bit ARM **590 KB**; clang 14.0.0 di Mac M1 **750 KB**; gcc di Ubuntu x64 **650 KB**. Tanpa dependensi eksternal; hanya butuh sebagian kecil fungsi pustaka standar C. **Terverifikasi** — dokumen yang sama + makalah PVLDB 2022 (SQLite: Past, Present, and Future). RAM runtime: dapat berjalan dengan heap sangat kecil (dokumen lama menyebut ~100 KiB heap minimum; konfigurasi default memakai lebih banyak untuk cache) — **Belum terverifikasi** untuk angka runtime modern; angka RAM idle spesifik versi 3.54.x **Tidak tersedia** (dicari di sqlite.org/footprint.html dan dokumentasi SQLite; yang dipublikasikan hanya ukuran library, bukan RAM idle).

**Kemudahan instalasi & operasi.** Effortless: tidak ada instalasi server; backup = salin berkas; tidak ada proses yang harus diawasi. Tersedia di hampir semua platform dan bahasa. **Terverifikasi** (sifat embedded, dari dokumentasi resmi).

**Dependensi kritis.** Tidak ada (library C mandiri; amalgamasi satu berkas C). **Terverifikasi** — sqlite.org.

**Komunitas & pemeliharaan.** Proyek sejak 2000-05-09; dikembangkan Hwaci; rilis stabil terbaru **3.54.1 (16 Oktober 2026)** — **Belum terverifikasi** (Wikipedia, diakses via pencarian 22 Nov 2026; halaman rilis sqlite.org tidak dibuka). Format berkas direkomendasikan Library of Congress AS untuk penyimpanan jangka panjang. **Belum terverifikasi** (Wikipedia).

**Keamanan.** Tidak ada autentikasi/autorisasi bawaan di level engine — keamanan berasal dari izin berkas OS dan dari aplikasi yang menggunakannya; tidak ada port jaringan (tidak ada permukaan serangan jaringan). Enkripsi at-rest bukan bawaan open-source (SEE berbayar; alternatif pihak ketiga seperti SQLCipher tidak dievaluasi di sini). **Parsial** — tidak adanya server/jaringan terverifikasi dari arsitektur embedded; detail SEE terverifikasi dari prosupport.html; SQLCipher tidak dicari.

**Jalur upgrade/migrasi.** Format berkas stabil dan kompatibel mundur lintas versi; migrasi skema via `ALTER TABLE`/pola migrasi aplikasi; ekspor mudah (`.dump`, berkas tunggal). **Belum terverifikasi** (pengetahuan umum; kebijakan kompatibilitas format tidak dibuka pada riset ini).

**Kemampuan offline/embedded.** Penuh: seluruhnya lokal, tanpa jaringan, berjalan di perangkat kecil (Raspberry Pi, STB, ponsel). **Terverifikasi** — arsitektur embedded + angka footprint ARM di atas.

**sqlite-vec (ekstensi vektor).** Ekstensi SQLite murni C tanpa dependensi, menyediakan tabel virtual `vec0` untuk vektor float/int8/biner di dalam berkas SQLite yang sama. Lisensi ganda **MIT OR Apache-2.0**. **Terverifikasi** — blog penulis (asg017/blog, posting rilis v0.1.0, 1 Agu 2024) dan berkas LICENSE-MIT/LICENSE-APACHE di repo. Hanya pencarian brute-force (exact k-NN); **tidak ada indeks ANN** (tanpa HNSW/IVF/kuantisasi) — **Terverifikasi** dari posting penulis ("currently focused on really fast brute-force vector search"). Status **pre-v1, "expect breaking changes"** — **Terverifikasi** (README repo). Rilis stabil terakhir **v0.1.9**; seri v0.1.10 masih alpha; push terakhir ke repo **18 Mei 2026** (aktivitas melambat); ~8,3 ribu star. **Belum terverifikasi** (hysenlabs.com, sinkronisasi data GitHub 21 Nov 2026). Binding tersedia untuk Python, Node, Ruby, Go (CGO dan non-CGO/WASM via ncruces), Rust. **Terverifikasi** (posting penulis). Implikasi: cocok untuk koleksi vektor kecil–menengah (ribuan–puluhan ribu vektor, tergantung dimensi dan toleransi latensi); skala besar butuh ANN khusus — angka ambang pastinya **Tidak tersedia** (perlu benchmark sandbox Thread 01).

### A.2 PostgreSQL (+ pgvector)

**Fungsi & arsitektur.** RDBMS objek-relasional client-server dengan ekstensibilitas luas (ekstensi, tipe kustom, fungsi, trigger); transaksi ACID penuh; konkurensi multi-pengguna; replikasi logis; `LISTEN/NOTIFY`. **Terverifikasi** — postgresql.org (pengumuman rilis 19, dibuka 22 Nov 2026).

**Lisensi.** **PostgreSQL License** — lisensi permisif mirip BSD, tersertifikasi OSI; boleh dipakai, disalin, dimodifikasi, didistribusikan untuk tujuan apa pun tanpa biaya dan tanpa perjanjian tertulis; satu-satunya kewajiban: pemberitahuan hak cipta tetap ada di semua salinan; tanpa copyleft, tanpa pembatasan pemakaian komersial/proprietary. **Terverifikasi** — postgresql.org/about/news/postgresql-19-released-3449/ (dibuka 22 Nov 2026, bagian Licence) dan wiki.postgresql.org/wiki/FAQ.

**Resource footprint.** Server mandiri dengan banyak proses (postmaster + backend per koneksi + background worker). Angka RAM idle resmi **Tidak tersedia** (dicari di postgresql.org dan dokumentasi; PostgreSQL tidak memublikasikan satu angka RAM idle — pemakaian bergantung pada `shared_buffers`, `work_mem`, jumlah koneksi, dan beban). Sebagai konteks sekunder: instalasi kecil umumnya dialokasikan ratusan MB–1 GB+ RAM untuk servernya — **Belum terverifikasi** (tidak ada satu sumber primer yang dikutip untuk angka ini; jangan dipakai sebagai dasar keputusan tanpa pengukuran). Jelas lebih berat dari SQLite dan memerlukan administrasi (VACUUM/autovacuum, backup, tuning).

**Kemudahan instalasi & operasi.** Tersedia sebagai paket di semua distro Linux besar, Docker image resmi, dan layanan managed. Operasi: butuh provisioning server, manajemen pengguna/role, backup (`pg_dump`/PITR), dan upgrade major berkala (pg_upgrade/dump-restore). Jauh lebih berat dari SQLite untuk satu perangkat kecil. **[Analisis]** — berdasarkan arsitektur client-server yang terverifikasi.

**Dependensi kritis.** Tidak ada dependensi runtime eksternal wajib selain pustaka sistem; ekstensi (mis. pgvector) perlu instalasi terpisah (paket PGDG, build dari source, atau image `pgvector/pgvector`).

**Komunitas & pemeliharaan.** Proyek sejak 1996 (akar Berkeley, 40+ tahun pengembangan); rilis mayor tahunan. **PostgreSQL 19 dirilis 19 November 2026** — **Terverifikasi** (pengumuman resmi postgresql.org, dibuka 22 Nov 2026). Fitur 19: `REPACK (CONCURRENTLY)`, ekstensi `pg_plan_advice`, replikasi logis tanpa restart, "read-your-writes" via `WAIT FOR LSN`, dukungan SNI server-side, peringatan kedaluwarsa password; autentikasi md5 deprecated sejak 18. **Terverifikasi** — sumber yang sama.

**Keamanan.** Model keamanan matang: autentikasi SCRAM (md5 deprecated), TLS, role-based access control, row-level security, audit via ekstensi; dukungan SNI di v19. **Terverifikasi** — pengumuman rilis 19 (SCRAM, SNI, peringatan md5); RLS/RBAC **Belum terverifikasi** (tidak dibuka pada riset ini).

**Jalur upgrade/migrasi.** Upgrade minor in-place; upgrade major via `pg_upgrade` atau dump/restore; kebijakan dukungan: tiap mayor didukung 5 tahun. **Belum terverifikasi** (tidak dibuka pada riset ini; perlu cek halaman versioning policy postgresql.org).

**Kemampuan offline/embedded.** Berjalan lokal penuh (self-host); bukan embedded — selalu proses server terpisah. Tidak ideal untuk STB RAM kecil. **[Analisis]**.

**pgvector (ekstensi vektor, dibahas juga di §B).** Menambah tipe `vector`, operator jarak, dan indeks ANN (HNSW, IVFFlat) ke PostgreSQL. Lisensi **PostgreSQL License** — **Parsial**: mayoritas sumber sekunder yang membaca repo menyatakan PostgreSQL License (federicocalo.dev, stackgems, controlplane briefing); satu sumber (TerminalSkills SKILL.md) menyatakan Apache-2.0 — konflik ini belum diselesaikan ke berkas LICENSE primer. Rilis terbaru **v0.8.7 (1 Oktober 2026)**; mendukung PostgreSQL 13+. **Belum terverifikasi** (beberapa sumber sekunder sepakat). v0.8.7 memperbaiki CVE-2026-103484 (overflow saat build indeks IVFFlat yang memungkinkan eksekusi kode sebagai server) — **Belum terverifikasi** (controlplane-com/templates briefing). Bila PostgreSQL dipakai, pgvector menghilangkan kebutuhan server vektor terpisah.

### A.3 Redis

**Fungsi & arsitektur.** In-memory data structure store: string, hash, list, set, sorted set, stream, JSON, time series, pencarian vektor (sejak Redis 8 modul-modul disatukan ke build utama). Dipakai sebagai cache, session store, message broker ringan (Pub/Sub, Streams), dan backend queue (mis. BullMQ). **Terverifikasi** — redis.io (halaman lisensi + blog pengumuman 8.6).

**Lisensi — PERHATIAN, berubah.** **Redis 8.x dan seterusnya memakai tri-license: RSALv2 (Redis Source Available License v2) ATAU SSPLv1 ATAU AGPLv3** — pengguna memilih satu. RSALv2 dan SSPLv1 **bukan** lisensi open source yang disetujui OSI; AGPLv3 adalah OSI-approved tetapi copyleft dengan klausa jaringan. Redis 7.2.x dan sebelumnya tetap BSD-3-Clause; Redis Community Edition 7.4.x–7.8.x memakai dual RSALv2/SSPLv1. **Terverifikasi** — redis.io/legal/licenses/ (diakses 22 Nov 2026). Perubahan lisensi Maret 2024 (dari BSD-3 ke RSALv2/SSPLv1 mulai 7.4) — **Terverifikasi** — redis.io + blog Azure. Implikasi distribusi: RSALv2 melarang komersialisasi/managed service yang bersaing dengan Redis; SSPLv1 mewajibkan publikasi source bila ditawarkan sebagai layanan; AGPLv3 mewajibkan publikasi source modifikasi bila dipakai lewat jaringan. **[Analisis]** — untuk proyek yang mungkin didistribusikan/ditawarkan sebagai layanan, tri-license ini adalah risiko yang harus dicatat di risk register; pemakaian internal murni (self-host, bukan layanan ke pihak ketiga) umumnya tidak terpengaruh menurut FAQ Redis sendiri — **Terverifikasi** (FAQ redis.io).

**Resource footprint.** Server in-memory: RAM sebanding dengan dataset + overhead; angka RAM idle resmi **Tidak tersedia** (dicari di redis.io; yang dipublikasikan adalah panduan sizing berdasarkan dataset, bukan angka idle tunggal). Biner server kecil (puluhan MB), tetapi sebagai layanan terpisah ia menambah satu proses yang harus diawasi. **Parsial**.

**Kemudahan instalasi & operasi.** Paket distro/Docker; konfigurasi sederhana untuk single-node; butuh perhatian pada persistensi (RDB/AOF), kebijakan eviksi (`maxmemory-policy` — untuk queue harus `noeviction`), dan backup. **Belum terverifikasi** (praktik umum; detail `noeviction` dikutip dari cloudparts BullMQ, sekunder).

**Dependensi kritis.** Tidak ada untuk server inti; klien tersedia di semua bahasa besar.

**Komunitas & pemeliharaan.** Rilis stabil terbaru **Redis 8.10.3 (26 Oktober 2026)**; 8.10 GA 29 Juli 2026; 8.8.4 dan 8.6.8 juga dirilis 26 Okt 2026 (patch keamanan). **Belum terverifikasi** (endoflife.date + redisvsmemcached.com + pkgsrc, ketiganya sepakat; release notes 8.8 dari raw.githubusercontent.com/redis/redis mengonfirmasi 8.8.4 pada 26 Okt 2026 — **Terverifikasi** untuk lini 8.8). Riwayat keamanan aktif: beberapa CVE diperbaiki pada rilis Oktober 2026 (mis. CVE-2026-62356). **Belum terverifikasi** (pkgsrc changelog).

**Keamanan.** ACL pengguna, autentikasi password, TLS; secara default bind localhost dan tanpa password pada instalasi dari source (mode protected). **Belum terverifikasi** (tidak dibuka pada riset ini; perlu cek dokumentasi keamanan redis.io bila dipakai).

**Jalur upgrade/migrasi.** Upgrade minor mudah; format RDB kompatibel antar minor; migrasi ke Valkey (fork BSD) didokumentasikan sebagai drop-in untuk banyak kasus. **Belum terverifikasi** (klaim drop-in Valkey dari sumber sekunder).

**Kemampuan offline/embedded.** Berjalan lokal penuh; bukan embedded — proses server terpisah; tidak ada mode in-process resmi. **[Analisis]**.

**Valkey (alternatif yang wajib dicatat).** Fork Linux Foundation dari Redis OSS 7.2.4, diumumkan 28 Maret 2024, tetap **BSD-3-Clause**; rilis terbaru **9.1.3 (26 Oktober 2026)**; menjadi engine default baru di ElastiCache dan Memorystore. **Belum terverifikasi** (redisvsmemcached.com + revisit.tech, keduanya sepakat). **[Analisis]** — bila IDNBot kelak butuh server key-value/queue yang kompatibel protokol Redis, Valkey adalah pilihan yang lebih aman dari sisi lisensi daripada Redis 8.x.

### A.4 DuckDB

**Fungsi & arsitektur.** Basis data analitis (OLAP) in-process: berjalan di dalam proses host (Python, Node, CLI, WASM), penyimpanan kolom, eksekusi tervektorisasi; membaca Parquet/CSV/JSON langsung; transaksi ACID di dalam proses penulis. **Belum terverifikasi** (codewithsql.com, yang menyatakan pengecekan ke duckdb.org 7 Nov 2026). BUKAN basis data OLTP: satu penulis per proses, dioptimalkan untuk query analitis, bukan transaksi konkuren banyak penulis. **Belum terverifikasi** (sumber yang sama + solodevstack).

**Lisensi.** **MIT** (permisif penuh); kekayaan intelektual dipegang DuckDB Foundation (nirlaba UE). **Belum terverifikasi** (beberapa sumber sekunder sepakat; berkas LICENSE repo tidak dibuka). Tidak ada enterprise edition dari engine-nya. **Belum terverifikasi** (FAQ duckdb.org menurut codewithsql).

**Resource footprint.** Embedded, tanpa server; pemakaian RAM sebanding dengan ukuran query (spill ke disk bila melebihi memori). Angka RAM idle resmi **Tidak tersedia** (tidak ditemukan pada pencarian; DuckDB tidak memublikasikan angka idle — RAM bergantung pada workload analitis). Ukuran biner: paket CLI/Python puluhan MB. **Belum terverifikasi** (tidak ada angka primer yang dikutip).

**Kemudahan instalasi & operasi.** Instalasi semudah pustaka (pip/npm/CLI); tanpa server. Cocok untuk analitik satu mesin. **Belum terverifikasi** (deskripsi vendor via sekunder).

**Dependensi kritis.** Tidak ada dependensi eksternal wajib (mesin C++ mandiri; ekstensi opsional). **Belum terverifikasi**.

**Komunitas & pemeliharaan.** Rilis **v2.0.0 LTS (21 Oktober 2026)**, didukung hingga setidaknya Oktober 2027; **v2.0.1 (20 November 2026)**. **Belum terverifikasi** (opentechhub + stackscape + codewithsql sepakat; release notes duckdb.org tidak dibuka). ~43 ribu star GitHub. **Belum terverifikasi**. Peristiwa tata kelola: DuckLabs (perusahaan di balik tim inti) bergabung ke AWS pada September 2026; proyek menyatakan tetap MIT di bawah DuckDB Foundation. **Belum terverifikasi** (codewithsql, merujuk pengumuman DuckLabs 26 Agu 2026). DuckDB 2.0 menambahkan protokol client-server "Quack". **Belum terverifikasi** (sumber yang sama).

**Keamanan.** Sebagai library in-process, keamanan = keamanan aplikasi host + izin berkas; tidak ada autentikasi bawaan. **Belum terverifikasi** (implikasi arsitektur; tidak ada klaim keamanan spesifik yang dicek).

**Jalur upgrade/migrasi.** Format penyimpanan berversi; rilis LTS 2.0 memberi jendela dukungan yang lebih jelas. **Belum terverifikasi**.

**Kemampuan offline/embedded.** Penuh (in-process, tanpa jaringan). **Belum terverifikasi** (deskripsi arsitektur vendor).

**Relevansi untuk IDNBot.** **[Analisis]** — DuckDB menjawab kebutuhan analitis (agregasi log/beacon, laporan), BUKAN kebutuhan sesi/task/config transaksional. Tidak direkomendasikan sebagai datastore utama; kandidat untuk alat analitik offline di masa depan (mis. mengolah beacon SQLite/Parquet tanpa server).

### Rekomendasi Kategori A **[Analisis]**

| Peran | Pilihan | Alasan utama | Trade-off |
|---|---|---|---|
| **Utama** | **SQLite** (+ WAL; sqlite-vec untuk vektor skala kecil) | Public domain; library <1 MB; nol proses/server; backup = salin berkas; jalan di STB; satu berkas menampung sesi, task, config, antrean, dan vektor | Single-writer; tanpa auth bawaan (andalkan izin berkas + aplikasi); tanpa enkripsi at-rest bawaan; sqlite-vec pre-v1 & brute-force saja |
| **Alternatif** | **PostgreSQL + pgvector** | Bila deployment membesar: multi-pengguna, konkurensi tulis, replikasi; pgvector menghilangkan server vektor terpisah; lisensi permisif | Server terpisah + administrasi + RAM ratusan MB; overkill untuk profil Minimal/STB; upgrade major berkala |

**Ditolak untuk v0.1:** Redis sebagai dependensi wajib (tri-license + proses terpisah + tidak embedded; bila kelak butuh, pakai **Valkey** BSD-3 sebagai pengganti); DuckDB sebagai datastore utama (OLAP, bukan OLTP).

**Keputusan yang dicatat untuk ADR-002 (Thread 03):** satu berkas SQLite sebagai system of record v0.1; PostgreSQL sebagai jalur naik (upgrade path) yang direncanakan, bukan default.

---

## B. Vector Store / Memory Layer

Catatan: kebutuhan IDNBot di sini ada dua lapis yang berbeda — (1) **vector store** (penyimpanan & pencarian embedding), dan (2) **memory layer** (logika mengekstrak, menyimpan, dan mengambil fakta/memori agen dari percakapan). Keduanya dievaluasi terpisah; sqlite-vec sudah dibahas di §A.1 dan dipakai sebagai pembanding.

### B.1 Qdrant

**Fungsi & arsitektur.** Vector database & search engine khusus, ditulis Rust; pencarian similarity (dense, sparse, multi-vector), filter payload terstruktur di dalam traversal HNSW (bukan post-filter), hybrid search (BM25 + RRF), kuantisasi (Scalar, Binary, Product, TurboQuant 4/8/16-bit); API REST + gRPC; Web UI bawaan; mode server (Docker) dan mode lokal/in-process pada klien untuk data kecil. **Belum terverifikasi** (aifoss.dev, motiontic, fmasi/mailrag — ketiganya konsisten; dokumentasi qdrant.tech tidak dibuka langsung).

**Lisensi.** **Apache-2.0** (permisif; ada grant paten; kewajiban: simpan pemberitahuan lisensi/hak cipta, catat perubahan pada berkas yang diubah). Self-hosted tanpa batas fitur/node/kursi. **Belum terverifikasi** (banyak sumber sekunder sepakat — selfhostmap, opentechhub, stackscape, motiontic; berkas LICENSE repo tidak dibuka).

**Resource footprint.** RAM terutama ditentukan jumlah vektor × dimensi; panduan capacity planning resmi memakai rumus: vektor × dimensi × 4 byte (float32) + graf HNSW + 52 byte/point untuk ID tracker + ~20% headroom. **Belum terverifikasi** (dikutip dari panduan resmi via primcast.ro + anaroq.com). Contoh hitungan dari panduan: 1 juta vektor 768-dimensi float32 ≈ **3,7 GB RAM** pada satu node (sekali simpan); kuantisasi 4-bit TurboQuant dapat menekan salinan di memori hingga ~0,72 GB untuk contoh yang sama. **Belum terverifikasi** (primcast.ro, memakai rumus panduan resmi). Estimasi minimum per node: **1 vCPU / 1 GB RAM / 5 GB disk** (Railway, merujuk dokumentasi Qdrant); minimum dev **2 GB RAM**, produksi **4 GB RAM** (aifoss.dev). **Belum terverifikasi** (sumber sekunder; halaman system requirements qdrant.tech tidak dibuka). Image Docker ~0,19 GiB (unpacked). **Belum terverifikasi** (anaroq.com). Benchmark independen (Geekflare, refresh 22 Nov 2026): memuat & mengindeks 100 ribu vektor OpenAI pada satu server cloud memakai **<1 GB** RAM untuk Qdrant (vs 755 MB Chroma, 2,6 GB Milvus). **Belum terverifikasi** (benchmark pihak ketiga, kondisi: satu cloud server, 100 ribu embedding, 1.000 pencarian).

**Kemudahan instalasi & operasi.** Satu kontainer Docker (`qdrant/qdrant`); tanpa dependensi layanan lain; snapshot/restore bawaan; klaster opsional (Raft) untuk HA. **Belum terverifikasi** (dokumentasi vendor via sekunder).

**Dependensi kritis.** Tidak ada layanan eksternal wajib; butuh disk POSIX (bukan NFS/S3) untuk storage. **Belum terverifikasi** (primcast.ro, merujuk installation guide Qdrant).

**Komunitas & pemeliharaan.** Rilis terbaru **v1.20.2 (16 November 2026)**; v1.20.0 (22 Oktober 2026) menambah BM25 tanpa sparse vector, code tokenizer, TurboQuant 16/8-bit. **Belum terverifikasi** (selfhostmap + opentechhub + stackscape + motiontic sepakat). ~35–36 ribu star GitHub; perusahaan Qdrant (Berlin) menggalang Series B US$50 juta pada 12 Maret 2026. **Belum terverifikasi** (motiontic). Rilis minor berkala, patch aktif.

**Keamanan.** API key (v1.17 menambah secondary API key untuk rotasi tanpa downtime + audit access logging); port metrik khusus; TLS; instalasi default menjawab di semua alamat jaringan (perlu bind/aturan firewall). Telemetri anonim **aktif secara default** pada image open-source (dapat dimatikan via `QDRANT__TELEMETRY_DISABLED=true` / `--disable-telemetry`). **Belum terverifikasi** (selfhostmap, merujuk dokumentasi resmi qdrant.tech/documentation/ops-configuration/usage-statistics + catatan rilis v1.17.0). **[Analisis]** — untuk IDNBot (privasi sebagai nilai jual), telemetri wajib dimatikan secara eksplisit pada konfigurasi default bila Qdrant dipakai.

**Jalur upgrade/migrasi.** Upgrade antar minor via ganti image + migrasi penyimpanan otomatis bila diperlukan; snapshot untuk backup; koleksi dapat diekspor. **Belum terverifikasi** (tidak ada detail upgrade yang dicek primer).

**Kemampuan offline/embedded.** Berjalan lokal penuh (self-host); bukan embedded — proses server terpisah; mode lokal/in-process tersedia di klien untuk data kecil (Python/JS/Rust). **Belum terverifikasi** (fmasi/mailrag issue #95).

### B.2 Chroma (ChromaDB)

**Fungsi & arsitektur.** Embedding database open-source (inti Rust + API Python/TypeScript/Go); pencarian vektor, full-text, filter metadata; multi-modal; mode embedded (di dalam aplikasi Python, penyimpanan SQLite/Parquet) atau server single-node/distributed. Hybrid search & sparse vector (BM25/SPLADE + RRF) tersedia di Search API yang dokumentasinya berada di bagian Cloud — dukungan self-host perlu dikonfirmasi. **Belum terverifikasi** (vdf.ai, 6 Okt 2026; geekflare).

**Lisensi.** **Apache-2.0**. **Belum terverifikasi** (banyak sumber sekunder sepakat; berkas LICENSE repo tidak dibuka).

**Resource footprint.** Minimum resmi **2 GB RAM** (selfhostmap, merujuk dokumentasi resmi). Panduan performa single-node menguji hingga ~7 juta embedding dengan aturan sizing ~0,245 juta embedding per GB RAM. **Belum terverifikasi** (vdf.ai, merujuk performance guide Chroma). Benchmark Geekflare (22 Nov 2026): idle **10 MB** (dari 4 GB), peak saat load+index 100 ribu vektor **755 MB** — paling hemat di antara yang diuji; pencarian median 5,6 ms. **Belum terverifikasi** (benchmark pihak ketiga, kondisi seperti §B.1). Mode embedded Python menambah beban runtime Python pada proses host (lihat §E).

**Kemudahan instalasi & operasi.** Embedded: `pip install chromadb`, tanpa server. Server: satu kontainer Docker. **Belum terverifikasi**.

**Dependensi kritis.** Mode embedded: runtime Python (+ dependensi paket `chromadb`, termasuk model embedding default bila dipakai). Server: mandiri. **Belum terverifikasi**.

**Komunitas & pemeliharaan.** Rilis stabil terakhir **1.5.9 (5 Mei 2026)** — tidak ada rilis stabil sejak Mei 2026, hanya dev build; commit tetap berjalan. **Belum terverifikasi** (geekflare + opentechhub + stackscape sepakat). **Konflik sumber:** satu situs perbandingan (mrpeppersdev.github.io) mencantumkan v1.6.0 (13 Okt 2026) — kemungkinan tag/pre-release atau dev build, belum terkonfirmasi sebagai rilis stabil; label **Parsial**. ~30 ribu star. **Sinyal risiko:** Chroma Cloud sedang ditutup (read-only mulai 22 Nov 2026, tanpa pembacaan setelah 22 Des 2026, tanpa paket Cloud baru) — **Belum terverifikasi** (mrpeppersdev; pengumuman resmi Chroma tidak dibuka). Perusahaan menyatakan database open-source tetap open source. **Belum terverifikasi** (geekflare).

**Keamanan.** **Server self-hosted tidak memiliki autentikasi bawaan sejak v1.0.0** — tanpa login/SSO; akses harus dibatasi di depan (bind 127.0.0.1 / jaringan privat / reverse proxy). **Belum terverifikasi** (selfhostmap merujuk docs server-env-vars repo + geekflare; keduanya sepakat). **[Analisis]** — ini pelanggaran langsung terhadap security baseline Thread 03 butir 1 bila port terekspos; Chroma server hanya boleh di-bind ke localhost.

**Jalur upgrade/migrasi.** Data tersimpan sebagai berkas SQLite/Parquet standar sehingga mudah dipindahkan; migrasi antar versi mengikuti catatan rilis. **Belum terverifikasi** (opentechhub).

**Kemampuan offline/embedded.** Mode embedded penuh (Python saja; JavaScript butuh server). **Belum terverifikasi** (geekflare).

### B.3 LanceDB

**Fungsi & arsitektur.** Embedded vector database / "multimodal lakehouse" di atas format kolom terbuka **Lance**: berjalan in-process (tanpa server/daemon), menyimpan vektor + metadata + blob multimodal (teks, gambar, video, audio) dalam satu tabel Lance berversi di disk lokal atau object storage (S3/GCS/Azure). Pencarian vektor (IVF-PQ, HNSW, RaBitQ), full-text BM25 (fuzzy/boolean/substring), hybrid (RRF), filter SQL. Klien Python, TypeScript/JavaScript, Rust. Mode server REST tersedia terpisah untuk akses multi-proses. **Belum terverifikasi** (lancedb.com + docs.rs + anchorterminal; klaim fitur dari vendor).

**Lisensi.** **Apache-2.0** untuk library OSS dan format Lance; LanceDB Enterprise (managed/BYOC) komersial. **Terverifikasi** — docs.rs/lancedb (header lisensi pada source: "Licensed under the Apache License, Version 2.0") + lancedb.com (halaman perbandingan vs Milvus, menyatakan Apache 2.0 untuk OSS).

**Resource footprint.** Sebagai library in-process, footprint = tambahan pada proses host (Rust core via binding); tidak ada proses server. Angka RAM idle/biner resmi **Tidak tersedia** (dicari di lancedb.com dan dokumentasi via pencarian; tidak ditemukan angka footprint resmi — perlu benchmark sandbox). **[Analisis]** — secara arsitektur ini kandidat embedded paling hemat kedua setelah sqlite-vec, karena tidak menambah proses.

**Kemudahan instalasi & operasi.** Instalasi = dependensi paket (`pip install lancedb` / npm `@lancedb/lancedb` / crate Rust); nol layanan untuk dioperasikan; tabel = direktori berkas (backup = salin direktori). **Belum terverifikasi** (klaim vendor via sekunder).

**Dependensi kritis.** Tidak ada layanan eksternal; butuh runtime bahasa host (Python 3.9+ / Node.js 22+ / Rust). **Belum terverifikasi** (TerminalSkills SKILL.md). **Tidak ada klien Go resmi** (Python/Rust/JS saja) — relevan bila Core ditulis Go. **Belum terverifikasi** (daftar klien pada sumber-sumber di atas tidak menyebut Go; perlu cek repo lancedb/lancedb bila keputusan bertumpu padanya).

**Komunitas & pemeliharaan.** Rilis terakhir **29 Oktober 2026** (nomor versi tidak tercatat pada sumber yang dikutip); ~12 ribu star GitHub; unduhan npm ~922 ribu/minggu, PyPI ~1,9 juta/minggu. **Belum terverifikasi** (anchorterminal, fakta diverifikasi 30 Sep 2026). Perusahaan: LanceDB Systems, Inc. **Belum terverifikasi**.

**Keamanan.** Library tanpa telemetri (dinyatakan pada ulasan: "no telemetry module in the library"); keamanan = keamanan aplikasi host + izin berkas/storage. Tanpa auth bawaan (tidak ada server). **Belum terverifikasi** (anchorterminal).

**Jalur upgrade/migrasi.** Format Lance terbuka dan dapat dibaca Spark/Ray/DuckDB/PyTorch; versioning tabel bawaan; migrasi antar versi library mengikuti catatan rilis. **Belum terverifikasi** (lancedb.com).

**Kemampuan offline/embedded.** Penuh: embedded default, disk lokal, tanpa jaringan. **Terverifikasi** (deskripsi vendor pada docs.rs + lancedb.com).

### B.4 pgvector (pembanding)

Lihat §A.2. Ringkas: ekstensi PostgreSQL, lisensi PostgreSQL License (**Parsial**, satu sumber konflik), v0.8.7 (1 Okt 2026), HNSW + IVFFlat, vektor dense/half/binary/sparse. Kekuatannya: vektor hidup berdampingan dengan data relasional + ACID penuh dalam satu sistem — tanpa layanan baru bila PostgreSQL sudah dipakai. Kelemahannya: mewarisi seluruh biaya operasi PostgreSQL; bukan pilihan embedded. Benchmark Geekflare: <1 GB saat mengindeks 100 ribu vektor (bersama Qdrant). **Belum terverifikasi**.

### B.5 mem0 (memory layer)

**Fungsi & arsitektur.** Memory layer untuk aplikasi/agen LLM: mengekstrak fakta atomik dari percakapan, mendeduplikasi terhadap riwayat, menyimpannya sebagai vektor (+ graf, dahulu), dan mengambil hanya fakta relevan untuk disuntikkan ke prompt — mengurangi overhead konteks/token. Skop memori: user, session, agent. Tersedia sebagai library Python + TypeScript, server FastAPI + dashboard, REST API, MCP server; 23+ integrasi framework (Referensi F, Referensi F, Referensi O, Referensi N, Referensi H, OpenAI Agents SDK, Google ADK, dll.). Vector store di belakangnya dapat dipilih (Qdrant, Chroma, pgvector, dll.). **Belum terverifikasi** (lucagattoni.github.io — dibaca langsung dari repo 30 Okt 2026; memoryatlas.dev; agentgid.com).

**Lisensi.** **Apache-2.0** untuk library open-source (LICENSE, pyproject.toml, README sepakat). **Belum terverifikasi** (lucagattoni membaca berkas LICENSE repo 2 Nov 2026; berkas tidak dibuka langsung pada riset ini). Layanan hosted (app.mem0.ai) memakai ketentuan terpisah. **Belum terverifikasi**.

**Resource footprint.** Library (bukan server wajib): footprint = tambahan pada proses host + biaya pemanggilan LLM untuk ekstraksi fakta + vector store yang dipilih. Angka RAM/biner resmi **Tidak tersedia** (tidak ditemukan pada pencarian; mem0 tidak memublikasikan angka footprint — biaya utamanya adalah token LLM, bukan RAM). Server FastAPI opsional menambah satu proses Python. **Belum terverifikasi**.

**Kemudahan instalasi & operasi.** `pip install mem0ai`; konfigurasi memilih LLM + embedder + vector store. Self-host "moderate" (perlu vector store + LLM). **Belum terverifikasi** (memoryatlas.dev).

**Dependensi kritis.** LLM (untuk ekstraksi/dedup fakta) + embedder + vector store. Tanpa ketiganya, mem0 tidak berfungsi. **Belum terverifikasi** (arsitektur produk).

**Komunitas & pemeliharaan.** Rilis terbaru Python **v2.2.1** dan TypeScript **ts-v3.3.1** (25 September 2026); ~69 ribu star GitHub; ~805 ribu unduhan npm+PyPI/minggu (pekan berakhir 20 Nov 2026). **Belum terverifikasi** (lucagattoni via GitHub API 2 Nov 2026 + agentgid, data 20–22 Nov 2026). Aktivitas: 127 commit ke `main` pada 4 Agu–2 Nov 2026; commit terakhir 30 Okt 2026 (per 2 Nov). **Belum terverifikasi** (lucagattoni).

**Peringatan open-core. [Analisis]** — Graph store **dihapus dari kode open-source pada 14 April 2026** (rilis Python 2.0.0 / TS 3.0.0) dan kini hanya ada di platform hosted; daftar fitur platform-only panjang. **Belum terverifikasi** (lucagattoni, merujuk dokumen migrasi & graph-memory repo). Ini pola open-core: fitur OSS dapat menyusut dari waktu ke waktu. Bila mem0 diadopsi, IDNBot harus mem-pin versi dan tidak bergantung pada fitur yang berisiko ditarik; atau membangun lapisan memori sendiri di atas vector store (build) dengan mem0 sebagai referensi desain.

**Keamanan.** Data memori (fakta pengguna) disimpan di vector store yang dipilih — keamanan mengikuti backend tersebut; tidak ada kontrol akses bawaan yang dievaluasi di sini. **Tidak tersedia** (tidak dicari secara khusus pada riset ini).

**Jalur upgrade/migrasi.** Rilis sangat sering (420 tag antara Jul 2023–Sep 2026); migrasi v1→v2 membawa perubahan besar (penghapusan graf). **Belum terverifikasi** (planml.com + lucagattoni).

**Kemampuan offline/embedded.** Dapat self-host dengan LLM/embedder lokal (mis. Ollama) — tetapi secara default dirancang memakai provider LLM cloud. **Belum terverifikasi** (dokumentasi mem0 tidak dibuka; klaim bersifat arsitektural).

### B.6 Zep (+ Graphiti)

**Status: TIDAK LAGI RELEVAN sebagai produk self-host.** Zep mengumumkan pada **2 April 2025** bahwa mereka **berhenti memelihara dan merilis Zep Community Edition**; kode tetap Apache-2.0 tanpa pembaruan/dukungan; repo `getzep/zep` kini berisi contoh & integrasi. Produknya kini **Zep Cloud** (hosted, harga Flex US$125/bulan untuk 50.000 kredit; tier gratis 10.000 kredit/bulan). **Belum terverifikasi** (threadlessai.com + runlocalai.co + harness-hub.org, ketiganya sepakat dan merujuk pengumuman Zep; pengumuman asli tidak dibuka). **Keputusan: REJECT** untuk IDNBot (tidak ada lagi produk self-host yang dipelihara; bergantung pada cloud berbayar bertentangan dengan prinsip mandiri/hemat biaya).

**Graphiti (pengganti OSS-nya).** Mesin temporal knowledge graph di balik Zep, tetap open-source **Apache-2.0**, dipelihara Zep; rilis terbaru **v0.31.2 (20 Oktober 2026)**; berjalan di atas graph database BYO (Neo4j, FalkorDB, Amazon Neptune); butuh LLM dengan structured output yang andal. **Belum terverifikasi** (harness-hub.org, dicek ke GitHub 22 Nov 2026; threadlessai.com). **[Analisis]** — Graphiti adalah kandidat riset lanjutan (Thread 07/REA) untuk memori graf temporal, BUKAN untuk v0.1: menambah dependensi graph database berat (Neo4j dkk.) yang bertentangan dengan target ultralight.

### Rekomendasi Kategori B **[Analisis]**

| Peran | Pilihan | Alasan utama | Trade-off |
|---|---|---|---|
| **Utama** | **sqlite-vec di dalam SQLite utama** (§A.1) | Nol proses tambahan; satu berkas untuk data + vektor; MIT/Apache-2.0; binding Go tersedia (CGO & non-CGO/WASM); cukup untuk memori agen skala kecil–menengah | Pre-v1 (breaking changes mungkin); brute-force saja (tanpa ANN) — latensi naik linear dengan jumlah vektor; perlu benchmark ambang skala di sandbox |
| **Alternatif** | **Qdrant** (server khusus) | ANN matang (HNSW + kuantisasi s.d. 32×), filter payload, hybrid search; Apache-2.0; komunitas besar & rilis aktif; mode lokal untuk data kecil | Proses server terpisah; minimum ~1–2 GB RAM (di luar anggaran profil Minimal/STB); telemetri default harus dimatikan; port default terbuka — wajib bind localhost + API key |

**Kandidat tertunda (bergantung keputusan bahasa Core):** **LanceDB** — pilihan embedded terbaik bila Core memakai Rust/Python (ANN + FTS + hybrid tanpa server); tidak dapat dipakai langsung bila Core Go (tanpa klien Go resmi). **mem0** — lapisan opsional (integrate) bila butuh ekstraksi fakta otomatis; pin versi & waspadai penyusutan fitur OSS (graf sudah ditarik Apr 2026). **pgvector** — otomatis menjadi pilihan bila stack pindah ke PostgreSQL (§A.2).
**Ditolak:** **Zep** (Community Edition tidak dipelihara sejak Apr 2025; kini cloud-only berbayar); **Chroma sebagai server** (tanpa autentikasi bawaan + tidak ada rilis stabil sejak Mei 2026 + Chroma Cloud ditutup — sinyal pemeliharaan melemah; mode embedded Python tetap layak dipertimbangkan bila Core Python, dengan catatan yang sama).

---

## C. Queue / Scheduler

Kebutuhan IDNBot: (1) job queue yang tahan restart (task terjadwal, retry, delayed job), (2) scheduler (cron-like: pengingat, pantauan berkala, REA), (3) — di masa depan — bus antar-proses/antar-agen. Dievaluasi dari yang paling ringan ke yang paling berat.

### C.1 systemd timer / cron (baseline tanpa dependensi)

**Fungsi & arsitektur.** Penjadwal tingkat OS: cron (daemon `cron`/`crond`, format crontab) dan systemd timer (unit `.timer` yang memicu unit `.service`, dengan kalender `OnCalendar`, `Persistent=true` untuk mengejar jadwal yang terlewat saat mati, akurasi, jitter acak, dan integrasi journald). systemd juga menyediakan service manager (restart otomatis, batas resource via cgroup, isolasi sandbox per-unit: `ProtectSystem`, `PrivateTmp`, `NoNewPrivileges`, dll.). **Belum terverifikasi** (dokumentasi systemd via sumber sekunder; man page tidak dibuka pada riset ini).

**Lisensi.** systemd: **GNU LGPL 2.1+** (sebagian komponen GPL-2.0). **Belum terverifikasi** (Wikipedia via wiki-gateway + fosslinux + opensourcedrop sepakat). cron: implementasi bervariasi menurut distro (cronie, ISC cron, dll.) — lisensi spesifik **Tidak tersedia** (tidak dicari; implementasi bergantung distro target). Keduanya sudah termasuk di OS — tidak ada kewajiban distribusi baru bagi IDNBot (IDNBot hanya mengirim berkas unit/timer, bukan systemd itu sendiri). **[Analisis]**.

**Resource footprint.** Nol proses tambahan (systemd PID 1 dan cron sudah berjalan di OS target); timer sendiri tidak memakai RAM saat idle. **Terverifikasi** secara arsitektural (bagian dari OS). Kekurangan: bukan job queue — tidak ada antrean persisten, retry terstruktur, atau status job; hanya pemicu waktu. Pekerjaan yang gagal di tengah jalan harus ditangani aplikasi sendiri (mis. status di SQLite). **[Analisis]**.

**Kemudahan instalasi & operasi.** Paling effortless: kirim 2 berkas unit (`.service` + `.timer`), `systemctl enable --now`. Log otomatis ke journald (`journalctl -u`). **Belum terverifikasi** (praktik standar systemd).

**Dependensi kritis.** Distro Linux berbasis systemd (hampir semua distro server modern; pengecualian: Alpine/OpenRC, Devuan, dll.). STB dengan OS non-systemd butuh fallback cron. **[Analisis]** — target platform (Q5 framework) menentukan; bila STB target memakai OpenWrt/Alpine, systemd timer tidak tersedia dan cron menjadi baseline.

**Komunitas & pemeliharaan.** systemd aktif dikembangkan (versi 252–257 tercakup pada referensi 2025; rilis terbaru spesifik **Tidak tersedia** — tidak dicari karena systemd adalah komponen OS, bukan dependensi yang dipilih IDNBot). **Tidak tersedia** (sengaja tidak dicari; versi mengikuti distro).

**Keamanan.** Unit systemd mendukung hardening ekstensif (cgroup limits, namespace, capability drop, `DynamicUser`); timer tidak membuka port. **Belum terverifikasi** (dokumentasi systemd tidak dibuka).

**Jalur upgrade/migrasi.** Mengikuti OS; unit file stabil antar versi systemd modern. Migrasi cron→timer atau sebaliknya bersifat mekanis. **[Analisis]**.

**Kemampuan offline/embedded.** Penuh (bagian OS). **Terverifikasi** secara arsitektural.

### C.2 NATS (JetStream)

**Fungsi & arsitektur.** Sistem messaging pub/sub + request-reply yang ringan; **JetStream** (stabil sejak NATS 2.3) menambah persistence (stream = log append-only), consumer tahan restart, at-least-once (dengan jendela deduplikasi untuk exactly-once), serta KV store dan Object store bawaan. Mendukung MQTT, leafnode, clustering Raft (untuk JetStream), dan 40+ klien bahasa. **Terverifikasi** sebagian — docs.nats.io (siklus rilis, di bawah); detail JetStream **Belum terverifikasi** (rabbitmqpro + cosmonic skill + ecn-apps).

**Lisensi.** **Apache-2.0**; proyek CNCF (graduated). **Belum terverifikasi** (assemblyline + edgewisely + threads/opensourcedex sepakat; berkas LICENSE repo tidak dibuka). **Peristiwa tata kelola 2025:** pada April 2025 Synadia (vendor utama) berupaya menarik NATS dari CNCF dan me-relicense server ke BSL; pada **1 Mei 2025** CNCF dan Synadia mengumumkan resolusi bersama — NATS tetap di CNCF di bawah Apache 2.0. **Belum terverifikasi** (edgewisely + redisson.pro). **[Analisis]** — episode ini menandai risiko tata kelola single-vendor yang perlu dicatat di risk register, meski hasilnya menguntungkan open source.

**Resource footprint.** Satu biner Go statis **~20 MB**; tanpa runtime eksternal. **Belum terverifikasi** (rabbitmqpro + cosmonic + ecn-apps sepakat). RAM idle **~140 MiB** (JetStream FileStore) pada benchmark pihak ketiga (klaster 3× i4i.2xlarge, RF=3, TLS 1.3). **Belum terverifikasi** (ecn-apps.com, Nov 2026 — kondisi klaster, bukan single-node STB; angka single-node kemungkinan lebih kecil tetapi **Tidak tersedia** pada pencarian ini). **[Analisis]** — 140 MiB adalah angka terbesar kedua setelah manfaatnya; untuk profil Minimal/STB, NATS hanya dibenarkan bila pub/sub antar-proses benar-benar dibutuhkan.

**Kemudahan instalasi & operasi.** Satu biner + satu berkas konfigurasi; JetStream aktif dengan blok `jetstream {}` atau flag `--jetstream`; clustering trivial (menurut vendor/komunitas). **Belum terverifikasi**.

**Dependensi kritis.** Tidak ada (biner mandiri). **Belum terverifikasi**.

**Komunitas & pemeliharaan.** Rilis terbaru **v2.15.3 (11 November 2026)**; lini 2.15 dirilis 17 Sep 2026 (status Latest), 2.14 (30 Apr 2026) Maintained, 2.13 dilewati, 2.12/2.11 EOL. Minor baru ~setiap 6 bulan; dua lini terakhir mendapat patch paralel. **Terverifikasi** — docs.nats.io/release-notes/ (dibuka 22 Nov 2026) untuk status lini; v2.15.3 **Belum terverifikasi** (newreleases.io, cermin GitHub). ~21 ribu star GitHub. **Belum terverifikasi** (assemblyline). Riwayat keamanan aktif: v2.12.6 memperbaiki CVE-2026-33216/33217/33215 (MQTT) dan CVE-2026-33246 (leafnode/service import); kerentanan memory exhaustion MQTT via CONNECT tidak lengkap dilaporkan Nov 2026 (perbaiki ke 2.14.3/2.12.12 sesuai lini). **Belum terverifikasi** (changelog GitHub via pencarian + Threads @yourgenlab).

**Keamanan.** Token, username/password (bcrypt), TLS, NKey/JWT auth, authorization per-subject; JetStream mendukung enkripsi at-rest (dengan kunci). **Belum terverifikasi** (cosmonic skill menyebut token/user-pass/bcrypt; detail JWT/enkripsi tidak dibuka pada riset ini).

**Jalur upgrade/migrasi.** Panduan upgrade per minor (breaking changes, perilaku operasional baru, langkah downgrade) diterbitkan di dokumentasi; patch release tidak butuh panduan. **Terverifikasi** — docs.nats.io/release-notes/.

**Kemampuan offline/embedded.** Berjalan lokal penuh; dapat di-embed sebagai library Go di dalam aplikasi (server dapat dijalankan in-process via paket Go `nats-server`) — **Belum terverifikasi** (klaim umum komunitas; dokumentasi embedding tidak dibuka). Berjalan di Raspberry Pi. **Belum terverifikasi** (cosmonic skill).

### C.3 RabbitMQ

**Fungsi & arsitektur.** Message broker matang (Erlang/OTP): exchange/queue/binding AMQP 0-9-1, AMQP 1.0, MQTT, STOMP, Streams (log replayable); quorum queue (Raft) sebagai default yang direkomendasikan; classic mirrored queue dihapus di 4.0; metadata kini Khepri (Mnesia dihapus di 4.3). At-least-once dengan ack; TTL, dead-letter exchange, delivery limit (default 20 pada quorum queue). **Belum terverifikasi** (kb.ekarisky.com + cloudparts.dev).

**Lisensi.** **MPL 2.0** (server + plugin tier-1; sebagian skrip OCF Apache 2.0; klien punya lisensi masing-masing, mis. .NET dual MPL 2.0/Apache 2.0). MPL 2.0 adalah weak copyleft tingkat berkas: bila mendistribusikan salinan (diubah atau tidak), berkas-berkas berlisensi MPL beserta perubahannya harus dirilis sebagai source di bawah MPL; kode pada berkas sendiri yang terpisah boleh memakai lisensi lain; tidak ada klausa jaringan. **Belum terverifikasi** (kb.ekarisky + primcast.ro; ringkasan lisensi, bukan nasihat hukum).

**Resource footprint.** Pedoman deployment resmi: **minimum 4 CPU core dan 4 GiB RAM per node produksi**; watermark memori default 60% (publisher diblok saat terlampaui). **Belum terverifikasi** (kb.ekarisky + primcast.ro, keduanya merujuk deployment guidelines/checklist RabbitMQ). Biner + runtime Erlang ~150–250 MB. **Belum terverifikasi** (rabbitmqpro). **[Analisis]** — footprint ini saja sudah mendiskualifikasi RabbitMQ untuk profil Minimal/STB dan nyaris untuk VPS kecil.

**Kemudahan instalasi & operasi.** Paket apt/RPM resmi, Docker image komunitas, management UI bawaan; tetapi operasi mencakup clustering, alarm memori/disk, dan upgrade Erlang. **Belum terverifikasi**.

**Dependensi kritis.** Runtime **Erlang/OTP** (4.3.6 butuh Erlang 27.0+, mendukung s.d. 28.x; 4.4.0 mendukung s.d. 29.x). **Belum terverifikasi** (kb.ekarisky + primcast.ro).

**Komunitas & pemeliharaan.** Rilis terbaru **4.4.0 (20 Oktober 2026)**; 4.3.6 (16 Sep 2026); 4.2.10 (17 Agu 2026). Minor baru ~setiap 6 bulan. **Belum terverifikasi** (primcast.ro untuk 4.4.0; kb.ekarisky untuk 4.3.6). Sejak 1 Juni 2024 Broadcom membatasi dukungan komunitas (issue GitHub, diskusi, patch release publik) hanya untuk **seri minor terbaru** dan hanya bagi kontributor reguler/pelapor detail — dukungan jangka panjang butuh lisensi komersial. **Belum terverifikasi** (kb.ekarisky, merujuk COMMUNITY_SUPPORT.md). Gelombang advisory keamanan besar 2026 (~90 advisory GitHub Mei–Sep 2026) menuntut patch agresif. **Belum terverifikasi** (kb.ekarisky).

**Keamanan.** Auth pengguna, TLS, virtual host, ACL per-resource; manajemen port 25672 antar-node tidak boleh terekspos publik. **Belum terverifikasi** (primcast.ro).

**Jalur upgrade/migrasi.** Rolling upgrade 4.4.0 hanya dari 4.2.x/4.3.x. **Belum terverifikasi** (primcast.ro).

**Kemampuan offline/embedded.** Berjalan lokal penuh; bukan embedded — server Erlang terpisah. **[Analisis]**.

**Keputusan: REJECT untuk v0.1** — footprint produksi minimum (4 GB RAM) + runtime Erlang + dukungan komunitas yang dibatasi tidak sepadan untuk kebutuhan antrean satu node IDNBot.

### C.4 BullMQ

**Fungsi & arsitektur.** Library job queue (bukan server): objek `Queue`/`Worker` di dalam proses aplikasi; job persisten di backend; prioritas, delayed/repeatable job, retry, rate limit, parent-child dependency, concurrency, crash recovery. Native Node.js/Bun (TypeScript); port Python, Elixir, .NET, Rust (berbagi antrean yang sama); klien PHP hanya dapat menambah job. **Belum terverifikasi** (cloudparts.dev + pkgpulse.com + shipgarden.com).

**Lisensi.** Core **MIT** (gratis). **BullMQ Pro** komersial (groups, batches, observables): US$1.395/tahun atau US$139/bulan per deployment (<100 karyawan). **Belum terverifikasi** (cloudparts.dev, dicek Okt 2026; npm registry mengonfirmasi MIT pada metadata paket).

**Resource footprint.** Library — footprint = tambahan pada proses host + backend (Redis/Valkey atau PostgreSQL). Angka tambahan RAM library **Tidak tersedia** (tidak ditemukan pada pencarian; BullMQ tidak memublikasikan angka footprint library). Backend Redis/Valkey menambah satu proses server (lihat §A.3); backend PostgreSQL (sejak v6) memakai DB yang sudah ada. **Belum terverifikasi** (cloudparts).

**Kemudahan instalasi & operasi.** `npm install bullmq`; perlu menjalankan backend; Redis wajib `maxmemory-policy noeviction` (kebijakan eviksi gaya cache merusak antrean; ElastiCache Serverless tidak dapat diset demikian). **Belum terverifikasi** (cloudparts.dev). Dashboard: Bull Board (komunitas) atau hosted dashboard Taskforce.sh. **Belum terverifikasi**.

**Dependensi kritis.** Backend **Redis 6.2+** (atau kompatibel: Valkey, Dragonfly — ketiganya diuji di CI) atau **PostgreSQL 13+** sejak v6.0 (Juli 2026; backend Postgres memakai LISTEN/NOTIFY, throughput ~1,5–2× lebih rendah dari Redis menurut dokumentasi). **Belum terverifikasi** (cloudparts.dev).

**Komunitas & pemeliharaan.** Rilis terbaru **v6.5.3 (31 Oktober 2026)**; ~9.566 star GitHub. **Belum terverifikasi** (pkgpulse.com, dicek 1 Nov 2026 via GitHub latest endpoint + npm). Dikembangkan Taskforce.sh (BullForce Labs AB); pembuatnya Manuel Astudillo (juga penulis Bull). **Belum terverifikasi** (cloudparts.dev).

**Keamanan.** Keamanan mengikuti backend (auth Redis/PostgreSQL + keamanan jaringan); BullMQ sendiri tidak menambah lapisan auth. **Belum terverifikasi** (implikasi arsitektur).

**Jalur upgrade/migrasi.** v6 memperkenalkan backend pluggable; migrasi Redis→Postgres memakai API yang sama. **Belum terverifikasi** (cloudparts.dev).

**Kemampuan offline/embedded.** Berjalan lokal penuh selama backend lokal; library in-process (bukan server). **Belum terverifikasi**.

**Relevansi untuk IDNBot.** **[Analisis]** — hanya relevan bila Core memakai Node.js/Bun (atau Python via port) DAN sudah menjalankan Redis/Valkey atau PostgreSQL. Bila Core Go + SQLite, BullMQ bukan pilihan (tanpa klien Go resmi).

### C.5 River (DB-backed queue) — + pgmq sebagai catatan

**Fungsi & arsitektur.** Library job queue transaksional di atas **PostgreSQL atau SQLite**: enqueue dalam transaksi yang sama dengan data aplikasi; retry otomatis (default 25 percobaan, backoff `attempts^4`), scheduling, unique job, web UI terpisah (riverui, MPL-2.0). Library berjalan di dalam proses aplikasi (Go utama; klien Ruby, Rust, TypeScript; Python hanya insert). **Belum terverifikasi** (ecosyste.ms README + docs.queueflow.dev + appstackbuilder.com). Dukungan **SQLite masih eksperimental** (perbandingan QueueFlow). **Belum terverifikasi** (docs.queueflow.dev).

**Lisensi.** **MPL-2.0** (weak copyleft tingkat berkas — kewajiban seperti §C.3). **River Pro** berbayar (US$125/bulan): workflow DAG, sequences, batching, global concurrency limit, dead-letter queue, encrypted job. **Belum terverifikasi** (ecosyste.ms metadata GitHub + appstackbuilder + Interlock research).

**Resource footprint.** Library in-process: tanpa proses tambahan; beban = beban DB yang sudah ada. Angka RAM tambahan **Tidak tersedia** (tidak ditemukan pada pencarian). **[Analisis]** — pola DB-backed queue adalah pola paling hemat untuk IDNBot karena memakai SQLite yang sudah ada.

**Kemudahan instalasi & operasi.** Dependensi Go module + migrasi skema SQL; tanpa layanan baru; UI opsional sebagai biner terpisah. **Belum terverifikasi**.

**Dependensi kritis.** PostgreSQL (matang) atau SQLite (eksperimental); pekerja utama Go. **Belum terverifikasi**.

**Komunitas & pemeliharaan.** Rilis **v0.47.0 (31 Agustus 2026)**; push terakhir 18 Oktober 2026; ~5,8 ribu star. **Belum terverifikasi** (Interlock research, dicek 13 Sep 2026 dari LICENSE + CHANGELOG repo; ecosyste.ms). Versi masih 0.x (API dapat berubah). **Belum terverifikasi**.

**Keamanan.** Keamanan mengikuti DB (auth PostgreSQL / izin berkas SQLite); job terenkripsi hanya di Pro. **Belum terverifikasi**.

**Jalur upgrade/migrasi.** Migrasi skema berversi mengikuti rilis; data job = tabel SQL biasa (mudah diekspor). **Belum terverifikasi**.

**Kemampuan offline/embedded.** Penuh (library + DB lokal). **Belum terverifikasi**.

**pgmq (catatan).** Ekstensi antrean ringan di PostgreSQL (mirip SQS), lisensi PostgreSQL License, v1.13.0 (7 Sep 2026). **Belum terverifikasi** (Interlock research). Hanya primitif antrean (tanpa scheduler/retry terstruktur River) — kandidat bila stack memakai PostgreSQL dan hanya butuh antrean sederhana. **[Analisis]**.

### Rekomendasi Kategori C **[Analisis]**

| Peran | Pilihan | Alasan utama | Trade-off |
|---|---|---|---|
| **Utama** | **Antrean berbasis SQLite di dalam Core (pola River) + scheduler in-process + systemd timer/cron sebagai pemicu** | Nol proses/layanan tambahan; job persisten & transaksional bersama data; timer OS menangani jadwal saat Core mati; total footprint tambahan ≈ 0 | Perlu dibangun sendiri (build) atau memakai River bila Core Go — dukungan SQLite River masih eksperimental; tanpa UI antrean bawaan; throughput terbatas pada satu penulis SQLite (cukup untuk skala satu pengguna) |
| **Alternatif** | **NATS JetStream** | Bila butuh pub/sub antar-proses, multi-agent, atau KV/Object store; satu biner ~20 MB, Apache-2.0, CNCF; JetStream tahan restart | +~140 MiB RAM idle (di luar anggaran profil Minimal); risiko tata kelola single-vendor (episode 2025); satu layanan lagi untuk dioperasikan |

**Ditolak untuk v0.1:** RabbitMQ (min 4 GB RAM produksi + Erlang + dukungan komunitas dibatasi); BullMQ sebagai default (butuh Node/Bun + Redis/PostgreSQL — tidak cocok dengan stack Go+SQLite; tetap kandidat bila Core Node/Bun). **River** adalah referensi desain pola antrean dan kandidat adopsi langsung bila dukungan SQLite-nya matang atau bila stack pindah ke PostgreSQL.

---

## D. Observability (Log / Metrics / Tracing / Error Tracking)

Kebutuhan IDNBot (Thread 03: logs/metrics/tracing + audit): log terstruktur dengan correlation ID; metrik operasional (task, token/biaya, latensi, error); tracing antar-komponen bila multi-proses; error tracking; semuanya dengan redaksi secret (security baseline butir 3 & 9). Prinsip: instrumentasi wajib sejak v0.1; backend berat bersifat opsional.

### D.1 Structured logging (pustaka per bahasa)

**Fungsi & arsitektur.** Log sebagai event ber-field (key-value) yang dirender JSON satu baris per event — dapat dicari, difilter, dan diagregasi mesin; konteks (request ID, trace ID, user) merambat lewat context. Pola umum per ekosistem: **Go** — `log/slog` (stdlib sejak Go 1.21) sebagai API, dengan handler `TextHandler`/`JSONHandler`/`MultiHandler` (Go 1.26) / `DiscardHandler` (Go 1.24); backend cepat: `zap` (uber-go, ~24,7 ribu star) atau `zerolog` (rs, ~12,5 ribu star) dapat duduk di belakang API slog. **Rust** — facade `log` atau `tracing` (+ `tracing-subscriber`, lapisan `fmt` untuk dev, `json` untuk prod; `tracing` ~6,9 ribu star). **Python** — stdlib `logging` + `structlog` (~5 ribu star) atau `loguru` (~24,1 ribu star). **Node.js/TypeScript** — `pino` (~18,2 ribu star, cepat) atau `winston`. **Belum terverifikasi** (goodgithub.com, riset 9 Okt 2026; irurueta.com, dicek dengan Go 1.27.2 pada 18 Okt 2026; aicassindra.com).

**Lisensi.** `log/slog` mengikuti lisensi Go (BSD-3-Clause); `tracing`/`tracing-subscriber` MIT; `structlog` MIT/Apache-2.0; `pino` MIT; `zap`/`zerolog` MIT. **Belum terverifikasi** (lisensi pustaka umum; tidak ada berkas LICENSE yang dibuka pada riset ini — perlu cek per pustaka bila keputusan bertumpu padanya; semuanya dikenal permisif).

**Resource footprint.** Library in-process; overhead per log call kecil (alokasi buffer, formatting JSON); tanpa proses tambahan. Angka spesifik **Tidak tersedia** (tidak ditemukan benchmark resmi per pustaka pada pencarian ini; pemilihan sebaiknya berdasar kriteria lalu diukur sendiri — sesuai saran aicassindra.com). **[Analisis]** — untuk Core Go, `log/slog` stdlib adalah pilihan default (nol dependensi, API stabil, dapat diganti backend-nya bila profiling menunjukkan biaya berlebih).

**Keamanan (krusial untuk IDNBot).** Handler pembungkus (wrapping handler) dapat meredaksi field sensitif dan menempelkan trace ID/span ID dari context OpenTelemetry. **Belum terverifikasi** (irurueta.com). Aturan Thread 03: jangan menulis secret atau konten pribadi lengkap ke log; audit mencatat actor/aksi/target/waktu/hasil/correlation ID tanpa secret/chain-of-thought privat.

**Jalur upgrade/migrasi.** Format JSON-lines adalah standar de-facto; log dapat dikirim ke backend apa pun (Loki, file, journald, OTel Collector) tanpa mengubah kode aplikasi bila memakai facade. **[Analisis]**.

**Kemampuan offline/embedded.** Penuh (in-process; output ke stdout/berkas/journald). **Terverifikasi** secara arsitektural.

### D.2 OpenTelemetry (OTel)

**Fungsi & arsitektur.** Standar vendor-netral CNCF untuk telemetri: API + SDK per bahasa, protokol OTLP, semantic conventions, dan **Collector** (pipeline stateless: Receiver → Processor → Exporter) yang meneruskan traces/metrics/logs ke backend pilihan. Signal traces, metrics, logs, baggage berstatus Stable; profiles Alpha (public alpha 26 Mar 2026). **Belum terverifikasi** (kb.ekarisky.com, dibaca dari source opentelemetry.io 25 Sep 2026).

**Lisensi.** **Apache-2.0**; IP dipegang CNCF/Linux Foundation. **Belum terverifikasi** (kb.ekarisky + opentechhub + stackscape sepakat). Risiko relicensing praktis tidak ada (proyek foundation multi-vendor). **[Analisis]**.

**Resource footprint.** SDK: tambahan kecil pada proses aplikasi (sampling menentukan biaya). Collector: biner Go terpisah; angka RAM idle resmi **Tidak tersedia** (dicari via pencarian; tidak ditemukan angka idle resmi — Collector adalah pipeline stateless yang RAM-nya bergantung pada volume/batch). **[Analisis]** — untuk v0.1, pakai SDK saja (ekspor langsung OTLP ke backend/file) tanpa Collector; Collector ditambahkan bila ada banyak sumber telemetri.

**Kemudahan instalasi & operasi.** SDK = dependensi pustaka; Collector = biner/kontainer/Helm chart dengan berkas konfigurasi; kompleksitas dinilai tinggi (4/5) untuk deployment terdistribusi (agent per-node + gateway + backend terpisah). **Belum terverifikasi** (opentechhub.io). Rilis Collector tiap ~2 minggu, **tanpa LTS**; perubahan konfigurasi antar rilis (mis. rename `queue_batch` di v0.162) menuntut pin versi + validasi. **Belum terverifikasi** (kb.ekarisky + stackscape).

**Dependensi kritis.** Backend penyimpanan/visualisasi terpisah (OTel bukan dashboard — hanya standar + pipeline). **Belum terverifikasi** (opentechhub.io).

**Komunitas & pemeliharaan.** **CNCF Graduated (11 Mei 2026, diumumkan 21 Mei 2026)**. Spesifikasi v1.61.0 (14 Sep 2026); **Collector v0.165.0 (6 November 2026)**; Operator v0.161.0. **Belum terverifikasi** (kb.ekarisky + opentechhub + stackscape). Collector 1.0 belum rilis (core API v1.x, biner & komponen masih v0.x). **Belum terverifikasi** (kb.ekarisky).

**Keamanan.** OTLP mendukung TLS + autentikasi via header; Collector stateless (tidak menyimpan data). **Belum terverifikasi** (tidak dibuka pada riset ini; perlu cek dokumentasi keamanan OTel bila dipakai lintas jaringan).

**Jalur upgrade/migrasi.** Standar stabil (OTLP/semconv); migrasi antar backend tanpa ubah instrumentasi — inilah nilai utama OTel (menghindari vendor lock-in). **Belum terverifikasi** (klaim arsitektur proyek).

**Kemampuan offline/embedded.** Penuh secara lokal (SDK + Collector self-host); tanpa ketergantungan cloud. **Belum terverifikasi**.

### D.3 Prometheus + Grafana

**Prometheus — fungsi & arsitektur.** Sistem monitoring & alerting: scrape endpoint HTTP yang mengekspos metrik numerik, simpan di TSDB lokal bawaan, kueri dengan PromQL, evaluasi rule alert, kirim ke Alertmanager. Satu biner Go tanpa dependensi eksternal; retensi lokal single-node (bukan cluster/replikasi); retensi long-term butuh remote storage (Thanos/Mimir/VictoriaMetrics). Mendukung ingest OTLP sejak 3.0. **Belum terverifikasi** (stackscape.org + basekick.net).

**Prometheus — lisensi.** **Apache-2.0**; proyek CNCF graduated. **Belum terverifikasi** (stackscape + Arch Linux package metadata + thelinuxclub sepakat).

**Prometheus — footprint.** Idle **~150 MB**, pemakaian biasa **~500 MB** pada instalasi homelab kecil; RAM mengikuti jumlah head series aktif & beban kueri, bukan panjang retensi. **Belum terverifikasi** (techdigest.site, profil 21 Nov 2026 — angka kerja perencana stack mereka, bukan benchmark resmi). Ukuran paket Arch 45,1 MB (terpasang 196,5 MB, termasuk dokumen/man). **Belum terverifikasi** (archlinux.org, build 5 Nov 2026). Penyimpanan: **1–2 byte per sample** (dokumentasi resmi, dikutip techdigest + thelinuxclub); retensi default **15 hari** bila tidak diset. **Belum terverifikasi** (sumber sekunder mengutip dokumentasi). Peringatan: pola tulis WAL + kompresi 2-jam-an dapat mempercepat keausan kartu SD/flash murah (scrape 15 detik default) — pakai SSD + interval 60 detik pada STB. **Belum terverifikasi** (techdigest.site). Kardinalitas label adalah risiko utama (panduan resmi: jaga kardinalitas metrik <10 per label; >100 harus dihindari). **Belum terverifikasi** (basekick.net, mengutip instrumentation guidance Prometheus).

**Prometheus — pemeliharaan.** Rilis terbaru **v3.16.0** (build Arch 5 Nov 2026); v3.15.0 (25 Sep 2026); minor tiap ~6 minggu; lini LTS 3.13.x ada. **Belum terverifikasi** (archlinux.org + stackscape + edgewisely; rilis 3.16.0 belum dikonfirmasi ke GitHub releases). ~66 ribu star GitHub. **Belum terverifikasi** (stackscape).

**Prometheus — keamanan.** Tanpa autentikasi bawaan pada endpoint scrape (mengandalkan jaringan/firewall/reverse proxy); mendukung TLS + basic auth pada scrape target & API (konfigurasi). **Belum terverifikasi** (tidak dibuka pada riset ini).

**Grafana — fungsi & arsitektur.** Platform visualisasi & alerting: backend Go + frontend TypeScript/React; menyimpan user/dashboard/data-source di SQL DB; tidak menyimpan telemetri sendiri — setiap panel mengkueri data source (Prometheus, Loki, Tempo, SQL, 170+ sumber). **Belum terverifikasi** (builddaily.io + software-lifecycle.com).

**Grafana — lisensi.** **AGPL-3.0-only** sejak April 2021 (Grafana 8.0; sebelumnya Apache 2.0). Menjalankan Grafana tanpa modifikasi — termasuk komersial — tidak menimbulkan kewajiban copyleft; bila memodifikasi dan menawarkannya ke pengguna lewat jaringan, modifikasi harus dipublikasikan di bawah AGPL. SDK/paket `@grafana/*`, Alloy, Helm chart, Terraform provider tetap Apache-2.0. **Belum terverifikasi** (kb.ekarisky.com + software-lifecycle.com + Wikipedia sepakat; ringkasan bukan nasihat hukum). **[Analisis]** — AGPLv3 dapat diterima untuk komponen yang dipakai tanpa modifikasi; jangan memodifikasi/meng-embed Grafana ke produk IDNBot tanpa tinjauan lisensi (lihat opsi lisensi IDNBot di Thread 00).

**Grafana — footprint.** Angka RAM idle resmi **Tidak tersedia** (tidak ditemukan pada pencarian; profil techdigest.site tidak mencantumkan angka RAM). Sebagai server Go+TS dengan DB SQL, kebutuhan umumnya ratusan MB — **Belum terverifikasi** (tidak ada angka yang dikutip; jangan dipakai sebagai dasar keputusan).

**Grafana — pemeliharaan.** Rilis terbaru **v13.3.1 (10 November 2026)**; v13.3.0 (27 Okt 2026); v13.0 (14 Apr 2026, Git Sync GA, dynamic dashboards). Mayor tahunan, minor tiap 2 bulan, patch bulanan; tiap minor didukung 9 bulan. ~75 ribu star. **Belum terverifikasi** (opentechhub + Wikipedia + kb.ekarisky). CVE-2026-27876 (CVSS 9.1) ditambal 25 Mar 2026. **Belum terverifikasi** (software-lifecycle.com). Grafana 12 menghapus AngularJS (Mei 2025) — plugin panel komunitas lama berhenti render. **Belum terverifikasi** (techdigest.site).

### D.4 Sentry / GlitchTip (error tracking)

**Sentry self-hosted — fungsi.** Platform error tracking & performance monitoring paling mapan: exception, stack trace, release, alert, tracing, session replay, profiling; SDK di semua bahasa (SDK MIT). **Belum terverifikasi** (appsgit.com + selfhostatlas.com).

**Sentry — lisensi.** Aplikasi web utama memakai **Functional Source License (FSL-1.1-Apache-2.0)** — source-available, BUKAN lisensi open source OSI; tiap rilis berubah menjadi Apache 2.0 dua tahun setelah publikasi; pemakaian internal bebas, tetapi dilarang menawarkan produk/layanan komersial yang bersaing. SDK MIT. **Belum terverifikasi** (wiki.licenseware.io + rollbar.com + selfhostatlas sepakat; pengumuman FSL Sentry 17 Nov 2023).

**Sentry — footprint (penentu keputusan).** Persyaratan resmi self-host: **minimum 4 CPU core, 16 GB RAM + 16 GB swap (32 GB direkomendasikan), 20 GB disk**; stack Docker Compose **~50 kontainer** (Kafka, ClickHouse, Postgres, Snuba, Relay, Redis, dll.; 28 layanan pada profil errors-only, ~7 GB). **Belum terverifikasi** (dokumentasi self-hosted Sentry via appsgit.com + selfhostatlas.com + opensourcedrop.com — ketiganya sepakat). **[Analisis]** — ini mendiskualifikasi Sentry self-hosted untuk seluruh profil IDNBot. Opsi hosted (Team US$26/bulan) bertentangan dengan prinsip mandiri/hemat biaya bila dipakai sebagai default — tetapi layak sebagai opsi opsional pengguna.

**Sentry — pemeliharaan.** Rilis CalVer bulanan; terbaru **26.10.1 (29 Oktober 2026)**; upgrade harus melewati tiap "hard stop" (terbaru: 25.5.1, 26.5.0, 26.7.0); versi lama tidak di-patch. **Belum terverifikasi** (selfhostatlas.com + youtube/ulasan yang mengecek 22 Okt 2026).

**GlitchTip — fungsi.** Reimplementasi backend Sentry yang ringan (Django + Vue.js), **kompatibel SDK Sentry** (ganti DSN saja); error tracking, uptime monitoring (HTTP/ping), performance monitoring dasar; MCP server opt-in. **Belum terverifikasi** (posthog.com + betterstack.com + dev.to).

**GlitchTip — lisensi.** **MIT** (fully open source). **Belum terverifikasi** (posthog.com + betterstack.com + devtoollab.com sepakat).

**GlitchTip — footprint.** Rekomendasi **512 MB RAM**; deployment: 4 kontainer (web, worker Celery, PostgreSQL, Redis/Valkey) atau mode all-in-one (tanpa Redis, web+worker satu kontainer). v6.1 menambah DuckDB sebagai cold storage opsional (Parquet terkompresi, di dalam proses Python, tanpa kontainer tambahan). **Belum terverifikasi** (posthog.com + betterstack.com + dev.to). **[Analisis]** — jauh lebih ringan dari Sentry, tetapi tetap butuh PostgreSQL (+ Redis/Valkey) — tidak cocok untuk profil Minimal/STB sebagai layanan lokal; cocok sebagai layanan terpisah di VPS atau hosted (gratis s.d. 1.000 event/bulan; US$15/bulan per 100 ribu event).

**GlitchTip — pemeliharaan.** v6 dirilis Februari 2026 (stacktrace lebih baik, peningkatan performa); v6.1 menambah cold storage DuckDB. Nomor patch terbaru **Tidak tersedia** (tidak ditemukan pada pencarian ini). Proyek sejak 2020, oleh Burke Software. **Belum terverifikasi** (dev.to + betterstack.com).

**GlitchTip — keamanan.** Auth pengguna standar Django; data error (yang dapat berisi PII/stack trace) tersimpan di PostgreSQL sendiri — kendali penuh di tangan operator. **Belum terverifikasi** (implikasi arsitektur; detail auth tidak dibuka).

### Rekomendasi Kategori D **[Analisis]**

| Peran | Pilihan | Alasan utama | Trade-off |
|---|---|---|---|
| **Utama** | **Log terstruktur JSON (slog/tracing/structlog sesuai bahasa Core) ke stdout + journald + rotasi berkas; endpoint metrik gaya Prometheus di Core; instrumentasi OTel API/SDK (tanpa Collector/backend di v0.1)** | Nol proses tambahan; format standar (JSON-lines, OpenMetrics, OTLP) sehingga backend dapat ditambahkan nanti tanpa ubah kode; memenuhi kebutuhan audit Thread 03; redaksi secret di handler | Tanpa dashboard/alerting bawaan di v0.1 (dilihat via journalctl/grep/ekspor berkas); tracing terdistribusi baru bermakna bila multi-proses |
| **Alternatif** | **Prometheus (+ Grafana opsional)** untuk profil VPS | Standar de-facto metrik; satu biner; PromQL + alerting; Grafana memberi dashboard/alerting terpadu | +~150–500 MB RAM (Prometheus) + RAM Grafana; Grafana AGPLv3 (pakai tanpa modifikasi); beban operasi (retensi, kardinalitas, keausan flash) |

**Error tracking:** **GlitchTip** sebagai opsi terpisah (MIT, kompatibel SDK Sentry, 512 MB) — bukan default v0.1; Core cukup mengekspos/mengirim event via SDK Sentry ke DSN yang dikonfigurasi pengguna (DSN kosong = nonaktif). **Sentry self-hosted DITOLAK** (16 GB RAM + ~50 kontainer + FSL).

---

## E. Bahasa / Runtime untuk Core Ultralight

Kriteria: ukuran binary, RAM idle tipikal, startup, ekosistem AI/agent, kemudahan deployment. Semua angka footprint di bawah adalah **benchmark pihak ketiga (Belum terverifikasi)** dengan kondisi berbeda-beda — JANGAN dibandingkan seolah setara; baseline resmi harus diukur Thread 01 pada perangkat target dengan protokol Thread 01.

### E.1 Go

**Karakteristik.** Bahasa kompilasi ke native binary; runtime kecil (scheduler + garbage collector); goroutine ringan (2–4 KB per goroutine vs ~1 MB per OS thread); kompilasi cepat; stdlib kaya (net/http, crypto, encoding/json, log/slog, database/sql). **Belum terverifikasi** (codearchaeology.dev + techpulsesite.com).

**Lisensi.** **BSD-3-Clause** (bahasa, compiler, runtime, stdlib). **Belum terverifikasi** (assemblyline.org + alternativeto.net sepakat; berkas LICENSE repo golang/go tidak dibuka). Binary hasil kompilasi bebas didistribusikan tanpa kewajiban berarti (simpan pemberitahuan hak cipta pada redistribusi source).

**Footprint (pihak ketiga).** Idle server HTTP net/http: **8–15 MB RAM**, startup **<10 ms**, image Docker (scratch + static binary) **5–12 MB**. **Belum terverifikasi** (codearchaeology.dev, merujuk Sharkbench + TechEmpower + 40+ studi). Perbandingan lain: idle ~12 MB, binary ~8 MB. **Belum terverifikasi** (techpulsesite.com). Ecosphere: binary Go tipikal **10–20 MB**. **Belum terverifikasi** (docs.getecosphere.com). Benchmark program kecil (Ruststudio, diukur di satu PC): peak memory Mandelbrot 5,6 MB; word count 13,0 MB. **Belum terverifikasi** (ruststudio.org — metodologi: median 3 run, peak memory proses, termasuk startup). Beban ONNX Runtime (Medium, 1.000 request bersamaan): Go 1 proses **99 MB** vs Python 5 proses 852 MB. **Belum terverifikasi** (medium.com/@haryarrahman14 — kondisi spesifik: model MobileNetV2, ONNX Runtime 1.32.0 CPU).

**Ekosistem AI/agent.** Ekosistem infra terkuat di antara kandidat (NATS, Prometheus, River, OTel, Docker, Kubernetes ditulis Go); ekosistem AI/agent lebih kecil dari Python tetapi memadai (SDK resmi provider besar tersedia untuk Go; framework agent Go berkembang). **Belum terverifikasi** (penilaian kualitatif peneliti berdasar daftar proyek Go di atas — label **[Analisis]** untuk penilaian "memadai").

**Kemudahan deployment.** Binary statis tunggal (`CGO_ENABLED=0`), cross-compile bawaan (`GOOS`/`GOARCH`), tanpa runtime di target. **Belum terverifikasi** (sifat toolchain Go yang dikenal luas; dokumentasi build tidak dibuka).

**Komunitas & pemeliharaan.** **Go 1.27.4 (10 November 2026)**; 1.27.0 dirilis 19 Agustus 2026 (generic methods, encoding/json/v2 GA, paket uuid, alokasi lebih cepat, goroutine leak profile). Mayor tiap ~6 bulan; janji kompatibilitas Go 1 dipertahankan. **Terverifikasi** sebagian — go.dev/doc/go1.27 (dibuka via pencarian: "version 1.27, arrives in August 2026, six months after Go 1.26"); tanggal & patch **Belum terverifikasi** (rustvsgo.com + phoronix + golang.google.cn blog). ~140 ribu star GitHub. **Belum terverifikasi** (assemblyline.org).

**Keamanan.** Memory-safe (GC); toolchain modern (fuzzing, `govulncheck`, dukungan ML-DSA di 1.27); update keamanan berkala. **Belum terverifikasi** (klaim umum; detail tidak dibuka).

**Jalur upgrade/migrasi.** Kompatibilitas Go 1 (kode lama tetap kompilasi); `go fix` untuk modernisasi. **Belum terverifikasi** (rustvsgo.com menyebut janji kompatibilitas dipertahankan di 1.26).

### E.2 Rust

**Karakteristik.** Bahasa kompilasi native tanpa runtime/GC/VM; memory safety via ownership/borrow checker; kontrol memori deterministik (tanpa jeda GC); kompilasi lebih lambat; kurva belajar curam (2–6 bulan hingga produktif menurut satu perbandingan). **Belum terverifikasi** (techpulsesite.com; penilaian kurva belajar bersifat opini).

**Lisensi.** GitHub menampilkan **Apache-2.0**; proyek Rust secara tradisional dual **MIT OR Apache-2.0**. **Parsial** — assemblyline.org + alternativeto.net menampilkan Apache-2.0; klaim dual-license belum dicek ke berkas LICENSE repo rust-lang/rust pada riset ini.

**Footprint (pihak ketiga).** Paling ringan di antara kandidat: idle server Axum/Actix **3–15 MB RAM**, startup **<5 ms**, image Docker scratch **5–10 MB**. **Belum terverifikasi** (codearchaeology.dev). Perbandingan lain: idle ~4 MB, binary ~3 MB. **Belum terverifikasi** (techpulsesite.com). Ecosphere: binary Rust tipikal **1–5 MB**, nol runtime; 10 layanan Rust produksi total ~70 MB pada mini PC. **Belum terverifikasi** (docs.getecosphere.com). Benchmark program kecil (Ruststudio): peak memory Mandelbrot 3,9 MB; word count 8,0 MB — terendah di semua bahasa yang diuji. **Belum terverifikasi** (ruststudio.org).

**Ekosistem AI/agent.** Ekosistem sistem/AI yang tumbuh (Qdrant, LanceDB, DataFusion ditulis Rust; ONNX Runtime binding `ort`; framework agent Rust lebih sedikit dari Python/TS). **Belum terverifikasi** (berdasar proyek Rust yang dievaluasi di laporan ini). **[Analisis]** — memadai untuk Core; kurang kaya untuk integrasi AI tingkat tinggi dibanding Python.

**Kemudahan deployment.** Binary statis tunggal (musl), cross-compile (dengan tooling tambahan), tanpa runtime. **Belum terverifikasi**.

**Komunitas & pemeliharaan.** **Rust 1.100.0 (12 November 2026)**, edisi 2024 (default sejak 1.85); rilis stabil tiap 6 minggu; 1.101.0 dijadwalkan 24 Des 2026. **Belum terverifikasi** (rustvsgo.com + phoronix + tech-insider.org sepakat; blog.rust-lang.org tidak dibuka). ~121 ribu star GitHub. **Belum terverifikasi** (assemblyline.org). Perubahan breaking pada 1.100.0: never type fallback berpindah dari `()` ke `!` pada edisi 2015/2018/2021. **Belum terverifikasi** (rustvsgo.com).

**Keamanan.** Memory safety tanpa GC (terkuat di antara kandidat untuk kode safe); `unsafe` diperlukan untuk FFI/optimasi tertentu (contoh: berbagi satu salinan model ONNX antar thread memerlukan `unsafe` — lihat benchmark Medium §E.1). **Belum terverifikasi** (medium.com + techpulsesite.com).

**Jalur upgrade/migrasi.** Edisi (2015/2018/2021/2024) memberi jalur migrasi terkontrol (`cargo fix`); rilis 6-mingguan menuntut pembaruan toolchain rutin. **Belum terverifikasi**.

### E.3 Python

**Karakteristik.** Bahasa interpretasi dengan ekosistem AI/ML/data terkaya; startup interpreter + impor modul lambat relatif terhadap native; GIL (free-threaded build resmi didukung sejak 3.14, PEP 779; `InterpreterPoolExecutor` untuk paralelisme sejati antar interpreter). **Terverifikasi** sebagian — python.org (rilis 3.14.8 menyebut PEP 779 free-threaded officially supported; diakses via pencarian).

**Lisensi.** **Python Software Foundation License Version 2** (permisif, GPL-compatible, royalty-free worldwide). **Terverifikasi** — docs.python.org/3.14/license.html (diakses via pencarian 22 Nov 2026).

**Footprint (pihak ketiga).** Interpreter + runtime: installer Windows 64-bit 31,7 MB; embeddable zip 12,1 MB. **Belum terverifikasi** (techdows.com). RAM idle proses Python tipikal puluhan MB (benchmark Ruststudio: peak Mandelbrot 10,7 MB untuk program kecil — tetapi aplikasi nyata dengan framework + dependensi jauh lebih besar). **Belum terverifikasi** (ruststudio.org). Beban ONNX (Medium): Python butuh 5 proses + **852 MB** untuk menangani 1.000 request bersamaan tanpa gagal (vs Go 99 MB, Rust 84 MB). **Belum terverifikasi** (medium.com — kondisi spesifik ONNX; bukan ukuran idle). **[Analisis]** — Python sulit memenuhi target RAM idle ≤256 MB untuk Core + dependensi AI (framework web + klien LLM + vector store embedded) tanpa disiplin dependensi ketat; dan distribusi (venv/paket native) lebih rumit daripada binary tunggal.

**Ekosistem AI/agent.** Terkaya: Referensi F, Referensi L, mem0 (Python-first), Chroma (embedded Python), LanceDB, hampir semua SDK provider, pengembang Referensi J, ONNX. **Belum terverifikasi** (berdasar proyek yang dievaluasi di laporan ini + pengetahuan umum ekosistem). **[Analisis]** — ini satu-satunya alasan kuat memakai Python di IDNBot: sebagai runtime skill/tool opsional, bukan Core.

**Kemudahan deployment.** Butuh interpreter + venv + dependensi native (wheel) di target; packaging ke binary tunggal (PyInstaller/dll.) menambah ukuran & kerapuhan. **Belum terverifikasi** (praktik umum).

**Komunitas & pemeliharaan.** **Python 3.14.10 (25 Oktober 2026)**; 3.14.8 (30 Sep 2026, rilis keamanan — CVE-2026-19445, CVE-2026-19553, CVE-2026-15310, CVE-2026-19672) telah digantikan 3.14.10. **Terverifikasi** — python.org/downloads/release/python-3148/ ("Note: Python 3.14.8 has been superseded by Python 3.14.10"); 3.14.10 **Belum terverifikasi** (dlsoftware247.com + pkgsrc NetBSD). Dukungan 3.14 hingga Oktober 2030; 3.15 pra-rilis direncanakan Oktober 2026. **Belum terverifikasi** (techdows.com).

**Keamanan.** Riwayat CVE aktif (lihat 3.14.8); rantai pasok PyPI butuh pin + pemindaian (sesuai baseline Thread 03 butir 7). **Belum terverifikasi** (daftar CVE dari python.org — **Terverifikasi** untuk keberadaan CVE pada 3.14.8).

### E.4 Node.js

**Karakteristik.** Runtime JavaScript (V8) + npm — ekosistem paket terbesar; startup ~27 ms (hello.js, angka vendor Bun sebagai pembanding); cocok untuk dashboard/API; single-thread event loop (cluster/worker untuk paralelisme). **Belum terverifikasi** (devteardown.com — angka startup dari benchmark vendor Bun, bukan independen).

**Lisensi.** **MIT** (runtime; pustaka pihak ketiga yang dibundel dapat berlisensi lain). **Belum terverifikasi** (versio.io + tecadmin.net + techdows.com sepakat).

**Footprint (pihak ketiga).** Peak memory hello.js **44,5 MB** vs Bun 14,6 MB (benchmark vendor Bun). **Belum terverifikasi** (devteardown.com, mengutip benchmark Bun). Aplikasi server nyata (Express/Fastify + dependensi) umumnya puluhan–ratusan MB. **Belum terverifikasi** (tidak ada angka primer yang dikutip). **[Analisis]** — Node.js tidak memenuhi semangat target ultralight untuk Core, tetapi dapat diterima untuk komponen pendamping (mis. dashboard) bila tim memilih TS.

**Ekosistem AI/agent.** Sangat kaya untuk agen/LLM (Referensi H, Referensi F.js, Referensi I, OpenAI Agents SDK JS, mem0 TS SDK); BullMQ native TS. **Belum terverifikasi** (berdasar integrasi mem0 + BullMQ di laporan ini).

**Kemudahan deployment.** Butuh runtime Node di target + `node_modules` (ukuran besar; dapat dibundel/dikompilasi ke single executable via `node --experimental-sea` atau pkg — tidak dievaluasi detail). **Belum terverifikasi**.

**Komunitas & pemeliharaan.** **Node.js 26.13.1 LTS "Lithium" (10–11 November 2026)**; 26 LTS hingga 30 April 2029; 24 LTS (security-only) hingga 30 Apr 2028; 22 LTS hingga 30 Apr 2027. Jadwal baru mulai v27: satu major per tahun, tiap versi akhirnya menjadi LTS. **Belum terverifikasi** (versio.io + tecadmin.net + versionlog.com + pandromeda.com sepakat; tabel rilis nodejs.org tidak dibuka).

**Keamanan.** Rilis keamanan berkala terjadwal; rantai pasok npm adalah permukaan risiko utama (butuh lockfile + audit + pin). **Belum terverifikasi** (praktik umum; jadwal keamanan dari eastcoastbazaar: pre-announce 5 Nov 2026 untuk 26.x/24.x/22.x).

### E.5 Bun

**Karakteristik.** Runtime JavaScript/TypeScript all-in-one (runtime + bundler + test runner + package manager + formatter `bun fmt` + type checker + SQL client) berbasis JavaScriptCore; startup sangat cepat; kompatibilitas Node meningkat (node:http 403/415 test lolos pada 1.4, menurut hitungan Bun sendiri). **Belum terverifikasi** (devteardown.com + pandromeda.com + tertiumnon.medium.com).

**Lisensi.** **MIT** untuk Bun sendiri; biner statisnya membundel komponen berlisensi lain (JavaScriptCore & tinycc LGPL-2.1, crate CSS Servo MPL-2.0, libjpeg-turbo IJG, amalgamasi SQLite, unicode-ident) — ekspresi lisensi gabungan pada paket openSUSE: Apache-2.0 AND BSD-2-Clause AND BSD-3-Clause AND IJG AND LGPL-2.1-or-later AND MIT AND MPL-2.0 AND Unicode-3.0 AND Zlib AND blessing. **Belum terverifikasi** (fr2.rpmfind.net — metadata RPM openSUSE; LICENSE.md Bun tidak dibuka). **[Analisis]** — komponen LGPL-2.1 di dalam biner statis menimbulkan kewajiban LGPL §6 (kemungkinan relink) yang perlu dicatat bila Bun didistribusikan sebagai bagian produk — tinjauan lisensi Thread 00/01 lanjutan.

**Footprint (pihak ketiga).** Paket Arch 28,4 MB (terpasang 84,6 MB). **Belum terverifikasi** (archlinux.org). Startup hello.js **5,1 ms** vs Node 27,2 ms; peak memory 14,6 MB vs 44,5 MB (benchmark vendor Bun). **Belum terverifikasi** (devteardown.com — angka vendor, bukan independen). Catatan: laporan issue Next.js standalone di Bun 1.3.14 mencatat ~670 MB idle RSS (heap JS hanya 14 MB) — **Belum terverifikasi** (oxlink.top, merujuk issue GitHub #34389). **[Analisis]** — angka vendor menjanjikan, tetapi laporan memori anomali + usia proyek menuntut benchmark sendiri sebelum dipakai sebagai Core.

**Ekosistem AI/agent.** Kompatibel npm/Node (dapat memakai ekosistem TS); `Bun.serve` HTTP/HTTP2/HTTP3 + WebSocket bawaan; `Bun.SQL` bawaan. **Belum terverifikasi** (tertiumnon.medium.com).

**Kemudahan deployment.** Satu biner (~28–37 MB); `bun build --compile` menghasilkan executable mandiri. **Belum terverifikasi** (oxlink.top menyebut ukuran berkas 37 MB untuk 1.3.14).

**Komunitas & pemeliharaan.** **Bun 1.4.5 (19 November 2026)**; 1.4.0 (20 Agustus 2026) — rilis produksi pertama dari rewrite Rust; 1.4.4 (22 Okt 2026). **Belum terverifikasi** (archlinux.org untuk 1.4.5; pandromeda + devteardown untuk 1.4.0/1.4.4). **Peristiwa besar 2026:** Bun diakuisisi **Anthropic (diumumkan 2 Desember 2025)**; Bun tetap open source MIT menurut komitmen tertulis Anthropic; codebase ditulis ulang **dari Zig ke Rust pada 4–14 Mei 2026** (11 hari, memakai Claude; 535.496 baris Zig menjadi >1 juta baris Rust; biner menyusut ~20%; startup Linux 50% lebih cepat: 5,1 ms vs 10,9 ms; pemakaian memori HTTP server di bawah beban turun 35–48%). **Belum terverifikasi** (jpkc.com + tertiumnon.medium.com + nesbitt.io — ketiganya konsisten; blog resmi Bun tidak dibuka). Bun dipakai di dalam biner Claude Code. **Belum terverifikasi** (jpkc.com — pengukuran biner sendiri).

**Keamanan.** **Tidak ada runtime permission model**; Bun membuat dirinya dapat di-sandbox dari luar (mis. AppContainer Windows). **Belum terverifikasi** (jpkc.com).

**Jalur upgrade/migrasi.** Rilis rolling, sering; kompatibilitas Node sebagai target bergerak (24.3.0 → 26.3.0 pada 1.4). **Belum terverifikasi** (devteardown.com).

**[Analisis]** — Bun menarik sebagai runtime pendamping/CLI di masa depan, tetapi kombinasi (akuisisi baru + rewrite bahasa menyeluruh + laporan memori anomali + tanpa permission model) membuatnya terlalu berisiko sebagai Core v0.1. Pantau via REA (Thread 07).

### E.6 Zig

**Karakteristik.** Bahasa sistem sebagai "C yang lebih baik": tanpa hidden control flow/alokasi, allocator eksplisit, `comptime` sebagai pengganti macro/template, C ABI compatible; `zig cc` sebagai cross-compiler C; build system terintegrasi; async I/O "colorless" via `std.Io` (0.16). **Belum terverifikasi** (cloudparts.dev + blog.bokvi.com + javacodegeeks.com).

**Lisensi.** **MIT** (Zig Software Foundation, nirlaba). **Belum terverifikasi** (cloudparts.dev + Wikipedia sepakat; LICENSE Codeberg tidak dibuka).

**Footprint.** Binary native kecil (sekelas C/Rust); angka idle/startup spesifik **Tidak tersedia** (tidak ditemukan benchmark yang dikutip pada pencarian ini). **[Analisis]** — secara teori Zig memenuhi target ultralight, tetapi bukti empiris tidak dikumpulkan karena status pre-1.0 sudah mendiskualifikasinya sebagai Core (di bawah).

**Ekosistem AI/agent.** Minimal; package management masih berkembang; hampir tidak ada library AI/agent. **Belum terverifikasi** (16idc.com: "ecosystem and libraries are minimal with package management still evolving").

**Kemudahan deployment.** Binary statis tunggal; cross-compile bawaan yang kuat. **Belum terverifikasi**.

**Komunitas & pemeliharaan.** **Zig 0.17.0 (1–2 Oktober 2026)**; 0.17.1 via Homebrew (21 Nov 2026). **Masih pre-1.0**: tiap rilis mengubah bahasa/stdlib — kode perlu diperbarui antar versi; tanpa janji kompatibilitas; tim tidak berkomitmen pada tanggal 1.0 (syarat: zero disabled tests pada target Tier 1). **Belum terverifikasi** (cloudparts.dev + Wikipedia + pkg.so + blog.bokvi.com). Pengembangan **pindah dari GitHub ke Codeberg pada 26 November 2025**. **Belum terverifikasi** (Wikipedia). Tim inti kecil, didanai donasi nirlaba. **Belum terverifikasi** (cloudparts.dev).

**Keamanan.** Manual memory management (tanpa GC/borrow checker) — keamanan memori bergantung pada disiplin programmer + allocator; lebih berisiko daripada Go/Rust untuk kode aplikasi. **[Analisis]**.

**Keputusan: REJECT sebagai Core** (pre-1.0 + breaking changes antar rilis + ekosistem minimal). **Nilai nyata Zig untuk IDNBot: `zig cc` sebagai cross-compiler** (membangun biner C/Go/Rust untuk banyak target dari satu mesin, termasuk ARM STB) — eksperimen reversible berbiaya nol. **[Analisis]** — sesuai 16idc.com.

### Rekomendasi Kategori E **[Analisis]**

| Peran | Pilihan | Alasan utama | Trade-off |
|---|---|---|---|
| **Utama** | **Go** | Binary statis tunggal ~8–20 MB; idle ~8–15 MB; startup <10 ms; build cepat; stdlib lengkap (HTTP, JSON, slog, crypto); ekosistem infra sejalan (NATS, Prometheus, River, OTel SDK); BSD-3-Clause; janji kompatibilitas Go 1 | GC (jeda kecil, dapat di-tune via GOMEMLIMIT); ekosistem AI lebih kecil dari Python (diatasi dengan runtime skill Python opsional); footprint sedikit di atas Rust |
| **Alternatif** | **Rust** | Footprint terkecil (idle 3–15 MB, biner 1–5 MB); tanpa GC — memori paling deterministik; memory safety terkuat; cocok bila Core kelak butuh performa/embedded ekstrem | Waktu pengembangan lebih lama (borrow checker); kompilasi lambat; ekosistem AI/agent lebih kecil; rilis 6-mingguan menuntut pembaruan toolchain rutin |

**Peran pendamping (bukan Core):** **Python** sebagai runtime skill/tool opsional (ekosistem AI terkaya; mem0, Chroma, LanceDB Python-first) — diisolasi sebagai proses terpisah dengan batas resource, sesuai sandbox Thread 03. **Node.js/Bun** hanya bila dashboard/komponen TS dibutuhkan. **Bun** dipantau via REA (risiko akuisisi + rewrite). **Zig** ditolak sebagai Core; `zig cc` dipakai sebagai cross-compiler bila perlu.

**Keputusan yang dicatat untuk ADR-001 (Thread 03):** Go sebagai bahasa/runtime utama Core v0.1; Rust sebagai alternatif yang didokumentasikan; Python sebagai runtime skill opsional terisolasi.

---

## F. Packaging / Deployment

### F.1 Biner tunggal statis + systemd service (pola dasar)

**Fungsi & arsitektur.** Core + dependensi dibundel menjadi satu executable statis (Go: `CGO_ENABLED=0`; Rust: target musl); dijalankan sebagai unit systemd (`.service`) dengan hardening (cgroup limits, `DynamicUser`, `ProtectSystem=strict`, `PrivateTmp`, `NoNewPrivileges`, `CapabilityBoundingSet`), restart otomatis (`Restart=on-failure`), log ke journald; update = ganti biner + `systemctl restart`; rollback = ganti biner lama kembali. Timer systemd (§C.1) menangani jadwal. **Belum terverifikasi** (praktik standar systemd/Go/Rust; man page systemd tidak dibuka).

**Lisensi.** Tidak ada lisensi tambahan: biner adalah karya IDNBot sendiri (lisensi proyek IDNBot, ditentukan Thread 00); systemd adalah komponen OS. Perhatian: distribusi biner statis yang menautkan library berlisensi LGPL (mis. glibc dinamis — tidak berlaku bila statis musl; atau SQLite amalgamasi — public domain) — bila memakai CGO dengan library LGPL, kewajiban LGPL §6 (kemungkinan relink) berlaku. **Belum terverifikasi** (pengetahuan umum lisensi; bukan nasihat hukum). **[Analisis]** — pilih build statis musl/CGO-free untuk menghindari kewajiban ini; bila butuh CGO (mis. driver SQLite CGO), dokumentasikan kewajiban lisensinya di Thread 00.

**Resource footprint.** Nol overhead runtime di luar proses Core itu sendiri (tidak ada daemon kontainer, tidak ada runtime bahasa). Ukuran instalasi = ukuran biner (Go ~8–20 MB; Rust ~1–5 MB — lihat §E) + berkas data. **Belum terverifikasi** (angka dari §E).

**Kemudahan instalasi & operasi.** Paling effortless untuk pengguna akhir: unduh biner → salin ke `/usr/local/bin` → `systemctl enable --now idnbot`. Tanpa Docker, tanpa package manager khusus, tanpa registry. Update dapat diotomatisasi (skrip unduh + restart, dengan verifikasi checksum/signature — sesuai baseline Thread 03 butir 7). **[Analisis]**.

**Dependensi kritis.** Linux dengan systemd (atau supervisor lain: OpenRC/runit/s6 bila target non-systemd); arsitektur CPU target (x86_64/aarch64 — cross-compile Go/Rust menanganinya). **[Analisis]**.

**Komunitas & pemeliharaan.** Pola ini adalah praktik standar industri (Prometheus, NATS, Caddy, dsb. didistribusikan sebagai biner tunggal + unit systemd). **Belum terverifikasi** (praktik umum; tidak ada rilis yang dilacak karena ini pola, bukan produk).

**Keamanan.** Permukaan serangan terkecil (tanpa daemon kontainer, tanpa socket Docker); hardening systemd memberi isolasi namespace/capability; biner dapat ditandatangani (cosign/minisign) & diverifikasi checksum. **Belum terverifikasi** (praktik standar; detail hardening systemd tidak dibuka).

**Jalur upgrade/migrasi.** Ganti biner; migrasi data via skema berversi di SQLite; rollback trivial (biner lama + snapshot data). **[Analisis]**.

**Kemampuan offline/embedded.** Penuh; instalasi dari berkas lokal tanpa jaringan. **Terverifikasi** secara arsitektural.

### F.2 Docker (Engine + Desktop)

**Fungsi & arsitektur.** Platform kontainer paling luas: image OCI (lapisan tar + manifest), registry (Docker Hub), daemon `dockerd` → containerd 2.x → runc; sejak Engine 29.0, containerd image store menjadi default pada instalasi baru; `docker compose` untuk multi-kontainer. **Belum terverifikasi** (techdows.com + versionlog.com + stackscale.dev).

**Lisensi.** **Docker Engine / Moby: Apache-2.0** (open source). **Docker Desktop: proprietary** — gratis untuk penggunaan pribadi, pendidikan, proyek open source, dan bisnis kecil (<250 karyawan DAN <$10 juta pendapatan tahunan); berbayar di atas ambang itu (Pro US$9–11, Team US$15–16, Business US$24 per pengguna/bulan). **Belum terverifikasi** (assemblyline.org + ibravra.com + stackscale.dev sepakat; syarat Desktop dari panduan lisensi Docker). **[Analisis]** — untuk deployment server IDNBot, Docker Engine (Apache-2.0) yang relevan; Desktop tidak dibutuhkan di server.

**Resource footprint.** Daemon `dockerd` + containerd menambah overhead RAM/CPU persisten (angka resmi **Tidak tersedia** — tidak ditemukan pada pencarian ini; secara kualitatif daemon kontainer umumnya puluhan–ratusan MB idle). Image dasar Go/Rust (scratch/distroless) kecil; image dengan runtime (Python/Node) ratusan MB. **Belum terverifikasi** (angka daemon tidak dikutip; jangan dipakai sebagai dasar keputusan tanpa benchmark).

**Kemudahan instalasi & operasi.** Paling dikenal luas; Docker Hub menyediakan image hampir semua komponen (§A–D); Compose menyederhanakan multi-layanan. Tetapi butuh instalasi Engine + manajemen daemon + registry (atau tarball image). **Belum terverifikasi**.

**Dependensi kritis.** Daemon `dockerd` (root, kecuali rootless mode); kernel Linux dengan cgroup/namespaces; containerd; runc. **Belum terverifikasi** (arsitektur Docker).

**Komunitas & pemeliharaan.** **Docker Engine 29.10.0 (16 November 2026)**; 29.9.1 (14 Okt 2026); 28.5.2 (10 Okt 2026); Desktop 4.57.0 (12 Nov 2026). **Belum terverifikasi** (versionlog.com + techdows.com; rilis 29.10.0 belum dikonfirmasi ke GitHub moby/moby). Moby ~72 ribu star. **Belum terverifikasi** (assemblyline.org). Docker Engine tidak tercakup dukungan resmi Docker Inc. (komunitas); dukungan enterprise melalui Mirantis Container Runtime. **Belum terverifikasi** (assemblyline.org).

**Keamanan.** Socket Docker (`/var/run/docker.sock`) setara root — akses ke socket = akses root; rootless mode tersedia tetapi dengan batasan; image harus dipindai (CVE pada lapisan dasar); Docker Content Trust/signature tersedia. **Belum terverifikasi** (praktik umum; detail tidak dibuka).

**Jalur upgrade/migrasi.** Image OCI portabel antar runtime (Docker, Podman, containerd, Kubernetes); upgrade Engine mengikuti rilis; Compose file stabil. **Belum terverifikasi**.

**Kemampuan offline/embedded.** Image dapat diekspor sebagai tarball (`docker save`/`load`) untuk instalasi offline; Engine sendiri butuh instalasi paket. **Belum terverifikasi** (perintah standar Docker).

### F.3 Podman

**Fungsi & arsitektur.** Mesin kontainer **daemonless** (tanpa daemon persisten; kontainer dijalankan sebagai proses anak langsung), **rootless secara default** (user namespace), kompatibel CLI Docker (`alias docker=podman`), mendukung Quadlet (menjalankan kontainer sebagai unit systemd dari berkas `.container`), dan Kubernetes YAML (pods). State disimpan **hanya di SQLite sejak Podman 6.0** (BoltDB dihapus). Pasta menggantikan slirp4netns; nftables menggantikan iptables di Podman 6. **Belum terverifikasi** (ibravra.com + wikipedia via wiki-gateway + selfhostmap.com).

**Lisensi.** **Apache-2.0**; proyek CNCF (tata kelola di bawah CNCF sejak 2025; sebelumnya Red Hat). **Belum terverifikasi** (ibravra.com + wikipedia).

**Resource footprint.** Tanpa daemon persisten → overhead idle lebih kecil dari Docker (tidak ada proses `dockerd`/`containerd` yang berjalan terus). Angka resmi **Tidak tersedia** (tidak ditemukan pada pencarian; klaim kualitatif "lebih ringan karena daemonless" adalah **[Analisis]** berdasar arsitektur).

**Kemudahan instalasi & operasi.** Paket distro (dnf/apt); Quadlet mengintegrasikan kontainer ke systemd (restart, log journald, dependensi unit) — cocok dengan pola §F.1. Podman Desktop (Electron) untuk workstation. **Belum terverifikasi** (ibravra.com + selfhostmap.com).

**Dependensi kritis.** Kernel Linux dengan user namespace (untuk rootless); untuk mode root, mirip Docker. **Belum terverifikasi**.

**Komunitas & pemeliharaan.** **Podman 6.1.4 (12 Oktober 2026)**; 6.2.0 disebut pada satu sumber (ibravra.com, tanpa tanggal); Desktop 1.30.5 (13 Nov 2026) / 1.30.7. **Belum terverifikasi** (selfhostmap + ibravra + techdows; versi 6.2.0 **Parsial** — satu sumber, tanpa tanggal). Rilis 5.6.1 (19 Sep 2026), 5.7.0 (22 Sep 2026). **Belum terverifikasi** (selfhostmap).

**Keamanan.** Rootless default mengurangi dampak breakout kontainer; **CVE-2026-94603 (kritis, 29 September 2026)**: anotasi checkpoint mengabaikan opsi sandbox sejak v4.4.0 — pengguna harus memakai **v6.1.3+ atau v5.8.8+**. **Belum terverifikasi** (ibravra.com, merujuk advisory GitHub). Peringatan: celah ini menunjukkan pentingnya pin + patch (baseline Thread 03 butir 7). **[Analisis]**.

**Jalur upgrade/migrasi.** Kompatibel image OCI & Docker CLI; migrasi Docker→Podman umumnya tanpa ubah image. **Belum terverifikasi**.

**Kemampuan offline/embedded.** Penuh (image tarball; tanpa daemon). **Belum terverifikasi**.

### F.4 Nix / NixOS

**Fungsi & arsitektur.** Package manager fungsional + (NixOS) distribusi Linux deklaratif: setiap paket di `/nix/store` dengan hash unik; build reproduksibel; upgrade atomik + rollback generasi; `flake.nix` mengunci dependensi (nixpkgs, dll.); satu konfigurasi mendeklarasikan seluruh sistem (layanan, pengguna, firewall). **Belum terverifikasi** (opensourcechoice.com + techdows.com + wiki-gateway).

**Lisensi.** **Nix: LGPL-2.1-only**; Nixpkgs: MIT; NixOS: lisensi proyek campuran (Nix sendiri LGPL). **Belum terverifikasi** (opensourcechoice.com + assemblyline.org).

**Resource footprint.** Disk lebih besar (setiap versi paket disimpan; garbage collection manual via `nix-collect-garbage`); RAM runtime tidak bertambah signifikan (paket berjalan seperti biasa). Angka spesifik **Tidak tersedia** (tidak ditemukan pada pencarian). **[Analisis]** — footprint disk adalah kelemahan utama untuk STB berpenyimpanan kecil.

**Kemudahan instalasi & operasi.** Kurva belajar tinggi (bahasa fungsional Nix, konsep store/generasi); tetapi setelah dikuasai, reproduksibilitas & rollback adalah yang terbaik di antara kandidat. **Belum terverifikasi** (opensourcechoice.com — penilaian kualitatif).

**Dependensi kritis.** Ekosistem Nix (nixpkgs, flake); dukungan komunitas untuk paket non-NixOS (mis. Home Manager). **Belum terverifikasi**.

**Komunitas & pemeliharaan.** **Nix 2.36.0 (19 November 2026)**; 2.35.2 (13 Agu 2026); NixOS 26.05 "Yarara" (30 Mei 2026, didukung s.d. 31 Des 2026); NixOS 25.11 (30 Nov 2025, didukung s.d. 30 Jun 2026). **Belum terverifikasi** (endoflife.date + archlinux.org + techdows.com). **Peristiwa tata kelola:** **Nixpkgs Core Team dibubarkan pada 7 Agustus 2026** (setelah masa transisi sejak 14 Mei 2025); struktur tata kelola baru masih berjalan. **Belum terverifikasi** (opensourcechoice.com). **[Analisis]** — risiko tata kelola + kurva belajar menjadikan Nix tidak cocok sebagai default v0.1; nilainya terbesar untuk **build reproduksibel di CI** (bukan untuk instalasi pengguna akhir).

**Keamanan.** Build reproduksibel + pin hash = rantai pasok kuat; tetapi kompleksitas konfigurasi dapat menimbulkan kesalahan keamanan sendiri. **[Analisis]**.

**Jalur upgrade/migrasi.** Generasi sistem memungkinkan rollback atomik; migrasi antar rilis NixOS mengikuti panduan rilis. **Belum terverifikasi**.

**Kemampuan offline/embedded.** Build dapat dilakukan offline bila store sudah terisi (substituter/cache lokal); instalasi awal butuh unduhan besar. **Belum terverifikasi**.

### Rekomendasi Kategori F **[Analisis]**

| Peran | Pilihan | Alasan utama | Trade-off |
|---|---|---|---|
| **Utama** | **Biner tunggal statis + systemd service (+ timer)** | Overhead nol; instalasi paling effortless (unduh → enable → jalan); permukaan serangan terkecil; rollback trivial; cocok untuk STB & VPS kecil; selaras dengan seluruh rekomendasi utama lain (SQLite embedded, antrean in-process, log stdout) | Tanpa isolasi kontainer (diatasi hardening systemd); distribusi update butuh mekanisme sendiri (skrip + verifikasi signature/checksum); tanpa orkestrasi multi-kontainer bila kelak dibutuhkan |
| **Alternatif** | **Podman (+ Quadlet)** | Daemonless + rootless (lebih ringan & lebih aman dari Docker); kompatibel OCI/Docker CLI; Quadlet menyatukan kontainer ke systemd | Butuh instalasi Podman di target; overhead kontainer (meski kecil); CVE kritis Sep 2026 menunjukkan pentingnya patch rutin; Docker Engine sebagai fallback bila Podman tidak tersedia di distro target |

**Ditolak untuk v0.1:** **Nix/NixOS** (kurva belajar + footprint disk + risiko tata kelola pasca-pembubaran Nixpkgs Core Team) — dipertimbangkan kembali untuk build reproduksibel di CI, bukan untuk instalasi pengguna akhir.

---

## Tabel Ringkasan per Kategori

### Kategori A — Database

| Kandidat | Lisensi | Versi terbaru (per 22 Nov 2026) | Footprint idle | Peran untuk IDNBot |
|---|---|---|---|---|
| **SQLite** | Public domain | 3.54.1 (16 Okt 2026) | Library <1 MB (590–750 KB) | **UTAMA** — datastore utama |
| **sqlite-vec** | MIT OR Apache-2.0 | v0.1.9 (stabil) | Bagian dari proses host | **UTAMA** — vektor skala kecil |
| PostgreSQL | PostgreSQL License | **19** (19 Nov 2026) | Tidak tersedia (resmi) | Alternatif — bila butuh multi-pengguna/server |
| pgvector | PostgreSQL License (Parsial) | v0.8.7 (1 Okt 2026) | Bagian dari PostgreSQL | Alternatif — vektor bila pakai PostgreSQL |
| Redis | RSALv2/SSPLv1/AGPLv3 (8.x) | 8.10.3 (26 Okt 2026) | Tidak tersedia (resmi) | Ditolak sebagai dependensi wajib |
| Valkey | BSD-3-Clause | 9.1.3 (26 Okt 2026) | Tidak tersedia | Pengganti Redis bila kelak butuh cache/queue |
| DuckDB | MIT | v2.0.1 (20 Nov 2026) | Tidak tersedia | Ditolak sebagai datastore utama (OLAP) |

### Kategori B — Vector Store / Memory

| Kandidat | Lisensi | Versi terbaru (per 22 Nov 2026) | Footprint idle | Peran untuk IDNBot |
|---|---|---|---|---|
| sqlite-vec | MIT OR Apache-2.0 | v0.1.9 | Nol proses tambahan | **UTAMA** — vektor embedded |
| **Qdrant** | Apache-2.0 | v1.20.2 (16 Nov 2026) | Min ~1–2 GB RAM/node | **ALTERNATIF** — server vektor bila skala menuntut |
| Chroma | Apache-2.0 | 1.5.9 (5 Mei 2026; Parsial) | Min 2 GB RAM (server) | Ditolak sebagai server (tanpa auth; rilis mandek) |
| LanceDB | Apache-2.0 | rilis 29 Okt 2026 | Library in-process | Tertunda — tergantung bahasa Core (tanpa klien Go) |
| mem0 | Apache-2.0 | Python 2.2.1 / TS 3.3.1 (25 Sep 2026) | Library + LLM | Opsional — memory layer (pin versi; waspadai open-core) |
| Zep | — (Cloud) | CE tidak dipelihara sejak Apr 2025 | — | **DITOLAK** (cloud-only) |
| Graphiti | Apache-2.0 | v0.31.2 (20 Okt 2026) | Butuh graph DB | Riset lanjutan (Thread 07), bukan v0.1 |

### Kategori C — Queue / Scheduler

| Kandidat | Lisensi | Versi terbaru (per 22 Nov 2026) | Footprint idle | Peran untuk IDNBot |
|---|---|---|---|---|
| **Antrean SQLite in-Core + systemd timer/cron** | — (pola, bukan produk) | — | **Nol** proses tambahan | **UTAMA** |
| **NATS JetStream** | Apache-2.0 | v2.15.3 (11 Nov 2026) | ~140 MiB (benchmark klaster) | **ALTERNATIF** — pub/sub antar-proses |
| River | MPL-2.0 | v0.47.0 (31 Agu 2026) | Library in-process | Referensi pola; adopsi bila SQLite matang / stack Postgres |
| BullMQ | MIT | v6.5.3 (31 Okt 2026) | Library + Redis/Postgres | Hanya bila Core Node/Bun + backend sudah ada |
| RabbitMQ | MPL 2.0 | 4.4.0 (20 Okt 2026) | Min 4 GB RAM/node | **DITOLAK** untuk v0.1 |
| pgmq | PostgreSQL License | v1.13.0 (7 Sep 2026) | Bagian dari Postgres | Catatan — bila stack Postgres |

### Kategori D — Observability

| Kandidat | Lisensi | Versi terbaru (per 22 Nov 2026) | Footprint idle | Peran untuk IDNBot |
|---|---|---|---|---|
| **Log JSON (slog/tracing) + endpoint metrics + OTel SDK** | BSD/MIT/Apache-2.0 | — (pustaka) | Nol proses tambahan | **UTAMA** |
| OpenTelemetry Collector | Apache-2.0 | v0.165.0 (6 Nov 2026) | Tidak tersedia (resmi) | Nanti — bila banyak sumber telemetri |
| **Prometheus** | Apache-2.0 | v3.16.0 (5 Nov 2026) | ~150–500 MB | **ALTERNATIF** — profil VPS |
| Grafana | AGPL-3.0-only | v13.3.1 (10 Nov 2026) | Tidak tersedia | Opsional bersama Prometheus (tanpa modifikasi) |
| GlitchTip | MIT | v6.1 (2026) | ~512 MB RAM | Opsi error tracking terpisah |
| Sentry self-hosted | FSL-1.1-Apache-2.0 | 26.10.1 (29 Okt 2026) | Min 16 GB RAM, ~50 kontainer | **DITOLAK** |

### Kategori E — Bahasa / Runtime Core

| Kandidat | Lisensi | Versi terbaru (per 22 Nov 2026) | Binary / idle (pihak ketiga) | Peran untuk IDNBot |
|---|---|---|---|---|
| **Go** | BSD-3-Clause | 1.27.4 (10 Nov 2026) | ~8–20 MB / 8–15 MB | **UTAMA** — Core v0.1 |
| **Rust** | Apache-2.0 (Parsial) | 1.100.0 (12 Nov 2026) | ~1–5 MB / 3–15 MB | **ALTERNATIF** — bila butuh footprint ekstrem |
| Python | PSF License v2 | 3.14.10 (25 Okt 2026) | Interpreter 12–32 MB / puluhan MB | Runtime skill opsional (bukan Core) |
| Node.js | MIT | 26.13.1 LTS (10 Nov 2026) | — / ~44 MB (hello.js, vendor) | Ditolak untuk Core |
| Bun | MIT (+ komponen LGPL/MPL) | 1.4.5 (19 Nov 2026) | ~28–37 MB / 14,6 MB (vendor) | Pantau via REA; bukan Core v0.1 |
| Zig | MIT | 0.17.0 (1 Okt 2026) | Tidak tersedia | Ditolak sebagai Core; `zig cc` sebagai cross-compiler |

### Kategori F — Packaging / Deployment

| Kandidat | Lisensi | Versi terbaru (per 22 Nov 2026) | Overhead | Peran untuk IDNBot |
|---|---|---|---|---|
| **Biner statis + systemd service** | — (pola) | — | **Nol** | **UTAMA** |
| **Podman (+ Quadlet)** | Apache-2.0 | 6.1.4 (12 Okt 2026) | Tanpa daemon persisten | **ALTERNATIF** — bila butuh isolasi kontainer |
| Docker Engine | Apache-2.0 | 29.10.0 (16 Nov 2026) | Daemon persisten | Fallback kompatibilitas |
| Nix / NixOS | LGPL-2.1-only / MIT | Nix 2.36.0 (19 Nov 2026) | Disk lebih besar | Ditolak untuk v0.1 (pertimbangkan untuk CI nanti) |

---

## Rekomendasi Stack Keseluruhan **[Analisis]**

### Stack utama v0.1 (profil Minimal/STB — nol proses server tambahan)

| Lapisan | Pilihan | Lisensi | Catatan |
|---|---|---|---|
| Bahasa Core | **Go 1.27** | BSD-3-Clause | Binary statis tunggal; `log/slog` stdlib; OTel SDK |
| Datastore | **SQLite (WAL)** | Public domain | Sesi, task, config, audit, antrean — satu berkas |
| Vektor | **sqlite-vec (vec0)** | MIT OR Apache-2.0 | Di dalam SQLite yang sama; brute-force; pin versi pre-v1 |
| Queue/scheduler | **Antrean SQLite in-Core + systemd timer** | — | Pola River; retry/backoff di Core; timer OS sebagai pemicu |
| Observability | **JSON log → stdout/journald + endpoint metrics + OTel SDK** | BSD/MIT/Apache-2.0 | Tanpa server observability di v0.1 |
| Packaging | **Biner statis + systemd service** | — | Unduh → `systemctl enable --now`; update via ganti biner + verifikasi signature |

**Total proses tambahan di profil Minimal/STB: 0.** Seluruh stack utama berlisensi permisif (public domain / BSD / MIT / Apache-2.0) — tidak ada AGPL, FSL, SSPL, atau RSAL di jalur default.

### Stack alternatif / eskalasi (profil VPS standar, 1–2 vCPU, 1–4 GB RAM)

| Pemicu eskalasi | Yang ditambahkan/diganti |
|---|---|
| Vektor > ambang skala sqlite-vec (ditentukan benchmark sandbox) | **Qdrant** (server, +~1–2 GB RAM; matikan telemetri; bind localhost + API key) |
| Multi-pengguna / multi-node / data relasional kompleks | **PostgreSQL 19 + pgvector** menggantikan SQLite |
| Pub/sub antar-proses / multi-agent / KV | **NATS JetStream** (+~140 MiB) |
| Metrik & dashboard terpusat | **Prometheus** (+~150–500 MB) + **Grafana** opsional (AGPLv3, tanpa modifikasi) |
| Error tracking terpusat | **GlitchTip** (MIT, ~512 MB, kompatibel SDK Sentry) |
| Isolasi kontainer dibutuhkan | **Podman + Quadlet** (fallback: Docker Engine) |
| Ekosistem AI Python dibutuhkan (skill/tool) | **Python 3.14** sebagai runtime skill terisolasi (proses terpisah, batas resource) |

### Keputusan yang dicatat untuk Thread 03 (ADR)

- **ADR-001 (bahasa/runtime):** Go sebagai bahasa utama Core; Rust sebagai alternatif terdokumentasi; Python sebagai runtime skill opsional terisolasi.
- **ADR-002 (database & storage):** SQLite (+ sqlite-vec) sebagai datastore utama; PostgreSQL + pgvector sebagai jalur eskalasi.
- **ADR-005 (deployment topology & packaging):** biner tunggal statis + systemd service sebagai default; Podman sebagai alternatif kontainer.
- **ADR-006 (observability):** log JSON + endpoint metrics + OTel SDK tanpa backend di v0.1; Prometheus/Grafana sebagai eskalasi VPS.

---

## Yang Harus Diukur di Sandbox Sebelum G1 (Thread 01)

Angka-angka footprint pihak ketiga pada laporan ini **bukan** pengukuran IDNBot dan tidak boleh dipakai sebagai dasar klaim terhadap target (RAM idle ≤256 MB, startup ≤3 detik, biaya ≤Rp500/task). Sebelum gerbang G1, ukur dengan protokol tercatat:

1. **RAM idle & startup Core Go + SQLite (+ sqlite-vec)** pada perangkat target (VPS kecil & STB ARM) — klaim utama terhadap target ≤256 MB / ≤3 detik.
2. **Ambang skala sqlite-vec:** latensi pencarian brute-force vs jumlah vektor (kapan harus eskalasi ke Qdrant).
3. **Biaya RAM NATS JetStream single-node** pada beban IDNBot (angka 140 MiB berasal dari benchmark klaster).
4. **Biaya RAM Qdrant & Prometheus** pada beban IDNBot (angka pihak ketiga berasal dari kondisi berbeda).
5. **Throughput antrean SQLite** (satu penulis) pada pola kerja IDNBot — memastikan cukup untuk satu pengguna.
6. **Ukuran biner Go statis** dengan dependensi nyata (sqlite-vec binding, OTel SDK, klien LLM) — verifikasi klaim ~8–20 MB.
7. **Footprint Python skill runtime** (bila dipakai) — batas resource proses terpisah.

## Keterbatasan Riset Ini

- Mayoritas klaim berlabel **Belum terverifikasi** (sumber sekunder: agregator rilis, ulasan, panduan komunitas). Verifikasi primer dilakukan untuk: lisensi SQLite (public domain), footprint SQLite, pengumuman PostgreSQL 19, lisensi Redis, catatan rilis NATS, dokumentasi Go 1.27, lisensi Python, rilis Python 3.14.8/3.14.10, lisensi LanceDB, dan rilis sqlite-vec v0.1.0.
- Angka footprint pihak ketiga berasal dari kondisi benchmark yang berbeda-beda dan **tidak dapat dibandingkan langsung** antar kandidat; dipakai hanya sebagai indikasi orde besaran.
- Beberapa detail tidak dicari karena di luar ruang lingkup trek ini: lisensi implementasi cron per distro; nomor patch terbaru GlitchTip; versi systemd terbaru; detail keamanan OTel lintas jaringan; harga/ketentuan lengkap layanan hosted.
- Konflik sumber yang belum diselesaikan: lisensi pgvector (PostgreSQL License vs Apache-2.0 — satu sumber); versi stabil Chroma (1.5.9 vs 1.6.0); lisensi Rust (Apache-2.0 vs dual MIT/Apache-2.0); Podman 6.2.0 (satu sumber tanpa tanggal). Masing-masing dicatat sebagai **Parsial** pada bagiannya.

---

## Daftar Sumber (Source Registry)

Format: `ID | sumber | jenis | tanggal akses | klaim yang didukung | label`. Tanggal akses aktual: 22–23 November 2026.

| ID | Sumber | Jenis | Tanggal akses | Klaim yang didukung | Label |
|---|---|---|---|---|---|
| S01 | sqlite.org/src/doc/tip/LICENSE.md | Dokumen resmi | 22 Nov 2026 | SQLite public domain | Terverifikasi |
| S02 | sqlite.org/copyright.html | Dokumen resmi | 22 Nov 2026 | SQLite public domain; lisensi kontribusi | Terverifikasi |
| S03 | sqlite.org/footprint.html | Dokumen resmi | 22 Nov 2026 | Ukuran library SQLite 590–750 KB (per 2023-07-04) | Terverifikasi |
| S04 | sqlite.org/about.html | Dokumen resmi | 22 Nov 2026 | SQLite ACID, zero-config, single-file | Terverifikasi |
| S05 | sqlite.org/prosupport.html | Dokumen resmi | 22 Nov 2026 | SEE berbayar US$2.000; tanpa enkripsi bawaan | Terverifikasi |
| S06 | github.com/asg017/blog (posting rilis sqlite-vec v0.1.0, 1 Agu 2024) | Blog penulis | 22 Nov 2026 | sqlite-vec MIT OR Apache-2.0; murni C; vec0; brute-force | Terverifikasi |
| S07 | postgresql.org/about/news/postgresql-19-released-3449/ | Pengumuman resmi | 22 Nov 2026 | PostgreSQL 19 rilis 19 Nov 2026 + fitur | Terverifikasi |
| S08 | wiki.postgresql.org/wiki/FAQ | Dokumen resmi | 22 Nov 2026 | PostgreSQL License (permisif, OSI-certified) | Terverifikasi |
| S09 | redis.io/legal/licenses/ | Dokumen resmi | 22 Nov 2026 | Redis 8 tri-license RSALv2/SSPLv1/AGPLv3 | Terverifikasi |
| S10 | redis.io/blog/rsalv2-sspl-announcement/ | Blog resmi | 22 Nov 2026 | Perubahan lisensi Mar 2024 | Terverifikasi |
| S11 | raw.githubusercontent.com/redis/redis/8.8/00-RELEASENOTES | Release notes | 22 Nov 2026 | Redis 8.8.4 (26 Okt 2026) | Terverifikasi |
| S12 | docs.nats.io/release-notes/ | Dokumen resmi | 22 Nov 2026 | Status lini NATS (2.15 latest, 2.14 maintained, 2.13 dilewati); kadensi ~6 bulan | Terverifikasi |
| S13 | go.dev/doc/go1.27 | Dokumen resmi | 22 Nov 2026 | Go 1.27 rilis Agu 2026; generic methods; encoding/json/v2 GA | Terverifikasi |
| S14 | docs.python.org/3.14/license.html | Dokumen resmi | 22 Nov 2026 | Python PSF License v2 | Terverifikasi |
| S15 | python.org/downloads/release/python-3148/ | Halaman rilis resmi | 22 Nov 2026 | 3.14.8 digantikan 3.14.10; CVE pada 3.14.8; PEP 779 free-threaded | Terverifikasi |
| S16 | lancedb.com | Situs resmi | 23 Nov 2026 | LanceDB Apache-2.0; embedded; format Lance; fitur pencarian | Terverifikasi |
| S17 | docs.rs/lancedb | Dokumen resmi | 23 Nov 2026 | LanceDB Apache-2.0 (header lisensi source) | Terverifikasi |
| S18 | en.wikipedia.org/wiki/SQLite | Ensiklopedia | 22 Nov 2026 | SQLite 3.54.1 (16 Okt 2026) | Belum terverifikasi |
| S19 | endoflife.date/redis | Agregator rilis | 22 Nov 2026 | Redis 8.10.3 (26 Okt 2026); 8.10 GA 29 Jul 2026 | Belum terverifikasi |
| S20 | github.com/pgvector/pgvector (via sumber sekunder) | Repo | 22 Nov 2026 | pgvector v0.8.7 (1 Okt 2026); HNSW/IVFFlat; CVE-2026-103484 | Belum terverifikasi |
| S21 | TerminalSkills SKILL.md (pgvector) | Dokumen sekunder | 22 Nov 2026 | Klaim lisensi pgvector Apache-2.0 (konflik dengan S20) | Belum terverifikasi |
| S22 | stackscape.org | Agregator | 22–23 Nov 2026 | Versi Qdrant/Chroma/OTel/Prometheus/Grafana; star count | Belum terverifikasi |
| S23 | opentechhub.io | Agregator | 22–23 Nov 2026 | Versi Qdrant/Chroma/OTel/Grafana | Belum terverifikasi |
| S24 | selfhostmap.com | Agregator | 22–23 Nov 2026 | Versi Qdrant/Chroma/Podman; minimum RAM Qdrant/Chroma; telemetri Qdrant; tanpa auth Chroma | Belum terverifikasi |
| S25 | geekflare.com | Ulasan/benchmark | 22 Nov 2026 | Benchmark Qdrant/Chroma/pgvector (100 ribu vektor); Chroma 1.5.9; Chroma Cloud | Belum terverifikasi |
| S26 | mrpeppersdev.github.io | Perbandingan | 23 Nov 2026 | Chroma v1.6.0 (konflik); Chroma Cloud winding down 22 Nov/22 Des 2026 | Belum terverifikasi |
| S27 | aifoss.dev | Panduan | 23 Nov 2026 | Minimum RAM Qdrant (dev 2 GB, prod 4 GB); fitur Qdrant | Belum terverifikasi |
| S28 | primcast.ro | Panduan | 23 Nov 2026 | Rumus capacity planning Qdrant; contoh 1 jt × 768 ≈ 3,7 GB; RabbitMQ 4.4.0 & minimum 4 CPU/4 GiB | Belum terverifikasi |
| S29 | anaroq.com | Panduan | 23 Nov 2026 | Image Qdrant ~0,19 GiB; rumus capacity planning | Belum terverifikasi |
| S30 | motiontic.com | Ulasan | 23 Nov 2026 | Qdrant v1.20.0/1.20.2; Series B US$50 jt | Belum terverifikasi |
| S31 | vdf.ai | Ulasan | 23 Nov 2026 | Sizing Chroma ~0,245 jt embedding/GB; hybrid search Chroma Cloud | Belum terverifikasi |
| S32 | anchorterminal.com | Ulasan | 23 Nov 2026 | LanceDB rilis 29 Okt 2026; ~12 ribu star; tanpa telemetri | Belum terverifikasi |
| S33 | lucagattoni.github.io | Analisis repo | 23 Nov 2026 | mem0 v2.2.1/ts-v3.3.1 (25 Sep 2026); ~69 ribu star; graph store dihapus Apr 2026 | Belum terverifikasi |
| S34 | memoryatlas.dev | Perbandingan | 23 Nov 2026 | Arsitektur & self-host mem0; harga hosted | Belum terverifikasi |
| S35 | agentgid.com | Perbandingan | 23 Nov 2026 | mem0 unduhan mingguan; 23+ integrasi | Belum terverifikasi |
| S36 | threadlessai.com | Artikel | 23 Nov 2026 | Zep CE dihentikan 2 Apr 2025; Graphiti v0.31.2 | Belum terverifikasi |
| S37 | harness-hub.org | Artikel | 23 Nov 2026 | Zep Cloud Flex US$125/bln; Graphiti Apache-2.0 | Belum terverifikasi |
| S38 | newreleases.io (cermin GitHub) | Agregator rilis | 22 Nov 2026 | NATS v2.15.3 (11 Nov 2026) | Belum terverifikasi |
| S39 | ecn-apps.com | Benchmark | 23 Nov 2026 | NATS idle ~140 MiB (klaster 3 node, JetStream) | Belum terverifikasi |
| S40 | edgewisely.com | Artikel | 23 Nov 2026 | Sengketa relicensing NATS Apr–Mei 2025; resolusi 1 Mei 2025 | Belum terverifikasi |
| S41 | kb.ekarisky.com | Panduan | 23 Nov 2026 | RabbitMQ 4.3.6 & kebijakan dukungan Broadcom; OTel Collector v0.165.0 & graduasi CNCF; Grafana AGPLv3 & CVE-2026-27876 | Belum terverifikasi |
| S42 | cloudparts.dev | Panduan | 23 Nov 2026 | BullMQ v6.5.3 & backend Postgres; Zig 0.17.0 | Belum terverifikasi |
| S43 | pkgpulse.com | Agregator | 23 Nov 2026 | BullMQ v6.5.3 (31 Okt 2026); ~9.566 star | Belum terverifikasi |
| S44 | docs.queueflow.dev | Dokumentasi | 23 Nov 2026 | River SQLite eksperimental | Belum terverifikasi |
| S45 | Interlock research (via pencarian) | Riset sekunder | 23 Nov 2026 | River v0.47.0 (31 Agu 2026); pgmq v1.13.0 (7 Sep 2026) | Belum terverifikasi |
| S46 | appstackbuilder.com | Ulasan | 23 Nov 2026 | River Pro US$125/bln; retry 25× backoff attempts^4 | Belum terverifikasi |
| S47 | techdigest.site | Profil stack | 23 Nov 2026 | Prometheus idle ~150 MB, tipikal ~500 MB; keausan flash | Belum terverifikasi |
| S48 | archlinux.org (halaman paket) | Metadata paket | 23 Nov 2026 | Prometheus 3.16.0 (5 Nov 2026); Bun 1.4.5 (19 Nov 2026); Nix 2.36.0 (19 Nov 2026) | Belum terverifikasi |
| S49 | basekick.net | Panduan | 23 Nov 2026 | Prometheus 1–2 byte/sample; kardinalitas label; retensi 15 hari | Belum terverifikasi |
| S50 | builddaily.io / software-lifecycle.com | Ulasan | 23 Nov 2026 | Grafana v13.3.1; arsitektur Grafana; CVE-2026-27876 | Belum terverifikasi |
| S51 | appsgit.com / selfhostatlas.com | Panduan | 23 Nov 2026 | Sentry self-hosted min 4 CPU/16 GB RAM/~50 kontainer; rilis 26.10.1; hard stop upgrade | Belum terverifikasi |
| S52 | posthog.com/compare/best-sentry-alternatives | Perbandingan | 23 Nov 2026 | GlitchTip MIT; 512 MB; kompatibel SDK Sentry; harga hosted | Belum terverifikasi |
| S53 | betterstack.com / dev.to | Ulasan | 23 Nov 2026 | GlitchTip v6/v6.1; DuckDB cold storage; mode all-in-one | Belum terverifikasi |
| S54 | goodgithub.com / irurueta.com / aicassindra.com | Panduan | 23 Nov 2026 | log/slog Go 1.21+; zap/zerolog; tracing Rust; structlog/loguru; pino/winston; redaksi via wrapping handler | Belum terverifikasi |
| S55 | codearchaeology.dev | Benchmark | 23 Nov 2026 | Go idle 8–15 MB, startup <10 ms; Rust idle 3–15 MB, startup <5 ms | Belum terverifikasi |
| S56 | techpulsesite.com | Perbandingan | 23 Nov 2026 | Go idle ~12 MB/binary ~8 MB; Rust idle ~4 MB/binary ~3 MB; kurva belajar | Belum terverifikasi |
| S57 | docs.getecosphere.com | Dokumentasi | 23 Nov 2026 | Binary Go 10–20 MB; Rust 1–5 MB; 10 layanan Rust ~70 MB | Belum terverifikasi |
| S58 | ruststudio.org | Benchmark | 23 Nov 2026 | Peak memory program kecil Go/Rust/Python | Belum terverifikasi |
| S59 | medium.com/@haryarrahman14 | Benchmark | 23 Nov 2026 | Beban ONNX: Python 852 MB vs Go 99 MB vs Rust 84 MB | Belum terverifikasi |
| S60 | rustvsgo.com / phoronix.com | Perbandingan | 23 Nov 2026 | Go 1.27.4 (10 Nov 2026); Rust 1.100.0 (12 Nov 2026); janji kompatibilitas Go 1 | Belum terverifikasi |
| S61 | assemblyline.org / alternativeto.net | Direktori | 23 Nov 2026 | Lisensi Go BSD-3-Clause; Rust Apache-2.0; star count; Docker/Moby Apache-2.0 | Belum terverifikasi |
| S62 | versio.io / tecadmin.net / versionlog.com | Agregator | 23 Nov 2026 | Node.js 26.13.1 LTS (10–11 Nov 2026); jadwal LTS; Docker Engine 29.10.0 | Belum terverifikasi |
| S63 | devteardown.com / pandromeda.com | Ulasan | 23 Nov 2026 | Bun 1.4.0/1.4.4; startup Node 27,2 ms vs Bun 5,1 ms; memori hello.js | Belum terverifikasi |
| S64 | jpkc.com / tertiumnon.medium.com / nesbitt.io | Artikel | 23 Nov 2026 | Akuisisi Bun oleh Anthropic 2 Des 2025; rewrite Zig→Rust Mei 2026 | Belum terverifikasi |
| S65 | fr2.rpmfind.net (metadata RPM openSUSE) | Metadata paket | 23 Nov 2026 | Ekspresi lisensi gabungan Bun (LGPL-2.1, MPL-2.0, dsb.) | Belum terverifikasi |
| S66 | oxlink.top | Artikel | 23 Nov 2026 | Laporan idle RSS Bun ~670 MB (issue #34389); ukuran biner Bun 37 MB | Belum terverifikasi |
| S67 | cloudparts.dev / blog.bokvi.com / 16idc.com | Panduan | 23 Nov 2026 | Zig 0.17.0; pre-1.0 breaking changes; ekosistem minimal; `zig cc` | Belum terverifikasi |
| S68 | ibravra.com | Panduan | 23 Nov 2026 | Podman 6.1.4/6.2.0; CVE-2026-94603 (29 Sep 2026); Docker Desktop pricing | Belum terverifikasi |
| S69 | stackscale.dev / techdows.com | Panduan | 23 Nov 2026 | Docker Engine 29.9.1/28.5.2; Desktop 4.57.0; containerd image store default 29.0 | Belum terverifikasi |
| S70 | opensourcechoice.com | Panduan | 23 Nov 2026 | Nix LGPL-2.1; Nixpkgs Core Team dibubarkan 7 Agu 2026 | Belum terverifikasi |
| S71 | endoflife.date | Agregator | 23 Nov 2026 | Nix 2.36.0; NixOS 26.05 "Yarara" (30 Mei 2026) | Belum terverifikasi |
| S72 | wiki-gateway (Wikipedia) | Ensiklopedia | 23 Nov 2026 | systemd LGPL 2.1+; Zig pindah ke Codeberg 26 Nov 2025; Podman CNCF | Belum terverifikasi |
| S73 | dlsoftware247.com / pkgsrc NetBSD | Agregator | 23 Nov 2026 | Python 3.14.10 (25 Okt 2026) | Belum terverifikasi |
| S74 | techdows.com | Ulasan | 23 Nov 2026 | Ukuran installer Python (31,7 MB / 12,1 MB); NixOS 25.11/26.05 | Belum terverifikasi |

---

*— Akhir laporan trek (d) Thread 01. Disusun 22–23 November 2026 (WIB).*
