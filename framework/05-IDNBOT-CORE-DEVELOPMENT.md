# Thread 05 — IDNBot Core Development
## Mandat
Membangun runtime inti yang dapat menjalankan tugas secara modular, andal, efisien, dan aman.
## Tahapan
A. Runtime: agent/session lifecycle, task loop, input validation, response assembly, cancellation, timeout, error handling, tracing.
B. Model gateway: adapter contract, capability metadata, credential handling, timeout/retry/rate limit/fallback, health, cost telemetry, mock provider.
C. Tools: registry/schema, permission checks, validation, timeout/output limits, cancellation, audit, sandbox.
D. Context/memory: context assembly, session history, memory/retrieval interface, context budget, isolation, lifecycle.
E. Skills/multi-agent: manifests, registry, permission, delegation contract, roles, depth/budget limits, loop detection, cancellation, structured result.
F. Scheduler: persistent jobs, timezone, retry/idempotency, pause/resume/cancel, execution history, approval.
## Token Efficiency Engine — wajib sejak v0.1
Task complexity classification; model routing; context/token budget; selective retrieval/pruning; safe caching; token/cost accounting; controlled fallback; quality guardrail dan escalation ke model kuat. Efisiensi tidak boleh membuang instruksi/konteks penting atau menurunkan kualitas di bawah ambang.
## Security
Least privilege; prompt-injection defenses; secret redaction; tool allowlist/sandbox; rate/concurrency/budget limits; approval untuk aksi konsekuensial; tidak ada modifikasi produksi otonom.
## Testing
Unit test setiap modul; integration/contract tests untuk provider, storage, tools, scheduler, multi-agent; regression test untuk setiap bug.
## Deliverables
Source Core v0.1; provider gateway; agent/session/task runtime; controlled tools; memory/context; skills/multi-agent sesuai scope; scheduler baseline; Token Efficiency Engine; API docs; tests; changelog/known issues.
## Kriteria selesai
End-to-end task berjalan; provider dapat diganti tanpa mengubah business logic; tool tunduk permission; biaya tercatat; token optimization memiliki quality guardrail; test kritis lulus.
