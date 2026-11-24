# Catatan baseline: panggilan live pertama IDNBot via Ollama lokal

**Tanggal:** 23 November 2026, ~19:19–19:23 WIB
**Lokasi:** VM Muse (8 GB RAM, 1,5 vCPU bersama, tanpa GPU)
**Konteks:** Keputusan pemilik 23 Nov 2026 — panggilan provider live pertama memakai
jalur GRATIS dulu. Ollama tier 0 sudah terpasang di gateway sejak G4, jadi tidak ada
perubahan arsitektur; satu-satunya perubahan kode: model tier 0 kini dapat diatur lewat
`IDNBOT_OLLAMA_MODEL` (default tetap `qwen3:4b`).

## Instalasi Ollama di VM

- Skrip instalasi resmi gagal dulu: "This version requires zstd for extraction".
- `apt-get install zstd` gagal: daftar paket kedaluwarsa. Setelah `apt-get update`,
  zstd 1.5.5 terpasang, lalu skrip instalasi berhasil: biner
  `/usr/local/bin/ollama` (44.872.336 byte), service systemd `ollama.service`.
- `ollama pull qwen3:1.7b` GAGAL dari service systemd: `tls: first record does not
  look like a TLS handshake` dari registry.ollama.ai. Penyebab: VM ini memakai egress
  proxy terotentikasi dan daemon systemd tidak mewarisi variabel proxy dari shell.
  Solusi: jalankan `ollama serve` dari shell Muse (mewarisi proxy) — pull berhasil.
- Model yang diunduh: **qwen3:1.7b** (1,4 GB, Q4_K_M, 2,0B parameter). Dipilih karena
  RAM bebas VM hanya ~1,3 GB; qwen3:4b (~2,5 GB, butuh ~3 GB RAM) tidak muat di VM ini
  dan baseline-nya menjadi tanggung jawab VPS Pro (4 GB RAM).

## Hasil panggilan live (melalui Core IDNBot sungguhan, bukan curl langsung)

| # | Prompt (tier 0) | Waktu | Hasil |
|---|-----------------|-------|-------|
| 1 | "Ceritakan satu kalimat tentang kucing." | 37 dtk (dingin, termasuk muat model) | "Sebuah kucing cermat dan bersemangat menghabiskan waktu bermain di dalam rumah." — jawaban model asli, Bahasa Indonesia benar. |
| 2 | "Sebutkan warna langit siang hari." | 73 dtk (hangat, model sudah termuat) | Jawaban panjang tapi **salah sebagian**: "umumnya hijau atau biru" — model 1,7B berhalusinasi. |

Catatan biaya panggilan #1 (terverifikasi dari `/api/v1/costs`): provider `ollama`,
tier 0, model `qwen3:1.7b`, input 108 token, output 122 token, **biaya Rp0**.
Angka output token mencakup token penalaran (qwen3 adalah model reasoning).

## Temuan jujur

1. **Jalur tier 0 berfungsi end-to-end.** Gateway → Ollama → jawaban model nyata →
   pencatatan biaya Rp0. DEF-003 (belum ada panggilan provider live) kini TERTUTUP
   untuk tier lokal; tier berbayar (Vikey/direct) masih belum pernah dipanggil live
   karena belum ada API key.
2. **Latensi tinggi di VM ini:** 37–73 detik per jawaban. Penyebab: qwen3:1.7b adalah
   model reasoning (jejak penalaran panjang) + CPU hanya 1,5 vCPU bersama + tanpa GPU.
   Panggilan hangat lebih lambat dari dingin karena jawaban kedua jauh lebih panjang.
   Ini BUKAN latensi target produksi — VPS Pro (2 vCPU dedicated) + model 4B perlu
   diukur ulang di sana.
3. **Kualitas model 1,7B tidak dapat diandalkan untuk jawaban faktual** (halusinasi
   "langit hijau"). Tier 0 tetap hanya untuk tugas sepele; kualitas serius berada di
   tier 1+ (Vikey/direct) yang belum teruji live.
4. **Perubahan kode terkait:** `gateway.DefaultRoutes(ollamaModel string)`,
   `cost(provider, model, ...)` — semua model provider `ollama` kini Rp0 (sebelumnya
   hanya `qwen3:4b` yang di-hardcode), config `IDNBOT_OLLAMA_MODEL`. 12 paket tes lulus.

## Status daemon

`ollama serve` masih berjalan di VM ini (nohup dari shell Muse, mewarisi proxy).
Model meng-unload otomatis setelah 5 menit idle. Daemon ini milik VM pengujian,
bukan bagian dari deployment produksi (di VPS, Ollama dipasang lewat systemd dan
tidak memakai proxy ini).
