# Panduan Developer IDNBot

> English version: [en/DEVELOPER.md](en/DEVELOPER.md)

## Prasyarat

- **Go 1.27.4** — versi dipin di `go.mod` (`go` + `toolchain`). Unduh dari
  https://go.dev/dl/ atau pakai package manager sistem. `go version` harus
  menampilkan `go1.27.4`.
- **Git** untuk clone repo.
- Tidak ada dependensi sistem lain: SQLite dipakai lewat `modernc.org/sqlite`
  (pure Go, tanpa CGO), HTTP lewat stdlib `net/http`.

## Setup

```sh
git clone https://github.com/agungmyid-git/idnbot.git
cd idnbot
go mod download   # unduh dependensi (terpin di go.sum)
go test ./...     # verifikasi: semua test harus lulus
```

## Menjalankan

```sh
make run          # build + jalankan di 127.0.0.1:47200
```

Konfigurasi lewat environment:

| Variabel | Default | Arti |
|---|---|---|
| `IDNBOT_CONFIG_PATH` | `idnbot.config.json` | Berkas konfigurasi yang ditulis halaman Setup (env selalu menang atasnya) |
| `IDNBOT_NO_BROWSER` | — | `1` = jangan buka browser otomatis saat belum dikonfigurasi |
| `IDNBOT_IPV4` | — | `1` = semua koneksi keluar lewat IPv4 saja (jaringan dengan IPv6 macet). Diagnosis: `idnbot diag` |
| `IDNBOT_PORT` | `47200` | Port HTTP API (bind localhost). Tanpa nilai eksplisit dan port terpakai, IDNBot mencoba hingga 20 port berikutnya; dengan nilai eksplisit (mis. VPS di belakang Caddy) tidak ada fallback |
| `IDNBOT_DB_PATH` | `idnbot.db` | Path berkas SQLite (`:memory:` untuk in-memory) |
| `IDNBOT_LOG_LEVEL` | `info` | Level log: debug, info, warn, error |
| `IDNBOT_VIKEY_API_KEY` | — (kosong) | Kunci API Vikey.ai; kosong = provider vikey nonaktif |
| `IDNBOT_VIKEY_BASE_URL` | `https://api.vikey.ai/v1` | Base URL API Vikey |
| `IDNBOT_DIRECT_API_KEY` | — (kosong) | Kunci API langsung (OpenAI-compatible) |
| `IDNBOT_DIRECT_BASE_URL` | `https://api.openai.com/v1` | Base URL API langsung |
| `IDNBOT_ANTHROPIC_API_KEY` | — (kosong) | API key Claude dari Claude Console (bukan langganan Claude Pro); kosong = provider anthropic nonaktif |
| `IDNBOT_USD_IDR` | — (kosong) | Kurs Rp per USD untuk tarif Claude dari harga resmi USD; tanpa ini (dan tanpa `IDNBOT_RATES`) panggilan Claude ditolak |
| `IDNBOT_PRIMARY_PROVIDER` | — (otomatis) | `vikey` / `anthropic` / `direct`; kosong = provider pertama yang punya API key; provider aktif berikutnya = fallback |
| `IDNBOT_LOCAL_MODEL` | `1` | `0` = tanpa model lokal: tier 0 memakai model API termurah, Ollama tidak dipakai untuk chat |
| `IDNBOT_OLLAMA_BASE_URL` | `http://localhost:11434` | Base URL Ollama lokal |
| `IDNBOT_OLLAMA_MODEL` | `qwen3:4b` | Model Ollama tier 0 (mis. `qwen3:1.7b` untuk RAM kecil) |
| `IDNBOT_MONTHLY_CAP` | `100000` | Plafon biaya API bulanan (Rp) |
| `IDNBOT_TASK_CAP` | `500` | Plafon biaya per task (Rp) |
| `IDNBOT_COMPLEX_TASK_CAP` | `1500` | Plafon biaya tugas kompleks (Rp) — di antara plafon task dan ini task jalan + catatan audit; di atasnya task minta approval (plafon yang diusulkan = 2×) |
| `IDNBOT_RATES` | — (kosong) | Tarif model JSON, mis. `{"gpt-5.6-luna":{"input_per_1m":1080,"output_per_1m":5400}}` |
| `IDNBOT_TELEGRAM_TOKEN` | — (kosong) | Token bot dari @BotFather (RAHASIA); kosong = kanal Telegram nonaktif. Kanal utama |
| `IDNBOT_TELEGRAM_ALLOW` | — (kosong) | User ID Telegram (angka, dipisah koma) yang boleh mengobrol; ID pertama = pemilik (tujuan laporan/alert). Kirim `/id` ke bot untuk melihat ID |
| `IDNBOT_WA_TOKEN` / `IDNBOT_WA_PHONE_ID` / `IDNBOT_WA_APP_SECRET` / `IDNBOT_WA_VERIFY_TOKEN` / `IDNBOT_WA_ALLOW` | — | WhatsApp Cloud API (rahasia: token, app secret, verify token); webhook di `/wa/webhook` |
| `IDNBOT_GUEST_CAP` | `10000` | Batas biaya bulanan (Rp) per pengguna lain (tamu) di allowlist Telegram |
| `IDNBOT_TRANSCRIBE` | `1` | `0` = matikan transkripsi pesan suara Telegram (Groq/OpenAI dipilih otomatis dari penyedia terdaftar) |
| `IDNBOT_WEB_SEARCH` | `1` | `0` = matikan tool web_search |
| `IDNBOT_SEARCH_PROVIDER` | `duckduckgo` | `duckduckgo` (tanpa key) / `brave` / `tavily` / `searxng` |
| `IDNBOT_SEARCH_KEY` | — | API key Brave/Tavily (rahasia) |
| `IDNBOT_SEARCH_URL` | — | Alamat SearXNG milik sendiri |
| `IDNBOT_WEEKLY_REPORT` | `1` | `0` = matikan laporan mingguan ke Telegram (Senin 07.13 zona jadwal, tanpa model) |
| `IDNBOT_MEMORY_TIDY` | `1` | `0` = matikan perapian memori tiap malam (profil orang + gabung memori dobel, 02.30 zona jadwal) |
| `IDNBOT_AUTH_TOKEN` | — (kosong) | Token Bearer dashboard + API; kosong = tanpa auth (lokal saja; WAJIB di VPS) |
| `IDNBOT_GOOGLE_CLIENT_ID` / `_SECRET` | — | OAuth client Google untuk masuk dashboard (keduanya atau tidak sama sekali) |
| `IDNBOT_GITHUB_CLIENT_ID` / `_SECRET` | — | OAuth App GitHub untuk masuk dashboard (keduanya atau tidak sama sekali) |
| `IDNBOT_LOGIN_ALLOW` | — | Wajib bila login Google/GitHub aktif: email terverifikasi atau nama pengguna GitHub (`github:nama`), dipisah koma |
| `IDNBOT_PUBLIC_URL` | — | Alamat dashboard dari luar untuk callback OAuth, mis. `https://bot.contoh.id`; kosong = dari `Host` peramban |
| `IDNBOT_BACKUP_DIR` | `backups` | Direktori backup SQLite (7 terbaru dipertahankan) |
| `IDNBOT_MAX_STEPS` | `10` | Batas pemanggilan model per task (1–100), total lintas resume setelah approval |
| `IDNBOT_TEAM_PARALLEL` | `3` | Jumlah agent yang boleh bekerja bersamaan saat pekerjaan dibagi (tool `delegate`), 1–8 |
| `IDNBOT_SKILLS_DIR` | `skills` | Direktori skill Markdown tambahan (`*.md` atau `*/SKILL.md`); tidak ada = hanya skill bawaan |
| `IDNBOT_EMBED` | `0` | `1` mengaktifkan retrieval memori hybrid (FTS5 + vektor) via embedding Ollama lokal |
| `IDNBOT_EMBED_MODEL` | `qwen3-embedding:0.6b` | Model embedding Ollama (wajib `ollama pull` dulu); ganti model = backfill ulang otomatis |
| `IDNBOT_EMBED_MIN_SIM` | `0.5` | Ambang kemiripan kosinus hasil vektor (0–1); kalibrasi dengan benchmark live |
| `IDNBOT_EVAL_CRON` | — (kosong) | Jadwal evaluasi REA (cron 5 kolom, mis. `0 2 * * 0` = Minggu 02:00); kosong = manual saja |
| `IDNBOT_EVAL_TIERS` | `0,1,2,3` | Tier yang dievaluasi (biaya evaluasi tercatat dan tunduk plafon) |
| `IDNBOT_SKILL_DRAFT_CRON` | — (kosong) | Jadwal penyusunan draf skill dari pola permintaan (cron 5 kolom, mis. `0 3 * * 1`); kosong = manual saja |
| `IDNBOT_SKILL_DRAFT_TIER` | `2` | Tier model penyusun draf (0–3) |
| `IDNBOT_WEB_FETCH` | `0` | `1` mendaftarkan tool `web_fetch` (GET halaman publik, pengaman SSRF); setiap fetch tetap wajib approval. Juga bisa lewat menu Tools |
| `IDNBOT_VAULT_DIR` | kosong | Folder vault Obsidian sebagai memori terstruktur (indeks catatan, tautan, backlink, tag; tool `vault_*`). Juga bisa lewat menu Tools |
| `IDNBOT_VAULT_WRITE_FOLDER` | `IDNBot` | Subfolder vault tempat IDNBot menulis catatan sendiri |
| `IDNBOT_TELEGRAM_API` | `https://api.telegram.org` | Alamat Bot API Telegram (server Bot API sendiri / pengujian) |
| `IDNBOT_TZ` | otomatis | Zona waktu jadwal (mis. `Asia/Jakarta`, `Asia/Makassar`). Bawaan: zona sistem, atau Asia/Jakarta bila sistem UTC |
| `IDNBOT_MONITOR_ALERTS` | `1` | `0` mematikan peringatan kondisi komputer (disk/RAM/CPU/suhu) ke Telegram |
| `IDNBOT_BACKUP_DAILY` | `1` | `0` mematikan cadangan otomatis harian (10 terakhir disimpan di `IDNBOT_BACKUP_DIR`) |
| `IDNBOT_BACKUP_COPY_DIR` | kosong | Folder salinan cadangan tambahan (mis. folder Google Drive). Juga bisa lewat Beranda → Data & cadangan |
| `IDNBOT_UPDATE_REPO` | `agungmyid-git/idnbot` | Repositori GitHub sumber pembaruan otomatis. Repo privat memakai token GitHub (menu Tools) dengan izin Contents: Read |
| `IDNBOT_UPDATE_CHECK` | `1` | `0` mematikan pemeriksaan rilis berkala (tiap 6 jam) dan kabar pembaruan ke Telegram |
| `IDNBOT_UPDATE_API` | `https://api.github.com` | Alamat API rilis (GitHub Enterprise / pengujian) |

