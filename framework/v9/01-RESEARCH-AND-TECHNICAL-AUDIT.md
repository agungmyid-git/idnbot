# Thread 01 — Research & Technical Audit
Versi 9.0 — 23 November 2026. Perubahan v9: D-015 (open source) mengonfirmasi asumsi "distribusi publik mungkin" yang dipakai evaluasi lisensi kandidat — rekomendasi lisensi tidak berubah; discovery Q1–Q4, Q7–Q8 dikonfirmasi pemilik; G0/G1 kini PASS penuh.

## Mandat
Menyediakan dasar berbukti untuk keputusan produk, stack, arsitektur, dan strategi IDNBot.

## Area riset
1. Kebutuhan pengguna, use case, dan definisi terukur ultralight/supersmart/effortless.
2. Audit Referensi A, Referensi B, Referensi E, Referensi C, Referensi D, serta alternatif relevan: arsitektur, agent loop, tools, memory, scheduler, multi-agent, API/UI, keamanan, lisensi, komunitas, resource, token, biaya.
3. Evaluasi model/provider: kualitas, harga, latency, context, tool calling, structured output, multimodal, rate limit, privasi, stabilitas.
4. Evaluasi framework, bahasa, database, queue, observability, packaging, dan infrastruktur.
5. REA (Research, Evaluation & Adaptation): pantau perkembangan, temukan kandidat, deduplikasi, nilai relevansi/risiko/biaya/lisensi, benchmark di sandbox, bandingkan baseline, hasilkan rekomendasi. **Rancangan pipeline REA dibuat di sini, lalu dimiliki Thread 07 setelah G1.**
6. Continuous improvement: pembelajaran skill dan penyempurnaan workflow melalui eksperimen terisolasi, versioning, review, approval, dan rollback.

## Checklist audit & matriks kandidat
Setiap kandidat (framework/bot/model/provider) dinilai dengan checklist yang sama agar dapat dibandingkan. Matriks pembanding memuat kolom: versi/commit yang diuji, tanggal rilis terakhir, lisensi tepat dan kewajiban distribusinya, dependensi kritis, metode instalasi, kemampuan offline, jalur upgrade, status keamanan, bukti primer, kondisi eksperimen, dan keputusan.
- Arsitektur & agent loop; tools & skill system; memory/context; scheduler; multi-agent.
- API/UI yang tersedia; keamanan & permission model.
- Lisensi (dan kompatibilitasnya dengan ketiga opsi lisensi IDNBot — lihat Thread 00).
- Komunitas & pemeliharaan (rilis terakhir, jumlah kontributor, isu terbuka).
- Resource footprint (RAM/CPU idle & peak, ukuran instalasi) — ukur bila memungkinkan.
- Token & biaya (pola pemakaian token per task sejenis, bila dapat diukur).
- Kematangan & risiko (status proyek, dependensi kritis, riwayat insiden keamanan).
- Rekomendasi: **build** (buat sendiri) / **reuse** (pakai apa adanya) / **integrate** (adaptasi) / **reject** (tolak, beserta alasan).

## Jenis bukti & standar label klaim
Untuk setiap temuan, bedakan jenis buktinya:
- **Dokumentasi vendor:** menyatakan fitur/kapabilitas, bukan bukti performa independen.
- **Hasil eksperimen IDNBot:** pengukuran langsung dengan konfigurasi dan dataset tercatat.
- **Sumber komunitas/sekunder:** petunjuk untuk investigasi, bukan bukti final.
- **Analisis tim:** interpretasi atau rekomendasi, harus diberi label sebagai analisis.

Setiap klaim memakai satu label:
- **Terverifikasi:** sumber primer (dokumentasi resmi, repository, release notes) + tanggal akses + kutipan/lokasi bukti.
- **Parsial:** sebagian aspek terverifikasi; bagian yang belum jelas disebut eksplisit.
- **Tidak tersedia:** sudah dicari di sumber primer dan tidak ditemukan; catat apa yang dicari dan di mana.
- **Belum terverifikasi:** klaim dari sumber sekunder (artikel, utas, video) yang belum dicek ke sumber primer.
- Klaim tanpa label dianggap belum terverifikasi. Klaim harga/lisensi selalu dicantumkan tanggalnya karena cepat berubah.

