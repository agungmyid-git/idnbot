# Thread 01 — Riset (c): Model / Provider & Inferensi Lokal

**Proyek:** IDNBot (My Independent Bot)
**Tanggal riset:** 23 November 2026 (akses sumber: 22 November 2026, ±23.17–23.45 WIB / 16.17–16.45 UTC)
**Penulis:** Peneliti Thread 01, trek (c)
**Status:** Draf riset untuk gerbang G0–G1. Bukan keputusan final; rekomendasi berlabel analisis.

---

## 1. Ringkasan eksekutif

- **Lanskap model berubah total sejak mandat awal ditulis.** Per 23 November 2026, flagship yang hidup adalah GPT-6.2 Astra (OpenAI), Claude Fable 5.2 (Anthropic), Gemini 4 Carbon/Neon (Google), DeepSeek V4.1, Qwen4-Max (Alibaba), Mistral Large 4, dan Grok 4.7 (xAI — dokumenasinya kini bermerek "SpaceXAI"). Model GPT-5.x dan GPT-4o mini sudah dalam jalur deprecation. [Belum terverifikasi — sekunder]
- **Harga lantai baru: $0,10/1 jt token input.** Tiga provider besar kini punya model $0,10 in / $0,40–0,50 out: Gemini 2.5 Flash-Lite ($0,10/$0,40), GPT-6 Luna ($0,10/$0,50), Claude Haiku 5.5 ($0,10/$0,50 untuk prompt ≤100K). [Terverifikasi — halaman harga resmi masing-masing, dibuka langsung 22 Nov 2026]
- **Target ≤Rp500/task berhasil SANGAT longgar untuk task kecil, ketat untuk task agen besar.** Task chat 2.000 in / 500 out hanya Rp7–11 dengan model murah, tapi Rp659 dengan flagship $8/$40. Task agen 20.000 in / 2.000 out menembus Rp500 pada semua model menengah ke atas (GPT-6.2 Sol / Sonnet 5.5 = Rp1.098). Implikasi: Token Efficiency Engine wajib membatasi eskalasi, bukan sekadar memilih model murah. [Estimasi — lihat §8]
- **Kualitas puncak (benchmark independen):** Artificial Analysis Intelligence Index v5.0.1 (22 Nov 2026): Claude Fable 5.2 64,6; GPT-6.2 Astra 62,1; Gemini 4 Neon 61,4; Gemini 4 Carbon 60,0; Claude Opus 5.5 59,1; GPT-6.2 Sol 57,3. [Belum terverifikasi — sumber sekunder mengutip Artificial Analysis]
- **Privasi adalah pembeda nyata, bukan kosmetik.** OpenAI, Anthropic, dan Google (tier berbayar) tidak memakai data API untuk training secara default dan menawarkan Zero Data Retention (perlu persetujuan). DeepSeek menyimpan data di Tiongkok dan memakai input/output untuk training secara default (opt-out via email/toggle). Tier gratis Gemini memakai konten untuk meningkatkan produk. [Parsial — kebijakan DeepSeek & Google terverifikasi via halaman resmi/kutipan kebijakan; ZDR dari sumber sekunder yang mengutip dok resmi]
- **Inferensi lokal layak untuk tier terbawah, bukan untuk menggantikan cloud.** VPS CPU 8 GB RAM dapat menjalankan model 3B–4B (Qwen3, Llama 3.2, Gemma) pada ~8–20 tok/detik; STB bekas IndiHome (2 GB RAM, ARM Cortex-A53) praktis tidak layak menjalankan LLM agen — paling banter model <1B yang sangat lambat. [Parsial — spesifikasi hardware terverifikasi sekunder; kecepatan dari sumber sekunder; kelayakan STB adalah analisis]
- **Rekomendasi routing (analisis):** Lokal (Ollama, model 1–4B) untuk klasifikasi/routing/ekstraksi privat → GPT-6 Luna / Gemini 2.5 Flash-Lite / Haiku 5.5 sebagai default murah → DeepSeek Flash (off-peak) / Mistral Large 4 / GPT-6.1 Terra sebagai menengah → GPT-6.2 Sol / Sonnet 5.5 sebagai eskalasi standar, dengan flagship $8/$40 hanya atas persetujuan/anggaran eksplisit.

---

## 2. Metode & label bukti

Mengikuti standar label Thread 01 (v6):

| Label | Arti |
|---|---|
| **Terverifikasi** | Sumber primer (halaman harga/dokumentasi resmi, repo) + tanggal akses + lokasi bukti. Dibedakan: "dibuka langsung" (halaman dibuka dengan browser.open pada riset ini) vs "via cuplikan" (isi halaman resmi yang tampil di hasil pencarian). |
| **Parsial** | Sebagian aspek terverifikasi; sisanya disebut eksplisit. |
| **Tidak tersedia** | Sudah dicari di sumber primer/sekunder dan tidak ditemukan; dicatat apa yang dicari dan di mana. |
| **Belum terverifikasi** | Klaim dari sumber sekunder (artikel, agregator harga) yang belum dicek ke sumber primer. |
| **Analisis** | Interpretasi/rekomendasi tim riset, bukan fakta. |
| **Estimasi** | Angka hasil perhitungan dari tarif terverifikasi + asumsi yang dinyatakan. |

**Catatan penting tentang harga:** semua tarif adalah tarif *list* standar per 1 juta token dalam USD, tier Standard, kecuali dinyatakan lain (Batch/Flex 50% lebih murah di hampir semua provider; cache read jauh lebih murah). Harga berubah cepat — setiap tarif dicantumkan tanggalnya. Harga model yang hanya muncul di agregator sekunder diberi label belum terverifikasi meskipun konsisten di beberapa sumber.

**Kurs acuan untuk estimasi:** Rp18.300 per USD 1 (asumsi, dibulatkan dari kurs tengah ±Rp18.290 pada 22 Nov 2026; Finnhub 22 Nov 2026 16:16 UTC: 1 USD = 18.290 IDR; exchangerates.org.uk: penutupan 20 Nov 2026 = 18.288,22 IDR). Estimasi belum termasuk potensi pajak, biaya konversi, atau markup kartu bank.

---

## 3. Lanskap per 23 November 2026

Tiga pergeseran struktural yang relevan bagi IDNBot:

1. **Harga flagship turun, harga lantai runtuh.** Flagship kini $8/$40 (GPT-6.2 Astra, Fable 5.2) — lebih murah dari $10/$50 generasi sebelumnya — sementara model murah mencapai $0,10/$0,40. Selisih flagship vs model murah mencapai ~100x pada input. Ini membuat routing berdasarkan kompleksitas jauh lebih menguntungkan daripada satu-model-untuk-semua. [Analisis atas tarif terverifikasi]
2. **Konteks 1M token menjadi standar flagship.** GPT-6, Claude 5.x, Gemini 4, DeepSeek V4, dan Qwen4-Max semuanya menawarkan konteks ~1 juta token. [Terverifikasi — halaman resmi masing-masing]
3. **Jadwal kenaikan harga Gemini sudah diumumkan.** Gemini 4 Carbon/Argon naik dari $2/$10 menjadi $4/$20 mulai 1 Desember 2026; Gemini 3.x Flash naik 2x mulai 1 Januari 2027 ($0,75/$3,75 → $1,50/$7,50). Anggaran yang memakai harga November akan kedaluwarsa dalam hitungan hari. [Terverifikasi — halaman harga resmi Google, dibuka langsung 22 Nov 2026]
4. **Deprecation berjalan.** GPT-4o mini deprecated, shutdown 14 Januari 2027 (pengganti: gpt-6-luna); GPT-5-mini deprecated, shutdown 11 Desember 2026 (pengganti: gpt-6.1-terra). [Belum terverifikasi — llmlearner.com mengutip halaman harga resmi OpenAI, diverifikasi 13 Nov 2026] Fine-tuning OpenAI ditutup untuk pengguna baru. [Terverifikasi — halaman harga resmi OpenAI]

---

## 4. Evaluasi provider

### 4.1 OpenAI

**Model saat ini (per halaman harga resmi, dibuka langsung 22 Nov 2026):**

| Model | Input /1M | Output /1M | Cached input /1M | Konteks | Catatan |
|---|---|---|---|---|---|
| gpt-6.2-astra (flagship) | $8,00 | $40,00 | $0,40 | 1.050.000* | *konteks dari halaman model via cuplikan |
| gpt-6-astra | $10,00 | $50,00 | $1,00 | 1.050.000 | [Terverifikasi — halaman model, cuplikan] |
| gpt-6.2-sol | $2,00 | $10,00 | $0,10 | tidak tersedia | — |
| gpt-6.1-sol | $2,00 | $10,00 | $0,10 | 500K default di Codex/ChatGPT Work* | *cuplikan halaman model |
| gpt-6.1-terra | $1,00 | $5,00 | $0,05 | 1.050.000 | [Terverifikasi — halaman model, via cuplikan] |
| gpt-6-luna (termurah) | $0,10 | $0,50 | $0,01 | 1.050.000 | Max output 128K [Terverifikasi — halaman model dibuka langsung] |
| gpt-5-nano | $0,05 | $0,40 | $0,005 | 272K–400K (konflik antar-sumber) | [Belum terverifikasi — agregator] |
| gpt-4o-mini | $0,15 | $0,60 | $0,075 | 128K | Deprecated, shutdown 14 Jan 2027 [Belum terverifikasi] |
| gpt-5-mini | $0,25 | $2,00 | $0,025 | 272K–400K (konflik) | Deprecated, shutdown 11 Des 2026 [Belum terverifikasi] |

- **Kualitas:** GPT-6.2 Astra (max) 62,1 dan GPT-6.2 Sol (max) 57,3 pada Artificial Analysis Intelligence Index v5.0.1 (22 Nov 2026); GPT-6.1 Terra (max) 51,3. [Belum terverifikasi — sekunder mengutip AA] Skor Luna tidak tersedia di sumber yang dibaca. [Tidak tersedia — dicari di ringkasan AA 17–22 Nov 2026, tidak ditemukan]
- **Latency/kecepatan:** output speed terukur AA (via sekunder): GPT-6.2 Astra 57 tok/dtk, GPT-6.2 Sol 77, GPT-6.1 Sol 66, GPT-6.1 Terra 92, GPT-6 Astra 57. [Belum terverifikasi] OpenRouter mengukur latensi p50 GPT-6 Astra 1,83–2,70 dtk dan throughput 45–47 tok/dtk. [Belum terverifikasi]
- **Tool calling / structured output:** Didukung (Function calling: Supported; Structured outputs: Supported — halaman model gpt-6-luna). Responses API mendukung web search, file search, code interpreter, hosted shell, computer use, MCP. [Terverifikasi — halaman model dibuka langsung] Catatan: Chat Completions mendukung function calling hanya bila `reasoning_effort` = `none` pada Luna; Responses API adalah jalur utama untuk tools. [Terverifikasi — halaman model Luna]
- **Multimodal:** Luna: teks in/out, gambar input saja; audio/video tidak didukung. [Terverifikasi — halaman model Luna]
- **Rate limit (Luna):** Tier Build 5.000 RPM / 2.000.000 TPM; Launch 10.000 RPM / 10.000.000 TPM; Grow 30.000 RPM / 180.000.000 TPM; Free tidak didukung. [Terverifikasi — halaman model Luna] Untuk Sol: Build 5.000 RPM / 1.000.000 TPM. [Terverifikasi — via cuplikan halaman model]
- **Biaya tersembunyi:** prompt >272K token dikenai 2x tarif input/cache dan 1,5x output untuk seluruh request; cache write 1,25x tarif input (30 mnt) / 2,5x (12 jam); pemrosesan regional +10%; Fast mode 2x; Batch/Flex 50%; background request (2 jam/8 jam) diskon 30%/40% untuk model GPT-6.2/6.1 Terra/Luna; web search $10/1.000 panggilan + token konten. [Terverifikasi — halaman harga resmi]
- **Privasi & retensi:** Data API tidak dipakai untuk training sejak 1 Maret 2023 kecuali opt-in; log abuse monitoring disimpan hingga 30 hari; Zero Data Retention dan Modified Abuse Monitoring tersedia bagi pelanggan yang disetujui (via tim sales). [Belum terverifikasi — sumber sekunder (onvo.ai, greyscript.ai, vorplabs.com) mengutip dokumentasi resmi OpenAI, dicek Nov 2026] EU data residency tersedia (Standard, Fast, Flex, Batch) dengan premi 10%. [Terverifikasi — halaman model Luna]
- **Ketersediaan/stabilitas:** Tidak ada SLA publik yang dikutip dalam sumber yang dibaca. [Tidak tersedia — tidak dicari ke halaman status; perlu dicek Thread 03]
- **Wilayah endpoint:** pemrosesan regional (data residency) tersedia; detail region tidak dirinci di halaman yang dibuka. [Parsial]

### 4.2 Anthropic (Claude)

