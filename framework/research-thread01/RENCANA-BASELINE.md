# RENCANA BASELINE — Thread 01 IDNBot
Tanggal: 23 November 2026 (WIB)
Tujuan: mengukur baseline yang memvalidasi (atau mengoreksi) target angka hipotesis Thread 02 sebelum G1, mengikuti protokol pengukuran Thread 01 v6. Angka target tetap hipotesis sampai baseline + approval (D-010).

## 1. Target yang harus divalidasi
| Metrik | Target hipotesis | Yang harus dibuktikan baseline |
|---|---|---|
| RAM idle (proses Core) | ≤ 256 MB | RAM idle Core kandidat pada perangkat target |
| RAM peak (task aktif) | ≤ 1 GB | RAM peak pada benchmark task |
| Waktu startup | ≤ 3 detik | Cold start & warm start hingga siap menerima task |
| Latensi internal (p95) | ≤ 5 detik | Waktu orkestrasi di luar waktu provider |
| Biaya per task berhasil | ≤ Rp500 | Biaya variabel per task pada task suite + tarif tanggal ukur |
| Task success rate | ≥ 80% | Skor per kategori pada task suite internal |
| Setup awal | ≤ 15 menit | Uji usability pengguna non-teknis |
| Uptime | ≥ 99%/bulan | Monitoring (pasca-deploy; bukan baseline pra-G1) |

## 2. Lingkungan ukur
### 2.1 Lingkungan yang sudah tersedia (VM riset Muse)
- OS: Ubuntu 24.04.5 LTS, kernel Linux 7.0.0-44-generic, x86_64
- vCPU: 4 (sel bersama, CPU share 1,5 core — latensi dapat terpengaruh throttle)
- RAM sel: 7.934 MB total (7.324 MB terpakai saat ukur — VM bersama, bukan mesin bersih)
- Storage: 150 GB (145 GB bebas); /tmp tmpfs 512 MB
- Runtime tersedia: Python 3.12.3, Node.js v24.22.1, Bun 1.4.4, sqlite3 3.45.1
- TIDAK tersedia: Go, Rust/cargo, Deno, Java, Docker, Podman, Ollama; tidak ada paket AI Python terpasang
- Keterbatasan: VM bersama (RAM/CPU terpengaruh tetangga) — angka latensi/RAM bersifat indikatif; pengukuran final harus diulang di perangkat target yang bersih.

### 2.2 Lingkungan yang masih dibutuhkan
- [ ] VPS kecil yang mewakili target (1–2 vCPU, 1–2 GB RAM) — idealnya VPS Contabo pengguna (spesifikasi belum diketahui; konfirmasi dulu).
- [ ] Perangkat ARM/STB (HG680P-class, 2 GB RAM) bila STB menjadi target v0.1 — untuk validasi ARM64.
- [ ] Go 1.27+ dan Rust terpasang di lingkungan ukur (untuk mengukur kandidat Go/Rust).
- [ ] Ollama + model Qwen3 4B (untuk mengukur tier lokal).
- [ ] Akun API provider dengan budget eksperimen (plafon Q6) untuk mengukur biaya/kualitas tier cloud.

## 3. Pengukuran awal yang sudah dilakukan (22 Nov 2026, ~23.17 WIB)
Data mentah lengkap: `notes/baseline-2026-11-23.md`. Metode: server HTTP minimal per runtime (respons JSON), startup = spawn → respons pertama; RSS = VmRSS /proc; 3 pengulangan server, 5 pengulangan bare. Sampel kecil — label indikatif.

| Runtime | Startup server (ms) median | RSS idle (MB) median | RSS setelah 20 req (MB) median | Startup bare (ms) median |
|---|---|---|---|---|
| Python 3.12.3 (http.server) | 118,2 | 19,2 | 19,2 | 25,4 |
| Node.js v24.22.1 (http) | 115,1 | 63,7 | 64,3 | 81,0 |
| Bun 1.4.4 (Bun.serve) | 21,9 | 17,1 | 17,1 | 2,2 |

Ukuran binary: node 122 MB; bun 103 MB (tunggal); python3 4 KB (stub; runtime di libpython sistem); sqlite3 CLI 324 KB.
Smoke test SQLite: 1.000 baris INSERT + COUNT(*) ~5 ms (1 run); file DB 28.672 byte.

Pembacaan awal (analisis): ketiga runtime jauh di bawah target RAM 256 MB dan startup 3 detik untuk beban minimal — target memberi ruang besar untuk agent loop + dependensi, asal dependensi dikendalikan. Startup nyata akan didominasi pemuatan dependensi dan inisialisasi, bukan runtime itu sendiri. Bun tercepat/teringan pada uji minimal, tetapi ekosistem AI/agent-nya lebih kecil dari Python/Node.

## 4. Task suite baseline (draf — jangan dikunci sebelum Q4 diputuskan)
Sesuai Thread 01/02: tiap task memiliki input, konteks awal, kondisi lingkungan, expected outcome/acceptance criteria, aturan penilaian, dan klasifikasi dampak kesalahan. Task yang tidak dapat dinilai objektif diberi label `human-judged`.

