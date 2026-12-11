<p align="center"><img src="docs/logo.png" width="140" alt="IDNBot"></p>

# IDNBot — My Independent Bot

**Ultralight · Supersmart · Effortless** — asisten AI pribadi yang berjalan di
perangkatmu sendiri (laptop Windows, Linux, STB Armbian, VPS, HP Android). Satu program Go
±20 MB, satu berkas SQLite, ±20–30 MB RAM, tanpa telemetri.

- Mengobrol lewat **Telegram** atau **dashboard** (Bahasa Indonesia / English).
- **Tim agent** dengan peran, model, skill, tool, memori, dan anggaran sendiri; `@nama`, grup dengan pemimpin, kerja paralel, serah-terima percakapan, dan templat tim sekali klik.
- **Model AI bebas**: Claude, OpenRouter, Vikey, OpenAI, Gemini, DeepSeek, Groq, Ollama — routing per tier + cadangan.
- **Memori** + **vault Obsidian** sebagai memori terstruktur; **skill** dari GitHub; tool **PDF**, **GitHub**, **MCP**.
- **Biaya terkendali**: rincian pemakaian token per tanggal/model/agent, plafon bulanan, peringatan 80%.
- **Aman**: tindakan berisiko menunggu persetujuan; dashboard hanya lokal + token, kode Telegram, atau (opsional) akun Google/GitHub.
- **Cadangan & pulihkan** dari dashboard (harian otomatis) dan **pembaruan otomatis** sekali klik.

## Dokumentasi

| Untuk | Dokumen |
|---|---|
| Pengguna | [Panduan Pengguna](docs/PANDUAN.md) · [User Guide (English)](docs/GUIDE.md) |
| Memasang di Windows dari kode sumber | [INSTALL-WINDOWS.md](docs/INSTALL-WINDOWS.md) |
| HP Android (Termux) | [ANDROID.md](docs/ANDROID.md) |
| Server / VPS | [DEPLOYMENT.md](docs/DEPLOYMENT.md) · [RUNBOOK.md](docs/RUNBOOK.md) |
| Pengembang | [DEVELOPER.md](docs/DEVELOPER.md) · [ARSITEKTUR.md](docs/ARSITEKTUR.md) · [KOMPATIBILITAS.md](docs/KOMPATIBILITAS.md) |
| Rencana & riwayat | [ROADMAP.md](docs/ROADMAP.md) · [CHANGELOG.md](CHANGELOG.md) |
| Melaporkan celah keamanan | [SECURITY.md](SECURITY.md) |
| English (dokumen di atas) | [docs/en/](docs/en/) — Architecture, Security, Compatibility, Deployment, Runbook, Windows, Developer, Roadmap, Android |
| Situs dokumentasi | https://idnbot.my.id/ · sumber: [`site/`](site/README.md) |

Materi perancangan awal (Threads, PRD, ADR) ada di [`framework/`](framework/README.md).

## Mulai cepat

1. Unduh program untuk sistemmu dari [Releases](https://github.com/agungmyid-git/idnbot/releases)
   (Windows: `…-windows-amd64.exe` dan `…-windows-amd64-bg.exe`).
2. Jalankan — browser membuka **http://localhost:47200/setup**.
3. Ikuti 5 langkah: bot Telegram → pemilik → model AI → plafon biaya → simpan.

Selanjutnya: [Panduan Pengguna](docs/PANDUAN.md).

**Dari kode sumber** (Go 1.27.4):

```sh
git clone https://github.com/agungmyid-git/idnbot.git
cd idnbot
make build
./idnbot
```

## Tata letak

- `cmd/idnbot/` — entrypoint (satu proses).
- `internal/agent/` — agent loop: percakapan terstruktur (assistant/tool), state task kanonis, tool (error dikembalikan ke model), approval, resume; konteks dari riwayat sesi + memori.
- `internal/api/` — HTTP server REST `/api/v1` (chat, tasks, approvals, costs, tools, schedules, sessions, memory, export, audit, skills, evals, Telegram, backup) + dashboard P0 (HTML terekam) + autentikasi Bearer.
- `internal/benchmark/` — suite benchmark Thread 08: injeksi prompt (FR-022) + memori (FR-013).
- `internal/channel/` — kanal chat: router pesan + adaptor Telegram (kanal utama, Bot API long polling).
- `internal/config/` — konfigurasi dari environment.
- `internal/eval/` — REA v1: suite evaluasi per tier (kualitas, biaya, latensi) + usulan adaptasi yang menunggu keputusan pemilik; jadwal opsional.
- `internal/evolve/` — evolusi terkendali: draf skill dari pola permintaan, disetujui pemilik via Telegram (`/skill_ok_<id>`), aktif tanpa restart, dapat dinonaktifkan.
- `internal/gateway/` — provider model: Claude (SDK resmi Anthropic), Vikey/direct (OpenAI-compatible), Ollama lokal (opsional), mock; routing tier + failover + redaksi PII + pencatatan biaya.
- `internal/memory/` — memori persisten pengguna (fakta/preferensi/instruksi) + retrieval hybrid FTS5 + vektor (embedding Ollama, opsional).
- `internal/observability/` — logging JSON (slog).
- `internal/policy/` — matriks permission (Owner/Operator/Viewer/Agent).
- `internal/scheduler/` — tugas terjadwal (cron) + task run + laporan hasil.
- `internal/skills/` — skill Markdown (FR-011): loader + validasi, pemilihan via pemicu, 3 skill bawaan; menu **Skill** di dashboard untuk memasang skill dari tautan GitHub (repositori/folder/`SKILL.md`, kompatibel dengan format SKILL.md umum) atau tulisan sendiri, mengaktifkan/mematikan, dan menghapus — tanpa restart. Skill adalah instruksi; IDNBot tidak menjalankan skrip dari skill.
- `internal/store/` — SQLite (WAL, satu penulis) + migrasi (skema v6: + vektor memori, laporan evaluasi, draf skill).
- `internal/tee/` — Token Efficiency Engine: klasifikasi tier + plafon biaya.
- `internal/tools/` — registry + executor tool (idempotency, timeout, batas output, JSON schema argumen) + tool bawaan: `time_now`, `echo`, `memory_save`, `memory_search`, `web_fetch` (opsional, wajib approval).
- `docs/` — panduan developer.
- `deploy/` — artefak deployment VPS (systemd unit, Caddyfile, install.sh, backup.sh, contoh env) + `android.sh` untuk HP Android (Termux).

## Desain

Arsitektur, kontrak API/event, threat model, dan matriks permission ada di
dokumen framework (Thread 03, deliverable G2). Prinsip kunci:

- **Provider-agnostic** — provider/model dapat diganti tanpa mengubah business logic.
- **Approval tak dapat dilewati** — aksi konsekuensial selalu butuh persetujuan manusia.
- **Tanpa telemetri** — tidak ada data yang dikirim ke mana pun kecuali ke provider
  model yang dipilih pengguna.
- **Budget** — plafon biaya API Rp100.000/bulan (provisional), alert 80%.

## Lisensi

Hak cipta © 2026 agung.my.id — seluruh hak dilindungi. Lihat [LICENSE](LICENSE).
Lisensi terbuka bisa dipertimbangkan bila kelak repositori dibuka untuk umum.