**Model saat ini (per dokumentasi harga resmi, dibuka langsung 22 Nov 2026):**

| Model | Input /1M | Output /1M | Cache read /1M | Konteks |
|---|---|---|---|---|
| Claude Fable 5.2 (flagship) | $8,00 | $40,00 | $0,20 | 1M |
| Claude Mythos 5.2 (ketersediaan terbatas) | $8,00 | $40,00 | $0,20 | 1M* |
| Claude Opus 5.5 | $4,00 | $20,00 | $0,20 | 1M |
| Claude Sonnet 5.5 | $2,00 | $10,00 | $0,10 | 1M |
| Claude Haiku 5.5 (prompt ≤100K) | $0,10 | $0,50 | $0,01 | 1M |
| Claude Haiku 5.5 (prompt >100K) | $0,50 | $2,50 | $0,05 | 1M |
| Claude Fable 5.1 / Mythos 5.1 | $10,00 | $50,00 | $0,25 | 1M |
| Claude Opus 5 / 4.8 / 4.7 / 4.6 / 4.5 | $5,00 | $25,00 | $0,50 | 1M (4.5: ≤200K tier lama) |
| Claude Sonnet 5 | $2,00 | $10,00 | $0,20 | 1M |
| Claude Sonnet 4.6 / 4.5 / 4 | $3,00 | $15,00 | $0,30 | 1M |
| Claude Haiku 4.5 (legacy) | $1,00 | $5,00 | $0,10 | 200K |

*Konteks Mythos 5.2 tidak dinyatakan eksplisit di halaman harga; 1M adalah konteks keluarga 5.x. [Parsial]

- **Kualitas:** Fable 5.2 (max) 64,6 — tertinggi di AA Intelligence Index v5.0.1 (22 Nov 2026); Opus 5.5 (max) 59,1; Fable 5.1 (xhigh) 50. Sonnet 5.5 (max) 55 (per 17 Nov 2026). [Belum terverifikasi — sekunder mengutip AA] Skor Haiku 5.5 tidak tersedia. [Tidak tersedia]
- **Latency/kecepatan:** output speed terukur AA (via sekunder): Fable 5.2 89 tok/dtk, Opus 5.5 96, Fable 5.1 58. [Belum terverifikasi] Fast mode (Fable 5.2, Opus 5.5, Opus 5) menjanjikan hingga 2,5x output tok/dtk dengan harga 2x ($16/$80 untuk Fable 5.2; $8/$40 untuk Opus 5.5). [Terverifikasi — dok harga resmi]
- **Tool calling / structured output:** Tool use (function calling) didukung penuh: client tools (skema JSON Schema, `tool_choice`, parallel tool calls, streaming) dan server tools (web_search, web_fetch, code_execution, MCP connector). [Terverifikasi — dok resmi platform.claude.com, via cuplikan] Structured output dapat dipaksa lewat tool dengan skema (pola umum); tidak ada endpoint structured-output khusus yang diverifikasi di riset ini. [Parsial]
- **Multimodal:** Model Claude mendukung input gambar (diketahui umum); tidak diverifikasi dari halaman yang dibuka pada riset ini. [Tidak tersedia — tidak dibuka halaman model per model]
- **Rate limit:** Tidak tercantum di halaman harga yang dibuka. [Tidak tersedia — dicari di halaman harga resmi, tidak ada; perlu dicek dok rate limit]
- **Biaya tersembunyi:** Tokenizer Claude 4.7+ menghasilkan ~30% lebih banyak token untuk teks yang sama dibanding tokenizer lama — biaya efektif per teks naik ~30% meski tarif per token sama. [Terverifikasi — dok harga resmi] `inference_geo: "us"` menambah pengali 1,1x. Batch API diskon 50%. Cache write 5 mnt 1,25x, 1 jam 2x tarif input. [Terverifikasi — dok harga resmi]
- **Privasi & retensi:** Data API tidak dipakai untuk training tanpa izin eksplisit; input/output API dihapus dalam 30 hari; konten yang ditandai (flagged) disimpan hingga 2 tahun; ZDR tersedia lewat tim sales per organisasi — tetapi model Fable 5 dan Mythos 5 ("Covered Models") mewajibkan retensi 30 hari dan dikecualikan dari ZDR. [Belum terverifikasi — sekunder mengutip dok resmi Anthropic, dicek Jul–Nov 2026] Inferensi "us" atau "global" saja di API sendiri; region EU lewat Bedrock/Google Cloud/Foundry. [Belum terverifikasi]
- **Catatan harga:** Fable 5.2 ($8/$40) lebih murah dari Fable 5.1 ($10/$50) sekaligus lebih kuat — generasi baru menurunkan harga flagship. Opus 5.5 ($4/$20) juga turun dari Opus 5 ($5/$25). [Terverifikasi — dok harga resmi]

### 4.3 Google (Gemini)

**Model saat ini (per halaman harga resmi, dibuka langsung 22 Nov 2026):**

| Model | Input /1M | Output /1M | Cached input /1M | Free tier | Konteks |
|---|---|---|---|---|---|
| Gemini 4 Carbon (flagship reasoning) | $2,00 → $4,00 mulai 1 Des 2026 | $10,00 → $20,00 | $0,10 → $0,20 | Tidak | 1M |
| Gemini 4 Argon | $2,00 → $4,00 mulai 1 Des 2026 | $10,00 → $20,00 | $0,10 → $0,20 | Tidak | 1M* |
| Gemini 4 Neon | $3,00 | $15,00 | $0,15 | Tidak | 1M |
| Gemini 4 Hydrogen | $1,50 | $7,50 | $0,075 | Ya | 1M |
| Gemini 3.8 Flash | $0,75 → $1,50 mulai 1 Jan 2027 | $3,75 → $7,50 | $0,075 → $0,15 | Ya | tidak tersedia |
| Gemini 3.5 Flash-Lite | $0,30 | $2,50 | $0,03 | Ya* | tidak tersedia |
| Gemini 3.1 Flash-Lite | $0,25 | $1,50 | $0,025 | Ya* | tidak tersedia |
| Gemini 2.5 Flash | $0,30 (teks) | $2,50 | $0,03 | Ya* | tidak tersedia |
| Gemini 2.5 Flash-Lite | $0,10 (teks/gambar/video); $0,30 audio | $0,40 | $0,01 | Ya | tidak tersedia |
| Gemini 3.1 Pro Preview | $2,00 (≤200K) / $4,00 (>200K) | $12,00 / $18,00 | $0,20 / $0,40 | tidak tersedia | tidak tersedia |
| Gemini 2.5 Pro | $1,25 (≤200K) / $2,50 (>200K) | $10,00 / $15,00 | $0,125 | tidak tersedia | tidak tersedia |

Baris Carbon, Argon, Neon, Hydrogen, 2.5 Flash-Lite: [Terverifikasi — halaman harga resmi dibuka langsung]. Baris 3.8 Flash: [Terverifikasi — halaman harga resmi, via cuplikan hasil pencarian]. Baris 3.5/3.1 Flash-Lite, 2.5 Flash, 3.1 Pro, 2.5 Pro: [Belum terverifikasi — sekunder, dicek Sep–Nov 2026]. *Konteks Argon 1M dari sumber sekunder; konteks Flash/Flash-Lite tidak diverifikasi di halaman harga. *Free tier untuk 3.5/3.1 Flash-Lite & 2.5 Flash dari sumber sekunder.

- **Kualitas:** Gemini 4 Neon (xhigh) 61,4; Carbon (high) 60,0; Hydrogen (xhigh) 53,9; Argon (high) 50,4 pada AA Intelligence Index v5.0.1 (22 Nov 2026). [Belum terverifikasi — sekunder mengutip AA] Model card Neon diklaim mengungguli Claude Opus 5.5 dan GPT-6.2 Sol pada 17 dari 19 benchmark. [Belum terverifikasi — DataCamp mengutip model card]
- **Latency/kecepatan:** output speed terukur AA (via sekunder): Neon 116 tok/dtk, Carbon 80, Hydrogen 203 (tercepat di antara model frontier), Argon 103. [Belum terverifikasi]
- **Tool calling / structured output:** Function calling (deklarasi fungsi JSON Schema/OpenAPI subset, mode AUTO/ANY/NONE, paralel, maks 512 deklarasi/request) dan structured output (JSON Schema subset, constrained decoding) didukung; Interactions API (GA Juni 2026) adalah jalur yang direkomendasikan Google, `generateContent` kini legacy. [Belum terverifikasi — sekunder (Medium, federicocalo.dev, neurals.ca) mengutip dok Google, Okt–Nov 2026]
- **Multimodal:** Gemini 4: teks, gambar, video, audio (model-dependent); 2.5 Flash-Lite: input teks/gambar/video/audio. [Parsial — tarif per modalitas terverifikasi di halaman harga; kapabilitas per model tidak dibuka satu per satu]
- **Rate limit:** Tidak tercantum di halaman harga yang dibuka; free tier memiliki batas harian (mis. grounding 500 RPD free tier Flash-Lite). [Parsial — detail rate limit per model tidak tersedia di sumber yang dibuka]
- **Biaya tersembunyi:** Output price *termasuk thinking tokens* — model reasoning menagih token berpikir sebagai output. Grounding with Google Search: 5.000 request gratis/bulan (berbagi antar model Gemini 3+), lalu $14/1.000 request, cap harian 1.500. Batch/Flex 50% lebih murah; Priority 1,8x. Tier Contributor (undangan saja): setengah harga Standard tetapi konten dipakai untuk meningkatkan produk. [Terverifikasi — halaman harga resmi]
- **Privasi & retensi:** Tier berbayar: konten TIDAK dipakai untuk meningkatkan produk. Tier gratis: konten DIPAKAI untuk meningkatkan produk (dan dapat ditinjau manusia). [Terverifikasi — halaman harga resmi] ZDR bukan satu tombol: dicapai dengan menonaktifkan caching, `store=false` di Interactions API, dll.; grounding Search/Maps tetap menyimpan data 30 hari meski ZDR. [Belum terverifikasi — sekunder mengutip dok Google, Nov 2026]
- **Catatan:** Kenaikan harga terjadwal (1 Des 2026 dan 1 Jan 2027) membuat Gemini 4 Carbon/Argon dan Flash 3.x lebih mahal mulai bulan depan; Hydrogen dan Neon tidak memiliki kenaikan terjadwal yang tercantum. [Terverifikasi — halaman harga resmi]

### 4.4 Meta (Llama)

Meta **tidak menjalankan API berbayar sendiri** — tidak ada tarif per token dari Meta; yang dibayar adalah host pihak ketiga (AWS Bedrock, Together AI, Fireworks, OpenRouter, Google Vertex, DigitalOcean) atau infrastruktur self-host. [Belum terverifikasi — token-calculators.com, Nov 2026]

| Model | Input /1M | Output /1M | Konteks | Host & tanggal cek |
|---|---|---|---|---|
| Llama 4 Scout | $0,08 | $0,30 | 10M | Together AI [Belum terverifikasi — aicostcheck, Mei 2026] |
| Llama 4 Scout | $0,17 | $0,66 | 10M | AWS Bedrock us-east-1, 28 Agu 2026 [Belum terverifikasi] |
| Llama 4 Scout | $0,11 | $0,32 | 1,25M* | FastInfra, 22 Nov 2026 [Belum terverifikasi] |
| Llama 4 Maverick | $0,27 | $0,85 | 1M | Together AI [Belum terverifikasi — aicostcheck] |
| Llama 4 Maverick | $0,24 | $0,97 | 1M | AWS Bedrock, 28 Agu 2026 [Belum terverifikasi] |
| Llama 4 Maverick | $0,35 | $1,00 | 524K* | OpenRouter, 20–21 Nov 2026 [Belum terverifikasi] |
| Llama 3.3 70B Instruct | $0,72–$0,88 | $0,72–$0,88 | 128K–131K | Bedrock / Together [Belum terverifikasi] |
| Llama 3.1 8B Instruct | $0,05–$0,18 | $0,08–$0,18 | 128K | Groq / Together [Belum terverifikasi] |

*Konteks Maverick 524K (OpenRouter) vs 1M (Bedrock/Together) dan Scout 1,25M (FastInfra) vs 10M (Bedrock/Together) berbeda antar-host — konteks efektif tergantung host. [Parsial — konflik antar-sumber sekunder]

