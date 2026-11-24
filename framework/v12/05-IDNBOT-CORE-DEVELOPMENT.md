# Thread 05 — IDNBot Core Development
Versi 12.0 — 23 November 2026. Perubahan v12: core alpha selesai (gate review G4 PASS) — agent loop 8 state kanonis, TEE (heuristik v1 + budget), provider Vikey/direct/Ollama/mock, tools + policy, scheduler cron, API G4, skema SQLite v2; koreksi F-G4-01–03; 9 paket test lulus; smoke test end-to-end lulus.

## Mandat
Membangun runtime inti yang dapat menjalankan tugas secara modular, andal, efisien, dan aman.

## Bahasa/runtime Core (ADR-001 — DITERIMA, D-013 Berlaku)
Core ditulis di Go, TANPA framework orkestrasi berat: agent loop, tool calling, retry, dan budget enforcement diimplementasikan langsung di atas klien HTTP OpenAI-compatible (tool calling adalah JSON di atas HTTP — framework menambah bobot dependensi tanpa nilai sepadan untuk satu agen). Fallback bila library terbukti perlu: GoAI SDK (dependensi minimal), lalu Eino (bila butuh graph/multi-agent). Referensi F ditolak (170+ dependensi transitif, pemeliharaan lambat — Thread 01). Dikunci dari baseline 23 Nov 2026 (Go 8 ms / 5,7 MB; Referensi D 4,2 dtk melanggar target startup).

## Aturan dependensi modul
- Core tidak mengimpor dashboard (D-002). Alur dependensi: `dashboard → api → core → gateway/tools/memory/scheduler`; tidak ada dependensi sirkular antar-modul core.
- **Token Efficiency Engine:** dibangun di thread ini (implementasi + kontrak interface); disempurnakan Thread 07 (strategi routing, benchmark, proposal). Perubahan interface butuh persetujuan kedua thread.
- **REA:** thread ini hanya mengonsumsi interface REA yang dimiliki Thread 07; tidak mendefinisikan pipeline REA sendiri.

## Tahapan
A. Runtime: agent/session lifecycle, task loop, input validation, response assembly, cancellation, timeout, error handling, tracing.
B. Model gateway: adapter contract, capability metadata, credential handling, timeout/retry/rate limit/fallback, health, cost telemetry, mock provider.
C. Tools: registry/schema, permission checks, validation, timeout/output limits, cancellation, audit, sandbox.
D. Context/memory: context assembly, session history, memory/retrieval interface, context budget, isolation, lifecycle.
E. Skills/multi-agent: manifests, registry, permission, delegation contract, roles, depth/budget limits, loop detection, cancellation, structured result.
F. Scheduler: persistent jobs, timezone, retry/idempotency, pause/resume/cancel, execution history, approval.

## Task lifecycle
Himpunan state kanonis (satu-satunya daftar yang berlaku; UI dan API tidak menciptakan status task sendiri): `queued`, `running`, `waiting_approval`, `completed`, `failed`, `cancelled`, `expired`, `rejected`. State terminal: `completed`, `failed`, `cancelled`, `expired`, `rejected`.

| Dari | Ke | Pemicu |
|---|---|---|
| `queued` | `running` | Eksekusi dimulai |
| `queued` | `cancelled` | Dibatalkan sebelum mulai |
| `running` | `waiting_approval` | Aksi memerlukan approval |
| `running` | `completed` / `failed` / `cancelled` / `expired` | Selesai / gagal / dibatalkan / timeout |
| `waiting_approval` | `running` | Approval diberikan |
| `waiting_approval` | `rejected` | Approval ditolak (terminal) |
| `waiting_approval` | `expired` | Approval kedaluwarsa (terminal) |
| `waiting_approval` | `cancelled` | Dibatalkan saat menunggu approval |

Transisi di luar tabel ditolak dan dicatat. Seluruh transisi dicatat dengan timestamp, actor, model/provider, budget, dan hasil akhir yang diperlukan untuk audit.

## Budget enforcement
Budget berlaku berlapis: global, per-user/workspace, per-agent, per-task, dan per-provider bila didukung. Tentukan perilaku saat budget habis: stop aman, minta approval untuk tambahan, atau fallback yang masih berada dalam batas. Jangan retry tanpa batas. Pelampauan menghentikan task dengan status jelas, bukan diam-diam.

