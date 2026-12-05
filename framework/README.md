> **Arsip fase perancangan (23–24 Nov 2026, v0.1).** Dokumen di folder `framework/` mencatat riset, rancangan, dan gerbang mutu awal (G0–G7) dan **tidak diperbarui lagi**. Kondisi terkini IDNBot: [`CHANGELOG.md`](../CHANGELOG.md), [`docs/ROADMAP.md`](../docs/ROADMAP.md), dan [`docs/SECURITY.md`](../docs/SECURITY.md).

# Dokumentasi Framework IDNBot

Seluruh materi perancangan IDNBot: spesifikasi, riset, gate review, PRD,
ADR, dan dokumen rilis. Versi terbaru: **v19** (lihat
`v19/README-INDEX-v19.md`).

## Isi folder
- `00-*.md`–`08-*.md` — sembilan dokumen mandat awal (Thread 00–08).
- `v2/`–`v19/` — snapshot framework berversi (immutable setelah dirilis;
  perubahan masuk ke versi berikutnya).
- `v3-input/`, `v5-input/` — masukan versi dari AI lain (arsip).
- `prd/` — PRD v0.1 + usulan O-04.
- `adr/` — ADR-001–006.
- `g2/` — deliverable desain G2 (arsitektur C4, ERD, kontrak API, threat
  model, matriks izin, traceability).
- `gate-reviews/` — catatan gate review G0–G6 + penutupan kondisi.
- `release/` — usulan retensi, panduan VPS/Vikey, peta jalan v0.2, desain
  M1, release notes draf, checklist UAT.
- `research-thread01/` — laporan riset Thread 01 + catatan baseline.
- `baseline-go/` — program baseline Go (sumber saja).
- `github-push-notes.md` — catatan tiap push snapshot ke GitHub (salinan
  di sini tertinggal satu push dari catatan kanonis, karena dicatat
  setelah push).

## Yang sengaja tidak ada di sini
- Biner hasil build baseline (`baseline-go/*-bin`, ~21 MB) — artefak build,
  sumbernya ada.
- Lingkungan virtual Referensi D (`refd`) — artefak lingkungan
  uji, bukan materi proyek. Hasil baselinenya ada di
  `research-thread01/notes/baseline-refd-2026-11-23.md`.

## Catatan sinkronisasi
Salinan kanonis folder ini hidup di luar repo dan disalin ke sini setiap
tonggak (milestone), lalu di-push sebagai snapshot. Push snapshot tidak
menyebarkan penghapusan berkas — berkas yang dihapus lokal tetap ada di
GitHub sampai dihapus terpisah.