- **Arsitektur:** Llama 4 Scout/Maverick adalah MoE multimodal (17B parameter aktif; Scout 16 experts, Maverick 128 experts); Llama 3.3 70B dense. [Belum terverifikasi — sekunder]
- **Kualitas:** Tidak ada skor AA v5.0.1 untuk Llama 4 di sumber yang dibaca. [Tidak tersedia — dicari di ringkasan AA 17–22 Nov 2026]
- **Tool calling / structured output:** Tergantung host; Together/Fireworks mendukung tools & `response_format` (OpenAI-compatible). [Belum terverifikasi — vynaris.com, Nov 2026]
- **Multimodal:** Llama 4 native teks + gambar (+ video menurut sebagian sumber). [Belum terverifikasi]
- **Lisensi bobot:** Llama Community License (bukan Apache 2.0; ada ketentuan penggunaan yang dapat diterima & kewajiban bagi yang mendistribusikan). [Belum terverifikasi — token-calculators.com] Perlu review Thread 00 sebelum distribusi. Llama 4 Behemoth masih preview, belum tersedia umum & belum ada harga. [Belum terverifikasi]
- **Privasi:** Tergantung host; self-host = data tidak keluar dari infrastruktur sendiri. [Analisis]
- **Relevansi IDNBot:** Llama 4 Scout adalah kandidat kuat untuk tugas konteks-sangat-panjang yang murah (10M konteks, $0,08 in via Together — bila tarif Mei 2026 itu masih berlaku; perlu verifikasi ulang). Maverick adalah opsi menengah open-weight yang murah. [Analisis + belum terverifikasi]

### 4.5 DeepSeek

**Model (per dok API resmi, dibuka langsung 22 Nov 2026):**

| Model | Input cache-miss /1M | Input cache-hit /1M | Output /1M | Konteks | Max output | Batas konkurensi |
|---|---|---|---|---|---|---|
| deepseek-flash (V4.1-Flash-1017) off-peak | $0,15 | $0,003 | $0,60 | 1M | 384K | 2.500 |
| deepseek-flash peak | $0,30 | $0,006 | $1,20 | 1M | 384K | 2.500 |
| deepseek-v4-pro (V4-Pro-0813) off-peak | $0,66 | $0,022 | $1,98 | 1M | 384K | 500 |
| deepseek-v4-pro peak | $1,32 | $0,044 | $3,96 | 1M | 384K | 500 |

[Terverifikasi — api-docs.deepseek.com/quick_start/pricing, dibuka langsung 22 Nov 2026]

- **Jam peak (WIB):** Peak = 01.00–04.00 dan 06.00–10.00 UTC, Senin–Jumat (kecuali hari libur Tiongkok) = **08.00–11.00 dan 13.00–17.00 WIB**. Semua jam lain — termasuk seluruh akhir pekan — off-peak (setengah harga). Peak hanya ±35 dari 168 jam/minggu (±21%). [Terverifikasi — dok resmi; konversi WIB adalah perhitungan]
- **Kualitas:** Skor AA v5.0.1 untuk V4 tidak tersedia di sumber yang dibaca. [Tidak tersedia] Model card V4.1-Flash-1017 (763B total parameter, bobot MIT) berisi angka vendor vs Flash lama saja — bukan peringkat antar-lab. [Belum terverifikasi — dev.to mengutip model card]
- **Latency:** Tidak ada klaim resmi kecepatan di halaman harga. [Tidak tersedia — dicari di halaman Models & Pricing]
- **Tool calling / structured output:** JSON Output ✓, Tool Calls ✓, Responses API ✓, Anthropic API (format) ✓, FIM Completion (beta, mode non-thinking saja) ✓ — keduanya. [Terverifikasi — dok resmi]
- **Multimodal:** Vision didukung Flash, TIDAK didukung V4 Pro. [Terverifikasi — dok resmi]
- **Mode thinking:** Keduanya mendukung mode non-thinking dan thinking (default); tarif sama, yang berubah adalah jumlah token yang dipakai. [Terverifikasi — dok resmi]
- **Biaya lain:** Search API & Fetch API $0,75/1.000 request sukses; sejak 18 Nov 2026 pukul 12.00 WIB, tool call search/fetch server-side tidak ditagih lagi (hasilnya masuk konteks dan ditagih sebagai token). File parsing/OCR $0,225/1.000 halaman; TTS $0,45/10.000 karakter (promo 50%); ASR $0,116/jam audio (promo 50%). [Terverifikasi — dok resmi]
- **Privasi & retensi — PERHATIAN:** Kebijakan Privasi DeepSeek (terakhir diperbarui 10 Feb 2026) menyatakan data pribadi "langsung dikumpulkan, diproses, dan disimpan di Republik Rakyat Tiongkok"; tujuan pemrosesan mencakup "melatih dan meningkatkan teknologi kami, seperti model machine learning"; retensi selama akun aktif; TIDAK ada opsi zero data retention; satu-satunya opt-out training adalah toggle akun "Improve the model for everyone" atau permintaan via email; tidak ada kontrol API khusus. [Belum terverifikasi — tiga sumber sekunder (PrivacyWatch, SUPERWISE, umatechnology.org) mengutip dokumen resmi DeepSeek secara konsisten, Okt–Nov 2026] Insiden tercatat: Jan 2025 database ClickHouse terekspos publik (Wiz Research, >1 jt baris log termasuk riwayat chat & API secret); Apr 2025 regulator Korea (PIPC) menemukan transfer data pengguna Korea ke perusahaan di Tiongkok & AS tanpa persetujuan. [Belum terverifikasi — PrivacyWatch]
- **Lisensi bobot:** V4.1 Flash open weights di pengembang Referensi J dengan lisensi MIT (763B total parameter). [Belum terverifikasi — dev.to mengutip model card] Self-host praktis tidak mungkin di VPS kecil (butuh klaster GPU).
- **Rekomendasi privasi (analisis):** DeepSeek API cocok untuk tugas non-sensitif yang sensitif biaya; JANGAN kirim data pribadi, rahasia bisnis, atau kredensial lewat DeepSeek API. Untuk data sensitif, pakai lokal atau provider no-training.

### 4.6 Qwen (Alibaba)

**Model API — Model Studio, endpoint internasional (Singapura), USD:**

| Model | Input /1M | Output /1M | Cached input /1M | Konteks |
|---|---|---|---|---|
| qwen4-max (flagship, closed weights) | $1,50 | $4,50 | $0,075 | 1M |
| qwen3.8-max | $2,00 | $6,00 | $0,25 | 1M |
| qwen3.7-max | $2,50 | $7,50 | — | 1M* |
| qwen3.5 397B | $0,60 | $3,60 | tidak diterbitkan | 128K |
| qwen3.5-plus | $0,40 ($0,50 >256K) | $2,40 ($3,00 >256K) | tidak diterbitkan | 1M |
| qwen3.5-flash | $0,10 | $0,40 | tidak diterbitkan | 1M |
| qwen3.7-flash (<32K) | $0,03 | $0,13 | — | bertingkat, maks 1M |
| qwen3.7-flash (32K–256K) | $0,10 | $0,40 | — | bertingkat |
| qwen3.7-flash (256K–1M) | $0,20 | $0,80 | — | bertingkat |
| qwen3-coder-plus (480B) | $0,65 | $3,25 | — | 1M |
| qwen3-coder-next | $0,07 | $0,30 | — | 262K |

Baris qwen4-max, qwen3.8-max, qwen3.7-max: [Terverifikasi — halaman harga resmi Model Studio, via cuplikan hasil pencarian, diakses 22 Nov 2026]. Baris lain: [Belum terverifikasi — spheron.network (Agu 2026) & qwen-ai.com (Mar 2026)].

- **Qwen4-Max:** flagship baru (preview terbatas 11 Nov 2026, diumumkan 16 Nov 2026); 2,4 triliun parameter backbone (71B aktif/token); multimodal (teks, gambar, video in; teks out); streaming, function calling, parallel tool calling, web search, JSON Schema structured output; API-only — TIDAK ada bobot self-host, fine-tuning & deployment tidak didukung. [Belum terverifikasi — dev.to mengutip Model Studio & posting peluncuran, Nov 2026] Harga "Global scope" sedikit berbeda ($1,413/$4,24). Batch 50%. [Belum terverifikasi]
- **Kualitas:** Qwen4-Max 43 pada AA Intelligence Index v5.0.1. [Belum terverifikasi — officechai.com mengutip AA, Nov 2026] Qwen3.5 27B (open weights) 42 pada AA April 2026 (versi indeks lebih lama — tidak sebanding langsung dengan v5.0.1). [Belum terverifikasi — engadget]
- **Latency:** Tidak ada klaim resmi di sumber yang dibaca. [Tidak tersedia]
- **Tool calling / structured output:** Didukung pada Qwen4-Max (lihat di atas); keluarga Qwen3 juga mendukung function calling (umum di dokumentasi). [Belum terverifikasi]
- **Wilayah endpoint:** Model Studio internasional lewat Singapura (ap-southeast-1); region lain: Beijing, Hong Kong, Tokyo, Frankfurt, Virginia. [Belum terverifikasi — spheron.network] Catatan privasi: dokumen Alibaba tidak menyatakan region mana yang menampung data akun secara default (per Agu 2026). [Belum terverifikasi]
- **Bobot terbuka:** Keluarga Qwen3 (0,6B–235B, termasuk MoE 30B-A3B & 235B-A22B) berlisensi **Apache 2.0** — izin komersial, fine-tuning, modifikasi, redistribusi tanpa ambang pengguna/pendapatan; tanpa gating di pengembang Referensi J. [Belum terverifikasi — bearplex.com & dev.co mengutip LICENSE di repo pengembang Referensi J & github.com/QwenLM/Qwen3; verifikasi langsung ke file LICENSE disarankan sebelum distribusi] Qwen3-0.6B: ~0,5 GB pada 4-bit; Qwen3-14B: ~8,9 GB pada 4-bit. [Belum terverifikasi — openmodeldrops.com, snapshot 22 Nov 2026]
- **Privasi API:** Tidak ada ringkasan kebijakan privasi Model Studio yang diverifikasi dalam riset ini. [Tidak tersedia — perlu dicek sebelum memakai API untuk data sensitif]
- **Relevansi IDNBot:** Qwen adalah satu-satunya keluarga yang kuat di KEDUA jalur: API sangat murah (Flash $0,03–$0,10 in) dan bobot terbuka Apache 2.0 yang bagus untuk inferensi lokal (0,6B–14B). [Analisis]

### 4.7 Mistral AI

**Model (per halaman harga resmi La Plateforme, dibuka langsung 22 Nov 2026):**

| Model | Input /1M | Output /1M | Cached input /1M |
|---|---|---|---|
| Mistral Large 4 (flagship terbaru, GA 5 Nov 2026) | $0,70 | $2,10 | $0,07 |
| Mistral Small 4 | $0,15 | $0,60 | $0,015 |
| Ministral 3 14B | $0,20 | $0,20 | $0,02 |
| Ministral 3 8B | $0,15 | $0,15 | $0,015 |
| Ministral 3 3B | $0,10 | $0,10 | $0,01 |
| Codestral (kode) | $0,30 | $0,90 | $0,03 |
| Mistral Embed | $0,10 | — | $0,01 |
| Codestral Embed | $0,15 | — | $0,015 |
| Mistral Moderation 2 | Gratis | Gratis | Gratis |

[Terverifikasi — mistral.ai/pricing/api, dibuka langsung 22 Nov 2026]

Model yang TIDAK muncul di halaman harga resmi yang dibuka (harga dari sumber sekunder Sep–Okt 2026, belum terverifikasi): Mistral Large 3 $0,50/$1,50 (konteks 262K, Apache 2.0, 675B total/41B aktif); Mistral Medium 3.5 $1,50/$7,50 (konteks 256K, open weights Modified MIT dengan batas pendapatan); Mistral Small 3.2 $0,08/$0,20; Mistral NeMo $0,02/$0,03; Magistral Medium $2,00/$5,00; Magistral Small $0,50/$1,50; Devstral 2 $0,40/$2,00. Catatan: halaman resmi juga mencantumkan model pihak ketiga (Z.ai GLM 5.3 Flash $0,15/$0,50; DeepSeek V4.1 Flash 1017 $0,30/$1,20 — menguatkan tarif DeepSeek peak).

- **Konteks:** Large 4: 1M (per puter.com, Okt 2026). Small 4: 128K (cloudzero) vs 256K (webdev.anilau.com) — konflik. [Belum terverifikasi / parsial]
- **Kualitas:** Skor AA v5.0.1 untuk model Mistral tidak tersedia di sumber yang dibaca. [Tidak tersedia]
- **Latency:** Tidak ada klaim resmi di sumber yang dibaca. [Tidak tersedia]
- **Tool calling / structured output:** Medium 3.5 & Large 3 diposisikan untuk agentic/coding/tool use; Small 4 untuk ekstraksi/JSON. [Belum terverifikasi — sekunder] Verifikasi ke dok Mistral belum dilakukan. [Parsial]
- **Multimodal:** Large 3 & Small 4 multimodal (teks + gambar). [Belum terverifikasi]
- **Lisensi bobot:** Large 3, Small 4, Ministral 3: Apache 2.0; Medium 3.5: Modified MIT dengan batas pendapatan. [Belum terverifikasi — datanorth.ai & whichdevtool.com, Sep 2026]
- **Program gratis:** Free plan mencakup $10/bulan kredit API (per 29 Sep 2026). [Belum terverifikasi — whichdevtool.com]
- **Privasi:** Tidak ada ringkasan kebijakan yang diverifikasi dalam riset ini. [Tidak tersedia]
- **Relevansi IDNBot:** Mistral Large 4 ($0,70/$2,10, 1M konteks) adalah flagship termurah di antara semua provider yang dievaluasi — kandidat eskalasi menengah yang sangat menarik. Small 4 ($0,15/$0,60) adalah default murah yang solid. [Analisis]

