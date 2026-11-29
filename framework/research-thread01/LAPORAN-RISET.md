# LAPORAN RISET — Thread 01 IDNBot
Proyek: IDNBot (My Independent Bot) — asisten/agen AI ultralight, supersmart, effortless, provider-agnostic
Tanggal riset: 22–23 November 2026 (WIB)
Disusun oleh: Koordinator Thread 01 + 4 trek riset paralel (a–d)
Kerangka acuan: `~/workspace/idnbot-framework/v6/01-RESEARCH-AND-TECHNICAL-AUDIT.md`
Status: Laporan riset Thread 01 — dasar untuk PRD (Thread 02) dan arsitektur (Thread 03). Bukan bukti bahwa IDNBot telah dibangun, diuji, atau patuh hukum. Semua target angka produk tetap hipotesis (D-007, D-010).

## Cara membaca label bukti
Sesuai Thread 01 v6, setiap klaim faktual memakai satu label:
- **Terverifikasi** — sumber primer (dokumentasi resmi, repository, release notes) + tanggal akses + lokasi bukti.
- **Parsial** — sebagian aspek terverifikasi; bagian yang belum jelas disebut eksplisit.
- **Tidak tersedia** — sudah dicari di sumber primer dan tidak ditemukan; dicatat apa yang dicari dan di mana.
- **Belum terverifikasi** — klaim dari sumber sekunder (artikel, utas, agregator, benchmark pihak ketiga) yang belum dicek ke sumber primer.
- **[Analisis]** — interpretasi/rekomendasi tim riset, bukan fakta vendor.

Catatan tanggal: trek riset bekerja pada malam 22 November 2026 hingga dini hari 23 November 2026 WIB. Beberapa catatan trek menulis "23 November 2026" untuk akses yang terjadi 22 November 2026 pukul ~23.00 WIB; tanggal dalam laporan ini distandardisasi menjadi 22–23 November 2026. Harga dan lisensi selalu dicantumkan tanggalnya karena cepat berubah.

## Ringkasan eksekutif
1. **Target ultralight terbukti mungkin, tetapi tidak ada kandidat yang tinggal pakai.** Tiga runtime independen membuktikan gateway agen dapat idle di bawah 256 MB: Referensi A 64 MB (terverifikasi, dok resmi), Referensi D 160–178 MB (belum terverifikasi, benchmark sekunder), Referensi B 216–225 MiB (belum terverifikasi, benchmark sekunder). Namun tidak satu pun kandidat yang sekaligus memenuhi keempat syarat IDNBot: Core ≤256 MB, provider-agnostic, tanpa lock-in lisensi/platform, dan permission ketat. **[Analisis]**
2. **Keputusan arsitektur utama: Core tipis build-sendiri.** Rekomendasi gabungan keempat trek: bangun Core sendiri (agent loop + Token Efficiency Engine + scheduler + permission + memori SQLite) di atas satu library orkestrasi atau tanpa library sama sekali, mengikuti pola Referensi A (satu proses, satu biner, SQLite in-process). **[Analisis]**
3. **Satu-satunya kandidat reuse yang kuat: Referensi D (MIT).** 50.270 bintang, sangat aktif, fitur lengkap, tanpa telemetri. Keputusan fork vs bangun-baru ditunda sampai footprint-nya diukur langsung di baseline. **[Analisis]**
4. **Referensi A adalah benchmark arsitektur, bukan basis kode.** Lisensi FSL-1.1-ALv2 melarang pemakaian untuk produk pesaing — dan IDNBot adalah produk pesaing. Adopsi polanya, bukan kodenya. **[Analisis]**
5. **Lantai harga model jatuh ke $0,10/1 juta token input** (GPT-6 Luna, Gemini 2.5 Flash-Lite, Claude Haiku 5.5 — terverifikasi dari halaman harga resmi, 22 Nov 2026). Target Rp500/task sangat longgar untuk task chat kecil (Rp7–8 pada tier murah) tetapi ketat untuk task agen besar (20K token input): hanya tier 0–2 yang lolos. Token Efficiency Engine harus mengendalikan volume token sama pentingnya dengan memilih model. **[Analisis]**
6. **Ketegangan stack yang belum terselesaikan: Python vs Go.** Trek (a) merekomendasikan library orkestrasi Python/TypeScript (Referensi F, Referensi G, Referensi H); trek (d) merekomendasikan Go sebagai bahasa Core dan menolak Python sebagai Core. Ekosistem framework agen berbahasa Go belum diaudit — ini kesenjangan riset utama untuk Thread 03. **[Analisis]**
7. **Inferensi lokal layak di VPS, tidak layak di STB.** VPS 8 GB RAM cukup untuk model 3–4B; STB HG680P (2 GB RAM, Cortex-A53) tidak layak untuk LLM agen. Spesifikasi VPS Contabo pengguna belum diketahui — wajib dikonfirmasi. **[Analisis]**
8. **Jebakan lisensi selalu di pinggiran.** Semua core kandidat besar berlisensi MIT/Apache-2.0, tetapi risiko ada di komponen enterprise/server (Referensi F Server Elastic-2.0, `ee/` Referensi I, Referensi P enterprise Polyform, Redis RSAL/SSPL/AGPL, Referensi A FSL, Referensi Q OSL, Referensi S SUL, Referensi X AGPLv3). Audit batas lisensi tiap dependensi wajib sebelum G1. **[Analisis]**

