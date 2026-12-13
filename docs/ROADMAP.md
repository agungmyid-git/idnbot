## Roadmap menuju v1.0

> English version: [en/ROADMAP.md](en/ROADMAP.md)

Posisi saat ini: **v0.68** — semua P0, P1, dan P2 selesai, ditambah fitur lanjutan (belajar dari pengalaman, Beranda baru, menu Pemakaian dengan rincian asal biaya, perintah /cuaca), seluruh rencana **Kolaborasi tim** (kerja paralel, serah-terima, kotak pesan, templat tim, masuk dengan Google/GitHub), dan tiga pelajaran dari Paperclip (riwayat agent, klaim misi atomik, konteks tujuan). CI menjalankan tes dengan pendeteksi race. Riset Syra LP dipindah ke add-on terpisah (branch `addon/syra-lp`) dan baru ditimbang lagi setelah v1.0. Tinggal uji pemakaian sehari-hari sebelum menyatakan v1.0. v1.0 berarti *stabil untuk dipakai sehari-hari
tanpa perlu membuka terminal*: mudah dipasang dan diperbarui, datanya aman, dan
format konfigurasinya tidak lagi berubah-ubah.

Estimasi dihitung dalam **sesi** (satu sesi ≈ satu percakapan pengembangan
bersama Claude, ±1–3 jam) dan sudah termasuk pengujian.

### P0 — wajib sebelum v1.0

| # | Fitur | Kenapa | Estimasi |
|---|---|---|---|
| 1 | ✅ **Pembaruan otomatis** (v0.21.0): rilis binary di GitHub Releases + tombol "Perbarui" di dashboard | Kini setiap pembaruan perlu `git pull` dan `go build` secara manual | 2 sesi |
| 2 | ✅ **Pemasang untuk STB Armbian / Linux** (v0.28.0: `sudo ./idnbot install`): skrip satu baris + layanan systemd (menyala otomatis, restart bila crash) | Target utama: STB 2 GB sebagai server 24 jam | 1 sesi |
| 3 | ✅ **Backup & pulihkan dari dashboard** (v0.22.0): unduh/unggah cadangan, backup terjadwal ke folder lain (mis. Google Drive) | Saat ini backup bisa dibuat, tetapi belum bisa dipulihkan dari UI | 1 sesi |
| 4 | ✅ **Akses dashboard dari luar dengan aman** (v0.39.0: Tailscale Serve, kunci login berulang, kabar login dari luar, "Keluarkan semua perangkat"): panduan Tailscale/Cloudflare Tunnel + halaman masuk yang lebih kuat | STB tidak punya layar; dashboard perlu dibuka dari laptop/HP | 1 sesi |
| 5 | ✅ **Pembekuan format** (v0.24.0): migrasi konfigurasi berversi, pesan error server dua bahasa, dokumentasi pengguna lengkap | Syarat "stabil" — pembaruan tidak merusak data lama | 1–2 sesi |

### P1 — sangat berguna

| # | Fitur | Kenapa | Estimasi |
|---|---|---|---|
| 6 | ✅ **MCP lewat stdio** (v0.43.0) (menjalankan server MCP lokal, mis. `npx …`) | Sebagian besar server MCP populer memakai stdio, bukan HTTP | 1 sesi |
| 7 | ✅ **Gambar & foto** (v0.42.0) dari Telegram (model vision) | Foto dokumen, papan tulis, struk | 1 sesi |
| 8 | ✅ **Pencarian web** (v0.41.0) (tool `web_search`, mis. Brave/Tavily/SearXNG) | Saat ini hanya bisa membaca URL yang sudah diketahui | 1 sesi |
| 9 | ✅ **Agent pengembang** (v0.44.0): IDNBot mencatat ide/bug ke vault dan membuat issue GitHub untuk dikerjakan | Langkah pertama menuju "mengembangkan dirinya sendiri" yang tetap terkendali | 1 sesi |
| 10 | ✅ **Laporan berkala** (v0.40.0): ringkasan mingguan biaya, tugas, dan catatan baru ke Telegram | Pemantauan tanpa membuka dashboard | 0,5 sesi |

### P2 — nanti

| # | Fitur | Estimasi |
|---|---|---|
| 11 | ✅ Pesan suara Telegram → teks (v0.45.0) | 1 sesi |
| 12 | ✅ PDF hasil pindaian — dibaca langsung model yang mendukung PDF (v0.46.0) | 1 sesi |
| 13 | ✅ Integrasi kalender & email lewat MCP — panduan (v0.45.0) | 1 sesi |
| 14 | ✅ Multi-pengguna dengan memori terpisah per orang — mode tamu (v0.47.0) | 2 sesi |
| 15 | ✅ Kanal tambahan: WhatsApp resmi lewat Cloud API (v0.48.0); Discord ditunda (butuh websocket) | 2 sesi |