### 4.8 xAI (Grok)

Catatan: dokumentasi xAI kini bermerek "SpaceXAI"; endpoint `https://api.x.ai/v1` dan ID model `grok-*` tidak berubah. [Belum terverifikasi — iadecider.com & thefrontier.dev, Sep–Nov 2026]

| Model | Input /1M (<200K) | Cached /1M | Output /1M | ≥200K (seluruh request) | Konteks |
|---|---|---|---|---|---|
| grok-4.7 (flagship, rilis 21 Sep 2026) | $2,00 | $0,50 | $6,00 | $4,00 / $1,00 / $12,00 | 500K |
| grok-4.6 | $2,00 | $0,50 | $6,00 | $4,00 / $1,00 / $12,00 | 500K |
| grok-4.5 | $2,00 | $0,30 | $6,00 | $4,00 / $0,60 / $12,00 | 500K |
| grok-4.3 | $1,25 | $0,20 | $2,50 | $2,50 / $0,40 / $5,00 | 1M |
| grok-4.20 family | $1,25 | $0,20 | $2,50 | $2,50 / $0,40 / $5,00 | 1M |
| grok-build-0.1 (coding) | $1,00 | $0,20 | $2,00 | $2,00 / $0,40 / $4,00 | 256K |

[Belum terverifikasi — konsisten di 5+ sumber sekunder yang mengutip docs.x.ai, Sep–Nov 2026; halaman harga resmi xAI tidak dibuka langsung pada riset ini karena tidak ditemukan lewat pencarian]

- **Kualitas:** Skor AA v5.0.1 untuk Grok 4.7 tidak tersedia di sumber yang dibaca. [Tidak tersedia] xAI memublikasikan tabel benchmark peluncuran sendiri (Grok 4.7 xHigh vs GPT-5.6 Sol Max vs Fable 5.1 Max) — klaim vendor, bukan benchmark independen. [Belum terverifikasi — thefrontier.dev]
- **Latency:** Tidak ada klaim resmi kecepatan di sumber yang dibaca; varian "Fast" disebut 2x kecepatan output dengan harga 2x. [Belum terverifikasi]
- **Tool calling / structured output:** Server-side tools (Web Search, X Search, Code Execution) masing-masing $5/1.000 panggilan; File Attachments $10/1.000; Collections Search (RAG) $2,50/1.000. Function calling standar didukung (API kompatibel OpenAI/Anthropic SDK). [Belum terverifikasi — sekunder]
- **Multimodal:** Teks + gambar in, teks out. [Belum terverifikasi]
- **Rate limit:** Tier berdasarkan akumulasi belanja sejak 1 Jan 2026 (T0 $0 → T4 $5.000, tidak pernah turun). Grok 4.7: T0 150 req/dtk & 50 jt token/menit; T4 500 req/dtk & 100 jt token/menit. [Belum terverifikasi — apidog.com & creditforstartups.com]
- **Wilayah endpoint:** Region yang tercantum: us-east-1, us-west-2, us-central-1; tidak ada region EU di halaman dok yang dibaca sumber sekunder. Endpoint regional US (`us.api.x.ai`) +10% ($2,20/$6,60). Batch API: tidak didukung. [Belum terverifikasi — thefrontier.dev & computingforgeeks.com]
- **Privasi:** Tidak ada ringkasan kebijakan yang diverifikasi dalam riset ini; perlu dicatat bahwa produk konsumen Grok/X dan API adalah produk berbeda dengan aturan data berbeda. [Tidak tersedia]
- **Relevansi IDNBot:** Grok tidak menawarkan keunggulan biaya atau kualitas yang jelas bagi IDNBot dibanding pesaing; nilai tambahnya adalah akses real-time ke X dan web search — relevan hanya bila use case Q4 membutuhkan itu. [Analisis]

### 4.9 Tambahan: Cohere, OpenRouter, Groq, Together AI

**Cohere — Command A:** $2,50 in / $10,00 out per 1M; konteks 256K; 111B parameter, open weights; Command R $0,15 in (rute murah); Command A+ (rilis 20 Mei 2026, MoE 218B total/24B aktif, Apache 2.0) untuk on-prem. Throughput terukur ~58–66 tok/dtk, TTFT ~0,3–1,8 dtk. [Belum terverifikasi — spheron.network, benchleader.com, OpenRouter, Nov 2026] Command A tidak tercantum sebagai line item di halaman harga Cohere sendiri (hanya model legacy) — harga berasal dari tracker pihak ketiga. [Belum terverifikasi]

**OpenRouter (agregator):** satu kunci API untuk 600+ model dari 80+ provider; tagihan = harga list provider + **biaya platform 5,5% pada pembelian kredit (Standard), 8% (Business)**; BYOK gratis hingga $25.000 inferensi/bulan lalu 5%; model gratis dibatasi 20 req/menit & 50/hari (1.000/hari setelah membeli kredit $10). Harga contoh: gpt-oss-120b dari $0,03/$0,15 (host termurah) hingga $0,25/$0,45; Llama 4 Maverick $0,35/$1,00. [Belum terverifikasi — pandawm.com & vynaris.com, Nov 2026] Nilai utama bagi IDNBot: **failover antar-provider** dan akses model open-weight termurah tanpa banyak akun. [Analisis]

**Groq (GroqCloud, LPU):** gpt-oss-120b $0,15/$0,60 (~500 tok/dtk menurut Groq; median 72 jam AA 473,2 tok/dtk); gpt-oss-20b $0,075/$0,30 (~1.000 tok/dtk); konteks 131K. Free plan: 30 RPM, 1.000 RPD, 8K TPM, 200K TPD untuk 120b. Katalog menyusut: Llama 3.1 8B & 3.3 70B kini enterprise-only (tanpa harga publik) sejak Agu 2026; harga gpt-oss naik ~2,3x sejak Juni 2026. [Belum terverifikasi — maximem.ai, deai.org, plugsky.com; harga dicek 27 Okt–20 Nov 2026] Catatan: Groq (perusahaan chip LPU) ≠ Grok (model xAI).

**Together AI:** serverless open-weight; gpt-oss-120b $0,15/$0,60; Llama 4 Scout $0,08/$0,30 & Maverick $0,27/$0,85 (tarif Mei 2026 — perlu verifikasi ulang); Qwen3-235B-A22B FP8 $0,20/$0,60 (15 Jul 2026); DeepSeek V4.1 Flash $0,30/$1,20; Kimi K2.6 $1,20/$4,50. Mendukung tools & `response_format` (OpenAI-compatible). [Belum terverifikasi — sekunder]

**Kimi (Moonshot AI) — catatan singkat:** Kimi K3.1 Pro 46 pada AA v5.0.1; Kimi K3 $0,18 in / $11,01 out via OpenRouter (input sangat murah, output mahal); K3 membutuhkan ~600 GB–1,4 TB untuk self-host (tidak relevan untuk VPS/STB). [Belum terverifikasi — officechai.com, OpenRouter, engadget] Tidak dievaluasi mendalam karena di luar daftar wajib; kandidat REA Thread 07.

---

## 5. Inferensi lokal: Ollama, LM Studio, llama.cpp

### 5.1 Perbandingan runtime

| Aspek | Ollama | LM Studio | llama.cpp |
|---|---|---|---|
| Jenis | Daemon + CLI + HTTP API (port 11434), model dari library Ollama | Aplikasi desktop (GUI) macOS/Windows/Linux (AppImage); unduh GGUF dari pengembang Referensi J | Mesin inferensi C/C++ mentah; `llama-server` = HTTP server OpenAI-compatible |
| Instalasi | Satu skrip instalasi resmi; `ollama pull <model>`; service systemd otomatis di Linux | Unduh & jalankan aplikasi desktop | Build dari source (CMake) atau unduh binary rilis |
| Cocok untuk server headless/VPS | **Ya — pilihan utama** | Tidak ideal (aplikasi desktop; ada mode server lokal tapi bukan desain server) | **Ya — footprint minimal, kontrol penuh** |
| Overhead proses | ~100 MB | ~500 MB (GUI) | Minimal |
| Backend GPU | CUDA, ROCm, Metal, CPU | CUDA, ROCm, MLX (Apple), CPU | CUDA, ROCm, Metal, Vulkan, CPU |
| RAM sistem minimum (klaim vendor/komunitas) | 16 GB (rekomendasi umum) | 16 GB | 8 GB (CPU-only) |
| Kecepatan relatif | Baseline | Backend MLX 26–60% lebih cepat dari Ollama di Apple Silicon (klaim sekunder) | 15–25% lebih cepat dari Ollama di NVIDIA (klaim sekunder) |
| Privasi | Lokal penuh; FAQ Ollama: "Ollama runs locally. We don't see your prompts or data when you run locally." | Lokal penuh | Lokal penuh |
| Lisensi | MIT (Ollama) | Proprietary (aplikasi gratis; periksa EULA sebelum distribusi) | MIT |

[Belum terverifikasi — aifoss.dev (versi: Ollama v0.24.0, LM Studio 0.4.13, llama.cpp b9204; Mei 2026), ai-magazine.com, dellone2one.com]

### 5.2 Kebutuhan hardware per ukuran model (kuantisasi Q4)

Aturan praktis: model Q4 butuh ±0,6 GB memori per miliar parameter + overhead konteks; alokasikan ±1,2x ukuran unduhan sebagai memori bebas. [Belum terverifikasi — lumadock.com, convly.ai, ai-magazine.com; ukuran unduhan dari library Ollama, dibaca Sep 2026]

| Kelas model | Contoh (tag Ollama) | Ukuran unduh | Memori nyaman | Kecepatan CPU (sekunder) |
|---|---|---|---|---|
| <1B | gemma3:270m | 292 MB | ~2–4 GB RAM | Cepat (puluhan tok/dtk) |
| 0,6–1,7B | qwen3:0.6b (523 MB), llama3.2:1b (1,3 GB) | 0,5–1,3 GB | ~4 GB RAM | 15–30+ tok/dtk (VPS modern) |
| 3–4B | llama3.2:3b (2,0 GB), qwen3:4b (2,5 GB), gemma3:4b (3,3 GB) | 2–3,3 GB | 8 GB RAM | 8–20 tok/dtk (VPS modern) |
| 7–8B | qwen3:8b (5,2 GB), llama3.1:8b (4,9 GB) | ~5 GB | 16 GB RAM / GPU 8 GB | 3–10 tok/dtk (VPS); 6–14 tok/dtk (desktop); 2,8 tok/dtk pada VPS 4 vCPU/8 GB |
| 12–14B | gemma3:12b (8,1 GB) | ~8–9 GB | 16–32 GB RAM / VRAM 12–16 GB | 1–8 tok/dtk (CPU); lambat |
| 20B MoE | gpt-oss:20b (14 GB, MXFP4) | 14 GB | 16 GB | tidak tersedia |
| 27–32B | gemma3:27b (17 GB), qwen3:32b (~20 GB) | 17–20 GB | 32 GB RAM / VRAM 24 GB | ~3 tok/dtk (CPU, dense 32B) |
| 70B | llama3.1:70b (43 GB) | 43 GB | 64 GB RAM / VRAM 48 GB+ | ~4,4 tok/dtk (DGX Spark, klaim Ollama via engadget) |
| 120B MoE | gpt-oss:120b (65 GB) | 65 GB | 1 GPU 80 GB | tidak tersedia |

Kecepatan CPU sangat bergantung pada kecepatan RAM (dual-channel DDR4-3200 ±51 GB/s vs DDR5-6400 ±102 GB/s) dan set instruksi (AVX2/AVX-512/AMX); build tanpa AVX2 jatuh ke perhitungan skalar yang jauh lebih lambat. Model 8B yang sama terukur 2,8–14 tok/dtk tergantung mesin. [Belum terverifikasi — aihubhq.com, Okt 2026]

### 5.3 Kelayakan di infrastruktur pengguna

**STB bekas IndiHome (FiberHome HG680P / ZTE B860H):** SoC Amlogic S905X (quad-core ARM Cortex-A53 @1,5 GHz), GPU Mali-450, **RAM 2 GB DDR4**, storage 8 GB eMMC. [Belum terverifikasi — makalah UMSIDA, HWPure, GitHub ophub/amlogic-s9xxx-armbian] **Analisis:** dengan 2 GB RAM total (dikurangi OS + layanan portal keluarga yang sudah berjalan), hanya model <1B (mis. Qwen3 0,6B ±0,5 GB atau Gemma 3 270M) yang secara teoretis muat — dan itu pun dengan konteks kecil serta kecepatan yang kemungkinan hanya 1–3 tok/dtk di CPU ARM Cortex-A53 tanpa akselerasi. **STB TIDAK direkomendasikan sebagai host inferensi IDNBot**; perannya tetap sebagai server portal keluarga. Bila eksperimen lokal di STB tetap diinginkan, itu adalah eksperimen terpisah (bukan jalur produksi) dan harus diukur dulu (baseline Thread 01).

