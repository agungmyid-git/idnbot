# Architecture Decision Records — IDNBot v0.1
Tanggal: 23 November 2026
Status: **DRAF disetujui internal** — ADR-001–ADR-006 ditulis dari riset Thread 01 + baseline terukur + Framework v7; persetujuan formal pemilik dicatat di gate review G1 (Thread 00).
Penulis: Muse (atas perintah pemilik proyek, 23 Nov 2026 — dikerjakan langsung, tanpa delegasi)
Format: mengikuti Thread 03 v7 / TEMPLATES.md T2 (`ADR-NNN | tanggal | judul | konteks | keputusan | konsekuensi | status`).

## Indeks
| ID | Judul | Status |
|---|---|---|
| [ADR-001](ADR-001.md) | Bahasa/runtime utama: Go 1.27+, tanpa framework orkestrasi berat | **Diterima** (dikunci dari baseline; D-013) |
| [ADR-002](ADR-002.md) | Database utama: SQLite (WAL) + sqlite-vec; PostgreSQL eskalasi | Diterima |
| [ADR-003](ADR-003.md) | Gateway provider-agnostic + routing 5 tier | Diterima (tier provisional sampai kualitas tier murah terukur) |
| [ADR-004](ADR-004.md) | v0.1 tanpa eksekusi kode arbitrer — tool allowlist; sandbox ditunda | Diterima |
| [ADR-005](ADR-005.md) | Biner statis Go + systemd di VPSHosting.id VPS Pro; tanpa IPv4 dedicated di awal | Diterima |
| [ADR-006](ADR-006.md) | Log JSON + endpoint metrics + OTel SDK tanpa backend | Diterima |

## Keputusan lintas-ADR yang penting
- **Fork vs build-sendiri: BUILD.** Core tipis Go dibangun sendiri; Referensi D dipakai sebagai referensi perilaku dan pola. Alasan terukur: gateway Referensi D 0.4.2 startup 4,2 dtk (melanggar NFR-003 ≤3 dtk) dan RAM idle 159–172 MB (~65% plafon) — lihat ADR-001.
- **R-11 TERTUTUP.** VPS dasar VPSHosting.id memakai port forwarding (SSH + 40 port bebas); IPv4 dedicated +Rp20.000/bln. Keputusan: mulai tanpa add-on (ADR-005). Thread 03 v7 masih menulis R-11 sebagai "terbuka" — koreksi ini masuk ke framework v8.
- **Stack v0.1 (satu kalimat):** Go 1.27 + SQLite (WAL) + sqlite-vec + antrean SQLite in-Core + systemd timer + log JSON/journald + OTel SDK + biner statis + systemd di VPSHosting.id VPS Pro (Ubuntu 24.04 LTS diusulkan).

## Referensi
- PRD: `../prd/PRD-v0.1.md`
- Framework v7: `../v7/` (Thread 00, 03, 05)
- Riset Thread 01: `../research-thread01/` (LAPORAN-RISET.md, PETA-GAP.md, EVALUASI-MODEL-PROVIDER.md, notes/baseline-*.md)
- Keputusan terkait: D-011 (platform), D-012 (larangan mengarang angka anggaran), D-013 (ADR-001 diusulkan → kini diterima)