**Tarif wajib dikonfigurasi untuk provider berbayar.** Model tanpa tarif
ditolak (fail-closed) agar biaya tidak tercatat tanpa dasar. Tarif diambil
dari halaman harga resmi provider — jangan mengarang angka. Tier lokal
(Ollama/mock) selalu Rp0.

Cek server:

```sh
curl localhost:47200/healthz
curl -X POST localhost:47200/api/v1/chat \
  -H 'Content-Type: application/json' \
  -d '{"message":"halo"}'
curl localhost:47200/api/v1/tasks
curl localhost:47200/api/v1/costs
curl localhost:47200/api/v1/tools
```

## Perintah make

| Perintah | Arti |
|---|---|
| `make build` | Build biner `./idnbot` |
| `make test` | Jalankan seluruh test |
| `make vet` | `go vet` (analisis statis) |
| `make fmt` | Format kode (`gofmt`) |
| `make run` | Build + jalankan |
| `make clean` | Hapus biner + database lokal |

CI (`.github/workflows/ci.yml`) menjalankan langkah yang sama pada setiap push
dan pull request: format → vet → build → test.

## Tata letak kode

```
cmd/idnbot/            entrypoint: config → store → gateway → tools → agent → API + scheduler
internal/
  agent/               agent loop: state kanonis, klasifikasi tier, tool, approval, resume
  api/                 HTTP server: /healthz, /metrics, /api/v1/{chat,tasks,approvals,costs,tools,schedules}
  config/              konfigurasi dari environment variable
  gateway/             provider model (Vikey/direct/Ollama/mock) + routing tier + failover + redaksi PII
  observability/       logger JSON (slog)
  policy/              matriks permission + kelas risiko
  scheduler/           tugas terjadwal (cron) + task run
  store/               SQLite: migrasi skema, sesi, pesan, task, tool call, approval, jadwal, audit, biaya
  tee/                 Token Efficiency Engine: klasifikasi tier + plafon biaya
  tools/               registry + executor tool (idempotency, timeout, batas output)
docs/                  panduan ini
```