**VPS Contabo pengguna:** spesifikasi (vCPU/RAM) VPS pengguna **tidak tercatat** dalam memori proyek — perlu dicek sebelum memutuskan model lokal. [Tidak tersedia — tanyakan/cek ke pengguna atau panel Contabo] Sebagai acuan: VPS CPU 4 vCPU/8 GB RAM dapat menjalankan model 3B–4B dengan nyaman (±8–20 tok/dtk) dan 7B–8B secara lambat (±3–10 tok/dtk); VPS 16 GB membuka 7B–8B yang layak. [Belum terverifikasi — vpsshell.com, Nov 2026; aihubhq.com]

**Rekomendasi lokal (analisis):**
- Runtime: **Ollama** sebagai default (instalasi paling mudah, API HTTP stabil, update aktif); **llama.cpp** (`llama-server`) bila footprint dan kontrol maksimal dibutuhkan; **LM Studio ditolak** untuk deployment server (aplikasi desktop).
- Model lokal awal: Qwen3 1,7B/4B atau Llama 3.2 3B (tool calling didukung pada 1B/3B per library Ollama) untuk klasifikasi, routing, ekstraksi, dan redaksi PII; naik ke Qwen3 8B bila VPS 16 GB tersedia dan kualitas 4B tidak cukup (diuji lewat quality guardrail).
- Model lokal TIDAK menggantikan cloud untuk penalaran sulit; ia adalah tier 0 (gratis marjinal, privat, offline) dalam routing.

---

## 6. Tabel perbandingan lengkap

Tarif = USD per 1 juta token, tier Standard, per tanggal yang tercantum. Label per baris diringkas: ✅ = terverifikasi (primer), 🔶 = belum terverifikasi (sekunder), ❓ = tidak tersedia.

| Provider / Model | Input | Output | Cache read | Konteks | AA Index v5.0.1 | Kecepatan output | Tool calling | Structured output | Multimodal | Privasi training (API) | ZDR |
|---|---|---|---|---|---|---|---|---|---|---|---|
| OpenAI GPT-6.2 Astra ✅ | $8,00 | $40,00 | $0,40 | 1,05M | 62,1 🔶 | 57 t/s 🔶 | ✅ | ✅ | Teks+gambar* | Tidak (default) 🔶 | Ya, via approval 🔶 |
| OpenAI GPT-6 Astra ✅ | $10,00 | $50,00 | $1,00 | 1,05M | 56,9 🔶 | 57 t/s 🔶 | ✅ | ✅ | Teks+gambar* | Tidak (default) 🔶 | Ya, via approval 🔶 |
| OpenAI GPT-6.2 Sol ✅ | $2,00 | $10,00 | $0,10 | ❓ | 57,3 🔶 | 77 t/s 🔶 | ✅* | ✅* | ❓ | Tidak (default) 🔶 | Ya, via approval 🔶 |
| OpenAI GPT-6.1 Terra ✅ | $1,00 | $5,00 | $0,05 | 1,05M | 51,3 🔶 | 92 t/s 🔶 | ✅* | ✅* | ❓ | Tidak (default) 🔶 | Ya, via approval 🔶 |
| OpenAI GPT-6 Luna ✅ | $0,10 | $0,50 | $0,01 | 1,05M | ❓ | ❓ | ✅ | ✅ | Gambar in saja | Tidak (default) 🔶 | Ya, via approval 🔶 |
| OpenAI GPT-5 nano 🔶 | $0,05 | $0,40 | $0,005 | 272K–400K | ❓ | ❓ | ✅* | ✅* | ❓ | Tidak (default) 🔶 | Ya, via approval 🔶 |
| Anthropic Fable 5.2 ✅ | $8,00 | $40,00 | $0,20 | 1M | 64,6 🔶 | 89 t/s 🔶 | ✅ | Via tool 🔶 | ❓ | Tidak (default) 🔶 | **Tidak untuk Fable/Mitos** 🔶 |
| Anthropic Opus 5.5 ✅ | $4,00 | $20,00 | $0,20 | 1M | 59,1 🔶 | 96 t/s 🔶 | ✅ | Via tool 🔶 | ❓ | Tidak (default) 🔶 | Ya, via sales 🔶 |
| Anthropic Sonnet 5.5 ✅ | $2,00 | $10,00 | $0,10 | 1M | 55 🔶 | ❓ | ✅ | Via tool 🔶 | ❓ | Tidak (default) 🔶 | Ya, via sales 🔶 |
| Anthropic Haiku 5.5 ✅ | $0,10† | $0,50† | $0,01 | 1M | ❓ | ❓ | ✅ | Via tool 🔶 | ❓ | Tidak (default) 🔶 | Ya, via sales 🔶 |
| Google Gemini 4 Carbon ✅ | $2→$4‡ | $10→$20‡ | $0,10→$0,20 | 1M | 60,0 🔶 | 80 t/s 🔶 | ✅ 🔶 | ✅ 🔶 | Ya 🔶 | Tidak (paid tier) ✅ | Kondisional 🔶 |
| Google Gemini 4 Neon ✅ | $3,00 | $15,00 | $0,15 | 1M | 61,4 🔶 | 116 t/s 🔶 | ✅ 🔶 | ✅ 🔶 | Ya 🔶 | Tidak (paid tier) ✅ | Kondisional 🔶 |
| Google Gemini 4 Hydrogen ✅ | $1,50 | $7,50 | $0,075 | 1M | 53,9 🔶 | 203 t/s 🔶 | ✅ 🔶 | ✅ 🔶 | Ya 🔶 | Tidak (paid tier) ✅ | Kondisional 🔶 |
| Google Gemini 3.8 Flash ✅ | $0,75→$1,50§ | $3,75→$7,50§ | $0,075→$0,15 | ❓ | ❓ | ❓ | ✅ 🔶 | ✅ 🔶 | Ya 🔶 | Tidak (paid tier) ✅ | Kondisional 🔶 |
| Google Gemini 2.5 Flash-Lite ✅ | $0,10 | $0,40 | $0,01 | ❓ | ❓ | ❓ | ✅ 🔶 | ✅ 🔶 | Teks/gambar/video/audio | Tidak (paid tier) ✅; **Ya (free tier)** ✅ | Kondisional 🔶 |
| DeepSeek Flash ✅ | $0,15–$0,30¶ | $0,60–$1,20¶ | $0,003–$0,006 | 1M | ❓ | ❓ | ✅ | ✅ (JSON) | Vision ✅ | **Ya, default (opt-out)** 🔶 | **Tidak ada** 🔶 |
| DeepSeek V4 Pro ✅ | $0,66–$1,32¶ | $1,98–$3,96¶ | $0,022–$0,044 | 1M | ❓ | ❓ | ✅ | ✅ (JSON) | Tidak | **Ya, default (opt-out)** 🔶 | **Tidak ada** 🔶 |
| Qwen4-Max ✅ | $1,50 | $4,50 | $0,075 | 1M | 43 🔶 | ❓ | ✅ 🔶 | ✅ (JSON Schema) 🔶 | Teks/gambar/video in | ❓ | ❓ |
| Qwen3.8-Max ✅ | $2,00 | $6,00 | $0,25 | 1M | ❓ | ❓ | ✅ 🔶 | ✅ 🔶 | ❓ | ❓ | ❓ |
| Qwen3.5 Flash 🔶 | $0,10 | $0,40 | — | 1M | ❓ | ❓ | ✅ 🔶 | ✅ 🔶 | ❓ | ❓ | ❓ |
| Qwen3.7 Flash 🔶 | $0,03–$0,20 | $0,13–$0,80 | — | s.d. 1M | ❓ | ❓ | ✅ 🔶 | ✅ 🔶 | ❓ | ❓ | ❓ |
| Mistral Large 4 ✅ | $0,70 | $2,10 | $0,07 | 1M 🔶 | ❓ | ❓ | ✅ 🔶 | ✅ 🔶 | ❓ | ❓ | ❓ |
| Mistral Large 3 🔶 | $0,50 | $1,50 | $0,05 | 262K | ❓ | ❓ | ✅ 🔶 | ✅ 🔶 | Ya 🔶 | ❓ | ❓ |
| Mistral Medium 3.5 🔶 | $1,50 | $7,50 | $0,15 | 256K | ❓ | ❓ | ✅ 🔶 | ✅ 🔶 | Ya 🔶 | ❓ | ❓ |
| Mistral Small 4 ✅ | $0,15 | $0,60 | $0,015 | 128K/256K⚠ | ❓ | ❓ | ✅ 🔶 | ✅ 🔶 | Ya 🔶 | ❓ | ❓ |
| Ministral 3 3B ✅ | $0,10 | $0,10 | $0,01 | 256K 🔶 | ❓ | ❓ | ❓ | ❓ | ❓ | ❓ | ❓ |
| xAI Grok 4.7 🔶 | $2,00 | $6,00 | $0,50 | 500K | ❓ | ❓ | ✅ 🔶 | ❓ | Gambar in | ❓ | ❓ |
| xAI Grok 4.3 🔶 | $1,25 | $2,50 | $0,20 | 1M | ❓ | ❓ | ✅ 🔶 | ❓ | Gambar in | ❓ | ❓ |
| xAI Grok Build 0.1 🔶 | $1,00 | $2,00 | $0,20 | 256K | ❓ | ❓ | ✅ 🔶 | ❓ | ❓ | ❓ | ❓ |
| Meta Llama 4 Scout (Together) 🔶 | $0,08 | $0,30 | — | 10M | ❓ | ❓ | Tergantung host | Tergantung host | Ya 🔶 | Tergantung host | Tergantung host |
| Meta Llama 4 Maverick (OpenRouter) 🔶 | $0,35 | $1,00 | $0,17 | 524K–1M⚠ | ❓ | ❓ | Tergantung host | Tergantung host | Ya 🔶 | Tergantung host | Tergantung host |
| Cohere Command A 🔶 | $2,50 | $10,00 | — | 256K | ❓ | ~66 t/s 🔶 | ✅ 🔶 | ❓ | ❓ | ❓ | ❓ |
| gpt-oss-120b (Groq/Together) 🔶 | $0,15 | $0,60 | $0,075 | 131K | ❓ | ~500 t/s 🔶 | ✅ 🔶 | ✅ 🔶 | ❓ | Tergantung host | Tergantung host |
| gpt-oss-20b (Groq) 🔶 | $0,075 | $0,30 | — | 131K | ❓ | ~1.000 t/s 🔶 | ✅ 🔶 | ✅ 🔶 | ❓ | Tergantung host | Tergantung host |

† Haiku 5.5: tarif prompt ≤100K; di atas 100K menjadi $0,50/$2,50.
‡ Carbon/Argon: tarif hingga 30 Nov 2026 → tarif mulai 1 Des 2026.
§ 3.8 Flash: tarif hingga 31 Des 2026 → tarif mulai 1 Jan 2027.
¶ DeepSeek: off-peak – peak (peak = 08.00–11.00 & 13.00–17.00 WIB, Senin–Jumat).
⚠ Konflik antar-sumber (lihat §4).
\* Tool calling/structured output GPT-6.2 Sol & 6.1 Terra & multimodal flagship OpenAI: kemampuan keluarga GPT-6 umumnya; halaman model per model tidak semuanya dibuka — label parsial.

---

## 7. Kualitas: benchmark independen

Satu-satunya benchmark independen yang komparatif dan terkini yang ditemukan adalah **Artificial Analysis Intelligence Index v5.0.1** (komposit 9 evaluasi: AA-Briefcase, AutomationBench-AA, GDP.pdf, FrontierCode 2.0, Terminal-Bench 4.0, Terminal-Bench-Science, CritPt v2 hard, AA-Omniscience, HLE-Diamond). Skor hanya sebanding dalam satu versi indeks yang sama. [Belum terverifikasi — benchleader.com & swarchitect.net & iqmetrics.org mengutip Artificial Analysis, 17–22 Nov 2026]

