# PETA GAP — Thread 01 IDNBot
Tanggal riset: 22–23 November 2026 (WIB)
Dokumen ini memetakan kesenjangan antara kebutuhan IDNBot (Thread 02/03) dan yang tersedia di kandidat yang diaudit, beserta masukan konkret untuk Thread 02 dan Thread 03.
Semua rekomendasi di sini berlabel **[Analisis]** kecuali dinyatakan lain.

## 1. Gap arsitektur & stack

| # | Kebutuhan IDNBot | Yang tersedia | Gap | Dampak & tindak lanjut |
|---|---|---|---|---|
| G-A1 | Core ultralight ≤256 MB + library orkestrasi | Library ringan ada di Python/TS (Referensi F, Referensi G, Referensi H); bahasa Core yang direkomendasikan trek (d) adalah Go | **Ekosistem framework agen Go belum diaudit** — tidak diketahui apakah ada library orkestrasi Go yang setara | ADR-001 tidak dapat dikunci. Riset lanjutan: Referensi F, framework agen Go lain, atau orkestrasi build-sendiri penuh di Go |
| G-A2 | Scheduler bawaan di Core | Scheduler hanya ada di runtime utuh (Referensi A, Referensi D, Referensi B, Referensi E) dan Referensi I/Referensi K; Referensi F/Referensi O menyimpannya di platform berbayar | Bila Core memakai library ringan, **scheduler adalah komponen build-sendiri wajib** (Thread 05) | Masuk scope Core v0.1; desain antrean SQLite + systemd timer (trek d) |
| G-A3 | Memori persisten ringan | Pola terfragmentasi: Markdown, SQLite FTS5, vector store server, mem0, Dream (Referensi D) | Tidak ada standar; vector store server (Qdrant/Chroma) terlalu berat untuk profil Minimal | Adopsi pola SQLite + FTS5 + Markdown (Referensi B/Referensi D); sqlite-vec untuk vektor kecil; ambang eskalasi ke Qdrant ditentukan lewat benchmark |
| G-A4 | Permission model ketat + approval tidak dapat dilewati | Hanya Referensi B (approval model kedua default) dan Referensi K (JWT + approval) yang memulai dari default relatif aman; Referensi E sandbox/approval off default | **Default aman adalah pengecualian** — hampir semua kandidat menuntut hardening aktif | Permission + approval adalah komponen build-sendiri wajib; pola Referensi C (fail-closed, audit-sebelum-aksi) diadopsi sebagai prinsip |
| G-A5 | Sandbox eksekusi tool/kode | Referensi D: bwrap opt-in (sekunder, belum terverifikasi default-nya); Referensi B/Referensi E: sandbox opsional; Referensi I: sandbox Docker | Default sandbox tiap kandidat tidak jelas; belum ada pembanding sandbox yang teruji untuk perangkat kecil | Klarifikasi default sandbox Referensi D dari docs primer; ADR-004 memilih teknologi sandbox setelah Thread 01 mengukur di perangkat target |
| G-A6 | Multi-agent | Ada di runtime utuh (Referensi A mention/ask_agent, Referensi D subagent) dan framework (Referensi F supervisor/swarm, Referensi O, Referensi K) | Multi-agent penuh di luar scope v0.1 (Thread 02) — tetapi desain Core harus tidak menutup pintu | Core v0.1 satu agen; kontrak delegasi dirancang sebagai interface (Thread 03), implementasi ditunda |
| G-A7 | Dashboard P0 | Dashboard bawaan hanya di runtime utuh (Referensi A, Referensi D WebUI); library tidak punya UI | Dashboard adalah komponen build-sendiri bila Core memakai library | Masuk scope Thread 06; WebUI Referensi D sebagai referensi perilaku |
| G-A8 | RAG / retrieval | Referensi L (300+ paket, berat), Referensi M, mem0, Graphiti — semuanya menambah dependensi besar | Tidak ada solusi RAG ultralight yang teruji; sqlite-vec pre-v1 dan brute-force saja | v0.1: retrieval berbasis SQLite FTS5 + sqlite-vec; RAG penuh ditunda hingga ambang skala terukur |

