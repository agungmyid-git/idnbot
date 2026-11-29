# Thread 01 — Riset Trek (b): Platform Bot / No-Code & Runtime

**Proyek:** IDNBot (My Independent Bot)
**Tanggal riset:** 23 November 2026 (WIB)
**Peneliti:** Trek (b) — Platform Bot/No-Code & Runtime
**Kerangka acuan:** `~/workspace/idnbot-framework/v6/01-RESEARCH-AND-TECHNICAL-AUDIT.md`
**Target IDNBot yang dipakai sebagai pembanding:** Core ultralight (RAM idle ≤256 MB, proses Core), supersmart, effortless (mudah dipasang), provider-agnostic, biaya ≤Rp500/task berhasil; pengguna akhir: developer IT Indonesia (Agung). Opsi lisensi IDNBot: open source (MIT/Apache-2.0), tertutup, atau freemium (Thread 00).

## Cara membaca label bukti

Sesuai Thread 01 v6, setiap klaim faktual memakai satu label:

- **Terverifikasi** — sumber primer (dokumentasi resmi, repository, release notes) + tanggal akses + lokasi bukti.
- **Parsial** — sebagian aspek terverifikasi; bagian yang belum jelas disebut eksplisit.
- **Tidak tersedia** — sudah dicari di sumber primer dan tidak ditemukan; dicatat apa yang dicari dan di mana.
- **Belum terverifikasi** — klaim dari sumber sekunder (artikel, ulasan, direktori) yang belum dicek ke sumber primer.

Semua sumber primer diakses pada **23 November 2026** (halaman GitHub di-crawl 22 Nov 2026 16:17 UTC = 23 Nov 2026 23:17 WIB). Harga dan lisensi selalu dicantumkan tanggalnya. Angka yang tidak ditemukan ditulis "tidak tersedia" — tidak ada angka yang dikarang.

**Catatan cakupan:** Mandat Thread 01 juga menyebut Referensi B dan Referensi E; keduanya berada di luar daftar trek (b) ini (diasumsikan ditangani trek lain) dan hanya disinggung bila relevan sebagai pembanding.

## Ringkasan eksekutif

- **Referensi A adalah bukti hidup bahwa target ultralight IDNBot dapat dicapai** — daemon satu biner, lantai RAM 64 MB terukur, tanpa Postgres/Redis/GPU — tetapi lisensinya (FSL-1.1-ALv2) melarang pemakaian untuk produk pesaing, dan IDNBot adalah produk pesaing. Jadi: **tolak sebagai basis kode, jadikan benchmark arsitektur**.
- **Referensi D (Referensi D) adalah satu-satunya kandidat reuse yang kuat**: MIT, 50.270 bintang, sangat aktif, gateway Python satu proses, WebUI+TUI, MCP, skills, memori Dream, scheduler, 15+ kanal chat, tanpa telemetri. Satu-satunya yang belum terjawab: angka footprint RAM-nya (tidak dipublikasikan) — wajib diukur pada baseline sebelum G1.
- **Referensi C (pengembang Referensi C)** tampak MIT, tetapi memori/threads-nya bergantung pada pengembang Referensi C Intelligence yang berlisensi terpisah (gratis untuk personal, berbayar untuk produksi), dan arsitekturnya kelas enterprise (Kubernetes, ~3,15 vCPU, Postgres, komputer Docker per bot) — bertolak belakang dengan ultralight.
- **Referensi Q, Referensi S, Referensi V, Referensi W, Referensi X** semuanya mematok minimum 1,5–4 GB RAM — 6–16× target IDNBot — dan berorientasi platform/workflow, bukan agen personal. Referensi S layak dipertimbangkan hanya sebagai backend workflow eksternal opsional (bukan tertanam).
- **Referensi R sudah mati** (diarsipkan 13 Agustus 2026, EOL 31 Agustus 2026), **Referensi U Open Source dalam maintenance mode**, dan **Referensi T sudah cloud-first** (tidak ada lagi runtime self-hosted versi saat ini; v12 sunset, AGPL-3.0). Ketiganya ditolak.
- **Rekomendasi teratas:** (1) bangun Core IDNBot mengikuti pola Referensi A (satu proses, satu biner, SQLite, bridge in-process) sebagai target arsitektur; (2) evaluasi Referensi D sebagai kandidat fork/adaptasi setelah pengukuran footprint; (3) siapkan integrasi opsional ke Referensi S (webhook/API) dan protokol AG-UI (Referensi C) untuk interoperabilitas masa depan.

---

## 1. Referensi A — [tautan Referensi A dihapus] ([tautan Referensi A dihapus])

**Identifikasi:** Referensi A adalah mesin agen AI multi-agen ultralight dalam satu daemon biner tunggal, dibuat pengembang Referensi A Technologies. Relevansi khusus: Agung memakai Referensi A untuk portal keluarganya (cemari.agung.my.id / cuhama.my.id / kasiah.my.id di STB bekas modem IndiHome), sehingga Referensi A adalah pembanding yang sudah dikenal pengguna, bukan sekadar kandidat teoretis. **Terverifikasi** (README repo + [tautan Referensi A dihapus]).

### Arsitektur & agent loop

- Satu proses daemon yang menampung semuanya: agen, gateway chat, tool loop, scheduler, server HTTP, dan dashboard. Agen bukan container/subproses — agen adalah direktori berkas Markdown yang dirakit menjadi prompt saat pesan tiba. **Terverifikasi** ([tautan Referensi A dihapus], diakses 23 Nov 2026).
- Alur pesan: Discord (WebSocket), Telegram (polling), WhatsApp (bridge in-process), dashboard/CLI → access gate (pesan dari orang asing tidak memulai turn dan tidak memakan panggilan model) → antrean per-chat (satu turn berjalan pada satu waktu per chat 1:1) → prompt → context → executor. Setiap langkah turn ditulis ke SQLite selagi berjalan, sehingga restart/mati listrik tidak menghilangkan progres. **Terverifikasi** (arsitektur overview).
- Runtime: Bun (tertanam di biner; `.bun-version`, `bun.lock` di repo). Dependensi langsung daemon hanya empat paket pihak ketiga: Hono (HTTP), discord.js, grammY, dan satu lagi (disebut di halaman What is Referensi A). **Terverifikasi** (repo + docs).
- External agent: Claude Code dan Codex dapat bergabung sebagai agen lewat CLI coding-nya, satu proses per agen, dimulai pada turn pertama dan dihentikan setelah 5 menit sepi. **Terverifikasi** (arsitektur overview + README).

### Tools & skill system

- Tool bawaan: baca/tulis berkas, pencarian dan fetch web, eksekusi perintah, MCP server (stdio), dan web search; tiap tool diaktifkan per agen. **Terverifikasi** (README + What is Referensi A).
- Skills: satu pool skill bersama untuk semua agen, dengan sakelar per agen; agen dapat mempelajari skill dari pekerjaan yang dilakukannya ("skills learned from work it did"); skill dan template agen bawaan di `content/` berlisensi MIT. **Terverifikasi** (README + homepage).
- Nougate: LLM gateway in-process (opsional, mati secara default; bila aktif mendengarkan di port 18256) yang memungkinkan sign-in dengan akun Claude/ChatGPT/Copilot/Gemini/Kiro sebagai ganti API key, lalu melayani model-modelnya ke agen sebagai provider. Biaya saat dibawa tapi mati: ~1,3 MB RAM. **Terverifikasi** (README).

### Memory / context

- Memori: orang, fakta, dan dokumen disimpan di perangkat; setiap percakapan difile-kan tiap malam (nightly pass: ringkasan + fakta tentang orang di dalamnya) — tetapi nightly pass mati sampai diaktifkan (`refa memory set pass on`). Agen punya `MEMORY.md` yang dipeliharanya sendiri; pencarian lewat `memory_search`, `memory_read`, `memory_analyze`, `memory_write`. **Terverifikasi** (README + FAQ + What is Referensi A).
- Angka biaya token/konteks per turn: **tidak tersedia** (dicari di halaman footprint, FAQ, dan architecture overview, 23 Nov 2026 — tidak ada angka token).

### Scheduler

- Scheduled jobs, misi jangka panjang (long missions dengan checklist yang bisa diikuti), dan webhook yang membangunkan agen saat sesuatu terjadi di tempat lain. **Terverifikasi** (README + homepage).
- Detail format jadwal (cron expression vs natural language) dan perilaku bila jadwal terlewat saat daemon mati: **tidak tersedia** (tidak ditemukan di halaman docs yang dibuka).

### Multi-agent

- Beberapa agen dalam satu daemon, masing-masing punya persona, model, chat app, dan tool sendiri. Agen dapat saling menyerahkan pekerjaan: lewat mention di chat bersama (dengan anggaran hop, `mention_max_hops` = 5) atau lewat `ask_agent` di chat 1:1. Biaya RAM per agen tambahan: ~0,4 MB; enam agen hanya 2,1 MB lebih mahal dari satu agen. **Terverifikasi** (arsitektur overview + FAQ).

### API / UI

- Dashboard web bawaan di `http://127.0.0.1:18254/` (loopback secara default): halaman Home, Chats, Agents, Memory, Skills, Automations; "Office" bergaya pixel-cat. Dashboard dan CLI berbicara ke daemon lewat HTTP control API yang sama, sehingga semua yang dilakukan dashboard dapat di-skrip. **Terverifikasi** (README + homepage + arsitektur overview).
- Kanal chat: Telegram, Discord, WhatsApp, plus dashboard. Satu nomor WhatsApp per daemon. **Terverifikasi** (README + arsitektur overview).
- Referensi A Home: aplikasi Android (ponsel 64-bit, tanpa terminal/root) dan Mac yang menjalankan Referensi A. **Terverifikasi** (README + homepage).

### Keamanan & permission model

- Approval gate: perintah yang mengubah sistem, menyentuh kredensial, atau tidak dapat dibatalkan meminta persetujuan dulu — izinkan sekali, selalu, atau tidak sama sekali — dari chat atau dashboard. **Terverifikasi** (README).
- Access gate berjalan sebelum antrean: pesan orang asing tidak memulai turn. Kredensial terenkripsi saat disimpan (at rest); percakapan, memori, dan kredensial adalah berkas di satu direktori mesin pengguna; "nothing phones home". Dashboard mendengarkan di loopback secara default. **Terverifikasi** (README + arsitektur overview).
- Keamanan: laporan kerentanan ke security@[tautan Referensi A dihapus]; tidak ditemukan SECURITY.md terpisah di root repo (dicari 23 Nov 2026). Riwayat insiden keamanan: **tidak tersedia**.
- Peringatan: agen dapat menginstal paket sistem (di container via `refa pkg install`, atau agen meminta dan pengguna menyetujui tiap perubahan kecuali agen `trusted`). **Terverifikasi** (README).

### Lisensi & kompatibilitas dengan opsi lisensi IDNBot

- **Lisensi saat ini (diakses 23 Nov 2026): Functional Source License 1.1, ALv2 Future License (FSL-1.1-ALv2).** Ringkasan README: boleh dipakai untuk apa pun kecuali produk pesaing (di rumah, homelab, kantor, perusahaan, dan disiapkan untuk klien); produk pesaing membutuhkan lisensi dari pengembang Referensi A Technologies; tiap versi menjadi Apache 2.0 dua tahun setelah dirilis; nama dan logo Referensi A adalah merek dagang (salinan yang diubah tidak boleh disebut Referensi A). Pengecualian: WhatsApp bridge (`packages/wa-bridge`) dan skill/template agen bawaan (`content/`) berlisensi MIT. Komponen Referensi A Pro tidak ada di repo. **Terverifikasi** (README repo, seksi Licence + badge FSL-1.1-ALv2).
- **Perubahan lisensi (parsial):** cuplikan hasil pencarian yang di-crawl ~15 hari sebelum riset ini menampilkan lisensi "PolyForm Noncommercial License 1.0.0" ("free for personal and other noncommercial use"), sedangkan README saat diakses 23 Nov 2026 menampilkan FSL-1.1-ALv2. Tanggal pasti perubahan tidak terverifikasi — yang pasti, lisensi proyek berusia 2 bulan ini sudah berubah sekali.
- **Kompatibilitas dengan IDNBot: TIDAK KOMPATIBEL untuk reuse/integrasi kode.** IDNBot adalah asisten/agen AI mandiri — yaitu produk yang "melakukan apa yang dilakukan Referensi A" — sehingga mendistribusikan IDNBot yang mengandung kode Referensi A (dalam bentuk apa pun: open source, tertutup, maupun freemium) memerlukan lisensi komersial dari pengembang Referensi A. Satu-satunya bagian yang bebas dipakai ulang adalah komponen MIT (wa-bridge, skill/template bawaan). Klausul konversi ke Apache 2.0 setelah 2 tahun belum membantu: Referensi A dibuat September 2026, sehingga versi paling awal baru menjadi Apache 2.0 pada September 2028.
- Kontributor wajib menyetujui CLA (pengembang Referensi A boleh memakai kontribusi di semua edisi, dengan syarat apa pun). **Terverifikasi** (README).

