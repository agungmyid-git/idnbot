# Catatan baseline Nanobot — 23 November 2026 (00.08–00.15 WIB)

Pengukuran langsung oleh Muse (bukan delegasi). nanobot-ai 0.4.2 dipasang dari PyPI
ke venv `~/workspace/tools/venv-nanobot/` (Python 3.12.3). Gateway dijalankan
dengan konfigurasi default hasil `onboard --refresh`, tanpa provider/channel
yang dikonfigurasi, tanpa API key. Home test: `baseline-nanobot/home/`.

## Hasil: gateway Nanobot (3 run startup + 2 pengukuran idle)

| Metrik | Run 1 | Run 2 | Run 3 | Median |
|---|---|---|---|---|
| Startup (spawn → port merespons) | 6.063 ms | 4.238 ms | 3.844 ms | **4.238 ms** |
| RSS saat startup | 159.388 KB | 159.452 KB | 159.276 KB | **~156 MB** |

| Pengukuran idle | Nilai |
|---|---|
| RSS setelah ~10 dtk idle | 171.784 KB (~168 MB) |
| RSS setelah ~41 dtk idle | 170.508 KB (~167 MB) |

- Proses tunggal `nanobot-gateway`, tanpa anak proses. Port gateway merespons
  HTTP 404 untuk `/` (API gateway, bukan halaman web — 404 berarti sudah hidup).
- Run 1 (6,06 dtk) adalah cold start pertama; run 2–3 stabil 3,8–4,2 dtk.

## Penilaian terhadap target framework

- **Startup ~4,2 dtk MELEBIHI target ≤3 dtk.** Bila IDNBot mem-fork Nanobot
  utuh sebagai Core, target startup tidak tercapai tanpa optimasi (lazy-load
  modul, pemangkasan dependensi, atau pemisahan proses). Ini temuan terukur,
  bukan perkiraan.
- **RSS idle ~159–172 MB masih di bawah plafon 256 MB**, tetapi memakai ~65%
  plafon — sisa ~85–95 MB untuk pertumbuhan (channel, plugin, memori, model
  lokal tidak muat di sisa ini). Konsisten dengan rentang benchmark sekunder
  160–178 MB di LAPORAN-RISET.md — klaim itu kini TERVERIFIKASI langsung.
- Perbandingan: Core Go minimal terukur 8 ms / 5,7 MB (lihat
  `notes/baseline-go-r11-2026-11-23.md`). Kesenjangan ini mendukung arah
  "Core tipis build-sendiri" dan menempatkan Nanobot sebagai kandidat
  INTEGRASI/FORK BERSYARAT, bukan basis tanpa modifikasi — sesuai rekomendasi
  laporan riset, kini dengan bukti ukur sendiri.

## Batas pengukuran (jujur)
- Diukur tanpa provider/model dan tanpa channel aktif; beban nyata (sesi chat,
  scheduler, Dream memory) dapat menaikkan RSS dan latensi — belum diukur
  karena butuh API key dan konfigurasi channel.
- Startup diukur sampai port merespons, bukan sampai "siap melayani tugas
  pertama" (belum didefinisikan untuk Nanobot).
- Pengukuran dilakukan di VM Muse (x86_64, CPU bersama), bukan di VPS
  VPSHosting.id — angka absolut dapat bergeser di target, tetapi urutan
  besarnya (detik, ratusan MB) dapat dipegang.

## Artefak
- venv: `~/workspace/tools/venv-nanobot/` (nanobot-ai 0.4.2 terpasang)
- home test: `baseline-nanobot/home/` (config.json, workspace default)
