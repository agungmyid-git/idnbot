# Keamanan IDNBot (kondisi terkini)

> English version: [en/SECURITY.md](en/SECURITY.md)

Ringkasan langkah keamanan yang berlaku di versi saat ini (v0.60.0). Penilaian
keamanan lama di `framework/release/SECURITY-ASSESSMENT-G6.md` menilai
v0.1-rc1 dan disimpan sebagai arsip fase perancangan.

## Akses dashboard
- **Token dashboard** dibandingkan dengan waktu konstan; masuk juga bisa
  lewat **kode 6 angka** yang dikirim ke Telegram pemilik (sesi 30 hari).
- **Akses dari luar** (Tailscale / Cloudflare Tunnel) selalu butuh token atau
  sesi; dari komputer sendiri (`127.0.0.1`) tanpa token.
- **Kunci login berulang:** 10 kali gagal dalam 10 menit → alamat itu dikunci
  15 menit. Setiap login dari luar dikabarkan ke Telegram; tombol
  **Keluarkan semua perangkat** membatalkan semua sesi.
- **Masuk dengan Google/GitHub** (opsional, OAuth 2.0 + PKCE + `state`):
  hanya akun di `IDNBOT_LOGIN_ALLOW` (email terverifikasi atau
  `github:nama`) yang diterima. Bila Client ID diisi tanpa daftar itu,
  IDNBot menolak menyala.
  Akun lain dihitung sebagai percobaan salah dan dicatat di audit. Hasilnya
  sesi dashboard biasa, jadi ikut batal oleh **Keluarkan semua perangkat**.
- **Header keamanan** di semua halaman: `X-Frame-Options: DENY`,
  `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`,
  `Permissions-Policy` (kamera, mikrofon, lokasi dimatikan).
- **Batas permintaan** per alamat (2/detik, cadangan 120).
- **Hanya `localhost`:** permintaan langsung ke port IDNBot dengan nama host
  lain ditolak (mencegah *DNS rebinding*), begitu pula permintaan yang mengubah
  sesuatu bila browser melaporkan asalnya dari situs lain (mencegah CSRF).
  Tanpa ini, situs jahat yang dibuka di komputer yang sama bisa mengisi halaman
  setup sebelum setup selesai (diperbaiki di v0.61.1).

## Rahasia
- API key, token bot, token GitHub, dan rahasia lain di berkas konfigurasi
  **dienkripsi AES-256-GCM** (`enc1:`), kuncinya di `idnbot.key` (izin 0600)
  di samping berkas konfigurasi.
- Rahasia yang dikenal **disamarkan** sebelum teks dikirim ke model AI.
- Rahasia tidak pernah ditampilkan utuh di dashboard (hanya disamarkan) dan
  tidak ikut cadangan kecuali dipilih.

## Tindakan agen
- Tool berisiko (internet, menulis, membuat issue, dll.) **menunggu
  persetujuan** pemilik di Beranda atau Telegram. "Setujui selalu" hanya
  untuk tool berisiko sedang dan bisa dicabut di menu Tools.
- **Plafon biaya:** bulanan, per agent, per tugas, dan per misi.
- **Mode tamu:** pengguna lain hanya memakai tool aman, memori terpisah,
  tanpa akses ke memori/vault/obrolan pemilik, dengan batas biaya sendiri.
- **Server MCP** yang tidak ditandai dipercaya selalu minta persetujuan.
- **Kerja tim antar agent** (`ask_agent`, `delegate`, `message_agent`):
  agent penerima hanya memakai tool aman, tidak bisa membagi kerja lagi, dan
  tidak memunculkan persetujuan di tengah jalan. Batasnya: `delegate` maks
  4 bagian per panggilan dan 8 per tugas, `message_agent` maks 3 per tugas
  dan 10 tertunda, dan jumlah yang berjalan bersamaan diatur
  `IDNBOT_TEAM_PARALLEL`. **Serah-terima** (`handoff`) hanya di obrolan
  langsung pemilik. Semua fitur ini tidak tersedia untuk tamu, dan biaya
  setiap agent tetap terkena plafon.
- **Webhook:** URL rahasia (token di-hash), maks 30 panggilan/jam; isi
  kiriman diperlakukan sebagai data, bukan perintah. Webhook WhatsApp
  diverifikasi dengan tanda tangan HMAC (`X-Hub-Signature-256`).

## Skill & belajar dari pengalaman
- Skill hanya **mengarahkan dan membatasi** agen; tidak bisa menambah izin
  tool atau melewati persetujuan.
- Skill buatan IDNBot diperiksa: hanya tool terdaftar, tanpa instruksi
  berbahaya, dan **ditolak bila memuat password, token, kunci, atau alamat
  IP**. Setiap skill/perbaikan bisa dibatalkan (versi lama disimpan).
- Tugas tamu, terjadwal, webhook, misi, dan evaluasi tidak dipelajari.

## Kunci API di permintaan keluar
- Kunci di header buatan sendiri (mis. Brave `X-Subscription-Token`) dibuang
  bila permintaan dialihkan ke host lain.

## Kode & pembaruan
- IDNBot **tidak mengubah kodenya sendiri**: tool GitHub hanya membaca dan
  membuat issue/komentar (dengan persetujuan). Perubahan kode lewat PR yang
  ditinjau pemilik.
- **Pembaruan** diunduh dari GitHub Releases dan **diverifikasi SHA-256**
  (`SHA256SUMS.txt`) sebelum dipasang; cadangan pengaman dibuat otomatis.
- Tool vault tidak bisa menghapus catatan.

## Melaporkan masalah keamanan
Jangan lewat issue publik. Laporkan secara pribadi lewat
[Security → Report a vulnerability](https://github.com/agungmyid-git/idnbot/security/advisories/new);
cara lengkapnya di [SECURITY.md](../SECURITY.md).