## 1. Metode & kualitas bukti
Riset dibagi ke 4 trek paralel, masing-masing dengan sumber primer (dokumentasi resmi, repo GitHub, release notes, halaman harga resmi) yang diakses 22–23 November 2026:
- **(a) Framework agen & orkestrasi** — 14 kandidat, 42 sumber. Metadata 13 repo dan berkas LICENSE diverifikasi langsung via GitHub API.
- **(b) Platform bot/no-code & runtime** — 11 kandidat, 42 sumber. README/dokumentasi resmi dibuka langsung untuk 8 kandidat wajib.
- **(c) Model/provider & inferensi lokal** — 8 provider + agregator + 3 runtime lokal, 40 sumber. Tarif utama diverifikasi dari halaman harga resmi yang dibuka langsung.
- **(d) Datastore/memory/queue/observability & stack** — 6 kategori, 74 sumber. Lisensi kunci diverifikasi primer (SQLite, Redis, NATS, Go, Python, LanceDB).
- **Pengukuran langsung koordinator** — footprint runtime minimal (Python/Node/Bun) di VM riset; tersimpan di `notes/baseline-2026-11-23.md`.

Keterbatasan umum (berlaku untuk seluruh laporan):
- Mayoritas klaim fitur/versi/footprint berlabel **belum terverifikasi** karena berasal dari sumber sekunder atau benchmark pihak ketiga dengan metodologi berbeda — angka-angka itu tidak dapat dibandingkan secara ketat antar-sumber dan tidak boleh dipakai sebagai klaim terhadap target IDNBot.
- Harga model berubah dalam hitungan minggu (kenaikan Gemini sudah terjadwal 1 Des 2026 dan 1 Jan 2027); tarif dalam laporan ini berlaku per tanggal akses.
- Tidak ada pengukuran langsung terhadap kandidat agen (Referensi F, Referensi D, Referensi B, dsb.) dalam riset ini — pengukuran langsung adalah pekerjaan baseline berikutnya (lihat `RENCANA-BASELINE.md`).
- Ringkasan lisensi dalam laporan ini bukan nasihat hukum; review eksternal atas interpretasi lisensi wajib sebelum G1 (Thread 00).