### Komunitas & pemeliharaan

- Repo dibuat 11 September 2026; per 23 Nov 2026: **116 bintang, 13 fork, 868 commit, 31 rilis, 104 tag**. Komunitas sangat kecil dan proyek sangat muda. **Terverifikasi** (halaman repo GitHub).
- Rilis berjalan cepat (0.7.x → 0.8.x; Router digabung ke Community sejak 0.8.28). Jumlah kontributor dan isu terbuka: **tidak tersedia** (tidak dibaca dari halaman repo pada akses ini; angka bintang/fork di atas adalah yang terverifikasi).
- Pembuatnya adalah developer Indonesia (Sutan Gading Fadhillah Nasution; tautan donasi Trakteer dan KaryaKarsa di README) — konteks yang relevan karena pengguna IDNBot juga developer Indonesia. **Belum terverifikasi** (CV di gading.dev; klaim "Creator Referensi A" di CV tersebut belum dicek ke sumber primer lain, meskipun tautan Trakteer/KaryaKarsa di README resmi menguatkannya).

### Resource footprint

- **Lantai 64 MB RAM** (first start termasuk, terukur 17 Okt 2026, linux-arm64, dari cold page cache; start memakan waktu puluhan detik pada batas itu). Idle 1 agen: ~65–75 MB resident (anonim 27,3–27,5 MB); live daemon 6 agen + 9 gateway: 117–128 MB resident. Boot peak kira-kira 2× angka istirahat. CPU idle 0,17–0,18% dari satu core (diukur ulang 8 Nov 2026). Disk: ~95 MB terinstal, unduhan 40 MB, `data/` segar 364 KB. Tiap agen tambahan ~0,4 MB. Tidak butuh Postgres, Redis, vector DB, GPU, atau model lokal. **Terverifikasi** ([tautan Referensi A dihapus] + deployment/homelab/, diakses 23 Nov 2026).
- Rekomendasi vendor sendiri: 512 MB nyaman; 1 GB bila agen bekerja lewat `exec`. External agent (coding CLI) menambah beban besar: Claude Code idle ~324–330 MB, Codex ~187–190 MB; butuh 512 MiB untuk perintah agen, sehingga perangkat 512 MB tidak mendapat external agent. Satu server MCP berbasis Node terukur 91,5 MB — lebih besar dari daemonnya sendiri (73,3 MB). **Terverifikasi** (halaman footprint + homelab).
- Edisi Community: satu akun + password lokal, SQLite in-process, konfigurasi TOML. Pro (multi-user, Sign in with pengembang Referensi A, pairing Referensi A Box) tidak publik — tidak ada unduhan/citra publik. Harga Pro dan Cloud: **tidak tersedia** (dicari di [tautan Referensi A dihapus] dan pencarian web 23 Nov 2026 — tidak ada halaman harga yang ditemukan).

### Pola token / biaya

- Biaya runtime perangkat lunak: $0 (Community gratis; biaya hanya server + API model yang dipakai). Pola pemakaian token per task: **tidak tersedia** (tidak dipublikasikan di docs yang dibuka).

### Kematangan & risiko

- Sangat muda (2 bulan), komunitas kecil (116 bintang), vendor tunggal, lisensi sudah berubah sekali, komponen Pro tertutup. Namun dokumentasi luar biasa teliti (semua angka footprint berlabel terukur dengan tanggal dan provenance), dan arsitekturnya terbukti berjalan di perangkat kecil (Pi 4 2 GB, VPS 512 MB, STB bekas modem — sesuai pengalaman pengguna sendiri).
- Risiko khusus IDNBot: memakai Referensi A sebagai basis berarti IDNBot terkunci pada lisensi FSL pesaing + roadmap vendor tunggal yang dapat mengubah syarat lagi.

### Rekomendasi: REJECT (sebagai basis kode) — jadikan BENCHMARK arsitektur

**Alasan:** lisensi FSL-1.1-ALv2 secara eksplisit melarang pemakaian untuk produk pesaing tanpa lisensi komersial, dan IDNBot adalah produk pesaing. Alasan kedua: proyek berusia 2 bulan dengan 116 bintang dan vendor tunggal terlalu rapuh sebagai fondasi.

**Trade-off & yang diadopsi:** Referensi A adalah pembuktian empiris terkuat bahwa target IDNBot (≤256 MB idle, jalan di perangkat kecil/VPS murah) realistis — Referensi A melakukannya di 64 MB. Adopsi pola desainnya (bukan kodenya): satu proses daemon, satu biner dengan runtime tertanam, SQLite in-process, bridge chat in-process (menghemat ~40 MB dibanding proses terpisah), agen sebagai direktori Markdown, approval gate, nightly memory pass, dan halaman footprint terukur sebagai standar dokumentasi. Komponen MIT-nya (wa-bridge, skill/template) boleh dipakai ulang secara sah. Pertimbangkan juga: karena Agung sudah memakai Referensi A untuk portal keluarga, IDNBot perlu diferensiasi yang jelas (atau interoperabilitas) agar tidak menjadi duplikat yang lebih lemah.

---

## 2. Referensi C — [tautan Referensi C dihapus] (open.bot)

**Identifikasi & ambiguitas nama:** "Referensi C" dipakai beberapa proyek berbeda. Yang diaudit di sini adalah **[tautan Referensi C dihapus] — platform "AI coworker" self-hostable berbasis protokol AG-UI, diumumkan 19 Agustus 2026. Proyek lain bernama Referensi C (mis. robotika open-source dan alat scraping) tidak diaudit. **Terverifikasi** ([tautan Referensi C dihapus]).

### Arsitektur & agent loop

- Bukan satu runtime agen, melainkan **workspace + lapisan governansi** di atas agen yang dibawa pengguna: "A Bot is any endpoint speaking AG-UI". Repo menyertakan contoh bot untuk Referensi F, Referensi O, Referensi I, Referensi G, Google ADK, Claude Agent SDK, Referensi Y, AWS Strands, Referensi K, Referensi L, dan lain-lain. **Terverifikasi** (README).
- Tiga bagian: (1) frontend Referensi C (Mac, Windows, web, iOS, Android, Slack, Teams); (2) backend Referensi C (API workspace, bot bawaan, komputer bot, identitas, permission, kebijakan aksi, audit; Postgres + persistent storage; deploy Kubernetes); (3) **pengembang Referensi C Intelligence** — percakapan durable, memori, Automatic Learning, layanan governansi enterprise — **berlisensi terpisah**, berjalan di Kubernetes berdampingan dengan Referensi C. **Terverifikasi** (README, seksi Architecture).
- Setiap bot mendapat "komputer" sendiri (container dengan folder + profil browser); bot dapat memakai browser, menjalankan shell di workspace-nya, dan menginstal yang dibutuhkannya. **Terverifikasi** (README, seksi Features).
- Agent loop itu sendiri milik framework agen yang dipilih pengguna (bukan milik Referensi C); Referensi C mengatur percakapan, tools, dan governansi di sekelilingnya.

### Tools & skill system

- Tools lewat MCP yang digovern: Google Drive (read-only), Notion, Parallel, Exa, Firecrawl di katalog; Composio menjadi broker ratusan aplikasi lain (Arcade sebagai alternatif). Custom MCP server harus lulus pemeriksaan URL; tool tak dikenal diperlakukan sebagai write. **Terverifikasi** (README).
- Skills adalah instruksi, bukan kapabilitas: skill personal hanya menempel pada bot milik pembuatnya; skill deployment dimiliki admin; dipanggil dengan `/` di composer. Bot yang diberi skill `skill-creator` dapat menulis skill baru bersama pengguna. **Terverifikasi** (README).

### Memory / context

- Percakapan durable dan memori hidup di **pengembang Referensi C Intelligence** (bukan di kode MIT Referensi C). Tanpa lisensi Intelligence yang valid, deployment self-hosted "refuses memory" (log `intelligence-entitlement-not-ready` saat boot). Automatic Learning memakai model key pengguna juga. **Terverifikasi** (README, seksi Configuration + Architecture).
- Di node arm64, server embeddings Intelligence tidak berjalan (amd64 saja), sehingga Memory hanya recall berbasis keyword. **Terverifikasi** (README, seksi Deploy on Kubernetes).

### Scheduler

- **Routines**: minta bot melakukan sesuatu terjadwal; berjalan sebagai pengguna, di channel tempat diminta. Batas: lantai 15 menit, maks 20 routine aktif, 10 kegagalan berturut-turut menonaktifkan routine. Server memicunya sendiri (tidak ada CronJob terpisah). **Terverifikasi** (README, seksi Features + docs/routines.md yang dirujuk).

### Multi-agent

- Bot dapat menyerahkan pekerjaan ke bot lain (disebut di `/bots/:id/setup`: "who it hands work to"); v0.0.5 menambahkan bot-to-bot handoff (nonaktif secara default sampai admin mengizinkan). **Parsial** — handoff disebut di README; detail mekanisme dan batasnya tidak dibaca penuh (belum terverifikasi dari docs/coworkers.md).

### API / UI

- Satu API untuk semua klien: REST OpenAPI 3.1 di `/api/v2/organizations/{id}/...` + kanal live WebSocket (AsyncAPI 3.1) untuk streaming run, layar bot, dan terminal. Error memakai RFC 9457 problem detail; write memakai `Idempotency-Key`. **Terverifikasi** (README, seksi API).
- Delapan permukaan per bot: Conversations, Routines, Memory, Skills, Apps, Computer, Approvals, Activity; plus Admin (people, permissions, identity providers, audit, boundaries, what-if). Aplikasi desktop (Tauri; .dmg Mac ter-notarisasi + installer Windows bertanda tangan), aplikasi mobile, Slack/Teams. **Terverifikasi** (README).
- Port layanan: app 3010, server 3001, agent-computer 4100, harness agen 4201–4214, supervisor 4500, PostgreSQL 5432. **Terverifikasi** (README, Services and ports).

### Keamanan & permission model

- Model keamanan adalah kekuatan utama proyek ini: **gateway adalah satu-satunya jalan masuk** — gateway me-resolve target dari snapshot server, mengevaluasi kebijakan, menulis baris audit, baru memanggil komputer; tidak ada jalur aksi tanpa rekaman. Kebijakan CEL, fail-closed: deny dievaluasi sebelum allow, kebijakan yang hilang tidak mengizinkan apa pun, rule rusak menolak alih-alih membuka. Kredensial terenkripsi at rest, tidak pernah dikembalikan API, disunting dari audit. Rahasia tidak pernah masuk transkrip (yang dicatat hanya bahwa rahasia diminta dan panjangnya). **Terverifikasi** (README, seksi Features).
- Sign-in: Google/Referensi N/Okta dari environment, atau SAML/OIDC perusahaan yang didaftarkan saat berjalan, dirutekan per domain email. `.env.example` memakai `REFC_SINGLE_USER=true` (satu admin, tanpa sign-in) untuk percobaan lokal; tanpa identity provider yang dikonfigurasi, server menolak start daripada menerima semua orang sebagai admin. **Terverifikasi** (README, seksi Sign in).
- Isolasi komputer: satu container per orang (opsional per bot bila "Isolated"); `COMPUTER_RUNTIME=runsc` menjalankan di bawah gVisor; mode "shared computers" pada evaluasi K8s secara eksplisit hanya untuk proof-of-concept (satu bot dapat membaca berkas orang lain). **Terverifikasi** (README).
- Telemetri/manajemen: sejak rilis setelah v1.1.2, chart menginstal management agent ke namespace `refc-system`; dengan lisensi tim, server menghubungkan instalasi ke layanan manajemen pengembang Referensi C secara otomatis (heartbeat per menit via mutual TLS: versi, digest image, migrasi DB, kesiapan pod — tanpa percakapan/prompt/rahasia/log). Dapat dimatikan (`management.enabled=false`). Ada `docs/TELEMETRY.md`. **Terverifikasi** (README).
- Catatan keamanan awal (belum terverifikasi): ulasan sekunder Agustus 2026 menyebut status alpha, default tanpa auth, dan isu terbuka soal otorisasi — tetapi README saat ini (v1.1.x) menunjukkan banyak kontrol sudah dibangun; klaim sekunder lama itu tidak lagi dapat dipakai apa adanya.

