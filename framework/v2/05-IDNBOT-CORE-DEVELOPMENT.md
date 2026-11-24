# Thread 05 — IDNBot Core Development
Versi 2.0 — 22 November 2026. Perubahan v2: kepemilikan TEE & REA dinyatakan; ambang quality guardrail sementara; aturan dependensi modul; error taxonomy; batas loop/anggaran eksplisit.

## Mandat
Membangun runtime inti yang dapat menjalankan tugas secara modular, andal, efisien, dan aman.

## Aturan dependensi modul (v2)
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

### Batas loop & anggaran (v2 — nilai awal, dapat diubah lewat konfigurasi)
- Langkah maksimum per task: 25 (default); kedalaman delegasi multi-agent: 2; percobaan retry per panggilan provider: 3 dengan backoff.
- Budget token per task dan budget biaya harian: dapat dikonfigurasi; pelampauan menghentikan task dengan status jelas, bukan diam-diam.
- Error memakai taxonomy Thread 04 (`validation`, `provider`, `tool`, `policy_denied`, `timeout`, `resource`, `internal`).

## Token Efficiency Engine — wajib sejak v0.1
Task complexity classification; model routing; context/token budget; selective retrieval/pruning; safe caching; token/cost accounting; controlled fallback; quality guardrail dan escalation ke model kuat. Efisiensi tidak boleh membuang instruksi/konteks penting atau menurunkan kualitas di bawah ambang.

### Quality guardrail — ambang sementara (v2)
- Skor kualitas minimum per task: ditetapkan Thread 08 lewat rubrik; nilai awal **70/100** pada benchmark internal hingga ada baseline.
- Bila optimasi (pruning, kompresi, routing ke model murah) menurunkan skor di bawah ambang pada sampel evaluasi: optimasi dibatalkan untuk jenis task itu, atau dieskalasi ke model kuat. Keputusan dicatat di log efisiensi.
- Instruksi sistem, instruksi pengguna, dan fakta kunci tidak pernah dihapus oleh pruning/kompresi; kompresi yang menghilangkan fakta adalah bug, bukan optimasi.

## Security
Least privilege; prompt-injection defenses; secret redaction; tool allowlist/sandbox; rate/concurrency/budget limits; approval untuk aksi konsekuensial; tidak ada modifikasi produksi otonom.
- **Prompt-injection defenses (v2):** pemisahan instruksi sistem vs data tool; konten tool/output eksternal tidak pernah diperlakukan sebagai instruksi; pola injeksi umum diuji regresi (Thread 08).

## Testing
Unit test setiap modul; integration/contract tests untuk provider, storage, tools, scheduler, multi-agent; regression test untuk setiap bug.

## Deliverables
Source Core v0.1; provider gateway; agent/session/task runtime; controlled tools; memory/context; skills/multi-agent sesuai scope; scheduler baseline; Token Efficiency Engine; API docs; tests; changelog/known issues.

## Kriteria selesai
End-to-end task berjalan; provider dapat diganti tanpa mengubah business logic; tool tunduk permission; biaya tercatat; token optimization memiliki quality guardrail; test kritis lulus.