Aturan dependensi: `internal/*` hanya bergantung pada stdlib + `modernc.org/sqlite`.
Tidak ada framework web, ORM, atau framework agen — sesuai ADR-001
(Core Go tanpa framework orkestrasi berat).

## Menambah provider model

1. Buat tipe baru yang mengimplementasikan `gateway.Provider`
   (`Name()` + `Complete(ctx, req)`).
2. Daftarkan di `main.go` lewat `reg.Register(...)` dan tambahkan rutenya
   di `gateway.DefaultRoutes()` bila perlu.
3. Tambahkan test di `internal/gateway/` (pakai `httptest` — jangan panggil
   API nyata dari test).

## Provider Claude (Anthropic)

`internal/gateway/anthropic.go` memakai SDK resmi
`github.com/anthropics/anthropic-sdk-go/v2` (Messages API beta endpoint):

- Tier → model: 1 `claude-haiku-5-5` (effort `low`), 2 `claude-sonnet-5-5`
  (`medium`), 3 `claude-opus-5-5` (`high`), 4 `claude-fable-5-2` (manual).
- Thinking adaptif (bawaan model). Pesan assistant yang memanggil tool
  disimpan utuh (`Message.Raw`) dan diputar ulang tanpa diubah — blok
  thinking bertanda tangan tidak boleh dibuang/diubah, termasuk setelah
  task dipersist menunggu approval.