### Approval enforcement dan race safety
Approval harus terikat pada identitas task, aksi spesifik, target, parameter penting, estimasi biaya, dan batas waktu. Jika payload/target/parameter berubah setelah approval, approval lama tidak berlaku. Eksekusi aksi harus memakai idempotency key; request approval ganda tidak boleh menghasilkan aksi ganda. Penolakan, kedaluwarsa, pencabutan, atau pembatalan menghentikan aksi terkait. Backend memeriksa ulang permission dan status approval tepat sebelum side effect dilakukan.

### Budget accounting
Budget diperiksa sebelum memanggil provider/tool dan diperbarui setelah pemakaian terukur. Gunakan reservasi/atomic check untuk mencegah task paralel melewati limit secara bersamaan. Bila biaya aktual belum tersedia, gunakan estimasi konservatif dan rekonsiliasi setelah respons; tampilkan status `estimated` versus `actual`. Budget global dan task tidak boleh saling menimpa; aturan prioritas harus deterministik dan terdokumentasi.

## Tool safety
Setiap tool mendeklarasikan schema, permission, risk level, side-effect, idempotency, timeout, output limit, dan apakah memerlukan approval. Tool yang mengubah state harus mendukung idempotency key atau mekanisme pencegah duplikasi. Tampilkan ringkasan aksi kepada pengguna sebelum approval.

## Batas loop & delegasi — default konfigurabel
Angka di bawah adalah **default eksperimen**, bukan limit universal. Terapkan sebagai konfigurasi dengan hard ceiling, budget token/waktu, deteksi siklus, cancellation propagation, dan metrik. Uji batas pada workload representatif sebelum dijadikan default rilis.
- Langkah maksimum per task: 25 (default); kedalaman delegasi multi-agent: 2; percobaan retry per panggilan provider: 3 dengan backoff.
- Error memakai taxonomy Thread 04 (`validation`, `provider`, `tool`, `policy_denied`, `timeout`, `resource`, `internal`).

## Error handling
Error internal tidak boleh membocorkan stack trace, credential, prompt internal, atau data sensitif ke pengguna. Retry hanya untuk error transient yang dikenali; gunakan bounded exponential backoff dan jitter. Validation/policy errors tidak di-retry otomatis.

## Token Efficiency Engine — wajib sejak v0.1
Task complexity classification; model routing; context/token budget; selective retrieval/pruning; safe caching; token/cost accounting; controlled fallback; quality guardrail dan escalation ke model kuat. Efisiensi tidak boleh membuang instruksi/konteks penting atau menurunkan kualitas di bawah ambang.

### Quality guardrail
- Skor kualitas minimum per task: ditetapkan Thread 08 lewat rubrik. Nilai **70/100 adalah lantai eksperimen awal**; guardrail produksi harus berbasis kategori task, sample size, confidence, dan dampak kesalahan, ditetapkan setelah baseline.
- Bila optimasi (pruning, kompresi, routing ke model murah) menurunkan skor di bawah ambang pada sampel evaluasi: optimasi dibatalkan untuk jenis task itu, atau dieskalasi ke model kuat. Keputusan dicatat di log efisiensi.
- Instruksi sistem, instruksi pengguna, dan fakta kunci tidak pernah dihapus oleh pruning/kompresi; kompresi yang menghilangkan fakta adalah bug, bukan optimasi. Bila tidak yakin, pertahankan konteks atau eskalasi.

## Security
Least privilege; prompt-injection defenses; secret redaction; tool allowlist/sandbox; rate/concurrency/budget limits; approval untuk aksi konsekuensial; tidak ada modifikasi produksi otonom.
- **Prompt-injection defenses:** pemisahan instruksi sistem vs data tool; konten tool/output eksternal tidak pernah diperlakukan sebagai instruksi; pola injeksi umum diuji regresi (Thread 08).

## Testing
Unit test setiap modul; integration/contract tests untuk provider, storage, tools, scheduler, multi-agent; regression test untuk setiap bug.

## Deliverables
Source Core v0.1; provider gateway; agent/session/task runtime; controlled tools; memory/context; skills/multi-agent sesuai scope; scheduler baseline; Token Efficiency Engine; API docs; tests; changelog/known issues.

## Kriteria selesai
End-to-end task berjalan; provider dapat diganti tanpa mengubah business logic; tool tunduk permission; biaya tercatat; token optimization memiliki quality guardrail; test kritis lulus.