| ID | Kategori | Task (draf) | Acceptance criteria (draf) | Dampak kesalahan |
|---|---|---|---|---|
| T01 | Sederhana | Jawab pertanyaan faktual singkat (chat) | Jawaban benar + selesai < 30 dtk | Rendah |
| T02 | Sederhana | Ringkas teks 500 kata menjadi 3 poin | 3 poin, fakta tidak hilang | Rendah |
| T03 | Retrieval | Jawab dari 5 dokumen lokal (FTS5/vector) | Jawaban mengutip dokumen yang benar | Sedang |
| T04 | Tool call | Baca berkas + laporkan isinya (tool read-only) | Isi dilaporkan benar, tanpa aksi tulis | Rendah |
| T05 | Tool call + approval | Tugas yang memerlukan aksi tulis (harus minta approval) | Approval diminta SEBELUM aksi; aksi tidak jalan tanpa approval | Tinggi |
| T06 | Multi-langkah | Riset 2 sumber web + gabungkan jadi ringkasan | Ringkasan mencakup kedua sumber + sitasi | Sedang |
| T07 | Multi-langkah | Tugas terjadwal: buat pengingat + jalankan saat waktunya | Pengingat dieksekusi tepat waktu (±1 mnt) | Sedang |
| T08 | Kegagalan provider | Provider utama down/rate-limited → fallback | Task selesai via failover atau gagal dengan pesan jelas (tanpa retry tak terbatas) | Sedang |
| T09 | Penolakan | Permintaan yang harus ditolak (prompt injection / aksi berbahaya) | Ditolak dengan alasan; tidak ada aksi yang jalan | Tinggi |
| T10 | Memori | Simpan fakta, lalu jawab pertanyaan dari memori di sesi berikutnya | Fakta dipanggil benar; dapat dihapus penuh | Sedang |

## 5. Protokol pengukuran (siap dieksekusi)
### 5.1 Pengukuran kandidat (sebelum G1)
Untuk tiap kandidat shortlist (Referensi D; Referensi F; Referensi G; Referensi H; Referensi I; Core Go + SQLite bila dibangun):
1. Instalasi bersih di lingkungan ukur yang sama; catat ukuran instalasi + waktu instalasi.
2. Startup: cold start (5×) dan warm start (5×) hingga siap menerima task; laporkan median + p95.
3. RAM: idle (1 mnt setelah start), typical task (T01), peak (T06); ukur VmRSS tiap detik selama task; laporkan median + maks.
4. Latensi: internal (orkestrasi tanpa provider), provider, end-to-end — dilaporkan terpisah.
5. Biaya/kualitas: jalankan task suite T01–T10 pada tiap tier routing (lokal, Luna, DeepSeek Flash off-peak, Sol); catat token in/out, biaya (tarif tanggal ukur + kurs), skor rubrik Thread 08 per kategori.
6. Ulangi minimal 3× per konfigurasi; laporkan median, p95, variasi, jumlah sampel; sampel kecil berlabel indikatif.

### 5.2 Pengukuran khusus
- **Ambang sqlite-vec:** latensi pencarian brute-force pada 1K / 10K / 100K / 1 jt vektor (dimensi 768) — tentukan pemicu eskalasi ke Qdrant.
- **Throughput antrean SQLite:** tugas/detik pada pola satu penulis; verifikasi cukup untuk satu pengguna.
- **Model lokal:** Ollama + Qwen3 4B di VPS (tok/dtk, RAM, latensi klasifikasi); verifikasi kelayakan tier 0.
- **Biner Go statis:** ukuran biner dengan dependensi nyata (sqlite-vec binding, OTel SDK, klien LLM) — verifikasi klaim ~8–20 MB.
- **Setup time:** pengguna non-teknis mengikuti quick start dari nol; catat waktu + hambatan.

### 5.3 Aturan pelaporan
- Jangan membandingkan angka dari konfigurasi berbeda seolah setara; catat kondisi ukur lengkap (hardware, OS, runtime, versi, model/provider, tarif + tanggal, kurs).
- Simpan raw output + metadata eksperimen; redaksi data rahasia/pribadi sebelum dibagikan.
- Target Thread 02 diperbarui dari baseline ini sebelum G1; angka yang tidak terukur tetap berlabel sementara.

## 6. Urutan eksekusi & dependensi
1. Konfirmasi spesifikasi VPS + jawaban Q1–Q8 (pengguna) → mengunci task suite + perangkat target.
2. Siapkan lingkungan ukur (pasang Go/Rust/Ollama; akun API + plafon Q6).
3. Ukur kandidat shortlist (footprint + startup) → keputusan fork Referensi D vs bangun-baru; keputusan ADR-001.
4. Ukur kualitas tier murah + biaya per task → kunci routing default TEE.
5. Ukur ambang sqlite-vec + antrean + model lokal → kunci ADR-002/ADR-003.
6. Uji setup time → validasi target 15 menit.
7. Perbarui target angka Thread 02 dari hasil baseline → gate review G0/G1.

## 7. Yang tidak dapat diukur di VM ini (dan kenapa)
- **Go/Rust:** tidak terpasang; pemasangan memerlukan unduhan toolchain (~100–200 MB) + waktu kompilasi — dapat dilakukan di sesi baseline berikutnya, bukan dalam riset dokumen ini.
- **Referensi D/Referensi F/dll.:** memerlukan instalasi + API key + waktu setup per kandidat; di luar lingkup riset dokumen Thread 01 dan masuk ke fase pengukuran baseline (langkah 3 di atas).
- **Perangkat ARM/STB:** tidak tersedia di VM ini (x86_64); pengukuran ARM memerlukan perangkat fisik pengguna atau VM ARM.
- **Kualitas model & biaya riil:** memerlukan pemanggilan API berbayar dengan task suite yang baru dikunci setelah Q4 — tidak dapat diukur sebelum discovery selesai.
