# Panduan Pesan VPS IDNBot (VPSHosting.id VPS Pro)

**Tanggal:** 23 November 2026
**Keputusan terkait:** D-011 (platform utama v0.1 = VPSHosting.id VPS Pro).
Harga terverifikasi live dari vpshosting.id 22 Nov 2026 — periksa ulang saat
order bila sudah lewat lama.

## Yang dipesan

| Item | Pilihan |
|---|---|
| Paket | **VPS Pro** — 2 vCPU, 4 GB RAM, 60 GB NVMe, bandwidth unlimited |
| Harga | **Rp32.000/bulan** (bayar tahunan: Rp27.200/bln — opsional, bulanan dulu lebih aman) |
| Biaya QRIS | +0,7% → ±Rp32.224 untuk pembayaran bulanan pertama |
| Lokasi | Jakarta (Tier 3 DC) |
| OS | **Ubuntu 24.04 LTS** |
| IPv4 dedicated | **TIDAK dulu** (add-on +Rp20.000/bln; paket dasar sudah dapat akses publik via port forwarding — SSH + 40 port gratis; pekerjaan agen didominasi outbound) |

## Langkah pemesanan

1. Buka vpshosting.id, pilih paket **VPS Pro**.
2. Pilih lokasi **Jakarta** dan OS **Ubuntu 24.04 LTS**.
3. JANGAN tambahkan IPv4 dedicated (keputusan D-011/R-11: mulai tanpa add-on).
4. Pilih periode **bulanan** untuk awal (bisa pindah tahunan nanti bila cocok).
5. Selesaikan pembayaran (QRIS tersedia).
6. Tunggu info server aktif (biasanya ada email/panel berisi IP/hostname + akses).

## Setelah VPS aktif — serahkan akses ke Muse

**Cara yang dipilih: kunci SSH (tanpa berbagi password).**

1. Masuk ke VPS lewat konsol VNC/panel VPSHosting.id sebagai root.
2. Jalankan perintah ini persis (satu baris):

```bash
mkdir -p ~/.ssh && chmod 700 ~/.ssh && echo 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEkg3cw+ihW/DW8IpEwHHwuwQrzNAiOh6A3RUPOHFVEF hatch' >> ~/.ssh/authorized_keys && chmod 600 ~/.ssh/authorized_keys
```

3. Kirim ke Muse (chat ini): **alamat IP/hostname VPS + port SSH** (bila bukan 22).
   Jangan kirim password root lewat chat — dengan kunci SSH di atas, password
   tidak diperlukan.
4. Muse akan: verifikasi koneksi → instal Go 1.27.4 + Caddy → deploy IDNBot
   (ikuti `docs/DEPLOYMENT.md`) → pairing WhatsApp (butuh HP Anda untuk scan QR)
   → mulai periode observasi G7.

## Perkiraan biaya berjalan

- VPS Pro: Rp32.000/bln (+0,7% bila QRIS).
- API model: plafon Rp100.000/bln (D-014; pemakaian nyata tergantung tugas).
- Total berjalan: ±Rp132.000/bln pada pemakaian API penuh; lebih rendah bila
  pemakaian API di bawah plafon.
