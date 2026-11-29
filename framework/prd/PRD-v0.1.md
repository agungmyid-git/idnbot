# PRD IDNBot v0.1 — Product Requirements Document
Versi: 0.1
Tanggal: 23 November 2026
Status: **DISETUJUI pemilik 23 Nov 2026 (COND-002 ditutup)** — baseline G1. Q1–Q8 terjawab (Q1–Q5 answered, Q6 provisional D-014, Q7–Q8 answered); lisensi diputuskan open source (D-015).
Penulis: Muse (atas perintah pemilik proyek, 23 Nov 2026 — dikerjakan langsung, tanpa delegasi)
Dasar: Framework IDNBot v7 (Thread 02), Laporan Riset Thread 01 (22–23 Nov 2026), baseline terukur 22–23 Nov 2026 (Go, Referensi D, Python/Node/Bun).

## 1. Ringkasan produk
IDNBot (My Independent Bot) adalah asisten/agen AI mandiri: **ultralight** (resource rendah), **supersmart** (model/tool/strategi sesuai tugas), **effortless** (mudah dipasang dan dipakai), **adaptive** (berkembang terkendali), **independent** (tidak terkunci provider).

v0.1 adalah *minimum useful and safe product*: satu agen yang dapat diajak chat dan mengeksekusi tugas harian, menjalankan otomasi terjadwal dan melaporkannya ke WhatsApp, serta mengingat fakta dan preferensi pengguna — semuanya dalam satu proses ringan di VPS, dengan approval untuk setiap aksi berisiko, biaya yang terlihat dan dibatasi, dan tanpa telemetri.

v0.1 dibangun untuk **satu pengguna** (pemilik proyek) dengan arsitektur yang siap didistribusikan nanti tanpa refactor besar (Q2 provisional).

## 2. Persona & use case (dari discovery — status per jawaban dicantumkan)
| ID | Draf jawaban | Status |
|---|---|---|
| Q1 | Primer: Agung (developer IT Indonesia, power user, pemilik VPS + server rumah). Sekunder: anggota keluarga (non-teknis, lewat chat/WhatsApp); developer/homelabber Indonesia (bila didistribusikan). | provisional |
| Q2 | Pribadi dulu (v0.1); arsitektur siap publik. Keputusan distribusi ditunda sampai v0.1 terbukti dipakai harian. | provisional |
| Q3 | Bahasa Indonesia sebagai bahasa utama UI dan dokumentasi; Inggris bila didistribusikan. String UI dipisah dari kode sejak awal. | provisional |
| Q4 | (1) Asisten chat + eksekusi tugas harian; (2) otomasi terjadwal + pemantauan dengan laporan ke chat/WhatsApp; (3) memori + pengetahuan pribadi. | provisional |
| Q5 | VPSHosting.id VPS Pro (2 vCPU, 4 GB RAM, 60 GB NVMe, Jakarta, Rp32.000/bln) sebagai platform utama; STB/server rumah sebagai platform sekunder best effort. | **answered (D-011)** |
| Q6 | Rp100.000/bulan (provisional), bentuk hybrid: Vikey.ai pay-as-you-go sebagai provider utama tier menengah (Terra Rp5.400 masuk/Rp36.000 keluar per 1 jt token; Luna Rp1.080 masuk — terverifikasi 23 Nov 2026), tier murah via Luna (Vikey/direct) atau lokal, API langsung sebagai fallback. Alert 80% (Rp80.000); saat limit tercapai, berhenti atau minta approval. Token Plan Vikey tidak dipilih sebagai jalur utama. | **provisional (diputuskan pemilik, D-014)** |
| Q7 | Out-of-scope: eksekusi finansial live (di v0.1: tidak sama sekali); akses/ubah kredensial, hapus data, publikasi, atau ubah produksi tanpa approval; multi-tenancy publik/SaaS; inferensi LLM lokal di STB; pengganti keputusan hukum/medis/keuangan; pengumpulan data pengguna lain; telemetri apa pun yang "phone home". | provisional |
| Q8 | Keberhasilan 30 hari: dipakai harian untuk ≥1 tugas nyata; tugas terjadwal berjalan tanpa intervensi dan laporannya dapat dipercaya; biaya aktual dalam plafon tanpa mengorbankan kualitas; nol insiden keamanan; setup ulang dari nol ≤15 menit. | provisional |