## 2. Lanskap: tidak ada yang tinggal pakai
Peta kandidat terbagi ke tiga kelompok:
- **Runtime asisten utuh** (Referensi A, Referensi D, Referensi B, Referensi E, Referensi C): paling dekat dengan produk jadi, tetapi masing-masing membawa satu cacat fatal untuk reuse langsung — lisensi (Referensi A), footprint belum terukur (Referensi D), disk/beban lain (Referensi B), footprint + keamanan (Referensi E), arsitektur enterprise + lisensi terpisah (Referensi C).
- **Library/framework orkestrasi** (Referensi F, Referensi G, Referensi H, Referensi I, Referensi J, Referensi K, Referensi O, Referensi L, Referensi M): ringan dan permisif, tetapi scheduler, memori persisten, permission model, dan UI harus dibangun sendiri. Scheduler bawaan hanya ada di Referensi I dan Referensi K (AgentOS); Referensi F/Referensi O menyimpannya di platform berbayar.
- **Platform no-code/workflow** (Referensi Q, Referensi S, Referensi R, Referensi V, Referensi W, Referensi X, Referensi T, Referensi U): semuanya berat (minimum 1,5–4 GB RAM), berorientasi platform/workflow, dan tiga di antaranya sudah mati/berhenti (Referensi R EOL, Referensi U maintenance mode, Referensi T cloud-first).

Pola yang muncul di semua runtime ringan: **satu proses, SQLite in-process, agen sebagai konfigurasi deklaratif (Markdown), approval gate, memori berbasis Markdown/SQLite FTS5**. Pola inilah yang direkomendasikan sebagai target arsitektur Core IDNBot. **[Analisis]**

## 3. Audit lima kandidat wajib Thread 01
### 3.1 Referensi A — benchmark arsitektur (REJECT sebagai basis kode)
- Daemon satu biner (Bun, SQLite), lantai RAM **64 MB terukur** (dok resmi, 17 Okt 2026), idle 1 agen ~65–75 MB, tanpa Postgres/Redis/GPU. **Terverifikasi** ([tautan Referensi A dihapus] + README repo, 23 Nov 2026).
- Fitur lengkap: multi-agen, scheduler + misi jangka panjang, memory nightly pass, approval gate, access gate, dashboard bawaan, kanal Telegram/Discord/WhatsApp. **Terverifikasi.**
- Lisensi **FSL-1.1-ALv2** (terverifikasi, README 23 Nov 2026): boleh dipakai untuk apa pun kecuali produk pesaing; tiap versi menjadi Apache 2.0 dua tahun setelah rilis. Lisensi ini sudah berubah sekali (dari PolyForm Noncommercial sekitar awal November 2026 — parsial, tanggal pasti tidak terverifikasi). Proyek baru 2 bulan, 116 bintang, vendor tunggal.
- **Rekomendasi: REJECT sebagai basis kode; jadikan benchmark arsitektur.** Komponen MIT-nya (wa-bridge, skill/template) bebas dipakai. **[Analisis]**

### 3.2 Referensi B (Referensi B) — integrate pola
- Runtime asisten Python, MIT (terverifikasi, berkas LICENSE), 265.343 bintang (terverifikasi, GitHub API), rilis v0.23.3 (20 Nov 2026, belum terverifikasi).
- Gateway idle **216–225 MiB**, disk 2,5 GB (belum terverifikasi, benchmark sekunder rscomputers-ks.com). Cron bawaan, memori SQLite FTS5 + Markdown, approval model kedua sebagai default.
- Risiko: konteks model minimum 64k token; learning loop otonom berisiko injeksi persisten (bertentangan dengan D-003 tanpa gate review); anomali 54.243 isu terbuka yang belum dijelaskan.
- **Rekomendasi: INTEGRATE pola** (gateway + cron + SQLite FTS5 + skill Markdown), bukan reuse runtime. **[Analisis]**

### 3.3 Referensi E (dulu Referensi E/Referensi E) — reject reuse
- Runtime asisten TypeScript, MIT (terverifikasi), 395.036 bintang (terverifikasi, GitHub API), rilis 2026.11.6 (19 Nov 2026).
- Gateway idle **913 MB–1.053 MB** (belum terverifikasi, benchmark sekunder) — 4× target. 722 advisory keamanan 2026 (belum terverifikasi, sekunder); sandbox/approval off default.
- **Rekomendasi: REJECT reuse; INTEGRATE pola** (permission modes, format `SKILL.md`). **[Analisis]**

