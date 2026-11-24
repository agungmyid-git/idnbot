# EVALUASI MODEL / PROVIDER — Thread 01 IDNBot
Tanggal riset: 22–23 November 2026 (WIB)
Tarif = USD per 1 juta token, tier Standard, per tanggal yang tercantum di tiap baris.
Legenda: ✅ terverifikasi (halaman harga/dok resmi dibuka langsung atau via cuplikan resmi) · 🔶 belum terverifikasi (sekunder/agregator) · ❓ tidak tersedia.
PERINGATAN: tarif berubah cepat — kenaikan Gemini sudah terjadwal 1 Des 2026 dan 1 Jan 2027. Verifikasi ulang tarif sebelum komitmen anggaran apa pun. REA (Thread 07) memantau halaman harga resmi mingguan.

## 1. Tabel tarif & kapabilitas (ringkasan)
Tabel lengkap (34 baris) ada di `notes/c-model-provider.md` §6. Di bawah ini baris yang relevan untuk keputusan routing.

| Provider / Model | Input | Output | Cache read | Konteks | Tool calling | Structured output | Privasi training (API) | ZDR |
|---|---|---|---|---|---|---|---|---|
| OpenAI GPT-6 Luna ✅ | $0,10 | $0,50 | $0,01 | 1,05M | ✅ | ✅ | Tidak (default) 🔶 | Ya, via approval 🔶 |
| OpenAI GPT-6.1 Terra ✅ | $1,00 | $5,00 | $0,05 | 1,05M | ✅* | ✅* | Tidak (default) 🔶 | Ya, via approval 🔶 |
| OpenAI GPT-6.2 Sol ✅ | $2,00 | $10,00 | $0,10 | ❓ | ✅* | ✅* | Tidak (default) 🔶 | Ya, via approval 🔶 |
| OpenAI GPT-6.2 Astra ✅ | $8,00 | $40,00 | $0,40 | 1,05M | ✅ | ✅ | Tidak (default) 🔶 | Ya, via approval 🔶 |
| Anthropic Haiku 5.5 ✅ | $0,10† | $0,50† | $0,01 | 1M | ✅ | Via tool 🔶 | Tidak (default) 🔶 | Ya, via sales 🔶 |
| Anthropic Sonnet 5.5 ✅ | $2,00 | $10,00 | $0,10 | 1M | ✅ | Via tool 🔶 | Tidak (default) 🔶 | Ya, via sales 🔶 |
| Anthropic Opus 5.5 ✅ | $4,00 | $20,00 | $0,20 | 1M | ✅ | Via tool 🔶 | Tidak (default) 🔶 | Ya, via sales 🔶 |
| Anthropic Fable 5.2 ✅ | $8,00 | $40,00 | $0,20 | 1M | ✅ | Via tool 🔶 | Tidak (default) 🔶 | **Tidak untuk Fable/Mitos** 🔶 |
| Google Gemini 2.5 Flash-Lite ✅ | $0,10 | $0,40 | $0,01 | ❓ | ✅ 🔶 | ✅ 🔶 | Tidak (paid) ✅; **Ya (free tier)** ✅ | Kondisional 🔶 |
| Google Gemini 4 Hydrogen ✅ | $1,50 | $7,50 | $0,075 | 1M | ✅ 🔶 | ✅ 🔶 | Tidak (paid) ✅ | Kondisional 🔶 |
| Google Gemini 4 Carbon ✅ | $2→$4‡ | $10→$20‡ | $0,10→$0,20 | 1M | ✅ 🔶 | ✅ 🔶 | Tidak (paid) ✅ | Kondisional 🔶 |
| Google Gemini 4 Neon ✅ | $3,00 | $15,00 | $0,15 | 1M | ✅ 🔶 | ✅ 🔶 | Tidak (paid) ✅ | Kondisional 🔶 |
| DeepSeek Flash ✅ | $0,15–$0,30¶ | $0,60–$1,20¶ | $0,003–$0,006 | 1M | ✅ | ✅ (JSON) | **Ya, default (opt-out)** 🔶 | **Tidak ada** 🔶 |
| DeepSeek V4 Pro ✅ | $0,66–$1,32¶ | $1,98–$3,96¶ | $0,022–$0,044 | 1M | ✅ | ✅ (JSON) | **Ya, default (opt-out)** 🔶 | **Tidak ada** 🔶 |
| Qwen4-Max ✅ | $1,50 | $4,50 | $0,075 | 1M | ✅ 🔶 | ✅ (JSON Schema) 🔶 | ❓ | ❓ |
| Mistral Small 4 ✅ | $0,15 | $0,60 | $0,015 | 128K/256K⚠ | ✅ 🔶 | ✅ 🔶 | ❓ | ❓ |
| Mistral Large 4 ✅ | $0,70 | $2,10 | $0,07 | 1M 🔶 | ✅ 🔶 | ✅ 🔶 | ❓ | ❓ |
| Ministral 3 3B ✅ | $0,10 | $0,10 | $0,01 | 256K 🔶 | ❓ | ❓ | ❓ | ❓ |
| xAI Grok 4.7 🔶 | $2,00 | $6,00 | $0,50 | 500K | ✅ 🔶 | ❓ | ❓ | ❓ |
| Meta Llama 4 Scout (Together) 🔶 | $0,08 | $0,30 | — | 10M | Tergantung host | Tergantung host | Tergantung host | Tergantung host |
| gpt-oss-120b (Groq/Together) 🔶 | $0,15 | $0,60 | $0,075 | 131K | ✅ 🔶 | ✅ 🔶 | Tergantung host | Tergantung host |

