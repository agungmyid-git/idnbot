# IMPLEMENTATION-CHECKLIST-v19.md — Checklist Eksekusi IDNBot
Versi 19.0 — 24 November 2026. Perubahan v19: COND-G6-001(a) DITUTUP (retensi final diimplementasikan + di-push); uji E2E O-04 lulus; desain M1 ditulis; status board diperbarui (EX-005, EX-008).
Status awal seluruh item: `PROPOSED` sampai ada bukti. Checklist ini alat kontrol kerja, bukan pengganti isi Thread 00–08.

## Cara menggunakan
- Setiap item memiliki status `PROPOSED`, `IN PROGRESS`, `BLOCKED`, atau `APPROVED` (kosakata Thread 00).
- Item hanya `APPROVED` bila bukti/tautan artefak dicatat. Jangan mengubah status berdasarkan ingatan atau klaim lisan.
- `N/A` hanya boleh digunakan dengan alasan dan persetujuan pemilik proyek.
- Catatan gate memakai template T6 (`TEMPLATES.md`) dengan keputusan `PASS`, `PASS WITH CONDITIONS`, atau `FAIL`; kondisi dicatat di register kondisi gerbang Thread 00.
- Urutan gate mengikuti Thread 00. Jangan melompati hard gate keamanan, privasi, lisensi, atau biaya.

## A. G0 — Discovery dan riset
- [ ] Q1 persona primer dan maksimal dua sekunder diputuskan.
- [ ] Q2 pemakaian pribadi vs distribusi publik diputuskan.
- [ ] Q3 bahasa UI/dokumentasi diputuskan atau diberi status provisional ("terjawab" = `answered` atau `provisional`; `open` berarti belum terjawab — Thread 02).
- [ ] Q4 tiga use case v0.1 dipilih dan acceptance awal ditulis.
- [x] Q5 platform utama dan platform best-effort diputuskan. — APPROVED (D-011: VPSHosting.id VPS Pro; STB best effort; bukti: harga terverifikasi dari vpshosting.id, 22 Nov 2026).
- [x] Q6 plafon biaya API bulanan ditetapkan (boleh provisional, tidak boleh kosong sebelum G1). — APPROVED provisional (D-014, 23 Nov 2026: Rp100.000/bln hybrid Vikey PAYG + direct; ditinjau ulang setelah 30 hari pemakaian).
- [ ] Q7 out-of-scope v0.1 ditetapkan.
- [ ] Q8 definisi keberhasilan kualitatif dicatat.
- [x] Riset kompetitor/framework/model/provider memiliki sumber primer dan label verifikasi. — APPROVED (bukti: `research-thread01/`, 200 sumber, 22 Nov 2026; koreksi K-01–K-05 di Thread 01 v7).
- [x] Lisensi kandidat dan risiko distribusi diperiksa. — APPROVED (bukti: `LAPORAN-RISET.md` §3–5; review eksternal lisensi tetap wajib sebelum G1).
- [x] Baseline hardware/software dan metode benchmark ditetapkan. — APPROVED (bukti: `RENCANA-BASELINE.md`; Go + Referensi D terukur 23 Nov 2026 — `notes/baseline-go-r11-2026-11-23.md`, `notes/baseline-refd-2026-11-23.md`; kualitas tier murah + biaya per task masih terbuka).
- [x] Audit ekosistem agen Go dilakukan; ADR-001 diusulkan (D-013). — APPROVED (bukti: Thread 01 v7; Referensi F ditolak, fallback GoAI SDK → Eino).
- [x] Verifikasi IPv4 publik VPSHosting.id: termasuk paket atau add-on +Rp20.000/bln (R-11) — sebelum order. — APPROVED (R-11 TERTUTUP 23 Nov 2026: port forwarding; add-on +Rp20.000/bln, tidak dipakai di awal — ADR-005).
- [ ] VPS Pro dipesan dan smoke test instalasi + startup lulus (Thread 08).
- [x] PRD v0.1 selesai (25 FR + 10 NFR) — APPROVED (disetujui pemilik 23 Nov 2026, COND-002 ditutup; PRD v0.1 baseline G1).
- [x] ADR-001–ADR-006 selesai — APPROVED sebagai artefak (23 Nov 2026); ADR-001 dikunci (D-013 Berlaku); tinjau formal di G2.
- [x] Gate review G0 + G1 dilakukan — keduanya PASS WITH CONDITIONS (23 Nov 2026; `gate-reviews/G0-G1-2026-11-23.md`); COND-001–COND-004 DITUTUP 23 Nov 2026, 07.34 WIB — kedua gerbang kini PASS penuh.
- [x] Keputusan lisensi/distribusi dibuat — APPROVED (D-015, 23 Nov 2026: open source, lisensi permissive; pilihan MIT vs Apache-2.0 DITUNDA ke rilis publik pertama; repo PRIVAT selama pengembangan (keputusan pemilik 23 Nov 2026)).
- [x] Deliverable G2 disusun (C4, 6 sequence, ERD 16 entitas, 24 endpoint + 10 event, threat model, permission matrix, traceability) — APPROVED (disetujui pemilik 23 Nov 2026, 15.36 WIB).
- [x] Gate review G2 dilakukan — PASS penuh, 23 Nov 2026 (`gate-reviews/G2-2026-11-23.md`); D-G2-01–05 Berlaku; tanpa kondisi.
- [x] Kerangka repo selesai (Go 1.27.4 + SQLite + mock provider + CI + developer guide) — APPROVED (gate review G3, 23 Nov 2026); repo lokal `~/workspace/idnbot/` (git, 17 berkas, commit `012ffff`); smoke test lulus.
- [x] Gate review G3 dilakukan — PASS WITH CONDITIONS, 23 Nov 2026 (`gate-reviews/G3-2026-11-23.md`); COND-G3-001 OPEN (push ke GitHub + Actions hijau, tenggat 30 Nov 2026).
- [x] Core alpha selesai (agent loop, TEE, provider nyata, tools, scheduler, API G4, skema v2) — APPROVED (gate review G4, 23 Nov 2026); repo `~/workspace/idnbot/` (git, 35 berkas, commit `aa2d3e5`); 9 paket test lulus; smoke test end-to-end lulus.
- [x] Gate review G4 dilakukan — PASS penuh, 23 Nov 2026 (`gate-reviews/G4-2026-11-23.md`); tanpa kondisi baru.
- [x] Feature complete selesai (dashboard P0, memori + FTS5, kanal WhatsApp, handler async, audit, ekspor) — APPROVED (gate review G5, 23 Nov 2026); repo `~/workspace/idnbot/` (git, 42 berkas, commit `13a8ddd`); 11 paket test lulus; smoke test end-to-end lulus.
- [x] Gate review G5 dilakukan — PASS WITH CONDITIONS, 23 Nov 2026 (`gate-reviews/G5-2026-11-23.md`); COND-G5-001 OPEN (verifikasi live WhatsApp, tenggat 30 Nov 2026).
- [x] FR Should (FR-011 skills Markdown, FR-014 retrieval dokumen, FR-025 Telegram) diputuskan DITUNDA ke v0.2 (D-G5-01).
- [x] Release candidate v0.1-rc1 selesai (autentikasi Bearer, backup/restore, benchmark injeksi + memori, artefak deployment VPS, runbook, penilaian keamanan, defect register, manifest rilis) — APPROVED (gate review G6, 23 Nov 2026); repo `~/workspace/idnbot/` (git, 51 berkas, commit `6e771ec`); 12 paket test lulus; govulncheck bersih; smoke test auth + backup/restore lulus.
- [x] Gate review G6 dilakukan — PASS WITH CONDITIONS, 23 Nov 2026 (`gate-reviews/G6-2026-11-23.md`); COND-G6-001 OPEN (keputusan retensi + API key + publik/privat + lisensi, tenggat 30 Nov 2026).
- [ ] Catatan gate G0 (template T6) diputuskan: PASS / PASS WITH CONDITIONS / FAIL; berisi keputusan, bukti, risiko terbuka, dan syarat.