## Protokol pengukuran baseline
Thread 01 mengukur baseline yang memvalidasi (atau mengoreksi) target angka sementara di Thread 02. Sebelum mengukur, tetapkan dan catat:
1. Perangkat/VM, vCPU, RAM, storage, OS, arsitektur CPU, runtime dan versi.
2. Konfigurasi proses yang dihitung (Core saja atau Core + API + dashboard + database).
3. Model/provider dan wilayah endpoint.
4. Dataset task, prompt, tool, jumlah pengulangan, warm/cold start.
5. Definisi awal/akhir latency dan apakah waktu provider dihitung (latensi internal, provider, dan end-to-end dilaporkan terpisah — lihat Thread 02).
6. Metode pengukuran RAM/CPU dan cara menghitung task berhasil.
7. Biaya berdasarkan tarif provider pada tanggal pengukuran, kurs, pajak/biaya lain bila relevan.

Aturan pelaporan:
- Laporkan median dan p95, jumlah sampel, serta variasi hasil; untuk sampel kecil, beri label indikatif.
- Jangan membandingkan angka dari konfigurasi yang berbeda seolah-olah setara.
- Laporan baseline berisi angka mentah + kondisi ukur + keterbatasan. Target angka Thread 02 diperbarui dari baseline ini sebelum G1; angka yang tidak terukur tetap berlabel sementara.

### Baseline task suite
Pilih task yang mewakili use case hasil discovery (Q4). Minimal mencakup: task sederhana, retrieval, tool call, task multi-langkah, kegagalan provider, dan task yang harus ditolak/menunggu approval. Jangan mengunci jumlah task sebelum use case Q4 diputuskan.

### Aturan pembandingan yang adil
- Pisahkan hasil yang berasal dari dokumentasi/vendor benchmark dan hasil pengukuran IDNBot sendiri. Jangan menggabungkan keduanya dalam satu kolom tanpa label.
- Untuk perbandingan model/provider, samakan task, prompt, tool, batas output, konfigurasi sampling bila tersedia, dan kondisi jaringan; catat bila penyamaan tidak mungkin.
- Laporkan biaya berdasarkan tarif yang berlaku pada tanggal uji dan volume token aktual; tandai estimasi, diskon, free tier, dan biaya tersembunyi secara terpisah.
- Simpan raw output dan metadata eksperimen. Redaksi data rahasia/pribadi sebelum artefak dibagikan.
- Kandidat tidak boleh direkomendasikan hanya karena skor rata-rata tinggi jika hard gate keamanan, privasi, lisensi, atau provenance belum lulus.

## Metode
Gunakan dokumentasi primer, repository, release notes, dan pengujian yang dapat diulang. Tandai tiap klaim: terverifikasi, parsial, tidak tersedia, atau belum terverifikasi. Catat tanggal dan sumber.

## Source registry
Semua sumber riset dicatat dalam registry dengan format: `ID | sumber | jenis (dok/repo/rilis/benchmark) | tanggal akses | klaim yang didukung | label verifikasi`. Registry ini menjadi rujukan Thread 07 untuk pemantauan berkelanjutan.

## Serah terima ke Thread 07
Paket handover REA harus berisi: source registry; daftar sumber yang boleh dipantau; kriteria relevansi; rubrik awal; benchmark baseline; batas legal/lisensi; dan daftar kandidat tertunda. Thread 01 tidak menjadi pemilik pipeline REA setelah G1.

## Hasil riset Thread 01 (SELESAI — 22 November 2026)
Riset dijalankan 22 Nov 2026 dalam 4 trek paralel (framework agen; platform bot; model/provider; stack pendukung) dengan sumber primer dan label verifikasi per klaim. Artefak: `research-thread01/` — `LAPORAN-RISET.md`, `MATRIKS-KANDIDAT.md`, `EVALUASI-MODEL-PROVIDER.md`, `PETA-GAP.md`, `SOURCE-REGISTRY.md` (200 sumber: A01–A42, B01–B42, C01–C40, D01–D74, K01–K02; hitungan terverifikasi, tanpa duplikat), `DISCOVERY-DRAF-PROVISIONAL.md`, `RENCANA-BASELINE.md`, plus catatan trek mentah di `notes/`.

