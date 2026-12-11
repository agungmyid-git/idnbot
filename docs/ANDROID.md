# IDNBot di HP Android (Termux)

> English version: [en/ANDROID.md](en/ANDROID.md)

HP Android lama yang sudah tidak terpakai bisa dijadikan server IDNBot yang
menyala terus. IDNBot tidak punya aplikasi Android (APK). Program Linux-nya
dijalankan di dalam **Debian** yang dipasang di aplikasi **Termux** lewat
`proot-distro`. HP **tidak perlu di-root**.

> **Status: percobaan.** Cara ini belum diuji di banyak HP. Bila berhasil atau
> gagal di HP-mu, kabari lewat issue di GitHub, sertakan merek, versi Android,
> dan hasil `uname -m`.

Kenapa lewat Debian: program Linux IDNBot mencari DNS di `/etc/resolv.conf`
dan sertifikat HTTPS di `/etc/ssl`. Keduanya tidak ada di Android, sehingga
IDNBot yang dijalankan langsung di Termux tidak bisa menghubungi Telegram
atau penyedia AI. Di dalam Debian keduanya tersedia.

## Yang dibutuhkan

| | |
|---|---|
| Android | **7 atau lebih baru** (syarat Termux). Android 5–6 hanya bisa memakai Termux versi lama yang tidak dirawat lagi — tidak disarankan. |
| Prosesor | ARM 64-bit (`aarch64`) atau **ARM 32-bit (`armv7l`/`armv8l`)** — HP lama 32-bit tetap bisa. |
| Ruang kosong | ±1 GB (Termux + Debian ±600 MB, IDNBot ±20 MB, sisanya data). |
| RAM | IDNBot sendiri hanya ±30 MB. Di HP dengan RAM 2 GB atau kurang, Android lebih cepat menutup Termux — tutup aplikasi lain. |
| Lainnya | Charger (HP menyala terus), Wi-Fi, token bot Telegram, dan kunci API model AI. |

> **Sudah menjalankan IDNBot di tempat lain (mis. STB)?** IDNBot di HP adalah
> IDNBot kedua yang terpisah, dengan data sendiri. Pakai **bot Telegram
> sendiri** (token baru dari @BotFather). Dua IDNBot dengan satu token saling
> berebut pesan.

## 1. Pasang Termux

