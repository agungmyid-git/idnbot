# MATRIKS KANDIDAT — Thread 01 IDNBot
Tanggal riset: 22–23 November 2026 (WIB)
Kolom sesuai Thread 01 v6: versi/commit yang diuji, rilis terakhir, lisensi + kewajiban distribusi, dependensi kritis, instalasi, offline, upgrade, keamanan, bukti primer, kondisi eksperimen, keputusan.

Legenda label: ✅ terverifikasi (primer) · ◐ parsial · ❓ belum terverifikasi (sekunder) · — tidak tersedia.
"—" berarti tidak ditemukan di sumber yang dibuka, bukan berarti fitur tidak ada.
Catatan penting: angka footprint dari benchmark pihak ketiga memakai metodologi berbeda-beda dan TIDAK dapat dibandingkan secara ketat antar-sumber. Semua angka footprint di bawah ini adalah indikasi orde besaran sampai baseline Thread 01 mengukur langsung pada konfigurasi yang sama.

## Tabel 1 — Runtime agen & framework orkestrasi

| Kandidat | Versi / rilis terakhir | Lisensi + kewajiban distribusi | Dependensi kritis | Instalasi | Offline | Upgrade | Keamanan | Bukti primer | Kondisi eksperimen | Keputusan |
|---|---|---|---|---|---|---|---|---|---|---|
| Referensi A | 0.8.x ✅ | FSL-1.1-ALv2 ✅ — larang produk pesaing; jadi Apache 2.0 setelah 2 thn; wa-bridge + skill MIT | Bun (tertanam); SQLite | 1 biner ~89 MB ✅ | ✅ penuh (lokal) | Ganti biner | Approval + access gate ✅ | README + docs resmi ✅ | Dok resmi: lantai 64 MB (17 Okt 2026) | **REJECT basis / benchmark** |
| Referensi D (Referensi D) | v0.4.1 ✅ | MIT ✅ — sertakan notice | Python; MCP | Gateway Python; WebUI+TUI ✅ | ◐ (butuh API model) | — | Sandbox bwrap opt-in ❓; tanpa telemetri ❓ | README repo ✅ | Benchmark sekunder: idle 160–178 MB, disk 359 MB ❓ | **INTEGRATE (bersyarat ukur)** |
| Referensi B | v0.23.3 (20 Nov 26) ❓ | MIT ✅ — sertakan notice | Python; SQLite FTS5 | Instal 2,5 GB ❓ | ◐ (butuh API model) | — | Approval model kedua default ❓; learning loop berisiko ❓ | Berkas LICENSE ✅ | Benchmark sekunder: idle 216–225 MiB ❓ | **INTEGRATE pola** |
| Referensi E | 2026.11.6 (19 Nov 26) ❓ | MIT ✅ — sertakan notice | Node.js; npm | Paket npm ~200 MB; instal terukur 4,2 GB ❓ | ◐ (butuh API model) | — | Sandbox/approval off default ❓; 722 advisory 2026 ❓ | Berkas LICENSE ✅ | Benchmark sekunder: idle 913 MB–1.053 MB ❓ | **REJECT reuse / INTEGRATE pola** |
| Referensi C | v1.1.x ✅ | MIT ✅ + Intelligence berlisensi terpisah ✅ | K8s; Postgres; Docker | K8s/Docker, komputer/bot ✅ | ❌ (butuh cloud Intelligence) | — | Gateway audit-first, CEL fail-closed ✅ | README repo ✅ | K8s ~3,15 vCPU ✅ | **REJECT / pantau AG-UI** |
| Referensi F | 1.2.24 (20 Nov 26) ❓ | MIT core ✅; server Elastic-2.0 ❓ (larang managed service) | Python/TS; checkpointer | 89 MB / 38 paket ❓ | ◐ (core lokal; Platform cloud) | Pin + lockfile | Auth server ❓ | Berkas LICENSE ✅ | Benchmark sekunder: puncak tugas 133 MB ❓ | **INTEGRATE (utama, Python)** |
| Referensi G | v2.71.0 (19 Nov 26) ❓ | MIT ✅ | Python; Referensi G | — | ◐ | Pin + lockfile | Sandbox Docker v2.60 ❓; tool approval ❓ | Berkas LICENSE ✅ | Benchmark sekunder: puncak 132 MB ❓ | **INTEGRATE (alternatif)** |
| Referensi H | ai 7.0.179 (22 Nov 26) ❓ | Apache-2.0 ✅ — notice + catat perubahan | TypeScript | "Thin toolkit" ❓ | ◐ | Pin + lockfile | Approval HMAC ❓ | Berkas LICENSE ✅ | — | **INTEGRATE (utama, TS ringan)** |
| Referensi I | core 1.84.0 (18 Nov 26) ❓ | Apache-2.0 core ◐ (tanpa LICENSE root); `ee/` komersial ✅ | TypeScript | — | ◐ | Pin + lockfile | Insiden supply-chain Jun 2026 ❓; GHSA Okt 2026 ❓ | `ee/LICENSE` ✅; core ◐ | Benchmark sekunder: puncak 349 MB ❓ | **INTEGRATE bersyarat (TS)** |
| Referensi J | v1.26.0 (29 Mei 26) ❓ | Apache-2.0 ✅ | Python | Inti ~1.000 LOC ❓ | ◐ | — | LocalPythonExecutor bukan batas keamanan ❓ | Berkas LICENSE ✅ | — | **INTEGRATE bersyarat (pola)** |
| Referensi K | v3.2.1 (16/17 Nov 26) ❓ | Apache-2.0 ✅ (repo lama Referensi K MPL-2.0) | Python | — | ◐ | — | JWT + approval ❓; telemetri default ❓ | Berkas LICENSE ✅ | — | **INTEGRATE bersyarat** |
| Referensi L | v0.14.26 (13 Nov 26) ❓ | MIT ✅ | Python; 300+ paket | — | ◐ | — | — | Berkas LICENSE ✅ | — | **INTEGRATE (RAG saja)** |
| Referensi M | v3.5.0 (10 Nov 26) ❓ | Apache-2.0 ✅ | Python | — | ◐ | — | OpenSSF 9,4/10 ❓ | Berkas LICENSE ✅ | — | **INTEGRATE opsional (RAG)** |
| Referensi N | v0.7.5 (30 Sep 25) — **DIARSIPKAN** ✅ | MIT (kode) ✅ | Python | 45 MB ❓ | ◐ | — (arsip) | Hardening tak dirilis ❓ | GitHub API `archived: true` ✅ | — | **REJECT** |
| Referensi O | 1.15.44 (19 Nov 26) ❓ | MIT ✅ | Python; Qdrant lokal | ~400 MB ❓ | ◐ | — | Telemetri anonim ❓ | Berkas LICENSE ✅ | Benchmark sekunder: puncak 391 MB; biaya ~2× ❓ | **REJECT (Core)** |
| Referensi P | v1.43.0 (20 Nov 26) ❓ | MIT core ✅; enterprise Polyform ❓ | TS/Python; Docker | Sandbox Docker/sesi ❓ | ◐ | — | Risiko docker.sock ❓ | Berkas LICENSE ✅ | Minimum 4 GB RAM ❓ | **REJECT** |

