# Thread 08 — Testing, Deployment & Release
## Mandat
Membuktikan kesiapan rilis serta memastikan IDNBot dapat dipasang, diamankan, dipantau, dipulihkan, dan diperbarui.
## Test strategy
Functional/regression: chat/task, routing/fallback, tools/skills, memory, scheduler, multi-agent, approval/audit, REA, dashboard/API, data lifecycle.
Intelligence quality: ketepatan, kelengkapan, kepatuhan instruksi, konsistensi, tool choice, uncertainty handling, prompt-injection resistance, multi-step success. Gunakan rubrik dan human review untuk sampel penting.
Efficiency: input/output tokens, cost per successful task, model calls, latency median/p95, cache hit, routing quality, before/after quality. Hemat token bukan sukses jika kualitas turun melewati ambang.
Resource/reliability: CPU/RAM idle/peak, storage, startup, network, load/soak, crash recovery, provider outage, retries/idempotency, backup/restore, upgrade/rollback.
Security/privacy: auth, authorization, privilege escalation, secret leakage, injection/tool abuse, isolation, unsafe dependencies/skills, egress, audit, retention.
## Benchmark protocol
Catat versi aplikasi/dependency, hardware/OS/config, model/provider, dataset/prompt, pengulangan, scoring, raw metrics, tanggal, dan keterbatasan. Perbandingan harus adil.
## Acceptance/release gates
Setiap kriteria punya definisi, target, metode ukur, hasil aktual, bukti, pass/fail. Ambang numerik ditetapkan dari baseline. Tidak boleh ada blocker/critical defect terbuka; risiko residual diterima eksplisit.
## Deployment
Reproducible build; versioned artifacts; dependency pinning; installer/container/native service sesuai arsitektur; secure config/secrets; migration; TLS/firewall/minimal exposure; auth/least privilege; health check/smoke test.
## Operations
Pantau uptime, health, CPU/RAM/storage, latency/error, provider health, token/cost per task/agent/model/provider, jobs, approvals, security events. Sediakan structured logs dengan redaction, alert, dashboard, incident runbook.
## Backup/upgrade/rollback
Tentukan data kritis, jadwal/retensi/enkripsi/lokasi backup; uji restore; dokumentasikan migration/compatibility; uji rollback aplikasi dan database; simpan release artifact/config version.
## Release process
Feature freeze; acceptance; regression/benchmark/security; build RC; staging; smoke test/UAT; approval; production rollout; post-deploy monitoring; rollback bila trigger terpenuhi; release notes/known issues.
## Deliverables
Test plan/reports; quality, cost, token, resource benchmark; security assessment; defect register; go/no-go; deployment guide/package; hardening checklist; monitoring/alerts; backup/restore, upgrade/rollback, incident runbooks; release notes dan dokumentasi.
## Kriteria selesai
Deployment repeatable; acceptance terpenuhi; tidak ada blocker/critical; keamanan dan biaya terukur; monitoring aktif; restore dan rollback teruji; owner operasi dan pemeliharaan jelas.
## Setelah rilis
Feedback, insiden, biaya, dan performa menjadi input roadmap dan REA. Semua perubahan tetap melalui evaluasi, sandbox, versioning, testing, approval sesuai risiko, dan rollback.