### 3.4 Referensi C (pengembang Referensi C) — reject, pantau AG-UI
- Template MIT (terverifikasi), 13.190 bintang, tetapi memori/threads bergantung pada pengembang Referensi C Intelligence berlisensi terpisah (gratis personal, berbayar produksi); arsitektur kelas enterprise (Kubernetes ~3,15 vCPU, Postgres, komputer Docker per bot).
- Governansi fail-closed terbaik di daftar ini (gateway audit-first, kebijakan CEL). **Terverifikasi** (README repo).
- **Rekomendasi: REJECT sebagai basis; pantau protokol AG-UI** untuk interop masa depan; adopsi pola keamanan sebagai prinsip. **[Analisis]**

### 3.5 Referensi D (Referensi D) — kandidat reuse utama (INTEGRATE, bersyarat)
- Runtime agen personal Python, **MIT** (terverifikasi, README repo), 50.270 bintang / 8.761 fork (terverifikasi, GitHub), v0.4.1, sangat aktif.
- Satu gateway Python, WebUI+TUI, MCP, skills, memori Dream (Markdown + Git versioning), scheduler + goals, 15+ kanal chat, tanpa telemetri, dokumentasi berbahasa Indonesia. **Terverifikasi** (README repo).
- Footprint: klaim "low" tanpa angka di sumber primer (**tidak tersedia** di README/doks); benchmark sekunder mengukur gateway idle **160–178 MB**, disk 359 MB (**belum terverifikasi**).
- Ambiguitas nama: ada "Referensi D" kedua (obot-platform/refd, host MCP, maintenance mode/arsip) — yang diaudit di sini adalah Referensi D/refd.
- **Rekomendasi: INTEGRATE — kandidat fork/adaptasi utama, dengan syarat pengukuran footprint langsung sebelum G1.** Bila Python melewati 256 MB secara material, bangun Core baru dengan pola yang sama dalam runtime lebih ringan dan jadikan Referensi D referensi perilaku. **[Analisis]**

## 4. Framework agen & orkestrasi (ringkasan trek a)
| Kandidat | Bahasa | Lisensi | Footprint (label) | Scheduler | Rekomendasi |
|---|---|---|---|---|---|
| Referensi F | Py/TS | MIT (core); server Elastic-2.0 | Instal 89 MB; puncak tugas 133 MB (belum terverifikasi) | Hanya Platform berbayar | **Integrate (utama, Python)** |
| Referensi G | Python | MIT | Puncak tugas 132 MB (belum terverifikasi) | Tidak | **Integrate (alternatif)** |
| Referensi H | TS | Apache-2.0 | Tidak tersedia ("thin toolkit") | Tidak | **Integrate (utama, TS ringan)** |
| Referensi I | TS | Apache-2.0 core (parsial); `ee/` komersial | Puncak tugas 349 MB (belum terverifikasi) | Ya | **Integrate bersyarat (TS)** |
| Referensi J | Python | Apache-2.0 | Tidak tersedia (inti ~1.000 LOC) | Tidak | **Integrate bersyarat (pola CodeAgent)** |
| Referensi K | Python | Apache-2.0 | Tidak tersedia | Ya (AgentOS) | **Integrate bersyarat (runtime)** |
| Referensi L | Python | MIT | Tidak tersedia (300+ paket) | Tidak | **Integrate (RAG saja)** |
| Referensi M | Python | Apache-2.0 | Tidak tersedia | Tidak | **Integrate opsional (RAG)** |
| Referensi N | Python | MIT | Instal 45 MB | Tidak | **Reject (diarsipkan — terverifikasi GitHub API)** |
| Referensi O | Python | MIT | Puncak 391 MB; biaya ~2× (belum terverifikasi) | Hanya AMP hosted | **Reject (Core)** |
| Referensi P | TS/Py | MIT core; enterprise Polyform | Minimum 4 GB RAM | Tidak | **Reject** |

