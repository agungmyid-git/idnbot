# Instalasi IDNBot di Windows lewat PowerShell

Semua langkah diketik di **PowerShell** (Start → ketik "PowerShell" → Enter).
Tidak perlu hak administrator, kecuali saat winget memasang Git/Go (Windows
akan meminta izin).

## 1. Pasang Git dan Go (sekali saja)

```powershell
winget install --id Git.Git -e
```

```powershell
winget install --id GoLang.Go -e
```

**Tutup PowerShell lalu buka lagi** (agar perintah `git` dan `go` dikenali),
kemudian periksa:

```powershell
git --version
go version
```

Versi Go yang terpasang boleh lebih lama dari 1.27.4 — saat build pertama Go
otomatis mengunduh versi yang dibutuhkan (`go: downloading go1.27.4`).

## 2. Ambil kode IDNBot

Repo masih privat: saat `git clone`, jendela login GitHub akan muncul —
masuk dengan akun yang punya akses.

```powershell
cd $HOME
git clone https://github.com/agungmyid-git/idnbot.git
cd idnbot
git checkout claude/nifty-mendel-j2ezlj
```

(Setelah PR di-merge, langkah `git checkout` tidak diperlukan lagi.)

## 3. Build

```powershell
$env:CGO_ENABLED = "0"
go build -o idnbot.exe ./cmd/idnbot
```

Build pertama butuh beberapa menit (mengunduh dependensi). Hasilnya
`idnbot.exe` (±20 MB).

## 4. Siapkan folder IDNBot dan jalankan

Konfigurasi dan database disimpan di folder tempat IDNBot dijalankan, jadi
pakai folder khusus `idnbot-app` — **namanya harus berbeda dari folder kode
`idnbot`**: Windows tidak membedakan huruf besar/kecil, jadi `IDNBot` dan
`idnbot` adalah folder yang sama.

```powershell
New-Item -ItemType Directory -Force "$HOME\idnbot-app" | Out-Null
Copy-Item .\idnbot.exe "$HOME\idnbot-app\"
cd "$HOME\idnbot-app"
.\idnbot.exe
```

Browser terbuka otomatis ke **http://localhost:47200/setup** — ikuti 5
langkahnya (token bot Telegram, pemilik, model AI, plafon, simpan). Bila
browser tidak terbuka, buka alamat itu secara manual.

Biarkan jendela PowerShell tetap terbuka selama IDNBot dipakai. Berhenti:
tekan **Ctrl+C**.

## 5. Menjalankan lagi di lain waktu

```powershell
cd "$HOME\idnbot-app"
.\idnbot.exe
```

## 6. Jalankan tanpa terminal (ikon Desktop + otomatis saat Windows menyala)

Buat versi **tanpa jendela** (`idnbot-bg.exe`) di folder yang sama dengan
`idnbot.exe` dan konfigurasinya. `idnbot.exe` biasa tetap dipakai untuk
`diag` dan pemakaian lewat terminal.

```powershell
cd $HOME\idnbot-app        # ganti bila IDNBot-mu dijalankan dari folder lain
$env:CGO_ENABLED = "0"
go build -ldflags "-H=windowsgui" -o idnbot-bg.exe $HOME\idnbot\cmd\idnbot
```

(Bila menjalankan IDNBot langsung dari folder kode `$HOME\idnbot`, cukup
`cd $HOME\idnbot` lalu `go build -ldflags "-H=windowsgui" -o idnbot-bg.exe ./cmd/idnbot`,
dan pakai `$HOME\idnbot` di perintah shortcut di bawah.)

Buat **ikon IDNBot di Desktop** dan **jalan otomatis saat Windows menyala**
(sekali saja):

```powershell
$dir = (Get-Location).Path
Copy-Item "$HOME\idnbot\internal\api\assets\favicon.ico" "$dir\idnbot.ico" -Force -ErrorAction SilentlyContinue
$ws  = New-Object -ComObject WScript.Shell
$d = $ws.CreateShortcut("$([Environment]::GetFolderPath('Desktop'))\IDNBot.lnk")
$d.TargetPath = "$dir\idnbot-bg.exe"; $d.Arguments = "open"; $d.WorkingDirectory = $dir
$d.IconLocation = "$dir\idnbot.ico"; $d.Save()
$s = $ws.CreateShortcut("$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Startup\IDNBot.lnk")
$s.TargetPath = "$dir\idnbot-bg.exe"; $s.WorkingDirectory = $dir; $s.Save()
```

Sudah punya ikon Desktop dari versi sebelumnya? Ganti gambarnya dengan logo
IDNBot (jalankan dari folder tempat `idnbot-bg.exe` berada):