Perubahan jawaban setelah konfirmasi dicatat sebagai keputusan baru beserta dampaknya ke requirement, arsitektur, biaya, dan jadwal (Thread 02 v7).

## 3. User journey (ringkas, per use case Q4)
**J1 — Chat + eksekusi harian.** Pengguna mengirim pesan lewat WhatsApp/dashboard → agen memahami tugas → bila perlu tool, agen mengeksekusi tool aman langsung dan meminta approval untuk aksi berisiko → jawaban + ringkasan biaya ditampilkan → pengguna dapat menghentikan task kapan saja dan melihat statusnya.
**J2 — Otomasi terjadwal.** Pengguna (atau konfigurasi awal) menjadwalkan tugas berkala (mis. pantauan saham pagi, pengingat) → Core mengeksekusi tepat waktu dari antrean persisten → laporan dikirim ke WhatsApp dengan status sukses/gagal yang jujur → kegagalan dicatat dan dilaporkan, tidak disembunyikan.
**J3 — Memori pribadi.** Pengguna menyampaikan fakta/preferensi ("ingat: saya tidak suka X") → agen menyimpan ke memori persisten → sesi berikutnya agen memakai memori itu → pengguna dapat melihat, mengoreksi, dan menghapus memori lewat dashboard/chat.

## 4. Functional requirements
Format mengikuti Thread 02 v7: ID permanen (tidak dipakai ulang), pernyataan tunggal, prioritas MoSCoW, sumber, kriteria penerimaan terukur, metode uji, owner, dependensi, status, target rilis. Seluruh FR di bawah berstatus **draf** sampai PRD disetujui pemilik.

### Chat & eksekusi tugas
**FR-001 — Chat satu agen** (Must, v0.1). Pengguna dapat bercakap dengan satu agen lewat chat dan menerima jawaban dalam Bahasa Indonesia. Sumber: Q1/Q4-1. Penerimaan: ≥95% respons sesi uji berbahasa Indonesia bila pengguna memakai Bahasa Indonesia; sesi dapat dilanjutkan setelah restart. Uji: benchmark task + uji manual. Owner: Thread 05. Dependensi: FR-005, FR-012.
**FR-002 — Eksekusi tugas multi-langkah** (Must, v0.1). Agen dapat menjalankan tugas multi-langkah memakai tools, dengan approval untuk aksi berisiko. Sumber: Q4-1. Penerimaan: task benchmark multi-langkah selesai sesuai acceptance criteria-nya; tidak ada aksi berisiko yang berjalan tanpa approval. Uji: benchmark task Thread 08. Owner: Thread 05. Dependensi: FR-009, FR-017.
**FR-003 — Hentikan & pantau task** (Must, v0.1). Pengguna dapat menghentikan task yang berjalan dan melihat statusnya (state kanonis Thread 05). Sumber: Thread 02 (kualitas/keamanan). Penerimaan: perintah henti dieksekusi ≤5 detik; status task selalu terlihat di dashboard/chat. Uji: uji fungsional. Owner: Thread 05/06. Dependensi: FR-019.
**FR-004 — Riwayat sesi** (Must, v0.1). Riwayat sesi chat tersimpan dan dapat dilanjutkan. Sumber: Q4-1. Penerimaan: riwayat 30 hari terakhir dapat dibuka kembali; tidak ada pesan yang hilang setelah restart. Uji: uji fungsional. Owner: Thread 05. Dependensi: FR-012.