Temuan lintas: telemetri default adalah pola industri (Referensi K, Referensi O, Referensi I) — IDNBot wajib menonaktifkan semua telemetri dependensi. Semua proyek merilis mingguan/harian — pin versi + lockfile wajib. Biaya per task ≤Rp500 tidak dapat dinilai dari sumber mana pun — wajib baseline pengukuran langsung.

## 5. Platform bot/no-code (ringkasan trek b)
| Kandidat | Lisensi | RAM minimum/idle | Status | Rekomendasi |
|---|---|---|---|---|
| Referensi Q | Referensi Q OSL (Apache 2.0 + syarat) | Min 4 GiB (terverifikasi); idle ~2,3–3 GB | Sangat aktif | **Reject** |
| Referensi R | Apache 2.0 | — | **Archived, EOL 31 Agu 2026** (terverifikasi) | **Reject** |
| Referensi S | Sustainable Use License | Direk. 4 GB; idle ~300–500 MB (belum terverifikasi) | Sangat aktif | **Reject core / Integrate eksternal** (webhook/API) |
| Referensi T | MIT (repo saat ini); v12 AGPL-3.0 | — | Cloud-first; self-host sunset | **Reject** |
| Referensi U | Apache 2.0 | Stack ML berat | **Maintenance mode** (terverifikasi) | **Reject** (adopsi ide CALM sebagai prinsip) |
| Referensi V | MIT | Min 2 GB | Aktif (IBM) | **Reject** |
| Referensi W | MIT core; ee proprietary | Min 2 vCPU/4 GB | Aktif | **Reject** |
| Referensi X | AGPLv3 | Min 2 CPU/4 GB (terverifikasi) | Sangat aktif | **Reject** |

## 6. Model/provider (ringkasan trek c)
Detail lengkap di `EVALUASI-MODEL-PROVIDER.md`. Ringkasan:
- **Lantai harga $0,10/1 jt token input** (terverifikasi, halaman harga resmi 22 Nov 2026): GPT-6 Luna ($0,10/$0,50), Gemini 2.5 Flash-Lite ($0,10/$0,40), Claude Haiku 5.5 ($0,10/$0,50, prompt ≤100K).
- **Flagship:** GPT-6.2 Astra & Claude Fable 5.2 sama-sama $8/$40; GPT-6.2 Sol & Sonnet 5.5 $2/$10; Mistral Large 4 $0,70/$2,10 (flagship termurah, terverifikasi).
- **Kualitas (Artificial Analysis Intelligence Index v5.0.1, belum terverifikasi — sekunder mengutip AA):** Fable 5.2 64,6; GPT-6.2 Astra 62,1; Gemini 4 Neon 61,4; Carbon 60,0; Opus 5.5 59,1; GPT-6.2 Sol 57,3. Tidak ada skor untuk model murah — kualitas tier murah harus diukur sendiri.
- **Privasi (pembeda nyata):** tier berbayar OpenAI/Anthropic/Google tidak memakai data API untuk training (ZDR tersedia via approval). DeepSeek menyimpan data di Tiongkok dan memakai input/output untuk training secara default, tanpa opsi ZDR — jangan kirim data sensitif ke DeepSeek (belum terverifikasi — analisis sekunder mengutip dok resmi).
- **Routing TEE yang direkomendasikan (analisis):** Tier 0 lokal (Ollama + Qwen3 4B, ~Rp0) → Tier 1 GPT-6 Luna (Rp7–8/task chat) → Tier 2 DeepSeek Flash off-peak (Rp11–82) → Tier 3 GPT-6.2 Sol/Sonnet 5.5 (Rp165) → Tier 4 flagship terbatas (Rp659, butuh budget cap/persetujuan). Kurs asumsi Rp18.300/USD.
- **Inferensi lokal:** Ollama direkomendasikan (reuse); llama.cpp cadangan footprint minimal; LM Studio ditolak untuk server headless. VPS 8 GB cukup untuk model 3–4B; STB tidak layak untuk LLM agen.

