# Spike M1 v0.2: sqlite-vec dengan modernc.org/sqlite — TERBUKTI BISA

**Tanggal:** 23 November 2026, ~21:30 WIB
**Pertanyaan:** Bisakah retrieval vektor (FR-014, M1 v0.2) berjalan dengan
driver modernc.org/sqlite murni-Go tanpa CGO — atau harus pindah ke
mattn/go-sqlite3 + CGO (yang merusak biner statis ADR-005)?
**Jawaban: BISA, tanpa CGO.** Terbukti dengan program uji nyata, bukan sekadar
baca dokumentasi.

## Bukti

- `modernc.org/sqlite` v1.63.0 (versi yang sudah dipin IDNBot) memuat subpaket
  `vec/` — sqlite-vec v0.1.9 yang ditranspilasi ke Go, auto-register lewat
  `sqlite3_auto_extension` saat init. Aktivasi: blank import
  `_ "modernc.org/sqlite/vec"`.
- Program uji (CGO_ENABLED=0): `CREATE VIRTUAL TABLE v USING vec0(...)`,
  INSERT 3 vektor, kueri `MATCH` tetangga terdekat → hasil benar
  (rowid=1, distance=0.1414 — sesuai hitungan manual √0,02).
- Biner tetap statis; tidak ada dependensi baru (subpaket dari modul yang sama).

## Implikasi untuk M1 (v0.2)

- **Tidak perlu pindah driver.** Skema: tabel `vec0` berdampingan dengan FTS5;
  retrieval hybrid (FTS5 + vektor) untuk memori/dokumen.
- **Yang masih perlu diputuskan di M1:** model embedding (dimensi vektor —
  memengaruhi skema `float[N]`), dan ambang skala (sisa O-08: pada berapa ribu
  memori FTS5 saja tidak cukup; ukur dengan data nyata).
- **Jalur yang ditolak:** mattn/go-sqlite3 + CGO + load extension (merusak
  biner statis + portabilitas); brute-force cosine di Go atas BLOB (cadangan
  yang valid untuk skala kecil, tetapi tidak diperlukan karena vec0 tersedia).

## Sumber

- `modernc.org/sqlite` v1.63.0, subpaket `vec/` (di module cache lokal).
- CLAUDE.md modernc sqlite (ditemukan via pencarian web 23 Nov 2026).
