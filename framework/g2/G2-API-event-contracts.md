# G2 — Kontrak API & Event (DRAF)
Status: DRAF untuk gate review G2. Dasar: PRD v0.1, ADR-001–ADR-006, Thread 03 v9.
Versioning: API publik berversi SemVer; base path `/api/v1`. Perubahan breaking menaikkan major + dicatat di changelog + ADR.

## 1. Prinsip kontrak
- Auth: tidak ada endpoint administrasi/API sensitif tanpa autentikasi (baseline #1); token sesi punya masa berlaku + pencabutan; kredensial default dilarang.
- Authorization: deny-by-default; cek permission di backend setiap request (baseline #2), bukan hanya menyembunyikan tombol di UI.
- Idempotency: semua operasi pengubah state menerima `Idempotency-Key` (FR-010).
- Error: format seragam; tidak membocorkan secret, PII lengkap, atau detail internal.
- Timeout & retry: timeout per endpoint (lihat tabel); retry hanya untuk operasi idempotent; gateway ≤1 retry tambahan saat failover (FR-005).
- Audit: setiap aksi tercatat (actor, aksi, target, waktu, hasil, correlation ID) — FR-018.

## 2. REST API v1 (ringkas — kontrak penuh per endpoint di G3/implementasi)
| Method & Path | Deskripsi | FR | Auth | Idempotency | Timeout |
|---|---|---|---|---|---|
| `POST /api/v1/chat` | Kirim pesan, mulai/lanjutkan sesi | FR-001, FR-002 | Token | Ya | 120 dtk |
| `GET /api/v1/chat/{session_id}` | Riwayat sesi 30 hari | FR-004 | Token | — | 10 dtk |
| `POST /api/v1/tasks/{id}/cancel` | Hentikan task (≤5 dtk) | FR-003 | Token | Ya | 10 dtk |
| `GET /api/v1/tasks/{id}` | Status task (state kanonis) | FR-003 | Token | — | 10 dtk |
| `GET /api/v1/tasks` | Daftar task + filter status | FR-003 | Token | — | 10 dtk |
| `GET /api/v1/approvals` | Antrean approval pending | FR-017 | Token | — | 10 dtk |
| `POST /api/v1/approvals/{id}/decide` | Setujui/tolak aksi berisiko | FR-017 | Token | Ya | 10 dtk |
| `GET /api/v1/costs` | Token/biaya harian & bulanan vs plafon | FR-008 | Token | — | 10 dtk |
| `GET /api/v1/costs/tasks/{id}` | Token/biaya per task | FR-008 | Token | — | 10 dtk |
| `GET /api/v1/memory` | Lihat memori pengguna | FR-013 | Token | — | 10 dtk |
| `POST /api/v1/memory` | Simpan fakta/preferensi | FR-013 | Token | Ya | 10 dtk |
| `PATCH /api/v1/memory/{id}` | Koreksi memori | FR-013 | Token | Ya | 10 dtk |
| `DELETE /api/v1/memory/{id}` | Hapus memori (terverifikasi di DB) | FR-013 | Token | Ya | 10 dtk |
| `GET /api/v1/schedules` | Daftar tugas terjadwal | FR-015 | Token | — | 10 dtk |
| `POST /api/v1/schedules` | Buat tugas terjadwal | FR-015 | Token | Ya | 10 dtk |
| `PATCH /api/v1/schedules/{id}` | Ubah jadwal | FR-015 | Token | Ya | 10 dtk |
| `DELETE /api/v1/schedules/{id}` | Hapus jadwal | FR-015 | Token | Ya | 10 dtk |
| `GET /api/v1/tools` | Daftar tool terdaftar + klasifikasi risiko | FR-009 | Token | — | 10 dtk |
| `POST /api/v1/export` | Ekspor seluruh data | FR-020 | Token (Owner) | Ya | 300 dtk |
| `POST /api/v1/data/delete` | Hapus data (sesuai retensi) | FR-020 | Token (Owner) | Ya | 60 dtk |
| `GET /api/v1/audit` | Audit trail | FR-018 | Token | — | 10 dtk |
| `GET /api/v1/settings` | Pengaturan dasar | FR-019 | Token | — | 10 dtk |
| `GET /metrics` | Metrik (ADR-006) | NFR | Token | — | 5 dtk |
| `GET /healthz` | Liveness/readiness | NFR | — | — | 5 dtk |

### Contoh: POST /api/v1/chat
Request:
```json
{ "session_id": "sess_01J...", "message": "Ingatkan saya bayar PLN besok", "channel": "dashboard" }
```
Response 200:
```json
{ "session_id": "sess_01J...", "task_id": "task_01J...", "state": "completed",
  "reply": "...", "cost": { "provider": "vikey", "tier": 1, "model": "luna",
  "input_tokens": 812, "output_tokens": 96, "cost_idr": 4 } }
```
Response error (seragam):
```json
{ "error": { "code": "BUDGET_EXCEEDED", "message": "Plafon harian tercapai; task ditahan, menunggu approval.",
  "correlation_id": "corr_01J...", "retryable": false } }
```

### Kode error kanonis
| Kode | HTTP | Arti |
|---|---|---|
| `UNAUTHENTICATED` | 401 | Token hilang/kedaluwarsa |
| `FORBIDDEN` | 403 | Permission ditolak (deny-by-default) |
| `NOT_FOUND` | 404 | Resource tidak ada |
| `VALIDATION_FAILED` | 422 | Skema input tidak valid |
| `TOOL_NOT_REGISTERED` | 422 | Tool tak terdaftar (FR-009) |
| `APPROVAL_REQUIRED` | 409 | Aksi berisiko menunggu approval |
| `BUDGET_EXCEEDED` | 409 | Plafon tercapai (FR-007) |
| `PROVIDER_UNAVAILABLE` | 502 | Semua provider gagal setelah failover |
| `RATE_LIMITED` | 429 | Rate limit (baseline #8) |

## 3. Kontrak event (internal + webhook keluar, bila ada)
Nama event: `idnbot.<domain>.<action>`, versi di payload (`v: 1`).
| Event | Dipicu oleh | Konsumen | Payload inti |
|---|---|---|---|
| `idnbot.task.started` | Agent Loop | Audit, Dashboard | task_id, correlation_id, waktu |
| `idnbot.task.completed` | Agent Loop | Audit, Dashboard, Biaya | task_id, state, token, cost_idr |
| `idnbot.task.failed` | Agent Loop | Audit, Dashboard | task_id, error code, pesan jujur |
| `idnbot.approval.requested` | Policy | Dashboard, WhatsApp | approval_id, aksi, risiko |
| `idnbot.approval.decided` | Pengguna | Agent Loop, Audit | approval_id, keputusan, decided_by |
| `idnbot.budget.alert80` | Gateway | Dashboard, WhatsApp | pemakaian vs plafon Rp100.000 |
| `idnbot.budget.exceeded` | Gateway | Dashboard, WhatsApp | task ditahan |
| `idnbot.schedule.run` | Scheduler | Agent Loop | scheduled_task_id, run_id |
| `idnbot.provider.failover` | Gateway | Audit, Dashboard | provider asal → cadangan, alasan |
| `idnbot.memory.changed` | Memory | Audit | memory_id, aksi (tanpa isi lengkap di log bila PII) |

Event bersifat at-least-once dengan idempotency key di konsumen; urutan tidak dijamin antar-domain.

## 4. Kontrak antarmodul (ringkas)
| Interface | Pemilik | Konsumen | Kontrak |
|---|---|---|---|
| Token Efficiency Engine | Thread 05 (impl), Thread 07 (strategi) | Gateway | `Classify(task) → tier + alasan`; `RecordOutcome()` |
| REA interface | Thread 07 | Core (v0.x) | Proposal REA → review → rollback; v0.1: interface saja |
| Model Gateway | Thread 05 | Agent Loop | `Complete(req) → resp + usage`; failover ≤1 retry; redaksi PII |
| Tool Registry | Thread 05 | Agent Loop | `GetTool(name) → schema + risk`; hanya tool terdaftar |
| Memory Store | Thread 05 | Agent Loop | `Recall/Save/Correct/Delete`; hapus terverifikasi |
| Scheduler | Thread 05 | Agent Loop | `NextDue() → task`; antrean persisten |

Dilarang mengandalkan struktur internal modul lain secara langsung (Thread 03).

## 5. Contract tests (wajib sebelum G4)
- Setiap endpoint: auth gagal → 401; permission kurang → 403; input tak valid → 422.
- Idempotency: POST ganda dengan key sama → satu efek (FR-010).
- Approval bypass: panggil tool risiko tinggi via API langsung tanpa approval → ditolak + tercatat (FR-017).
- Budget: task melewati plafon tanpa approval → ditolak `BUDGET_EXCEEDED`.
- Failover: matikan provider utama → respons dari cadangan, ≤1 retry tambahan.