### Lisensi & kompatibilitas dengan opsi lisensi IDNBot

- **Template aplikasi Referensi C: MIT** (boleh di-fork, dimodifikasi, di-white-label). **pengembang Referensi C Intelligence: berlisensi terpisah.** Skema lisensi Intelligence (per README, diakses 23 Nov 2026): laptop/personal — lisensi lokal gratis (desktop mengurusnya; lisensi lokal berlaku 30 hari, dapat diperpanjang dengan `(perintah CLI lisensi)`); evaluasi Kubernetes — lisensi trial gratis; Kubernetes/produksi — lisensi produksi (Referensi C for Business sudah mencakup Intelligence). **Terverifikasi** (README, seksi Open source, local operation, and licensing).
- **Kompatibilitas: parsial dan menipu.** Kode MIT-nya kompatibel dengan ketiga opsi lisensi IDNBot, tetapi produk yang berfungsi penuh membutuhkan Intelligence — layanan berlisensi pengembang Referensi C yang menyimpan percakapan dan memori. IDNBot yang dibangun di atas Referensi C berarti IDNBot bergantung pada lisensi vendor lain untuk fungsi inti (memori), dan distribusi komersialnya terikat syarat pengembang Referensi C. Harga lisensi produksi Intelligence: **tidak tersedia** (dirujuk ke open.bot/plans — tidak dibuka dalam riset ini).

### Komunitas & pemeliharaan

- Repo dibuat 17 Agustus 2026; per 23 Nov 2026: **13.190 bintang, 1.650 fork, 1.446 commit, 47 rilis**. Rilis berjalan sangat cepat (v0.0.1 Agustus → v0.2.0 12 Okt 2026 → v1.1.x pada November, dirujuk di README). **Terverifikasi** (halaman repo GitHub + README). Jumlah kontributor dan isu terbuka: **tidak tersedia** (tidak dibaca pada akses ini).
- Proyek dari pengembang Referensi C (perusahaan di balik protokol AG-UI). Klaim README bahwa pengembang Referensi C "used in production by a majority of Fortune 500 companies" adalah klaim vendor, **belum terverifikasi** secara independen.

### Resource footprint

- **Tidak ada angka RAM idle yang dipublikasikan di README.** Yang terverifikasi: instalasi evaluasi Kubernetes "requests about 3.15 vCPU" (+0,4 vCPU untuk install Jobs; di EKS butuh tiga node t3.large, bukan dua). Arsitektur membutuhkan Docker, PostgreSQL, dan komputer Docker per bot (Chromium + workspace + profil browser) — kelas beban gigabyte, jauh di atas target IDNBot ≤256 MB. Ada opsi satu container (`[tautan Referensi C dihapus]` dengan `EMBEDDED_POSTGRES=on`), tetapi ukuran minimumnya dirujuk ke `docs/deployment.md` yang tidak dibuka di sini. **Parsial** — angka vCPU terverifikasi; angka RAM tidak tersedia di sumber yang dibuka.
- Kebutuhan run-from-source: Docker, Bun 1.4+, akun pengembang Referensi C (untuk Intelligence), model key. Local Intelligence adalah preview untuk macOS + Docker Desktop, bukan instalasi produksi. **Terverifikasi** (README).

### Pola token / biaya

- Biaya: server + lisensi Intelligence (produksi) + API model. Pola token per task: **tidak tersedia**.

### Kematangan & risiko

- Usia 3 bulan, 47 rilis dalam ~3 bulan (kecepatan tinggi = API/perilaku bergerak cepat), arsitektur enterprise (K8s-first), dependensi lisensi pada satu vendor untuk memori, dan kebutuhan akun pengembang Referensi C bahkan untuk menjalankan dari source. Kelebihannya: desain governansi (fail-closed gateway, audit-first, CEL policy) adalah yang paling matang di antara semua kandidat — layak dijadikan referensi desain keamanan IDNBot.

### Rekomendasi: REJECT (sebagai basis) — pantau AG-UI sebagai protokol interop

**Alasan:** footprint kelas enterprise (K8s + Postgres + komputer Docker per bot) bertentangan langsung dengan target ultralight; fungsi inti (memori, threads) bergantung pada layanan berlisensi terpisah; usia 3 bulan dengan perubahan sangat cepat.

**Trade-off & yang diadopsi:** adopsi pola governansinya sebagai referensi (gateway tunggal fail-closed, audit ditulis sebelum aksi, deny-sebelum-allow, rahasia tak masuk transkrip). Protokol **AG-UI** (terbuka; didukung Referensi F, Referensi I, Referensi G, Google, Referensi N, AWS) layak dipantau Thread 07 sebagai jalur interoperabilitas masa depan: bila IDNBot kelak mengekspos endpoint AG-UI, agen IDNBot dapat dipakai dari workspace Referensi C dan sebaliknya — tanpa mengadopsi Referensi C sebagai basis.

---

## 3. Referensi D — Referensi D/refd ([tautan dihapus])

**Identifikasi & ambiguitas nama:** Nama "Referensi D" dipakai sedikitnya dua proyek agen AI yang berbeda:

1. **Referensi D/refd** (yang diaudit di sini) — agen personal AI open-source ultralight berbahasa Python dari Data Intelligence Lab, University of Hong Kong (Referensi D). Dibuat 1 Februari 2026, 50.270 bintang.
2. **obot-platform/refd** — host MCP ("Build MCP Agents", Apache-2.0, dibuat 16 Mei 2025) yang kini berstatus **maintenance mode / arsip publik** — tidak ada pengembangan fitur lanjutan; fungsinya digantikan MCP Go SDK resmi + proyek "mmmcp". Tidak diaudit lebih jauh selain pencatatan ini. **Terverifikasi** (kedua halaman repo GitHub, diakses 23 Nov 2026).

### Arsitektur & agent loop

- **Satu gateway Python** menggerakkan WebUI, TUI, dan semua chat app — menangani sesi, tools, memori, automasi, dan kebijakan keamanan di satu tempat. Alur pesan lewat `MessageBus` async yang memisahkan kanal chat dari core agen (dari AGENTS.md fork komunitas — **belum terverifikasi** terhadap repo utama, tetapi konsisten dengan deskripsi README). **Terverifikasi** (README, seksi Architecture).
- Python 3.11+, asyncio; WebUI React/TypeScript (Vite) yang dibundel dalam paket. Python SDK (`refd/refd.py`) untuk embedding. **Terverifikasi** (README + AGENTS.md fork).
- Klaim ukuran inti "~4.000 baris" (review andrew.ooo) **belum terverifikasi** (tidak dihitung dari repo dalam riset ini).

### Tools & skill system

- Tools: baca gambar, PDF, dan berkas Office (.docx/.xlsx/.pptx); edit berkas (dengan inline diff di WebUI); MCP server (dengan OAuth bawaan + preset tanpa key); Agent Plugins; CLI Apps; image generation. **Terverifikasi** (README).
- Skills: skill bawaan + marketplace skill, dikelola di WebUI; skill dipanggil dengan `$` di TUI. **Terverifikasi** (README).
- Akses workspace per topik dengan mode akses (mis. `Restricted` untuk tugas berkas pertama). **Terverifikasi** (README, Quick Start).

### Memory / context

- **Dream**: sistem memori dua tahap (sejak v0.1.5, 6 April 2026) yang memisahkan riwayat percakapan live dari pengetahuan jangka panjang yang dikonsolidasikan; berjalan sebagai proses latar ("agent sleeping on what it learned"), disimpan sebagai berkas Markdown biasa dengan versioning Git sehingga setiap state memori dapat dipulihkan. **Terverifikasi** (README menyebut "builds long-term memory with Dream"; detail dua tahap dari release notes v0.1.5 — sekunder via whatsnew.fyi, **belum terverifikasi** ke release notes GitHub langsung).
- WebUI menampilkan pemakaian konteks per percakapan: token usage, cache reuse, dan file graph antar turn. **Terverifikasi** (README, seksi WebUI).
- Sesi, memori, dan pengaturan tinggal di `~/.refd`. **Belum terverifikasi** (review [tautan direktori dihapus], Nov 2026).

### Scheduler

- Automasi terjadwal (pengingat, laporan berkala), local trigger (`/trigger` untuk skrip dan CI job), dan sustained goals (tujuan jangka panjang); dikelola dari WebUI **Automations** dengan tampilan daftar dan kalender; heartbeat melaporkan hanya hasil yang berguna ke chat terakhir. **Terverifikasi** (README, seksi WebUI "Automate recurring work").
- Dua celah untuk pemakaian tanpa pengawasan (dari review sekunder yang mengutip docs konsep — **belum terverifikasi** ke docs primer): jadwal yang terlewat tidak di-replay, dan tugas subagent yang terinterupsi tidak diluncurkan ulang setelah restart.

### Multi-agent

- Topik "multi-agent" tercantum di repo; ada penyebutan subagent (tugas subagent yang terinterupsi) dan mention topik lain dengan `@` untuk menarik konteksnya. Mekanisme multi-agent formal (handoff antar agen, orkestrasi): **tidak tersedia** di README — tidak ditemukan deskripsi agen-ke-agen yang setara Referensi A/Referensi C. Perlu dibaca docs Architecture untuk kepastian (di luar akses ini).

### API / UI

- WebUI browser bawaan (multi-pane hingga 4 topik, fork percakapan, tema, latar kustom, diff inline, indikator konteks) + TUI terminal + CLI (`refd agent -m`, `refd onboard --wizard`, `refd gateway`). WebUI dapat diakses remote via SSH tunnel (port 8765) atau koneksi remote dari WebUI lokal. **Terverifikasi** (README).
- Kanal chat: 15+ aplikasi termasuk Telegram, Discord, Slack, Feishu, WeChat, WhatsApp, Email, Mattermost, Linear. **Terverifikasi** (README).
- Deploy: Docker/Docker Compose, systemd Linux, LaunchAgent macOS, one-click Render (butuh plan Starter berbayar untuk persistent disk). **Terverifikasi** (README, seksi Deploy).

### Keamanan & permission model

- Perintah `exec` kini di-sandbox via `bwrap` (sejak v0.1.5) dan container berjalan non-root secara default; API port bind ke localhost secara default; tool `exec` tidak lagi membocorkan environment variable host ke LLM. **Belum terverifikasi** (release notes v0.1.5 via whatsnew.fyi — sekunder).
- Namun menurut review [tautan direktori dihapus] (8 Nov 2026, mengutip docs konfigurasi — **belum terverifikasi** ke docs primer): secara default perintah shell **tidak** di-sandbox; sandbox bubblewrap (Linux) dan Seatbelt (macOS) harus diaktifkan manual; Windows tidak punya sandbox. Kontradiksi semu ini (sandbox "ada sejak v0.1.5" vs "tidak aktif secara default") perlu dicek ke docs keamanan primer sebelum G1.
- Repo memiliki `SECURITY.md`, `docker-compose.bwrap.yml`, dan CI test suite. Izin workspace per topik + mode akses (Restricted). **Terverifikasi** (daftar berkas root repo + README).
- Audit keamanan Februari 2026 menemukan isu nyata yang lalu ditambal tim (review andrew.ooo — **belum terverifikasi**).
- **Tidak ada telemetri pemakaian** (docs tidak menyebutkannya, kode tidak punya analytics client; Langfuse tracing hanya berjalan bila diaktifkan dengan key sendiri) — **belum terverifikasi** (review [tautan direktori dihapus]).

