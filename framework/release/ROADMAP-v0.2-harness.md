# Peta Jalan v0.2: Dari Harness Pribadi ke Harness yang Berevolusi — DRAF

**Tanggal:** 23 November 2026
**Status:** DRAF — bukan scope yang disetujui. **Pembaruan 24 Nov 2026:**
M0, eskalasi tier, M2, M1, dan M3 terimplementasi di branch
`claude/nifty-mendel-j2ezlj` (PR #1, draft) — menunggu uji live dan
keputusan pemilik. Diputuskan pemilik setelah v0.1
lulus G7 dan berjalan di VPS. Dokumen ini menjawab pertanyaan pemilik
("Mimpinya membangun harness. Apa ini ke arah sana?"): ya — v0.1 adalah
harness minimal yang bekerja; v0.2 adalah harness yang belajar dan bertambah
kemampuan sendiri.

## Di mana posisi v0.1 (harness minimal, sudah bekerja)

Loop agen + tool + memori + izin tak-terlewati + scheduler + gateway
multi-provider + audit + dashboard + WhatsApp + benchmark + metrik.
Terbukti end-to-end dengan model live (Ollama) dan CI hijau.

## Tonggak v0.2 (usulan urutan)

### M0 — Perbaikan inti agent loop (SELESAI, 24 Nov 2026)
Prasyarat semua tonggak lain: tanpa ini model yang cerdas pun tidak dapat
bekerja multi-langkah dengan baik.
- Percakapan terstruktur (`gateway.Message`: system/user/assistant +
  `tool_calls`/tool + `tool_call_id`) menggantikan riwayat teks datar —
  di agent loop, klien OpenAI-compatible, dan klien Ollama.
- JSON schema argumen tool dikirim ke model (`tools.Parameterized`).
- Klien Ollama kini mengirim daftar tool (sebelumnya tidak pernah, sehingga
  model lokal tidak bisa memanggil tool).
- Bug: tool call Ollama tanpa ID membuat idempotency key bertabrakan
  (tool call kedua dalam satu task mengembalikan hasil cache yang pertama)
  — kini setiap tool call diberi ID unik.
- Error tool dikembalikan ke model sebagai hasil tool (self-correction);
  task gagal setelah 3 kegagalan tool.
- Resume setelah approval mengikat hasil ke ID tool call yang tertunda;
  tool call lain dalam batch yang sama ditutup dengan penjelas.
- Batas langkah dapat diatur (`IDNBOT_MAX_STEPS`) dan berlaku total lintas
  resume.
- Tool baru: `memory_save` (fakta/preferensi, bukan instruksi),
  `memory_search`, `web_fetch` (opsional, wajib approval, pengaman SSRF).
- Eskalasi tier otomatis (menyusul di branch yang sama): provider gagal,
  balasan kosong, atau tool gagal berulang → naik satu tier, maks tier 3
  (flagship tidak pernah otomatis); tercatat di langkah task + audit.
- Belum: uji live dengan model berbayar dan Ollama dengan tool (butuh VPS/
  API key); perencanaan/verifikasi jawaban.

### M1 — Retrieval vektor (FR-014) + tutup DEF-001 — TERIMPLEMENTASI (24 Nov 2026)
Embedding Ollama lokal (`IDNBOT_EMBED=1`), migrasi v4 `memory_embeddings`,
pencarian hybrid FTS5 + kosinus (RRF), degradasi anggun ke FTS5, backfill
saat start + tiap jam. **Penyimpangan dari desain:** pencarian vektor brute
force di Go, bukan sqlite-vec — tanpa dependensi baru; cukup untuk ribuan
memori; sqlite-vec saat skala menuntut (O-08 tetap terbuka). Benchmark
memori mock + embedder konsep: 10/10 (FTS5 saja: 8/10). **Belum:** benchmark
dengan model embedding nyata + kalibrasi ambang `IDNBOT_EMBED_MIN_SIM`
(butuh Ollama) — DEF-001 ditutup setelah itu.

Rancangan awal:
- Tambah sqlite-vec untuk embedding memori/dokumen; retrieval gabungan
  FTS5 + vektor (hybrid) sehingga "apa pekerjaan saya?" menemukan fakta
  "pengembang perangkat lunak".
- Ukur ambang skala sqlite-vec (sisa O-08): pada berapa ribu memori FTS5
  saja tidak lagi cukup.
- Kriteria: benchmark memori 10 kasus ≥90% dengan model live.

### M2 — Skills Markdown (FR-011) — SELESAI (24 Nov 2026)
Terimplementasi di `internal/skills`: front matter (name, description,
triggers, tools) + langkah Markdown; pemilihan deterministik lewat pemicu
atau `/nama-skill`; pembatasan tool per skill ditegakkan di agent loop;
3 skill bawaan (`ringkasan-pagi`, `catat-preferensi`, `baca-halaman`);
`GET /api/v1/skills`. "Cek tagihan" ditunda — butuh tool sumber data
tagihan yang belum ada.

Rancangan awal:
- Skill = berkas Markdown (nama, pemicu, langkah, tool yang diizinkan) yang
  dimuat Core; agen memilih skill yang relevan sebelum menjawab.
- Contoh awal: skill "ringkasan pagi" (berita + jadwal + pengingat),
  skill "cek tagihan".
- Kriteria: 3 skill bawaan bekerja end-to-end; skill baru cukup tambah berkas.

### M3 — REA v1: evaluasi + evolusi terkendali (Thread 07) — TERIMPLEMENTASI (24 Nov 2026)
`internal/eval`: suite 8 kasus per tier (tier dipaksa, tanpa eskalasi/
skill), loop evaluasi terpisah (tool risiko rendah saja, tanpa memori),
laporan lulus/biaya/latensi di `eval_runs` (migrasi v5), usulan berbasis
aturan (tier murah memadai; tier lemah) yang diputuskan pemilik via
`POST /api/v1/evals/{id}/decide` dan tidak pernah diterapkan otomatis;
jadwal `IDNBOT_EVAL_CRON` + laporan ke self-chat WhatsApp. **Belum:**
laporan mingguan pertama dengan model nyata (butuh VPS + API key);
tampilan di dashboard.

Rancangan awal:
- REA (Research, Evaluation, Adaptation): tugas terjadwal yang menjalankan
  suite evaluasi (kualitas jawaban, biaya, latensi) tiap minggu, mencatat
  skor, dan mengusulkan perubahan (mis. pindah tier default) — **usulan
  tetap butuh persetujuan pemilik** sebelum diterapkan (evolusi terkendali,
  sesuai mandat).
- Kriteria: laporan evaluasi mingguan pertama terkirim; satu usulan adaptasi
  diproses lewat approval.

### M4 — Kanal Telegram (FR-025) — TERIMPLEMENTASI, KANAL UTAMA (24 Nov 2026)
Keputusan pemilik: kanal yang dipakai adalah Telegram, bukan WhatsApp.
`internal/channel/telegram.go`: Bot API resmi via long polling (outbound
saja, tanpa dependensi baru), hanya chat pribadi dari user ID di
`IDNBOT_TELEGRAM_ALLOW`, `/id` untuk mengetahui user ID, approval via
balasan, pesan panjang dipecah, token disamarkan di log/error. Laporan
terjadwal, alert biaya, dan laporan evaluasi dikirim ke chat pemilik.
Kanal WhatsApp kemudian DIHAPUS (keputusan pemilik 24 Nov 2026): biner
19 MB → 11,7 MB, dependensi langsung tinggal SQLite (menutup DEF-007).
**Belum:** verifikasi live.

Rancangan awal:
- Adopsi pola kanal WhatsApp (router + allowlist + approval via balasan).
- Kriteria: kirim/terima + approval dari Telegram terverifikasi live.

### M5 — Sandbox eksekusi kode (pelonggaran ADR-004)
- ADR-004 saat ini: tanpa eksekusi kode arbitrer di v0.1. v0.2 mengevaluasi
  sandbox (proses terisolasi + batas resource + tanpa jaringan + allowlist
  path) untuk tool "jalankan skrip" — prasyarat harness coding agent.
- Keputusan masuk/tidaknya sandbox di v0.2 diambil terpisah dengan tinjauan
  keamanan; default tetap TOLAK bila ragu.
- Kriteria (bila disetujui): skrip berbahaya tertahan; skrip aman berjalan
  dalam batas.

### M6 — Pengerasan lanjutan
- DEF-005: token auth jamak/rotasi (ganti token tanpa restart).
- DEF-007: perkecil biner (evaluasi dependensi whatsmeow/protobuf).
- CI: naikkan actions/checkout v4→v5, setup-go v5→v6 (hapus peringatan
  Node.js 20 deprecated) — butuh browser pemilik karena file workflow
  tidak bisa ditulis via API.

### M3b — Draf skill otomatis (evolusi terkendali tahap 2) — TERIMPLEMENTASI (24 Nov 2026)
Keputusan pemilik 24 Nov 2026: agen boleh MENYUSUN perbaikan, pemilik yang
MENYETUJUI. `internal/evolve`: pola permintaan berulang → draf SKILL.md
tervalidasi → dikirim ke Telegram → `/skill_ok_<id>` menulis berkas skill
dan memuat ulang tanpa restart → `/skill_off_<id>` membatalkan. Skill tidak
dapat menambah izin; kode, konfigurasi, izin, dan plafon tetap di luar
jangkauan agen. **Belum:** uji live dengan model nyata. Kandidat
berikutnya (belum disetujui): penyetelan otomatis parameter berisiko rendah
dalam rentang yang ditetapkan pemilik (mis. ambang kemiripan memori).

### Provider Claude + mode tanpa model lokal — TERIMPLEMENTASI (24 Nov 2026)
Keputusan pemilik: sistem seringan mungkin dan Claude dipakai seperti LLM
lain. `IDNBOT_LOCAL_MODEL=0` (tier 0 → model API termurah) memungkinkan
server 1 vCPU / 512 MB–1 GB; provider `anthropic` via SDK resmi (Haiku/
Sonnet/Opus 5.5 per tier, fallback sisi server, replay blok thinking,
tarif USD×kurs); `IDNBOT_PRIMARY_PROVIDER` memilih provider utama.
Terukur: biner 16,8 MB, RAM ±15 MB diam. Catatan: langganan Claude Pro
tidak memberi akses API — butuh API key Console. **Belum:** uji live.

### Setup & menu Model di dashboard — TERIMPLEMENTASI (24 Nov 2026)
Permintaan pemilik: setup lebih mudah dan model dapat didaftarkan sendiri.
`/setup` (wizard 5 langkah, deteksi pemilik otomatis, uji koneksi,
muat ulang tanpa restart) dan `/models` (penyedia tambahan jenis
anthropic/openai/ollama, model per tier dengan harga, ambil daftar model,
uji per model, pratinjau routing). `make dist` menghasilkan biner
Windows/Mac/Linux. **Belum:** uji live; rilis GitHub otomatis (workflow).

## Yang TIDAK berubah di v0.2

- Satu proses Go, satu SQLite; tanpa telemetri; approval tak-terlewati;
  tanpa eksekusi finansial live tanpa persetujuan per aksi; plafon biaya
  tetap mengikat; data sensitif tidak ke provider tanpa ZDR.

## Ketergantungan ke v0.1

M1–M6 menunggu: G7 lulus (deployment + observasi), baseline live tier
berbayar (API key Vikey), dan keputusan pemilik atas scope v0.2 ini.
