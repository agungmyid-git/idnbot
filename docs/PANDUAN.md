# Panduan Pengguna IDNBot

IDNBot adalah asisten AI pribadi yang berjalan di perangkatmu sendiri — laptop,
STB, atau VPS. Kamu mengobrol dengannya lewat **Telegram** atau **dashboard**
di browser. IDNBot mengingat hal penting tentangmu, bekerja dengan model AI
pilihanmu, dan selalu meminta izin sebelum melakukan hal yang berisiko.

> English version: [GUIDE.md](GUIDE.md)

Daftar isi:

1. [Memasang](#1-memasang)
2. [Setup pertama](#2-setup-pertama)
3. [Dashboard sekilas](#3-dashboard-sekilas)
4. [Mengobrol: Telegram dan Chat](#4-mengobrol-telegram-dan-chat)
5. [Tim agent](#5-tim-agent)
6. [Memori dan vault Obsidian](#6-memori-dan-vault-obsidian)
7. [Skill dan tools](#7-skill-dan-tools)
8. [Model AI, biaya, dan pemakaian token](#8-model-ai-biaya-dan-pemakaian-token)
9. [Persetujuan dan keamanan](#9-persetujuan-dan-keamanan)
10. [Cadangan dan pindah komputer](#10-cadangan-dan-pindah-komputer)
11. [Pembaruan](#11-pembaruan)
12. [Masalah umum](#12-masalah-umum)

---

## 1. Memasang

**Windows (disarankan):** unduh dua berkas dari halaman
[Releases](https://github.com/agungmyid-git/idnbot/releases) terbaru:

- `idnbot-vX.Y.Z-windows-amd64.exe` → ganti nama menjadi **`idnbot.exe`**
- `idnbot-vX.Y.Z-windows-amd64-bg.exe` → ganti nama menjadi **`idnbot-bg.exe`**
  (versi tanpa jendela, berjalan di latar)

Simpan keduanya di satu folder (mis. `C:\Users\Nama\idnbot`), lalu jalankan
`idnbot.exe`. Browser otomatis membuka halaman setup.

Ingin membangun dari kode sumber? Ikuti [INSTALL-WINDOWS.md](INSTALL-WINDOWS.md).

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

**HP Android (termasuk HP lama 32-bit)** — lewat Termux + Debian, tanpa root.
Langkah lengkap dan skripnya: [ANDROID.md](ANDROID.md).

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

## 2. Setup pertama

Halaman setup (`http://localhost:47200/setup`) terdiri dari 5 langkah:

1. **Bot Telegram** — buka Telegram, cari **@BotFather**, kirim `/newbot`,
   beri nama dan username berakhiran `bot`. Tempel token yang diberikan, klik
   **Periksa**.
2. **Pemilik** — kirim pesan apa saja (mis. `halo`) ke bot-mu, lalu klik
   **Ini saya** pada namamu. Hanya pemilik yang bisa mengobrol dan menyetujui
   tindakan.
3. **Model AI** — pilih penyedia (OpenRouter, Vikey, Kenari, Claude, OpenAI, Gemini,
   DeepSeek, Groq, Ollama, …) atau isi sendiri: nama, endpoint, API key, ID
   model. Klik **Uji koneksi**. Harga per juta token boleh dikosongkan.
   **Ingin gratis?** Bila Ollama berjalan di komputer ini, klik **Pakai Ollama
   (gratis)**; penyedia berlabel 🆓 punya model atau kuota gratis.
4. **Batas biaya & mode** — plafon biaya per bulan (Rp). *Mode ringan*
   disarankan untuk laptop, STB, dan VPS kecil.
5. **Simpan & jalankan** — salin **token dashboard** yang ditampilkan dan
   simpan di pengelola kata sandi. Token ini dipakai untuk masuk ke dashboard
   dari browser lain dan hanya ditampilkan sekali.

Semua pengaturan bisa diubah kapan saja lewat menu **Pengaturan**.

**Masuk ke dashboard:** klik **📨 Kirim kode ke Telegram**, lalu ketik 6 angka
yang dikirim bot ke Telegram-mu (berlaku 5 menit). Centang *Ingat perangkat
ini* agar tidak perlu masuk lagi selama 30 hari. Token dashboard tetap bisa
dipakai lewat *Masuk dengan token dashboard*. Tombol **Keluar** ada di kiri
bawah.

**Masuk dengan Google atau GitHub** (opsional, berguna bila dashboard dibuka
dari luar rumah):

1. Buat OAuth client.
   - Google: [Google Cloud Console](https://console.cloud.google.com/apis/credentials)
     → *Create credentials* → *OAuth client ID* → *Web application*.
   - GitHub: *Settings* → *Developer settings* → *OAuth Apps* → *New OAuth
     App*.
2. Isi alamat callback dengan alamat dashboard ditambah
   `/auth/google/callback` atau `/auth/github/callback`, mis.
   `https://bot.contoh.id/auth/github/callback`.
3. Tulis Client ID dan Secret di berkas env IDNBot (lihat
   `deploy/idnbot.env.example`). Jangan menempelkannya di chat atau
   menyimpannya di Git.
4. Isi `IDNBOT_LOGIN_ALLOW` dengan email atau nama pengguna GitHub yang boleh
   masuk, mis. `saya@gmail.com,github:namasaya`. Akun lain selalu ditolak.
5. Bila dashboard dibuka lewat domain atau proxy, isi `IDNBOT_PUBLIC_URL`
   (mis. `https://bot.contoh.id`) agar alamat callback-nya tepat.
6. Mulai ulang IDNBot. Halaman masuk akan menampilkan tombol **Masuk dengan
   Google** atau **Masuk dengan GitHub**.

Login ini memerlukan token dashboard (`IDNBOT_AUTH_TOKEN` atau setup awal).

## 3. Dashboard sekilas

Buka `http://localhost:47200`. Menu di kiri:

| Menu | Untuk apa |
|---|---|
| **Beranda** | Halaman sambutan: pita **Perlu perhatianmu** (persetujuan, versi baru, peringatan), status, tombol cepat, fitur unggulan, dan yang baru |
| **Chat** | Mengobrol dari browser, panggil agent dengan `@nama`, grup |
| **Pemakaian** | Biaya, token, dan permintaan per hari/model/agent/penyedia/sumber, tugas & biaya terbaru beserta rinciannya |
| **Agent** | Membuat dan mengatur tim agent |
| **Misi** | Tab **Misi** (tujuan besar dikerjakan di latar) dan tab **Jadwal** (perintah otomatis berkala) |
| **Memori** | Hal yang diingat IDNBot |
| **Skill** | Memasang/mematikan keahlian siap pakai |
| **Tools** | Kemampuan agen, vault Obsidian, GitHub, server MCP, pengaturan lanjutan |
| **Model AI** | Penyedia dan model per tier, beserta harga |
| **Sistem** | CPU, RAM, disk, suhu, riwayat 30 hari, pemeriksaan kesehatan, peringatan Telegram, **Data & cadangan**, akses dari luar |
| **Pengaturan** | Bot Telegram, pemilik, plafon biaya, mode ringan |
| **Tentang** | Penjelasan setiap fitur, versi, dan **Pembaruan** |

Di kiri bawah: status IDNBot, tombol **Gelap/Terang**, tombol bahasa
**🇬🇧 EN / 🇮🇩 ID**, **Keluar** (bila masuk lewat browser), dan **Hentikan**. Menu samping bisa **diringkas** agar
halaman lebih lebar: arahkan kursor ke menu lalu klik **«** — menu menjadi
jalur ikon (nama menu muncul saat kursor diarahkan); lebarkan lagi dengan **»**.

## 4. Mengobrol: Telegram dan Chat

Kirim pesan ke bot Telegram-mu, atau pakai menu **Chat** di dashboard.
IDNBot membalas dalam bahasa yang kamu pakai.

Perintah berguna:

| Tulis | Hasil |
|---|---|
| `ingat: saya lebih suka jawaban singkat` | Disimpan ke Memori |
| `@penulis buatkan caption …` | Memanggil agent tertentu |
| `ingatkan saya tiap Senin jam 7 untuk rapat` | Membuat jadwal berulang |
| `/nama-skill …` | Memakai skill tertentu |
| `/id` (Telegram) | Melihat user ID-mu |
| `setuju` / `selalu` / `tolak` (Telegram) | Menjawab permintaan persetujuan (`selalu` = tool itu berikutnya jalan tanpa bertanya; ubah di menu Tools) |

Cari obrolan lama lewat kotak **Cari di semua percakapan…** di halaman Chat,
atau tanyakan langsung ("apa yang kita bahas minggu lalu soal X?"). Percakapan
panjang diringkas otomatis sehingga IDNBot tetap ingat konteks lama.

Kirim **berkas** (PDF, TXT, MD, CSV, maks 20 MB) langsung ke bot Telegram atau
lewat tombol 📎 di Chat, lalu minta diringkas atau dianalisis. PDF hasil
pindaian (tanpa teks) dikenali otomatis dan dikirim langsung ke model yang bisa
membaca PDF (mis. Claude, GPT-4o/4.1, Gemini lewat OpenRouter).

**Foto & gambar**: kirim foto ke bot Telegram (atau gambar JPG/PNG/WebP lewat
📎) — struk, dokumen, papan tulis, tangkapan layar — lalu tanyakan isinya.
Butuh model yang bisa melihat gambar (mis. Claude, GPT-4o/4.1, Gemini,
Qwen-VL, Ollama `gemma3`/`qwen2.5vl`); bila model tidak mendukung, IDNBot
memberi tahu. Tip: foto dokumen juga bisa dipakai bila modelmu tidak membaca PDF.

## 5. Tim agent

Menu **Agent** → **Agent baru**. Cara tercepat: tulis satu kalimat di kotak
**✨ Jelaskan agent yang kamu mau** (mis. "agent yang membantu merencanakan
perjalanan hemat") lalu klik **Susun otomatis** — formulir terisi dan tinggal
ditinjau. Bisa juga mulai dari templat. Setiap agent punya:

- **Peran & instruksi** — cara kerja dan gaya bahasanya.
- **Model** — *Otomatis* (disarankan) atau model tertentu.
- **Skill & tool** — semua, atau pilih sendiri.
- **Memori** — *Bersama* (memakai memori utama), *Pribadi* (catatan sendiri),
  atau *Mati*.
- **Plafon bulanan** — batas biaya khusus agent ini.

**Detail & aktivitas** (tautan di kartu agent) menampilkan status kerjanya
(*Sedang bekerja*, *Menunggu persetujuan*, *Siap*), biaya bulan ini terhadap
plafon, grafik biaya 30 hari, model yang dipakai, riwayat tugas (klik untuk
membuka percakapannya), memori pribadi, dan konfigurasinya. Tab **Riwayat**
menyimpan setiap versi konfigurasi agent (50 terakhir) beserta isian yang
berubah; klik **Pulihkan versi ini** bila perubahan terbaru membuat agent
bekerja lebih buruk. Pemulihan juga dicatat, jadi bisa dibatalkan lagi.

Panggil di Chat atau Telegram dengan `@nama`. Untuk diskusi beberapa agent,
buat **Grup baru** di Chat: semua anggota menjawab bergiliran.

### Agent bekerja sama

- **Bertanya** — agent bisa bertanya ke agent lain yang lebih ahli
  (tool `ask_agent`, maks 3 kali per tugas).
- **Membagi kerja** — untuk pekerjaan yang punya beberapa bagian, agent
  membaginya ke beberapa agent sekaligus (tool `delegate`). Semua bagian
  dikerjakan **bersamaan**, lalu hasilnya digabung. Minta saja di Chat, mis.
  "bagi ke Peneliti, Analis, dan Penulis lalu gabungkan hasilnya".
  Maks 4 bagian per panggilan dan 8 per tugas.
- Agent penerima hanya memakai tool aman dan tidak bisa membagi lagi, jadi
  tidak ada persetujuan yang muncul di tengah jalan dan biaya tidak berputar.
- Bagian yang dibagikan (juga pertanyaan dan pesan) membawa **tujuan
  besarnya**: tujuan misi, perintah jadwal, atau permintaan awalmu di
  percakapan — jadi agent penerima tahu untuk apa bagiannya. Tugas dari
  webhook tidak diberi konteks ini karena isinya data dari layanan luar.
- **Mengirim pesan tanpa menunggu** — untuk pekerjaan panjang, agent
  mengirim pesan ke agent lain (tool `message_agent`) lalu langsung
  menjawabmu. Penerima bekerja di latar; balasannya masuk ke percakapan
  sebagai "✉️ Balasan untuk …" (dan dikabarkan lewat Telegram bila
  percakapannya bukan dari dashboard). Maks 3 pesan per tugas.
- **Menyerahkan percakapan** — bila seluruh obrolan lebih cocok untuk
  spesialis, agent menyerahkannya (tool `handoff`). Agent penerima langsung
  menjawab pesanmu, dan pesan berikutnya ditujukan kepadanya. Di Telegram,
  kirim `/utama` untuk kembali ke IDNBot; di dashboard, mulai chat baru atau
  pilih agent lain.
- **Grup dengan pemimpin** — saat membuat grup, pilih **Pemimpin**. Pesan
  tanpa sebutan hanya dijawab pemimpin, yang membagi kerja ke anggota bila
  perlu lalu menggabungkan hasilnya. `@nama` langsung ke anggota itu,
  `@semua` ke semua anggota. Tanpa pemimpin, semua anggota menjawab
  bergiliran.
- **Papan tim** (menu **Agent**, di bawah daftar agent; pesan latar
  bertanda ✉️, bisa dibatalkan) menampilkan siapa
  mengerjakan apa, statusnya, dan hasil tiap bagian.
- Jumlah agent yang bekerja bersamaan diatur `IDNBOT_TEAM_PARALLEL`
  (bawaan 3). Turunkan ke 1–2 di STB atau bila kuota API terbatas.
- **Templat tim** (menu **Agent** → **🧩 Templat tim**) — tekan **Pasang
  tim**. IDNBot membuat agent-agentnya sekaligus, lalu membuka grup chat
  dengan pemimpinnya. Templat yang tersedia:
  - **Tim Konten** (Riset → Tulis → Periksa)
  - **Tim Riset & Analisis** (Cari → Hitung → Rangkum)
  - **Tim Guru** (modul ajar → soal latihan → periksa)

  Agent yang sudah ada dengan ID yang sama dipakai ulang dan tidak ditimpa.
- **Agent sebagai berkas Markdown** — buka pengaturan agent → **⬇️ Ekspor
  .md** untuk mengunduhnya. Untuk memasang agent dari berkas: **Agent baru**
  → **📄 Impor dari berkas Markdown**. Formatnya:

  ```markdown
  ---
  name: Ahli Pajak
  emoji: 🧾
  role: Menjawab soal pajak
  memory: shared          # shared | private | off
  tools: web_search       # kosong = semua tool
  ---
  Jawab singkat dan sebutkan dasar aturannya.
  ```

## 6. Memori dan vault Obsidian

**Memori** berisi fakta, preferensi, dan instruksi tentangmu (maks 500 karakter
per memori, jumlah tidak dibatasi). Setiap pesan otomatis memakai 5 memori
paling relevan. Pakai **Uji ingatan** untuk melihat memori mana yang terpakai.

**Vault Obsidian** (Tools → Vault Obsidian) menjadikan catatan Obsidian-mu
memori terstruktur: IDNBot mengindeks catatan, `[[tautan]]`, backlink, alias,
dan tag, lalu membawa catatan yang relevan beserta catatan yang terhubung.

- IDNBot hanya **menulis** di subfolder `IDNBot/` di dalam vault.
- Menambah teks ke catatanmu sendiri selalu meminta persetujuan.
- Tombol **Uji tulis** memastikan folder vault bisa ditulisi.
- Setiap versi baru IDNBot mencatat rilisnya di `IDNBot/Rilis/`.

## 7. Skill dan tools

**Skill** adalah instruksi siap pakai untuk tugas tertentu. Menu **Skill** →
**Tambah skill** → tempel tautan GitHub (repositori, folder, atau `SKILL.md`)
→ **Ambil** → periksa pratinjau → **Pasang skill**. Pasang hanya dari sumber
yang kamu percaya.

**Tools** adalah kemampuan agen:

| Tool | Persetujuan |
|---|---|
| Jam & tanggal, simpan/cari memori, baca berkas, baca skill | Otomatis |
| Cari/baca catatan Obsidian, tulis catatan di folder IDNBot | Otomatis |
| Baca issue/PR/berkas GitHub | Otomatis |
| Baca halaman web, unduh PDF dari tautan | Minta persetujuan |
| Tambah ke catatanmu, buat issue/komentar GitHub | Minta persetujuan |
| Tool dari server MCP yang tidak ditandai *dipercaya* | Minta persetujuan |

**GitHub**: Tools → GitHub → centang *Aktifkan*. Untuk repositori privat, isi
fine-grained token dengan izin seminimal mungkin.

**Server MCP**: Tools → Server MCP → isi nama dan alamat (`https://…/mcp`) →
**Uji** → **Tambah ke daftar** → **Simpan**.

## 8. Model AI, biaya, dan pemakaian token

Menu **Model AI**: tambahkan penyedia, ambil daftar model, atur **tier**:

| Tier | Dipakai untuk |
|---|---|
| 0 | Pesan sangat singkat |
| 1 | Obrolan biasa |
| 2 | Analisis & ringkasan |
| 3 | Kode & tugas berat |
| 4 | Flagship — hanya bila diminta |

Model kedua di tier yang sama menjadi cadangan bila yang pertama gagal. Isi
harga per juta token agar biayanya dihitung; tanpa harga, biaya tidak
dihitung dan tidak dibatasi plafon.

Menu **Pemakaian** menampilkan biaya, jumlah permintaan, dan token
masuk/keluar untuk rentang tanggal pilihanmu (Hari ini, 7 hari, 30 hari,
Bulan ini, Bulan lalu, atau tanggal sendiri), lengkap dengan grafik harian dan
rincian per tanggal, model, agent, penyedia, atau **sumber** (Telegram,
evaluasi, jadwal, ringkasan obrolan, dll.). Klik satu hari untuk melihat
model apa saja yang dipakai.

Di **Task terbaru** dan **Biaya terbaru**, setiap baris diberi label asal.
Klik baris untuk melihat rinciannya: perintah, hasil, langkah, dan biaya per
panggilan model. Pertanyaan seperti "Berapa 17 dikali 23?" berlabel
**Evaluasi** adalah uji kualitas bawaan (Tools → Evaluasi berkala), bukan
perintah darimu. Pertanyaan dari satu putaran evaluasi digabung menjadi satu
baris "Evaluasi otomatis"; klik untuk melihat hasil per tingkat model.

Plafon bulanan (Pengaturan) menghentikan pemakaian model berbayar saat habis;
peringatan dikirim ke Telegram saat mencapai 80%.

## 9. Persetujuan dan keamanan

- Tindakan berisiko menunggu persetujuan di pita **Perlu perhatianmu** di **Beranda**
  atau di Telegram (balas `setuju` / `tolak`). Permintaan kedaluwarsa setelah
  24 jam.
- IDNBot hanya mendengarkan di komputer tempat ia berjalan (`127.0.0.1`);
  dari HP/laptop lain buka lewat Tailscale Serve (lihat *Buka dari HP lewat
  Tailscale*). Masuk dengan kode sekali pakai yang dikirim ke Telegram
  pemilik (maks 3 kode per 10 menit, 5 kali salah → kode hangus), atau dengan
  token dashboard.
- Data pribadi dan rahasia disamarkan sebelum dikirim ke model AI: email,
  nomor HP, API key (OpenAI/Claude/OpenRouter, GitHub, Google, AWS, Slack, Groq),
  token bot Telegram, JWT, kunci privat, kata sandi/PIN yang ditulis
  (`password: …`, `kata sandi … adalah …`), dan semua token/kunci milik IDNBot
  sendiri — model hanya melihat `[RAHASIA]`. Model lokal (Ollama) menerima
  teks apa adanya karena data tidak keluar dari komputer.
- Token & API key di `idnbot.config.json` disimpan **terenkripsi**
  (AES-256-GCM); kuncinya ada di `idnbot.key` (izin 0600) di folder yang sama.
  Bila berkas pengaturan tak sengaja terbagi tanpa `idnbot.key`, rahasianya
  tetap aman. Cadangan "dengan pengaturan" menyertakan keduanya.
- Isi dokumen dan hasil tool diperlakukan sebagai data, bukan perintah.
- **Jangan pernah membagikan** token bot, API key, token dashboard, atau
  `idnbot.config.json`. Bila token bot bocor, buat ulang lewat `/revoke` di
  @BotFather.

## 10. Cadangan dan pindah komputer

**Sistem → tab Data & cadangan**:

- **Buat cadangan sekarang** membuat satu berkas `.zip` berisi database dan
  skill. Centang *Sertakan pengaturan & kunci API* bila akan pindah komputer.
- Cadangan **otomatis harian** aktif sejak awal (10 terakhir disimpan). Isi
  *Salin juga ke folder* dengan folder Google Drive/OneDrive agar ada salinan
  di awan.
- **Pulihkan**: klik *Pulihkan* pada cadangan, atau **Unggah cadangan…** dari
  komputer lain. IDNBot menampilkan isinya, membuat **cadangan pengaman** dari
  keadaan sekarang, lalu memuat ulang dengan data cadangan.

Pindah ke komputer lain (mis. dari laptop ke STB): buat cadangan dengan
pengaturan → pasang IDNBot di komputer baru → selesaikan setup singkat →
**Unggah cadangan…** → centang *Pulihkan juga pengaturan* → **Pulihkan
sekarang**.

## 11. Pembaruan

IDNBot memeriksa versi baru setiap 6 jam dan mengabarimu lewat Telegram.
Buka **Tentang IDNBot → Pembaruan → Perbarui sekarang**: IDNBot mengunduh
program baru, memeriksa checksum-nya, menggantinya, lalu menyala ulang
sendiri. Data dan pengaturan tidak berubah.

Bila repositori IDNBot privat, isi token GitHub (izin *Contents: Read*) di
Tools → GitHub agar pembaruan bisa diunduh.

## 12. Masalah umum

| Gejala | Coba |
|---|---|
| Halaman dashboard tidak terbuka | Pastikan IDNBot berjalan (ikon di Desktop), lalu buka `http://localhost:47200`. Bila port terpakai, IDNBot memakai port berikutnya — lihat `idnbot.log`. |
| "Masuk ke IDNBot" terus muncul | Klik **Kirim kode ke Telegram**. Bila Telegram belum terhubung, pakai token dashboard (lihat `auth_token` di `idnbot.config.json`). |
| Ingin semua perangkat keluar | Ganti token dashboard (`auth_token`) — semua sesi masuk langsung batal. |
| Telegram tidak membalas | Beranda → status Telegram harus *terhubung* (rinciannya di Sistem → Pemeriksaan). Jaringan kantor/publik kadang memblokir Telegram; coba hotspot HP. |
| "Harga model belum diisi" | Isi harga di Model AI, atau biarkan (biaya tidak dihitung). |
| Vault tidak terindeks | Path harus folder yang berisi `.obsidian`. Klik **Indeks ulang**. |
| PDF tidak terbaca | PDF hasil pindaian butuh model yang bisa membaca PDF (Claude, GPT-4o/4.1, Gemini) — atau kirim foto halamannya. |
| Pembaruan gagal: repositori tidak ditemukan | Repositori privat → isi token GitHub di Tools. |
| IDNBot menolak menyala: "dibuat oleh IDNBot yang lebih baru" | Data/pengaturan berasal dari versi yang lebih baru. Pasang versi terbaru, atau pulihkan cadangan lama. |

Masih bermasalah? Lihat `idnbot.log` di folder IDNBot, atau buka issue di
GitHub.

### Buka dari HP lewat Tailscale

1. Di komputer/STB IDNBot (Tailscale sudah terpasang & masuk), jalankan sekali:
   `sudo tailscale serve --bg 47200` (port dashboard; perintah lengkapnya ada
   di **Sistem → Akses dari luar**).
2. Di HP/laptop: pasang aplikasi Tailscale, masuk dengan akun yang sama, buka
   `https://<nama-perangkat>.<tailnet>.ts.net`.
3. Masuk dengan kode Telegram, centang **Ingat saya**, lalu pasang sebagai
   aplikasi (📲).

IDNBot tetap hanya mendengarkan di `127.0.0.1` — tidak ada port yang dibuka ke
internet. Setiap login dari luar dikabarkan ke Telegram; 10 kali salah dalam
10 menit mengunci alamat itu 15 menit. Curiga? **Sistem → Keluarkan semua
perangkat**. Mematikan: `sudo tailscale serve --https=443 off`.

### Lewat domain sendiri (Cloudflare Tunnel)

Bila dashboard dibuka lewat domain publik (mis. `https://idnbot.domainmu.id`)
dengan Cloudflare Tunnel (`cloudflared` di perangkat IDNBot, diarahkan ke
`http://localhost:<port>`), dashboard terjangkau dari seluruh internet — maka:

- Pastikan login dashboard aktif (selalu aktif setelah setup lewat browser).
  Tanpa itu IDNBot menolak semua akses dari luar.
- Masuk dengan kode Telegram; 10 kali salah mengunci alamat itu 15 menit dan
  kamu dikabari. Setiap login dari luar juga dikabarkan.
- Halaman setup awal tidak pernah bisa dibuka lewat domain — hanya dari
  perangkat itu sendiri.
- Webhook bisa dipanggil layanan internet lewat
  `https://idnbot.domainmu.id/hook/…`.
- Lapisan tambahan (opsional, disarankan): *Cloudflare Access* (login email/
  Google di depan dashboard) — kecualikan jalur `/hook/` agar webhook tetap
  bisa dipanggil.

### Webhook — dipicu dari layanan lain

Menu **Tools → Webhook**: isi nama, pilih agent, tulis instruksi (mis.
"Ringkas pesan formulir kontak ini dalam 3 poin dan beri saran balasan"),
klik **Buat webhook**, lalu salin URL-nya (hanya ditampilkan sekali). Layanan
lain mengirim `POST` berisi JSON atau teks ke URL itu; hasilnya dikirim ke
Telegram. Tambahkan `?wait=1` untuk menerima jawaban langsung. IDNBot hanya
mendengarkan di `127.0.0.1`: skrip di komputer yang sama bisa langsung
memanggilnya, sedangkan dari internet perlu reverse proxy (mis. Caddy di VPS)
atau terowongan (mis. Cloudflare Tunnel).

### WhatsApp (resmi, Cloud API)

Butuh alamat HTTPS publik (mis. domain lewat Cloudflare Tunnel) dan akun
developer Meta.

1. developers.facebook.com → buat aplikasi (Business) → tambahkan produk
   **WhatsApp** → API Setup: catat **Phone number ID**; buat **access token
   permanen** lewat System User (Business Settings).
2. App settings → Basic: catat **App secret**.
3. IDNBot → Tools → **💬 WhatsApp (resmi)**: isi Phone number ID, access
   token, app secret, dan **nomor yang diizinkan** (format 628…, nomor pertama
   = pemilik; nomor lain mode tamu). Simpan.
4. Meta → WhatsApp → Configuration → Webhook: tempel alamat
   `https://domainmu/wa/webhook` dan **verify token** yang tampil di kartu
   tadi, lalu langganan **messages**.

Saat ini pesan teks; foto, suara, dan berkas tetap lewat Telegram. Setiap
pesan masuk dicek tanda tangannya (app secret) — pesan palsu ditolak. Bila
memakai Cloudflare Access, kecualikan jalur `/wa/webhook` (dan `/hook/`).
Biaya percakapan mengikuti ketentuan WhatsApp Business dari Meta.

### Pengguna lain (keluarga/tim)

Tambahkan user ID Telegram orang lain di Pengaturan (dipisah koma; ID
**pertama** adalah pemilik). Mereka memakai IDNBot dalam **mode tamu**:

- memori sendiri (perintah `ingat:` dan memori yang disimpan agent hanya
  untuk orang itu);
- tidak bisa melihat memori, profil orang, vault, obrolan, jadwal, atau misi
  milikmu;
- hanya tool aman (jam, memori miliknya, berkas yang ia kirim) — tidak ada
  internet, GitHub, jadwal, misi, atau persetujuan;
- batas biaya bulanan per orang (bawaan Rp10.000; ubah di Tools → Pengaturan
  lanjutan, atau `IDNBOT_GUEST_CAP`).

Pemakaian mereka tampil di laporan mingguan; memori mereka terlihat di menu
Memori dengan tanda 👥.

### Pesan suara (Telegram)

Kirim pesan suara ke bot — IDNBot membalas dulu dengan transkripnya
(🎤 "…"), lalu:

- **Voice note pendek (≤ 1 menit) yang kamu rekam langsung** → dianggap
  perintah dan dikerjakan seperti pesan biasa.
- **Pesan suara yang diteruskan** dari chat lain, **berkas audio**, atau
  **rekaman > 1 menit** → dianggap isi rekaman: IDNBot hanya mengirim
  transkripnya lalu bertanya mau diapakan. Balas mis. "ringkas" atau "apa
  tindak lanjutnya?".
- **Pesan suara dengan keterangan (caption)** → caption menjadi perintah
  atas transkripnya, mis. caption "ringkas jadi 3 poin".

Butuh penyedia **Groq**
(model `whisper-large-v3-turbo`, ada kuota gratis) atau **OpenAI** di menu
Model AI; dipilih otomatis (Groq diutamakan). Maks 10 menit per pesan.
Matikan dengan `IDNBOT_TRANSCRIBE=0`.

### Cuaca hari ini (/cuaca)

Ketik **/cuaca** di Telegram atau WhatsApp untuk cuaca kota bawaan, atau
**/cuaca Bandung** untuk kota lain. Jawaban langsung (tanpa model AI, tanpa
biaya): kondisi & suhu sekarang, kisaran suhu hari ini, peluang hujan,
kelembapan, dan angin — data dari Open-Meteo (gratis, tanpa API key). Kota
bawaan diatur di **Tools → Lanjutan → Kota cuaca bawaan** (atau
`IDNBOT_WEATHER_CITY`). Pertanyaan biasa seperti "hari ini di Bogor hujan
nggak?" juga dijawab lewat tool `weather_today`.

### Kalender & email lewat MCP

IDNBot tidak memasang integrasi kalender/email sendiri (agar tetap ringan);
gunakan **server MCP** — di Tools → Server MCP:

1. **Layanan MCP ber-alamat HTTP** — banyak layanan otomasi dan penyedia
   kalender/email kini menawarkan alamat MCP (`https://…/mcp`) setelah kamu
   menghubungkan akun di situs mereka. Tempel alamat + token, klik **Uji**.
2. **Server MCP lokal** — cari "Google Calendar", "Gmail", "Outlook", atau
   "CalDAV/IMAP" di direktori server MCP (mis.
   `github.com/modelcontextprotocol/servers`), lalu tempel perintahnya
   (`npx -y …` atau `uvx …`). Ikuti petunjuk server itu untuk login
   (biasanya sekali, menyimpan token di komputer IDNBot).

Saran aman: biarkan server **tidak dipercaya** dulu (setiap aksi minta
persetujuan), lalu atur **Setujui selalu** hanya untuk tool baca (mis.
"lihat agenda"), sedangkan tool kirim email/buat acara tetap **Tanya dulu**.
Contoh pemakaian: *"apa agendaku besok?"*, *"buat draf balasan email terakhir
dari Rina"*, atau jadwal *"setiap hari kerja jam 6 pagi: ringkas agenda hari
ini"*.

### Profil orang & memori rapi otomatis

Di menu **Memori**, jenis **Orang** menyimpan profil orang yang kamu kenal
(`Rina: rekan kerja, mengurus laporan bulanan`). Setiap kali namanya disebut,
profil itu ikut dipakai. Setiap malam (02.30) IDNBot memperbarui profil dari
chat hari itu dan menggabungkan memori yang dobel; ringkasannya dikirim ke
Telegram. Klik **Rapikan sekarang** untuk menjalankannya kapan saja, atau
matikan dengan `IDNBOT_MEMORY_TIDY=0`.

### Belajar dari pengalaman (skill tumbuh sendiri)

Setelah tugas yang **tidak sepele** selesai, yaitu memakai tool berkali-kali,
sempat gagal lalu berhasil, atau berisi koreksi darimu ("bukan begitu,
harusnya…"), IDNBot menulis pelajarannya:

- **Skill baru**, bila belum ada skill untuk jenis tugas itu, atau
- **Perbaikan skill** yang dipakai tugas itu, misalnya menambah langkah yang
  ternyata perlu. Versi lamanya disimpan.

Atur modenya di **Tools → Lanjutan → 🧠 Belajar dari pengalaman**:

- **Tanya dulu** (bawaan): pelajaran dikirim ke Telegram, lalu dipakai setelah
  kamu ketuk `/skill_ok_…` (atau tolak dengan `/skill_no_…`).
- **Otomatis**: langsung dipakai; IDNBot memberi kabar beserta
  `/skill_off_…` untuk membatalkan (perbaikan kembali ke versi lama). Mode
  ini juga berlaku untuk draf skill terjadwal dari pola permintaan.
- **Mati**.

Semua pelajaran tampil di **Skill → 🧠 Pelajaran & usulan skill**, lengkap
dengan tombol Pakai, Tolak, atau Kembalikan versi lama. Pagar pengamannya sama
dengan skill lain: skill tidak menambah izin tool, dan pelajaran yang memuat
password, token, atau alamat IP ditolak. Tugas sederhana tidak memanggil model
sama sekali, dan pelajaran dibatasi 4 per hari.

### Misi — pekerjaan besar di latar

Menu **Misi** → tulis tujuan (mis. "riset 5 ide usaha modal kecil, bandingkan,
lalu rekomendasikan satu") → pilih agent dan batas biaya → **Mulai misi**.
IDNBot menyusun langkah, mengerjakannya satu per satu, lalu mengirim laporan
akhir ke Telegram. Dari chat cukup tulis *"kerjakan di latar: …"*. Misi yang
berhenti (batas biaya tercapai atau IDNBot dimatikan) bisa dilanjutkan dengan
tombol **Lanjutkan**. Menekan Lanjutkan dua kali (atau dari dashboard dan
Telegram bersamaan) aman: misi hanya dikerjakan satu kali.

### Pasang dashboard di HP

- **Android (Chrome):** buka dashboard → menu ⋮ → *Instal aplikasi* /
  *Tambahkan ke layar utama*.
- **iPhone/iPad (Safari):** tombol Bagikan → *Tambah ke Layar Utama*.
- Di laptop, tombol **📲 Pasang aplikasi** muncul di kiri bawah bila tersedia.

Pemasangan penuh (jendela sendiri) butuh alamat HTTPS atau `localhost`. Lewat
alamat jaringan rumah (`http://192.168.…`), Android membuat pintasan biasa,
sedangkan iPhone tetap membuka layar penuh.