| Peringkat | Model (setting) | Skor | Biaya per task indeks (AA, via sekunder) |
|---|---|---|---|
| 1 | Claude Fable 5.2 (max) | 64,6 | ~$26,54 |
| 2 | GPT-6.2 Astra (max) | 62,1 | ~$4 (per officechai) |
| 3 | Gemini 4 Neon (xhigh) | 61,4 | tidak tersedia |
| 4 | Gemini 4 Carbon (high) | 60,0 | ~$5,50 |
| 5 | Claude Opus 5.5 (max) | 59,1 | ~$10 |
| 6 | GPT-6.2 Sol (max) | 57,3 | < $1 (high effort) |
| 7 | GPT-6 Astra (max) | 56,9 | $6,24 |
| 8 | Claude Sonnet 5.5 (max) | 55 | tidak tersedia |
| 9 | GPT-6.1 Sol (max) | 54,6 | tidak tersedia |
| 10 | Gemini 4 Hydrogen (xhigh) | 53,9 | tidak tersedia |
| 11 | GPT-6.1 Terra (max) | 51,3 | tidak tersedia |
| 12 | Gemini 4 Argon (high) | 50,4 | $9,95 |
| 13 | Claude Fable 5.1 (xhigh) | 50 | tidak tersedia |
| — | Muse Wonder Full (max, tanpa API publik) | 50 | tidak tersedia |
| — | Kimi K3.1 Pro | 46 | tidak tersedia |
| — | Qwen4-Max | 43 | tidak tersedia |

**Pelajaran untuk routing (analisis):**
- Selisih skor flagship vs menengah hanya ~5–13 poin, tetapi selisih biaya per task indeks mencapai 5–25x. GPT-6.2 Sol (57,3) dan Gemini 4 Hydrogen (53,9) memberikan ~85–90% kecerdasan flagship dengan biaya sepersekian.
- Setting effort penting: Fable 5.2 pada `medium` mencetak 56 dengan $3,80/task vs 65 pada `max` dengan $26,54/task. Token Efficiency Engine sebaiknya mengatur effort/level penalaran, bukan hanya memilih model.
- **Tidak ada skor AA untuk model murah** (Luna, Haiku 5.5, Flash-Lite, DeepSeek Flash, Mistral Small 4, Qwen Flash) di sumber yang dibaca — kualitas tier murah harus diukur sendiri oleh IDNBot (baseline Thread 01 + quality guardrail), bukan diasumsikan dari harga. [Tidak tersedia]

---

## 8. Rekomendasi routing Token Efficiency Engine

**[Seluruh bagian ini adalah ANALISIS — rekomendasi tim riset berdasarkan tarif terverifikasi dan benchmark sekunder di atas, bukan fakta vendor.]**

### 8.1 Arsitektur tier

| Tier | Model utama | Cadangan / failover | Dipakai untuk | Biaya/task A* |
|---|---|---|---|---|
| **0 — Lokal** | Ollama + Qwen3 4B (atau Llama 3.2 3B) di VPS | llama.cpp + Qwen3 1,7B | Klasifikasi intent, routing awal, ekstraksi field sederhana, redaksi PII sebelum ke cloud, tugas offline | ~Rp0 marjinal |
| **1 — Murah (default)** | **GPT-6 Luna** $0,10/$0,50 | Gemini 2.5 Flash-Lite $0,10/$0,40; Claude Haiku 5.5 $0,10/$0,50 | Chat umum, ringkasan, draf, ekstraksi, tool call sederhana | Rp7–8 |
| **2 — Menengah** | **DeepSeek Flash** (off-peak $0,15/$0,60) | Mistral Large 4 $0,70/$2,10; GPT-6.1 Terra $1/$5; Gemini 3.8 Flash $0,75/$3,75 (s.d. 31 Des) | Coding ringan, penalaran multi-langkah, RAG, agen dengan banyak tool call | Rp11–82 |
| **3 — Kuat (eskalasi standar)** | **GPT-6.2 Sol** $2/$10 | Claude Sonnet 5.5 $2/$10; Gemini 4 Neon $3/$15 | Tugas sulit, coding kompleks, keputusan penting, verifikasi tier 1–2 | Rp165–247 |
| **4 — Flagship (terbatas)** | **Claude Fable 5.2** $8/$40 atau **GPT-6.2 Astra** $8/$40 | Claude Opus 5.5 $4/$20 | Hanya tugas kritis; wajib budget cap / persetujuan | Rp329–659 |

\*Task A = 2.000 token in / 500 token out (lihat §9).

**Alasan per pilihan:**
- **Luna sebagai default tier 1:** termurah di kelasnya ($0,10/$0,50) dengan konteks 1,05M, tool calling + structured output terverifikasi, dan rate limit tinggi; satu-satunya kelemahan: skor kualitas independen tidak tersedia — mitigasi lewat quality guardrail + eskalasi otomatis bila confidence rendah.
- **Flash-Lite sebagai cadangan tier 1:** sedikit lebih murah pada output ($0,40) dan punya free tier — tetapi free tier memakai data untuk training, jadi hanya pakai tier berbayar untuk data pengguna.
- **DeepSeek Flash sebagai menengah:** termurah di tiernya (off-peak), konteks 1M, tool calling terverifikasi — tetapi dibatasi untuk data non-sensitif (privasi §4.5) dan dijadwalkan menghindari jam peak WIB (08.00–11.00 & 13.00–17.00) untuk pekerjaan batch.
- **Mistral Large 4 sebagai menengah kedua:** flagship termurah ($0,70/$2,10) dengan konteks 1M; alternatif Eropa bila DeepSeek tidak diinginkan.
- **Sol/Sonnet sebagai eskalasi standar:** skor AA 55–57 (dekat flagship) dengan harga 1/4 flagship; keduanya $2/$10.
- **Flagship dibatasi:** Fable 5.2/Astra menembus Rp500 bahkan pada task A (Rp659). Aturan yang disarankan: eskalasi ke tier 4 hanya bila (a) tier 3 gagal lolos quality guardrail, DAN (b) sisa anggaran task mengizinkan, atau persetujuan pengguna diperoleh. Opus 5.5 ($4/$20, Rp329/task A) adalah jalan tengah yang masih di bawah Rp500 untuk task kecil.

### 8.2 Aturan routing yang disarankan

1. **Klasifikasi dulu, lokal dulu.** Router tier 0 (lokal) mengklasifikasikan kompleksitas & sensitivitas. Data sensitif (PII, kredensial, dokumen pribadi) tidak pernah ke DeepSeek API atau tier gratis mana pun.
2. **Default = tier 1.** Mayoritas task personal (chat, ringkasan, pengingat, pencarian info) tidak butuh penalaran berat.
3. **Eskalasi berbasis guardrail, bukan tebakan.** Bila output tier 1 gagal validasi (skema, konsistensi, confidence) → naik satu tier, maks 2 eskalasi per task; eskalasi ke tier 4 butuh persetujuan/anggaran.
4. **Atur effort, bukan hanya model.** Turunkan reasoning effort (low/medium) untuk task mudah pada model yang mendukungnya; hemat token thinking yang ditagih sebagai output (khususnya Gemini).
5. **Manfaatkan cache.** System prompt & konteks berulang lewat prompt caching (hemat 90–98% tarif input di sebagian besar provider; DeepSeek cache-hit $0,003–$0,006/1M).
6. **Jadwalkan batch di off-peak.** Pekerjaan terjadwal (ringkasan harian, riset) diarahkan ke jam off-peak DeepSeek (di luar 08.00–11.00 & 13.00–17.00 WIB, atau akhir pekan) dan/atau Batch API 50% (OpenAI, Anthropic, Google).
7. **Failover via agregator.** OpenRouter (fee 5,5%) sebagai jalur cadangan bila provider utama down/rate-limited; Groq sebagai cadangan latensi (gpt-oss-120b ~500 tok/dtk).
8. **Budget cap per task & per hari.** Dengan tarif di §9, anggaran Rp500/task berarti: task agen besar (20K in) hanya boleh memakai tier 0–2 (maks DeepSeek Pro off-peak Rp314 atau Mistral Large 4 Rp333); tier 3+ untuk task besar memerlukan anggaran khusus.
9. **Hindari jebakan tarif:** prompt >272K di OpenAI (2x), prompt >200K di xAI (2x seluruh request), prompt >100K di Haiku 5.5 (5x), prompt >200K di Gemini Pro (2x), thinking token yang ditagih sebagai output.

### 8.3 Keputusan build / reuse / integrate / reject (analisis)

| Kandidat | Keputusan | Alasan singkat |
|---|---|---|
| OpenAI (Luna, Terra, Sol) | **Integrate** (jalur utama) | Harga lantai + tool calling terverifikasi + rate limit tinggi |
| Anthropic (Haiku, Sonnet) | **Integrate** (jalur utama kedua) | Kualitas puncak; Haiku = default murah terbaik kedua |
| Google (Flash-Lite, Hydrogen, Neon) | **Integrate** | Free tier untuk dev; Hydrogen cepat; awas kenaikan harga terjadwal |
| DeepSeek (Flash) | **Integrate, terbatas** | Termurah di menengah; larangan data sensitif; jadwal off-peak |
| Qwen (API Flash + bobot Apache 2.0) | **Integrate** | API murah + bobot lokal terbaik; Qwen4-Max untuk eskalasi murah |
| Mistral (Small 4, Large 4) | **Integrate** | Large 4 = flagship termurah; bobot Apache 2.0 |
| Meta Llama (via host) | **Integrate, opsional** | Scout untuk konteks ultra-panjang; harga host perlu verifikasi ulang |
| xAI Grok | **Reject (untuk saat ini)** | Tidak ada keunggulan biaya/kualitas; nilai tambah hanya akses X real-time |
| Cohere Command A | **Reject (untuk saat ini)** | Harga menengah tanpa keunggulan jelas; pantau via REA |
| OpenRouter | **Integrate (failover)** | Satu kunci, banyak provider; fee 5,5% sepadan untuk redundansi |
| Groq | **Integrate (latensi)** | ~500 tok/dtk untuk gpt-oss-120b; katalog menyusut — jangan jadi andalan tunggal |
| Together AI | **Integrate (opsional)** | Host open-weight; tumpang tindih dengan OpenRouter |
| Ollama | **Reuse** | Runtime lokal default |
| llama.cpp | **Reuse (cadangan)** | Footprint minimal; dipakai bila Ollama terlalu berat |
| LM Studio | **Reject (untuk server)** | Aplikasi desktop; tidak cocok untuk deployment headless |
| Inferensi lokal di STB | **Reject** | 2 GB RAM tidak layak untuk LLM agen |

---

## 9. Estimasi biaya per task

**[Seluruh bagian ini adalah ESTIMASI — perhitungan transparan dari tarif terverifikasi/sekunder di atas. Bukan tagihan aktual.]**

**Asumsi yang dinyatakan:**
- Kurs: **Rp18.300/USD** (pembulatan dari kurs tengah ±Rp18.290 pada 22 Nov 2026).
- **Skenario A (task chat sederhana):** 2.000 token input + 500 token output, tanpa cache, tanpa thinking token, tanpa tool fee.
- **Skenario B (task agen multi-langkah):** 20.000 token input + 2.000 token output, tanpa cache, tanpa thinking token, tanpa tool fee.
- Rumus: biaya USD = (token_in ÷ 1.000.000 × tarif_in) + (token_out ÷ 1.000.000 × tarif_out); biaya Rp = biaya USD × 18.300.
- **Tidak termasuk:** thinking/reasoning token (dapat melipatgandakan output pada model reasoning), tool call fee (web search dlsb.), cache write, pajak/PPN, biaya konversi mata uang, dan biaya infrastruktur (VPS). Estimasi ini adalah **batas bawah** untuk model reasoning.
- Target IDNBot: **≤Rp500 per task berhasil** (≈ $0,0273). Kolom "Lolos A/B" menilai skenario terhadap target itu.