- Fallback sisi server saat classifier keamanan menolak
  (`fallbacks: "default"`, beta `server-side-fallback-2026-07-01`) aktif
  untuk Sonnet 5.5 / Opus 5.5 / Fable 5.2 (Haiku 5.5 tidak mendukungnya).
  Bila tetap ditolak, agen menjawab "permintaan ditolak (kategori …)".
- Kredensial hanya dari `IDNBOT_ANTHROPIC_API_KEY`: SDK tidak memuat
  `ANTHROPIC_API_KEY` / `ANTHROPIC_BASE_URL` / profil `ant` dari lingkungan
  host (`option.WithoutEnvironmentDefaults`).
- Biaya: harga USD resmi × `IDNBOT_USD_IDR`; `IDNBOT_RATES` selalu menang.
- **Langganan Claude Pro/Max tidak dapat dipakai** — itu untuk claude.ai dan
  Claude Code; akses API ditagih terpisah lewat API key Console.

## Menambah tool

1. Buat tipe baru yang mengimplementasikan `tools.Tool` (`Name()`,
   `Description()`, `Risk()`, `Timeout()`, `MaxOutputBytes()`, `Execute()`).
2. Bila tool menerima argumen, implementasikan juga `Parameters()`
   (antarmuka `tools.Parameterized`) yang mengembalikan JSON schema
   argumen — helper `tools.ObjectSchema()`. Tanpa schema, model tidak tahu
   cara memanggil tool.
3. Daftarkan di `tools.RegisterBuiltins()` (atau registry terpisah, mis.
   `tools.RegisterMemoryTools()`).
4. Tentukan kelas risikonya dengan jujur: tool yang mengubah state eksternal
   atau bisa mengirim data ke luar adalah Medium/High dan otomatis masuk
   antrean approval.
5. Kembalikan error yang jelas: error tool dikirim balik ke model sebagai
   hasil tool (model dapat memperbaiki argumen); setelah 3 kegagalan per
   task, task dihentikan.
6. Tambahkan test di `internal/tools/`.

Tool bawaan: `time_now`, `echo`, `memory_save` (fakta/preferensi saja —
bukan instruksi, agar konten injeksi tidak bisa menanam instruksi
permanen), `memory_search`, dan `web_fetch` (opsional, risiko menengah).

## Menambah skill (FR-011)