† Haiku 5.5: tarif prompt ≤100K; di atas 100K menjadi $0,50/$2,50.
‡ Carbon/Argon: tarif hingga 30 Nov 2026 → tarif mulai 1 Des 2026.
¶ DeepSeek: off-peak – peak (peak = 08.00–11.00 & 13.00–17.00 WIB, Senin–Jumat).
⚠ Konflik antar-sumber (lihat trek c §4). \* Kemampuan keluarga GPT-6 umumnya; halaman model per model tidak semuanya dibuka — parsial.

**Jebakan tarif yang wajib ditangani engine:** prompt >272K di OpenAI (2×), prompt >200K di xAI (2× seluruh request), prompt >100K di Haiku 5.5 (5×), prompt >200K di Gemini Pro (2×), thinking token yang ditagih sebagai output (khususnya Gemini — contoh terukur: 30.842 thinking token vs 5.449 token jawaban pada satu task uji, sumber sekunder).

## 2. Kualitas (benchmark independen)
Satu-satunya benchmark independen komparatif terkini yang ditemukan: **Artificial Analysis Intelligence Index v5.0.1** (komposit 9 evaluasi). **[Belum terverifikasi — sekunder mengutip AA, 17–22 Nov 2026.]**

| Peringkat | Model (setting) | Skor |
|---|---|---|
| 1 | Claude Fable 5.2 (max) | 64,6 |
| 2 | GPT-6.2 Astra (max) | 62,1 |
| 3 | Gemini 4 Neon (xhigh) | 61,4 |
| 4 | Gemini 4 Carbon (high) | 60,0 |
| 5 | Claude Opus 5.5 (max) | 59,1 |
| 6 | GPT-6.2 Sol (max) | 57,3 |
| 8 | Claude Sonnet 5.5 (max) | 55 |
| 10 | Gemini 4 Hydrogen (xhigh) | 53,9 |
| 11 | GPT-6.1 Terra (max) | 51,3 |
| — | Qwen4-Max | 43 |

**Tidak ada skor AA untuk model murah** (Luna, Haiku 5.5, Flash-Lite, DeepSeek Flash, Small 4) di sumber yang dibaca — kualitas tier murah harus diukur sendiri (baseline + quality guardrail). **[Tidak tersedia.]**
Pelajaran routing (analisis): selisih skor flagship vs menengah hanya ~5–13 poin, tetapi selisih biaya per task mencapai 5–25×. Setting effort penting (Fable 5.2 `medium` 56 dengan $3,80/task vs `max` 65 dengan $26,54/task — sekunder). Engine sebaiknya mengatur effort/level penalaran, bukan hanya memilih model.

## 3. Privasi & retensi data
- **OpenAI / Anthropic / Google (tier berbayar):** data API tidak dipakai untuk training secara default; ZDR tersedia via approval/sales (Fable/Mitos dikecualikan dari ZDR). **[Belum terverifikasi — analisis sekunder mengutip dok resmi.]**
- **Google tier gratis:** konten dipakai untuk meningkatkan produk. **[Terverifikasi — halaman harga resmi.]** Jangan pakai tier gratis untuk data pengguna.
- **DeepSeek:** data disimpan di Tiongkok; input/output dipakai untuk training secara default (opt-out); tanpa opsi ZDR; insiden Jan 2025 & Apr 2025. **[Belum terverifikasi — analisis sekunder mengutip dok resmi.]** Jangan kirim data sensitif ke DeepSeek.
- **Qwen, Mistral, xAI, Cohere, host Llama:** kebijakan privasi belum ditelaah. **[Tidak tersedia.]** Baca sebelum data sensitif mengalir ke provider tersebut.
- **Anthropic:** tokenizer menghitung ~30% token lebih banyak — biaya efektif lebih tinggi dari tarif nominal. **[Belum terverifikasi.]**