## Tabel 2 — Platform bot / no-code / workflow

| Kandidat | Versi / rilis terakhir | Lisensi + kewajiban distribusi | Dependensi kritis | Instalasi | Offline | Upgrade | Keamanan | Bukti primer | Kondisi eksperimen | Keputusan |
|---|---|---|---|---|---|---|---|---|---|---|
| Referensi Q | v1.20.0 (18 Nov 26) ❓ | Referensi Q OSL (Apache 2.0 + syarat) ◐ — larangan multi-tenant + logo ❓ | 15–16 container; Postgres/Redis/Weaviate | 11,4 GB image ❓ | ❌ (platform) | — | Telemetri Weaviate ❓ | README repo ✅ | Min 4 GiB ✅; idle ~2,3–3 GB ❓ | **REJECT** |
| Referensi R | 3.1.4 (29 Jul 26) ❓ | Apache 2.0 ◐ | Node ≥20; SQLite | 1 container; build butuh heap 4 GB ✅ | ◐ | — | **EOL — tanpa patch keamanan** ✅ | Repo archived ✅ | — | **REJECT** |
| Referensi S | Rilis mingguan ✅ | Sustainable Use License ✅ (fair-code, bukan OSI) — larang embedding komersial | Node.js; SQLite/Postgres | Docker ✅ | ◐ | — | — | README repo ✅ | Direk. 4 GB ❓; idle ~300–500 MB ❓ | **REJECT core / INTEGRATE eksternal** |
| Referensi T | v12.31.10 (10 Apr 25) ❓ | MIT (repo saat ini) ✅; v12 AGPL-3.0 ❓ | Cloud-first | Cloud ✅ | ❌ | — | v12 sunset, tanpa patch ❓ | README repo ✅ | — | **REJECT** |
| Referensi U | 3.6.21 (14 Jan 25) ❓ | Apache 2.0 ✅ | Python ML; Poetry | Stack ML berat | ◐ | — | — | README repo ✅ | Maintenance mode ✅ | **REJECT** |
| Referensi V | v1.13.3 (17 Nov 26) ❓ | MIT ❓ | Python/FastAPI; Postgres+Redis | Docker/pip/uv ❓ | ◐ | — | Tanpa RBAC di OSS ❓; telemetri Segment ❓ | — | Min 2 GB ❓ | **REJECT** |
| Referensi W | 0.84.x ❓ | MIT core ❓; ee proprietary ❓ | Docker; Postgres+Redis | Docker ❓ | ◐ | — | Insiden keamanan 2026 ❓ | — | Min 2 vCPU/4 GB ❓ | **REJECT** |
| Referensi X | v1.881.1 (21 Nov 26) ❓ | AGPLv3 ✅ (+ proprietary di image CE ❓) | Rust+Svelte; Postgres | Server + worker + Postgres ✅ | ◐ | — | Telemetri harian ❓ | Dok self-host ✅ | Min 2 CPU/4 GB ✅ | **REJECT** |

