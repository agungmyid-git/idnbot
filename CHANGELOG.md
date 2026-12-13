# Catatan perubahan IDNBot

Format versi: **MAYOR.MINOR.PATCH** (lihat `internal/version/version.go`).

- **PATCH** — perbaikan kecil atau tampilan (0.9.0 → 0.9.1).
- **MINOR** — fitur baru yang tetap cocok dengan konfigurasi lama (0.9.x → 0.10.0).
- **MAYOR** — perubahan besar; **1.0.0** = rilis stabil pertama.

Versi yang berjalan tampil di kiri bawah dashboard dan di `/healthz`.

## 0.68.0
- **Misi tidak bisa lagi dikerjakan dua kali bersamaan** (diadaptasi dari
  "atomic checkout" di Paperclip). Sebelumnya, menekan **Lanjutkan** dua kali
  atau melanjutkan dari dashboard dan Telegram bersamaan bisa menjalankan
  satu misi di dua pekerja sekaligus, dengan biaya ganda. Kini pemeriksaan
  status dan perubahannya terjadi dalam satu perintah database: hanya satu
  permintaan yang menang, sisanya mendapat pesan "hanya misi yang terjeda
  atau gagal yang bisa dilanjutkan".
  - Batas 2 misi aktif juga diperiksa secara atomik saat membuat dan
    melanjutkan misi.
  - Membatalkan misi tanpa pekerja tidak lagi bisa menimpa misi yang baru
    saja dilanjutkan.
  - Pengaman kedua: pekerja baru untuk misi yang sama menunggu pekerja lama
    selesai menutup diri.
  - Batal yang datang tepat di antara klaim Lanjutkan dan mulainya pekerja
    kini tetap berlaku: Lanjutkan tidak menimpa status, dan pekerja berhenti
    bila misinya sudah tidak aktif.
- **Agent yang menerima delegasi kini tahu tujuan besarnya** (diadaptasi dari
  "goal ancestry"). Bagian dari `delegate`, pertanyaan `ask_agent`, dan pesan
  kotak pesan menyertakan konteks dari akar pekerjaan: tujuan misi, perintah
  jadwal, atau permintaan awal di percakapan (maks 700 karakter), ditelusuri
  melewati rantai agent → agent. Tugas dari webhook sengaja tidak diberi
  konteks karena isinya data dari layanan luar. Papan tim tetap menampilkan
  instruksi bagiannya saja.
- **Dashboard & dokumen:** daftar **Yang baru** memuat 0.67–0.68; kartu fitur
  *Tim agent* menyebut tab Riwayat dan konteks tujuan; PANDUAN/GUIDE
  menjelaskan tab Riwayat, konteks tujuan delegasi, dan Lanjutkan misi yang
  aman ditekan dua kali; ROADMAP mencatat posisi v0.68 dan tabel *Pelajaran
  dari Paperclip* (yang diambil dan yang sengaja tidak).