## B. G1 — Product baseline
- [ ] Product vision dan persona disetujui.
- [ ] Tiga use case v0.1 memiliki journey dan acceptance criteria.
- [ ] Requirement FR/NFR memiliki ID permanen, owner, priority, test method, dependency, status, release target.
- [ ] Scope v0.1 diberi status must-have/should-have/later/excluded.
- [ ] Target angka memiliki label hypothesis/provisional/final dan dasar pengukuran.
- [ ] Budget cap, perilaku saat limit tercapai, dan otoritas perubahan dicatat.
- [ ] Worksheet anggaran biaya (T11) diisi: biaya variabel vs tetap, plafon, alert, perilaku saat limit.
- [ ] Out-of-scope dan non-goals dinyatakan eksplisit.
- [ ] Matriks traceability awal tersedia.
- [ ] Catatan gate G1 (template T6) diputuskan: PASS / PASS WITH CONDITIONS / FAIL.

## C. G2 — Architecture dan security baseline
- [ ] Diagram konteks, container/component, deployment, dan sequence utama tersedia.
- [ ] Kontrak API/event dan error taxonomy berversi.
- [ ] Threat model dan trust boundaries direview.
- [ ] Pemetaan ancaman → kontrol baseline tersedia; tidak ada ancaman tanpa kontrol.
- [ ] Permission matrix deny-by-default disetujui.
- [ ] Authn/authz, secrets, network exposure, egress, audit, dan rate/budget controls dirancang.
- [ ] Data classification, data lifecycle, retention, export/delete, dan backup dirancang.
- [ ] Sandbox ADR diputuskan; arbitrary code execution tetap nonaktif bila isolasi belum memadai.
- [ ] Database/storage, runtime, deployment, observability, dan packaging memiliki ADR.
- [ ] Risiko residual dan pengecualian memiliki owner serta expiry date.
- [ ] Catatan gate G2 (template T6) diputuskan: PASS / PASS WITH CONDITIONS / FAIL.

