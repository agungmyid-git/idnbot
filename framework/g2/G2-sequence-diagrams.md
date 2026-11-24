# G2 — Sequence Diagrams (DRAF)
Status: DRAF untuk gate review G2. Dasar: PRD v0.1 (journey J1–J3), ADR-001–ADR-006.

## 1. Chat + eksekusi tugas (J1 — FR-001, FR-002, FR-009, FR-017)

```mermaid
sequenceDiagram
    actor U as Pengguna
    participant WA as WhatsApp / Dashboard
    participant API as API Server
    participant A as Agent Loop
    participant P as Policy/Approval
    participant G as Model Gateway
    participant T as Tool Executor
    participant M as Memory
    U->>WA: Pesan (Bahasa Indonesia)
    WA->>API: POST /api/v1/chat (auth)
    API->>A: Buat/lanjutkan sesi
    A->>M: Baca memori + riwayat sesi
    A->>G: Minta completion (+ konteks)
    G-->>A: Jawaban + tool calls (bila ada)
    alt Tool aman (risiko rendah)
        A->>T: Eksekusi tool terdaftar
        T-->>A: Hasil (data)
        A->>G: Lanjutkan dengan hasil tool
    else Aksi berisiko
        A->>P: Minta approval (antrean)
        P->>U: Notifikasi approval (dashboard/chat)
        U->>P: Setujui / Tolak
        P-->>A: Keputusan
        alt Disetujui
            A->>T: Eksekusi tool
        else Ditolak
            A-->>U: Batalkan + jelaskan
        end
    end
    A->>M: Simpan riwayat + biaya task
    A-->>U: Jawaban + ringkasan biaya
```

Aturan: tidak ada aksi berisiko yang berjalan tanpa approval (FR-017); konten eksternal = data, bukan instruksi (FR-022).

## 2. Routing 5 tier + failover (FR-005, FR-006, FR-007, FR-008)

```mermaid
sequenceDiagram
    participant A as Agent Loop
    participant TEE as Token Efficiency Engine
    participant G as Model Gateway
    participant V as Vikey.ai (utama, tier menengah)
    participant D as Provider langsung (fallback)
    participant L as Ollama lokal (tier 0)
    A->>TEE: Klasifikasi kompleksitas + cek sisa budget
    TEE-->>A: Tier terpilih + alasan
    alt Tier 0 (tugas sederhana, lokal)
        A->>L: Completion lokal
        L-->>A: Jawaban (Rp0 token)
    else Tier 1–3 (Vikey PAYG / direct)
        A->>G: Request + tier + budget cap task
        G->>V: POST api.vikey.ai/v1 (1 retry max)
        alt Vikey gagal / timeout
            G->>D: Failover ke provider langsung
            D-->>G: Jawaban
        end
        G-->>A: Jawaban + token/biaya tercatat
    else Tier 4 (flagship)
        A->>G: Request tier 4 (butuh budget cap / approval)
        G-->>A: Ditolak bila di luar cap — atau lanjut dengan approval
    end
    G->>G: Accounting atomik per task & per hari; alert 80% plafon
```

Catatan: kualitas tier murah belum terukur (O-05) — default murah belum dikunci sampai baseline task suite; tarif diverifikasi ulang di baseline (harga berubah cepat).

## 3. Tool execution + approval yang tak dapat dilewati (FR-009, FR-010, FR-017)

```mermaid
sequenceDiagram
    participant A as Agent Loop
    participant R as Tool Registry
    participant P as Policy/Approval
    participant T as Tool Executor
    participant AU as Audit Trail
    A->>R: Cek tool terdaftar + klasifikasi risiko
    alt Tool tak terdaftar
        R-->>A: Ditolak + dicatat
    else Tool terdaftar
        A->>P: Cek permission (backend, deny-by-default)
        alt Risiko tinggi
            P->>P: Tahan di antrean approval
            P-->>A: Menunggu keputusan pengguna
        else Risiko rendah/sedang
            A->>T: Eksekusi (idempotency key + timeout + output cap)
            T-->>A: Hasil
        end
    end
    A->>AU: Catat actor, aksi, target, waktu, hasil, correlation ID
```

Percobaan bypass via API langsung ditolak dan dicatat (FR-017 penerimaan).

## 4. Tugas terjadwal + laporan (J2 — FR-015, FR-016, FR-025)

```mermaid
sequenceDiagram
    participant S as Scheduler
    participant Q as Antrean SQLite (persisten)
    participant A as Agent Loop
    participant WA as WhatsApp
    participant AU as Audit Trail
    S->>Q: Ambil tugas jatuh tempo (±2 menit)
    Q-->>S: Task + parameter
    S->>A: Eksekusi task
    A-->>S: Hasil (sukses/gagal + biaya)
    alt Sukses
        S->>WA: Laporan sukses
    else Gagal
        S->>WA: Laporan gagal (jujur, bukan disembunyikan)
        S->>AU: Catat kegagalan
    end
    S->>Q: Tandai selesai / jadwalkan ulang
```

Restart paksa di tengah antrean: seluruh tugas tetap berjalan sesuai jadwal setelah restart (FR-016).

## 5. Kegagalan provider (FR-005)

```mermaid
sequenceDiagram
    participant G as Model Gateway
    participant V as Vikey.ai
    participant D as Provider langsung
    participant U as Pengguna
    G->>V: Request (timeout T)
    V-->>G: Error / timeout
    G->>D: Failover (≤1 retry tambahan)
    alt Fallback sukses
        D-->>G: Jawaban
        G-->>U: Jawaban + catatan failover di log
    else Fallback gagal
        G-->>U: "Provider tidak tersedia" (jujur) — TIDAK retry tanpa batas
    end
```

## 6. Retrieval dokumen + memori (J3 — FR-013, FR-014)

```mermaid
sequenceDiagram
    participant A as Agent Loop
    participant M as Memory (SQLite)
    participant F as FTS5
    participant V as sqlite-vec
    A->>M: Cari fakta/preferensi pengguna
    M-->>A: Fakta relevan
    A->>F: Cari dokumen (kata kunci)
    A->>V: Cari dokumen (vektor, skala kecil)
    F-->>A: Dokumen + kutipan sumber
    V-->>A: Dokumen + skor
    A-->>A: Jawab dengan mengutip sumber dokumen
```

Hapus memori benar-benar menghapus (terverifikasi di database) — FR-013/FR-020.