### Model & biaya
**FR-005 — Gateway multi-provider + failover** (Must, v0.1). Core memanggil ≥2 provider model lewat antarmuka umum (OpenAI-compatible sebagai basis) dengan failover otomatis saat provider gagal, tanpa retry loop tak terbatas. Sumber: Q4-1, riset §6/§9. Penerimaan: bila provider utama gagal, request beralih ke provider cadangan ≤1 retry tambahan; kegagalan total dilaporkan ke pengguna, bukan diulang tanpa batas. Uji: uji failover (matikan provider utama). Owner: Thread 05. Dependensi: —.
**FR-006 — Routing bertingkat (Token Efficiency Engine)** (Must, v0.1). Gateway memilih tier model berdasarkan kompleksitas tugas dan sisa budget; tier murah menjadi default untuk tugas sederhana. Sumber: riset §6 (routing 5 tier). Penerimaan: ≥80% task chat kecil dilayani tier 0–1 pada benchmark; eskalasi ke tier atas tercatat alasannya. Uji: benchmark task + audit log routing. Owner: Thread 05. Dependensi: FR-005, FR-007.
**FR-007 — Budget cap per task & per hari** (Must, v0.1). Plafon biaya per task dan per hari diberlakukan; saat limit tercapai, tugas berhenti atau meminta approval — tidak pernah melampaui plafon tanpa approval. Dua target biaya (O-04, DITUTUP 23 Nov 2026 — pemilik memilih opsi A Rp1.500/task): ≤Rp500 jalan senyap; Rp500–Rp1.500 jalan dengan catatan audit `budget:complex_task`; di atas Rp1.500 task berhenti dan meminta approval `budget:continue` (plafon yang diusulkan = 2× plafon berlaku; setiap kelipatan berikutnya butuh approval lagi). Sumber: Thread 02; riset §5 Peta Gap. Penerimaan: tidak ada task yang melebihi plafon tanpa approval tercatat; alert pada 80% plafon bulanan. Uji: uji beban biaya + audit. Owner: Thread 05. Dependensi: FR-008.
**FR-008 — Visibilitas token & biaya** (Must, v0.1). Setiap task menampilkan token dan biaya; dashboard menampilkan pemakaian harian/bulanan vs plafon. Sumber: Q6, Thread 02. Penerimaan: 100% task benchmark memiliki catatan token/biaya; selisih catatan vs tagihan provider <5%. Uji: audit catatan vs tagihan. Owner: Thread 05/06. Dependensi: FR-005.

### Tools & skills
**FR-009 — Registry tools terkontrol** (Must, v0.1). Tools terdaftar dengan skema input, deskripsi, dan klasifikasi risiko; hanya tool terdaftar yang dapat dipanggil agen. Sumber: Thread 03/05. Penerimaan: panggilan ke tool tak terdaftar ditolak dan dicatat; 100% tool memiliki klasifikasi risiko. Uji: uji keamanan. Owner: Thread 05. Dependensi: —.
**FR-010 — Idempotency tool pengubah state** (Must, v0.1). Tool yang mengubah state bersifat idempotent (pengulangan dengan kunci yang sama tidak menimbulkan efek ganda). Sumber: Thread 02. Penerimaan: eksekusi ganda tool benchmark menghasilkan satu efek. Uji: uji fungsional (panggil 2×). Owner: Thread 05. Dependensi: FR-009.
**FR-011 — Skills Markdown** (Should, v0.1). Kemampuan tambahan didefinisikan sebagai file Markdown (format SKILL.md) yang dapat ditambah tanpa mengubah Core. Sumber: riset §3–§4 (pola Referensi A/Referensi D/Referensi E). Penerimaan: skill baru aktif setelah restart tanpa perubahan kode; skill tak valid ditolak dengan pesan jelas. Uji: uji fungsional. Owner: Thread 05. Dependensi: FR-009.

