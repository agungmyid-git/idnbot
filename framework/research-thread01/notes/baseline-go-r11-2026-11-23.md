# Catatan baseline Go + R-11 — 23 November 2026 (00.00–00.05 WIB)

Pengukuran dilakukan langsung oleh Muse (bukan delegasi) sebagai lanjutan eksekusi
autonom Thread 01. Metode sama dengan baseline Python/Node/Bun di
`notes/baseline-2026-11-23.md` (spawn → respons pertama; VmRSS dari /proc).
Lingkungan: VM Muse (Linux x86_64), Go 1.27.4 (unduh go.dev, sha256 terverifikasi),
gcc 13.3.0, Python 3.12.3.

## 1. Go 1.27.4 — HTTP server minimal (stdlib saja, biner statis CGO_ENABLED=0)

Program: `baseline-go/http-min/main.go` (net/http, respons JSON `{"ok":true}`).

| Metrik | Run 1 | Run 2 | Run 3 | Median |
|---|---|---|---|---|
| Startup (spawn → respons pertama) | 51 ms | 8 ms | 8 ms | **8 ms** |
| RSS idle | 5.684 KB | 5.672 KB | 5.796 KB | **~5,7 MB** |
| RSS setelah 20 request | 6.072 KB | 6.048 KB | 6.064 KB | **~6,0 MB** |

- Run 1 (51 ms) adalah efek cold start pertama (page cache); run 2–3 stabil 8 ms.
- Startup bare (`fmt.Println("hello")`, 5 run): 3 ms konsisten.
- Ukuran biner: bare 2.346.377 byte (~2,2 MB); HTTP server 8.628.023 byte (~8,2 MB).

## 2. Go + SQLite (modernc.org/sqlite, pure Go, biner statis)

Program: `baseline-go/sqlite-test/main.go` — 1000 INSERT dalam satu transaksi + COUNT(*).

| Metrik | Run 1 | Run 2 | Run 3 | Median |
|---|---|---|---|---|
| Waktu 1000 INSERT + COUNT | 85,8 ms | 81,5 ms | 79,3 ms | **~82 ms** |
| RSS awal | 4.412 KB | 4.512 KB | 4.528 KB | **~4,5 MB** |
| RSS setelah beban | 6.440 KB | 6.496 KB | 6.512 KB | **~6,5 MB** |

- Ukuran biner: 10.348.748 byte (~9,9 MB). File DB: 28.672 byte (sama dengan smoke test Python).
- Catatan jujur: modernc (pure Go) ~16x lebih lambat dari sqlite3 C milik Python
  (~5 ms untuk beban yang sama). Untuk beban IDNBot (tulis memori kecil dan jarang),
  82 ms/1000 baris masih dapat diterima. Bila kecepatan tulis menjadi masalah,
  alternatifnya mattn/go-sqlite3 via CGO (mengorbankan biner statis murni) —
  belum diukur; dicatat sebagai opsi, bukan keputusan.

## 3. Perbandingan empat runtime (diukur langsung, metode sama)

| Runtime | Startup server | RSS idle | RSS setelah 20 req | Catatan |
|---|---|---|---|---|
| Go 1.27.4 | 8 ms | 5,7 MB | 6,0 MB | biner statis 8,2 MB |
| Bun 1.3.8 | 22 ms | 17,1 MB | 18,3 MB | (baseline 22 Nov) |
| Python 3.12 | 118 ms | 19,2 MB | 20,2 MB | (baseline 22 Nov) |
| Node 22 | 115 ms | 63,7 MB | 64,6 MB | (baseline 22 Nov) |

Go adalah yang tercepat startup-nya dan terendah RAM-nya dari keempat runtime yang
diukur. Hasil ini MENDUKUNG ADR-001 (D-013, Core Go tanpa framework orkestrasi berat)
dan tidak mengubah statusnya menjadi terkunci — penguncian tetap menunggu footprint
kandidat fork (Referensi D) dan pengukuran kualitas tier murah.

Seluruh angka jauh di bawah target framework (startup ≤3 detik, RAM idle ≤256 MB);
target itu kini terlihat longgar untuk Core Go, tetapi tetap dipertahankan sebagai
plafon — bukan diubah berdasarkan satu pengukuran lantai.

## 4. R-11 TERJAWAB — IPv4 VPSHosting.id (terverifikasi 23 Nov 2026, 00.00 WIB)

Sumber: halaman https://vpshosting.id/vps, FAQ "Apakah dapat IP publik?":
> "Setiap VPS mendapat akses publik melalui port forwarding (SSH & 40 port bebas).
> IP dedicated IPv4 bisa ditambahkan sebagai add-on Rp20.000/bulan."

Kesimpulan:
- Paket dasar TIDAK termasuk IPv4 dedicated — akses publik lewat port forwarding
  (SSH + 40 port bebas) di IP bersama.
- IP dedicated IPv4 = add-on +Rp20.000/bln (harga terkonfirmasi).

Implikasi untuk IDNBot (rekomendasi Muse, BUKAN keputusan — masuk v8):
- Mulai TANPA add-on IP: pekerjaan agen didominasi koneksi keluar (API model,
  polling Telegram/WhatsApp via bridge, scheduler) yang tidak butuh IP publik.
- Add-on hanya bila dibutuhkan webhook inbound yang butuh domain:443 bersih
  (mis. webhook WhatsApp/Telegram tanpa polling).
- Bila add-on dipakai: biaya platform menjadi Rp52.000/bln (Pro Rp32.000 + IP
  Rp20.000) — worksheet T11 perlu baris opsional ini di v8.

Detail terverifikasi tambahan dari halaman yang sama (untuk v8):
- KVM di Proxmox, nested virt aktif; CPU Xeon/EPYC; RAM ECC tetap (bukan burst);
  NVMe enterprise (±500.000 IOPS 4K acak); port 1 Gbps bersama; DC Tier 3 Jakarta.
- Root SSH, konsol VNC, firewall & instal ulang dari panel, API; snapshot tersedia.
- 9 distro Linux: Ubuntu 24.04/22.04 LTS, Debian 13/12, AlmaLinux 9, Rocky 9,
  CentOS Stream 9, Fedora 42, Alpine; ISO kustom; upgrade/downgrade dari panel
  tanpa instal ulang.
- Latensi (klaim vendor, dari Telkomsel/Indihome): Jakarta 8 ms, Singapura 32 ms,
  Jepang 75 ms, Eropa 180 ms, Amerika 230 ms.
- Bandwidth unlimited dengan batas kecepatan wajar per VPS (fair-use) + proteksi
  flood keluar.

## Artefak
- `baseline-go/http-min/main.go`, `baseline-go/bare/main.go`,
  `baseline-go/sqlite-test/main.go`, `baseline-go/measure.sh`
- Biner terukur: `baseline-go/http-min-bin`, `baseline-go/bare-bin`,
  `baseline-go/sqlite-bin` (dapat dihapus; sumbernya yang penting)
- Go terpasang di `~/workspace/tools/go/` (go1.27.4, sha256 terverifikasi);
  GOPATH/GOCACHE di `~/workspace/tools/gopath`, `~/workspace/tools/gocache`
