# Runbook Operasi IDNBot

> English version: [en/RUNBOOK.md](en/RUNBOOK.md)

## Perintah harian

| Aksi | Perintah |
|---|---|
| Status | `sudo systemctl status idnbot` |
| Start/stop/restart | `sudo systemctl start\|stop\|restart idnbot` |
| Log (live) | `sudo journalctl -u idnbot -f` |
| Log (1 jam terakhir) | `sudo journalctl -u idnbot --since "1 hour ago"` |
| Health | `curl localhost:47200/healthz` |
| Backup manual | `sudo -u idnbot /opt/idnbot/backup.sh` atau `POST /api/v1/backup` |
| Daftar backup | `GET /api/v1/backups` |

## Backup & restore

- Backup otomatis: pasang timer harian yang memanggil `deploy/backup.sh`
  (atau cron: `0 3 * * * /opt/idnbot/backup.sh`).
- Backup disimpan di `IDNBOT_BACKUP_DIR` (default `/opt/idnbot/backups`),
  7 terbaru dipertahankan.
- Restore: hentikan service, salin berkas backup ke `idnbot.db`, start
  service, verifikasi healthz + satu chat.
- Uji restore berkala: salin backup ke mesin lain, jalankan Core dengan
  `IDNBOT_DB_PATH` mengarah ke salinan, verifikasi data.

## Upgrade

1. Backup dulu (`POST /api/v1/backup`).
2. `git pull` + build biner baru + `sudo ./deploy/install.sh ./idnbot`.
3. `sudo systemctl restart idnbot`; verifikasi healthz + chat.
4. Bila gagal: rollback (lihat DEPLOYMENT.md).

## Insiden

### Telegram tidak membalas
- Cek status di dashboard (bagian Telegram) atau `GET /api/v1/telegram/status`.
- `error` + "Unauthorized": token salah/dicabut → ganti
  `IDNBOT_TELEGRAM_TOKEN`, restart. Core mencoba ulang tiap 5 menit.
- `error` lain: cek jaringan VPS (`curl -I https://api.telegram.org`);
  polling di-retry otomatis dengan jeda bertambah (maks ~1 menit).
- `connected` tapi pesan diabaikan: user ID belum di
  `IDNBOT_TELEGRAM_ALLOW` (kirim `/id` ke bot), atau pesan dikirim dari
  grup (hanya chat pribadi yang diproses). Cek log "pesan Telegram diabaikan".
- Hanya SATU proses boleh memakai token yang sama (dua proses polling →
  error "Conflict" dari Telegram).


### Provider model gagal
- Gateway otomatis failover ke provider cadangan (≤1 retry).
- Bila semua provider gagal: task gagal dengan pesan jelas; cek kunci API
  dan tarif di `/etc/idnbot/idnbot.env`; cek log.
- Tanpa API key, sistem berjalan dalam mode terdegradasi (mock).

### Plafon biaya tercapai
- Task baru gagal dengan pesan "plafon". Cek biaya bulan ini di dashboard.
- Tindakan: tunggu bulan berikutnya, naikkan `IDNBOT_MONTHLY_CAP`
  (restart), atau periksa apakah ada task boros di audit.

### Disk penuh
- Cek `df -h`. Backup lama (di luar 7 terbaru) dihapus otomatis.
- Bila database membengkak: `VACUUM` lewat backup (backup baru =
  database ringkas), lalu ganti berkas saat service berhenti.

### Service tidak mau start
- `sudo journalctl -u idnbot -n 50` — baca error pertama.
- Penyebab umum: port dipakai, `idnbot.env` tidak valid, database rusak
  (pulihkan dari backup).

## Monitoring

- Health endpoint: `GET /healthz` (tanpa auth) — pasang di uptime monitor.
- Metrik: `GET /metrics` (format Prometheus; butuh token).
- Biaya: pantau total bulan ini di dashboard; peringatan dikirim ke
  Telegram saat mencapai 80% plafon.