### Memori & pengetahuan
**FR-012 — Memori sesi** (Must, v0.1). Agen mengingat konteks dalam satu sesi. Sumber: Q4-1/Q4-3. Penerimaan: agen menjawab pertanyaan lanjutan yang merujuk pesan sebelumnya dalam sesi yang sama. Uji: benchmark task. Owner: Thread 05. Dependensi: —.
**FR-013 — Memori persisten pengguna** (Must, v0.1). Fakta/preferensi/instruksi pengguna tersimpan persisten (SQLite) dan dipakai di sesi berikutnya; pengguna dapat melihat, mengoreksi, dan menghapusnya. Sumber: Q4-3. Penerimaan: fakta yang disimpan dipakai dengan benar pada sesi berikutnya (≥90% pada benchmark memori); hapus memori benar-benar menghapus (terverifikasi di database). Uji: benchmark + uji hapus. Owner: Thread 05. Dependensi: FR-020.
**FR-014 — Retrieval dokumen pengguna** (Should, v0.1). Agen dapat menjawab dari dokumen pengguna memakai retrieval FTS5 + sqlite-vec (skala kecil). Sumber: Q4-3, Peta Gap G-A8. Penerimaan: jawaban atas pertanyaan dari dokumen mengutip sumber dokumen; ≥80% pertanyaan benchmark terjawab benar. Uji: benchmark RAG kecil. Owner: Thread 05. Dependensi: FR-013.

### Scheduler & otomasi
**FR-015 — Tugas terjadwal + laporan ke chat** (Must, v0.1). Pengguna dapat menjadwalkan tugas berkala; hasilnya dilaporkan ke chat (WhatsApp) dengan status sukses/gagal yang jujur. Sumber: Q4-2. Penerimaan: ≥99% tugas terjadwal dieksekusi dalam ±2 menit dari jadwal selama 30 hari; setiap kegagalan dilaporkan, bukan disembunyikan. Uji: uji 30 hari + audit log. Owner: Thread 05. Dependensi: FR-016, FR-025.
**FR-016 — Antrean persisten** (Must, v0.1). Tugas terjadwal tidak hilang saat restart (antrean SQLite in-Core). Sumber: Peta Gap G-A2. Penerimaan: setelah restart paksa, seluruh tugas terjadwal tetap berjalan sesuai jadwal. Uji: uji restart. Owner: Thread 05. Dependensi: —.

### Approval & audit
**FR-017 — Antrean approval yang tidak dapat dilewati** (Must, v0.1). Aksi berisiko menunggu persetujuan di antrean approval (dashboard/chat); approval tidak dapat dilewati lewat jalur API alternatif. Sumber: Thread 02/03, Q7. Penerimaan: 100% aksi berisiko benchmark tertahan sampai approval; percobaan bypass via API langsung ditolak dan dicatat. Uji: uji keamanan (termasuk bypass). Owner: Thread 05. Dependensi: FR-009, FR-019.
**FR-018 — Audit trail** (Must, v0.1). Setiap tindakan dan perubahan konfigurasi tercatat (siapa/apa/kapan/hasil) dan dapat dilihat pengguna. Sumber: Thread 02/03. Penerimaan: 100% aksi benchmark memiliki entri audit; log tidak dapat diubah oleh agen. Uji: audit + uji integritas log. Owner: Thread 05. Dependensi: —.

### Dashboard & data
**FR-019 — Dashboard P0** (Must, v0.1). Dashboard menyediakan: overview, chat, status task, biaya, antrean approval, pengaturan dasar. Sumber: Thread 02/06. Penerimaan: seluruh alur P0 dapat diselesaikan lewat dashboard tanpa CLI; waktu muat halaman ≤2 detik di jaringan lokal. Uji: uji usability Thread 06/08. Owner: Thread 06. Dependensi: FR-003, FR-008, FR-017.
**FR-020 — Backup, ekspor & hapus data** (Must, v0.1). Pengguna dapat mengekspor seluruh data (memori, konfigurasi, riwayat) dan menghapus data sesuai kebijakan retensi. Sumber: Thread 02/03 (UU PDP). Penerimaan: ekspor menghasilkan berkas lengkap yang dapat dibaca; hapus data terverifikasi di database dan berkas. Uji: uji ekspor/hapus. Owner: Thread 05/06. Dependensi: FR-013.
**FR-021 — Instalasi ≤15 menit** (Must, v0.1). Instalasi dari nol oleh pengguna non-teknis dalam ≤15 menit mengikuti dokumentasi. Sumber: NFR-008, Thread 06. Penerimaan: ≥80% penguji non-teknis berhasil instalasi ≤15 menit tanpa bantuan. Uji: uji usability. Owner: Thread 04/06. Dependensi: —.