| Model | Tarif in/out (USD/1M) | Skenario A (USD) | Skenario A (Rp) | Skenario B (USD) | Skenario B (Rp) | Lolos target A / B |
|---|---|---|---|---|---|---|
| Qwen3.7 Flash <32K 🔶 | $0,03 / $0,13 | $0,00013 | **Rp2,29** | $0,00086 | **Rp15,74** | ✅ / ✅ |
| Ministral 3 3B ✅ | $0,10 / $0,10 | $0,00025 | **Rp4,58** | $0,00220 | **Rp40,26** | ✅ / ✅ |
| GPT-5 nano 🔶 | $0,05 / $0,40 | $0,00030 | **Rp5,49** | $0,00180 | **Rp32,94** | ✅ / ✅ |
| gpt-oss-20b (Groq) 🔶 | $0,075 / $0,30 | $0,00030 | **Rp5,49** | $0,00210 | **Rp38,43** | ✅ / ✅ |
| Llama 4 Scout (Together) 🔶 | $0,08 / $0,30 | $0,00031 | **Rp5,67** | $0,00220 | **Rp40,26** | ✅ / ✅ |
| Gemini 2.5 Flash-Lite ✅ | $0,10 / $0,40 | $0,00040 | **Rp7,32** | $0,00280 | **Rp51,24** | ✅ / ✅ |
| Qwen3.5 Flash 🔶 | $0,10 / $0,40 | $0,00040 | **Rp7,32** | $0,00280 | **Rp51,24** | ✅ / ✅ |
| GPT-6 Luna ✅ | $0,10 / $0,50 | $0,00045 | **Rp8,23** | $0,00300 | **Rp54,90** | ✅ / ✅ |
| Claude Haiku 5.5 ✅ | $0,10 / $0,50 | $0,00045 | **Rp8,23** | $0,00300 | **Rp54,90** | ✅ / ✅ |
| GPT-4o mini 🔶 | $0,15 / $0,60 | $0,00060 | **Rp10,98** | $0,00420 | **Rp76,86** | ✅ / ✅ |
| DeepSeek Flash off-peak ✅ | $0,15 / $0,60 | $0,00060 | **Rp10,98** | $0,00420 | **Rp76,86** | ✅ / ✅ |
| Mistral Small 4 ✅ | $0,15 / $0,60 | $0,00060 | **Rp10,98** | $0,00420 | **Rp76,86** | ✅ / ✅ |
| gpt-oss-120b (Groq/Together) 🔶 | $0,15 / $0,60 | $0,00060 | **Rp10,98** | $0,00420 | **Rp76,86** | ✅ / ✅ |
| DeepSeek Flash peak ✅ | $0,30 / $1,20 | $0,00120 | **Rp21,96** | $0,00840 | **Rp153,72** | ✅ / ✅ |
| Llama 4 Maverick (OpenRouter) 🔶 | $0,35 / $1,00 | $0,00120 | **Rp21,96** | $0,00900 | **Rp164,70** | ✅ / ✅ |
| Mistral Large 3 🔶 | $0,50 / $1,50 | $0,00175 | **Rp32,02** | $0,01300 | **Rp237,90** | ✅ / ✅ |
| DeepSeek V4 Pro off-peak ✅ | $0,66 / $1,98 | $0,00231 | **Rp42,27** | $0,01716 | **Rp314,03** | ✅ / ✅ |
| Mistral Large 4 ✅ | $0,70 / $2,10 | $0,00245 | **Rp44,84** | $0,01820 | **Rp333,06** | ✅ / ✅ |
| Gemini 3.8 Flash ✅ | $0,75 / $3,75 | $0,00337 | **Rp61,76** | $0,02250 | **Rp411,75** | ✅ / ✅ |
| Grok Build 0.1 🔶 | $1,00 / $2,00 | $0,00300 | **Rp54,90** | $0,02400 | **Rp439,20** | ✅ / ✅ |
| GPT-6.1 Terra ✅ | $1,00 / $5,00 | $0,00450 | **Rp82,35** | $0,03000 | **Rp549,00** | ✅ / ❌ |
| DeepSeek V4 Pro peak ✅ | $1,32 / $3,96 | $0,00462 | **Rp84,55** | $0,03432 | **Rp628,06** | ✅ / ❌ |
| Qwen4-Max ✅ | $1,50 / $4,50 | $0,00525 | **Rp96,08** | $0,03900 | **Rp713,70** | ✅ / ❌ |
| Gemini 4 Hydrogen ✅ | $1,50 / $7,50 | $0,00675 | **Rp123,53** | $0,04500 | **Rp823,50** | ✅ / ❌ |
| Mistral Medium 3.5 🔶 | $1,50 / $7,50 | $0,00675 | **Rp123,53** | $0,04500 | **Rp823,50** | ✅ / ❌ |
| Qwen3.8-Max ✅ | $2,00 / $6,00 | $0,00700 | **Rp128,10** | $0,05200 | **Rp951,60** | ✅ / ❌ |
| Grok 4.7 🔶 | $2,00 / $6,00 | $0,00700 | **Rp128,10** | $0,05200 | **Rp951,60** | ✅ / ❌ |
| GPT-6.2 Sol ✅ | $2,00 / $10,00 | $0,00900 | **Rp164,70** | $0,06000 | **Rp1.098,00** | ✅ / ❌ |
| Claude Sonnet 5.5 ✅ | $2,00 / $10,00 | $0,00900 | **Rp164,70** | $0,06000 | **Rp1.098,00** | ✅ / ❌ |
| Gemini 4 Carbon/Argon (s.d. 30 Nov) ✅ | $2,00 / $10,00 | $0,00900 | **Rp164,70** | $0,06000 | **Rp1.098,00** | ✅ / ❌ |
| Cohere Command A 🔶 | $2,50 / $10,00 | $0,01000 | **Rp183,00** | $0,07000 | **Rp1.281,00** | ✅ / ❌ |
| Gemini 4 Neon ✅ | $3,00 / $15,00 | $0,01350 | **Rp247,05** | $0,09000 | **Rp1.647,00** | ✅ / ❌ |
| Claude Opus 5.5 ✅ | $4,00 / $20,00 | $0,01800 | **Rp329,40** | $0,12000 | **Rp2.196,00** | ✅ / ❌ |
| Gemini 4 Carbon/Argon (mulai 1 Des) ✅ | $4,00 / $20,00 | $0,01800 | **Rp329,40** | $0,12000 | **Rp2.196,00** | ✅ / ❌ |
| GPT-6.2 Astra ✅ | $8,00 / $40,00 | $0,03600 | **Rp658,80** | $0,24000 | **Rp4.392,00** | ❌ / ❌ |
| Claude Fable 5.2 ✅ | $8,00 / $40,00 | $0,03600 | **Rp658,80** | $0,24000 | **Rp4.392,00** | ❌ / ❌ |
| GPT-6 Astra ✅ | $10,00 / $50,00 | $0,04500 | **Rp823,50** | $0,30000 | **Rp5.490,00** | ❌ / ❌ |

**Contoh perhitungan (transparan):** GPT-6 Luna, skenario A: (2.000 ÷ 1.000.000 × $0,10) + (500 ÷ 1.000.000 × $0,50) = $0,0002 + $0,00025 = $0,00045 × Rp18.300 = **Rp8,23**. Skenario B: (20.000 ÷ 1.000.000 × $0,10) + (2.000 ÷ 1.000.000 × $0,50) = $0,002 + $0,001 = $0,003 × Rp18.300 = **Rp54,90**.

**Implikasi anggaran (analisis):**
- Dengan Rp500, pengguna mendapat ±60 task skenario A pada Luna/Haiku, atau ±9 task skenario B pada Luna.
- Target Rp500/task **bukan penghalang untuk task kecil** — hampir semua model lolos skenario A kecuali flagship $8/$40 ke atas. Target menjadi penghalang nyata pada **task agen besar** (skenario B): hanya tier 0–2 yang lolos. Desain Token Efficiency Engine harus mengendalikan **volume token per task** (konteks, thinking, retry) sama pentingnya dengan pemilihan model.
- Thinking token adalah risiko terbesar terhadap anggaran: pada model reasoning, token berpikir ditagih sebagai output dan dapat melampaui token jawaban berkali-kali lipat (contoh terukur: Gemini 4 Argon `high` memakai 30.842 thinking token vs 5.449 token jawaban pada satu task uji — sumber sekunder, laozhang.ai, Nov 2026). Engine harus menetapkan batas thinking/effort per tier.

---

## 10. Risiko, kesenjangan & tindak lanjut

1. **Harga berubah cepat; riset ini kedaluwarsa dalam hitungan minggu.** Kenaikan Gemini 1 Des 2026 & 1 Jan 2027 sudah terjadwal; DeepSeek & Groq terbukti mengubah harga ±2x dalam sebulan. → REA (Thread 07) harus memantau halaman harga resmi secara berkala; source registry di §11 adalah daftar pantauan awal.
2. **Kualitas tier murah belum terukur.** Tidak ada skor AA untuk Luna, Haiku 5.5, Flash-Lite, DeepSeek Flash, Small 4. → Baseline Thread 01 wajib mengukur kualitas tier murah pada task suite IDNBot sebelum G1; jangan mengunci default hanya dari harga.
3. **Harga sekunder belum terverifikasi untuk:** Qwen Flash tier, Mistral Large 3/Medium 3.5 (tidak muncul di halaman resmi yang dibuka), seluruh tarif xAI/Grok, seluruh tarif Llama per host, Cohere, OpenRouter/Groq/Together. → Verifikasi langsung ke halaman resmi masing-masing sebelum kontrak/komitmen; untuk Grok, halaman docs.x.ai tidak ditemukan lewat pencarian pada riset ini.
4. **Kebijakan privasi Qwen, Mistral, xAI, Cohere, dan host Llama belum ditelaah.** → Perlu dibaca sebelum data sensitif mengalir ke provider tersebut (khususnya Qwen/Mistral bila dipakai untuk data pengguna).
5. **Spesifikasi VPS Contabo pengguna belum diketahui.** → Tanyakan/cek vCPU & RAM sebelum memilih ukuran model lokal.
6. **SLA/stabilitas provider belum dievaluasi.** → Thread 03 (arsitektur) perlu memasukkan status page & riwayat insiden ke dalam desain failover.
7. **Tarif tokenizer Anthropic (+30% token) dan thinking token Gemini** membuat biaya efektif lebih tinggi dari tarif nominal — engine harus mengukur token aktual, bukan mengasumsikan.
8. **Konflik yang belum terselesaikan:** konteks GPT-5-nano/mini (272K vs 400K), konteks Mistral Small 4 (128K vs 256K), konteks Llama 4 Maverick (524K vs 1M) & Scout (1,25M vs 10M), harga Mistral Small 4 ($0,10/$0,30 menurut puter.com vs $0,15/$0,60 menurut halaman resmi — halaman resmi dimenangkan). → Verifikasi ulang pada baseline.
9. **Model yang perlu dipantau REA:** Kimi K3/K3.1 (Moonshot), Z.ai GLM 5.3 (muncul di halaman Mistral), ERNIE, Nemotron, Cerebras/SambaNova (kecepatan ekstrem), Muse (Meta — tanpa API publik saat ini).
10. **Ketergantungan pada kurs:** rupiah melemah ±9% dalam 12 bulan terakhir (kurs 22 Nov 2026 ±Rp18.290, mendekati rekor); anggaran rupiah harus memakai buffer kurs (mis. Rp19.000–20.000/USD untuk perencanaan). [Analisis atas data kurs]

---

## 11. Source registry

Format Thread 01: `ID | sumber | jenis | tanggal akses | klaim yang didukung | label`.