Unduh dari [F-Droid](https://f-droid.org/packages/com.termux/) atau dari
[GitHub Termux](https://github.com/termux/termux-app/releases) (pilih APK
`universal` bila ragu). **Jangan dari Google Play** — versi di sana berbeda
dan kurang lengkap. Termux dan tambahannya (Termux:Boot) harus dari sumber
yang sama.

Buka Termux, tunggu sampai muncul `~ $`, lalu cek prosesor:

```bash
uname -m
```

`aarch64`, `armv7l`, atau `armv8l` → lanjut. Hasil lain → HP ini belum bisa.

## 2. Jangan biarkan Android mematikan Termux

Lakukan sebelum memasang apa pun:

- **Baterai:** Setelan → Aplikasi → Termux → Baterai → **Tidak dibatasi**
  (nama menu berbeda tiap merek).
- **Wake lock:** tarik notifikasi Termux → **Acquire wakelock**. Skrip di
  bawah juga melakukannya otomatis.
- **Xiaomi, Oppo, Vivo, dll.:** buka daftar aplikasi terbaru, tekan lama
  Termux → ikon **kunci**.
- **Android 12 ke atas:** lihat [Android 12+](#android-12-ke-atas-phantom-process-killer).

## 3. Pasang IDNBot

Di Termux:

```bash
pkg install -y curl
```

```bash
curl -fsSLO https://raw.githubusercontent.com/agungmyid-git/idnbot/main/deploy/android.sh
```

```bash
sh android.sh pasang
```

Skrip ini memasang `proot-distro`, Debian (unduhan ±50 MB), lalu mengunduh
IDNBot terbaru yang sesuai prosesor HP dan memeriksa checksum-nya. Bila
ditanya selama `pkg update`, tekan Enter. Perintah ini aman diulang.

Setelah selesai, skrip tersimpan juga sebagai `~/idnbot-android.sh`.

## 4. Nyalakan

```bash
sh ~/idnbot-android.sh mulai
```

Pertama kali, browser HP membuka **http://localhost:47200/setup**. Ikuti
5 langkah setup seperti biasa (lihat [Panduan Pengguna](PANDUAN.md#2-setup-pertama)).

Setelah itu **jangan ketik `exit` di Termux** — cukup pindah ke aplikasi lain.
Notifikasi Termux yang menjaga IDNBot tetap hidup.

Perintah lain:

| Perintah | Fungsi |
|---|---|
| `sh ~/idnbot-android.sh status` | Apakah IDNBot berjalan |
| `sh ~/idnbot-android.sh log` | Ikuti catatan kerja (Ctrl+C untuk keluar) |
| `sh ~/idnbot-android.sh berhenti` | Matikan IDNBot |
| `sh ~/idnbot-android.sh ulang` | Matikan lalu nyalakan lagi |
| `sh ~/idnbot-android.sh boot` | Nyalakan otomatis saat HP hidup |

## 5. Buka dashboard dari laptop

Dashboard IDNBot hanya mendengarkan `localhost`, jadi dari laptop dibuka
lewat terowongan SSH ke Termux. Di Termux, sekali saja:

```bash
pkg install -y openssh
```

```bash
passwd
```

```bash
sshd
```

Alamat HP ada di Setelan → Wi-Fi → jaringan yang tersambung. Di laptop:

```bash
ssh -p 8022 -L 47200:localhost:47200 alamat-hp
```

Lalu buka `http://localhost:47200` di browser laptop. Cara lain yang bisa
dibuka dari mana saja: [Tailscale](PANDUAN.md#buka-dari-hp-lewat-tailscale).

## Agar tetap menyala

### Setelah HP restart

Tanpa Termux:Boot, IDNBot tidak menyala sendiri. Buka Termux, lalu:

```bash
sh ~/idnbot-android.sh mulai
```

Untuk otomatis: pasang aplikasi **Termux:Boot** (dari sumber yang sama dengan
Termux), buka sekali, lalu jalankan `sh ~/idnbot-android.sh boot`.

### Android 12 ke atas: phantom process killer

Android 12+ mematikan proses anak sebuah aplikasi bila jumlahnya lebih dari 32
atau memakai banyak CPU di latar. Debian dan IDNBot adalah proses anak
Termux, jadi bisa ikut mati. Matikan pemeriksaan ini dengan salah satu cara:

- **Opsi pengembang → Disable child process restrictions** (Android 14+, bila
  ada). Opsi pengembang muncul setelah mengetuk *Nomor versi* 7 kali di
  *Tentang ponsel*.
- **Lewat `adb`** dari komputer (USB debugging aktif):

  ```bash
  adb shell device_config set_sync_disabled_for_tests persistent
  ```

  ```bash
  adb shell device_config put activity_manager max_phantom_processes 2147483647
  ```

  ```bash
  adb shell settings put global settings_enable_monitor_phantom_procs false
  ```

Android 7–11 tidak punya pembatas ini.

## Pembaruan, cadangan, dan data

- **Pembaruan** lewat dashboard seperti biasa (Tentang IDNBot → Pembaruan):
  IDNBot mengganti programnya sendiri lalu menyala ulang.
- **Data** ada di `/root/idnbot` di dalam Debian, atau dari Termux di
  `$PREFIX/var/lib/proot-distro/installed-rootfs/debian/root/idnbot`.
  Isinya sama dengan di komputer: `idnbot.config.json`, `idnbot.key`,
  `idnbot.db`, `backups/`, dll.
- **Cadangan** harian otomatis tetap berjalan. Unduh cadangan ke komputer
  dari dashboard sesekali — bila Termux di-uninstall, semua data ikut hilang.

## Menghapus

```bash
sh ~/idnbot-android.sh berhenti
```

```bash
proot-distro remove debian
```

Perintah kedua menghapus Debian beserta **semua data IDNBot**. Unduh
cadangan dulu bila masih diperlukan.

## Masalah umum

| Gejala | Coba |
|---|---|
| `prosesor … belum didukung` | HP ini bukan ARM/x86_64; IDNBot belum bisa berjalan di sana. |
| IDNBot mati sendiri saat layar mati | Periksa setelan baterai, wake lock, kunci di aplikasi terbaru, dan (Android 12+) phantom process killer. |
| `IDNBot belum menjawab setelah 60 detik` | `sh ~/idnbot-android.sh log` untuk melihat sebabnya. HP lambat kadang butuh lebih lama — cek lagi dengan `status`. |
| Telegram tidak membalas | Pastikan IDNBot dijalankan lewat skrip ini (di dalam Debian), bukan langsung di Termux. Pastikan juga tidak ada IDNBot lain yang memakai token bot yang sama. |
| Jam jadwal meleset | Skrip memakai zona waktu HP; periksa Setelan → Tanggal & waktu. |