Temuan utama (ringkasan; detail dan label bukti ada di laporan):
- **Tidak ada kandidat yang memenuhi keempat syarat sekaligus** (Core ≤256 MB, provider-agnostic, tanpa lock-in lisensi/platform, permission ketat). Arah: **Core tipis build-sendiri** mengikuti pola Referensi A (satu proses, satu biner, SQLite in-process).
- **Referensi A: REJECT sebagai basis kode** — lisensi FSL-1.1-ALv2 melarang produk pesaing (IDNBot adalah pesaing); jadikan benchmark arsitektur. Komponen MIT-nya (wa-bridge, skill) bebas dipakai.
- **Referensi D (pengembang Referensi D, MIT, ~50.270 bintang): INTEGRATE → BUILD (v8).** Kandidat fork/adaptasi utama pada laporan, bersyarat pengukuran footprint langsung. Pengukuran 23 Nov 2026: gateway 0.4.2 startup median 4.238 ms (**melewati target ≤3 dtk**) dan RSS idle 159–172 MB (~65% plafon). Keputusan: **fork utuh ditolak; Core tipis Go dibangun sendiri**; Referensi D dipakai sebagai referensi perilaku dan pola (ADR-001). Rentang benchmark sekunder 160–178 MB kini TERVERIFIKASI langsung.
- **Referensi B / Referensi E / Referensi C:** adopsi pola saja (approval model kedua, format `SKILL.md`, governance fail-closed); tolak sebagai basis (footprint, keamanan, arsitektur enterprise).
- **Framework:** Referensi F/Referensi G (Python) dan Referensi H (TS) integrate bila Core memakai bahasa itu; Referensi N resmi diarsipkan; Referensi O/Referensi P ditolak untuk Core; Referensi Q, Referensi R (EOL 31 Agu 2026), Referensi S, Referensi T, Referensi U ditolak sebagai core (berat/lisensi/sunset).
- **Model/harga (tarif resmi, 22 Nov 2026):** lantai harga $0,10/1 jt token input (GPT-6 Luna, Gemini 2.5 Flash-Lite, Claude Haiku 5.5); flagship $8/$40. Rp500/task longgar untuk chat kecil (Rp7–8) tetapi ketat untuk task agen besar — hanya tier 0–2 yang lolos. Routing 5 tier diusulkan (lokal Ollama+Qwen3 4B → Luna → DeepSeek Flash off-peak → Sol/Sonnet → flagship terbatas). DeepSeek: jangan kirim data sensitif (disimpan di Tiongkok, training default, tanpa ZDR — belum terverifikasi, analisis sekunder mengutip dok resmi).
- **Stack pendukung v0.1:** Go 1.27 + SQLite (WAL) + sqlite-vec + antrean SQLite in-Core + systemd timer + log JSON/journald + OTel SDK + biner statis + systemd. PostgreSQL 19 + pgvector, Qdrant, NATS, Prometheus/Grafana sebagai eskalasi. Redis (RSAL/SSPL/AGPL), Chroma, Zep, Sentry self-hosted ditolak.
- **Pengukuran awal di VM riset** (server HTTP minimal, 22 Nov 2026): Python startup 118 ms / RSS 19,2 MB; Node 115 ms / 63,7 MB; Bun 22 ms / 17,1 MB — ketiganya jauh di bawah target 256 MB / 3 detik. **Go terukur 23 Nov 2026** (lihat "Baseline lanjutan" di bawah): startup 8 ms / RSS 5,7 MB — tercepat dan teringan dari keempat runtime. Rust belum diukur.
- **Sisa terbuka:** kualitas tier murah; biaya per task pada task suite; pengukuran di VPS target + ARM/STB. Footprint Referensi D SUDAH terukur; spesifikasi VPS target SUDAH diputuskan (D-011); Q6 SUDAH diputuskan (D-014); Q1–Q4, Q7–Q8 SUDAH dikonfirmasi pemilik (23 Nov 2026); lisensi SUDAH diputuskan open source (D-015) — asumsi "distribusi publik mungkin" kini keputusan, rekomendasi lisensi kandidat tidak berubah.