```powershell
$dir = (Get-Location).Path
Copy-Item "$HOME\idnbot\internal\api\assets\favicon.ico" "$dir\idnbot.ico" -Force
$ws = New-Object -ComObject WScript.Shell
$d = $ws.CreateShortcut("$([Environment]::GetFolderPath('Desktop'))\IDNBot.lnk")
$d.IconLocation = "$dir\idnbot.ico"; $d.Save()
```

Cara pakai sehari-hari:

- **Ikon IDNBot di Desktop** — klik dua kali: IDNBot menyala di latar
  (tanpa jendela) dan dashboard terbuka di browser. Bila IDNBot **sudah**
  menyala, ikon hanya membuka dashboard — tidak pernah menjalankan bot kedua.
- **Saat Windows menyala** — IDNBot menyala sendiri di latar.
- **Menghentikan** — dashboard → tombol **⏻ Hentikan** (kiri bawah, di bawah menu).
- **Log** — tanpa terminal, log ditulis ke `idnbot.log` di folder yang sama.

Membatalkan jalan otomatis / menghapus ikon:

```powershell
Remove-Item "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Startup\IDNBot.lnk"
Remove-Item "$([Environment]::GetFolderPath('Desktop'))\IDNBot.lnk"
```

Catatan: IDNBot hanya membalas Telegram selama komputer menyala dan
terhubung internet. Untuk bot yang selalu aktif 24 jam, jalankan di VPS
(`docs/DEPLOYMENT.md`).

## 7. Memperbarui IDNBot

Hentikan IDNBot dulu (Ctrl+C), lalu:

```powershell
cd $HOME\idnbot
git pull
$env:CGO_ENABLED = "0"
go build -o idnbot.exe ./cmd/idnbot
go build -ldflags "-H=windowsgui" -o idnbot-bg.exe ./cmd/idnbot
Copy-Item .\idnbot.exe, .\idnbot-bg.exe "$HOME\idnbot-app\" -Force
```

Hentikan IDNBot dulu (dashboard → ⏻ Hentikan) sebelum menyalin, karena
Windows tidak mengizinkan menimpa program yang sedang berjalan.

Bila IDNBot dijalankan langsung dari folder kode `$HOME\idnbot` (tanpa
folder `idnbot-app`), lewati baris `Copy-Item` — hasil build sudah berada
di tempatnya. Folder yang dipakai ikon Desktop bisa dicek dengan:

```powershell
(New-Object -ComObject WScript.Shell).CreateShortcut("$([Environment]::GetFolderPath('Desktop'))\IDNBot.lnk").TargetPath
```

Konfigurasi (`idnbot.config.json`) dan data (`idnbot.db`) di
`$HOME\idnbot-app` tidak tersentuh.

## Masalah umum

| Gejala | Solusi |
|---|---|
| `git`/`go` tidak dikenali | Tutup dan buka lagi PowerShell setelah `winget install`. |
| Port 47200 sudah terpakai | IDNBot otomatis memakai port berikutnya (47201, 47202, …) — lihat alamatnya di baris log `dashboard IDNBot`. Untuk port tetap: `$env:IDNBOT_PORT = "47300"; .\idnbot.exe`, lalu buka `http://localhost:47300/setup`. |
| Setup: "tidak bisa menghubungi server Telegram" (`context deadline exceeded`) | Bukan token salah — jaringan tidak sampai ke api.telegram.org. Cek `Test-NetConnection api.telegram.org -Port 443`. Bila `False`: jaringan kantor/sekolah memblokir Telegram → coba hotspot HP, atau jalankan IDNBot di VPS. Bila jaringan butuh proxy (`netsh winhttp show proxy`): `$env:HTTPS_PROXY = "http://alamat-proxy:port"; .\idnbot.exe`. |
| Telegram/API model gagal padahal `curl.exe https://api.telegram.org` berhasil | Jalankan diagnosis dari folder IDNBot: `.\idnbot.exe diag` — menguji koneksi dari program ini lewat IPv4/IPv6 dan menyimpulkan penyebabnya. Bila IPv6 macet: `$env:IDNBOT_IPV4 = "1"; .\idnbot.exe`. Bila semua gagal: izinkan `idnbot.exe` di antivirus/firewall. |
| Bot Telegram tidak membalas | Pastikan hanya **satu** IDNBot yang berjalan dengan token yang sama (laptop *atau* VPS). Cek status di dashboard → bagian Telegram. |
| Lupa token dashboard | Hentikan IDNBot, buka `$HOME\idnbot-app\idnbot.config.json` di Notepad, lihat `auth_token`. |
| Ingin mulai dari nol | Hentikan IDNBot, hapus `idnbot.config.json` (dan `idnbot.db` bila ingin menghapus riwayat) di `$HOME\idnbot-app`, jalankan lagi. |
