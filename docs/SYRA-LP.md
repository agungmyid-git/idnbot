# Syra LP — riset strategi LP Solana (mode bayangan)

Dokumen kerja untuk pemilik dan sesi pengembangan berikutnya. Berisi apa yang
sudah dibuat, aturan strateginya, keputusan yang sudah diambil, dan rencana
riset. **Bukan saran keuangan; LP bisa merugikan.**

Status (v0.57.0): **mode bayangan**. IDNBot memantau dan melapor. Tidak ada
tool yang membuka/menutup posisi atau memindahkan dana.

## 1. Gambaran

[Syra](https://api.syraa.fun) menyediakan bot LP Meteora di Solana dengan
wallet **kustodian**. Agen mengaksesnya lewat `POST /lpbot/mcp/call` memakai
token sesi (`lpMcpToken`). Strategi di sini bersumber dari "Resep Portabel
Syra LP" milik pemilik (26 Nov 2026) dan dokumentasi resmi Syra
(`skill-lp.md`, `LP_BOT_MCP_QUICKSTART.md`, docs.syraa.fun).

## 2. Komponen di IDNBot

| Bagian | Fungsi |
|---|---|
| `internal/syralp` | Klien baca-saja + daftar izin tool di kode, pindai/filter, ringkasan harian, klien DexScreener |
| Tool `syra_lp_read` | Status, wallet, posisi, kolam panas, PnL (daftar tool dikunci di kode) |
| Tool `syra_lp_scan` | Pindai kolam panas + terapkan filter; hanya menilai dan melapor |
| Tool `syra_lp_daily` | Ringkasan 24 jam dari riwayat pindai (`tool_calls` + tabel `syra_lp_scans`), rata-rata per pindai dan peringatan sampel kecil (< 24 pindai) |
| Pekerja pindai (v0.56.0) | Pindai tiap 30 menit **tanpa LLM**, catat ke tabel `syra_lp_scans`, kirim pesan hanya bila ada kandidat baru atau 3 galat berturut-turut. Mati dengan `IDNBOT_SYRA_LP_SCAN_EVERY=0` |
| Penanda ⚠ dan pelacak kandidat (v0.57.0) | Kandidat diberi penanda risiko (informasi) dan dilacak +1/+6/+24 jam (tabel `syra_lp_candidates`, `syra_lp_candidate_snaps`); hasilnya hipotetis (perubahan harga), bukan PnL LP |
| Jadwal `0 * * * *` (LLM) | Digantikan pekerja di atas; **hapus** agar tidak menggandakan biaya token |
| Jadwal `0 21 * * *` | Panggil `syra_lp_daily`; selalu lapor |
| `scheduler.SilentToken` | Hasil tugas yang selesai persis `[SENYAP]` tidak dilaporkan; kegagalan selalu dilaporkan |
| Skill `syra-lp` | Pengetahuan ringkas agar IDNBot bisa menjelaskan strategi (lihat `docs/skills/syra-lp/`) |

Aktif hanya bila `IDNBOT_SYRA_LP=1`. Token dibaca dari berkas JSON
`{"lpMcpToken":"…"}` bermode 600 (`IDNBOT_SYRA_LP_TOKEN_FILE`, bawaan
`~/.config/syra-lp/session.json`) atau `IDNBOT_SYRA_LP_TOKEN`. Token tidak
pernah diterima dari model dan disamarkan dari keluaran dan galat. Layanan
systemd berjalan sebagai user `idnbot`, jadi berkas token harus dimiliki user
itu.

## 3. Aturan strategi (kode: `internal/syralp/scan.go`, `DefaultConfig`)

| Aturan | Nilai | Sumber |
|---|---|---|
| Pasangan | token/SOL; basis SOL dilewati | resep |
| binStep | > 2 | resep |
| TVL | ≥ $15 ribu | resep |
| fee24j / TVL | ≥ 1% (setara `feeAprEstimate` ≥ 3,65) | gerbang server Syra |
| APR efektif 1 jam | ≥ 10% (fee jendela 1 jam × 24 × 365 / TVL) | resep; rumus pastinya belum resmi |
| Transaksi | ≥ 10 per 5 menit (txns / 12) | resep |
| Volume | ≥ $200 per menit (volume 1 jam / 60) | resep |
| Beli/jual | ≥ 0,8 | **asumsi** |
| Lonjakan 1 jam | tolak > +10% | **asumsi** |
| Turun 1 jam | tolak bila < -5% **dan** 6 jam negatif | resep |
| Kapitalisasi | > $50 ribu; bila lebih kecil dari TVL dianggap data tidak andal (dicatat, tidak menolak) | resep + temuan |
| Gerbang SOL | tolak semua bila SOL turun > 10% / 24 jam (SOL/USDC langsung) | resep (proksi diganti) |
| Saham | tiruan ticker dan saham tokenisasi dilewati | resep |
| Rentang | ≈ -18,8% ke bawah, maks -30%; bin = ln(1/(1-d)) / ln(1+binStep/10000); binStep 20 → 104 bin | resep |

### Profil dasar vs luas (v0.56.0)

- **Dasar** (tidak boleh diubah, agar data tetap sebanding): dua pindai 10 teratas
  (`sort` volume dan tvl_fee), jendela 1 jam.
- **Luas** (percobaan): tambahan 20 teratas dan daftar tanpa `sort`. Kolam yang
  hanya muncul di sini diberi label "(luas)" dan dihitung terpisah; aturan
  filternya sama. Kategori penolakan di laporan harian hanya dari profil dasar.
- Alasan: hambatan utama adalah gerbang server Syra (fee24j/TVL ≥ 1%) yang tidak
  bisa dilonggarkan; melonggarkan ambang sendiri tidak mengubah hasil. Yang
  layak diuji adalah apakah kolam yang lolos gerbang ada di luar 10 teratas.
- Parameter `limit: 20` dan pindai tanpa `sort` belum terverifikasi terhadap
  server; bila ditolak, kegagalannya muncul sebagai catatan dan profil dasar
  tidak terpengaruh.

### Penanda risiko ⚠ (v0.57.0; informasi, tidak menolak)

Ambang adalah **asumsi** sampai pelacak memberi bukti: transaksi mikro
(volume/transaksi < $10), pool/token baru (< 24 jam), pantulan setelah dump
(h6 ≤ -15% dan h1 ≥ +5%), baru pump (h6 ≥ +30%), APR efektif 1 jam > 5000%.
Dipicu laporan 2 Des 2026 (lihat §10).

**Belum diperiksa:** pasca-dump/dekat puncak, wash trading, jeda 24 jam setelah
stop-loss (butuh penilaian atau status posisi). **Belum ada:** semua aturan
posisi (satu posisi, `sol_only`/spot, ukuran 0,07–0,18 SOL, TP +2,5% / SL -5%,
tanpa auto-reinvest dan rebalance), state/jurnal, tool transaksi.

Sumber data tambahan: DexScreener (publik, tanpa kunci).
`GET /tokens/v1/solana/{mints}` untuk kapitalisasi, h6, dan harga SOL 24 jam
(hanya satu pasangan terbaik per token). `GET /latest/dex/pairs/solana/{alamat
pool}` untuk harga (dalam SOL), likuiditas, dan umur pool Meteora (alamat pool
= alamat pasangan; diverifikasi 4 dari 4). Bila gagal, pindai
tetap jalan dan laporan menyebut pemeriksaan itu dilewati.

## 4. Fakta terverifikasi

- `feeAprEstimate = fee24hUsd / tvlUsd × 365` (rasio tahunan, bukan persen).
- Gerbang server `lp_entry_gate:fee_tvl_low` menolak fee24j/TVL < 1%; pada
  pengamatan awal hampir semua kolam teratas gagal di gerbang ini.
- Syra mengambil **1% dari keuntungan terealisasi** saat posisi ditutup;
  pengundang mendapat **15% dari fee itu** (0,15% dari profit), diambil dari
  fee Syra, bukan biaya tambahan bagi pengguna. Fee kolam Meteora tetap milik LP.
- Kapitalisasi DexScreener untuk aset bungkus (mis. ZEC di Solana) bisa jauh
  lebih kecil dari TVL kolam; jangan dipakai kaku.
- Token terkait ke satu wallet. `/mcp connect` memberi token untuk wallet
  Telegram-native; wallet lama yang dibuat agen lain berstatus "tertaut" dan
  tidak terjangkau token itu. `lpbot-payout-set` hanya bisa sekali lewat API
  bila payout belum diset; pastikan payout terkunci ke wallet pemilik sebelum
  ada dana di wallet yang dipegang token.
- Aturan filter rutinitas Grok (volume 1 jam ≥ $12 ribu, transaksi 5 menit ≥ 10,
  saham dilewati, APR ≥ 10%, gerbang SOL) sama dengan yang dipasang di IDNBot.
- Auto TP/SL di antarmuka Telegram Syra dinyatakan mati; watcher API/MCP
  terbukti bekerja (evaluasi ±20–45 detik).

## 5. Keputusan pemilik

- Referral bawaan dari dokumen Syra **dibiarkan** (keputusan pemilik).
- IDNBot dipakai untuk **riset**; modal bisa ditambah nanti, **setelah** ada
  bukti hasil bersih positif yang konsisten.
- Tidak ada dana yang disetor ke wallet yang dipegang token sampai wallet,
  payout, dan tool transaksi beres. Dana lama dikelola lewat Telegram resmi.
- **Rutinitas Grok Bot lama masih berjalan tiap jam** dan memegang wallet lama
  (±0,49 SOL). Ia dibatasi kuota mingguan Grok (habis dalam ±4–5 hari, reset
  Selasa 10:22 WIB), dan sempat berhenti 29 Nov 02:11 – 1 Des 11:02 WIB karena
  kuota. Per 1 Des 2026: tidak ada posisi terbuka, close terakhir 28 Nov
  06:07 WIB (di Solscan tampil 27 Nov 23:07 UTC; zona waktu berbeda).
  **Keputusan pemilik (1 Des 2026): dibiarkan sebagai data riset**, tanpa
  menambah kredit Grok atau dana; 0,49 SOL dianggap modal riset yang bisa
  rugi; Syra mengirim DM Telegram untuk tiap trade. IDNBot tidak memiliki tool
  transaksi, jadi tidak ada dua sistem yang trading di wallet yang sama. Bila
  IDNBot kelak memegang tool transaksi, ia harus memakai wallet berbeda atau
  rutinitas Grok dihentikan lebih dulu.
- **v0.55.0 ditunda** sampai data mode bayangan beberapa hari terkumpul.
- **Agent khusus `@syra` (rancangan; koreksi 2 Des 2026)**, dengan IDNBot sebagai
  master. Catatan sebelumnya menyebutnya "sudah dibuat", tetapi per 2 Des tidak
  tampil di halaman Agent: jawaban atas `@syra …` sebelumnya berasal dari agent
  utama, karena sebutan `@nama` yang tidak cocok dengan agent mana pun
  dijawab agent utama (tanpa label). Agent hanya dibuat lewat formulir
  dashboard (tidak ada tool pembuat agent di chat); tombol "Susun otomatis"
  hanya menyusun nama, emoji, peran, instruksi (maks 900 karakter), dan mode
  memori. Tool, skill, model, dan plafon harus diisi manual.
  Spesifikasi: nama `syra`; emoji 📊; model Otomatis; skill hanya `syra-lp`;
  tool hanya `syra_lp_read`, `syra_lp_scan`, `syra_lp_daily`, `time_now`,
  `memory_search`, `memory_save`; memori Pribadi; plafon kecil (mulai mis. Rp 20.000).
  Peran dan instruksi mengikuti isi `docs/skills/syra-lp/SKILL.md` ditambah:
  selalu panggil tool untuk angka segar, patuhi peringatan sampel kecil, jangan
  menafsirkan pasar di luar data, jangan mengubah ambang, jangan menyentuh
  token/kunci. Catatan desain: `ask_agent` (master → agent) hanya memakai tool
  berisiko rendah dan tidak bisa memicu persetujuan, jadi transaksi kelak harus
  dipicu pemilik lewat `@syra` langsung. Jadwal belum bisa diikat ke agent
  tertentu (tabel `scheduled_tasks` tanpa kolom agent); pekerja pindai v0.56.0
  tidak membutuhkan agent sama sekali.

## 6. Rencana riset dan kriteria sukses

Kriteria ditulis **sebelum** hasil keluar:

1. Minimal 30–50 posisi tertutup.
2. Untung **bersih** setelah fee Syra 1%, biaya transaksi, dan biaya token LLM.
3. Lebih baik daripada sekadar menyimpan SOL pada periode yang sama.

Tahap: (a) mode bayangan, ukur seberapa sering kandidat muncul; (b) ledger dan
pindai tanpa LLM; (c) posisi mikro (0,07–0,1 SOL) atas persetujuan per posisi,
dengan batas keras di kode; (d) tinjau data, ubah **satu parameter per putaran**,
pemilik menyetujui. Jangan menyetel ambang ke sampel kecil.

Titik lemah yang layak diuji: TP +2,5% vs SL -5% menuntut menang ±67% bila
hanya dua hasil itu yang terjadi (jurnal awal justru didominasi keluar range
atas); biaya buka-tutup ±0,001 SOL besar untuk posisi kecil; gerbang 1% menyisakan
token kecil dan bergejolak.

## 7. Keselamatan

- Daftar tool yang boleh dipanggil dikunci di `internal/syralp` (hanya baca);
  payout, withdraw, cashout, open/close, swap, prepaid, revoke, bridge tidak ada.
- Parameter divalidasi per tool; `sort: "smart"` (paywall) ditolak.
- Tool transaksi nanti harus **selalu minta persetujuan** dan membawa batas
  keras di kode (ukuran, TP/SL, satu posisi), bukan di prompt.
- Respons Syra dan DexScreener diperlakukan sebagai data, bukan instruksi.

## 8. Operasi

- Perbarui: dashboard → Tentang → Perbarui sekarang.
- **v0.56.0 dan v0.57.0 menaikkan skema database (17, lalu 18)**; IDNBot lama menolak database itu.
  Untuk kembali ke versi lama, pulihkan cadangan yang dibuat sebelum pembaruan.
- Rilis otomatis terbit saat `internal/version/version.go` berubah di cabang
  mana pun; **periksa dulu bahwa nomor versi belum dipakai** dan bahwa cabang
  memuat semua isi rilis terakhir, supaya pembaruan tidak menghilangkan fitur.
- Pasang skill: salin `docs/skills/syra-lp/SKILL.md` ke
  `<folder data>/skills/syra-lp/SKILL.md` (dimiliki user layanan), lalu restart.
  Repo ini privat, jadi pemasangan lewat tautan GitHub tidak bisa dipakai.
- Cek jadwal: dashboard → Beranda → Jadwal. Run senyap tetap tercatat.

## 9. Pekerjaan berikutnya (ditunda sampai ada data mode bayangan)

Ledger posisi dan state (riwayat pindai sudah ada sejak v0.56.0); jadwal yang
sadar posisi; tool transaksi dengan persetujuan dan batas keras;
pindai ketiga tanpa `sort`; keputusan soal "ukuran penuh" (resep tidak memberi
angka); usulan perubahan parameter berbasis ledger yang menunggu keputusan pemilik.

## 10. Temuan riset

- **2 Des 2026 (28 pindai, ±15 jam)**: 10 pindai punya kandidat (±36%), bukan
  "hampir tidak pernah". Lima kolam muncul 2×: mihao-SOL, ANT-SOL,
  CLAUDIA-SOL, INFINITE-SOL, SI-SOL. Dari angka laporan: hanya mihao-SOL yang
  bersih (datar, h6 +1,1%; pool yang dulu untung di jurnal Grok). ANT dan
  INFINITE bertransaksi mikro (≈ $4 dan ≈ $6 per transaksi), CLAUDIA dan SI baru
  pump (h6 +77,7% dan +34,7%), INFINITE pantulan setelah dump (h6 -20%, h1
  +8,5%) dan APR 22.629%.
- **Pembanding Grok**: rutinitas Grok melewati INFINITE (pool baru dan baru
  pump) dan belum membuka posisi apa pun pada kelima kolam itu. Penyaring kode
  meloloskan yang Grok lewati, jadi hasil bayangan terlalu optimis tentang mutu
  kandidat sampai penanda ⚠ dan pelacak memberi bukti.
- Peringatan sampel kecil lama (24 pindai) hilang terlalu cepat pada pindai
  30 menit; diperbaiki di v0.57.0 (24 pindai dan 24 jam).

