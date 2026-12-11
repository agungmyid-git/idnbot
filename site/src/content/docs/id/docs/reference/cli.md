---
title: Perintah
description: Perintah baris yang dikenali program idnbot.
---

Tanpa argumen, `idnbot` menjalankan IDNBot: dashboard di
`http://localhost:47200`, kanal Telegram/WhatsApp, jadwal, dan pekerjaan
latar. Saat pertama kali dijalankan, browser membuka halaman setup.

| Perintah | Kegunaan |
|---|---|
| `idnbot` | Menjalankan IDNBot |
| `idnbot open` | Membuka dashboard di browser (dipakai pintasan Desktop) |
| `idnbot version` | Menampilkan versi dan commit (`--version`, `-v` juga bisa) |
| `idnbot diag` | Memeriksa koneksi ke `api.telegram.org` dan `api.anthropic.com`, lalu menguji verifikasi token Telegram bila token sudah diisi |
| `sudo idnbot install` | Linux/STB: memasang IDNBot sebagai layanan systemd |
| `sudo idnbot service` | Linux/STB: status layanan |
| `sudo idnbot uninstall` | Linux/STB: menghapus layanan; data tetap ada |

## `idnbot install`

Memasang program ke `/opt/idnbot/bin` dan data ke `/opt/idnbot/data`, lalu
membuat layanan yang menyala saat perangkat hidup dan me-restart sendiri bila
mati. Bila IDNBot sudah pernah dipasang, folder dan datanya dipakai ulang.

| Pilihan | Bawaan | Arti |
|---|---|---|
| `--dir` | `/opt/idnbot` atau folder pemasangan lama | Folder pemasangan |
| `--data` | `<dir>/data` atau data pemasangan lama | Folder data |
| `--user` | `idnbot` | Pengguna sistem yang menjalankan IDNBot |
| `--port` | `47200` | Port dashboard |
| `--dry-run` | mati | Tampilkan langkahnya tanpa mengubah sistem |

`idnbot uninstall --dry-run` juga tersedia.

## Perintah sehari-hari di Linux

```bash
sudo systemctl status idnbot      # status
sudo journalctl -u idnbot -f      # log langsung
curl localhost:47200/healthz      # {"status":"ok"}
```

Lihat juga [Runbook operasi](../../deployment/runbook/).

## Bila jaringan IPv6 bermasalah

Bila `idnbot diag` macet di IPv6, jalankan dengan `IDNBOT_IPV4=1` agar semua
koneksi keluar lewat IPv4. Daftar lengkap pengaturan ada di
[Environment variable](../environment/).