Skill = berkas Markdown di `IDNBOT_SKILLS_DIR` (`nama.md` atau
`nama/SKILL.md`); aktif setelah restart, tanpa mengubah kode:

```markdown
---
name: cek-cuaca
description: Cek prakiraan cuaca kota yang disebut pengguna
triggers: cuaca, hujan, prakiraan
tools: web_fetch
---
1. Langkah-langkah untuk agen, dalam Markdown bebas.
```

- `triggers`: frasa (dipisah koma) yang memilih skill bila muncul di pesan;
  skill terpilih = frasa cocok terbanyak. `/nama-skill` di awal pesan
  memilih eksplisit. Pemilihan deterministik, tanpa biaya model.
- `tools`: hanya tool ini yang ditawarkan dan boleh dipanggil saat skill
  aktif (kosong = semua). Skill yang merujuk tool tak terdaftar ditolak.
- Skill tak valid ditolak dengan alasan jelas di log dan di
  `GET /api/v1/skills` (`rejected`).
- Skill bawaan (`internal/skills/builtin/`): `ringkasan-pagi`,
  `catat-preferensi`, `baca-halaman` (butuh `IDNBOT_WEB_FETCH=1`). Skill
  di direktori menimpa skill bawaan bernama sama.
- Agen tidak memiliki tool untuk menulis skill (larangan self-modification).

## Retrieval memori hybrid (M1)

Dengan `IDNBOT_EMBED=1`, setiap memori di-embed saat disimpan/dikoreksi
(Ollama `POST /api/embed`, lokal, Rp0). Pencarian menggabungkan FTS5 (kata
persis) dan kemiripan kosinus (makna) dengan reciprocal rank fusion. Bila
Ollama tidak tersedia: simpan tetap berhasil, pencarian memakai FTS5 saja,
dan backfill (saat start + tiap jam) mengisi vektor yang hilang. Pencarian
vektor brute force (cukup untuk skala memori pribadi); sqlite-vec
dipertimbangkan bila skala menuntut (O-08).

Benchmark live: `IDNBOT_BENCH_OLLAMA_URL=http://localhost:11434 go test
-run TestMemoryBenchmarkHybrid -v ./internal/benchmark/`.

## Evaluasi dan usulan adaptasi (M3, REA v1)

`internal/eval` menjalankan suite kecil (8 kasus: aritmetika, pengetahuan,
bahasa, ringkasan, pemakaian tool) pada setiap tier di `IDNBOT_EVAL_TIERS`,
dengan tier dipaksa dan tanpa eskalasi/skill agar pengukuran per tier
bersih. Evaluator memakai agent loop terpisah: tool bawaan risiko rendah
saja, tanpa memori pengguna. Hasil (lulus, biaya, latensi per tier)
tersimpan di tabel `eval_runs` (migrasi v5) beserta usulan:

- tier < 2 yang lulus ≥90% → usul mengarahkan tugas analitis ringan ke sana;
- tier yang lulus <70% → usul ganti model route atau eskalasi lebih awal.

Usulan **tidak pernah diterapkan otomatis** (larangan self-modification):
pemilik memutuskan lewat API, lalu mengubah konfigurasi sendiri.

```sh
curl -X POST localhost:47200/api/v1/evals/run          # mulai (async)
curl localhost:47200/api/v1/evals                      # daftar + laporan
curl -X POST localhost:47200/api/v1/evals/<id>/decide \
  -H 'Content-Type: application/json' -d '{"decision":"accepted"}'
```

Laporan ringkas dikirim ke chat Telegram pemilik bila kanal aktif.

## Draf skill otomatis (evolusi terkendali tahap 2)

`internal/evolve` membaca permintaan pengguna 30 hari terakhir (bukan
evaluasi/benchmark/jadwal), meminta model mencari pola yang berulang ≥3×,
lalu menyusun satu draf SKILL.md. Draf divalidasi (format, nama baru, tool
terdaftar, pemicu ≥4 huruf, tanpa pola instruksi berbahaya), disimpan di
`skill_proposals` (migrasi v6), dan dikirim ke pemilik di Telegram:

```
🧩 Draf skill baru: jadwal-sholat
Alasan: …
<isi skill>
Setujui: /skill_ok_<id>   Tolak: /skill_no_<id>
```