## 7. Stack pendukung (ringkasan trek d)
Rekomendasi stack v0.1 (profil Minimal/STB — **nol proses server tambahan**): **Go 1.27 + SQLite (WAL) + sqlite-vec + antrean SQLite in-Core + systemd timer + log JSON/journald + endpoint metrics + OTel SDK + biner statis + systemd service**. Seluruh stack utama berlisensi permisif (public domain/BSD/MIT/Apache-2.0).
- **Database:** SQLite (public domain, terverifikasi; library 590–750 KB) utama; PostgreSQL 19 + pgvector jalur eskalasi; Redis ditolak (RSAL/SSPL/AGPL — terverifikasi), Valkey penggantinya.
- **Vektor/memori:** sqlite-vec (MIT OR Apache-2.0) utama skala kecil; Qdrant (Apache-2.0) alternatif server bila skala menuntut (min ~1–2 GB RAM, telemetri default ON — wajib dimatikan); Chroma ditolak (tanpa auth bawaan, rilis mandek); LanceDB tertunda (tanpa klien Go); mem0 opsional; Zep ditolak.
- **Queue/scheduler:** antrean SQLite in-Core + systemd timer utama; NATS JetStream (Apache-2.0) alternatif pub/sub; RabbitMQ ditolak (min 4 GB RAM).
- **Observability:** log JSON + endpoint metrics + OTel SDK tanpa backend di v0.1; Prometheus/Grafana eskalasi VPS; Sentry self-hosted ditolak (min 16 GB RAM, ~50 kontainer, FSL); GlitchTip (MIT) opsi error tracking.
- **Bahasa Core:** Go utama (biner statis ~8–20 MB, idle ~8–15 MB, startup <10 ms — belum terverifikasi, benchmark pihak ketiga); Rust alternatif; Python ditolak sebagai Core (runtime skill opsional terisolasi); Bun dipantau via REA (diakuisisi Anthropic, rewrite Zig→Rust Mei 2026, laporan memori anomali — belum terverifikasi).
- **Packaging:** biner statis + systemd default; Podman (+Quadlet) alternatif kontainer (catat CVE-2026-94603 kritis Sep 2026 — butuh v6.1.3+); Nix ditolak untuk v0.1.

## 8. Rekomendasi konsolidasi build/reuse/integrate/reject
| Keputusan | Kandidat |
|---|---|
| **Build** (buat sendiri) | Core runtime (agent loop, TEE, scheduler, permission model, memori SQLite/FTS5, API); dashboard P0 |
| **Reuse** (pakai apa adanya) | Ollama (runtime lokal); SQLite; sqlite-vec; systemd timer/cron; log JSON + OTel SDK |
| **Integrate** (adaptasi) | Referensi D (kandidat fork utama, bersyarat pengukuran); Referensi F atau Referensi G (bila Core Python); Referensi H atau Referensi I (bila Core TS); Referensi L/Referensi M (RAG saja); provider model via gateway (OpenAI, Anthropic, Google, DeepSeek terbatas, Qwen, Mistral); OpenRouter (failover); NATS JetStream, Qdrant, PostgreSQL+pgvector, Prometheus (eskalasi VPS); Referensi S eksternal (webhook/API); pola Referensi B/Referensi E/Referensi A/Referensi C/CALM |
| **Reject** | Referensi A (basis kode — FSL); Referensi E (reuse — footprint + keamanan); Referensi C (basis — enterprise + lisensi); Referensi N (diarsipkan); Referensi O (Core); Referensi P (reuse); Referensi Q, Referensi R (EOL), Referensi T, Referensi U, Referensi V, Referensi W, Referensi X (platform berat/mati); Redis (lisensi); Chroma, Zep, RabbitMQ, Sentry self-hosted, Nix (v0.1); LM Studio (server); Grok & Cohere (untuk saat ini); inferensi lokal di STB |
| **Pantau (REA)** | Referensi Y & Referensi Z (penerus Referensi N); Bun; Referensi I (lisensi core + keamanan); Referensi B/Referensi E (rilis cepat); Kimi K3, Z.ai GLM, ERNIE, Nemotron, Cerebras/SambaNova; AG-UI; Graphiti; LanceDB (bila Core bukan Go) |

