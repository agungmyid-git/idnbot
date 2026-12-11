---
title: "Memasang"
description: "Memasang IDNBot di Windows, Linux, STB Armbian, Raspberry Pi, atau VPS."
---


**Windows (disarankan):** unduh dua berkas dari halaman
[Releases](https://github.com/agungmyid-git/idnbot/releases) terbaru:

- `idnbot-vX.Y.Z-windows-amd64.exe` → ganti nama menjadi **`idnbot.exe`**
- `idnbot-vX.Y.Z-windows-amd64-bg.exe` → ganti nama menjadi **`idnbot-bg.exe`**
  (versi tanpa jendela, berjalan di latar)

Simpan keduanya di satu folder (mis. `C:\Users\Nama\idnbot`), lalu jalankan
`idnbot.exe`. Browser otomatis membuka halaman setup.

Ingin membangun dari kode sumber? Ikuti [INSTALL-WINDOWS.md](https://github.com/agungmyid-git/idnbot/blob/main/docs/INSTALL-WINDOWS.md).

**Linux / STB Armbian / Raspberry Pi / VPS** — pilih berkas sesuai prosesor
(cek dengan `uname -m`):

| `uname -m` | Berkas |
|---|---|
| `aarch64` | `idnbot-vX.Y.Z-linux-arm64` (STB/Raspberry Pi 64-bit) |
| `armv7l` | `idnbot-vX.Y.Z-linux-arm` (STB/Raspberry Pi 32-bit) |
| `x86_64` | `idnbot-vX.Y.Z-linux-amd64` (PC/VPS) |

Salin ke perangkat (mis. `scp idnbot-…-linux-arm64 pengguna@stb:~/idnbot`), lalu:

```bash
chmod +x idnbot
sudo ./idnbot install
```

IDNBot memasang dirinya sebagai layanan: program di `/opt/idnbot/bin`, data di
`/opt/idnbot/data`, menyala otomatis saat perangkat dinyalakan, restart sendiri
bila mati, dan bisa memperbarui dirinya lewat dashboard. Bila sudah pernah
dipasang, folder & data lama dipakai ulang. Pilihan: `--dir`, `--data`,
`--user`, `--port`, `--dry-run` (lihat langkah tanpa mengubah apa pun).

Buka dashboard dari laptop lewat terowongan SSH:
`ssh -L 47200:localhost:47200 pengguna@stb`, lalu `http://localhost:47200`.
Perintah lain: `sudo ./idnbot service` (status), `journalctl -u idnbot -f`
(log), `sudo /opt/idnbot/bin/idnbot uninstall` (hapus layanan, data tetap).

Semua data IDNBot tersimpan di folder tempat program dijalankan:

| Berkas / folder | Isi |
|---|---|
| `idnbot.config.json` | Pengaturan; token & kunci API di dalamnya **terenkripsi** |
| `idnbot.key` | Kunci pembuka rahasia di `idnbot.config.json` — simpan bersama, jangan dibagikan |
| `idnbot.db` | Database: memori, percakapan, agent, biaya, jadwal |
| `skills/` | Skill yang kamu pasang |
| `files/` | Berkas yang kamu kirim (PDF, dll.) |
| `backups/` | Cadangan |
| `idnbot.log` | Catatan kerja (untuk mencari masalah) |