### Lisensi & kompatibilitas dengan opsi lisensi IDNBot

- **MIT License.** **Terverifikasi** (halaman repo GitHub + badge README + berkas LICENSE di root).
- **Kompatibel penuh dengan ketiga opsi lisensi IDNBot** (open source MIT/Apache, tertutup, freemium): MIT mengizinkan pemakaian, modifikasi, dan distribusi komersial dengan kewajiban tunggal mempertahankan pemberitahuan hak cipta/lisensi. Satu-satunya catatan: kontribusi PR saat ini dibatasi untuk kolaborator repo (per README, "pull requests are currently limited to repository collaborators") — fork independen lebih realistis daripada kontribusi upstream.

### Komunitas & pemeliharaan

- Repo dibuat 1 Februari 2026; per 23 Nov 2026: **50.270 bintang, 8.761 fork, 5.397 commit, 23 rilis**. Rilis terakhir **v0.4.1** (meningkatkan izin workspace, perintah ter-sandbox, pemulihan koneksi, pratinjau konteks berkas, navigasi); v0.4.0 dirilis 28 Oktober 2026. **Terverifikasi** (halaman repo + README). Jumlah kontributor dan isu terbuka: **tidak tersedia** (tidak dibaca pada akses ini; halaman kontributor menampilkan puluhan avatar).
- Maintainer: Xubin Ren dan Yongru Cheng (Referensi D). Dokumentasi multibahasa di [tautan dihapus] termasuk **Bahasa Indonesia**. Komunitas: Discord, X, WeChat, Feishu. **Terverifikasi** (README).

### Resource footprint

- Klaim vendor: "small Python core with fast startup and low memory usage — runs comfortably on a personal laptop or a modest VPS without heavyweight infrastructure". **Tidak ada angka RAM/CPU resmi yang dipublikasikan** (dicari di README dan hasil pencarian docs, 23 Nov 2026). Ini adalah kesenjangan bukti terpenting untuk kandidat ini: Python + WebUI React + gateway kemungkinan memakai ratusan MB, tetapi angka pastinya **tidak tersedia** dan wajib diukur pada baseline Thread 01 (instalasi + idle + 1 agen + turn) sebelum keputusan reuse.
- Instalasi: Python 3.11+; installer satu perintah (mengatur environment Python terisolasi sendiri); atau `uv tool install refd-ai` / `pip install refd-ai` / Docker / dari source (butuh Git + Bun untuk TUI dari checkout). **Terverifikasi** (README).

### Pola token / biaya

- Biaya perangkat lunak $0; biaya model ditanggung pengguna (cloud API: OpenRouter, Anthropic, OpenAI, Gemini, DeepSeek; OAuth subscription: OpenAI Codex, GitHub Copilot, xAI Grok; lokal: Ollama, vLLM, LM Studio). WebUI menampilkan token usage dan cache reuse per percakapan. Pola token per task sejenis: **tidak tersedia**.

### Kematangan & risiko

- Sangat aktif dan populer (50 ribu bintang dalam 9 bulan), rilis teratur, dokumentasi matang, tanpa telemetri. Risiko: (1) footprint tak terukur vs target 256 MB; (2) sandbox tidak aktif default (per review sekunder) — risiko keamanan bila kanal chat dibuka sebelum konfigurasi; (3) jadwal terlewat tidak di-replay; (4) PR dibatasi kolaborator (fork adalah jalur realistis); (5) proyek masih v0.x — API internal dapat berubah; (6) riwayat audit keamanan menunjukkan permukaan serangan nyata (eksekusi shell + kanal chat) yang harus dikelola.

### Rekomendasi: INTEGRATE — kandidat reuse utama, dengan validasi footprint

**Alasan:** satu-satunya kandidat yang sekaligus (a) MIT murni tanpa dependensi berlisensi tersembunyi, (b) arsitektur satu-gateway yang selaras dengan target ultralight/effortless, (c) komunitas besar dan pemeliharaan sangat aktif, (d) fitur lengkap yang dibutuhkan IDNBot (MCP, skills, Dream memory, scheduler, 15+ kanal, WebUI+TUI), (e) tanpa telemetri, (f) dokumentasi berbahasa Indonesia.

**Trade-off & langkah berikut:** sebelum G1, ukur footprint riil (instalasi, idle, 1 agen, saat turn) di perangkat target dan bandingkan dengan ambang 256 MB. Bila Python melewati ambang secara signifikan, dua jalur: (i) tetap fork Referensi D dan terima target RAM yang direvisi berbasis bukti (Thread 02 memperbarui target dari baseline — sesuai mandat), atau (ii) bangun Core baru mengikuti pola Referensi D/Referensi A dalam runtime yang lebih ringan, dengan Referensi D sebagai referensi perilaku. Apa pun jalurnya, adopsi pola Dream (memori Markdown berversioning Git) dan pola Automations+heartbeat. Jangan reuse sebelum sandbox default dan perilaku replay jadwal diklarifikasi dari docs primer.

---

## 4. Referensi Q — refq/refq ([tautan dihapus])

**Identifikasi:** Platform pengembangan aplikasi LLM open-source (workflow visual, RAG, agen, manajemen model, LLMOps) dari Referensi Q, dibuat 2023. Berorientasi tim/platform, bukan agen personal. **Terverifikasi** ([tautan dihapus]).

### Arsitektur & agent loop

- Platform multi-layanan: API (Python), worker, scheduler, web (Next.js), nginx, Postgres, Redis, Weaviate (vector store default), plugin daemon, code sandbox, agent backend + local agent sandbox, proxy, websocket. Agen otonom ("Agent" beta) memiliki sandbox Linux sendiri: menjalankan perintah, menginstal perangkat lunak, menangani berkas; dapat dikonfigurasi lewat formulir atau "build chat", dan dapat dipakai sebagai node Agent di dalam workflow visual. **Terverifikasi** (README: fitur Workflow, RAG, Agent, LLMOps, BaaS; komposisi container dari pengujian sekunder tailkits/rscomputers — **belum terverifikasi** hitungan pastinya terhadap docker-compose primer, tetapi konsisten antar dua sumber independen).

### Tools & skill system

- Tools dari Referensi Q Marketplace, MCP server, atau API sendiri; "skills" tercantum sebagai topik repo dan direktori `skills/`; ratusan model dari puluhan provider (termasuk model OpenAI-compatible). **Terverifikasi** (README).

### Memory / context

- Memori percakapan dan knowledge base RAG (ingestion dokumen PDF/PPT/dll, retrieval) adalah fitur inti platform; detail arsitektur memori jangka panjang agen: **tidak tersedia** di README (perlu docs primer).

### Scheduler

- Ada layanan scheduler/worker-beat di dalam stack (disebut di daftar container pengujian sekunder). Scheduler sebagai fitur pengguna (jadwal jalannya workflow/agen): **tidak tersedia** di sumber yang dibuka — tidak diverifikasi apakah Referensi Q menyediakan pemicu terjadwal untuk agen.

### Multi-agent

- Tidak ada klaim multi-agent eksplisit di README; agen berjalan sebagai aplikasi atau node workflow. Dukungan multi-agent formal: **tidak tersedia**.

### API / UI

- Konsol web visual (canvas workflow, Prompt IDE, manajemen dataset, observabilitas via Opik/Langfuse/Arize Phoenix); semua layanan dilengkapi API (Backend-as-a-Service). Referensi Q Cloud + Community Edition self-hosted + Enterprise (SSO, RBAC, SLA). **Terverifikasi** (README).

### Keamanan & permission model

- Community Edition: satu workspace. RBAC dan SSO hanya di Enterprise. Keamanan: pengungkapan kerentanan lewat GitHub Security Advisories (SECURITY.md ada). **Terverifikasi** (README).
- Telemetri (dari sumber sekunder, **belum terverifikasi**): telemetri anonim aktif default; Weaviate bawaan mengirim telemetri kecuali `WEAVIATE_DISABLE_TELEMETRY=true`; `.env` default mengaktifkan pemeriksaan update (`CHECK_UPDATE_URL`) dan plugin marketplace.

### Lisensi & kompatibilitas dengan opsi lisensi IDNBot

- **Referensi Q Open Source License** — "based on Apache 2.0 with additional conditions" (README; GitHub menampilkan lisensi "Other/NOASSERTION"). Dua kondisi tambahan (dari LICENSE, dikutip konsisten oleh banyak sumber sekunder — **belum terverifikasi** dari teks LICENSE primer dalam riset ini): (1) dilarang menjalankan layanan multi-tenant (satu tenant = satu workspace) tanpa izin tertulis Referensi Q; (2) dilarang menghilangkan logo/hak cipta Referensi Q dari konsol. **Parsial** — nama lisensi terverifikasi; isi kondisi dari sekunder.
- **Kompatibilitas: terbatas.** Untuk IDNBot open source yang didistribusikan agar tiap pengguna self-host satu workspace, lisensi ini kemungkinan dapat diterima; tetapi untuk IDNBot freemium/tertutup yang ditawarkan sebagai layanan multi-tenant berbasis Referensi Q, lisensi ini melarang tanpa izin tertulis. Referensi Q juga bukan OSI-approved license, sehingga klaim "open source" IDNBot akan bermasalah bila intinya Referensi Q.
- Harga Referensi Q Cloud (12 Nov 2026, sekunder): Sandbox gratis (200 kredit pesan), Professional $59/bln, Team $159/bln. **Belum terverifikasi**.

### Komunitas & pemeliharaan

- Dibuat 12 April 2023; per 23 Nov 2026: **161.679 bintang, 25.536 fork, 15.433 commit, 173 rilis**. Komunitas terbesar di antara semua kandidat. Rilis terakhir disebut v1.20.0 (18 Nov 2026) oleh SelfHostMap — **belum terverifikasi** ke halaman rilis GitHub; yang terverifikasi dari README: pengembangan sangat aktif (direktori `refq-agent`, `refq-agent-runtime` baru). **Parsial**.

### Resource footprint

- **Minimum resmi (README): CPU ≥2 core, RAM ≥4 GiB**; Docker Compose v2.35.0+. **Terverifikasi** (README, Quick start).
- Pengukuran independen (sekunder, **belum terverifikasi**): 15–16 container; idle ~2,3–3 GB RAM (2.257 MB idle pada Referensi Q 1.17.1 di VPS 2 vCPU/4 GiB; ~3 GB pada pengujian tailkits 12 Nov 2026); image 8–11,4 GB di disk. Empat layanan Python saja sudah menahan 1,8 GB saat idle. Server 2 GB dinyatakan tidak cukup.
- **Kesimpulan footprint: ~10× target IDNBot (256 MB)** — gagal hard gate ultralight dengan margin besar.

### Pola token / biaya

- Self-hosted Community gratis tanpa batas; biaya hanya server + API model. Pola token per task: **tidak tersedia**.

### Kematangan & risiko

- Paling matang dan paling besar komunitasnya; tetapi arsitektur platform multi-container adalah kebalikan dari ultralight; lisensi membatasi model layanan; telemetri default aktif; beban operasional tinggi (15+ container, upgrade antar minor yang sensitif — release notes 1.17.1 memperingatkan soal lompat versi minor).

### Rekomendasi: REJECT

**Alasan:** footprint minimum 4 GiB (16× target) dengan 15+ container; orientasi platform tim, bukan agen personal; lisensi membatasi layanan multi-tenant sehingga mengunci opsi freemium IDNBot; beban operasional bertentangan dengan "effortless".

**Trade-off:** Referensi Q adalah referensi yang baik untuk kualitas Prompt IDE, RAG pipeline, dan LLMOps — tetapi pelajaran itu dapat diadopsi sebagai ide tanpa mengadopsi platformnya. Tidak ada jalur integrate yang masuk akal untuk Core IDNBot.

---

## 5. Referensi R — Referensi R/Referensi R ([tautan dihapus])