## 4. Inferensi lokal
| Runtime | Keputusan | Catatan |
|---|---|---|
| Ollama | **Reuse** (runtime lokal default) | Aturan kasar 0,6 GB/B parameter (sekunder); VPS 8 GB cukup untuk model 3–4B (±8–20 tok/dtk, sekunder) |
| llama.cpp | **Reuse (cadangan)** | Footprint minimal; dipakai bila Ollama terlalu berat |
| LM Studio | **Reject (untuk server)** | Aplikasi desktop; tidak cocok untuk deployment headless |
| Inferensi lokal di STB | **Reject** | STB HG680P: S905X quad Cortex-A53, 2 GB RAM, 8 GB eMMC (belum terverifikasi — makalah/spesifikasi/komunitas); tidak layak untuk LLM agen |

Spesifikasi VPS Contabo pengguna belum diketahui — wajib dikonfirmasi sebelum memilih ukuran model lokal.

## 5. Rekomendasi routing Token Efficiency Engine
**[Seluruh bagian ini adalah ANALISIS — rekomendasi tim riset, bukan fakta vendor.]**

| Tier | Model utama | Cadangan / failover | Dipakai untuk | Biaya/task A* |
|---|---|---|---|---|
| **0 — Lokal** | Ollama + Qwen3 4B (atau Llama 3.2 3B) di VPS | llama.cpp + Qwen3 1,7B | Klasifikasi intent, routing awal, ekstraksi sederhana, redaksi PII sebelum ke cloud, tugas offline | ~Rp0 marjinal |
| **1 — Murah (default)** | **GPT-6 Luna** $0,10/$0,50 | Gemini 2.5 Flash-Lite; Claude Haiku 5.5 | Chat umum, ringkasan, draf, ekstraksi, tool call sederhana | Rp7–8 |
| **2 — Menengah** | **DeepSeek Flash** (off-peak $0,15/$0,60) | Mistral Large 4; GPT-6.1 Terra; Gemini 3.8 Flash | Coding ringan, penalaran multi-langkah, RAG, agen multi-tool | Rp11–82 |
| **3 — Kuat (eskalasi standar)** | **GPT-6.2 Sol** $2/$10 | Claude Sonnet 5.5; Gemini 4 Neon | Tugas sulit, coding kompleks, verifikasi tier 1–2 | Rp165–247 |
| **4 — Flagship (terbatas)** | **Claude Fable 5.2** / **GPT-6.2 Astra** $8/$40 | Claude Opus 5.5 $4/$20 | Hanya tugas kritis; wajib budget cap / persetujuan | Rp329–659 |

\*Task A = 2.000 token in / 500 token out; kurs asumsi Rp18.300/USD (lihat §6).

Aturan routing yang disarankan:
1. Klasifikasi dulu, lokal dulu. Data sensitif (PII, kredensial, dokumen pribadi) tidak pernah ke DeepSeek API atau tier gratis mana pun.
2. Default = tier 1. Mayoritas task personal tidak butuh penalaran berat.
3. Eskalasi berbasis guardrail: output tier 1 gagal validasi → naik satu tier, maks 2 eskalasi per task; eskalasi ke tier 4 butuh persetujuan/anggaran.
4. Atur effort, bukan hanya model: turunkan reasoning effort untuk task mudah.
5. Manfaatkan prompt caching (hemat 90–98% tarif input di sebagian besar provider).
6. Jadwalkan batch di off-peak DeepSeek (di luar 08.00–11.00 & 13.00–17.00 WIB) dan/atau Batch API 50% (OpenAI, Anthropic, Google).
7. Failover via agregator: OpenRouter (fee 5,5%) sebagai cadangan; Groq sebagai cadangan latensi.
8. Budget cap per task & per hari. Task agen besar (20K in) hanya boleh memakai tier 0–2, atau anggaran khusus.

Keputusan per provider (analisis): OpenAI/Anthropic/Google **Integrate** (jalur utama); DeepSeek **Integrate terbatas** (non-sensitif, off-peak); Qwen/Mistral **Integrate**; Llama via host **Integrate opsional**; xAI Grok & Cohere **Reject (untuk saat ini)**; OpenRouter **Integrate (failover)**; Groq **Integrate (latensi)**; Together **Integrate (opsional)**.

## 6. Estimasi biaya per task
**[ESTIMASI — perhitungan transparan dari tarif di atas. Bukan tagihan aktual.]**
Asumsi: kurs **Rp18.300/USD** (pembulatan kurs tengah ±Rp18.290, 22 Nov 2026); Skenario A = 2.000 in / 500 out; Skenario B = 20.000 in / 2.000 out; tanpa cache, tanpa thinking token, tanpa tool fee, tanpa pajak. Estimasi ini adalah **batas bawah** untuk model reasoning. Target: ≤Rp500/task (≈ $0,0273).