## D. G3 — Engineering ready
- [ ] Repository, branch policy, code review, dan release tagging tersedia.
- [ ] Toolchain dan dependency lockfile tersedia.
- [ ] Bootstrap idempotent berhasil pada environment bersih.
- [ ] CI menjalankan format/lint/type/unit/contract/build/security scan.
- [ ] Mock provider dapat mensimulasikan success, timeout, rate limit, auth failure, malformed response, dan outage.
- [ ] Structured logging, correlation ID, health/readiness, config validation, dan graceful shutdown tersedia.
- [ ] Secret tidak tersimpan di repository/log/artefak.
- [ ] Platform yang didukung diuji secara eksplisit.
- [ ] Catatan gate G3 (template T6) diputuskan: PASS / PASS WITH CONDITIONS / FAIL.

## E. G4 — Core alpha
- [ ] Task lifecycle, cancellation, timeout, dan error handling bekerja.
- [ ] State machine task sesuai himpunan kanonis Thread 05 (8 state + tabel transisi); tidak ada status task di luar daftar.
- [ ] Provider adapter contract dan fallback teruji.
- [ ] Budget enforcement global/workspace/agent/task/provider teruji termasuk concurrency.
- [ ] Tool registry, schema validation, permission, approval, idempotency, dan audit teruji.
- [ ] Memory/session isolation dan lifecycle teruji.
- [ ] Token Efficiency Engine aktif dengan quality guardrail.
- [ ] Mock dan test suite tidak memerlukan API berbayar.
- [ ] Tidak ada bypass approval melalui API langsung.
- [ ] Catatan gate G4 (template T6) diputuskan: PASS / PASS WITH CONDITIONS / FAIL.

## F. G5 — Feature complete dan UX validated
- [ ] Seluruh requirement must-have memiliki implementasi dan test evidence.
- [ ] Dashboard P0 menampilkan task, approval, status, dan biaya.
- [ ] Pengguna dapat menghentikan task dan memahami status akhir.
- [ ] Aksi berisiko menampilkan target, konsekuensi, data keluar, dan biaya.
- [ ] UI tidak membocorkan secret, data pribadi yang tidak relevan, atau chain-of-thought.
- [ ] Uji usability smoke test dan accessibility audit dilakukan.
- [ ] Export/delete dan data lifecycle diuji end-to-end.
- [ ] Catatan gate G5 (template T6) diputuskan: PASS / PASS WITH CONDITIONS / FAIL.

## G. G6 — Release candidate
- [x] Functional, regression, security, privacy, performance, resource, dan cost tests lulus. — APPROVED (12 paket test lulus; govulncheck bersih; 23 Nov 2026).
- [x] Benchmark membandingkan kualitas sebelum/sesudah optimasi TEE. — APPROVED sebagian (benchmark injeksi 3/3 + memori 8/10, mock; perbandingan kualitas tier berbayar menunggu API key).
- [x] Tidak ada blocker/critical defect terbuka. — APPROVED (defect register G6: 0 blocker/critical).
- [x] Backup/restore, upgrade, migration, dan rollback diuji. — APPROVED (backup/restore di G6; rollback diuji di persiapan G7 — biner G5 berjalan dari backup G7-prep).
- [x] Monitoring, alert, incident runbook, RPO/RTO, dan owner operasi siap. — APPROVED sebagian (metrik Prometheus nyata + alert plafon 80% + RUNBOOK.md; monitoring aktif di VPS menunggu deployment).
- [x] Release evidence bundle lengkap dan immutable. — APPROVED (release manifest v0.1-rc1 + draf release notes; ZIP repo G7 b4b1215b5d6b7e1e9c6003eebd63569d).
- [ ] Canary plan, observation window, stop condition, dan rollback authority ditetapkan.
- [ ] Go/no-go tercatat dan ditandatangani pihak berwenang.
- [ ] Seluruh kondisi PASS WITH CONDITIONS dari gate sebelumnya tertutup (dengan bukti) atau diterima ulang secara eksplisit. — COND-G3-001 DITUTUP 23 Nov 2026; COND-G5-001 + COND-G6-001 masih OPEN (tenggat 30 Nov 2026).