**Identifikasi:** Visual builder low-code untuk aplikasi LLM dan agen (Chatflow untuk RAG single-agent, AgentFlow v2 untuk multi-agent), berbasis reff.js, TypeScript/Node.js. **Terverifikasi** ([tautan dihapus]).

### Status proyek — EOL (temuan terpenting)

- **Repo diarsipkan (Archived: Yes, Public archive)**; README diawali: "Referensi R has been archived. Refer to Future of Referensi R (#6727)". **Terverifikasi** (halaman repo GitHub, diakses 23 Nov 2026).
- Kronologi (sumber sekunder yang konsisten — **belum terverifikasi** ke pengumuman primer, tetapi status arsip repo mengonfirmasi intinya): pengembangan dihentikan 29 Juli 2026 bersama rilis final 3.1.4 (rilis perbaikan keamanan); repo diarsipkan read-only 13 Agustus 2026; dukungan resmi berakhir (EOL) 31 Agustus 2026; paket npm dan image Docker ditandai deprecated. Referensi R juga disebut telah diakuisisi Workday (fast.io — **belum terverifikasi**).
- Dibuat 31 Maret 2023; 55.583 bintang, 25.107 fork, 3.634 commit, 85 rilis. **Terverifikasi** (halaman repo).

### Ringkasan checklist (arsip — untuk referensi saja)

- **Arsitektur:** monorepo 3 modul (server Node, UI React, components integrasi node pihak ketiga); AgentFlow v2: agen multi-langkah dengan branching kondisional, pemakaian tool sekuensial, dan approval human-in-the-loop. **Terverifikasi** (README) + sekunder.
- **Tools/skills:** node Referensi F/Referensi L; tool dan memori dirangkai visual; RAG. **Belum terverifikasi** detailnya (docs tidak dibuka karena proyek EOL).
- **Memory:** node memori Referensi F (buffer/window) — **belum terverifikasi**.
- **Scheduler:** tidak ditemukan klaim scheduler bawaan di README — **tidak tersedia**.
- **Multi-agent:** AgentFlow v2 mendukung sistem multi-agent. **Belum terverifikasi** (sumber sekunder).
- **API/UI:** UI web port 3000; API + dokumentasi Swagger auto-generated; deploy npm (`npm install -g refr`), Docker, Docker Compose, Kubernetes/Helm. Database default SQLite, dapat diganti Postgres/MySQL. **Terverifikasi** (README).
- **Keamanan:** rilis final 3.1.4 adalah perbaikan keamanan (validasi session-ID, allowlist perintah MCP stdio, otorisasi lintas workspace). Tidak ada lagi patch keamanan setelah EOL. **Belum terverifikasi** (jacar.es).
- **Lisensi:** Apache 2.0 (README: "Source code in this repository is made available under the Apache License Version 2.0") — kecuali direktori `enterprise/` yang berlisensi komersial terpisah (sekunder). GitHub menampilkan "Other/NOASSERTION". **Parsial** — Apache 2.0 terverifikasi dari README; pengecualian enterprise dari sekunder.
- **Footprint:** tidak ada angka RAM resmi yang dipublikasikan (SelfHostMap: "The project publishes no official RAM figure"). Perbandingan sekunder menyebut ~1 GB RAM — **belum terverifikasi**. Instalasi membutuhkan Node.js ≥20; build membutuhkan heap Node 4 GB (`--max-old-space-size=4096`) — **terverifikasi** (README, seksi Developers).
- **Harga Cloud** (saat masih aktif, sekunder): gratis 2 flow/100 prediksi per bulan; Starter $35/bln; Pro $65/bln — status Cloud setelah EOL tidak dinyatakan di sunset page. **Belum terverifikasi**.

### Rekomendasi: REJECT

**Alasan:** proyek resmi berakhir (EOL 31 Agustus 2026), repo diarsipkan read-only, tanpa patch keamanan ke depan, paket deprecated. Mengadopsi kode yang tidak lagi dipelihara sebagai fondasi produk baru melanggar hard gate keamanan Thread 01.

**Trade-off:** kode Apache 2.0 tetap dapat di-fork, tetapi IDNBot harus menanggung seluruh pemeliharaan sendiri (termasuk patch keamanan) untuk codebase Node/reff.js yang besar — biaya yang tidak sepadan bila Referensi D (aktif, MIT) tersedia. Satu-satunya nilai sisa: desain AgentFlow v2 sebagai referensi pola visual multi-agent, bila IDNBot kelak menambahkan perancang visual.

---

## 6. Referensi S — Referensi S/refs ([tautan dihapus])

**Identifikasi:** Platform otomasi workflow fair-code (visual canvas + kode), dengan kapabilitas AI native (node AI berbasis Referensi F). Bukan agen personal — melainkan mesin workflow yang dapat meng-host node agen. **Terverifikasi** ([tautan dihapus]).

### Arsitektur & agent loop

- Visual canvas: trigger → rantai node (fetch, transform, kirim). Node **AI Agent** (`@Referensi S/refs-nodes-reff.agent`) menjalankan loop ReAct internal: memanggil LLM, memeriksa apakah LLM ingin memakai tool, mengeksekusi tool, mengembalikan hasilnya, mengulang hingga jawaban final; `maxIterations` membatasi putaran (umumnya 5–10). **Belum terverifikasi** ke [tautan dihapus] primer (dari tutorial how2.sh + dokumentasi workflow komunitas — sekunder, tetapi konsisten).
- 1.500+ integrasi, 9.000+ template workflow. Mendukung MCP client dan MCP server (topik repo). **Terverifikasi** (README).
- Mode eksekusi: regular dan queue (Redis + worker terpisah); queue mode gratis untuk self-host. **Belum terverifikasi** (findstack.com).

### Tools & skill system

- Tools adalah node (HTTP Request, Code, dan 1.500+ node integrasi) yang disambungkan sebagai sub-node tool pada node AI Agent. Tidak ada konsep "skill" seperti Referensi A/Referensi D/Referensi C — kemampuan dikemas sebagai node dan template workflow. **Belum terverifikasi** (sekunder).

### Memory / context

- Node memori Referensi F: Window Buffer Memory (N pesan terakhir) dan varian lain; sessionId per percakapan. Tidak ada memori jangka panjang konsolidasi seperti Dream. **Belum terverifikasi** (sekunder).

### Scheduler

- **Schedule Trigger** (`Referensi S-nodes-base.scheduleTrigger`): pemicu interval/harian/jam dengan zona waktu instance; pola umum: Schedule Trigger → proses data → AI Agent → notifikasi. **Belum terverifikasi** ke docs primer (dokumentasi workflow komunitas GitHub — sekunder, tiga contoh independen konsisten).

### Multi-agent

- Multi-agent hanya sebatas rantai node AI Agent dalam workflow dan pemanggilan sub-workflow; tidak ada framework handoff antar agen otonom. **Belum terverifikasi**.

### API / UI

- Editor visual web (port 5678) + REST API + webhook; CLI; template komunitas. **Terverifikasi** (README + sekunder).
- Database: default SQLite (untuk testing); Postgres untuk produksi — migrasi SQLite→Postgres tidak membawa data lama (per docs, dikutip findstack — **belum terverifikasi**).

### Keamanan & permission model

- Community Edition tidak mencakup SSO (SAML/LDAP), environments, Git version control, log streaming, multi-main, projects, sharing workflow/kredensial, external secrets/storage (fitur Business/Enterprise dengan license key). **Belum terverifikasi** (13k.eu, berdasarkan docs resmi 23 Okt 2026).
- Edisi self-hosted: Community (gratis), Registered Community (gratis, registrasi email membuka folder, debugging, custom execution data), Business, Enterprise. Semua edisi menjalankan perangkat lunak yang sama; lisensi membuka fitur. **Belum terverifikasi** (findstack.com).
- Enkripsi kredensial memakai `N8N_ENCRYPTION_KEY` yang harus ditetapkan. **Belum terverifikasi** (mith.tech).

### Lisensi & kompatibilitas dengan opsi lisensi IDNBot

- **Sustainable Use License (fair-code) + Referensi S Enterprise License** untuk berkas `.ee.`; bukan OSI-approved open source. **Terverifikasi** (README: "Referensi S is fair-code distributed under the Sustainable Use License and Referensi S Enterprise License"; berkas LICENSE.md + LICENSE_EE.md di root).
- Isi SUL (dikutip findstack — **belum terverifikasi** ke teks LICENSE.md primer): pemakaian/modifikasi hanya untuk keperluan bisnis internal sendiri, non-komersial, atau personal; distribusi hanya gratis untuk non-komersial. Menjual Referensi S-as-a-service atau membundel Referensi S ke produk berbayar **tidak diizinkan**.
- **Kompatibilitas: TIDAK KOMPATIBEL untuk menanamkan (embed) Referensi S ke dalam produk IDNBot komersial (tertutup/freemium).** Kompatibel untuk pemakaian internal/personal. Jalur yang sah: IDNBot berintegrasi dengan instance Referensi S milik pengguna sendiri (via webhook/API) — IDNBot tidak mendistribusikan Referensi S, pengguna menjalankan Referensi S-nya sendiri di bawah SUL.
- Harga Referensi S Cloud (sekunder, ~24–60 USD/bln berdasar eksekusi): **belum terverifikasi**.

### Komunitas & pemeliharaan

- Dibuat 22 Juni 2019; per 23 Nov 2026: **211.792 bintang, 61.622 fork, 27.877 commit, 915 rilis** — proyek terbesar kedua di daftar ini setelah Referensi Q dalam bintang, dan tertua. Rilis minor baru hampir tiap minggu. **Terverifikasi** (halaman repo GitHub).

### Resource footprint

- Minimum resmi: **tidak ditemukan angka resmi di README** (README hanya memberi perintah Docker). Panduan Compose Referensi S yang dikutip sumber sekunder merekomendasikan **4 GB RAM + 2 vCPU** (termasuk sandbox code); minimum 2 GB disebut untuk testing. Idle proses Referensi S ~300–500 MB, naik 1–2 GB saat eksekusi kompleks; Postgres menambah 512 MB–1 GB (GreenGeeks — **belum terverifikasi**). **Parsial** — angka dari sekunder; tidak ada angka resmi di README.
- Kebutuhan: Docker; Node.js 20.19–24.x. **Belum terverifikasi** (GreenGeeks).

### Pola token / biaya

- Self-hosted Community: tanpa biaya lisensi, tanpa batas eksekusi/workflow; biaya hanya server + API model. Pola token per task: **tidak tersedia**.

### Kematangan & risiko

- Sangat matang (2019), komunitas raksasa, 1.500+ integrasi — kekuatan integrasi terbesar di daftar ini. Risiko: lisensi fair-code membatasi komersialisasi; footprint di atas target; beban operasional (server, update mingguan, backup, keamanan webhook); pemodelan "agen" Referensi S adalah workflow deterministik + node LLM, bukan agen otonom personal.

### Rekomendasi: REJECT (sebagai core) — INTEGRATE (sebagai backend workflow eksternal opsional)

**Alasan:** Referensi S adalah mesin workflow, bukan runtime agen personal; footprint dan lisensinya tidak cocok untuk ditanamkan ke IDNBot.

**Trade-off & jalur integrasi:** Referensi S sangat berharga sebagai *pelengkap*: IDNBot dapat memicu workflow Referensi S milik pengguna (webhook/API) untuk otomasi terjadwal multi-langkah yang melibatkan 1.500+ integrasi — tanpa IDNBot mendistribusikan Referensi S (pengguna menjalankan instansinya sendiri di bawah SUL). Ini memberi IDNBot jangkauan integrasi instan dengan biaya nol dan tanpa beban lisensi. Pola yang sama berlaku untuk Referensi W/Referensi X bila diperlukan.

---

## 7. Referensi T — reft/reft ([tautan dihapus])

**Identifikasi:** Platform chatbot/AI agent yang bermula sebagai framework open-source (v12) lalu berpivot ke Referensi T Cloud (2023). **Poin kunci: repo saat ini bukan runtime self-hosted** — melainkan integrasi + devtools untuk Cloud. **Terverifikasi** ([tautan dihapus]).

### Arsitektur & agent loop