| Model | Skenario A (Rp) | Skenario B (Rp) | Lolos A / B |
|---|---|---|---|
| Qwen3.7 Flash <32K 🔶 | Rp2,29 | Rp15,74 | ✅ / ✅ |
| Ministral 3 3B ✅ | Rp4,58 | Rp40,26 | ✅ / ✅ |
| Gemini 2.5 Flash-Lite ✅ | Rp7,32 | Rp51,24 | ✅ / ✅ |
| GPT-6 Luna ✅ | Rp8,23 | Rp54,90 | ✅ / ✅ |
| Claude Haiku 5.5 ✅ | Rp8,23 | Rp54,90 | ✅ / ✅ |
| DeepSeek Flash off-peak ✅ | Rp10,98 | Rp76,86 | ✅ / ✅ |
| Mistral Small 4 ✅ | Rp10,98 | Rp76,86 | ✅ / ✅ |
| DeepSeek Flash peak ✅ | Rp21,96 | Rp153,72 | ✅ / ✅ |
| Mistral Large 3 🔶 | Rp32,02 | Rp237,90 | ✅ / ✅ |
| DeepSeek V4 Pro off-peak ✅ | Rp42,27 | Rp314,03 | ✅ / ✅ |
| Mistral Large 4 ✅ | Rp44,84 | Rp333,06 | ✅ / ✅ |
| Gemini 3.8 Flash ✅ | Rp61,76 | Rp411,75 | ✅ / ✅ |
| GPT-6.1 Terra ✅ | Rp82,35 | Rp549,00 | ✅ / ❌ |
| Qwen4-Max ✅ | Rp96,08 | Rp713,70 | ✅ / ❌ |
| Gemini 4 Hydrogen ✅ | Rp123,53 | Rp823,50 | ✅ / ❌ |
| GPT-6.2 Sol ✅ | Rp164,70 | Rp1.098,00 | ✅ / ❌ |
| Claude Sonnet 5.5 ✅ | Rp164,70 | Rp1.098,00 | ✅ / ❌ |
| Gemini 4 Neon ✅ | Rp247,05 | Rp1.647,00 | ✅ / ❌ |
| Claude Opus 5.5 ✅ | Rp329,40 | Rp2.196,00 | ✅ / ❌ |
| GPT-6.2 Astra ✅ | Rp658,80 | Rp4.392,00 | ❌ / ❌ |
| Claude Fable 5.2 ✅ | Rp658,80 | Rp4.392,00 | ❌ / ❌ |

Contoh perhitungan: GPT-6 Luna, skenario A: (2.000 ÷ 1.000.000 × $0,10) + (500 ÷ 1.000.000 × $0,50) = $0,00045 × Rp18.300 = **Rp8,23**.

Implikasi (analisis): dengan Rp500, pengguna mendapat ±60 task skenario A pada Luna/Haiku, atau ±9 task skenario B pada Luna. Target Rp500/task bukan penghalang untuk task kecil — hampir semua model lolos skenario A kecuali flagship $8/$40 ke atas. Target menjadi penghalang nyata pada task agen besar: hanya tier 0–2 yang lolos. Engine harus mengendalikan volume token per task (konteks, thinking, retry) sama pentingnya dengan pemilihan model. Rupiah melemah ±9% dalam 12 bulan terakhir — anggaran rupiah sebaiknya memakai buffer kurs (Rp19.000–20.000/USD untuk perencanaan).

## 7. Catatan untuk Thread 02, 03, dan 07
- **Thread 02:** pertimbangkan dua target biaya (Rp500 task standar; anggaran terpisah task kompleks/flagship).
- **Thread 03:** desain provider-agnostic wajib — OpenAI-compatible API adalah antarmuka umum (OpenAI, DeepSeek, Qwen, Mistral, Groq, Together, OpenRouter, xAI; Anthropic & Gemini punya format sendiri). Failover, budget cap, prompt caching, redaksi PII adalah komponen inti.
- **Thread 07:** pantau halaman harga resmi (prioritas), Artificial Analysis, dan pengumuman deprecation/kenaikan harga — siklus mingguan. Model yang perlu dipantau: Kimi K3/K3.1, Z.ai GLM 5.3, ERNIE, Nemotron, Cerebras/SambaNova, Muse (Meta — tanpa API publik saat ini).
- **Belum terverifikasi dan wajib verifikasi ulang:** tarif Qwen Flash tier, Mistral Large 3/Medium 3.5, seluruh tarif xAI (halaman harga resmi xAI tidak ditemukan lewat pencarian), tarif Llama per host, Cohere, OpenRouter/Groq/Together; kebijakan privasi Qwen/Mistral/xAI/Cohere/host Llama; SLA/stabilitas provider.
