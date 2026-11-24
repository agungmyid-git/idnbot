# G2 — ERD & Data Model (DRAF)
Status: DRAF untuk gate review G2. Dasar: PRD v0.1 (FR-012–FR-014, FR-016, FR-018, FR-020), ADR-002 (SQLite WAL + FTS5 + sqlite-vec).

## 1. ERD

```mermaid
erDiagram
    USER ||--o{ SESSION : has
    USER ||--o{ MEMORY : owns
    USER ||--o{ APPROVAL : decides
    SESSION ||--o{ MESSAGE : contains
    SESSION ||--o{ TASK : spawns
    TASK ||--o{ TASK_STEP : has
    TASK ||--o{ TOOL_CALL : makes
    TASK ||--o{ COST_RECORD : incurs
    TASK ||--o{ AUDIT_ENTRY : generates
    SCHEDULED_TASK ||--o{ TASK : triggers
    SCHEDULED_TASK ||--o{ TASK_RUN : has
    MEMORY ||--o{ MEMORY_EMBEDDING : has
    DOCUMENT ||--o{ DOCUMENT_CHUNK : has
    DOCUMENT_CHUNK ||--o{ DOCUMENT_EMBEDDING : has
    TOOL_CALL ||--o{ AUDIT_ENTRY : generates
    APPROVAL ||--o{ AUDIT_ENTRY : generates
    USER {
        string id PK
        string display_name
        string role "Owner/Operator/Viewer"
        string locale "id (utama)"
        datetime created_at
    }
    SESSION {
        string id PK
        string user_id FK
        string channel "whatsapp/telegram/dashboard"
        datetime started_at
        datetime last_active_at
    }
    MESSAGE {
        string id PK
        string session_id FK
        string role "user/assistant/tool"
        text content
        datetime created_at
    }
    TASK {
        string id PK
        string session_id FK "nullable (tugas terjadwal)"
        string scheduled_task_id FK "nullable"
        string state "kanonis 8 state (Thread 05)"
        string title
        datetime created_at
        datetime finished_at
        string correlation_id
    }
    TASK_STEP {
        string id PK
        string task_id FK
        int step_no
        string kind "llm/tool/approval/wait"
        text detail
        datetime created_at
    }
    TOOL_CALL {
        string id PK
        string task_id FK
        string tool_name
        string idempotency_key UK
        string risk_class "low/medium/high"
        text input_json
        text output_json "dibatasi output cap"
        string status
        datetime created_at
    }
    COST_RECORD {
        string id PK
        string task_id FK
        string provider "vikey/direct/local"
        string tier "0-4"
        string model
        int input_tokens
        int output_tokens
        int cost_idr
        datetime created_at
    }
    SCHEDULED_TASK {
        string id PK
        string user_id FK
        string name
        string cron_expr
        text task_template
        string channel
        boolean enabled
        datetime next_run_at
    }
    TASK_RUN {
        string id PK
        string scheduled_task_id FK
        string task_id FK
        string status "success/failed"
        text report
        datetime ran_at
    }
    MEMORY {
        string id PK
        string user_id FK
        string kind "fact/preference/instruction"
        text content
        datetime created_at
        datetime updated_at
    }
    MEMORY_EMBEDDING {
        string memory_id PK_FK
        blob vector "sqlite-vec"
    }
    DOCUMENT {
        string id PK
        string user_id FK
        string title
        string source_path
        datetime indexed_at
    }
    DOCUMENT_CHUNK {
        string id PK
        string document_id FK
        int chunk_no
        text content "FTS5"
    }
    DOCUMENT_EMBEDDING {
        string chunk_id PK_FK
        blob vector "sqlite-vec"
    }
    APPROVAL {
        string id PK
        string task_id FK
        string action
        string risk_class
        string status "pending/approved/rejected/expired"
        string decided_by FK
        datetime requested_at
        datetime decided_at
    }
    AUDIT_ENTRY {
        string id PK
        string actor
        string action
        string target
        string result
        string correlation_id
        datetime created_at "append-only"
    }
```

## 2. Catatan skema
- **Satu penulis:** SQLite WAL, satu proses Core. Throughput antrean belum diukur (O-08) — eskalasi ke PostgreSQL 19 + pgvector bila ambang terukur tercapai (ADR-002).
- **Idempotency:** `TOOL_CALL.idempotency_key` unik — eksekusi ganda menghasilkan satu efek (FR-010).
- **Audit append-only:** `AUDIT_ENTRY` tidak dapat diubah oleh agen (FR-018); tidak menyimpan secret atau chain-of-thought privat (baseline #9).
- **Migrasi:** versioning skema (`schema_version` table); setiap migrasi punya rollback; migrasi diuji sebelum G4.
- **FTS5 + sqlite-vec:** retrieval dokumen skala kecil (FR-014); ambang eskalasi ke Qdrant ditentukan benchmark (O-08).

## 3. Klasifikasi data (Thread 03, T9)
| Kategori | Contoh | Lokasi | Enkripsi | Retensi | Ekspor/Hapus |
|---|---|---|---|---|---|
| Public | Template pesan, dokumentasi | Repo/dokumen | — | — | — |
| Internal | Konfigurasi non-rahasia, log operasional | SQLite + log JSON | Transit (TLS) | 30 hari (contoh, belum kebijakan final) | Ekspor via FR-020 |
| Confidential | Riwayat chat, memori, dokumen pengguna | SQLite | At-rest bila platform mendukung | Sesuai kebijakan pengguna | Ekspor + hapus penuh (FR-020) |
| Personal data | Nama, nomor, alamat (UU PDP) | SQLite | At-rest bila platform mendukung; redaksi sebelum cloud (FR-024) | Minimal, sesuai keperluan | Ekspor + hapus penuh |
| Secret/credential | API key provider, token WhatsApp | Secret store / OS-protected store, **bukan** di SQLite biasa | Wajib; rotasi + pencabutan didukung | Sampai dicabut | Tidak pernah di log/export |

Angka retensi 30/90 hari di template adalah **contoh ilustratif**, bukan kebijakan (Thread 03 v9) — kebijakan retensi final diputuskan sebelum G4.

## 4. Backup & restore (FR-020)
- Backup = salin `idnbot.db` + berkas konfigurasi + secret store (terenkripsi, akses terbatas).
- Restore diuji: skenario restore penuh dari backup sebelum G4; prosedur insiden tersedia (baseline #10).
- Retensi backup selaras dengan proses penghapusan data: backup lama yang berisi data terhapus ikut dihapus sesuai jadwal.