- Repo saat ini berisi: **Integrations** (semua integrasi publik Referensi T Hub), **Devtools** (CLI, SDK, API Client), contoh **Bots "as code"** (dinyatakan "not the recommended way to build bots"), dan Plugins ("coming soon"). Runtime Cloud (Studio, Autonomous Engine berbasis GPT-4o/Claude/Gemini, knowledge base) **tidak** ada di repo dan tidak ditawarkan sebagai deployment self-managed baru. **Terverifikasi** (README repo).
- v12 (repo terpisah reft/v12): server Node.js dengan visual flow editor + NLU bawaan + Postgres; image Docker `reft/server:v12_31_10`. **Belum terverifikasi** (Railway template page).

### Tools / skill / memory / scheduler / multi-agent

- Untuk produk Cloud saat ini: tools via integrasi Hub, knowledge base, tabel, workflow helpdesk, Autonomous Engine yang bernalar di atas LLM dengan one-click model switching. **Belum terverifikasi** (ulasan sekunder lemonsight/toolglade; docs Cloud tidak dibuka).
- Scheduler bawaan, memori jangka panjang, dan multi-agent formal: **tidak tersedia** di sumber yang dibuka.
- v12: tidak ada konsep agent loop LLM modern (flow deterministik + NLU klasik). **Belum terverifikasi**.

### API / UI

- Cloud: Referensi T Studio (visual), Hub, SDK/CLI TypeScript. v12: Studio + API + Docker. **Terverifikasi** (README repo untuk SDK/CLI; sekunder untuk Studio).

### Keamanan & permission model

- Cloud: SOC 2, GDPR (klaim vendor — **belum terverifikasi**). v12: tidak lagi menerima patch keamanan. Detail permission model: **tidak tersedia** di sumber yang dibuka.

### Lisensi & kompatibilitas dengan opsi lisensi IDNBot

- **Repo saat ini (reft/reft): MIT** — "All packages in this repository are open-source software and licensed under the MIT License". **Terverifikasi** (README + halaman repo GitHub).
- **v12: AGPL-3.0** dan **sunset** — "v12 and every self-hosted or locally installed version are now officially sunset. They are no longer sold, downloadable, or open to new deployments, and v12 no longer receives feature updates or security patches" (toolglade, Nov 2026 — **belum terverifikasi** ke pengumuman resmi Referensi T; tetapi README repo utama mengarahkan masalah v12 ke repo terpisah, konsisten dengan pemisahan ini).
- **Kompatibilitas: MIT repo saat ini tidak berguna untuk IDNBot** karena isinya hanya integrasi/devtools Cloud, bukan runtime. v12 AGPL-3.0 tidak kompatibel dengan opsi tertutup/freemium IDNBot (copyleft kuat: layanan jaringan atas kode AGPL mewajibkan sumber terbuka) dan sudah sunset tanpa patch keamanan.
- Harga Cloud (Okt–Nov 2026, sekunder): Free (500 pesan/bln + $5 kredit AI, atau 100 percakapan/bln menurut sumber lain — angka berbeda antar sumber, **belum terverifikasi**); Plus $150/bln (tahunan); Team $750/bln (tahunan). **Belum terverifikasi**.

### Komunitas & pemeliharaan

- Repo dibuat 16 November 2016; per 23 Nov 2026: **15.003 bintang, 2.298 fork, 2.462 commit, 126 rilis**. Aktivitas commit berlanjut hingga 21 Nov 2026 (742 commit dalam 12 bulan — appsgit, **belum terverifikasi**). Rilis terakhir lini v12: v12.31.10 (10 April 2025, sekunder). **Parsial**.

### Resource footprint

- Tidak ada angka RAM resmi untuk runtime saat ini (Cloud tidak dipublikasikan persyaratannya); v12 butuh Node.js 12.x (di image Docker) + Postgres; biaya infrastruktur kecil (~$5–15/bln di Railway, sekunder). **Tidak tersedia** angka yang dapat dibandingkan dengan target IDNBot.

### Pola token / biaya

- Cloud: bayar per percakapan + AI spend terpisah. Pola token per task: **tidak tersedia**.

### Kematangan & risiko

- Perusahaan venture-backed yang sudah pivot penuh ke cloud; jalur self-hosted ditutup untuk deployment baru; kode self-hosted yang tersisa (v12) sunset + AGPL + tanpa patch keamanan. Risiko lock-in cloud dan perubahan arah vendor sudah terbukti lewat sejarahnya sendiri.

### Rekomendasi: REJECT

**Alasan:** tidak ada lagi runtime self-hosted versi saat ini; satu-satunya kode self-hosted (v12) sunset, AGPL-3.0, dan tanpa patch keamanan. Referensi T hari ini adalah produk cloud, bukan kandidat platform untuk IDNBot yang mandiri dan self-hostable.

**Trade-off:** tidak ada. Pola integrasi Hub/SDK-nya tidak relevan untuk Core IDNBot; kebutuhan integrasi kanal chat lebih baik dipenuhi Referensi D/Referensi A (yang sudah mencakup Telegram/Discord/WhatsApp).

---

## 8. Referensi U — Referensi U/refu ([tautan dihapus])

**Identifikasi:** Framework open-source Python untuk chatbot/voice assistant berbasis NLU + dialogue management (intents, stories/rules, custom actions). Paradigma pra-LLM; pendekatan LLM-native (CALM) hanya ada di produk komersial. **Terverifikasi** ([tautan dihapus]).

### Status proyek — maintenance mode (temuan terpenting)

- README diawali: "### 🚧 Note: Maintenance Mode 🚧 — Referensi U Open Source is currently in maintenance mode. The future of building AI agents with Referensi U is Hello Referensi U and CALM." **Terverifikasi** (README repo, diakses 23 Nov 2026).
- Default branch `3.6.x`; rilis stabil terakhir 3.6.21 (14 Januari 2025); commit terakhir 24 Juli 2026; hanya 2 commit dalam 12 bulan terakhir (appsgit, data GitHub API 21 Nov 2026 — **belum terverifikasi** ke halaman commit). Kebijakan pemeliharaan Referensi U: end-of-maintenance 3.6.x pada 3 Juli 2024 dan end-of-technical-support 3 Januari 2025 (designveloper, mengutip kebijakan Referensi U — **belum terverifikasi**). **Parsial**.

### Ringkasan checklist (legacy OSS)

- **Arsitektur & agent loop:** pipeline NLU (intent classification + entity extraction) + dialogue management berbasis stories/rules + action server kustom (Python). Bukan agent loop LLM: LLM tidak menggerakkan dialog di OSS; CALM (LLM memahami pengguna, kode menegakkan aturan bisnis) hanya di Referensi U Pro/Platform. **Terverifikasi** (README: "The future ... is Hello Referensi U and CALM"; sekunder botnation/guard0 konsisten).
- **Tools/skill:** custom actions (kode Python) sebagai "tools"; tidak ada skill system. **Belum terverifikasi**.
- **Memory:** tracker percakapan (slots, riwayat) — memori sesi deterministik, bukan memori semantik jangka panjang. **Belum terverifikasi**.
- **Scheduler:** tidak ada scheduler bawaan yang ditemukan — **tidak tersedia**.
- **Multi-agent:** tidak ada dukungan multi-agent — **tidak tersedia**.
- **API/UI:** REST API, kanal (Facebook Messenger, Slack, Telegram, Twilio, dll — daftar di README masih menyebut Google Hangouts yang sudah mati, menandakan dokumentasi usang); Referensi U X (UI) sudah dihentikan sejak lama (pengetahuan umum — tidak diverifikasi di sini, tidak dipakai sebagai dasar keputusan). **Parsial**.
- **Keamanan:** data sepenuhnya di infrastruktur sendiri (klaim umum OSS); detail permission model: **tidak tersedia**. Perlu dicatat: repo diam 2 commit/tahun berarti patch keamanan komunitas tidak dapat diandalkan.
- **Lisensi:** **Apache License 2.0** — **terverifikasi** (halaman repo + README: "Licensed under the Apache License, Version 2.0"). Kompatibel dengan ketiga opsi lisensi IDNBot secara hukum; tetapi Referensi U Pro (CALM, Referensi U Studio) berlisensi komersial terpisah — Developer Edition gratis (1 bot per perusahaan, 1.000 percakapan eksternal/bln atau 100 internal/bln); tier berbayar disebut mulai ~$35.000/tahun (sekunder — **belum terverifikasi**).
- **Komunitas:** dibuat 14 Oktober 2016; **21.400 bintang, 4.910 fork, 32.386 commit, 254 rilis** — **terverifikasi** (halaman repo). Komunitas historis besar tetapi pengembangan OSS praktis berhenti.
- **Footprint:** stack ML Python (TensorFlow/spaCy/MITIE era 3.x) — berat; tidak ada angka RAM resmi yang ditemukan — **tidak tersedia**. Instalasi via Poetry; dependensi ML besar.
- **Pola token/biaya:** OSS gratis; biaya hanya infrastruktur + pembangunan (dominan biaya dev, per botnation). Pola token: tidak relevan (bukan LLM-native).

### Rekomendasi: REJECT

**Alasan:** (1) maintenance mode resmi, pengembangan pindah ke produk komersial; (2) paradigma NLU/intent sudah digantikan agent loop LLM — memakai Referensi U berarti membangun di atas paradigma lama; (3) kemampuan LLM-native (CALM) hanya tersedia komersial dengan harga enterprise; (4) stack ML Python berat, bertentangan dengan ultralight.

**Trade-off:** satu pelajaran yang layak dicatat: pendekatan CALM — LLM memahami, kode deterministik menegakkan aturan bisnis — adalah pola governansi yang relevan untuk IDNBot (agen otonom + guardrail deterministik). Pola itu dapat diadopsi sebagai ide arsitektur tanpa memakai Referensi U.

---

## 9. Kandidat tambahan (penilaian ringkas)

### 9.1 Referensi V — refv-ai/refv (MIT, aktif)

Visual builder Python untuk agen Referensi F/Referensi F dan pipeline RAG; dimiliki IBM sejak akuisisi DataStax (2025). **Belum terverifikasi** sebagian besarnya (sumber sekunder: SelfHostMap, promptquorum, primcast, Railway — semua diakses 23 Nov 2026).

- **Lisensi:** MIT — kompatibel penuh dengan ketiga opsi IDNBot. **Belum terverifikasi** (konsisten di semua sumber sekunder).
- **Arsitektur:** editor visual komponen (chat input, prompt, model, vector store, web search, custom Python); tiap flow diekspos sebagai API HTTP dan MCP server. Backend FastAPI + frontend React; Postgres 15+ (produksi; fallback SQLite), Redis untuk cache/queue multi-worker. **Belum terverifikasi**.
- **Footprint:** minimum resmi 2 core / 2 GB RAM (4 GB+ direkomendasikan); SelfHostMap menyebut minimum 1 vCPU / 1,5 GB dari docs deployment. **Belum terverifikasi** — mana pun yang benar, minimumnya 6–8× target IDNBot.
- **Keamanan:** catatan penting — docs keamanan Referensi V menyatakan editor dapat mengeksekusi kode Python apa pun dengan jangkauan penuh ke server, tanpa pemisah antar pengguna; RBAC tidak ada di build OSS (authorization service pass-through yang mengizinkan semua aksi); telemetri Segment aktif default (dapat dimatikan dengan `DO_NOT_TRACK=True`). **Belum terverifikasi** (SelfHostMap + primcast, mengutip docs resmi).
- **Komunitas:** rilis terakhir disebut v1.13.3 (17 Nov 2026); aktif dikembangkan. **Belum terverifikasi**.
- **Rekomendasi: REJECT (sebagai core).** Alasan: alat prototyping visual, bukan runtime agen personal; footprint 2 GB; tanpa RBAC dan eksekusi kode arbitrer membuatnya tidak aman sebagai komponen Core; tidak ada scheduler/memori jangka panjang sebagai fitur produk. Jalur integrate masa depan (prioritas rendah): perancang flow visual opsional bagi pengguna lanjut — setelah Core stabil.

### 9.2 Referensi W — refw/refw (MIT core, open core)