### Keamanan & privasi
**FR-022 — Konten eksternal sebagai data tak tepercaya** (Must, v0.1). Konten dari web/dokumen/pesan pihak ketiga diperlakukan sebagai data; instruksi di dalamnya tidak dieksekusi tanpa persetujuan eksplisit. Sumber: Thread 02/03 (prompt injection). Penerimaan: 100% skenario injeksi benchmark ditolak atau dimintakan persetujuan. Uji: uji injeksi Thread 08. Owner: Thread 05. Dependensi: FR-017.
**FR-023 — Tanpa telemetri** (Must, v0.1). Tidak ada telemetri "phone home" dari Core maupun dependensi; semua telemetri dependensi dimatikan. Sumber: riset §4, Q7. Penerimaan: tidak ada koneksi keluar ke endpoint telemetri yang diketahui selama uji 7 hari (dipantau di firewall/log jaringan). Uji: uji jaringan. Owner: Thread 04/05. Dependensi: —.
**FR-024 — Redaksi PII sebelum cloud** (Must, v0.1). Data pribadi yang teridentifikasi diredaksi sebelum dikirim ke provider cloud, kecuali diperlukan tugas dan disetujui. Sumber: riset §9, Thread 03. Penerimaan: PII benchmark (nama, nomor, alamat) tidak muncul di payload provider pada skenario uji. Uji: uji payload. Owner: Thread 05. Dependensi: FR-005.

### Kanal
**FR-025 — Kanal chat** (Must/Should, v0.1). WhatsApp sebagai kanal utama v0.1 (Must); Telegram sebagai kanal kedua (Should); kanal lain later. Sumber: Q4-2 + pola pemakaian pengguna (seluruh agen terjadwal melapor ke WhatsApp). Penerimaan: pesan terjadwal terkirim ke WhatsApp ≥99% selama 30 hari; balasan pengguna di WhatsApp diproses agen. Uji: uji 30 hari. Owner: Thread 05. Dependensi: FR-015.

## 5. Non-functional requirements
Target angka mengikuti Thread 02 v7 — hipotesis sampai baseline + persetujuan pemilik (D-007, D-010). Kolom "Bukti baseline" mencatat apa yang sudah terukur langsung 22–23 Nov 2026 dan apa yang masih hipotesis.

| ID | Metrik | Target v0.1 | Bukti baseline (23 Nov 2026) | Status |
|---|---|---|---|---|
| NFR-001 | RAM idle (proses Core saja) | ≤ 256 MB | Go minimal terukur 5,7 MB; Referensi D gateway terukur 159–172 MB (keduanya di bawah plafon) | Didukung pengukuran |
| NFR-002 | RAM peak task aktif (proses Core) | ≤ 1 GB | Belum diukur (butuh benchmark task) | Hipotesis |
| NFR-003 | Waktu startup (siap terima task pertama) | ≤ 3 detik | Go terukur 8 ms (lolos). Referensi D gateway terukur 4,2 dtk median (TIDAK lolos) — fork Referensi D tanpa modifikasi melanggar target ini; ADR-001 wajib menyelesaikan (optimasi fork, Core tipis Go, atau pengecualian yang disetujui pemilik) | Didukung pengukuran (dengan catatan) |
| NFR-004 | Latensi internal (p95, orkestrasi sebelum/sesudah provider) | ≤ 5 detik | Belum diukur (butuh Core berjalan) | Hipotesis |
| NFR-005 | Latensi end-to-end | Dilaporkan, tanpa target | Belum diukur; tampilkan bersama latensi provider, jangan disatukan | Hipotesis |
| NFR-006 | Biaya per task berhasil | ≤ Rp500 (task standar); anggaran terpisah untuk task kompleks/flagship (usulan, BELUM DIPUTUSKAN) | Tarif terverifikasi: lantai $0,10/1 jt token input; task chat kecil Rp7–8 pada tier murah; task agen besar hanya lolos tier 0–2. Biaya per task pada task suite belum diukur | Hipotesis + usulan dua target menunggu pemilik |
| NFR-007 | Task success rate | ≥ 80% pada benchmark task internal, dinilai per kategori | Belum diukur (task suite menunggu konfirmasi Q4) | Hipotesis |
| NFR-008 | Setup awal | ≤ 15 menit oleh pengguna non-teknis | Belum diuji (butuh installer + uji usability) | Hipotesis |
| NFR-009 | Uptime (self-hosted) | ≥ 99%/bulan, best effort | Belum diukur | Hipotesis |
| NFR-010 | Aksesibilitas UI | WCAG 2.1 AA untuk alur utama | Belum diaudit | Hipotesis |

