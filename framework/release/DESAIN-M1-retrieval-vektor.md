# Desain M1 v0.2: Retrieval Vektor (FR-014) — DRAF

**Tanggal:** 24 November 2026
**Status:** DRAF — desain siap, implementasi menunggu keputusan scope v0.2
(setelah v0.1 lulus G7). Menutup DEF-001 (retrieval memori FTS5 80%).
**Dasar:** spike sqlite-vec 23 Nov 2026 (terbukti: vec0 bekerja dengan
modernc murni-Go, tanpa CGO) + riset model embedding 24 Nov 2026.

## Masalah
FTS5 hanya mencocokkan kata persis. "Apa pekerjaan saya?" tidak menemukan
fakta "pengembang perangkat lunak" — celah sinonim yang membuat benchmark
memori 8/10. Retrieval vektor menemukan kemiripan makna, bukan kata.

## Keputusan desain

### 1. Embedding lokal via Ollama (default)
- Provider embedding = Ollama lokal (`POST /api/embeddings`), Rp0, tanpa
  API key, data tidak keluar dari VPS.
- **Model default (rekomendasi): `qwen3-embedding:0.6b`** — 1024 dimensi,
  konteks 32K, 639 MB, ~1 GB RAM, Apache-2.0, MTEB eng v2 70,70,
  multilingual 64,33 (penting: konten pengguna berbahasa Indonesia).
- Cadangan ringan: `nomic-embed-text` — 768 dimensi, 8K konteks, 274 MB,
  MTEB ~62,28 (lebih hemat RAM, kualitas multilingual lebih rendah).
- Model + dimensi dapat diatur env (`IDNBOT_EMBED_MODEL`,
  `IDNBOT_EMBED_DIMS`); ganti model = backfill ulang (wajib, karena vektor
  antar-model tidak sebanding).
- **RAM VPS Pro (4 GB):** qwen3:4b (chat tier 0, ~3 GB) + model embedding
  (~1 GB) TIDAK harus residen bersamaan — Ollama memuat model saat dipakai
  dan melepasnya setelah `keep_alive` (default 5 menit). Embedding dihitung
  saat simpan (jarang) + sekali per kueri, jadi pemakaian bergantian muat.
  Tetap ukur di VPS sebelum mengandalkan konfigurasi ini.

### 2. Embedding via API: BELUM TERVERIFIKASI
- Pencarian 24 Nov 2026 tidak menemukan bukti Vikey.ai menyediakan
  endpoint embeddings (hasil pencarian mengarah ke layanan lain: Vikky,
  Viablelab, Vibiz, Venice, Voyage — bukan vikey.ai).
- Desain memakai interface `Embedder` sehingga provider API bisa ditambah
  nanti BILA terverifikasi lewat `GET /v1/models` Vikey setelah API key ada.
  Sampai saat itu, API embedding bukan bagian dari M1.

### 3. Skema (migrasi v4, forward-only)
- Tabel virtual vec0 berdampingan dengan FTS5:
  `memories_vec USING vec0(embedding float[1024])` (rowid = id memori);
  pola sama untuk `documents`/`document_chunks` (FR-014).
- Backfill: saat M1 pertama berjalan, hitung embedding untuk memori yang
  sudah ada (sekali, latar belakang, progres di log).
- Simpan baru: embedding dihitung saat `Save` (gagal embedding → simpan
  tetap jalan, vektor ditandai hilang dan dicoba lagi nanti — FTS5 tetap
  berfungsi).

### 4. Retrieval hybrid
- Kueri → embed sekali → ambil top-k dari vec0 (jarak) + top-k dari FTS5
  (kata) → gabung dengan reciprocal rank fusion, dedup → konteks untuk loop
  agen (menggantikan Search FTS5 saja di `buildHistory`).
- **Degradasi anggun:** bila Ollama/model tidak ada, pencarian tetap jalan
  FTS5 saja — retrieval vektor tidak boleh merusak pencarian yang sudah ada.

### 5. Kriteria penerimaan M1
- Benchmark memori 10 kasus ≥90% dengan model live (dua kasus sinonim
  "pekerjaan"/"hobi" harus lulus).
- Latensi pencarian <1 detik pada 1.000 memori (diukur di VPS).
- FTS5-only tetap bekerja saat Ollama mati (tes degradasi).

## Yang masih diputuskan saat M1 dimulai
- Model final (rekomendasi qwen3-embedding:0.6b vs nomic-embed-text).
- Strategi backfill (sekali saat start vs bertahap).
- Apakah dokumen (FR-014) ikut M1 atau dipisah ke tonggak berikut.

## Sumber (24 Nov 2026)
- Perbandingan model embedding lokal: d-central.tech, maximem.ai
  (13 Okt 2026), dokumentasi Memorizer, issue Recall #107.
- Vikey embeddings: tidak ditemukan bukti (pencarian web 24 Nov 2026).