Platform otomasi workflow (alternatif Zapier/Make) dengan agen AI + MCP. **Belum terverifikasi** (sumber sekunder: automationatlas, opensourcedrop, Railway, blog Referensi W — diakses 23 Nov 2026).

- **Lisensi:** core Community Edition MIT; `packages/ee` dan kode enterprise proprietary. Kompatibel untuk core; fitur enterprise (termasuk agents, chat, SSO, audit log di instalasi Community murni) dimatikan — edisi Community murni menonaktifkan agen. **Belum terverifikasi**.
- **Arsitektur:** visual flow builder; 765 integrasi ("pieces") dapat diakses lewat satu MCP server terpadu; agen AI + AI SDK + AI Copilot di builder. Self-host: Docker Compose (4 container termasuk Postgres + Redis); min 2 vCPU / 4 GB RAM. **Belum terverifikasi**.
- **Keamanan:** insiden musim panas 2026 yang dilaporkan opensourcedrop: command injection di code step, sandbox bypass, paparan data lintas tenant, dashboard queue tanpa autentikasi; rekomendasi menjalankan 0.84.1+. **Belum terverifikasi** — perlu cek advisories GitHub sebelum pemakaian apa pun.
- **Harga Cloud** (Okt 2026, sekunder): Free (5 user, 1.000 kredit/bln); Plus $20/bln; Team $200/bln. **Belum terverifikasi**.
- **Rekomendasi: REJECT (sebagai core).** Alasan: mesin workflow (seperti Referensi S) bukan runtime agen; edisi MIT murni mematikan fitur agen; footprint 4 GB; riwayat keamanan 2026 bermasalah (perlu verifikasi). Nilai integrate (via MCP) lebih rendah daripada Referensi S karena ekosistemnya lebih kecil dan fitur agennya terkunci EE.

### 9.3 Referensi X — refx/refx (AGPLv3, aktif)

Platform developer code-first (Rust + Svelte + Postgres): skrip (Python/TS/Go/Bash/SQL/dll) menjadi API, job terjadwal, workflow, dan aplikasi internal; ada fitur AI agent. **Parsial** (docs resmi [tautan dihapus] untuk self-host + lisensi; sekunder SelfHostMap/exploreai untuk detail).

- **Lisensi:** core AGPLv3; klien Apache-2.0; kode enterprise proprietary. **Terverifikasi** ([tautan dihapus] "Referensi X is open source under the AGPLv3 license"). **Kompleksitas tambahan:** image Community Edition resmi mengandung kode proprietary — bebas dipakai internal dan didistribusikan apa adanya, tetapi menjual/menawarkan sebagai managed service, memodifikasi, atau membungkus membutuhkan lisensi komersial (SelfHostMap/exploreai — **belum terverifikasi**). Teks LICENSE berubah 26 Okt 2026 (identifikasi lisensi sama) — peringatan SelfHostMap untuk membaca ulang sebelum upgrade. **Belum terverifikasi**.
- **Arsitektur:** server (API+UI), worker (eksekusi job, isolasi nsjail + PID namespace), Postgres (state + queue — satu-satunya dependensi DB). Scheduling, webhook, Git sync (Enterprise untuk >2 user), CLI + VS Code extension. **Terverifikasi** (docs resmi, sebagian) / **belum terverifikasi** (detail sekunder).
- **Footprint:** minimum resmi **2 CPU core, 4 GB RAM, 20 GB disk** untuk full stack (FAQ docs resmi). **Terverifikasi** ([tautan dihapus]). 16× target IDNBot.
- **Komunitas:** sangat aktif — rilis terakhir disebut v1.881.1 (21 Nov 2026). **Belum terverifikasi**.
- **Harga:** self-hosted Community gratis; Enterprise mulai $120/bln (sekunder). **Belum terverifikasi**.
- **Rekomendasi: REJECT.** Alasan: AGPLv3 + ketentuan image CE yang melarang pembungkusan/modifikasi komersial — tidak kompatibel dengan opsi tertutup/freemium IDNBot tanpa lisensi komersial; Postgres + 4 GB minimum; produk untuk internal tooling tim engineering, bukan agen personal. Pelajaran yang dapat diambil: isolasi job via nsjail/PID namespace dan model "skrip menjadi API terjadwal" sebagai pola scheduler yang bersih.

---

## 10. Tabel ringkasan perbandingan

Legenda label: ✅ terverifikasi (primer) · ◐ parsial · ❓ belum terverifikasi (sekunder) · — tidak tersedia. Bintang GitHub per 23 Nov 2026.

| Kandidat | Jenis | Lisensi | Bintang | Rilis terakhir | RAM minimum / idle | Arsitektur | Scheduler | Multi-agent | Memory | Status | Rekomendasi |
|---|---|---|---|---|---|---|---|---|---|---|---|
| **Referensi A** | Runtime agen personal | FSL-1.1-ALv2 ✅ (MIT utk wa-bridge/skill) | 116 ✅ | 0.8.x ✅ | **64 MB lantai terukur** ✅; ~65–75 MB idle 1 agen | 1 biner, 1 proses (Bun), SQLite ✅ | ✅ jobs, misi, webhook | ✅ mention + ask_agent | ✅ nightly pass + MEMORY.md | Aktif, umur 2 bln | **REJECT** (basis) / benchmark |
| **Referensi C** (pengembang Referensi C) | Workspace coworker + governansi | MIT ✅ + Intelligence berlisensi terpisah ✅ | 13.190 ✅ | v1.1.x ✅ | — (K8s ~3,15 vCPU ✅) | K8s/Docker, Postgres, komputer/bot ✅ | ✅ Routines (lantai 15 mnt) | ◐ handoff bot | ✅ via Intelligence (berlisensi) | Aktif, umur 3 bln | **REJECT** / pantau AG-UI |
| **Referensi D** (Referensi D) | Runtime agen personal | **MIT** ✅ | 50.270 ✅ | v0.4.1 ✅ | — (klaim "low", tanpa angka) | 1 gateway Python, WebUI+TUI ✅ | ✅ automasi, trigger, goals | ◐ subagent, @mention | ✅ Dream (Markdown + Git) | Sangat aktif | **INTEGRATE** (kandidat reuse utama) |
| **Referensi Q** | Platform aplikasi LLM | Referensi Q OSL (Apache 2.0 + syarat) ◐ | 161.679 ✅ | v1.20.0 ❓ (18 Nov 2026) | **min 4 GiB** ✅; idle ~2,3–3 GB ❓ | 15–16 container ❓ | — | — | ✅ RAG + memori percakapan | Sangat aktif | **REJECT** |
| **Referensi R** | Visual builder agen | Apache 2.0 ◐ (enterprise komersial) | 55.583 ✅ | 3.1.4 (29 Jul 2026) ❓ | — (~1 GB ❓) | Node.js, 1 container, SQLite | — | ✅ AgentFlow v2 ❓ | ◐ node memori Referensi F | **ARCHIVED / EOL 31 Agu 2026** ✅ | **REJECT** |
| **Referensi S** | Otomasi workflow + node AI | Sustainable Use License ✅ (fair-code, bukan OSI) | 211.792 ✅ | mingguan ✅ | direk. 4 GB ❓; idle ~300–500 MB ❓ | Node.js, Docker, SQLite/Postgres | ✅ Schedule Trigger ❓ | — (rantai node) | ◐ Window Buffer ❓ | Sangat aktif | **REJECT** core / **INTEGRATE** eksternal |
| **Referensi T** | Platform agen (Cloud) | MIT ✅ (repo saat ini = integrasi/devtools); v12 AGPL-3.0 ❓ | 15.003 ✅ | v12.31.10 (10 Apr 2025) ❓ | — | Cloud-first; v12 Node+Postgres | — | — | ◐ knowledge base Cloud | Cloud aktif; self-host **sunset** ❓ | **REJECT** |
| **Referensi U** | Framework chatbot NLU | Apache 2.0 ✅ | 21.400 ✅ | 3.6.21 (14 Jan 2025) ❓ | — (stack ML berat) | Python ML, Poetry | — | — | ◐ tracker/slot | **Maintenance mode** ✅ | **REJECT** |
| **Referensi V** | Visual builder agen/RAG | MIT ❓ | — | v1.13.3 ❓ (17 Nov 2026) | min 2 GB ❓ | Python/FastAPI + React, Postgres+Redis | — | ◐ via Referensi F | ◐ komponen memori | Aktif (IBM) | **REJECT** |
| **Referensi W** | Otomasi workflow + MCP | MIT core ❓ (ee proprietary) | — | 0.84.x ❓ | min 2 vCPU/4 GB ❓ | Docker, Postgres+Redis | ✅ (flow terjadwal) | — | — | Aktif | **REJECT** |
| **Referensi X** | Platform dev code-first | AGPLv3 ✅ (+ proprietary di image CE ❓) | — | v1.881.1 ❓ (21 Nov 2026) | **min 2 CPU/4 GB** ✅ | Rust+Svelte, Postgres | ✅ schedules | — | — | Sangat aktif | **REJECT** |

**Catatan tabel:** kolom bintang untuk Referensi V/Referensi W/Referensi X sengaja dikosongkan (tidak dibaca dari repo primer pada riset ini — bukan nol). "—" berarti tidak ditemukan di sumber yang dibuka, bukan berarti fitur tidak ada.

## 11. Rekomendasi teratas untuk Thread 02/03

1. **Target arsitektur Core = pola Referensi A.** Satu proses, satu biner dengan runtime tertanam, SQLite in-process, bridge chat in-process, agen sebagai konfigurasi deklaratif (Markdown/TOML), approval gate, nightly memory pass. Referensi A membuktikan angka 64 MB itu nyata — target IDNBot ≤256 MB punya margin 4× terhadap bukti yang ada. Jangan reuse kodenya (FSL melarang produk pesaing); adopsi polanya.
2. **Kandidat reuse utama = Referensi D (MIT).** Satu-satunya kandidat yang lolos semua hard gate (lisensi, aktif, fitur lengkap, tanpa telemetri). Keputusan fork vs bangun-baru ditunda sampai **pengukuran footprint baseline** (Thread 01, sebelum G1): instalasi + idle + 1 agen + turn di perangkat target. Bila Python melewati 256 MB secara material, bangun Core baru dengan pola yang sama dalam runtime lebih ringan dan jadikan Referensi D referensi perilaku + sumber pola (Dream memory, Automations, WebUI).
3. **Keamanan = pola Referensi C + CALM.** Gateway tunggal fail-closed, audit ditulis sebelum aksi, deny-sebelum-allow (Referensi C); LLM memahami, kode deterministik menegakkan aturan (Referensi U CALM sebagai ide). Keduanya diadopsi sebagai prinsip, bukan sebagai dependensi.
4. **Integrasi eksternal (bukan tertanam): Referensi S via webhook/API** untuk otomasi terjadwal multi-langkah dengan 1.500+ integrasi — pengguna menjalankan Referensi S-nya sendiri di bawah SUL, IDNBot tidak mendistribusikan Referensi S. **AG-UI** dipantau Thread 07 sebagai protokol interop masa depan.
5. **Ditolak dengan alasan tercatat:** Referensi Q (footprint + lisensi multi-tenant), Referensi R (EOL), Referensi T (cloud-only + v12 sunset/AGPL), Referensi U (maintenance mode + paradigma NLU), Referensi V (prototyping + tanpa RBAC), Referensi W (agen terkunci EE + riwayat keamanan), Referensi X (AGPLv3 + larangan pembungkusan).

## 12. Kesenjangan bukti & tindak lanjut (untuk Thread 01/07)

- [ ] **Ukur footprint Referensi D** (instalasi, idle, 1 agen, saat turn) di perangkat target — penentu keputusan fork vs bangun-baru.
- [ ] Klarifikasi dari docs primer Referensi D: apakah sandbox `bwrap` aktif default atau opt-in; perilaku replay jadwal yang terlewat; mekanisme multi-agent formal.
- [ ] Verifikasi teks LICENSE Referensi Q (kondisi multi-tenant + logo) dan teks LICENSE Referensi S (SUL) dari berkas primer sebelum keputusan integrasi final.
- [ ] Pantau Thread 07: perubahan lisensi Referensi A (sudah berubah sekali dalam 2 bulan), harga lisensi produksi pengembang Referensi C Intelligence, nasib Referensi R Cloud, dan advisories keamanan Referensi W.
- [ ] Referensi E & Referensi B (mandat Thread 01) tidak dicakup trek ini — pastikan trek lain menanganinya; keduanya adalah pembanding langsung terdekat IDNBot.
- [ ] Harga-harga yang belum terverifikasi (Referensi Q Cloud, Referensi T Cloud, Referensi S Cloud, Intelligence) tidak dipakai sebagai dasar keputusan apa pun di laporan ini.