## 2. Gap bukti & pengukuran

| # | Kebutuhan | Status bukti | Tindak lanjut |
|---|---|---|---|
| G-B1 | Footprint kandidat (RAM idle/puncak, instalasi) | Semua angka dari benchmark sekunder dengan metodologi berbeda; Referensi D tidak mempublikasikan angka | Baseline Thread 01: ukur Referensi D, Referensi F, Referensi G, Referensi H, Referensi I pada konfigurasi yang sama sebelum G1 |
| G-B2 | Kualitas tier murah (Luna, Haiku 5.5, Flash-Lite, DeepSeek Flash, Small 4) | Tidak ada skor independen | Ukur pada task suite IDNBot; jangan kunci default hanya dari harga |
| G-B3 | Biaya per task ≤Rp500 | Tidak ada kandidat yang mempublikasikan biaya per task standar | Ukur pada task suite + tarif tanggal ukur; pisahkan skenario task kecil vs agen besar |
| G-B4 | Footprint Go/Rust Core | Tidak dapat diukur di VM riset (Go/Rust tidak terpasang) | Pasang Go/Rust; ukur Core Go + SQLite di VPS kecil & ARM/STB |
| G-B5 | Ambang skala sqlite-vec | Tidak diketahui kapan brute-force menjadi terlalu lambat | Benchmark latensi vs jumlah vektor; tentukan pemicu eskalasi ke Qdrant |
| G-B6 | Throughput antrean SQLite (satu penulis) | Tidak diukur | Uji beban pola kerja satu pengguna |
| G-B7 | Spesifikasi perangkat target | VPS Contabo pengguna belum diketahui; STB HG680P 2 GB (sekunder) | Konfirmasi spesifikasi VPS; ukur di ARM bila STB menjadi target |

## 3. Gap lisensi & kepatuhan

| # | Kebutuhan | Status | Tindak lanjut |
|---|---|---|---|
| G-C1 | Lisensi core Referensi I (Apache-2.0) | Parsial — tidak ada berkas LICENSE di root repo | Verifikasi dari metadata paket sebelum integrasi |
| G-C2 | Teks LICENSE Referensi Q (multi-tenant) & Referensi S (SUL) | Belum dibaca dari berkas primer | Verifikasi sebelum keputusan integrasi final |
| G-C3 | Lisensi pgvector | Konflik antar-sumber (PostgreSQL License vs Apache-2.0) | Klarifikasi dari repo primer |
| G-C4 | Kebijakan privasi Qwen/Mistral/xAI/Cohere/host Llama | Belum ditelaah | Baca sebelum data sensitif mengalir ke provider tersebut |
| G-C5 | Kepatuhan UU PDP | Checklist ada di Thread 00/03; belum ada implementasi | Thread 03 memasukkan ke threat model; Thread 08 menguji export/delete |
| G-C6 | Lisensi berubah-ubah | Referensi A berubah sekali dalam 2 bulan; NATS pernah relicensing | REA memantau perubahan lisensi; pin versi + audit batas lisensi tiap dependensi |

## 4. Gap produk & discovery