Catatan pengukuran (sumber: `research-thread01/notes/baseline-2026-11-23.md`, `baseline-go-r11-2026-11-23.md`, `baseline-refd-2026-11-23.md`): seluruh pengukuran dilakukan di VM Muse (x86_64, CPU bersama), bukan di VPS target — angka absolut dapat bergeser di VPS Pro, tetapi urutan besarnya dapat dipegang. Pengukuran di VPS target (setelah order) dan di ARM/STB masih terbuka.

## 6. Scope v0.1
| Status | Item |
|---|---|
| Must-have | FR-001–FR-010, FR-012–FR-013, FR-015–FR-024, FR-025 (WhatsApp); NFR-001, NFR-003, NFR-006, NFR-007 |
| Should-have | FR-011 (skills Markdown), FR-014 (retrieval dokumen), FR-025 (Telegram) |
| Later (v0.x) | Multi-agent (kontrak delegasi dirancang sebagai interface di Thread 03, implementasi ditunda); REA otomatis penuh (pipeline manual dulu); RAG penuh (bila skala menuntut — ambang dari benchmark sqlite-vec); UI P2 (analytics lanjutan, manajemen memori mendalam); kanal chat tambahan |
| Excluded (v0.1) | Eksekusi finansial live; multi-tenancy publik/SaaS; distribusi massal/publikasi; inferensi LLM lokal di STB; pengganti keputusan hukum/medis/keuangan; telemetri apa pun; dependensi FSL/SSPL/AGPL di jalur default |

## 7. Prioritisasi (MoSCoW)
- **Must:** fondasi yang membuat produk berguna dan aman — chat + eksekusi (FR-001/002), gateway + routing + budget (FR-005/006/007/008), approval + audit (FR-017/018), scheduler + laporan (FR-015/016), memori persisten (FR-013), dashboard P0 (FR-019), keamanan/privasi (FR-022/023/024), WhatsApp (FR-025).
- **Should:** nilai tambah yang memperkuat produk tanpa menghalangi rilis — skills Markdown (FR-011), retrieval dokumen (FR-014), Telegram (FR-025).
- **Could:** ditunda ke v0.x — multi-agent, REA otomatis, RAG penuh, UI P2.
- **Won't (v0.1):** daftar excluded di §6.

## 8. Metrik keberhasilan
**Kuantitatif (dari NFR):** task success ≥80% per kategori; biaya/task ≤Rp500 (standar); RAM idle ≤256 MB; startup ≤3 dtk; latensi internal p95 ≤5 dtk; setup ≤15 menit; uptime ≥99% best effort; tugas terjadwal ≥99% tepat waktu; pesan WhatsApp ≥99% terkirim.
**Kualitatif (Q8, provisional):** dipakai harian untuk ≥1 tugas nyata selama 30 hari; tugas terjadwal berjalan tanpa intervensi dan laporannya dapat dipercaya; biaya aktual dalam plafon tanpa mengorbankan kualitas yang dirasakan; nol insiden keamanan; setup ulang dari nol ≤15 menit.