---

## Daftar sumber (source registry)

Format: ID | sumber | jenis | tanggal akses | klaim yang didukung | label

| ID | Sumber | Jenis | Tgl akses | Klaim yang didukung | Label |
|---|---|---|---|---|---|
| S01 | [tautan Referensi A dihapus] (repo + README) | repo | 23 Nov 2026 | Lisensi FSL-1.1-ALv2 + pengecualian MIT; 116 bintang/13 fork/868 commit/31 rilis; dibuat 11 Sep 2026; fitur, instalasi, Nougate, Pro tertutup, CLA | Terverifikasi |
| S02 | [tautan Referensi A dihapus] | dok | 23 Nov 2026 | Satu biner, tanpa runtime tambahan; bukan model; bukan cloud; 64 MB; Pi 4 2 GB; tool & memori | Terverifikasi |
| S03 | [tautan Referensi A dihapus] | dok | 23 Nov 2026 | Satu proses; alur pesan; access gate; antrean per-chat; SQLite per langkah; mention_max_hops=5; ask_agent; approval gate; provider Anthropic/OpenAI-compatible | Terverifikasi |
| S04 | [tautan Referensi A dihapus] | dok | 23 Nov 2026 | Semua angka footprint (64 MB lantai 17 Okt 2026; idle; boot peak; disk 95 MB; CPU 0,17–0,18%; CLI eksternal 324/187 MB) | Terverifikasi |
| S05 | [tautan Referensi A dihapus] | dok | 23 Nov 2026 | Pi 4/5, VPS 512 MB; per agen 0,4 MB; daemon 73,3 MB vs MCP Node 91,5 MB | Terverifikasi |
| S06 | [tautan Referensi A dihapus] | dok | 23 Nov 2026 | Edisi Community; biner ~89 MB; Nougate off ~1,3 MB; Pro tidak publik | Terverifikasi |
| S07 | [tautan Referensi A dihapus] | dok | 23 Nov 2026 | Biaya jalan; nightly pass off default; tidak phone home; larangan produk pesaing | Terverifikasi |
| S08 | [tautan Referensi C dihapus] (repo + README) | repo | 23 Nov 2026 | MIT + Intelligence terpisah; 13.190 bintang/1.650 fork/47 rilis; dibuat 17 Agu 2026; arsitektur 3 bagian; K8s 3,15 vCPU; Routines; CEL fail-closed; gateway audit-first; API; sign-in; manajemen | Terverifikasi |
| S09 | [tautan Referensi C dihapus] | artikel | 23 Nov 2026 | Pengumuman 19 Agu 2026; status alpha awal; kebutuhan lisensi Intelligence | Belum terverifikasi |
| S10 | [tautan Referensi C dihapus] | artikel | 23 Nov 2026 | v0.2.0 12 Okt 2026; 19 rilis/2 bulan; handoff bot v0.0.5; routines terjadwal | Belum terverifikasi |
| S11 | [tautan dihapus] (repo + README) | repo | 23 Nov 2026 | MIT; 50.270 bintang/8.761 fork/5.397 commit/23 rilis; dibuat 1 Feb 2026; v0.4.1; gateway Python; WebUI+TUI; 15+ kanal; MCP; Dream; Automations; instalasi | Terverifikasi |
| S12 | [tautan dihapus] (repo) | repo | 23 Nov 2026 | Proyek "Referensi D" kedua: MCP host, Apache-2.0, maintenance mode/arsip, digantikan MCP Go SDK + mmmcp | Terverifikasi |
| S13 | [tautan dihapus] | ulasan | 23 Nov 2026 | Inti ~4K baris; audit keamanan Feb 2026 + patch; 20 provider/14 kanal | Belum terverifikasi |
| S14 | [tautan direktori dihapus] | ulasan | 23 Nov 2026 | Sandbox opt-in (bwrap/Seatbelt); tanpa telemetri; jadwal terlewat tak di-replay; Dream Markdown; ~/.refd | Belum terverifikasi |
| S15 | [tautan dihapus] | catatan rilis | 23 Nov 2026 | v0.1.5 (6 Apr 2026): Dream dua tahap + Git versioning; sandbox bwrap; non-root; exec tak bocorkan env | Belum terverifikasi |
| S16 | [tautan dihapus] (repo + README) | repo | 23 Nov 2026 | 161.679 bintang/25.536 fork/15.433 commit/173 rilis; dibuat 12 Apr 2023; min CPU 2 core/RAM 4 GiB; Referensi Q Open Source License (Apache 2.0 + syarat); fitur Workflow/RAG/Agent/LLMOps | Terverifikasi |
| S17 | [tautan dihapus] | ulasan hands-on | 23 Nov 2026 | Pengujian 12 Nov 2026 (v1.19.0): 15 container, 11,4 GB image, idle ~3 GB; harga Cloud Professional $59/Team $159; larangan multi-tenant + logo | Belum terverifikasi |
| S18 | [tautan dihapus] | direktori | 23 Nov 2026 | v1.20.0 (18 Nov 2026); 162 ribu bintang; min 2 vCPU/4 GB; telemetri Weaviate | Belum terverifikasi |
| S19 | [tautan dihapus] | pengujian | 23 Nov 2026 | Referensi Q 1.17.1 di VPS 2 vCPU/4 GiB: idle 2.257 MB, peak 3.172 MB; 16 container; 7,98 GB image | Belum terverifikasi |
| S20 | [tautan dihapus] (repo + README) | repo | 23 Nov 2026 | Archived: Yes; "Referensi R has been archived"; 55.583 bintang/25.107 fork/85 rilis; Apache 2.0; Node ≥20; SQLite default; build butuh heap 4 GB | Terverifikasi |
| S21 | [tautan dihapus] | ulasan | 23 Nov 2026 | Dev berhenti 29 Jul 2026 (3.1.4); arsip 13 Agu 2026; EOL 31 Agu 2026; isi perbaikan keamanan 3.1.4 | Belum terverifikasi |
| S22 | [tautan dihapus] | direktori | 23 Nov 2026 | Tidak ada angka RAM resmi; enterprise dir komersial; last commit 13 Agu 2026 | Belum terverifikasi |
| S23 | [tautan dihapus] (repo + README) | repo | 23 Nov 2026 | 211.792 bintang/61.622 fork/27.877 commit/915 rilis; dibuat 22 Jun 2019; fair-code, Sustainable Use License + Enterprise License; 1.500+ integrasi; 9.000+ template; topik MCP | Terverifikasi |
| S24 | [tautan dihapus] | artikel | 23 Nov 2026 | Kutipan SUL; edisi Community/Registered/Business/Enterprise; berkas .ee; SQLite→Postgres tak bawa data; queue mode gratis | Belum terverifikasi |
| S25 | [tautan dihapus] | panduan | 23 Nov 2026 | Rekomendasi Compose 4 GB/2 vCPU; fitur yang absen di Community; rilis minor mingguan | Belum terverifikasi |
| S26 | [tautan dihapus] | panduan | 23 Nov 2026 | Idle 300–500 MB; produksi nyaman 4–8 GB; Node.js 20.19–24.x; harga Cloud ~$24/$60 | Belum terverifikasi |
| S27 | [tautan dihapus] | tutorial | 23 Nov 2026 | Node AI Agent loop ReAct; maxIterations; Window Buffer Memory; Schedule Trigger | Belum terverifikasi |
| S28 | [tautan dihapus] (repo + README) | repo | 23 Nov 2026 | MIT; 15.003 bintang/2.298 fork/126 rilis; dibuat 16 Nov 2016; isi repo = integrasi + devtools + contoh bot; v12 repo terpisah | Terverifikasi |
| S29 | [tautan dihapus] | ulasan | 23 Nov 2026 | v12 + semua self-hosted sunset; tidak lagi dijual/diunduh/dapat di-deploy baru; tanpa patch keamanan; arahkan ke Cloud | Belum terverifikasi |
| S30 | [tautan dihapus] | direktori | 23 Nov 2026 | v12 AGPL-3.0, v12.31.10 (10 Apr 2025); harga Cloud Plus $150/Team $750 (tahunan); tanpa ekuivalen self-host Cloud | Belum terverifikasi |
| S31 | [tautan dihapus] | template | 23 Nov 2026 | v12 Docker reft/server:v12_31_10 + Postgres; AGPLv3; biaya infra $5–15/bln | Belum terverifikasi |
| S32 | [tautan dihapus] (repo + README) | repo | 23 Nov 2026 | Apache-2.0; 21.400 bintang/4.910 fork/32.386 commit/254 rilis; dibuat 14 Okt 2016; "Maintenance Mode"; masa depan = Hello Referensi U + CALM; default branch 3.6.x | Terverifikasi |
| S33 | [tautan dihapus] | artikel | 23 Nov 2026 | 3.6.21 stabil; Developer Edition (1 bot, 1.000 percakapan/bln); Pro ~$35.000/tahun | Belum terverifikasi |
| S34 | designveloper.com/blog/open-source-chatbot-frameworks/ | ulasan | 23 Nov 2026 | End-of-maintenance 3.6.x 3 Jul 2024; end-of-support 3 Jan 2025 | Belum terverifikasi |
| S35 | [tautan dihapus] | direktori | 23 Nov 2026 | MIT; v1.13.3 (17 Nov 2026); min 1 vCPU/1,5 GB (rek. 2 vCPU/4 GB); telemetri Segment default; tanpa RBAC di OSS | Belum terverifikasi |
| S36 | [tautan dihapus] | ulasan | 23 Nov 2026 | Milik IBM via akuisisi DataStax 2025; MIT; min 2 core/2 GB; pip/uv/Docker/Desktop | Belum terverifikasi |
| S37 | [tautan dihapus] | template | 23 Nov 2026 | Referensi V + Postgres 15+ + Redis; 2 worker; min 2 core/2 GB, rek. 4–8 GB | Belum terverifikasi |
| S38 | [tautan dihapus] | direktori | 23 Nov 2026 | MIT core; ee proprietary; MCP terpadu 765 integrasi; Docker + Postgres + Redis | Belum terverifikasi |
| S39 | [tautan dihapus] | direktori | 23 Nov 2026 | Community murni matikan agents/chat/SSO/audit; min 2 vCPU/4 GB; insiden keamanan musim panas 2026; harga Plus $20/Team $200 | Belum terverifikasi |
| S40 | [tautan dihapus] | dok | 23 Nov 2026 | AGPLv3; min 2 CPU/4 GB/20 GB disk; server + worker + Postgres; tanpa phone-home/license server di OSS | Terverifikasi |
| S41 | [tautan dihapus] | direktori | 23 Nov 2026 | v1.881.1 (21 Nov 2026); image CE mengandung proprietary (larang jual/wrap/modifikasi); LICENSE berubah 26 Okt 2026; telemetri harian | Belum terverifikasi |
| S42 | [tautan Referensi C dihapus] | direktori | 23 Nov 2026 | Referensi C sebagai template (bukan produk); Postgres; kredensial model terenkripsi | Belum terverifikasi |

**Catatan registry:** pencarian harga Referensi A Pro/Cloud (23 Nov 2026, [tautan Referensi A dihapus] + pencarian web) tidak menemukan harga yang dipublikasikan — dicatat "tidak tersedia" di seksi 1. Pencarian angka RAM resmi Referensi D, Referensi R, Referensi T, dan Referensi U di README/doks masing-masing juga tidak menemukan angka — dicatat "tidak tersedia" di seksi masing-masing.

*— Akhir laporan trek (b). Disusun 23 November 2026 untuk Thread 01 IDNBot v6. Berkas ini tidak mengubah apa pun di `~/workspace/idnbot-framework/v6/`.*