### Koreksi v7 atas laporan riset (K-01–K-05)
Laporan riset diaudit sebelum diintegrasikan; koreksi berikut dicatat dan berlaku:
- **K-01 — Referensi A 64 MB adalah lantai startup, bukan RAM kerja.** Laporan menulis "lantai RAM 64 MB terukur" dan "idle 1 agen ~65–75 MB". Verifikasi tambahan (lockergnome.com, mengutip dok resmi Referensi A): 64 MB diukur sebagai batas startup — cold start pertama di bawah batas memakan 9–68 detik, dan dokumentasi vendor sendiri menyatakan "Do not deploy at the floor." Benchmark arsitektur tetap valid; framing diperbaiki: 64 MB membuktikan lantai startup yang rendah, bukan rekomendasi RAM kerja.
- **K-02 — Asumsi platform Contabo dihapus.** Draf discovery memakai VPS Contabo karena itu VPS yang sudah dipakai pemilik — bukan karena evaluasi. Pemilik menolak asumsi itu (22 Nov 2026, 23.38 WIB) dan memilih VPSHosting.id. Platform kini diputuskan di D-011; seluruh referensi Contabo sebagai platform target tidak berlaku.
- **K-03 — Angka plafon Rp150.000/bln ditarik.** Angka itu dikarang tim riset sebagai "usulan" Q6 dan ditolak pemilik proyek. Per D-012, Q6 kembali OPEN; angka anggaran tidak boleh dikarang — pemilik menetapkan sendiri dibantu worksheet T11.
- **K-04 — Versi Referensi D: v0.4.2** (dirilis 21 Nov 2026), bukan v0.4.1 seperti tertulis di laporan. Koreksi minor; rekomendasi INTEGRATE tidak berubah.
- **K-05 — Harga flagship perlu verifikasi ulang.** Laporan menulis GPT-6.2 Astra $8/$40; memo independen 28 Okt 2026 mencatat GPT-6 Astra $10/$50. Selisih dapat berasal dari perbedaan versi (6 vs 6.2) atau perubahan tarif — tarif wajib diverifikasi ulang pada tanggal baseline, sesuai protokol pengukuran thread ini.

### Audit ekosistem agen Go (v7 — menutup kesenjangan riset)
Laporan riset meninggalkan ketegangan terbuka: trek framework merekomendasikan library Python/TS, trek stack merekomendasikan Go sebagai Core — keduanya tidak dapat dipakai in-process bersamaan, dan ekosistem agen Go belum diaudit. Audit ini menutup kesenjangan itu (sumber sekunder, 22 Nov 2026; verifikasi primer sebelum adopsi):
- **Referensi F** (reff, MIT, 9.200–9.700 bintang): port Referensi F; 10+ provider, RAG penuh, agen ReAct. Sinyal pemeliharaan BERTENTANGAN — DZone (data Sep 2026) menyebut praktis tak terawat (rilis terakhir v0.1.14 Okt 2025, commit terakhir 11 Jan 2026, 243 isu/174 PR terbuka, provider Gemini di atas SDK yang dukungannya berakhir 30 Nov 2025, streaming rusak); Model Moot (dicek 22 Nov 2026) mencatat rilis v0.1.15 (5 Okt 2026) dan perubahan repo 11 Nov 2026. Pemeliharaan dinilai lambat; verifikasi ulang sebelum adopsi apa pun. 170+ dependensi transitif — terberat di kelasnya. **Keputusan: REJECT untuk Core ultralight** (bobot dependensi + risiko pemeliharaan).
- **Eino** (CloudWeGo/ByteDance, Apache-2.0, 11.100–13.100 bintang, v0.9.20): framework LLM Go dengan bintang terbanyak; komponen + graph; roadmap 2026 mencakup DeepAgent (planning + sub-agent). Kandidat bila Core butuh graph/multi-agent; catatan: vendor tunggal ByteDance.
- **Google ADK Go** (v2.4.0): paling lengkap (multi-agent, MCP, protokol A2A); condong Google Cloud — evaluasi lock-in sebelum adopsi.
- **Genkit Go / Firebase** (v1.13.1): RAG/prototyping, Gemini-first.
- **GoAI SDK** (2026, komunitas): ~2 dependensi inti (vs 170+ Referensi F); 22–25+ provider; MCP client; security-first; terinspirasi Referensi H. **Fallback pertama** bila Core butuh library — verifikasi kematangan di baseline karena proyek baru (2026).
- **Lainnya (pantau via REA):** tRPC-Agent-Go (v1.11.2), OpenAI Agents Go (NLPOdyssey), Jetify AI SDK, Anyi, Agent SDK Go.
- **Kesimpulan:** ketegangan terselesaikan ke arah Go tanpa framework berat — **ADR-001 diusulkan (D-013)**: agent loop ditulis langsung di atas klien HTTP OpenAI-compatible; library hanya bila terbukti perlu, dengan tangga fallback GoAI SDK → Eino. Lihat Thread 03. **v8: ADR-001 DIKUNCI (D-013 Berlaku)** setelah baseline 23 Nov 2026 (di bawah).