- Hanya pemilik (user ID pertama di allowlist) yang dapat memutuskan.
- Disetujui → berkas ditulis ke `IDNBOT_SKILLS_DIR` (tidak pernah menimpa
  berkas yang ada) dan skill **aktif tanpa restart**. Nonaktifkan dengan
  `/skill_off_<id>` (berkas dihapus hanya bila isinya belum diubah).
- Skill hanya mengarahkan dan membatasi agen; izin dan approval tool tidak
  berubah. Agen tetap tidak dapat mengubah kode, konfigurasi, izin, atau
  plafon biayanya sendiri.
- Biaya penyusunan tercatat dan tunduk pada plafon bulanan.
- API: `GET /api/v1/skill-proposals`, `POST /api/v1/skill-proposals/draft`,
  `POST /api/v1/skill-proposals/{id}/decide` (`approved`/`rejected`),
  `POST /api/v1/skill-proposals/{id}/revert`.

## Format percakapan agen

Agent loop mengirim percakapan terstruktur (`gateway.Message`: system /
user / assistant dengan `tool_calls` / tool dengan `tool_call_id`) ke
provider, bukan teks datar. Saat task berhenti menunggu approval,
percakapan + ID tool call tertunda dipersist sebagai JSON di
`tasks.context` (versi 2); konteks lama berupa teks datar tetap bisa
di-resume. Provider berbasis teks (mock) menerima `Request.Prompt` hasil
`gateway.Flatten()`.

## Menambah endpoint

1. Tambahkan handler di `internal/api/server.go` + daftarkan di `New()`.
2. Ikuti format error kanonis kontrak G2 (`writeError`).
3. Tambahkan test di `internal/api/server_test.go` (kasus sukses + validasi).

## Database

Skema SQLite versi 6 (migrasi otomatis di `internal/store/store.go`):
v1 (sesi/pesan/biaya), v2 (task/tool/approval/scheduler/audit), v3 (memori +
FTS5 + kolom konteks task), v4 (`memory_embeddings` — vektor memori; ikut
terhapus saat memori dihapus, dibuang saat isi memori diubah), v5
(`eval_runs` — laporan evaluasi + usulan), v6 (`skill_proposals` — draf
skill dari agen). Semua waktu yang ditulis aplikasi disimpan
sebagai UTC `"2006-01-02 15:04:05"` (sama dengan CURRENT_TIMESTAMP) —
driver modernc mengembalikan DATETIME sebagai RFC3339 saat di-scan ke
string, jadi format tercampur merusak perbandingan SQL.

## Memori dan retensi (PROVISIONAL)

Memori pengguna disimpan di tabel `memories` dan dicari lewat FTS5
(`memories_fts`). Pengguna menyimpan memori lewat dashboard, API
`POST /api/v1/memory`, atau perintah chat `ingat: ...`. Angka retensi
(memori 90 hari, pesan 30 hari) bersifat PROVISIONAL — kebijakan retensi
final belum diputuskan pemilik; pembersihan berjalan harian.

## Halaman Setup & Pengaturan

`internal/setup`: wizard 5 langkah di `/setup` (Telegram → pemilik →
model AI → biaya & mode → simpan). Menulis `idnbot.config.json`
(`IDNBOT_CONFIG_PATH`, izin 0600, atomik) lalu memicu muat ulang internal
(`main` menjalankan `run()` dalam loop; `setup.ErrRestart`) — tanpa
restart proses.

- **Mode setup** (`Config.NeedsSetup()`: belum pernah disimpan dan tidak
  ada token Telegram / API key dari env): `/` dialihkan ke `/setup`, API
  setup hanya menerima koneksi loopback langsung (header proxy ditolak),
  dan browser dibuka otomatis saat start pertama (`IDNBOT_NO_BROWSER=1`
  mematikannya).
- **Setelah setup**: halaman menjadi Pengaturan dan wajib token dashboard
  (dibuat otomatis 48 heks, ditampilkan sekali).
- Pemilik dideteksi dari pesan pertama ke bot (`Telegram.OnStranger`);
  token diverifikasi lewat `getMe`; API key diuji dengan satu pesan kecil.