## 9. Masukan untuk Thread 02 (PRD) dan Thread 03 (arsitektur)
**Untuk Thread 02:**
- Target Rp500/task realistis untuk task kecil–menengah bila routing disiplin; untuk task agen besar, target memaksa tier ≤2 atau anggaran khusus. Pertimbangkan dua target: Rp500 untuk task standar dan anggaran terpisah untuk task kompleks/flagship. **[Analisis]**
- Draf jawaban discovery Q1–Q8 (PROVISIONAL) ada di `DISCOVERY-DRAF-PROVISIONAL.md` — wajib dikonfirmasi pengguna sebelum G1.
- Use case v0.1 yang didukung riset: chat/task execution satu agen, scheduler, memori sesi, dashboard P0 — semuanya memiliki pembanding yang sudah terbukti di kandidat yang diaudit.

**Untuk Thread 03 (usulan ADR — keputusan tetap di Thread 03):**
- ADR-001 (bahasa/runtime): Go utama; Rust alternatif; Python runtime skill opsional terisolasi. **Catatan terbuka:** bila Core Go, library orkestrasi Python/TS (Referensi F/Referensi G/Referensi H) tidak dapat dipakai in-process — ekosistem framework agen Go belum diaudit dan wajib diteliti sebelum ADR-001 dikunci.
- ADR-002 (database & storage): SQLite (+ sqlite-vec) utama; PostgreSQL + pgvector eskalasi.
- ADR-003 (model gateway): provider-agnostic via OpenAI-compatible API sebagai antarmuka umum (dipakai OpenAI, DeepSeek, Qwen, Mistral, Groq, Together, OpenRouter, xAI; Anthropic & Gemini punya format sendiri); failover, budget cap, prompt caching, redaksi PII sebagai komponen inti.
- ADR-004 (sandbox): mengikuti pola Referensi D/Referensi B (bwrap/sandbox opt-in) — verifikasi default sandbox Referensi D masih terbuka.
- ADR-005 (deployment): biner tunggal statis + systemd service default; Podman alternatif.
- ADR-006 (observability): log JSON + endpoint metrics + OTel SDK tanpa backend di v0.1; Prometheus/Grafana eskalasi VPS.

## 10. Risiko & asumsi
| ID | Risiko/asumsi | Dampak | Status |
|---|---|---|---|
| R-01 | Harga model berubah cepat (kenaikan Gemini terjadwal; DeepSeek/Groq berubah ±2×/bulan) | Estimasi biaya kedaluwarsa dalam hitungan minggu | Terbuka — pantau REA mingguan |
| R-02 | Kualitas tier murah belum terukur (tidak ada skor independen) | Default murah bisa berkualitas buruk tanpa terdeteksi | Terbuka — ukur di baseline |
| R-03 | Footprint kandidat belum terukur langsung (semua angka dari benchmark sekunder) | Keputusan fork/stack bisa salah | Terbuka — baseline sebelum G1 |
| R-04 | Lisensi berubah (Referensi A sudah berubah sekali dalam 2 bulan; NATS pernah relicensing) | Dependensi bisa menjadi tidak dapat dipakai | Terbuka — pantau REA; pin + audit batas lisensi |
| R-05 | Ketegangan Python vs Go belum terselesaikan | ADR-001 tertunda | Terbuka — riset ekosistem agen Go |
| R-06 | Spesifikasi VPS Contabo & perangkat target belum diketahui | Ukuran model lokal & target resource belum dapat dikunci | Terbuka — konfirmasi pengguna |
| R-07 | Anomali data belum dijelaskan (54.243 isu Referensi B; konflik konteks/versi di beberapa model) | Ketidakpastian kualitas data riset | Terbuka — klarifikasi di REA |
| R-08 | Asumsi kurs Rp18.300/USD (22 Nov 2026); rupiah melemah ±9% dalam 12 bulan | Anggaran rupiah bisa meleset | Terbuka — pakai buffer kurs Rp19.000–20.000/USD untuk perencanaan |

