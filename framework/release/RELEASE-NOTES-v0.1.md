# Release Notes — IDNBot v0.1
Status: DRAF — diterbitkan saat G7 lulus (production release).
Tanggal draf: 23 November 2026.

## Apa itu IDNBot
Asisten AI mandiri (My Independent Bot): satu proses Go, satu biner
statis, satu database SQLite. Provider-agnostic (Vikey/direct/Ollama),
approval tak dapat dilewati, tanpa telemetri.

## Fitur v0.1
- Chat satu agen dengan riwayat sesi + memori persisten (perintah `ingat:`).
- Routing 5 tier + failover + pencatatan biaya per task (plafon
  Rp100.000/bln provisional, alert 80% via WhatsApp).
- Tools dengan idempotency + matriks permission + antrean approval
  (dashboard dan balasan WhatsApp `setuju`/`tolak`).
- Tugas terjadwal (cron) + laporan hasil ke self-chat WhatsApp.
- Dashboard P0: overview, chat, task, biaya, approval, memori, jadwal,
  WhatsApp/QR, backup — dilindungi token Bearer.
- Backup/restore SQLite (VACUUM INTO, 7 terbaru) + ekspor data JSON.
- Metrik Prometheus (`/metrics`) + health check (`/healthz`).
- Kanal WhatsApp (pairing QR, allowlist, default self-chat).
- Rate limit API per IP (token bucket, 429 + Retry-After); berkas sesi
  WhatsApp dikunci 0600.
- Biner statis 19,5 MB (strip simbol debug).

## Persyaratan
- VPS 2 vCPU / 4 GB RAM (VPSHosting.id VPS Pro) atau setara, Ubuntu 24.04.
- Go 1.27.4 untuk build (biner statis, tanpa runtime lain).
- Kunci API Vikey (PAYG) atau API OpenAI-compatible untuk tier berbayar;
  tier 0 lokal memakai Ollama (gratis, tanpa kunci).

## Known issues
- Retrieval memori FTS5: 80% pada suite 10 kasus (celah sinonim);
  retrieval vektor di v0.2.
- Token autentikasi tunggal (rotasi via ganti env + restart).
- Latensi tier 0 lokal di VM pengujian 37–73 dtk/jawaban (model 1,7B,
  CPU bersama); baseline VPS (qwen3:4b) belum diukur.
- FR Should ditunda ke v0.2: skills Markdown, retrieval dokumen, Telegram.

## Upgrade dari rc1
Migrasi database otomatis (skema v3). Backup dulu (`POST /api/v1/backup`),
ganti biner, restart service. Rollback: pulihkan backup + biner lama.