- Rahasia hanya dikirim ke browser dalam bentuk tersamar; kolom rahasia
  kosong = pakai nilai lama. Kolom yang diatur env ditandai terkunci.
- Urutan sumber konfigurasi: bawaan → `idnbot.config.json` → env.

## Menu Model AI (`/models`)

Mendaftarkan penyedia dan model yang dipakai, tanpa menyunting kode:

- **Penyedia**: bawaan (Claude/Vikey dari Pengaturan, Ollama lokal) +
  tambahan: jenis `anthropic` (Claude, akun lain / base URL lain),
  `openai` (OpenAI-compatible: OpenRouter, DeepSeek, Groq, OpenAI, Gemini,
  LM Studio, …) atau `ollama` (Ollama di komputer lain). Data: nama, ID
  unik, jenis, base URL, API key. Pilihan cepat (preset) mengisi base URL.
- **Model**: penyedia, ID model persis seperti di API, tier 0–4, harga
  input/output per 1 juta token (USD atau Rupiah), aktif. Tombol **Ambil
  daftar model** (`GET /models` OpenAI-compatible, Models API Anthropic,
  `/api/tags` Ollama) dan **Uji** per model (latensi + token).
- **Routing**: urutan = prioritas; model pertama di tier melayani, kedua
  menjadi fallback. Tier kosong mewarisi tier terdekat di bawahnya (atau di
  atasnya). Pratinjau tampil langsung di halaman.
- **Harga** menegakkan plafon: model berbayar wajib berharga > 0 (kecuali
  akhiran `:free`); harga USD butuh kurs di Pengaturan. `IDNBOT_RATES`
  tetap menang. Penyedia `ollama` tambahan dianggap lokal (Rp0, tanpa
  redaksi).
- Disimpan di `idnbot.config.json` (`providers`, `models`), lalu IDNBot
  memuat ulang. Tanpa daftar model, route bawaan dari provider aktif
  dipakai (halaman menampilkannya sebagai titik awal).
- API: `GET /api/v1/models-config`, `POST /api/v1/models-config/list`,
  `/test`, `/save` — akses sama dengan halaman Setup (token dashboard).

## Telegram

Kanal chat utama. (Pustaka WhatsApp tidak resmi dihapus 24 Nov 2026;
sejak v0.48.0 WhatsApp kembali lewat Cloud API resmi di `/wa/webhook`, tanpa
pustaka tambahan.) Lihat `docs/DEPLOYMENT.md` bagian 4 untuk membuat
bot di @BotFather, mengisi `IDNBOT_TELEGRAM_TOKEN` dan
`IDNBOT_TELEGRAM_ALLOW`. Approval dijawab dengan membalas `setuju`/`tolak`;
draf skill diputuskan dengan `/skill_ok_<id>` / `/skill_no_<id>`.

## Autentikasi

Bila `IDNBOT_AUTH_TOKEN` diisi, semua endpoint kecuali `/healthz` membutuhkan
header `Authorization: Bearer <token>` (termasuk `/metrics`). Dashboard
menampilkan layar login dan menyimpan token di sessionStorage. Tanpa token
di VPS, dashboard tidak boleh diekspos ke internet — Core mencatat
peringatan saat start.

**Masuk dengan Google/GitHub** (`internal/oauth`, tanpa pustaka tambahan):
`GET /auth/{google|github}/start` mengarahkan ke penyedia (authorization
code + PKCE S256). State, verifier, dan tujuan kembali disimpan di cookie
`idnbot_oauth` (HttpOnly, SameSite=Lax, ditandatangani HMAC dengan token
dashboard, berlaku 10 menit). `GET /auth/{id}/callback` mencocokkan state,
menukar kode, membaca akun (Google: email terverifikasi; GitHub: nama
pengguna + email terverifikasi), lalu memeriksa `IDNBOT_LOGIN_ALLOW`. Akun
yang diizinkan mendapat sesi dashboard biasa (`auth.NewSession`, 12 jam atau
30 hari), jadi **Keluarkan semua perangkat** juga membatalkannya. Akun yang
tidak diizinkan dihitung sebagai percobaan masuk salah (kunci 15 menit) dan
dicatat di audit. `GET /api/v1/auth/methods` memuat daftar `oauth` yang aktif.

