# IDNBot — My Independent Bot

Asisten/agen AI mandiri: **ultralight, supersmart, effortless, provider-agnostic**.
Satu proses Go, satu berkas SQLite, tanpa telemetri.

Status: **G7 — persiapan production release.** Release candidate v0.1-rc1 +
metrik Prometheus nyata, alert plafon 80% (Telegram), uji rollback lulus,
release notes + checklist UAT. Panggilan live pertama memakai Ollama lokal
(gratis). Repo GitHub privat, tersinkron penuh dengan kode lokal.
Kanal chat utama: **Telegram** (bot resmi, long polling); WhatsApp tetap
tersedia sebagai opsi. Kanal Telegram live belum terverifikasi (butuh token
bot dari @BotFather).

## Dokumentasi framework

Seluruh materi perancangan (Threads 00–08 v1–v19, PRD, ADR, riset, gate
review, dokumen rilis) ada di folder [`framework/`](framework/README.md).
Versi terbaru: v19.

## Mulai cepat

Persyaratan: Go 1.27.4 (lihat `go.mod`).

```sh
git clone https://github.com/agungmyid-git/idnbot.git
cd idnbot
go build -o idnbot ./cmd/idnbot
./idnbot
```

Lalu buka dashboard di http://localhost:8080 — chat, status task, biaya,
antrean approval, memori, jadwal, dan status Telegram/WhatsApp. Atau lewat API:

```sh
curl localhost:8080/healthz
curl -X POST localhost:8080/api/v1/chat \
  -H 'Content-Type: application/json' \
  -d '{"message":"halo"}'
```

Panduan lengkap: [docs/DEVELOPER.md](docs/DEVELOPER.md).

## Tata letak

- `cmd/idnbot/` — entrypoint (satu proses).
- `internal/agent/` — agent loop: percakapan terstruktur (assistant/tool), state task kanonis, tool (error dikembalikan ke model), approval, resume; konteks dari riwayat sesi + memori.
- `internal/api/` — HTTP server REST `/api/v1` (chat, tasks, approvals, costs, tools, schedules, sessions, memory, export, audit, skills, evals, Telegram, WhatsApp, backup) + dashboard P0 (HTML terekam) + autentikasi Bearer.
- `internal/benchmark/` — suite benchmark Thread 08: injeksi prompt (FR-022) + memori (FR-013).
- `internal/channel/` — kanal chat: router pesan + adaptor Telegram (kanal utama, Bot API long polling) + adaptor WhatsApp opsional (whatsmeow, pairing QR).
- `internal/config/` — konfigurasi dari environment.
- `internal/eval/` — REA v1: suite evaluasi per tier (kualitas, biaya, latensi) + usulan adaptasi yang menunggu keputusan pemilik; jadwal opsional.
- `internal/evolve/` — evolusi terkendali: draf skill dari pola permintaan, disetujui pemilik via Telegram (`/skill_ok_<id>`), aktif tanpa restart, dapat dinonaktifkan.
- `internal/gateway/` — provider model: Vikey/direct (OpenAI-compatible), Ollama lokal, mock; routing tier + failover + redaksi PII + pencatatan biaya.
- `internal/memory/` — memori persisten pengguna (fakta/preferensi/instruksi) + retrieval hybrid FTS5 + vektor (embedding Ollama, opsional).
- `internal/observability/` — logging JSON (slog).
- `internal/policy/` — matriks permission (Owner/Operator/Viewer/Agent).
- `internal/scheduler/` — tugas terjadwal (cron) + task run + laporan hasil.
- `internal/skills/` — skill Markdown (FR-011): loader + validasi, pemilihan via pemicu, 3 skill bawaan.
- `internal/store/` — SQLite (WAL, satu penulis) + migrasi (skema v6: + vektor memori, laporan evaluasi, draf skill).
- `internal/tee/` — Token Efficiency Engine: klasifikasi tier + plafon biaya.
- `internal/tools/` — registry + executor tool (idempotency, timeout, batas output, JSON schema argumen) + tool bawaan: `time_now`, `echo`, `memory_save`, `memory_search`, `web_fetch` (opsional, wajib approval).
- `docs/` — panduan developer.
- `deploy/` — artefak deployment VPS (systemd unit, Caddyfile, install.sh, backup.sh, contoh env).

## Desain

Arsitektur, kontrak API/event, threat model, dan matriks permission ada di
dokumen framework (Thread 03, deliverable G2). Prinsip kunci:

- **Provider-agnostic** — provider/model dapat diganti tanpa mengubah business logic.
- **Approval tak dapat dilewati** — aksi konsekuensial selalu butuh persetujuan manusia.
- **Tanpa telemetri** — tidak ada data yang dikirim ke mana pun kecuali ke provider
  model yang dipilih pengguna.
- **Budget** — plafon biaya API Rp100.000/bulan (provisional), alert 80%.

## Lisensi

Open source, lisensi permissive. Pilihan spesifik (MIT vs Apache-2.0) diputuskan
sebelum rilis publik pertama — berkas LICENSE akan ditambahkan saat itu.