## H. G7 — Production release
- [ ] Artefak rilis dan checksum diverifikasi.
- [ ] Production config dan secrets dipasang melalui jalur aman.
- [ ] Smoke test pascadeploy lulus.
- [ ] Health, error, latency, cost, resource, provider, dan security events termonitor.
- [ ] Pengguna menerima release notes dan known issues.
- [ ] Post-release review dilakukan dalam observation window.
- [ ] Feedback dan insiden masuk backlog/REA dengan provenance.
- [ ] Catatan gate G7 (template T6) diputuskan: PASS / PASS WITH CONDITIONS / FAIL. — Penilaian kesiapan 23 Nov 2026 (`gate-reviews/G7-2026-11-23.md`): G7 BELUM DAPAT LULUS; 7 blocker (VPS, push GitHub, WhatsApp live, retensi, API key, observasi, penguji non-teknis).

## I. Definition of Done untuk setiap task engineering
- [ ] Requirement/issue memiliki tujuan dan acceptance criteria.
- [ ] Perubahan sekecil mungkin dan tidak memperluas scope diam-diam.
- [ ] Test sesuai risiko ditambahkan atau alasan tidak menambah test dicatat.
- [ ] Security/privacy impact dipertimbangkan.
- [ ] Dokumentasi, changelog, dan migration diperbarui bila relevan.
- [ ] Tidak ada secret, data sensitif, atau artefak sementara yang ikut ter-commit.
- [ ] Bukti test dan commit/PR dicatat.
- [ ] Reviewer/approval sesuai tingkat risiko tercatat.

## J. Status board
| ID | Item / keputusan | Status | Owner | Due date | Evidence / link | Blocker |
|---|---|---|---|---|---|---|
| EX-001 | Jawaban Q1–Q8 | APPROVED | Pemilik proyek | — | Semua terjawab: Q1–Q5, Q7–Q8 answered; Q6 provisional (D-014); dikonfirmasi pemilik 23 Nov 2026 | — |
| EX-002 | Riset dan baseline Thread 01 | IN PROGRESS | Thread 01 | — | Riset selesai: `research-thread01/` (200 sumber); Go + Referensi D terukur 23 Nov 2026; kualitas tier murah + biaya/task terbuka | EX-001/EX-010 |
| EX-003 | PRD v0.1 dan scope | APPROVED | Thread 02 | — | PRD v0.1 disetujui pemilik 23 Nov 2026 (baseline G1) | EX-001/002 |
| EX-004 | Architecture/security ADR | APPROVED | Thread 03 | — | ADR-001–006 + deliverable G2 disetujui; gate review G2 PASS (23 Nov 2026); D-G2-01–05 Berlaku | EX-003 |
| EX-005 | Engineering foundation | APPROVED | Thread 04 | — | Repo `~/workspace/idnbot/` (git, 53 berkas); Go 1.27.4 dipin; CI workflow hijau di GitHub (run #1, 2 mnt 3 dtk); rate limit API + izin sesi WA 0600 + biner strip 19,5 MB + dua target biaya O-04 + retensi final; mock provider; DEVELOPER.md; smoke test + E2E O-04 lulus; COND-G3-001 DITUTUP 23 Nov 2026; COND-G6-001(a) DITUTUP 24 Nov 2026 | EX-004 |
| EX-006 | Core + TEE | APPROVED | Thread 05 | — | Agent loop + TEE + provider + tools + scheduler + API G4; gate review G4 PASS (23 Nov 2026) | EX-005 |
| EX-007 | Dashboard P0 | APPROVED | Thread 06 | — | Dashboard P0 + memori + WhatsApp + async; gate review G5 PASS WITH CONDITIONS (23 Nov 2026) | EX-003/005/006 |
| EX-008 | REA pipeline | APPROVED | Thread 07 | — | Benchmark injeksi + memori + throughput SQLite + govulncheck; gate review G6 PASS WITH CONDITIONS (23 Nov 2026); peta jalan v0.2 harness (draf) + desain M1 ditulis; spike sqlite-vec M1 terbukti | EX-002/005 |
| EX-009 | QA/release readiness | IN PROGRESS | Thread 08 | — | Persiapan G7 selesai (metrik + alert + rollback + release notes); penilaian kesiapan G7 23 Nov 2026 — BELUM LULUS | EX-010 + keputusan pemilik |
| EX-010 | Verifikasi IPv4 + order VPS Pro | IN PROGRESS | Thread 04/08 | — | Verifikasi selesai (R-11 tertutup 23 Nov 2026); order VPS belum dilakukan | Keputusan pemilik |
| EX-011 | Pengukuran baseline footprint/kualitas | IN PROGRESS | Thread 01/08 | — | Go + Referensi D terukur; panggilan live pertama via Ollama qwen3:1.7b berhasil 23 Nov 2026 (Rp0; latensi 37–73 dtk di VM; kualitas 1,7B terbatas — DEF-008); kualitas tier berbayar + biaya/task menunggu API key | EX-001/EX-010 |

