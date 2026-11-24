# IMPLEMENTATION-CHECKLIST-v5.md — Checklist Eksekusi IDNBot
Versi 5.0 — 22 November 2026
Status awal seluruh item: `OPEN` sampai ada bukti. Checklist ini alat kontrol kerja, bukan pengganti isi Thread 00–08.

## Cara menggunakan
- Setiap item memiliki status `OPEN`, `IN PROGRESS`, `BLOCKED`, atau `DONE`.
- Item hanya `DONE` bila bukti/tautan artefak dicatat. Jangan mengubah status berdasarkan ingatan atau klaim lisan.
- `N/A` hanya boleh digunakan dengan alasan dan persetujuan pemilik proyek.
- Urutan gate mengikuti Thread 00. Jangan melompati hard gate keamanan, privasi, lisensi, atau biaya.

## A. G0 — Discovery dan riset
- [ ] Q1 persona primer dan maksimal dua sekunder diputuskan.
- [ ] Q2 pemakaian pribadi vs distribusi publik diputuskan.
- [ ] Q3 bahasa UI/dokumentasi diputuskan atau diberi status provisional.
- [ ] Q4 tiga use case v0.1 dipilih dan acceptance awal ditulis.
- [ ] Q5 platform utama dan platform best-effort diputuskan.
- [ ] Q6 plafon biaya API bulanan ditetapkan (boleh provisional, tidak boleh kosong sebelum G1).
- [ ] Q7 out-of-scope v0.1 ditetapkan.
- [ ] Q8 definisi keberhasilan kualitatif dicatat.
- [ ] Riset kompetitor/framework/model/provider memiliki sumber primer dan label verifikasi.
- [ ] Lisensi kandidat dan risiko distribusi diperiksa.
- [ ] Baseline hardware/software dan metode benchmark ditetapkan.
- [ ] Catatan gate G0 berisi keputusan, bukti, risiko terbuka, dan syarat.

## B. G1 — Product baseline
- [ ] Product vision dan persona disetujui.
- [ ] Tiga use case v0.1 memiliki journey dan acceptance criteria.
- [ ] Requirement FR/NFR memiliki ID permanen, owner, priority, test method, dependency, status, release target.
- [ ] Scope v0.1 diberi status must-have/should-have/later/excluded.
- [ ] Target angka memiliki label hypothesis/provisional/final dan dasar pengukuran.
- [ ] Budget cap, perilaku saat limit tercapai, dan otoritas perubahan dicatat.
- [ ] Out-of-scope dan non-goals dinyatakan eksplisit.
- [ ] Matriks traceability awal tersedia.
- [ ] Catatan gate G1 disetujui.

## C. G2 — Architecture dan security baseline
- [ ] Diagram konteks, container/component, deployment, dan sequence utama tersedia.
- [ ] Kontrak API/event dan error taxonomy berversi.
- [ ] Threat model dan trust boundaries direview.
- [ ] Permission matrix deny-by-default disetujui.
- [ ] Authn/authz, secrets, network exposure, egress, audit, dan rate/budget controls dirancang.
- [ ] Data classification, data lifecycle, retention, export/delete, dan backup dirancang.
- [ ] Sandbox ADR diputuskan; arbitrary code execution tetap nonaktif bila isolasi belum memadai.
- [ ] Database/storage, runtime, deployment, observability, dan packaging memiliki ADR.
- [ ] Risiko residual dan pengecualian memiliki owner serta expiry date.
- [ ] Catatan gate G2 disetujui.

## D. G3 — Engineering ready
- [ ] Repository, branch policy, code review, dan release tagging tersedia.
- [ ] Toolchain dan dependency lockfile tersedia.
- [ ] Bootstrap idempotent berhasil pada environment bersih.
- [ ] CI menjalankan format/lint/type/unit/contract/build/security scan.
- [ ] Mock provider dapat mensimulasikan success, timeout, rate limit, auth failure, malformed response, dan outage.
- [ ] Structured logging, correlation ID, health/readiness, config validation, dan graceful shutdown tersedia.
- [ ] Secret tidak tersimpan di repository/log/artefak.
- [ ] Platform yang didukung diuji secara eksplisit.
- [ ] Catatan gate G3 disetujui.

## E. G4 — Core alpha
- [ ] Task lifecycle, cancellation, timeout, dan error handling bekerja.
- [ ] Provider adapter contract dan fallback teruji.
- [ ] Budget enforcement global/workspace/agent/task/provider teruji termasuk concurrency.
- [ ] Tool registry, schema validation, permission, approval, idempotency, dan audit teruji.
- [ ] Memory/session isolation dan lifecycle teruji.
- [ ] Token Efficiency Engine aktif dengan quality guardrail.
- [ ] Mock dan test suite tidak memerlukan API berbayar.
- [ ] Tidak ada bypass approval melalui API langsung.
- [ ] Catatan gate G4 disetujui.

## F. G5 — Feature complete dan UX validated
- [ ] Seluruh requirement must-have memiliki implementasi dan test evidence.
- [ ] Dashboard P0 menampilkan task, approval, status, dan biaya.
- [ ] Pengguna dapat menghentikan task dan memahami status akhir.
- [ ] Aksi berisiko menampilkan target, konsekuensi, data keluar, dan biaya.
- [ ] UI tidak membocorkan secret, data pribadi yang tidak relevan, atau chain-of-thought.
- [ ] Uji usability smoke test dan accessibility audit dilakukan.
- [ ] Export/delete dan data lifecycle diuji end-to-end.
- [ ] Catatan gate G5 disetujui.

## G. G6 — Release candidate
- [ ] Functional, regression, security, privacy, performance, resource, dan cost tests lulus.
- [ ] Benchmark membandingkan kualitas sebelum/sesudah optimasi TEE.
- [ ] Tidak ada blocker/critical defect terbuka.
- [ ] Backup/restore, upgrade, migration, dan rollback diuji.
- [ ] Monitoring, alert, incident runbook, RPO/RTO, dan owner operasi siap.
- [ ] Release evidence bundle lengkap dan immutable.
- [ ] Canary plan, observation window, stop condition, dan rollback authority ditetapkan.
- [ ] Go/no-go tercatat dan ditandatangani pihak berwenang.

## H. G7 — Production release
- [ ] Artefak rilis dan checksum diverifikasi.
- [ ] Production config dan secrets dipasang melalui jalur aman.
- [ ] Smoke test pascadeploy lulus.
- [ ] Health, error, latency, cost, resource, provider, dan security events termonitor.
- [ ] Pengguna menerima release notes dan known issues.
- [ ] Post-release review dilakukan dalam observation window.
- [ ] Feedback dan insiden masuk backlog/REA dengan provenance.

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
| EX-001 | Jawaban Q1–Q8 | OPEN | Pemilik proyek | — | — | — |
| EX-002 | Riset dan baseline Thread 01 | OPEN | Thread 01 | — | — | — |
| EX-003 | PRD v0.1 dan scope | OPEN | Thread 02 | — | — | EX-001/002 |
| EX-004 | Architecture/security ADR | OPEN | Thread 03 | — | — | EX-003 |
| EX-005 | Engineering foundation | OPEN | Thread 04 | — | — | EX-004 |
| EX-006 | Core + TEE | OPEN | Thread 05 | — | — | EX-005 |
| EX-007 | Dashboard P0 | OPEN | Thread 06 | — | — | EX-003/005/006 |
| EX-008 | REA pipeline | OPEN | Thread 07 | — | — | EX-002/005 |
| EX-009 | QA/release readiness | OPEN | Thread 08 | — | — | EX-005–008 |