## 11. Rancangan pipeline REA & handover ke Thread 07
Paket handover REA (Thread 01 → Thread 07, setelah G1):
- **Source registry:** `SOURCE-REGISTRY.md` (200 entri: A01–A42, B01–B42, C01–C40, D01–D74, K01–K02) — rujukan pemantauan berkelanjutan.
- **Sumber yang boleh dipantau:** repo GitHub kandidat + rilis PyPI/npm masing-masing; halaman harga resmi provider (prioritas: OpenAI, Claude, Gemini, DeepSeek, Model Studio, Mistral); Artificial Analysis; pengumuman deprecation/kenaikan harga.
- **Kriteria relevansi:** perubahan lisensi, arsip/pivot proyek, advisory keamanan, angka footprint baru, perubahan harga/model, deprecation.
- **Rubrik awal:** rubrik Thread 07 v6 (1–5 pada 9 aspek; keamanan/privasi/lisensi/provenance sebagai hard gate).
- **Benchmark baseline:** `RENCANA-BASELINE.md` + `notes/baseline-2026-11-23.md`.
- **Batas legal/lisensi:** jangan reuse kode FSL/SSPL/AGPL di jalur default; review eksternal wajib untuk interpretasi lisensi sebelum G1.
- **Kandidat tertunda:** audit penuh Referensi D (lisensi sudah terverifikasi MIT oleh trek b; keamanan & pemeliharaan perlu pendalaman); Referensi Y & Referensi Z; riset ekosistem agen Go; Kimi K3, Z.ai GLM, ERNIE, Nemotron; AG-UI; Graphiti.

## 12. Pekerjaan lanjutan sebelum G1
- [ ] Ukur footprint langsung: Referensi D (instalasi, idle, 1 agen, saat turn); Referensi F, Referensi G, Referensi H, Referensi I (RAM idle/puncak, instalasi) pada konfigurasi yang sama.
- [ ] Ukur kualitas tier murah (Luna, Haiku 5.5, Flash-Lite, DeepSeek Flash, Small 4) pada task suite IDNBot.
- [ ] Ukur biaya per task pada task suite standar dengan tarif provider tanggal ukur.
- [ ] Pasang Go/Rust di lingkungan ukur; ukur Core Go + SQLite (+ sqlite-vec) di perangkat target (VPS kecil & ARM/STB).
- [ ] Riset ekosistem framework agen Go (Referensi F dkk.) untuk menyelesaikan ADR-001.
- [ ] Verifikasi lisensi core Referensi I dari metadata paket; verifikasi teks LICENSE Referensi Q (multi-tenant) dan Referensi S (SUL) dari berkas primer.
- [ ] Klarifikasi default sandbox Referensi D (`bwrap` aktif default atau opt-in) dari docs primer.
- [ ] Konfirmasi spesifikasi VPS Contabo pengguna (vCPU/RAM) dan jawaban discovery Q1–Q8.
- [ ] Verifikasi ulang tarif sekunder (Qwen Flash, Mistral Large 3/Medium 3.5, seluruh tarif xAI, tarif Llama per host) ke halaman resmi.

## Berkas terkait
- Catatan trek: `notes/a-framework-agen.md`, `notes/b-platform-bot.md`, `notes/c-model-provider.md`, `notes/d-stack-pendukung.md`, `notes/baseline-2026-11-23.md`
- `MATRIKS-KANDIDAT.md`, `EVALUASI-MODEL-PROVIDER.md`, `PETA-GAP.md`, `SOURCE-REGISTRY.md`, `DISCOVERY-DRAF-PROVISIONAL.md`, `RENCANA-BASELINE.md`