### Baseline lanjutan (v8 — 23 November 2026, diukur langsung oleh Muse)
- **Go 1.27.4** (sha256 terverifikasi, go.dev): server HTTP minimal (stdlib, biner statis) startup median 8 ms (3 run: 51/8/8), RSS idle 5,7 MB, RSS setelah 20 request 6,0 MB, biner 8,2 MB; startup bare 3 ms. SQLite modernc (pure Go): 1000 INSERT + COUNT ~82 ms, RSS 6,5 MB, biner 9,9 MB — ~16x lebih lambat dari sqlite3 C milik Python (~5 ms), masih dapat diterima untuk beban IDNBot. Catatan: `research-thread01/notes/baseline-go-r11-2026-11-23.md`.
- **Referensi D 0.4.2** (PyPI, venv Python 3.12): gateway startup median 4.238 ms (3 run: 6.063/4.238/3.844) — **melewati target ≤3 dtk**; RSS idle 159–172 MB (proses tunggal, tanpa anak proses). Diukur dengan konfigurasi default tanpa provider/channel aktif; beban nyata dapat menaikkan angka. Catatan: `research-thread01/notes/baseline-refd-2026-11-23.md`.
- **R-11 TERTUTUP:** FAQ vpshosting.id/vps (23 Nov 2026) — akses publik via port forwarding (SSH + 40 port bebas); IPv4 dedicated add-on +Rp20.000/bln. Diputuskan mulai tanpa add-on (ADR-005). Detail tambahan terverifikasi: KVM/Proxmox, nested virt, RAM ECC tetap, NVMe ±500K IOPS 4K, port 1 Gbps bersama, DC Tier 3 Jakarta, snapshot, 9 distro Linux (Ubuntu 24.04 LTS tersedia), upgrade/downgrade tanpa instal ulang.
- **Tarif Vikey.ai terverifikasi** (vikey.ai, 23 Nov 2026; D-014): endpoint OpenAI-compatible api.vikey.ai/v1, 39 model, satu API key, QRIS dari Rp10.000. Terra Rp5.400 masuk/Rp36.000 keluar per 1 jt token; Luna Rp1.080 masuk; Sonnet 5.5 Rp18.000 masuk; Sol Rp10.800 masuk; Astra Rp72.000 masuk. Token Plan Rp100.000/30 hari (satu model id `vikey/plan`, kuota fair-use tidak dipublikasikan) tidak dipilih sebagai jalur utama. Risiko reseller dicatat (R-13); mitigasi: fallback direct.

## Deliverables
Laporan riset; matriks pembanding; peta gap; evaluasi model/provider; rekomendasi build/reuse/integrate/reject; rancangan REA; kebijakan self-improvement; risiko/asumsi; masukan untuk Thread 02–03; laporan baseline + source registry; paket handover REA. Deliverables riset (kecuali laporan baseline pengukuran langsung, yang masih berjalan) tersedia di `research-thread01/` — lihat "Hasil riset Thread 01" di atas.

## Kriteria selesai
Semua area utama memiliki bukti atau label ketidakpastian; rekomendasi memiliki alasan dan trade-off; hasil cukup untuk menyusun PRD dan arsitektur. Tidak membangun produksi di thread ini.
