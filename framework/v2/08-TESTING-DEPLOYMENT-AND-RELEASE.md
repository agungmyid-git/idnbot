# Thread 08 — Testing, Deployment & Release
Versi 2.0 — 22 November 2026. Perubahan v2: ambang acceptance terikat target angka Thread 02; template go/no-go; level severity insiden; checklist artefak rilis; rubrik kualitas.

## Mandat
Membuktikan kesiapan rilis serta memastikan IDNBot dapat dipasang, diamankan, dipantau, dipulihkan, dan diperbarui.

## Test strategy
Functional/regression: chat/task, routing/fallback, tools/skills, memory, scheduler, multi-agent, approval/audit, REA, dashboard/API, data lifecycle.
Intelligence quality: ketepatan, kelengkapan, kepatuhan instruksi, konsistensi, tool choice, uncertainty handling, prompt-injection resistance, multi-step success. Gunakan rubrik dan human review untuk sampel penting.
Efficiency: input/output tokens, cost per successful task, model calls, latency median/p95, cache hit, routing quality, before/after quality. Hemat token bukan sukses jika kualitas turun melewati ambang.
Resource/reliability: CPU/RAM idle/peak, storage, startup, network, load/soak, crash recovery, provider outage, retries/idempotency, backup/restore, upgrade/rollback.
Security/privacy: auth, authorization, privilege escalation, secret leakage, injection/tool abuse, isolation, unsafe dependencies/skills, egress, audit, retention.

### Rubrik kualitas (v2)
Skor kualitas task 0–100 dari lima dimensi (masing-masing 0–20): ketepatan, kelengkapan, kepatuhan instruksi, konsistensi, dan pemilihan tool. Ambang lulus awal: **70/100** (sama dengan quality guardrail Thread 05) hingga baseline Thread 01 menetapkan ambang final. Sampel penting (≥ 20% task benchmark) dinilai manusia; sisanya boleh dinilai otomatis dengan rubrik yang sama, dengan kalibrasi berkala terhadap penilaian manusia.

## Benchmark protocol
Catat versi aplikasi/dependency, hardware/OS/config, model/provider, dataset/prompt, pengulangan, scoring, raw metrics, tanggal, dan keterbatasan. Perbandingan harus adil.

## Acceptance/release gates
Setiap kriteria punya definisi, target, metode ukur, hasil aktual, bukti, pass/fail. Ambang numerik ditetapkan dari baseline. Tidak boleh ada blocker/critical defect terbuka; risiko residual diterima eksplisit.

### Ambang acceptance v0.1 (v2 — terikat target angka Thread 02)
G6 lulus bila: RAM idle/peak, startup, latensi p95, biaya per task, task success rate, dan setup time memenuhi target Thread 02 (final atau sementara berlabel); tidak ada defect blocker/critical terbuka; uji keamanan/privasi lulus; backup/restore dan rollback teruji. Setiap penyimpangan dari target dicatat sebagai risiko residual dengan penerimaan eksplisit pemilik proyek.

### Template go/no-go (v2)
Keputusan rilis dicatat dengan format: `versi | tanggal | hasil acceptance (pass/fail per kriteria) | defect terbuka (jumlah per severity) | risiko residual + penerima | keputusan (GO/NO-GO) | alasan | penandatangan`. NO-GO wajib mencantumkan syarat yang harus dipenuhi sebelum pengajuan ulang.

## Deployment
Reproducible build; versioned artifacts; dependency pinning; installer/container/native service sesuai arsitektur; secure config/secrets; migration; TLS/firewall/minimal exposure; auth/least privilege; health check/smoke test.

### Checklist artefak rilis (v2)
Setiap rilis menyimpan: artefak build berversi; dependency lockfile; konfigurasi versi rilis; migration; changelog; release notes + known issues; hasil test/benchmark; laporan keamanan; dan prosedur rollback. Artefak disimpan di lokasi berversi yang tidak dapat diubah setelah rilis.

## Operations
Pantau uptime, health, CPU/RAM/storage, latency/error, provider health, token/cost per task/agent/model/provider, jobs, approvals, security events. Sediakan structured logs dengan redaction, alert, dashboard, incident runbook.

### Level severity insiden (v2)
- **Sev-1 (kritis):** layanan mati total, kebocoran data/kredensial, atau aksi destruktif tak sah — respons segera, rollback bila perlu.
- **Sev-2 (tinggi):** fitur utama gagal atau biaya melonjak tak terkendali — respons di hari yang sama.
- **Sev-3 (sedang):** degradasi sebagian atau error berulang non-kritis — ditangani dalam sprint berjalan.
- **Sev-4 (rendah):** masalah kosmetik atau minor — backlog.

## Backup/upgrade/rollback
Tentukan data kritis, jadwal/retensi/enkripsi/lokasi backup; uji restore; dokumentasikan migration/compatibility; uji rollback aplikasi dan database; simpan release artifact/config version.
- **Jadwal backup (v2, usulan):** harian otomatis untuk data kritis (konfigurasi, memori, riwayat task); retensi 30 hari; uji restore tiap rilis minor dan minimal sebulan sekali.

## Release process
Feature freeze; acceptance; regression/benchmark/security; build RC; staging; smoke test/UAT; approval; production rollout; post-deploy monitoring; rollback bila trigger terpenuhi; release notes/known issues.

## Deliverables
Test plan/reports; quality, cost, token, resource benchmark; security assessment; defect register; go/no-go; deployment guide/package; hardening checklist; monitoring/alerts; backup/restore, upgrade/rollback, incident runbooks; release notes dan dokumentasi.

## Kriteria selesai
Deployment repeatable; acceptance terpenuhi; tidak ada blocker/critical; keamanan dan biaya terukur; monitoring aktif; restore dan rollback teruji; owner operasi dan pemeliharaan jelas.

## Setelah rilis
Feedback, insiden, biaya, dan performa menjadi input roadmap dan REA. Semua perubahan tetap melalui evaluasi, sandbox, versioning, testing, approval sesuai risiko, dan rollback.