Semua endpoint kecuali `/healthz` juga dilindungi rate limit per IP (token
bucket: isi ulang 2/detik, burst 120); yang melewati batas mendapat 429
`RATE_LIMITED` + header `Retry-After`. Angka ini longgar untuk satu pengguna
(polling chat dashboard muat dalam burst) dan menahan banjir request.

## Backup

`POST /api/v1/backup` membuat salinan konsisten database (VACUUM INTO) di
`IDNBOT_BACKUP_DIR`; `GET /api/v1/backups` mendaftar backup. Restore:
hentikan service, salin berkas backup ke `IDNBOT_DB_PATH`, start service.
Lihat `docs/DEPLOYMENT.md` dan `docs/RUNBOOK.md` untuk deployment VPS.

## Metrik & alert biaya

`GET /metrics` (butuh token) menyajikan metrik Prometheus: task per state,
biaya API bulan ini, jumlah panggilan provider, approval menunggu, memori,
dan uptime. Saat total biaya bulan ini mencapai 80% `IDNBOT_MONTHLY_CAP`,
gateway memanggil alert sekali per bulan — di deployment, alert dikirim ke
chat Telegram pemilik (bila kanal aktif).

## Troubleshooting

- **`go: command not found`** — Go belum terpasang atau belum di PATH.
  Pasang Go 1.27.4, lalu verifikasi dengan `go version`.
- **`go.mod requires go >= 1.27.4`** — Go lokal terlalu tua; perbarui ke 1.27.4.
- **Test store gagal** — pastikan tidak ada proses lain yang mengunci berkas
  `.db`; test memakai `:memory:` sehingga seharusnya tidak terjadi.
- **Port 47200 dipakai** — IDNBot otomatis memakai port berikutnya (lihat log `dashboard IDNBot`); untuk port tetap: `IDNBOT_PORT=47300 make run`.

## Rilis & pembaruan otomatis

1. Naikkan `Number` di `internal/version/version.go` dan tambahkan bagian
   `## X.Y.Z` di `CHANGELOG.md`.
2. Merge ke `main`. Workflow `.github/workflows/release.yml` **hanya berjalan
   di `main`**: mendeteksi perubahan versi,
   menjalankan tes, membangun biner semua platform (`make dist`), dan membuat
   GitHub Release `vX.Y.Z` berisi biner + `SHA256SUMS.txt`, dengan catatan rilis
   dari CHANGELOG.
3. IDNBot di komputer pengguna memeriksa rilis tiap 6 jam (dan lewat tombol
   *Periksa sekarang* di Tentang IDNBot), mengabari pemilik lewat Telegram,
   lalu memasang pembaruan dari tombol *Perbarui sekarang*:
   unduh → cocokkan SHA-256 → program lama disisihkan sebagai `*.old` →
   program baru dijalankan dengan argumen yang sama. Di bawah systemd, IDNBot
   keluar dengan kode 75 agar systemd menyalakannya lagi.

## Aturan kerja: fitur inti, fitur opsional, dan versi

Berlaku untuk semua sesi pengembangan (termasuk sesi Claude mana pun):

1. **Rilis hanya dari `main`.** Yang sampai ke STB hanyalah yang sudah
   di-merge pemilik. Push ke branch lain tidak pernah menerbitkan rilis.
2. **Jangan menaikkan versi di branch kerja untuk fitur percobaan.** Nomor
   versi dinaikkan hanya untuk perubahan yang akan diusulkan ke `main`.
3. **Fitur opsional/eksperimen** (yang bukan inti "ringan · pintar · mudah",
   mis. riset keuangan/trading) dikerjakan di branch `addon/<nama>` dan
   **tidak digabung ke `main`** tanpa persetujuan eksplisit pemilik.
4. **Menggabungkan branch sesi lain** ke jalur utama selalu ditanyakan dulu ke
   pemilik, dengan ringkasan isi dan dampaknya.
5. Versi tidak pernah mundur. Menghapus fitur = versi baru yang lebih tinggi;
   tabel database lama dihapus lewat migrasi maju (lihat v19 di `store.go`).

Add-on yang tersedia: `addon/syra-lp` (pemantau Syra LP baca-saja, dipisah
dari jalur utama di v0.60.0).
