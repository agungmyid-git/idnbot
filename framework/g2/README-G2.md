# Deliverable G2 — Arsitektur & Keamanan
Tanggal: 23 November 2026
Status: **DISETUJUI pemilik 23 Nov 2026, 15.36 WIB ("setuju, lanjutkan sampai tuntas") — gate review G2: PASS.** Disusun Muse atas mandat penuh pemilik (23 Nov 2026, 00.00 WIB) setelah G0+G1 PASS penuh (23 Nov 2026, 07.34 WIB).
Dasar: PRD v0.1 (disetujui, baseline G1), ADR-001–ADR-006 (diterima), Framework v9 Thread 03.
Platform: VPSHosting.id VPS Pro, 2 vCPU / 4 GB RAM / 60 GB NVMe, Rp32.000/bln (D-011, ADR-005).
Budget API: Rp100.000/bln provisional, hybrid Vikey.ai PAYG + direct (D-014, ADR-003).
Lisensi: open source, permissive (D-015); pilihan MIT vs Apache-2.0 menyusul sebelum rilis publik pertama.

## Isi paket
| # | Berkas | Isi | Memenuhi (Thread 03) |
|---|---|---|---|
| 1 | `G2-C4-architecture.md` | Diagram C4 (context, container, component), deployment, sizing resource/biaya | C4 + deployment diagrams |
| 2 | `G2-sequence-diagrams.md` | 6 sequence diagram: chat, routing/failover, tool+approval, scheduled job, provider failure, retrieval | Sequence diagrams |
| 3 | `G2-ERD-data-model.md` | ERD + skema SQLite, klasifikasi data, retensi, migrasi, backup | ERD + data architecture |
| 4 | `G2-API-event-contracts.md` | Kontrak REST + event, error, idempotency, versioning, contract tests | Kontrak API/event |
| 5 | `G2-threat-model.md` | Trust boundaries, ancaman → kontrol baseline, risiko residual | Threat model |
| 6 | `G2-permission-matrix.md` | Matriks peran × aksi + aturan approval | Permission matrix |
| 7 | `G2-traceability.md` | FR/NFR → komponen/kontrak, celah yang tersisa | Kriteria selesai G2 |

## Yang DRAF ini putuskan (DISETUJUI di G2, 23 Nov 2026 — D-G2-01–05 Berlaku)
- D-G2-01: Arsitektur satu proses Core Go (ADR-001) + SQLite WAL in-process (ADR-002); Dashboard P0 adalah klien tipis di atas API Core, bukan proses kedua yang menyimpan state.
- D-G2-02: Kanal WhatsApp v0.1 memakai **polling-first** (ADR-005: tanpa IPv4 dedicated, webhook inbound tidak diandalkan); Telegram Should, ditunda sampai kanal WhatsApp stabil.
- D-G2-03: Kontrak API berversi `/api/v1` + event `idnbot.*`; perubahan breaking menaikkan major (Thread 03).
- D-G2-04: Matriks permission final seperti di `G2-permission-matrix.md` (Owner/Operator/Viewer/Agent).
- D-G2-05: Sandbox tetap **tanpa eksekusi kode arbitrer di v0.1** (ADR-004); tool berjalan sebagai proses OS terisolasi dengan batas resource.

## Yang DRAF ini TIDAK putuskan (tetap terbuka)
- O-04: dua target biaya NFR-006 (Rp500 standar + anggaran kompleks) — menunggu pemilik.
- O-05/O-06: kualitas tier murah & biaya/task pada task suite — menunggu API key + Q4 final (sudah dikonfirmasi, tapi task suite belum dibangun).
- O-08: ambang skala sqlite-vec / throughput antrean — menunggu benchmark.
- O-09: default sandbox Referensi D — tidak relevan lagi untuk v0.1 (ADR-004 menunda sandbox), dicatat tertutup-sebagai-tidak-berlaku untuk v0.1.
- Pilihan lisensi spesifik MIT vs Apache-2.0 — sebelum rilis publik pertama.
- Baseline di VPS target + ARM/STB — menunggu order VPS.

## Cara meninjau (gate review G2)
1. Periksa traceability: setiap FR Must di PRD §4 terpetakan ke ≥1 komponen dan ≥1 kontrak di `G2-traceability.md`.
2. Periksa threat model: setiap ancaman punya ≥1 kontrol baseline (Thread 03 mensyaratkan ini sebelum G2).
3. Periksa permission matrix: tidak ada aksi konsekuensial yang bernilai Allow tanpa Approval untuk peran Agent.
4. Putusan gate: PASS / PASS WITH CONDITIONS / FAIL beserta kondisi dan tenggatnya, dicatat di `gate-reviews/`.

## Riwayat
| Versi | Tanggal | Perubahan |
|---|---|---|
| G2-draf-01 | 23 Nov 2026 | Draf pertama 7 berkas, dari PRD v0.1 + ADR-001–006 + Thread 03 v9. |
| G2 | 23 Nov 2026 | **Disetujui pemilik ("setuju, lanjutkan sampai tuntas") — gate review G2 PASS; D-G2-01–05 Berlaku. Koreksi F-01: ERD berisi 16 entitas, bukan 14 seperti tertulis di ringkasan penyampaian.** |