| ID | Sumber | Jenis | Tgl akses | Klaim yang didukung | Label |
|---|---|---|---|---|---|
| S01 | developers.openai.com/api/docs/pricing (dibuka langsung) | dok/harga resmi | 22 Nov 2026 | Tarif GPT-6.2 Astra/Sol, GPT-6 Astra, GPT-6.1 Sol; Batch/Flex 50%; background diskon; regional +10%; web search $10/1k; fine-tuning ditutup | Terverifikasi |
| S02 | developers.openai.com/api/docs/models/gpt-6-luna (dibuka langsung) | dok resmi | 22 Nov 2026 | Tarif Luna $0,10/$0,50; konteks 1,05M; max out 128K; function calling & structured output; rate limit Build/Launch/Grow; EU residency | Terverifikasi |
| S03 | developers.openai.com/api/docs/models/gpt-6.1-terra (cuplikan hasil pencarian) | dok resmi | 22 Nov 2026 | Tarif Terra $1/$5; konteks 1,05M; dukungan tools | Terverifikasi (via cuplikan) |
| S04 | developers.openai.com/api/docs/models/gpt-6-astra & gpt-6-sol & gpt-6.1-sol (cuplikan) | dok resmi | 22 Nov 2026 | Tarif Astra $10/$50, Sol $2/$10; konteks Astra 1,05M; rate limit Sol | Terverifikasi (via cuplikan) |
| S05 | platform.claude.com/docs/en/about-claude/pricing (dibuka langsung) | dok/harga resmi | 22 Nov 2026 | Seluruh tarif Claude 5.x/4.x; batch 50%; fast mode 2,5x & harga; tokenizer +30%; inference_geo 1,1x; konteks 1M | Terverifikasi |
| S06 | platform.claude.com/docs/en/agents-and-tools/tool-use/overview (cuplikan) | dok resmi | 22 Nov 2026 | Tool use Claude: client/server tools, parallel, MCP | Terverifikasi (via cuplikan) |
| S07 | ai.google.dev/gemini-api/docs/pricing (dibuka langsung) | dok/harga resmi | 22 Nov 2026 | Tarif Carbon/Argon/Neon/Hydrogen/2.5 Flash-Lite; kenaikan 1 Des 2026 & 1 Jan 2027; free tier dipakai untuk training; batch/flex 50%; grounding $14/1k | Terverifikasi |
| S08 | api-docs.deepseek.com/quick_start/pricing (dibuka langsung) | dok/harga resmi | 22 Nov 2026 | Tarif Flash & V4 Pro peak/off-peak; konteks 1M; max out 384K; tool call & JSON; vision Flash saja; konkurensi 2500/500; Search/Fetch/OCR/TTS/ASR | Terverifikasi |
| S09 | docs.modelstudio.console.alibabacloud.com/en/model-studio/model-pricing (cuplikan) | dok/harga resmi | 22 Nov 2026 | Tarif qwen4-max $1,50/$4,50; qwen3.8-max $2/$6; qwen3.7-max $2,50/$7,50; cache | Terverifikasi (via cuplikan) |
| S10 | mistral.ai/pricing/api (dibuka langsung) | dok/harga resmi | 22 Nov 2026 | Tarif Large 4, Small 4, Ministral 3, Codestral, Embed, Moderation; model pihak ketiga (GLM, DeepSeek) | Terverifikasi |
| S11 | benchleader.com/benchmarks/aa_intelligence_index_v5 | benchmark (sekunder mengutip AA) | 22 Nov 2026 | AA Index v5.0.1 per 22 Nov 2026: Fable 5.2 64,6; GPT-6.2 Astra 62,1; Neon 61,4; Carbon 60,0; Opus 5.5 59,1; Sol 57,3 | Belum terverifikasi |
| S12 | swarchitect.net/en/ai-models | benchmark (sekunder mengutip AA) | 22 Nov 2026 | Skor AA + output speed (tok/dtk) per model; harga Fable 5.2 $8/$40 | Belum terverifikasi |
| S13 | iqmetrics.org/news/most-intelligent-ai-model-what-the-index-says | benchmark (sekunder) | 22 Nov 2026 | AA Index 17 Nov 2026; komposisi 9 evaluasi v5.0.1; Sonnet 5.5 55 | Belum terverifikasi |
| S14 | officechai.com/ai/gpt-6-2-astra-artificial-analysis-intelligence-index | berita/benchmark | 22 Nov 2026 | GPT-6.2 Astra 62; biaya/task AA; Qwen4-Max 43; Kimi K3.1 Pro 46; Muse Wonder 50 | Belum terverifikasi |
| S15 | blog.laozhang.ai/en/posts/gemini-4-argon-vs-claude-fable-5-2-vs-gpt-6-astra | analisis/benchmark | 22 Nov 2026 | Skor & biaya/task AA per setting effort; thinking token Argon high 30.842 | Belum terverifikasi |
| S16 | finnhub.io (USD/IDR) & exchangerates.org.uk (histori USD/IDR 2026) | data kurs | 22 Nov 2026 | Kurs ±Rp18.290/USD (22 Nov 2026); rata-rata Nov 2026 Rp18.171 | Belum terverifikasi |
| S17 | onvo.ai/blog/zero-data-retention-llm-explained; greyscript.ai/blog/zero-data-retention-ai-apis; vorplabs.com/models/data-policies | analisis kebijakan (sekunder mengutip dok resmi) | 22 Nov 2026 | ZDR & retensi OpenAI/Anthropic/Google; training default off; Fable/Mythos dikecualikan dari ZDR | Belum terverifikasi |
| S18 | privacywatch.wyrdwerk.com/p/deepseek-api; superwise.ai/guides/is-deepseek-safe; umatechnology.org (DeepSeek API privacy) | analisis kebijakan (sekunder mengutip dok resmi) | 22 Nov 2026 | DeepSeek: data di Tiongkok; training default; tanpa ZDR; insiden Jan 2025 & Apr 2025 | Belum terverifikasi |
| S19 | dev.to/hamaabidi/gemini-api-cost-two-prices-double-before-january-20m0; licenseware.io/gemini-api-cost; llmwaves.com/blog/gemini-api-pricing | agregator harga | 22 Nov 2026 | Tarif Gemini 3.x Flash/Flash-Lite/Pro; jadwal kenaikan | Belum terverifikasi |
| S20 | datacamp.com/blog/gemini-4-neon; layer3labs.io/comparisons/gemini-4-neon-vs-claude-opus-5-5 | artikel (sekunder) | 22 Nov 2026 | Neon $3/$15; klaim model card 17/19 benchmark; Hydrogen $1,50/$7,50 | Belum terverifikasi |
| S21 | finout.io/blog/anthropic-api-pricing; dev.to (Claude pricing Okt 2026, 3 artikel); count.co/ai/claude-sonnet-vs-opus | agregator harga | 22 Nov 2026 | Konfirmasi tarif Claude 5.5 (konsisten dengan S05); Haiku 4.5 legacy | Belum terverifikasi |
| S22 | apicost.app/pricing/openai; broadrouter.com/llm-api-pricing/providers/openai; calcis.dev/pricing/openai; cabina.ai/blog/chatgpt-api-pricing | agregator harga | 22 Nov 2026 | Tarif GPT-5.x/4o; GPT-5 nano $0,05/$0,40; GPT-4o mini $0,15/$0,60 | Belum terverifikasi |
| S23 | llmlearner.com/compare/gpt-4o-mini-vs-gpt-5-reasoning | agregator (mengutip halaman resmi OpenAI) | 22 Nov 2026 | GPT-4o mini deprecated (shutdown 14 Jan 2027); GPT-5-mini deprecated (shutdown 11 Des 2026) | Belum terverifikasi |
| S24 | developer.puter.com/tutorials/deepseek-api-pricing; devhunt.org/ai-model-pricing/deepseek; dev.to (DeepSeek V4.1 Flash guide) | agregator harga | 22 Nov 2026 | Konfirmasi tarif DeepSeek (konsisten dengan S08); bobot V4.1 Flash MIT, 763B | Belum terverifikasi |
| S25 | spheron.network/blog/qwen-api-pricing-vs-self-hosted-llms-cost-privacy-2026; qwen-ai.com/pricing | agregator harga | 22 Nov 2026 | Tarif Qwen3.5/3.7 Flash, Plus, Coder; region Model Studio; Qwen3.8-27B self-host | Belum terverifikasi |
| S26 | dev.to/akaranjkar08/qwen4-max-pricing-1m-context-and-api-guide-2026-1bjn | artikel (mengutip Model Studio) | 22 Nov 2026 | Qwen4-Max: 2,4T param, multimodal, function calling, API-only, tanpa fine-tuning | Belum terverifikasi |
| S27 | bearplex.com/ai/qwen-3; dev.co (Qwen3 model pages); openmodeldrops.com (Qwen3-0.6B/14B) | lisensi/model card (sekunder) | 22 Nov 2026 | Qwen3 Apache 2.0; ukuran bobot 4-bit; tanpa gating | Belum terverifikasi |
| S28 | cloudzero.com/blog/mistral-api-pricing; flatkey.ai/blog/mistral-api-pricing; datanorth.ai/blog/the-complete-guide-to-mistral-ai; developer.puter.com/tutorials/mistral-api-pricing | agregator harga | 22 Nov 2026 | Tarif Large 3, Medium 3.5, Small 3.2, NeMo, Magistral; lisensi Apache 2.0/Modified MIT; Large 4 GA 5 Nov 2026 | Belum terverifikasi |
| S29 | whichdevtool.com/tools/mistral-api | direktori (mengutip mistral.ai) | 22 Nov 2026 | Free plan $10/bulan; tarif per 29 Sep 2026 | Belum terverifikasi |
| S30 | layer3labs.io/guides/grok-4-5-api-pricing; nops.io/blog/grok-api-pricing; blog.laozhang.ai (Grok pricing); computingforgeeks.com/grok-4-7-tested; apidog.com/blog/how-to-use-grok-4-7-api; thefrontier.dev/articles/grok-4-7-benchmarks; iadecider.com/articles/xai-review | agregator/artikel (mengutip docs.x.ai) | 22 Nov 2026 | Seluruh tarif Grok; surcharge 200K; rate limit per tier; region US; SpaceXAI rebrand; tanpa Batch API | Belum terverifikasi |
| S31 | token-calculators.com/blog/provider-tokens/llama-meta-tokens.html; aicostcheck.com/blog/meta-llama-pricing-guide-2026; enterprisedna.co (Llama 4 Maverick); llm-cost.io; gpu.fastinfra.ai | agregator harga | 22 Nov 2026 | Tarif Llama 4 Scout/Maverick per host; konteks 10M/1M/524K; Meta tanpa API berbayar; Llama Community License | Belum terverifikasi |
| S32 | spheron.network/blog/cohere-api-pricing-vs-self-hosted-llms-cost-privacy-2026; benchleader.com/models/command-a; openrouter.ai/compare (Command A) | agregator/benchmark | 22 Nov 2026 | Command A $2,50/$10; konteks 256K; throughput ~66 t/s; Command A+ Apache 2.0 | Belum terverifikasi |
| S33 | pandawm.com/blog/llm-api-pricing-comparison-cheapest-llm-api-providers-2026-en.html; vynaris.com/blog/openai-compatible-api-providers; stork.ai/best/models-apis | agregator harga | 22 Nov 2026 | Perbandingan lintas provider 13–14 Nov 2026; fee OpenRouter 5,5%/8%; tarif gpt-oss-120b $0,15/$0,60 | Belum terverifikasi |
| S34 | maximem.ai/blog/groq-api-pricing-2026; deai.org/news/groq-api-pricing; plugsky.com/compare/groq-vs-cerebras; metricpane.com/blog/groq-api-pricing-2026 | agregator harga (mengutip dok Groq) | 22 Nov 2026 | Tarif Groq gpt-oss-120b/20b; kecepatan ~500/~1.000 t/s; free plan; katalog menyusut | Belum terverifikasi |
| S35 | lumadock.com/tutorials/ollama-hardware-requirements; convly.ai/ollama-system-requirements-2026; ai-magazine.com/how-to-run-an-llm-locally-with-ollama | panduan hardware (sekunder) | 22 Nov 2026 | Aturan 0,6 GB/B param; ukuran unduhan Ollama; kebutuhan RAM per kelas model; FAQ privasi Ollama | Belum terverifikasi |
| S36 | vpsshell.com/kb/run-ollama-on-a-cpu-vps-with-small-models; aihubhq.com/guides/run-llm-without-gpu | panduan (sekunder) | 22 Nov 2026 | Kecepatan CPU per kelas model; VPS 8 GB untuk 3–4B, 16 GB untuk 7–8B; pengaruh RAM & AVX2 | Belum terverifikasi |
| S37 | aifoss.dev/blog/ollama-vs-lm-studio-vs-llamacpp-2026; engadget.com (PC hardware for local AI); sitepoint.com/run-local-llms-2026-complete-developer-guide; dellone2one.com/run-llm-locally-guide-2026 | perbandingan runtime (sekunder) | 22 Nov 2026 | Ollama vs LM Studio vs llama.cpp; overhead; kecepatan relatif; Qwen3.5 27B & Gemma 4 31B (AA Apr 2026) | Belum terverifikasi |
| S38 | archive.umsida.ac.id (makalah STB HG680P); hwpure.com/devices/tv-box/fiberhome-hg680-p; github.com/ophub/amlogic-s9xxx-armbian/issues/262 | makalah/spesifikasi/komunitas | 22 Nov 2026 | Spesifikasi HG680P/B860H: S905X quad A53, 2 GB RAM, 8 GB eMMC, Mali-450 | Belum terverifikasi |
| S39 | medium.com/@ameniselmi1925 (Gemini function calling); federicocalo.dev (Gemini functions); neurals.ca (Gemini function calling) | artikel (mengutip dok Google) | 22 Nov 2026 | Function calling & structured output Gemini; Interactions API GA Juni 2026 | Belum terverifikasi |
| S40 | pondero.ai/products/llm-api-price-comparator; hostfleet.net/openrouter-vs-together-vs-groq-vs-fireworks | agregator harga | 22 Nov 2026 | Tarif lintas host open-weight (Juni & April 2026 — lebih lawas, pakai dengan hati-hati) | Belum terverifikasi |

---

## 12. Catatan untuk Thread 02, 03, dan 07

- **Thread 02 (PRD):** target Rp500/task berhasil realistis untuk task kecil–menengah bila routing disiplin; untuk task agen besar, target ini memaksa tier ≤2 atau anggaran khusus. Pertimbangkan dua target: Rp500 untuk task standar dan anggaran terpisah untuk task kompleks/flagship.
- **Thread 03 (Arsitektur):** desain provider-agnostic wajib — OpenAI-compatible API adalah antarmuka umum (OpenAI, DeepSeek, Qwen, Mistral, Groq, Together, OpenRouter, xAI semua menyediakannya; Anthropic & Gemini punya SDK/format sendiri). Failover, budget cap, prompt caching, dan redaksi PII adalah komponen inti, bukan tambahan.
- **Thread 07 (REA):** daftar pantauan = seluruh sumber di §11, diprioritaskan: halaman harga resmi (S01, S05, S07, S08, S09, S10), Artificial Analysis (S11–S13), dan pengumuman deprecation/kenaikan harga. Siklus pemantauan mingguan disarankan mengingat laju perubahan harga.

---

*— Akhir laporan trek (c). Draf ini disusun dari sumber yang diakses 22 November 2026 dan akan kedaluwarsa seiring perubahan harga/model; verifikasi ulang tarif sebelum keputusan pembelian atau komitmen anggaran.*