| # | Kebutuhan | Status | Tindak lanjut |
|---|---|---|---|
| G-D1 | Jawaban Q1–Q8 | Belum dijawab pengguna; draf PROVISIONAL di `DISCOVERY-DRAF-PROVISIONAL.md` | Konfirmasi pengguna sebelum G1 (Q1–Q5 wajib untuk G0) |
| G-D2 | Keputusan lisensi/distribusi IDNBot | Belum diputuskan (sebelum G1) | Menentukan kompatibilitas dependensi (mis. komponen AGPL/FSL) |
| G-D3 | Anggaran bulanan (Q6) | Belum ada angka; wajib ada plafon sementara sebelum G1 | Isi worksheet T11; angka draf provisional di dokumen discovery |
| G-D4 | Platform target v0.1 (Q5) | Belum diputuskan (VPS vs STB vs kombinasi) | Menentukan target resource, packaging, dan model lokal |
| G-D5 | SLA/stabilitas provider | Belum dievaluasi | Thread 03 memasukkan status page & riwayat insiden ke desain failover |
| G-D6 | Model lokal di perangkat pengguna | Ukuran model bergantung pada spesifikasi VPS (belum diketahui) | Konfirmasi spesifikasi; uji Ollama + Qwen3 4B di VPS |

## 5. Masukan untuk Thread 02 (PRD)
1. **Dua target biaya:** Rp500/task standar + anggaran terpisah untuk task kompleks/flagship (bukti: hanya tier 0–2 yang lolos skenario agen besar).
2. **Scheduler, permission model, dan dashboard adalah komponen build-sendiri wajib** bila Core memakai library ringan — masukkan ke scope v0.1 sebagai must-have, bukan asumsi.
3. **Requirement eksplisit dari temuan riset:** penonaktifan telemetri semua dependensi; prompt caching; redaksi PII sebelum ke cloud; larangan data sensitif ke provider tanpa ZDR (DeepSeek, tier gratis); budget cap per task & per hari; audit trail; idempotency tool.
4. **Kriteria penerimaan target angka:** semua target tetap hipotesis sampai baseline + approval (D-010); baseline adalah prasyarat G1, bukan pekerjaan sampingan.
5. **Use case v0.1 yang didukung bukti:** chat/task satu agen, scheduler, memori sesi, dashboard P0 — semuanya memiliki pembanding yang sudah terbukti di kandidat yang diaudit.

## 6. Masukan untuk Thread 03 (arsitektur)
1. **Pola arsitektur target:** satu proses, satu biner, SQLite in-process, agen sebagai konfigurasi deklaratif, approval gate (pola Referensi A/Referensi D/Referensi B).
2. **Usulan ADR:** ADR-001 Go (dengan catatan G-A1); ADR-002 SQLite + sqlite-vec; ADR-003 gateway provider-agnostic (OpenAI-compatible API sebagai antarmuka umum); ADR-004 sandbox (pending klarifikasi); ADR-005 biner statis + systemd; ADR-006 log JSON + OTel SDK tanpa backend.
3. **Gateway model wajib memiliki:** routing tier, failover (OpenRouter sebagai cadangan), budget accounting atomik, prompt caching, redaksi PII, pencatatan token/biaya per task.
4. **Threat model memasukkan:** prompt injection via learning loop/memori (pelajaran Referensi B), telemetri dependensi (pelajaran Referensi K/Referensi O/Referensi I), kebocoran via tier gratis/DeepSeek, sandbox default-off (pelajaran Referensi E).
5. **Desain untuk dua profil deployment:** Minimal/STB (nol proses tambahan) dan VPS standar (eskalasi Qdrant/PostgreSQL/NATS/Prometheus bila pemicu terpenuhi).

## 7. Kandidat tertunda REA (Thread 07)
Referensi D (audit penuh — keamanan & pemeliharaan; lisensi MIT sudah terverifikasi); Referensi Y & Referensi Z (penerus Referensi N); riset ekosistem agen Go; Kimi K3/K3.1, Z.ai GLM 5.3, ERNIE, Nemotron, Cerebras/SambaNova; AG-UI (protokol interop); Graphiti (memory graph); LanceDB (bila Core bukan Go); Bun (akuisisi Anthropic, rewrite Rust); Referensi I (lisensi core + keamanan); rilis Referensi B/Referensi E (bergerak sangat cepat); perubahan lisensi Referensi A; harga lisensi produksi pengembang Referensi C Intelligence.