## Tabel 3 — Stack pendukung (ringkasan; detail di trek d)

| Kategori | Kandidat | Versi | Lisensi | Footprint (label) | Keputusan |
|---|---|---|---|---|---|
| Database | SQLite | 3.54.1 (16 Okt 26) ❓ | Public domain ✅ | Library 590–750 KB ✅ | **UTAMA** |
| Database | sqlite-vec | v0.1.9 | MIT OR Apache-2.0 ✅ | In-process | **UTAMA (vektor kecil)** |
| Database | PostgreSQL + pgvector | PG 19 (19 Nov 26) ✅; pgvector v0.8.7 ❓ | PostgreSQL License ✅; pgvector ◐ | — | **ESKALASI** |
| Database | Redis | 8.10.3 ❓ | RSALv2/SSPLv1/AGPLv3 ✅ | — | **REJECT (dependensi wajib)** |
| Database | Valkey | 9.1.3 ❓ | BSD-3-Clause | — | Pengganti Redis bila perlu |
| Database | DuckDB | v2.0.1 ❓ | MIT | — | **REJECT (datastore utama)** |
| Vektor/memori | Qdrant | v1.20.2 ❓ | Apache-2.0 | Min ~1–2 GB RAM ❓; telemetri default ON ❓ | **ALTERNATIF (server)** |
| Vektor/memori | Chroma | 1.5.9 ◐ | Apache-2.0 | Min 2 GB RAM ❓ | **REJECT (server)** |
| Vektor/memori | LanceDB | Rilis 29 Okt 26 ❓ | Apache-2.0 ✅ | In-process | Tertunda (tanpa klien Go) |
| Vektor/memori | mem0 | Py 2.2.1 / TS 3.3.1 ❓ | Apache-2.0 | Library + LLM | Opsional (waspadai open-core) |
| Vektor/memori | Zep | CE tidak dipelihara sejak Apr 25 ❓ | — (Cloud) | — | **REJECT** |
| Vektor/memori | Graphiti | v0.31.2 ❓ | Apache-2.0 | Butuh graph DB | Riset lanjutan (Thread 07) |
| Queue/scheduler | Antrean SQLite in-Core + systemd timer | — (pola) | — | Nol proses tambahan | **UTAMA** |
| Queue/scheduler | NATS JetStream | v2.15.3 ✅ | Apache-2.0 | ~140 MiB (klaster) ❓ | **ALTERNATIF (pub/sub)** |
| Queue/scheduler | River | v0.47.0 ❓ | MPL-2.0 | In-process | Referensi pola |
| Queue/scheduler | BullMQ | v6.5.3 ❓ | MIT | Library + Redis/Postgres | Hanya bila Core Node/Bun |
| Queue/scheduler | RabbitMQ | 4.4.0 ❓ | MPL 2.0 | Min 4 GB RAM ❓ | **REJECT (v0.1)** |
| Observability | Log JSON + metrics + OTel SDK | — (pustaka) | BSD/MIT/Apache-2.0 | Nol proses tambahan | **UTAMA** |
| Observability | Prometheus (+ Grafana) | v3.16.0 ❓; Grafana v13.3.1 ❓ | Apache-2.0; Grafana AGPL-3.0 | ~150–500 MB ❓ | **ALTERNATIF (VPS)** |
| Observability | GlitchTip | v6.1 ❓ | MIT | ~512 MB ❓ | Opsi error tracking |
| Observability | Sentry self-hosted | 26.10.1 ❓ | FSL-1.1-Apache-2.0 | Min 16 GB RAM, ~50 kontainer ❓ | **REJECT** |
| Bahasa Core | Go | 1.27.4 ❓ | BSD-3-Clause | Biner ~8–20 MB; idle ~8–15 MB ❓ | **UTAMA** |
| Bahasa Core | Rust | 1.100.0 ❓ | Apache-2.0 ◐ | Biner ~1–5 MB; idle ~3–15 MB ❓ | **ALTERNATIF** |
| Bahasa Core | Python | 3.14.10 ❓ | PSF License v2 ✅ | Interpreter 12–32 MB ❓ | Runtime skill opsional |
| Bahasa Core | Node.js | 26.13.1 LTS ❓ | MIT | ~44 MB hello.js ❓ | **REJECT (Core)** |
| Bahasa Core | Bun | 1.4.5 ❓ | MIT (+ LGPL/MPL) | Biner ~28–37 MB; idle 14,6 MB ❓ | Pantau via REA |
| Bahasa Core | Zig | 0.17.0 ❓ | MIT | — | **REJECT (Core)**; `zig cc` berguna |
| Packaging | Biner statis + systemd | — (pola) | — | Nol overhead | **UTAMA** |
| Packaging | Podman (+ Quadlet) | 6.1.4 ❓ | Apache-2.0 | Tanpa daemon | **ALTERNATIF** |
| Packaging | Docker Engine | 29.10.0 ❓ | Apache-2.0 | Daemon persisten | Fallback |
| Packaging | Nix / NixOS | Nix 2.36.0 ❓ | LGPL-2.1/MIT | Disk lebih besar | **REJECT (v0.1)** |
| Inferensi lokal | Ollama | — | — | Runtime lokal | **REUSE** |
| Inferensi lokal | llama.cpp | — | MIT | Footprint minimal | **REUSE (cadangan)** |
| Inferensi lokal | LM Studio | — | — | Aplikasi desktop | **REJECT (server)** |

Model/provider dievaluasi terpisah di `EVALUASI-MODEL-PROVIDER.md` (tarif berubah cepat; tabel di sana mencantumkan tanggal tarif per baris).
