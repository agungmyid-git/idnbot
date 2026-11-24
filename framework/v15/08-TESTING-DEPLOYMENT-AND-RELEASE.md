# Thread 08 — Testing, Deployment & Release
Versi 15.0 — 23 November 2026. Perubahan v15: panggilan live pertama via Ollama tercatat (baseline `research-thread01/notes/baseline-ollama-live-2026-11-23.md`); penilaian kesiapan G7 (G7 belum lulus); DEF-003 tertutup sebagian; DEF-008 baru (latensi + halusinasi model 1,7B di VM).

## Mandat
Membuktikan kesiapan rilis serta memastikan IDNBot dapat dipasang, diamankan, dipantau, dipulihkan, dan diperbarui.

## Test strategy
Functional/regression: chat/task, routing/fallback, tools/skills, memory, scheduler, approval/audit, dashboard/API, data lifecycle. Multi-agent dan REA diuji bila masuk scope rilis; fitur `later`/`excluded` tidak boleh menjadi syarat acceptance v0.1.
Intelligence quality: ketepatan, kelengkapan, kepatuhan instruksi, konsistensi, tool choice, uncertainty handling, prompt-injection resistance, multi-step success. Gunakan rubrik dan human review untuk sampel penting.
Efficiency: input/output tokens, cost per successful task, model calls, latency median/p95, cache hit, routing quality, before/after quality. Hemat token bukan sukses jika kualitas turun melewati ambang.
Resource/reliability: CPU/RAM idle/peak, storage, startup, network, load/soak, crash recovery, provider outage, retries/idempotency, backup/restore, upgrade/rollback.
Security/privacy: auth, authorization, privilege escalation, secret leakage, injection/tool abuse, isolation, unsafe dependencies/skills, egress, audit, retention.

### Definisi pengukuran
Untuk setiap metrik tentukan numerator/denominator, populasi task, sample size, periode, sumber data, pengecualian, dan confidence. Task success harus dinilai per kategori; satu angka agregat dapat menyembunyikan kegagalan pada task kritis.

### Rubrik kualitas
Skor kualitas task 0–100 dari lima dimensi (masing-masing 0–20): ketepatan, kelengkapan, kepatuhan instruksi, konsistensi, dan pemilihan tool. Rubrik 0–100 dan ambang 70 adalah **instrumen awal** (sama dengan lantai eksperimen quality guardrail Thread 05); ambang produksi per kategori ditetapkan setelah baseline. Kalibrasikan penilai otomatis terhadap human review; laporkan disagreement. Sampel penting (≥ 20% task benchmark) dinilai manusia. Untuk task berdampak tinggi, gunakan acceptance khusus dan human review, bukan hanya rata-rata skor.

## Benchmark protocol
Catat versi aplikasi/dependency, hardware/OS/config, model/provider, dataset/prompt, pengulangan, scoring, raw metrics, tanggal, dan keterbatasan. Perbandingan harus adil.

## Acceptance/release gates
Setiap kriteria punya definisi, target, metode ukur, hasil aktual, bukti, pass/fail. Ambang numerik ditetapkan dari baseline. Tidak boleh ada blocker/critical defect terbuka; risiko residual diterima eksplisit.

### Ambang acceptance v0.1
G6 lulus bila: RAM idle/peak, startup, latensi, biaya per task, task success rate, dan setup time memenuhi target Thread 02 (final atau sementara berlabel); tidak ada defect blocker/critical terbuka; uji keamanan/privasi lulus; backup/restore dan rollback teruji. Setiap penyimpangan dari target dicatat sebagai risiko residual dengan penerimaan eksplisit pemilik proyek.

### Security release gate
Minimal: dependency scan, secret scan, auth/authorization tests, permission tests, prompt-injection/tool-abuse tests, data isolation, backup access control, dan review perubahan yang menyentuh data/credential. Temuan critical/high harus ditangani atau mendapat risk acceptance formal dari pihak berwenang; critical tidak boleh di-waive secara informal.

### Template go/no-go
Keputusan rilis dicatat dengan format: `versi | tanggal | hasil acceptance (pass/fail per kriteria) | defect terbuka (jumlah per severity) | risiko residual + penerima | keputusan (GO/NO-GO) | alasan | penandatangan`. NO-GO wajib mencantumkan syarat yang harus dipenuhi sebelum pengajuan ulang. GO/NO-GO adalah keputusan rilis (G6/G7), berbeda dari status gate review (PASS/PASS WITH CONDITIONS/FAIL, Thread 00). Sebuah rilis hanya dapat GO bila gate terkait berstatus PASS, atau PASS WITH CONDITIONS dengan seluruh kondisi tertutup atau diterima ulang secara eksplisit.

### Test matrix dan release-blocking policy
Uji minimal pada setiap kombinasi platform yang dinyatakan supported. Catat versi OS/runtime, arsitektur, provider/model, konfigurasi, dan hasil. Release diblokir oleh: test kritis gagal; defect blocker/critical; kebocoran secret/data; bypass authorization/approval; kehilangan audit yang diwajibkan; backup/restore gagal untuk data kritis; atau budget guardrail dapat dilewati. Flaky test tidak boleh dihitung lulus; karantina harus memiliki owner, tiket, dan tenggat.