### Perkiraan total

- **P0 (wajib v1.0)** — semua selesai. Sisa menuju v1.0: uji coba pemakaian
  nyata (lihat [checklist uji coba](#checklist-uji-coba-menuju-v10) di bawah).
- P1 selesai (v0.40–v0.44), P2 selesai (v0.45–v0.48). Fitur lanjutan dan
  kolaborasi tim: v0.49–v0.66.

### Checklist uji coba menuju v1.0

v1.0 dinyatakan bila semua kotak di bawah tercentang pada pemakaian nyata di
STB (dan butir Android di HP), **tanpa membuka terminal** kecuali yang
disebut. Butir yang gagal dicatat sebagai issue, diperbaiki, lalu diuji ulang.

**A. Pemakaian sehari-hari** (lewat Telegram)

- [ ] Kirim "ingat: saya suka jawaban dalam bentuk poin" → jawaban berikutnya
      memakai poin, juga keesokan harinya.
- [ ] Minta "tiap hari jam 7 pagi kirim cuaca hari ini" → muncul di menu
      **Misi → Jadwal** dan pesan cuaca datang tepat waktu dua hari berturut-turut.
- [ ] Beri misi "susun 10 ide konten blog tentang hidup hemat" → misi selesai
      di latar dan hasilnya dikirim ke Telegram.
- [ ] Tanya "Kemarin kita membahas apa saja?" → jawabannya sesuai obrolan
      kemarin.
- [ ] Kirim pesan suara dan satu foto dokumen → keduanya dipahami.
- [ ] Satu tool berisiko (mis. baca halaman web) meminta persetujuan, dan
      balasan "setuju" di Telegram meneruskannya.

**B. Kerja tim**

- [ ] **Agent → 🧩 Templat tim → Pasang tim** → agent dibuat dan grup chat
      dengan pemimpinnya terbuka.
- [ ] Minta pekerjaan berbagian ("bagi ke Peneliti, Analis, dan Penulis lalu
      gabungkan") → bagian-bagiannya tampil bersamaan di **Papan tim**, lalu
      hasilnya digabung.
- [ ] Minta "minta Peneliti riset soal …, kabari saya nanti" → IDNBot langsung
      menjawab, balasan ✉️ menyusul.
- [ ] Serah-terima: minta tugas yang cocok untuk agent lain → agent itu
      menjawab; `/utama` di Telegram kembali ke IDNBot.

**C. Ketahanan STB**

- [ ] Cabut listrik STB lalu nyalakan lagi → IDNBot menyala sendiri dan
      Telegram menjawab dalam 2 menit, tanpa data hilang.
- [ ] Putuskan internet 10 menit lalu sambungkan lagi → IDNBot pulih sendiri
      dan pesan yang dikirim selama putus tetap dijawab.
- [ ] Berjalan 7 hari tanpa disentuh → tidak ada restart karena crash
      (halaman **Sistem**), memori tetap di bawah 100 MB.
- [ ] Pembaruan lewat **Tentang IDNBot → Perbarui sekarang** berhasil, dan
      pengaturan, memori, serta agent tetap utuh.
- [ ] Cadangan harian terbentuk otomatis. Satu cadangan dipulihkan di komputer
      lain (laptop), bukan di STB, dan isinya lengkap.
- [ ] Biaya sebulan tetap di bawah plafon; peringatan 80% datang bila
      plafon diturunkan sementara untuk uji.

**D. Akses & keamanan**

- [ ] Dashboard dibuka dari HP lewat alamat domain, masuk dengan kode Telegram;
      kabar "login dari luar" datang ke Telegram.
- [ ] **Keluarkan semua perangkat** membuat HP harus masuk ulang.

**E. HP Android lama** (opsional untuk v1.0, pakai bot Telegram terpisah)

- [ ] Pemasangan dengan `deploy/android.sh` berhasil (catat merek, versi
      Android, dan `uname -m`).
- [ ] IDNBot tetap menjawab setelah layar mati 1 jam dan setelah HP restart
      (dengan Termux:Boot).

### Sudah selesai (dari daftar ide)

- [x] Halaman versi & status build: menu **Tentang IDNBot** dan `/healthz` (versi + commit)
- [x] Manajemen memori: menu **Memori** (lihat, tambah, ubah, hapus, uji ingatan)
- [x] Log pengembangan per rilis: catatan otomatis di `IDNBot/Rilis/` pada vault (v0.20.0)
- [x] Uji tulis ke vault: tombol **Uji tulis** → `IDNBot/tes-koneksi.md` (v0.20.0)

### Fitur tambahan menuju v1.0 (disaring: ringan · pintar · mudah)

| # | Fitur | Status |
|---|---|---|
| 1 | Pemasang satu perintah + layanan systemd | ✅ v0.28.0 |
| 2 | Pencarian semua obrolan lama (FTS5) | ✅ v0.29.0 |
| 3 | Ringkasan otomatis percakapan panjang (hemat token) | ✅ v0.29.0 |
| 4 | Jadwal dengan bahasa biasa ("tiap Senin jam 7") | ✅ v0.30.0 |
| 5 | Buat agent dengan satu kalimat | ✅ v0.31.0 |
| 6 | Agent saling minta bantuan (`ask_agent`) | ✅ v0.32.0 |
| 7 | Misi: satu tujuan, dikerjakan sampai selesai di latar | ✅ v0.33.0 |
| 8 | Tingkat persetujuan + "setujui selalu untuk tool ini" | ✅ v0.34.0 |
| 9 | Profil orang + rapikan memori tiap malam | ✅ v0.35.0 |
| 10 | Dashboard bisa dipasang di HP (PWA) | ✅ v0.31.0 |
| 11 | Deteksi Ollama + model gratis saat setup | ✅ v0.36.0 |
| 12 | Webhook pemicu agent | ✅ v0.38.0 |
| 13 | Rahasia terenkripsi + disamarkan sebelum ke model | ✅ v0.37.0 |
| 14 | Belajar dari pengalaman: skill baru & perbaikan skill setelah tugas | ✅ v0.49.0 |

### Kolaborasi tim (dibuat seringan mungkin)

Agent bekerja sebagai tim tanpa menambah beban: IDNBot tetap satu program Go
dan satu berkas SQLite.

| # | Fitur | Status |
|---|---|---|
| 1 | Bagi kerja paralel ke beberapa agent (`delegate`) + batas bersamaan | ✅ v0.62.0 |
| 2 | Papan tim: siapa mengerjakan apa, status, hasil | ✅ v0.62.0 |
| 3 | Serah-terima percakapan ke agent lain (`handoff`) | ✅ v0.63.0 |
| 4 | Grup dengan pemimpin: `@nama` langsung ke anggota tanpa panggilan model, selain itu pemimpin yang membagi | ✅ v0.63.0 |
| 5 | Kotak pesan antar agent (asinkron, balasan kembali ke percakapan) | ✅ v0.64.0 |
| 6 | Templat tim sekali klik (mis. Riset → Tulis → Periksa) + agent sebagai berkas Markdown | ✅ v0.65.0 |
| 7 | Masuk dashboard dengan Google/GitHub (OAuth) | ✅ v0.66.0 |

Sengaja tidak dibuat: pustaka WhatsApp/Discord tidak resmi (berat), agent
pemrograman berat (≥512 MB RAM), agent yang memasang paket sistem atau
mengendalikan komputer (berisiko), aplikasi desktop terpisah (berat), dan
banyak backend sandbox (terlalu kompleks untuk asisten pribadi).

### Pelajaran dari Paperclip

[Paperclip](https://github.com/paperclipai/paperclip) (MIT) adalah *control
plane* untuk "perusahaan" agent AI: Node.js + Postgres, ratusan tabel. Idenya
diambil seperlunya, tetap dalam satu binary Go + SQLite:

| # | Ide Paperclip | Di IDNBot | Status |
|---|---|---|---|
| 1 | Governance with rollback | Riwayat konfigurasi agent + pulihkan versi | ✅ v0.67.0 |
| 2 | Atomic task checkout | Klaim misi atomik (lanjutkan/buat/batal) | ✅ v0.68.0 |
| 3 | Goal ancestry | Delegasi membawa tujuan misi/jadwal/permintaan awal | ✅ v0.68.0 |
| 4 | Routines → tiket | Sudah ada: jadwal membuat tugas + `task_runs` | ✅ sebelumnya |
| 5 | Izin aksi Allowed / Ask / Off | Sudah ada: aturan per tool | ✅ sebelumnya |

Tidak diambil: adapter ke agent coding eksternal (Claude Code, Codex) dan
eksekusi di worktree/sandbox — sejalan dengan "sengaja tidak dibuat" di atas;
multi-perusahaan dan org chart berjenjang — berlebihan untuk asisten pribadi.
