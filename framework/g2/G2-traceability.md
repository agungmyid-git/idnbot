# G2 — Traceability FR/NFR → Arsitektur (DRAF)
Status: DRAF untuk gate review G2. Dasar: PRD v0.1 §4–§5, ADR-001–ADR-006.

## 1. FR Must → komponen & kontrak
| FR | Komponen (C4) | Kontrak | Sequence | Status desain |
|---|---|---|---|---|
| FR-001 Chat satu agen | Agent Loop, API Server | POST /api/v1/chat | §1 | Terpetakan |
| FR-002 Eksekusi multi-langkah | Agent Loop, Tool Executor | Tool Registry | §1, §3 | Terpetakan |
| FR-003 Hentikan & pantau task | API Server, Agent Loop | POST /tasks/{id}/cancel, GET /tasks | §1 | Terpetakan |
| FR-004 Riwayat sesi | Memory, SQLite (Session, Message) | GET /chat/{session_id} | ERD | Terpetakan |
| FR-005 Gateway + failover | Model Gateway | Kontrak Gateway; event provider.failover | §2, §5 | Terpetakan |
| FR-006 Routing 5 tier | Token Efficiency Engine, Gateway | Kontrak TEE | §2 | Terpetakan (provisional — O-05) |
| FR-007 Budget cap | Gateway (accounting atomik) | Error BUDGET_EXCEEDED; event budget.* | §2 | Terpetakan |
| FR-008 Visibilitas token/biaya | Observability, Dashboard | GET /costs; Cost_Record | §2 | Terpetakan |
| FR-009 Registry tools | Tool Registry | GET /tools; TOOL_NOT_REGISTERED | §3 | Terpetakan |
| FR-010 Idempotency | Tool Executor | Idempotency-Key; TOOL_CALL.idempotency_key | §3 | Terpetakan |
| FR-012 Memori sesi | Memory | Session/Message | §6 | Terpetakan |
| FR-013 Memori persisten | Memory, SQLite | /memory CRUD; hapus terverifikasi | §6 | Terpetakan |
| FR-015 Tugas terjadwal + laporan | Scheduler, Channel Adapter | /schedules; event schedule.run | §4 | Terpetakan |
| FR-016 Antrean persisten | Scheduler, SQLite WAL | Scheduled_Task, Task_Run | §4 | Terpetakan |
| FR-017 Antrean approval | Policy/Approval, Audit | /approvals; APPROVAL_REQUIRED | §1, §3 | Terpetakan |
| FR-018 Audit trail | Audit (append-only) | GET /audit; Audit_Entry | §3 | Terpetakan |
| FR-019 Dashboard P0 | Dashboard (klien tipis) | Seluruh endpoint /api/v1 | — | Terpetakan |
| FR-020 Backup/ekspor/hapus | Core (export/delete) | POST /export, POST /data/delete | ERD §4 | Terpetakan |
| FR-021 Instalasi ≤15 menit | Deployment (biner statis + systemd) | — | C4 §4–§5 | Terpetakan (uji usability di G3) |
| FR-022 Konten eksternal = data | Agent Loop, Policy | — | §1 (TB-7) | Terpetakan |
| FR-023 Tanpa telemetri | Core, Observability | — | TB-6 | Terpetakan |
| FR-024 Redaksi PII | Model Gateway | Kontrak Gateway | §2 | Terpetakan |
| FR-025 WhatsApp (Must) | Channel Adapter (polling-first) | Event schedule.run → WhatsApp | §4 | Terpetakan |

## 2. FR Should → komponen
| FR | Komponen | Status |
|---|---|---|
| FR-011 Skills Markdown | Tool Registry + Skill loader | Terpetakan; skill tak valid ditolak |
| FR-014 Retrieval dokumen | FTS5 + sqlite-vec | Terpetakan; ambang eskalasi O-08 |
| FR-025 Telegram (Should) | Channel Adapter (kedua) | Ditunda sampai WhatsApp stabil (D-G2-02) |

## 3. NFR → keputusan desain
| NFR | Target | Keputusan desain | Bukti |
|---|---|---|---|
| NFR-001 RAM idle ≤256 MB | ≤256 MB | Satu proses Go, tanpa server tambahan | Baseline Go 5,7 MB |
| NFR-002 RAM peak ≤1 GB | ≤1 GB | Batas resource proses tool; budget | Hipotesis — ukur di G3 |
| NFR-003 Startup ≤3 dtk | ≤3 dtk | Biner statis Go; tanpa framework berat | Baseline Go 8 ms |
| NFR-004 Latensi internal p95 ≤5 dtk | ≤5 dtk | Orkestrasi ringan in-process | Hipotesis — ukur di G3 |
| NFR-005 Latensi end-to-end | Dilaporkan | Dipisah dari latensi provider di log | Desain log JSON |
| NFR-006 Biaya/task ≤Rp500 | ≤Rp500 (standar) | Routing 5 tier + budget cap | Hipotesis + O-04 terbuka |
| NFR-007 Task success ≥80% | ≥80% | Benchmark task Thread 08 | Hipotesis — task suite menunggu Q4 |
| NFR-008 Setup ≤15 menit | ≤15 menit | Biner statis + systemd + dokumentasi | Hipotesis — uji usability |
| NFR-009 Uptime ≥99% | ≥99% best effort | systemd restart=always; backup teruji | Hipotesis |
| NFR-010 WCAG 2.1 AA | AA alur utama | Dashboard P0 (Thread 06) | Hipotesis — audit di G5 |

## 4. Celah yang tersisa (untuk gate review G2)
1. **O-04** — dua target biaya NFR-006 belum diputuskan pemilik.
2. **O-05/O-06** — kualitas tier murah & biaya/task belum terukur (butuh API key).
3. **O-08** — ambang sqlite-vec/throughput antrean belum diukur (benchmark G3).
4. **Kebijakan retensi final** — angka 30/90 hari masih contoh ilustratif (Thread 03).
5. **Uji keamanan** (injeksi, bypass approval, failover) — dirancang di G2, dieksekusi di G3–G4.
6. **Pilihan lisensi MIT vs Apache-2.0** — sebelum rilis publik pertama (tidak menghambat G2).

## 5. Kriteria selesai G2 (Thread 03) — penilaian draf
| Kriteria | Penilaian draf |
|---|---|
| Requirement terpetakan | ✅ Semua FR Must/Should terpetakan (§1–§2) |
| Interface dan failure path jelas | ✅ Kontrak API/event + 6 sequence + failure paths C4 §6 |
| Risiko memiliki mitigasi | ✅ Threat model: semua ancaman punya ≥1 kontrol; 7 risiko residual dicatat jujur |
| Keputusan stack & arsitektur tercatat dan disetujui | ⚠️ Tercatat (ADR-001–006 + D-G2-01–05); **persetujuan formal menunggu gate review G2** |