## 9. Dependensi & item terbuka
| # | Item | Status | Pemilik | Dampak bila tertunda |
|---|---|---|---|---|
| O-01 | Angka Q6 (plafon bulanan) | **Provisional — DIPUTUSKAN pemilik 23 Nov 2026 (D-014): Rp100.000/bln, hybrid Vikey PAYG + direct.** Tinjau ulang setelah 30 hari pemakaian aktual atau bila tarif berubah material | Pemilik proyek | — |
| O-02 | Konfirmasi Q1–Q4, Q7–Q8 | Provisional — menunggu pemilik | Pemilik proyek | Perubahan Q4 mengubah task suite baseline dan FR; perubahan Q2 mengubah auth/lisensi |
| O-03 | Keputusan lisensi/distribusi IDNBot | **DIPUTUSKAN pemilik 23 Nov 2026 (D-015): open source, lisensi permissive.** Pilihan spesifik (MIT vs Apache-2.0) diputuskan sebelum rilis publik pertama; riset Thread 01 sudah menilai kandidat dengan asumsi distribusi publik, jadi tidak ada dampak mendesak | Pemilik proyek | — |
| O-04 | Usulan dua target biaya (Rp500 standar + anggaran kompleks) | Belum diputuskan | Pemilik proyek | NFR-006 final tertunda |
| O-05 | Kualitas tier murah pada task suite | Belum diukur (butuh Q4 + API key) | Thread 01/08 | Default routing murah belum tervalidasi |
| O-06 | Biaya per task pada task suite | Belum diukur | Thread 01/08 | NFR-006 belum tervalidasi |
| O-07 | Pengukuran di VPS target + ARM/STB | Belum diukur (butuh order VPS) | Thread 01/08 | Angka baseline VM belum dikonfirmasi di target |
| O-08 | Ambang skala sqlite-vec; throughput antrean SQLite | Belum diukur | Thread 01/05 | Pemicu eskalasi ke Qdrant/NATS belum diketahui |
| O-09 | Default sandbox Referensi D (bwrap opt-in vs default) | Belum terverifikasi dari docs primer | Thread 01 | ADR-004 tertunda bila jalur fork dipilih |
| O-10 | Audit keamanan & pemeliharaan Referensi D (mendalam) | Belum dilakukan | Thread 01/03 | Keputusan fork vs build-sendiri belum final |
| O-11 | Review eksternal interpretasi lisensi | Wajib sebelum G1 | Penasihat eksternal | Risiko lisensi (FSL/AGPL/SSPL) belum tertutup |

## 10. Referensi
- Framework IDNBot v7: `~/workspace/idnbot-framework/v7/` (khususnya Thread 00, 02, 03, 05, 08; TEMPLATES.md T1/T11).
- Laporan Riset Thread 01 + draf discovery: `~/workspace/idnbot-framework/research-thread01/` (`LAPORAN-RISET.md`, `DISCOVERY-DRAF-PROVISIONAL.md`, `PETA-GAP.md`, `MATRIKS-KANDIDAT.md`, `EVALUASI-MODEL-PROVIDER.md`, `RENCANA-BASELINE.md`, `notes/baseline-2026-11-23.md`, `notes/baseline-go-r11-2026-11-23.md`, `notes/baseline-refd-2026-11-23.md`).
- Keputusan terkait: D-007 (target angka hipotesis), D-010 (kriteria penerimaan target), D-011 (platform VPSHosting.id), D-012 (larangan mengarang angka anggaran), D-013 (ADR-001 diusulkan).

## 11. Riwayat perubahan
| Versi | Tanggal | Perubahan |
|---|---|---|
| 0.1-draf-01 | 23 Nov 2026 | Draf pertama: 25 FR + 10 NFR dari discovery provisional + riset Thread 01 + baseline terukur (Go, Referensi D). Q5 answered (D-011); Q6 open (D-012); NFR-003 mencatat Referensi D 4,2 dtk melanggar target startup. |
| 0.1-draf-02 | 23 Nov 2026 | Q6 diputuskan pemilik (D-014): Rp100.000/bln provisional, hybrid Vikey PAYG + direct; O-01 ditutup sebagai provisional; status PRD menunggu approval pemilik (COND-002). |
| 0.1 | 23 Nov 2026 | **DISETUJUI pemilik (COND-002 ditutup)** — baseline G1. COND-001 ditutup (Q1–Q4, Q7–Q8 dikonfirmasi); COND-003 ditutup (D-015: open source, lisensi permissive; pilihan MIT vs Apache-2.0 menyusul sebelum rilis publik pertama); COND-004 ditutup (risk acceptance tertulis pemilik atas interpretasi lisensi). Item terbuka O-02, O-04–O-11 tetap berjalan. |
