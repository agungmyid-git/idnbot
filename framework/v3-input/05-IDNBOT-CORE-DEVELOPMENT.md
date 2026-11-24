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

## Penyempurnaan v3 — kontrol eksekusi dan perilaku gagal

### Task lifecycle
Tetapkan state machine eksplisit: `queued → running → waiting_approval → completed/failed/cancelled/expired`. Transisi tidak sah ditolak. Simpan timestamp, actor, model/provider, budget, dan hasil akhir yang diperlukan untuk audit.

### Budget enforcement
Budget harus berlaku berlapis: global, per-user/workspace, per-agent, per-task, dan per-provider bila didukung. Tentukan perilaku saat budget habis: stop aman, minta approval untuk tambahan, atau fallback yang masih berada dalam batas. Jangan retry tanpa batas.

### Tool safety
Setiap tool mendeklarasikan schema, permission, risk level, side-effect, idempotency, timeout, output limit, dan apakah memerlukan approval. Tool yang mengubah state harus mendukung idempotency key atau mekanisme pencegah duplikasi. Tampilkan ringkasan aksi kepada pengguna sebelum approval.

### Error handling
Error internal tidak boleh membocorkan stack trace, credential, prompt internal, atau data sensitif ke pengguna. Retry hanya untuk error transient yang dikenali; gunakan bounded exponential backoff dan jitter. Validation/policy errors tidak di-retry otomatis.

### Loop dan delegasi
Angka batas v2 (25 langkah, 2 level delegasi, 3 retry) adalah default eksperimen, bukan universal limit. Terapkan sebagai konfigurasi dengan hard ceiling, budget token/waktu, deteksi siklus, cancellation propagation, dan metrik. Uji batas pada workload representatif sebelum dijadikan default rilis.

### TEE quality guardrail
Skor 70/100 v2 hanya ambang awal eksperimen. Guardrail produksi harus berbasis task category, sample size, confidence, dan dampak kesalahan. Instruksi sistem/pengguna dan fakta kritis tidak boleh dihapus oleh compression; bila tidak yakin, pertahankan konteks atau eskalasi.