## 0.67.0
- **Riwayat konfigurasi agent + pulihkan** (diadaptasi dari "governance with
  rollback" di Paperclip): setiap kali agent dibuat, diubah, diimpor, atau
  dipasang lewat templat tim, salinan utuh konfigurasinya (nama, peran,
  instruksi, model, skill, tools, memori, plafon, status) disimpan sebagai
  revisi — maksimal 50 per agent.
  - Tab baru **Agent → (detail) → Riwayat**: daftar versi, isian yang berubah
    dibanding versi sebelumnya, isi lengkap tiap versi, dan tombol
    **Pulihkan versi ini**. Pemulihan dicatat sebagai revisi baru (*Dipulihkan
    #N*), jadi bisa dibatalkan lagi, dan masuk log audit (`agent:restore`).
  - Agent lama yang belum punya riwayat: perubahan pertama mencatat keadaan
    sebelumnya lebih dulu (*Keadaan awal*), jadi perubahan itu pun bisa
    dibatalkan. Simpan ulang tanpa perubahan tidak menambah revisi.
  - Revisi yang memakai tool yang kini tidak dikenal ditolak dengan pesan jelas.
  - API: `GET /api/v1/agents/{id}/revisions`,
    `POST /api/v1/agents/{id}/revisions/{rev}/restore`.
  - Skema database **22** (tabel `agent_revisions`); menghapus agent ikut
    menghapus riwayatnya.

## 0.66.1
- **Dashboard menyusul fitur kolaborasi tim:** kartu fitur *Tim agent* dan
  *Chat* di halaman Tentang kini menjelaskan kerja paralel, Papan tim, kotak
  pesan, serah-terima, grup dengan pemimpin, templat tim, dan ekspor/impor
  agent `.md`. Kartu *Akses dari luar* menyebut masuk dengan Google/GitHub.
  Daftar **Yang baru** memuat 0.61–0.66.
- **Terjemahan Inggris** yang tertinggal: peran agent di Templat tim, contoh
  impor Markdown, catatan model tanpa harga di Pemakaian, petunjuk persetujuan
  tool, petunjuk WhatsApp dan MCP di Tools, contoh alamat skill, dan alasan
  skill bawaan yang belum aktif.
- **Dokumen:** variabel `IDNBOT_TEAM_PARALLEL`, `IDNBOT_GOOGLE_*`,
  `IDNBOT_GITHUB_CLIENT_*`, `IDNBOT_LOGIN_ALLOW`, dan `IDNBOT_PUBLIC_URL` di
  halaman Variabel lingkungan situs; login Google/GitHub dan batas kerja tim di
  SECURITY; skema database 21 di KOMPATIBILITAS; posisi ROADMAP v0.66; README.

## 0.66.0
- **Masuk dashboard dengan Google atau GitHub** (OAuth 2.0 + PKCE, tanpa
  pustaka tambahan).
  - Atur `IDNBOT_GOOGLE_CLIENT_ID`/`_SECRET` dan/atau
    `IDNBOT_GITHUB_CLIENT_ID`/`_SECRET`, plus `IDNBOT_LOGIN_ALLOW`.
    `IDNBOT_LOGIN_ALLOW` wajib: hanya email terverifikasi atau nama pengguna
    GitHub di daftar itu yang boleh masuk.
  - Halaman masuk menampilkan tombol **Masuk dengan Google** atau **Masuk
    dengan GitHub**, dengan pilihan *Ingat perangkat ini (30 hari)*. Login
    lewat kode Telegram dan token dashboard tetap jalan.
  - Hasilnya sesi dashboard biasa, jadi **Keluarkan semua perangkat** juga
    membatalkannya.
  - Akun yang tidak diizinkan dihitung sebagai percobaan masuk salah (kunci
    15 menit) dan dicatat di audit. Login dari luar dikabarkan ke Telegram
    pemilik beserta akunnya.
  - `IDNBOT_PUBLIC_URL` (opsional) menetapkan alamat callback bila dashboard
    dibuka lewat domain atau proxy.
- Dengan ini semua rencana **Kolaborasi tim** di ROADMAP selesai.

## 0.65.0
- **Templat tim sekali klik** (menu **Agent** → **🧩 Templat tim**): pasang
  satu tim siap pakai, dan agent-agentnya dibuat sekaligus lalu grup chat
  dibuka dengan pemimpinnya.
  - **Tim Konten**: Riset → Tulis → Periksa, dipimpin Penyunting.
  - **Tim Riset & Analisis**: Cari → Hitung → Rangkum, dipimpin Analis.
  - **Tim Guru**: modul ajar → soal latihan → periksa, dipimpin Perencana
    Ajar.
  - Agent dengan ID yang sama dipakai ulang dan tidak ditimpa.
- **Agent sebagai berkas Markdown**: tombol **⬇️ Ekspor .md** di pengaturan
  agent, dan **📄 Impor dari berkas Markdown** saat membuat agent baru.
  - Format: kepala `---` berisi `name`, `emoji`, `role`, `model`, `memory`,
    `tools`, `skills`, dan `monthly_cap_idr`, lalu instruksi di bawahnya.
  - Mudah disunting, dibagikan, dan disimpan di Git.
  - Impor tidak pernah menimpa agent yang sudah ada.
- API baru:
  - `GET /api/v1/agents/{id}/export`
  - `POST /api/v1/agents/import`
  - `GET /api/v1/teams/templates`
  - `POST /api/v1/teams/templates/{id}`
- Chat bisa langsung membuka grup baru yang belum punya pesan lewat
  `/chat?session=…`.

## 0.64.0
- **Kotak pesan antar agent** (tool `message_agent`): agent bisa mengirim
  pesan atau tugas ke agent lain **tanpa menunggu**. Contoh: "minta
  Peneliti riset mendalam soal harga beras, kabari saya nanti" → IDNBot
  langsung menjawab, Peneliti bekerja di latar, dan balasannya otomatis
  masuk ke percakapan sebagai "✉️ Balasan untuk IDNBot".
  - Balasan dari obrolan Telegram, jadwal, misi, atau webhook juga
    dikabarkan ke Telegram pemilik.
  - Tahan restart: pesan yang masih antre dikerjakan lagi, dan pesan yang
    terputus dikabarkan tidak selesai. Balasan tidak pernah terkirim dua kali.
  - Maks 3 pesan per tugas dan 10 pesan tertunda sekaligus; ikut batas
    `IDNBOT_TEAM_PARALLEL`. Penerima hanya memakai tool aman, tanpa
    persetujuan. Tidak tersedia untuk tamu.
- **Papan tim**: pesan latar ditandai ✉️, dan bagian yang masih antre atau
  berjalan bisa dibatalkan dengan tombol **Batalkan**.
- **Chat** memuat ulang percakapan yang sedang dibuka bila ada balasan baru
  dari latar (dicek tiap 15 detik, berhenti saat tab tidak dibuka).
- Skema database v21 (tabel `agent_mail`).

## 0.63.0
- **Serah-terima percakapan** (tool `handoff`): agent bisa menyerahkan
  obrolan ke agent lain yang lebih cocok. Contoh: minta IDNBot membuat
  pengumuman → IDNBot menyerahkan ke Penulis, Penulis **langsung menjawab
  pesan yang sama**, dan pesan berikutnya di percakapan itu ditujukan ke
  Penulis.
  - Berlaku di Chat dashboard dan Telegram; jawaban penerima tampil dengan
    nama agentnya, dan Chat menandai "🤝 Percakapan diserahkan ke …".
  - Sekali per pesan, hanya di obrolan langsung pemilik (bukan grup, tamu,
    jadwal, misi, atau webhook). Bila tugas asal gagal atau dibatalkan,
    serah-terima ikut batal.
  - Telegram: kirim `/utama` untuk kembali ke agent utama.
- **Grup dengan pemimpin**: saat membuat grup di Chat, pilih **Pemimpin**.
  - Pesan tanpa sebutan hanya dijawab pemimpin. Ia menjawab sendiri bila
    sederhana, atau membagi kerja ke anggota grup dengan `delegate` lalu
    menggabungkan hasilnya. Lebih hemat daripada semua anggota menjawab.
  - `@nama` langsung ke anggota itu tanpa panggilan model tambahan;
    `@semua` (atau `@everyone`) memanggil semua anggota.
  - Pemimpin hanya bisa membagi kerja ke anggota grupnya.
  - Grup tanpa pemimpin tetap seperti sebelumnya (semua menjawab bergiliran).
- Skema database v20 (kolom `tasks.handoff_from` dan `sessions.lead`);
  migrasi otomatis saat dijalankan.
- Teks Papan tim kini ikut diterjemahkan di tampilan bahasa Inggris.

## 0.62.0
- **Kerja tim paralel**: agent kini bisa **membagi pekerjaan ke beberapa
  agent sekaligus** dengan tool baru `delegate`. Contoh: "bandingkan harga
  beras 3 provinsi, hitung rata-rata, lalu buat ringkasan" → Peneliti,
  Analis, dan Penulis bekerja **bersamaan**, lalu IDNBot menggabungkan
  hasilnya.
  - Maks 4 bagian per panggilan dan 8 bagian per tugas; agent penerima
    hanya memakai tool aman, tidak bisa membagi lagi, dan tanpa persetujuan
    (sama seperti `ask_agent`).
  - Jumlah agent yang bekerja bersamaan dibatasi `IDNBOT_TEAM_PARALLEL`
    (bawaan 3, 1–8) agar tetap ringan di STB/VPS kecil.
  - Membatalkan tugas induk ikut menghentikan semua bagian.
- **Papan tim** di menu **Agent**: setiap pekerjaan yang dibagi antar agent
  tampil sebagai kartu: siapa mengerjakan bagian apa, statusnya (Antre,
  Bekerja, Selesai, Gagal), dan hasilnya. Diperbarui otomatis tiap 4 detik
  saat ada yang bekerja, 20 detik saat tenang, dan berhenti saat tab tidak
  dibuka. Tanpa tabel baru: dibaca dari tugas yang sudah ada.
  - API: `GET /api/v1/team/board`.

## 0.61.1
- **Keamanan: situs jahat tidak bisa lagi mengisi halaman setup.** Sebelumnya,
  selama IDNBot belum selesai di-setup (atau berjalan tanpa token dashboard),
  halaman web lain yang dibuka di komputer yang sama bisa mengirim permintaan ke
  `http://127.0.0.1:47200`, baik langsung (CSRF) maupun lewat *DNS rebinding*,
  dan misalnya mendaftarkan bot Telegram miliknya sebagai pemilik.
  - Permintaan langsung kini wajib ber-host `localhost`, `127.0.0.1`, atau
    `[::1]`; host lain dijawab 421.
  - Permintaan yang mengubah sesuatu ditolak bila browser melaporkan asalnya
    dari situs lain (`Origin` / `Sec-Fetch-Site`).
  - Akses lewat Tailscale, Cloudflare Tunnel, atau Caddy tidak berubah dan tetap
    wajib token. Proxy lain harus mengirim `X-Forwarded-For`.
- Penguncian tebak-token di belakang proxy kini memakai alamat dari proxy
  (`X-Forwarded-For` paling kanan), bukan yang bisa dikarang penyerang.
- Pesan galat di halaman Agent, Memori, Skill, dan Tools ditampilkan sebagai
  teks biasa, bukan HTML.
- **`SECURITY.md`**: cara melaporkan celah keamanan secara pribadi.

## 0.60.0
- **Syra LP dipisah dari IDNBot** dan dipindah ke add-on terpisah (branch
  `addon/syra-lp`). Riset ini sebenarnya fitur opsional untuk setelah IDNBot
  stabil, tetapi sempat masuk jalur utama di v0.51–v0.57.
  - Tool `syra_lp_*`, pekerja pindai, laporan harian, pengaturan
    `IDNBOT_SYRA_LP*`, kartu fitur, dan dokumennya dihapus. Variabel
    `IDNBOT_SYRA_LP*` yang tersisa di STB kini diabaikan.
  - Database: migrasi skema **19** menghapus tabel `syra_lp_*`. Data lain
    tidak tersentuh.
- **Rilis hanya dari `main`**: push ke branch lain tidak lagi menerbitkan
  versi baru, jadi yang sampai ke STB hanyalah yang sudah di-merge.
- Aturan kerja fitur inti vs opsional ditulis di `docs/DEVELOPER.md`.

## 0.59.1
- Pemakaian: task **Evaluasi otomatis** (dan uji model) dari satu putaran kini
  **digabung menjadi satu baris**, mis. "🧪 Evaluasi otomatis — 16 pertanyaan",
  agar daftar task tidak tampak seperti ada yang mengobrol pukul 02.00.
  - Klik baris itu untuk melihat hasil per tingkat model (mis. 8/8 lulus),
    semua pertanyaan uji beserta jawabannya, dan biaya per pertanyaan.
  - Tabel memuat sampai 150 task/biaya terakhir agar task Anda tidak
    terdesak oleh evaluasi.

## 0.59.0
- Menu **Pemakaian**: rincian **untuk apa** setiap task dan biaya dipakai.
  - Setiap baris diberi label asal: Telegram, Chat dashboard, Evaluasi,
    Jadwal, Misi, Webhook, Antar-agent, Ringkasan obrolan, Belajar dari
    pengalaman, Usulan skill, Rapikan memori, dll.
  - Klik baris untuk membuka **jendela rincian**: perintah lengkap, hasil
    atau kesalahan, langkah (model, tool, persetujuan), dan biaya per
    panggilan model. Biaya pekerjaan latar (mis. ringkasan obrolan)
    dijelaskan asalnya.
  - Pengelompokan baru **Sumber** di tabel pemakaian: total biaya per asal.
  - Tombol **Lihat semua** menampilkan 50 task/biaya terakhir.
  - Tabel tidak lagi terpotong di layar sempit/HP.

## 0.58.1
- Keamanan: **token tidak lagi ikut terkirim saat pengalihan (redirect)**. Go
  hanya membuang header bawaan (Authorization, Cookie) ketika permintaan
  dialihkan ke host lain; header buatan sendiri tetap ikut.
  - Syra LP: semua pengalihan ditolak, jadi `X-Syra-Lp-Mcp-Token` tidak
    pernah keluar dari Syra (temuan tinjauan otomatis di PR #6).
  - Pencarian web Brave: `X-Subscription-Token` dibuang bila pengalihan
    menuju host lain (DuckDuckGo/SearXNG tetap boleh dialihkan).
  - Tes baru membuktikan kedua kebocoran tertutup.

## 0.58.0
- **Perintah /cuaca** (issue #4): di Telegram/WhatsApp, `/cuaca` menjawab cuaca
  hari ini untuk kota bawaan, `/cuaca Bandung` untuk kota lain — langsung,
  tanpa model AI dan tanpa biaya. Isinya: kondisi & suhu sekarang (terasa),
  kisaran suhu hari ini, peluang hujan, kelembapan, dan angin. Data dari
  Open-Meteo (gratis, tanpa API key), disimpan 10 menit.
- Tool **weather_today** (risiko rendah, boleh dipakai tamu) agar pertanyaan
  biasa tentang cuaca juga terjawab.
- Pengaturan **Kota cuaca bawaan** di Tools → Lanjutan
  (`IDNBOT_WEATHER_CITY`, bawaan Jakarta).

## 0.57.0 (Syra LP — dipindah ke add-on di 0.60.0)
- **Syra LP — penanda risiko ⚠ pada kandidat** (informasi, tidak menolak):
  transaksi mikro (< $10 per transaksi; curiga bot/wash), pool/token baru
  (< 24 jam), pantulan setelah dump (h6 ≤ -15% dan h1 ≥ +5%), baru pump
  (h6 ≥ +30%), dan APR tidak wajar (> 5000%). Laporan menampilkan jumlah
  kandidat bersih vs berflag. Ambangnya asumsi dan diuji lewat pelacak.
- **Pelacak kandidat (mode bayangan)**: tiap kandidat baru dicatat dengan harga
  masuknya (dalam SOL), lalu diikuti +1/+6/+24 jam. Laporan harian menampilkan
  hasil hipotetis (naik/keluar range atas, turun dalam range, turun melewati
  range) untuk kandidat bersih vs berflag. Yang diukur perubahan harga, BUKAN
  untung-rugi LP (fee dan impermanent loss tidak dihitung).
- **Harga dan umur pool dari DexScreener per alamat pool**: endpoint token
  hanya memberi satu pasangan terbaik per token sehingga tidak mencakup pool
  Meteora; endpoint per-alamat dipakai (diverifikasi 4 dari 4 pool).
- **Peringatan sampel kecil kini berdasarkan rentang waktu**: minimal 24 pindai
  DAN 24 jam (sebelumnya hanya 24 pindai, yang pada pindai 30 menit hanya ±12
  jam). Kalimat "N dalam 24 jam terakhir" menggantikan "N dari 24 jam".
- **Perubahan skema database ke versi 18** (tabel pelacak kandidat). IDNBot
  yang lebih lama menolak database ini; kembali ke versi lama lewat cadangan.

## 0.56.0 (Syra LP — dipindah ke add-on di 0.60.0)
- **Syra LP — pindai tanpa LLM**: pekerja di dalam IDNBot memindai kolam panas
  tiap 30 menit (`IDNBOT_SYRA_LP_SCAN_EVERY`, mis. `15m`; `0`/`off` mematikan;
  minimum 10 menit) langsung di kode. Run senyap tidak memakai token sama
  sekali. Pesan Telegram hanya dikirim bila ada kandidat baru (kandidat sama
  tidak diulang sebelum 6 jam, jeda minimum 1 jam antar kandidat berbeda) atau
  setelah 3 galat berturut-turut. Jadwal tiap jam berbasis LLM tidak diperlukan
  lagi dan sebaiknya dihapus agar tidak menggandakan biaya.
- **Pencarian lebih luas (profil percobaan berlabel)**: selain profil dasar
  (dua pindai 10 teratas, tidak berubah), pindai juga memeriksa 20 teratas dan
  daftar tanpa `sort`. Kolam yang hanya muncul di sana diberi label "(luas)"
  dan dihitung terpisah; aturan filternya sama. Kegagalan pindai luas hanya
  dicatat, tidak menggagalkan pindai.
- **Riwayat pindai**: tabel baru `syra_lp_scans` (retensi 30 hari). Laporan
  harian kini menggabungkan riwayat ini dengan pindai lewat tool.
- **Perubahan skema database ke versi 17.** IDNBot yang lebih lama menolak
  menyala dengan database ini; untuk kembali ke versi lama, pulihkan cadangan
  (dibuat otomatis sebelum pembaruan).

## 0.55.0 (Syra LP — dipindah ke add-on di 0.60.0)
- **Syra LP — ringkasan harian lebih jujur**: tiap alasan penolakan kini
  disertai rata-rata per pindai (supaya periode dengan jumlah pindai berbeda
  bisa dibandingkan), dan muncul peringatan bila pindai berhasil < 24 bahwa
  datanya terlalu sedikit untuk menyimpulkan tren. Dipicu temuan bahwa model
  membandingkan jumlah mentah antar periode dan menyimpulkan "aktivitas melemah".

## 0.54.0 (Syra LP — dipindah ke add-on di 0.60.0)
- **Syra LP — sumber data tambahan (DexScreener, publik, tanpa kunci)**: pemindai
  kini memeriksa kapitalisasi pasar (> $50 ribu), tren 6 jam, dan gerbang SOL
  turun > 10% dalam 24 jam, yang sebelumnya "tidak diperiksa". Aturan turun
  1 jam kini sesuai resep (h1 < -5% **dan** h6 negatif; h6 positif dianggap
  pantulan). Kapitalisasi yang lebih kecil dari TVL kolam dianggap data tidak
  andal (aset bungkus seperti ZEC) — dicatat, tidak menolak.
- Aman bila DexScreener gagal: pindai tetap jalan, dan laporan menyebut bahwa
  kapitalisasi, h6, dan gerbang SOL tidak diperiksa. Tetap mode bayangan.

## 0.53.0 (Syra LP — dipindah ke add-on di 0.60.0)
- **Syra LP — laporan harian**: tool `syra_lp_daily` meringkas pindai 24 jam
  terakhir dari riwayat tool call (tanpa tabel baru): jumlah pindai tercatat,
  kandidat yang pernah lolos, alasan penolakan terbanyak, dan galat. Dihitung
  di kode; bila tidak ada pindai tercatat, laporan memperingatkan bahwa jadwal
  mungkin tidak berjalan.

## 0.52.0 (Syra LP — dipindah ke add-on di 0.60.0)
- **Syra LP — pemindai mode bayangan**: tool `syra_lp_scan` memindai kolam panas
  (jendela 1 jam, dua pindaian: volume dan tvl_fee) lalu menerapkan filter di
  kode — TVL, gerbang fee24j/TVL ≥ 1% (gerbang Syra), APR efektif 1 jam,
  transaksi/5 menit, volume/menit, hard skip (tiruan saham, binStep ≤ 2, turun
  1 jam, lonjakan), dan jumlah bin untuk rentang ≈ -18,8%. Hanya menilai dan
  melaporkan; tidak membuka posisi.
- **Tugas terjadwal senyap**: bila hasil tugas yang selesai persis `[SENYAP]`,
  laporan ke Telegram tidak dikirim (kegagalan tetap selalu dilaporkan).
  Berguna untuk tugas rutin yang hanya perlu melapor saat ada perubahan.

## 0.51.0 (Syra LP — dipindah ke add-on di 0.60.0)
- **Syra LP (baca-saja)**: tool `syra_lp_read` untuk memantau wallet LP Syra di
  Solana — saldo & alamat, posisi, pindai kolam panas, ringkasan PnL. Aktif
  hanya bila `IDNBOT_SYRA_LP=1`; token dibaca dari
  `~/.config/syra-lp/session.json` (izin 600) atau `IDNBOT_SYRA_LP_TOKEN`
  (`IDNBOT_SYRA_LP_TOKEN_FILE` untuk lokasi lain).
- Aman: daftar tool dikunci di kode dan hanya berisi tool baca; tidak ada
  buka/tutup posisi, swap, penarikan, atau payout. Parameter divalidasi,
  token tidak pernah diterima dari model dan disamarkan dari keluaran.

## 0.50.2
- Bagian bawah menu samping dirapikan: **Tentang** kini menu biasa tepat di
  bawah Pengaturan; status "IDNBot berjalan" di tengah; **Keluar** menjadi
  tombol di samping **Hentikan**; "dikembangkan oleh" paling bawah dengan
  huruf lebih kecil. Saat menu diringkas, bagian bawah disembunyikan dan
  Tentang tetap terlihat sebagai ikon.

## 0.50.1
- Menu samping kini **diringkas menjadi jalur ikon** (lebar 68 px) alih-alih
  disembunyikan total: logo dan ikon menu tetap terlihat, nama menu muncul
  sebagai tooltip, tombol « / » di tepi menu untuk meringkas atau
  melebarkan. Pilihan tetap diingat per browser; tampilan HP tidak berubah.

## 0.50.0
- **Beranda baru — halaman sambutan**: sapaan sesuai waktu, status IDNBot &
  Telegram, tombol cepat (Chat, Misi, Jadwal, Pemakaian), fitur unggulan
  (dari materi Tentang IDNBot), yang baru di setiap rilis, dan angka "IDNBot
  milikmu" (memori, skill & yang dipelajari sendiri, agent, jadwal aktif).
- Pita **🔔 Perlu perhatianmu** di Beranda — hanya muncul bila ada:
  persetujuan menunggu (Setujui / Setujui selalu / Tolak langsung di situ),
  versi baru, atau peringatan sistem.
- Menu baru **📊 Pemakaian** (di bawah Chat): grafik biaya/token per hari,
  rincian per model/agent/penyedia, tugas & biaya terbaru.
- **Jadwal** pindah ke menu **Misi** (tab Misi · Jadwal); **Data & cadangan**
  pindah ke menu **Sistem** (tab baru). Tautan lama (`/#usage-card`,
  `/#data-card`, `/#schedules`) diarahkan otomatis.
- **Menu samping bisa disembunyikan** untuk halaman lebih lebar (tombol «,
  tampilkan lagi dengan ☰); pilihan diingat per browser.
- Beranda hemat: antrean persetujuan diperbarui tiap 20 detik, data lain
  tiap 2 menit, dan berhenti saat tab tidak dilihat.
- Daftar "Baru di IDNBot" kini satu sumber untuk Beranda & Tentang IDNBot;
  materi fitur, panduan ID/EN diperbarui sesuai menu baru.

## 0.49.4
- Mode **Otomatis** di *Belajar dari pengalaman* kini juga berlaku untuk
  **draf skill terjadwal dari pola permintaan**: langsung dipakai, dengan
  kabar di Telegram dan `/skill_off_…` untuk membatalkan. Semua skill
  buatan IDNBot tetap tercatat di Skill → Pelajaran & usulan skill.

## 0.49.3
- Perbaikan vault: bila judul catatan menyertakan folder tulis (mis.
  "IDNBot/Ide & Bug"), awalan folder dibuang — sebelumnya tanda "/" diganti
  spasi sehingga tersimpan sebagai "IDNBot/IDNBot Ide & Bug.md". Skill
  Agent Pengembang kini menyebut judul catatannya saja ("Ide & Bug").

## 0.49.2
- **Uji token GitHub** kini juga memeriksa akses ke repositori IDNBot
  sendiri. Sebelumnya hanya memeriksa pemilik token, sehingga token
  fine-grained yang hanya membuka repositori publik tampak "valid" padahal
  repositori privat IDNBot tetap 404. Bila tidak terlihat, ditunjukkan cara
  memperbaikinya (Repository access → pilih repo, Contents: Read).
- Tool GitHub kini **tahu repositori IDNBot sendiri**: disebut di deskripsi
  parameter dan dipakai bila model tidak menyebut repositori — model tidak
  lagi menebak nama repo (tebakan salah juga berujung 404).

## 0.49.1
- Bila tool gagal **setelah disetujui** (mis. GitHub 404 karena repositori
  privat), tugas tidak lagi berhenti dengan pesan teknis "Task failed …":
  galatnya diserahkan ke model, yang menjelaskannya dengan bahasa biasa atau
  mencoba cara lain — sama seperti kegagalan tool tanpa persetujuan.
- Pesan 404 GitHub kini menyebut langkah perbaikannya: isi token di
  Tools → GitHub, atau beri token akses ke repositori itu (Contents: Read).

## 0.49.0
- **Belajar dari pengalaman**: setelah tugas yang tidak sepele (memakai tool
  berkali-kali, sempat gagal lalu berhasil, naik ke model lebih kuat, atau
  berisi koreksi dari pemilik), IDNBot menulis pelajarannya sebagai **skill
  baru** atau **perbaikan skill** yang dipakai tugas itu.
  - Mode di Tools → Lanjutan: **Tanya dulu** (bawaan — usulan ke Telegram,
    `/skill_ok_…`), **Otomatis** (langsung dipakai, `/skill_off_…` untuk
    membatalkan), atau **Mati**. Env: `IDNBOT_SKILL_LEARN=off|ask|auto`.
  - Perbaikan menyimpan versi lama; membatalkan mengembalikannya. Skill
    bawaan diperbaiki lewat berkas penimpa yang bisa dihapus lagi.
  - Pagar: skill tidak menambah izin tool; pelajaran yang memuat password,
    token, kunci, atau alamat IP ditolak; hanya bagian baru yang diperiksa
    dari instruksi berbahaya; tugas tamu, terjadwal, webhook, misi, dan
    evaluasi tidak dipelajari; maks 4 pelajaran per hari; tugas sederhana
    tidak memanggil model.
  - Menu Skill: bagian baru **🧠 Pelajaran & usulan skill** (Pakai, Tolak,
    Kembalikan versi lama).
- Skema database 16 (kolom jenis/isi lama/tugas asal pada usulan skill) —
  migrasi otomatis.

## 0.48.10
- **RAM lebih hemat**: memori kerja sementara (sisa pemrosesan foto, PDF,
  dan pesan suara) kini dikembalikan ke sistem beberapa detik setelah
  dipakai, dan diperiksa ringan tiap 30 detik saat menganggur. Ada juga
  batas memori lunak 64 MB (bisa diganti dengan `GOMEMLIMIT`). Memori,
  riwayat, berkas, dan semua hasil kerja tetap utuh karena tersimpan di
  database dan disk. Uji: setelah memproses PDF 6 halaman, RAM turun dari
  ±28,7 MB menjadi ±13 MB dalam 5 detik (sebelumnya tetap tertahan).

## 0.48.9
- Perbaikan uji **server MCP** di menu Tools:
  - Tombol **Uji** kini menjalankan program (mis. `npx …`) dengan folder
    cache yang sama seperti saat IDNBot berjalan — di STB (layanan
    pengguna `idnbot`) unduhan `npx` sebelumnya bisa macet.
  - Batas waktu uji 170 detik (unduhan pertama di STB bisa lama), dengan
    penghitung detik selama menunggu.
  - Tulisan "null" yang muncul di bawah pesan dihapus; kotak centang
    "Dipercaya" kini sejajar dengan labelnya.

## 0.48.8
- **Pesan suara lebih pintar** di Telegram:
  - Voice note pendek (≤ 1 menit) yang direkam langsung ke bot = perintah,
    dijawab seperti biasa.
  - Pesan suara yang **diteruskan** dari chat lain, **berkas audio**, atau
    rekaman **> 1 menit** = isi rekaman: bot hanya mengirim transkripnya
    lalu bertanya mau diapakan ("ringkas", "buat poin-poin", …). Transkrip
    tersimpan di percakapan, jadi perintah berikutnya langsung memakainya.
  - **Caption** pada pesan suara selalu dianggap perintah atas transkripnya.

## 0.48.7
- **PDF yang dibuat dari foto** (mis. lewat "Microsoft Print to PDF",
  aplikasi galeri, atau konverter gambar → PDF) kini juga terbaca: selain
  foto JPEG, gambar halaman berformat FlateDecode (termasuk prediktor PNG
  dan ASCII85) diubah menjadi JPEG sebelum dikirim ke model. Masker
  transparansi dan gambar kecil (ikon, logo) dilewati; halaman besar
  diperkecil ke sisi terpanjang 2.400 px agar hemat token.

## 0.48.6
- Perbaikan: **PDF hasil pindaian** kini dikirim ke model sebagai foto per
  halaman (maks 8), bukan berkas PDF. Banyak penyedia kompatibel OpenAI
  (mis. Vikey, OpenRouter) menolak lampiran PDF sehingga model "tidak
  melihat" isinya; foto didukung hampir semua model vision. Foto diambil
  langsung dari dalam PDF tanpa pustaka tambahan; bila tidak bisa (format
  pindaian lain), PDF tetap dikirim seperti sebelumnya.

## 0.48.5
- Perbaikan: bila satu tugas butuh **dua persetujuan berturut-turut** (mis.
  `web_search` lalu `web_fetch` untuk membuka halaman hasil pencarian),
  persetujuan kedua kini ditanyakan lagi di Telegram/WhatsApp. Sebelumnya
  hanya muncul di dashboard dan Telegram menerima pesan mentah
  "Task waiting_approval".

## 0.48.4
- Perbaikan: setelah pembaruan, halaman Tools/Sistem bisa menampilkan
  "IDN.pageTabs is not a function" karena browser atau proxy (mis.
  Cloudflare) masih memakai `app.js` lama. Kini alamat CSS/JS diberi nomor
  versi (`app.js?v=…`), jadi setiap pembaruan otomatis memakai berkas baru.

## 0.48.3
- Menu **Tools** dan **Sistem** memakai tab agar tidak perlu menggulir jauh:
  Tools (Tools · Vault · GitHub · MCP · Webhook · WhatsApp · Lanjutan) dan
  Sistem (Ringkasan · Pemeriksaan · Berkas & peringatan · Akses dari luar).
  Tab terakhir diingat; tautan seperti `/tools#webhook-card` langsung membuka
  tab yang tepat. Di desktop, halaman Tools ±4.350 px → ±1.430 px dan Sistem
  ±2.050 px → satu layar.
- Di HP, daftar tool lebih padat: pilihan persetujuan di samping nama,
  keterangan dua baris.

## 0.48.2
- Halaman Tentang IDNBot dibuat ringkas: prinsip jadi label kecil di atas,
  Pembaruan & informasi versi digabung, "Baru-baru ini" menampilkan 6 terbaru
  (3 di HP) dengan tombol **Lihat semua**, dan fitur dikelompokkan dalam tab
  kategori. Di HP, kartu fitur tampil dua kolom. Di desktop, halaman ±75% lebih pendek.

## 0.48.1
- Menu Tools: teks tebal di keterangan (WhatsApp, Pencarian web, Pengguna
  lain, MCP) tidak lagi terpecah per baris.

## 0.48.0
- **WhatsApp resmi (Cloud API Meta)**: mengobrol dengan IDNBot lewat
  WhatsApp — cukup HTTP (webhook `/wa/webhook` + Graph API), tanpa pustaka
  WhatsApp berat. Atur di Tools → 💬 WhatsApp (resmi): Phone number ID,
  access token, app secret, nomor yang diizinkan (pertama = pemilik, lainnya
  mode tamu); verify token dibuat otomatis. Butuh alamat HTTPS publik.
- Aman: setiap pesan masuk wajib bertanda tangan HMAC (app secret), pesan
  ulang dari Meta tidak diproses dua kali, rahasia disimpan terenkripsi.
  Saat ini pesan teks; foto/suara/berkas tetap lewat Telegram.

## 0.47.0
- **Pengguna lain (mode tamu)**: ID Telegram tambahan di allowlist (selain
  ID pertama = pemilik) kini dibantu tanpa akses ke data pemilik — memori
  sendiri (`ingat:` dan memori agent), tanpa memori/profil orang/vault/
  obrolan/jadwal/misi pemilik, hanya tool aman (jam, memori sendiri, berkas
  kirimannya), tidak bisa menyetujui permintaan izin, dan **batas biaya
  bulanan per orang** (bawaan Rp10.000; Tools → Pengaturan lanjutan atau
  `IDNBOT_GUEST_CAP`).
- **Keamanan**: sebelumnya pengguna tambahan berbagi memori & catatan pemilik
  — kini ditutup.
- Laporan mingguan menampilkan pemakaian pengguna lain; menu Memori menandai
  memori tamu (👥).
- Skema database 15 (`tasks.user_id`), migrasi otomatis.

## 0.46.0
- **PDF hasil pindaian**: PDF tanpa teks dikenali saat disimpan dan dikirim
  langsung ke model yang bisa membaca PDF — Claude (blok dokumen), OpenAI/
  OpenRouter (bagian `file`) — tanpa OCR berat di perangkat. Model yang tidak
  mendukung PDF dicoba ulang tanpa lampiran dengan saran yang jelas; Ollama
  diberi catatan untuk meminta foto halamannya.
- Preset penyedia **Kenari** dan tautan Vikey terbaru di setup & menu Model.

## 0.45.0
- **Pesan suara Telegram → teks**: kirim pesan suara (atau berkas audio),
  IDNBot membalas transkripnya dulu (🎤 "…") lalu mengerjakannya seperti
  pesan biasa. Memakai Whisper di **Groq** (ada kuota gratis) atau **OpenAI**
  dari penyedia yang sudah kamu daftarkan — dipilih otomatis, tanpa model
  lokal. Maks 10 menit; `IDNBOT_TRANSCRIBE=0` mematikan.
- **Panduan kalender & email lewat MCP** (PANDUAN/GUIDE + halaman Tentang),
  termasuk pengaturan aman: tool baca "Setujui selalu", kirim/buat tetap
  "Tanya dulu".

## 0.44.0
- **Agent pengembang**: skill bawaan `catat-ide-bug` + templat agent
  **🛠️ Pengembang**. Ucapkan "catat ide: …" atau "ada bug: …" — IDNBot
  merumuskannya (apa, kenapa, langkah, harapan), mencatatnya ke vault
  `IDNBot/Ide & Bug.md` (atau ke memori bila vault belum diatur), dan
  menjadikannya issue GitHub **hanya bila diminta**. Tidak pernah mengubah
  kode atau pengaturan sendiri; menulis ke vault dan membuat issue tetap
  meminta persetujuan.
- Dengan ini semua fitur P1 roadmap selesai.

## 0.43.0
- **Server MCP lewat stdio**: selain alamat HTTP, kolom alamat di Tools →
  Server MCP kini menerima **perintah program**, mis.
  `npx -y @modelcontextprotocol/server-filesystem /home/saya/Dokumen` atau
  `uvx mcp-server-…` — sebagian besar server MCP populer memakai cara ini.
  IDNBot menjalankan programnya saat dibutuhkan, menghentikannya bersama
  IDNBot, dan menyalakannya ulang otomatis bila mati. Di STB (layanan
  systemd), cache npx/uvx disimpan di folder data IDNBot.

## 0.42.0
- **Foto & gambar**: kirim foto lewat Telegram (atau gambar JPG/PNG/WebP/GIF
  lewat 📎 di Chat) — struk, dokumen, papan tulis, tangkapan layar — lalu
  tanyakan isinya. Gambar dikirim ke model yang bisa melihat gambar (Claude,
  GPT-4o/4.1, Gemini, Qwen-VL, Llama 3.2 Vision, Ollama gemma3/qwen2.5vl, …)
  dalam format yang sesuai tiap penyedia.
- Hemat: gambar hanya dikirim untuk pesan yang sedang dijawab (maks 4 gambar,
  5 MB per gambar), tidak diulang dari riwayat. Bila model tidak mendukung
  gambar, IDNBot mencoba lagi tanpa gambar dan memberi tahu cara memilih
  model yang mendukung.

## 0.41.0
- **Pencarian web** (tool `web_search`, aktif bawaan): agent bisa mencari
  informasi terbaru — 5 hasil teratas (judul, alamat, cuplikan), lalu membaca
  halamannya dengan `web_fetch` bila perlu. **DuckDuckGo tanpa API key**;
  opsional Brave Search / Tavily (API key, disimpan terenkripsi) atau SearXNG
  milik sendiri. Atur di Tools → Pengaturan lanjutan → Pencarian web.
- Kata kunci keluar ke mesin pencari, jadi pencarian meminta persetujuan —
  pilih "Setujui selalu" bila kamu percaya. `IDNBOT_WEB_SEARCH=0` mematikan.

## 0.40.0
- **Laporan mingguan ke Telegram** setiap Senin pagi (07.13, zona jadwal):
  biaya minggu ini dibanding minggu lalu + 3 model termahal, tugas selesai/
  gagal, misi, jadwal yang berjalan, panggilan webhook, memori & profil orang
  baru, serta persetujuan yang masih menunggu. Disusun langsung dari data —
  tanpa memanggil model (Rp0). Atur di halaman Sistem (aktif/mati,
  Pratinjau, Kirim sekarang) atau `IDNBOT_WEEKLY_REPORT=0`.

## 0.39.2
- Tombol bahasa memakai ikon 🌐 (bendera emoji tampil sebagai huruf "GB" di
  Windows).

## 0.39.1
- Akses lewat domain sendiri (Cloudflare Tunnel, Caddy/nginx): halaman setup
  awal kini menolak semua permintaan lewat proxy apa pun (termasuk header
  Cloudflare & Tailscale), sama dengan pemeriksaan dashboard.
- Kartu *Akses dari luar* menampilkan alamat domain yang dipakai (bukan hanya
  `.ts.net`). Panduan Cloudflare Tunnel + saran Cloudflare Access.

## 0.39.0
- **Akses dari luar lewat Tailscale** (P0 terakhir sebelum v1.0): kartu baru
  *🌐 Akses dari luar* di halaman Sistem — status Tailscale, alamat
  `https://….ts.net`, dan perintah sekali jalan `sudo tailscale serve --bg
  <port>`. IDNBot tetap hanya mendengarkan di 127.0.0.1; tidak ada port yang
  dibuka ke internet.
- **Login lebih kuat**: 10 token/kode salah dalam 10 menit → alamat itu
  dikunci 15 menit dan kamu dikabari di Telegram; setiap login dari luar
  dikabarkan (akun Tailscale, perangkat, waktu) dan diaudit; akses dari luar
  ditolak bila login dashboard belum aktif; header keamanan (anti-iframe,
  HSTS). Tombol **Keluarkan semua perangkat** mengganti token dashboard
  sehingga semua sesi lain langsung batal.
- **Halaman Tentang diperbarui menyeluruh**: fitur dikelompokkan (Bekerja
  dengan AI · Ingatan · Tools & integrasi · Kendali, biaya & keamanan · Sistem
  & perawatan); setiap fitur punya bagian **⚙️ Di balik layar** (cara kerja,
  batasan, pengaman); fitur baru *Akses dari luar*, *Keamanan & rahasia*,
  *Ingatan percakapan*, *Jalan 24 jam di STB/VPS*; bagian **✨ Baru-baru ini**.

## 0.38.0
- **Webhook pemicu agent** (Tools → Webhook): buat URL rahasia, pilih agent,
  tulis instruksinya. Setiap kali layanan lain (formulir, skrip, Home
  Assistant, Zapier, GitHub, …) mengirim data ke URL itu, agent mengerjakan
  instruksimu atas data tersebut dan hasilnya dikirim ke Telegram.
  `?wait=1` mengembalikan jawaban langsung.
- Aman: isi kiriman selalu diperlakukan sebagai DATA (bukan perintah) dan
  rahasia di dalamnya disamarkan sebelum ke model; token URL hanya
  ditampilkan sekali dan disimpan sebagai hash; token salah dan ID salah
  sama-sama 404; maks 30 panggilan/jam per webhook, isi maks 64 KB; tombol
  **Ganti URL** mematikan URL lama seketika; setiap panggilan diaudit.
- Skema database 14 (tabel `webhooks`), migrasi otomatis.

## 0.37.0
- **Rahasia terenkripsi**: token bot, API key, token dashboard, token GitHub,
  dan token server MCP di `idnbot.config.json` kini disimpan terenkripsi
  (AES-256-GCM). Kuncinya dibuat otomatis di `idnbot.key` (izin 0600) di
  folder yang sama — berkas pengaturan yang tak sengaja terbagi, tersinkron ke
  cloud, atau ter-screenshot tidak lagi membocorkan rahasia. Migrasi otomatis
  saat start (format pengaturan v2). Cadangan "dengan pengaturan" menyertakan
  kuncinya, jadi pindah komputer tetap sekali klik.
- **Rahasia disamarkan sebelum ke model AI**: selain email & nomor HP, kini
  juga API key berformat dikenal (OpenAI/Claude/OpenRouter `sk-…`, GitHub,
  Google, AWS, Slack, Groq), token bot Telegram, JWT, kunci privat, kata
  sandi/PIN yang ditulis ("password: …", "kata sandi wifi adalah …"), dan semua
  token/kunci milik IDNBot sendiri — model hanya melihat `[RAHASIA]`.
- Catatan turun versi: IDNBot < 0.37 tidak bisa membaca pengaturan v2 dan
  akan menolak menyala dengan pesan jelas; pulihkan cadangan lama bila perlu.

## 0.36.0
- **Mulai gratis saat setup**: langkah *Model AI* otomatis memeriksa apakah
  **Ollama** berjalan di komputer ini. Bila ada, cukup klik **Pakai Ollama
  (gratis)** — endpoint dan model terisi sendiri (tanpa API key, data tidak
  keluar dari komputer). Bila belum ada, IDNBot menyarankan model yang muat di
  RAM komputer ini (`qwen3:1.7b` / `4b` / `8b`) beserta perintah
  pemasangannya.
- Penyedia yang punya pilihan gratis diberi label 🆓 (Ollama, OpenRouter
  `:free`, kuota harian Gemini & Groq). Daftar model menandai model gratis dan
  punya pilihan **Tampilkan hanya model gratis**.
- Endpoint `GET /api/v1/setup/detect`; daftar model kini menyertakan `free`.

## 0.35.0
- **Profil orang**: jenis memori baru *Orang* (`Nama: keterangan`). Setiap kali
  nama itu disebut — "jadwalkan rapat dengan Rina" — profilnya otomatis ikut
  dipakai, jadi IDNBot tahu siapa yang dimaksud. Agent juga bisa menyimpan dan
  melengkapi profil lewat tool `memory_save` (kind `person`).
- **Rapikan memori tiap malam** (02.30, zona jadwal): IDNBot membaca pesanmu
  hari itu untuk memperbarui profil orang, lalu menggabungkan memori yang
  dobel (mis. dua preferensi yang sama). Hemat: dua panggilan model murah per
  malam, dilewati bila tidak ada bahan. Ringkasan dikirim ke Telegram bila ada
  perubahan; setiap penggabungan tercatat di audit. Tombol **Rapikan sekarang**
  di menu Memori. Matikan dengan `IDNBOT_MEMORY_TIDY=0`.
- Menu Memori: kartu & filter *Orang*.

## 0.34.0
- **Setujui selalu**: saat IDNBot meminta izin memakai tool (mis. membaca web,
  mengunduh PDF), kini ada tombol **Setujui selalu** di Beranda, atau balas
  **selalu** di Telegram — tool itu berikutnya berjalan tanpa bertanya.
- **Aturan per tool** di menu Tools: *Otomatis/Tanya dulu (bawaan)*,
  *Setujui selalu* (tool berisiko menengah), *Tanya dulu* (tool aman yang ingin
  diawasi), atau *Matikan* (tidak ditawarkan ke agent sama sekali). Tool
  berisiko tinggi selalu bertanya. Setiap perubahan dan setiap persetujuan
  otomatis tercatat di audit.
- Agent yang ditanya (`ask_agent`) tidak memakai tool yang diatur "Tanya dulu"
  atau dimatikan.
- Skema database 13 (tabel `tool_rules`), migrasi otomatis.

## 0.33.0
- **Misi** (menu baru 🎯): beri satu tujuan besar — mis. "riset 5 ide usaha,
  bandingkan, lalu rekomendasikan satu". IDNBot menyusun 1–7 langkah,
  mengerjakannya satu per satu di latar (hasil tiap langkah dipakai langkah
  berikutnya), lalu menyusun **laporan akhir** yang dikirim ke Telegram.
  Rencana, hasil tiap langkah, dan biaya terlihat langsung di halaman Misi.
- Aman & hemat: batas biaya per misi (bawaan Rp5.000, maks Rp100.000), maks 2
  misi bersamaan; langkah yang butuh izin menunggu persetujuan seperti biasa.
  Misi bisa dibatalkan; misi yang terputus (IDNBot dimatikan) atau berhenti
  karena batas biaya bisa **dilanjutkan** dari langkah terakhir.
- Bisa dimulai dari chat/Telegram: "kerjakan di latar: …" (tool
  `mission_start`). Misi tidak bisa memulai misi lain.
- Skema database 12 (tabel `missions`), migrasi otomatis.

## 0.32.0
- **Agent saling membantu** (tool `ask_agent` / *Tanya agent lain*): agent
  bisa meminta bantuan agent lain yang lebih ahli di tengah tugas — mis.
  Penulis bertanya ke Peneliti, lalu memakai jawabannya. Daftar agent beserta
  perannya otomatis diketahui model.
- Aman & hemat: maks 3 pertanyaan per tugas; agent yang ditanya hanya memakai
  tool berisiko rendah, tidak bisa bertanya balik, dan tidak memicu
  persetujuan. Biayanya tercatat atas nama agent yang ditanya (tampil di
  halaman detail agent); plafon bulanan tetap berlaku.

## 0.31.0
- **Buat agent dengan satu kalimat**: di editor Agent baru ada kotak
  *✨ Jelaskan agent yang kamu mau* — mis. "agent yang membantu merencanakan
  perjalanan hemat dan membuat daftar bawaan". IDNBot menyusun nama, ikon,
  peran, instruksi, dan mode memori; kamu meninjau dan mengubah dulu sebelum
  menyimpan (tidak ada yang tersimpan otomatis). Endpoint
  `POST /api/v1/agents/draft`.
- **Pasang dashboard di HP** (PWA): ikon di layar utama, jendela sendiri tanpa
  bilah alamat, pintasan ke Chat dan Sistem, dan halaman jelas bila IDNBot
  tidak terjangkau. Tombol *📲 Pasang aplikasi* muncul di kiri bawah bila
  browser mendukung. Pemasangan penuh butuh HTTPS atau localhost; lewat
  alamat jaringan rumah, iPhone tetap layar penuh dan Android membuat pintasan.
- Penjelasan fitur Jadwal di halaman Tentang diperbarui ke bahasa biasa.

## 0.30.0
- **Jadwal dengan bahasa biasa**: tulis "setiap Senin jam 7", "tiap hari kerja
  pukul 06.30", "setiap 15 menit", "tanggal 1 setiap bulan jam 9" (atau bahasa
  Inggris) — tanpa cron, tanpa biaya model, dengan pratinjau langsung
  ("Setiap Senin pukul 07.00 · berikutnya Sen, 30 Nov, 07.00") dan contoh
  sekali klik. Cron tetap diterima.
- Daftar jadwal mudah dibaca, dengan sakelar aktif/nonaktif dan tombol hapus.
- Agent bisa membuat, melihat, dan menghapus jadwal sendiri: cukup bilang
  "ingatkan saya tiap Senin jam 7 untuk rapat" di chat/Telegram
  (tool `schedule_create`, `schedule_list`, `schedule_delete` — hapus meminta
  persetujuan). Maksimal 50 jadwal.
- **Zona waktu jadwal**: bila jam sistem UTC (umum di STB/VPS) jadwal memakai
  WIB (Asia/Jakarta); bisa diatur dengan `IDNBOT_TZ`.

## 0.29.0
- **Cari di semua percakapan**: kotak *Cari di semua percakapan…* di halaman
  Chat (dashboard & Telegram, kata yang cocok disorot, klik untuk membuka
  percakapannya). Agent juga mendapat tool **chat_search** untuk mengingat hal
  yang pernah dibahas ("apa yang kita bahas minggu lalu soal X?").
- **Ringkasan otomatis percakapan panjang**: pesan lama tidak lagi hilang dari
  ingatan — setelah tugas selesai, pesan yang keluar dari 10 pesan terakhir
  diringkas di latar oleh model murah, dan ringkasannya ikut dikirim ke model.
  Pesan riwayat yang sangat panjang dipotong. Lebih ingat, lebih hemat token.
- Skema database v11 (indeks pencarian obrolan, ringkasan per percakapan).

## 0.28.0
- **Pemasang Linux/STB satu perintah**: `sudo ./idnbot install` memasang IDNBot
  sebagai layanan systemd — pengguna sistem khusus, program di folder yang bisa
  diperbarui sendiri (`/opt/idnbot/bin`), data di `/opt/idnbot/data`, menyala
  saat boot, restart otomatis, dan dikunci `ProtectSystem=strict` kecuali
  folder IDNBot. Pemasangan lama (mis. `/data/idnbot`) dipakai ulang beserta
  datanya, dan folder program yang terkunci dibuka agar pembaruan otomatis
  berjalan. Juga `idnbot uninstall`, `idnbot service` (status), `idnbot version`.
- Rilis kini menyertakan **Linux 32-bit (`linux-arm`, armv7)** untuk STB lama.
- ROADMAP: daftar fitur tambahan menuju v1.0.

## 0.27.1
- Pembaruan otomatis: bila folder program tidak bisa ditulisi, pesannya kini
  menjelaskan penyebab dan perbaikannya — layanan systemd yang mengunci folder
  (tambahkan `ReadWritePaths=`), partisi hanya-baca (`remount,rw`), container
  (tarik image baru), atau izin folder (`chown`).

## 0.27.0
- **Detail agent** (`/agents/<id>`, tautan *Detail & aktivitas* di setiap kartu):
  - Status kerja langsung: *Sedang bekerja*, *Menunggu persetujuan*, *Siap*,
    *Nonaktif* — juga tampil di kartu daftar Agent.
  - Tab **Ringkasan** (biaya bulan ini vs plafon, tugas, terakhir aktif, grafik
    biaya 30 hari, model yang dipakai, tugas terbaru), **Tugas** (30 terakhir
    dengan model, token, biaya; klik untuk membuka percakapannya), **Biaya**
    (per hari & per model), **Memori** (memori pribadi agent, bisa dihapus),
    **Percakapan**, dan **Konfigurasi** (model, skill, tool, memori, plafon,
    instruksi).
- Chat bisa dibuka langsung ke percakapan tertentu (`/chat?session=…`).

## 0.26.0
- **Menu Sistem — pemantauan 24/7** komputer tempat IDNBot berjalan:
  - CPU, RAM (+ swap), disk, suhu prosesor (Linux/STB), dan memori yang dipakai
    IDNBot sendiri; diperbarui tiap 10 detik.
  - Riwayat diukur tiap menit, diringkas tiap 5 menit, disimpan 30 hari;
    grafik 24 jam / 7 hari / 30 hari untuk CPU, RAM, suhu, dan memori IDNBot.
  - **Peringatan Telegram**: disk > 90%, RAM > 92% (10 menit), CPU > 90%
    (15 menit), suhu > 80°C (5 menit) — dan kabar saat pulih. Bisa dimatikan.
  - Pemeriksaan kesehatan: database, Telegram, vault, server MCP, cadangan,
    pembaruan; rincian ukuran berkas IDNBot.
  - Tanpa pustaka tambahan (Linux `/proc`/`/sys`, API Windows).
- Skema database v10 (tabel `system_samples`).

## 0.25.1
- Contoh di dashboard dan panduan kini umum (tidak menyerupai data pengguna
  tertentu): contoh path vault di Tools, contoh memori, contoh perintah di
  penjelasan fitur, dan templat agent (*Keuangan* → *Analis*, *Guru* →
  *Perencana*).

## 0.25.0
- **Masuk lewat Telegram**: halaman masuk kini punya tombol **Kirim kode ke
  Telegram** — bot mengirim kode 6 angka ke pemilik, ketik kodenya dan langsung
  masuk. Tidak perlu lagi menyalin token panjang.
  - *Ingat perangkat ini* (30 hari) atau hanya sampai tab ditutup (12 jam).
  - Kode sekali pakai, berlaku 5 menit; maks 3 kode per 10 menit; 5 kali salah
    → kode hangus. Semua percobaan tercatat di audit.
  - Sesi ditandatangani dengan token dashboard: tetap berlaku setelah IDNBot
    dimuat ulang, dan langsung batal semua bila token dashboard diganti.
  - Tombol **Keluar** di kiri bawah. Token dashboard tetap bisa dipakai
    (*Masuk dengan token dashboard*) dan untuk akses API.
- `IDNBOT_TELEGRAM_API` untuk memakai server Bot API sendiri.

## 0.24.0
- **Format dibekukan menuju v1.0** (lihat `docs/KOMPATIBILITAS.md`):
  - Berkas pengaturan kini berversi (`config_version`); berkas lama
    dimigrasikan otomatis dan aslinya disimpan sebagai `*.v0.bak`.
  - IDNBot menolak membuka database atau pengaturan dari versi yang lebih
    baru (dan tidak pernah menimpanya), dengan pesan yang jelas.
  - Cadangan yang berisi pengaturan dari versi lebih baru ditolak saat
    diperiksa, sebelum ada data yang diganti.
  - Sebelum memasang pembaruan, IDNBot membuat **cadangan pengaman**.
- **Pesan galat server dua bahasa**: saat dashboard berbahasa Inggris, semua
  pesan galat dari server ikut berbahasa Inggris (termasuk pesan bersusun).
- **Dokumentasi pengguna lengkap**: `docs/PANDUAN.md` (Indonesia) dan
  `docs/GUIDE.md` (English); README diperbarui.

## 0.23.0
- **Rincian pemakaian token** di Beranda (kartu *Pemakaian token*):
  - Filter rentang tanggal: Hari ini, 7 hari, 30 hari, Bulan ini, Bulan lalu,
    atau tanggal sendiri (pilihan diingat browser).
  - Ringkasan: total biaya (dan rata-rata per hari), jumlah permintaan ke model,
    token masuk, token keluar.
  - Grafik harian biaya / token / permintaan, dengan tooltip; klik batang untuk
    melihat rincian hari itu per model.
  - Tabel yang bisa dikelompokkan per tanggal, model, agent, atau penyedia,
    lengkap dengan porsi biaya dan baris total.
  - Tanggal mengikuti WIB, sehingga pemakaian dini hari tidak masuk ke hari sebelumnya.
- API baru `GET /api/v1/usage?from=&to=&group=`.

## 0.22.0
- **Cadangan & pulihkan dari dashboard** (Beranda → Data & cadangan):
  - Cadangan kini satu berkas `.zip`: database, skill buatanmu, dan (opsional)
    pengaturan beserta kunci API — cukup untuk pindah ke komputer lain.
  - Daftar cadangan dengan tombol **Unduh**, **Pulihkan**, dan **Hapus**;
    **Unggah cadangan…** dari komputer lain (juga menerima `.db` lama).
  - Sebelum dipulihkan, isi cadangan diperiksa (utuh, versi cocok) dan
    ringkasannya ditampilkan. IDNBot membuat **cadangan pengaman** dari
    keadaan sekarang dulu, lalu memuat ulang dengan data cadangan.
  - **Cadangan otomatis harian** (10 terakhir disimpan) dan salinan ke folder
    lain, mis. Google Drive / OneDrive.

## 0.21.0
- **Pembaruan otomatis**: IDNBot memeriksa GitHub Releases tiap 6 jam, mengabari
  lewat Telegram (sekali per versi), dan menampilkan kartu **Pembaruan** di
  Tentang IDNBot serta tautan 🆕 di sidebar. Tombol **Perbarui sekarang**
  mengunduh program baru, mencocokkan SHA-256, mengganti `idnbot.exe` dan
  `idnbot-bg.exe` sekaligus, lalu menyala ulang sendiri. Data dan pengaturan tetap.
- Rilis dibuat otomatis oleh GitHub Actions setiap kali nomor versi naik.
- Repositori privat didukung lewat token GitHub (menu Tools).

## 0.20.0
- **Log pengembangan di vault**: saat IDNBot versi baru pertama kali berjalan,
  catatan rilisnya ditulis ke `IDNBot/Rilis/IDNBot vX.Y.Z.md`, dan
  `IDNBot/Rilis/Riwayat rilis.md` diperbarui berisi seluruh catatan perubahan.
- **Uji tulis vault**: tombol *Uji tulis* di Tools → Vault Obsidian menulis
  `IDNBot/tes-koneksi.md`, membacanya kembali, dan melaporkan hasilnya.
- Dokumen `docs/ARSITEKTUR.md` dan `docs/ROADMAP.md` (prioritas menuju v1.0).

## 0.19.1
- Vault Obsidian: subfolder tulis IDNBot (bawaan `IDNBot`) kini langsung dibuat
  saat vault terhubung, berisi catatan pengantar "Tentang folder ini" —
  sebelumnya folder baru muncul saat IDNBot menulis catatan pertama.

## 0.19.0
- **Tentang IDNBot → Fitur**: setiap kartu fitur bisa diklik dan membuka
  penjelasan rinci (apa itu, cara memakai, contoh, tips) dalam Bahasa
  Indonesia dan Inggris, dengan tombol Sebelumnya/Berikutnya dan tautan
  langsung ke menunya. Bisa dibuka lewat alamat, mis. `/about#github`.
- Daftar fitur kini mencakup Berkas & PDF, GitHub, Server MCP, dan Dua bahasa.

## 0.18.0
- **Versi bahasa Inggris**: tombol 🇬🇧 EN / 🇮🇩 ID di kiri bawah dashboard
  mengganti bahasa semua menu (Beranda, Chat, Agent, Memori, Skill, Tools,
  Model AI, Pengaturan, Tentang). Pilihan diingat di browser. Isi chat,
  memori, dan catatan tidak diterjemahkan.
- IDNBot membalas dalam bahasa yang dipakai pengguna (bawaan Bahasa Indonesia).

## 0.17.0
- **Server MCP** (menu Tools): tambah server Model Context Protocol (transport
  Streamable HTTP; balasan JSON maupun SSE), uji koneksi & lihat tool-nya,
  aktif/mati, token (tersamar), tandai **dipercaya**. Tool server terdaftar
  otomatis sebagai `mcp_<server>_<tool>`; server yang tidak dipercaya selalu
  minta persetujuan. Sesi kedaluwarsa dibuka ulang otomatis; server yang gagal
  tidak menghentikan IDNBot (statusnya tampil di menu Tools).

## 0.16.0
- **GitHub** (menu Tools): aktifkan, isi token (opsional; disimpan tersamar,
  bisa diuji & dihapus). Tool `github_list` (issue/PR), `github_get` (isi +
  komentar), `github_read_file` (berkas/folder), serta `github_create_issue`
  dan `github_comment` yang selalu minta persetujuan.
- Env: `IDNBOT_GITHUB=1`, `IDNBOT_GITHUB_TOKEN`.

## 0.15.0
- **Baca PDF & berkas**: kirim PDF/TXT/MD/CSV (maks 20 MB) lewat **Telegram**
  (dengan atau tanpa keterangan) atau tombol **📎** di Chat; IDNBot membaca
  dan meringkasnya. Tool baru `file_read` (bagian per halaman/offset untuk
  PDF panjang) dan `pdf_fetch` (unduh PDF dari tautan, minta persetujuan).
  Ekstraksi teks pure Go; PDF hasil pindaian (gambar) diberi tahu butuh OCR.
- Berkas disimpan di folder `files` (`IDNBOT_FILES_DIR`).

## 0.14.0
- **Vault Obsidian sebagai memori terstruktur** (menu Tools): hubungkan folder
  vault; IDNBot mengindeks catatan, alias, tag (frontmatter & #tag),
  `[[wikilink]]`/tautan Markdown, dan backlink ke SQLite (FTS5), memindai ulang
  catatan yang berubah setiap 2 menit. Folder `.obsidian`/tersembunyi dilewati.
- Setiap pesan membawa hingga 3 catatan relevan beserta catatan yang
  ditautkan & yang menautkan (±2.500 karakter) — konteks saling terkait.
- Tool baru: `vault_search`, `vault_read` (isi + tautan + backlink),
  `vault_write` (catatan baru di subfolder tulis IDNBot), `vault_append`
  (menambah ke catatan pemilik — selalu minta persetujuan). Path dijaga tetap
  di dalam vault.
- Skill bawaan **catatan-obsidian**: cara mencari, menelusuri tautan, dan
  menulis catatan Obsidian yang rapi (properti, wikilink, tag, callout).
- Agent dengan memori "Mati" juga tidak membaca vault.
- Database v9 (indeks vault).

## 0.13.1
- Menu Skill: **Riwayat pemasangan** — semua percobaan pasang, hapus,
  aktif/mati, termasuk yang gagal beserta alasannya; lokasi folder skill
  ditampilkan.

## 0.13.0
- **Skill panjang** (hingga 200.000 karakter) kini bisa dipasang, mis.
  skill-creator dari GitHub (±33.000 karakter). Agar hemat, skill di atas
  8.000 karakter tidak dikirim utuh ke model: hanya bagian awal (±4.000
  karakter) dan daftar bagiannya; agen membaca bagian lain sendiri lewat
  tool baru **skill_read** (hanya ditawarkan saat skill aktif).
- Pratinjau pemasangan memberi tahu bila skill panjang.

## 0.12.0
- **Format jawaban**: Markdown dari model kini tampil rapi di Chat —
  tebal, miring, coret, judul, daftar bertingkat (termasuk daftar centang),
  kutipan, tabel, kode & blok kode, garis, dan tautan (hanya http/https/
  mailto; HTML di jawaban selalu di-escape).
- **Telegram**: jawaban dikirim dengan format Telegram (tebal, miring, coret,
  kode, kutipan, tautan); judul → tebal, daftar → •, tabel → blok rata
  monospace. Bila Telegram menolak format, dikirim ulang sebagai teks polos
  tanpa tanda Markdown.
- IDNBot mengetahui versinya sendiri (disebut dalam instruksi dasar).

## 0.11.3
- Kinerja saat data besar: indeks database baru (migrasi v8) untuk pesan,
  tugas, biaya, langkah, approval, audit, dan memori; daftar percakapan
  dihitung dengan satu agregasi. Uji 20.000 memori, 50.000 pesan, 50 agent,
  100 skill: daftar percakapan 25 detik → 0,015 detik; RAM ±26–32 MB.

## 0.11.2
- Pesan error halaman tidak lagi menampilkan catatan wajar browser
  (transisi halaman yang dibatalkan, mis. "Transition was aborted").

## 0.11.1
- Menu Agent: tombol Simpan selalu memberi tanggapan ("Menyimpan…", lalu
  pesan berhasil atau alasan gagal yang jelas); nama kosong ditolak dengan
  pesan.
- Semua halaman: error JavaScript ditampilkan sebagai pesan di pojok kanan
  bawah (memudahkan melacak masalah di browser pengguna).

## 0.11.0
- **Tim agent** (menu Agent): buat agent dengan nama, ikon, peran, dan
  instruksi sendiri (ada templat Penulis, Peneliti, Keuangan, Penerjemah,
  Guru, Editor). Per agent: model AI (otomatis atau dipatok), skill dan tool
  yang boleh dipakai, memori (bersama, pribadi, atau mati), plafon biaya
  bulanan, status aktif, serta biaya & jumlah tugas bulan ini / total.
- **Chat**: chat baru memilih agent; panggil agent lain di percakapan mana
  pun dengan `@nama` (tombol "Panggil" di atas kotak pesan); **grup chat**
  berisi beberapa agent yang menjawab bergiliran dan saling membaca jawaban.
  Balasan menampilkan nama dan ikon agent.
- **Telegram**: `@nama` di awal/di dalam pesan memanggil agent tersebut.
- Database v7 (migrasi otomatis): tabel agent, penanda agent pada tugas,
  pesan, dan sesi.

## 0.10.1
- Halaman **Tentang IDNBot** (menu di bagian bawah sidebar): apa itu IDNBot,
  tiga prinsipnya, cara IDNBot membantu, daftar fitur (tautan ke menunya),
  versi yang berjalan, dan pengembang (agung.my.id).
- Keterangan "dikembangkan oleh agung.my.id" di bawah sidebar.

## 0.10.0
- Menu **Memori**: semua memori (sampai 1000 terbaru) dengan pencarian kata,
  filter jenis (fakta/preferensi/instruksi), ubah, hapus, tambah; statistik;
  **Uji ingatan** untuk melihat memori yang dipakai IDNBot bagi suatu pesan;
  penjelasan batasan.
- Menu **Tools**: daftar tool beserta tingkat risikonya; sakelar tool
  opsional (Baca halaman web); daftar tool berikutnya (PDF, Obsidian,
  GitHub, MCP).
- **Pengaturan lanjutan** pindah dari environment variable ke dashboard:
  batas langkah agen, pencarian memori vektor (Ollama), jadwal evaluasi,
  jadwal & tier draf skill. Disimpan ke konfigurasi lalu IDNBot dimuat
  ulang otomatis; environment variable tetap menang bila diisi.
- Beranda menampilkan 5 memori terbaru (kelola di menu Memori).

## 0.9.1
- Lebar halaman sama di semua menu: ruang scrollbar selalu disediakan, jadi
  kotak tidak bergeser saat pindah dari halaman panjang ke halaman pendek
  (Pengaturan) di Windows.
- Versi ditampilkan sebagai nomor versi (v0.9.1), bukan kode commit.

## 0.9.0
Versi bernomor pertama. Berisi semua fitur sejauh ini:
- Agen dengan eskalasi tier, memori hybrid, skill Markdown, evaluasi berkala,
  dan draf skill yang disetujui lewat Telegram.
- Kanal Telegram; setup lewat browser (penyedia AI bebas, harga opsional).
- Menu Model AI (penyedia & model, daftar model, harga otomatis OpenRouter/Claude).
- Dashboard: Beranda, Chat (daftar percakapan), Skill (pasang dari GitHub,
  tulis sendiri, aktif/mati, hapus), Model AI, Pengaturan; tema terang/gelap.
- Berjalan tanpa terminal di Windows (idnbot-bg.exe), satu instance, port 47200.