## Deployment
Reproducible build; versioned artifacts; dependency pinning; installer/container/native service sesuai arsitektur; secure config/secrets; migration; TLS/firewall/minimal exposure; auth/least privilege; health check/smoke test.

### Target deployment v0.1 (D-011)
VPSHosting.id VPS Pro (2 vCPU, 4 GB RAM, 60 GB NVMe, Jakarta, Rp32.000/bln) — biner statis Go + systemd service sebagai default (Thread 03, ADR-005); Podman alternatif. Lingkungan baseline pengukuran = VPS Pro atau spesifikasi setara.

Verifikasi pra-deploy (sebelum order pertama): (1) ~~IPv4~~ — SUDAH terverifikasi 23 Nov 2026 (R-11 tertutup: port forwarding; add-on +Rp20.000/bln, tidak dipakai di awal); (2) distro/OS yang tersedia dan dukungan snapshot/backup vendor (Ubuntu 24.04 LTS tersedia satu klik — terverifikasi dari halaman VPS); (3) uji smoke test instalasi + startup di VPS sebelum G3 dinyatakan siap.

### Checklist artefak rilis
Setiap rilis menyimpan: artefak build berversi; dependency lockfile; konfigurasi versi rilis; migration; changelog; release notes + known issues; hasil test/benchmark; laporan keamanan; dan prosedur rollback. Artefak disimpan di lokasi berversi yang tidak dapat diubah setelah rilis.

### Canary dan observasi
Gunakan staging dan, bila memungkinkan, canary/rollout bertahap. Tetapkan observation window, metrik, dan trigger stop/rollback sebelum deploy. Jangan melakukan rollback otomatis hanya dari satu sampel kecil atau fluktuasi provider (lihat D-009).

### Release evidence bundle
Simpan manifest rilis berisi versi/commit, checksum, dependency lock, konfigurasi non-secret, migration, test/benchmark reports, security review, known issues, approval, deployment log, dan rollback instructions.

## Operations
Pantau uptime, health, CPU/RAM/storage, latency/error, provider health, token/cost per task/agent/model/provider, jobs, approvals, security events. Sediakan structured logs dengan redaction, alert, dashboard, incident runbook.

### Level severity insiden
Severity ditentukan dari dampak aktual dan sensitivitas data, bukan hanya ketersediaan fitur.
- **Sev-1 (kritis):** layanan mati total, kebocoran data/kredensial, atau aksi destruktif tak sah — respons segera, rollback bila perlu.
- **Sev-2 (tinggi):** fitur utama gagal atau biaya melonjak tak terkendali — respons di hari yang sama.
- **Sev-3 (sedang):** degradasi sebagian atau error berulang non-kritis — ditangani dalam sprint berjalan.
- **Sev-4 (rendah):** masalah kosmetik atau minor — backlog.

### Insiden
Setiap runbook memuat deteksi, containment, komunikasi, pemulihan, bukti, postmortem, dan tindak lanjut. Template runbook: `TEMPLATES.md` (T7).

## Backup/upgrade/rollback
Tentukan data kritis, jadwal/retensi/enkripsi/lokasi backup; uji restore; dokumentasikan migration/compatibility; uji rollback aplikasi dan database; simpan release artifact/config version.

### RPO/RTO
Tetapkan RPO (maksimum kehilangan data yang dapat diterima) dan RTO (target waktu pemulihan) berdasarkan kebutuhan produk — bukan dari jadwal backup generik. Worksheet keputusan beserta nilai contoh: `TEMPLATES.md` (T8). Jadwal backup, frekuensi, dan retensi diturunkan dari RPO/RTO yang disetujui, bukan sebaliknya.

### Uji restore & penghapusan backup
Uji restore end-to-end tiap rilis minor dan minimal sebulan sekali, termasuk integritas database, secrets re-provisioning, dan kompatibilitas versi. Retensi backup harus konsisten dengan kebijakan penghapusan data: bila data pengguna dihapus atas permintaan (hak hapus UU PDP), backup yang memuat data itu harus ikut terhapus atau tidak dapat dipulihkan setelah masa retensi berakhir; prosesnya terdokumentasi dan dapat dibuktikan.

## Release process
Feature freeze; acceptance; regression/benchmark/security; build RC; staging; smoke test/UAT; approval; production rollout; post-deploy monitoring; rollback bila trigger terpenuhi; release notes/known issues.

## Deliverables
Test plan/reports; quality, cost, token, resource benchmark; security assessment; defect register; go/no-go; deployment guide/package; hardening checklist; monitoring/alerts; backup/restore, upgrade/rollback, incident runbooks; release notes dan dokumentasi.

## Kriteria selesai
Deployment repeatable; acceptance terpenuhi; tidak ada blocker/critical; keamanan dan biaya terukur; monitoring aktif; restore dan rollback teruji; owner operasi dan pemeliharaan jelas.

## Setelah rilis
Feedback, insiden, biaya, dan performa menjadi input roadmap dan REA. Semua perubahan tetap melalui evaluasi, sandbox, versioning, testing, approval sesuai risiko, dan rollback.
