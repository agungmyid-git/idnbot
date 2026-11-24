# Thread 04 — Development Environment & Foundation
Versi 11.0 — 23 November 2026. Perubahan v11: engineering foundation selesai (gate review G3 PASS WITH CONDITIONS) — repo `~/workspace/idnbot/` (git, 17 berkas, commit `012ffff`), toolchain Go 1.27.4 dipin, CI workflow (langkah diverifikasi lokal; Actions hijau menjadi COND-G3-001), mock provider, developer guide; smoke test lulus (RSS idle ~12 MB, startup <1 dtk, biner statis).

## Mandat
Menyiapkan repository, toolchain, environment, standar engineering, CI, dan fondasi operasional sebelum business logic Core dibangun.

## Repository
Tentukan struktur package/module, branch strategy, naming, README, CONTRIBUTING, LICENSE, changelog, issue/PR templates, dan ownership.

### Layout repo (usulan, bukan keputusan arsitektur)
Struktur aktual harus mengikuti bahasa/runtime dan batas modul ADR yang diterima. Jangan membuat package kosong hanya untuk memenuhi diagram.
```
idnbot/
├── README.md  CONTRIBUTING.md  LICENSE  CHANGELOG.md
├── docs/            # PRD, arsitektur, ADR, runbook
├── core/            # runtime, agent loop, session/task
├── gateway/         # model gateway, adapters, router
├── tools/           # tool & skill registry, execution
├── memory/          # context, memory, retrieval
├── scheduler/       # jobs, event
├── efficiency/      # Token Efficiency Engine
├── rea/             # REA pipeline (pemilik: Thread 07)
├── api/             # API server, kontrak
├── dashboard/       # UI (terpisah; core tidak bergantung padanya)
├── infra/           # deployment, container, CI
├── tests/           # unit, integration, contract, benchmark
└── mocks/           # mock provider (kontrak: lihat bawah)
```

### Strategi branch & versioning (usulan)
- **Branch:** trunk-based — `main` selalu hijau; fitur di branch pendek (`feat/...`, `fix/...`) dengan PR + review; rilis ditandai tag. Alternatif (GitFlow) hanya bila tim membesar; keputusan dicatat di ADR bila menyimpang.
- **Versioning:** SemVer (`MAJOR.MINOR.PATCH`); changelog mengikuti format Keep a Changelog; setiap rilis menautkan artefak + konfigurasi versinya.

## Toolchain
Pilih dan pin bahasa/runtime, package manager, dependency lock, formatter, linter, type checker, test runner, database/migration, build/package tools, dan container/dev environment bila diperlukan. Bahasa/runtime utama: Go (ADR-001 DITERIMA, D-013 Berlaku); toolchain Go dipin di G3.

## Environment
Pisahkan local, automated test, staging, production. Sediakan `.env.example`; validasi config saat startup. Secret tidak boleh masuk source, image, log, atau artefak publik.
- **Secret:** development memakai `.env` lokal (tidak di-commit); staging/production memakai secret manager atau OS keyring (pilih di ADR, evaluasi di Thread 01). Rotasi kredensial terdokumentasi; tidak ada kredensial default yang dapat ditebak.

### Environment support policy
Sebelum G3, tetapkan satu platform utama yang benar-benar diuji dan daftar platform sekunder berstatus `best effort`. Jangan mengklaim dukungan arsitektur CPU/OS hanya karena dependency secara teori tersedia. Untuk setiap platform yang didukung, catat versi OS, runtime, arsitektur, metode instalasi, dan hasil smoke test. Build untuk ARM64 dan x86_64 diuji terpisah bila keduanya masuk scope.

Platform utama v0.1 (D-011): VPSHosting.id VPS Pro — 2 vCPU, 4 GB RAM, 60 GB NVMe, Jakarta, OS Linux (distro dipilih di G3; Ubuntu LTS atau Debian diusulkan). Platform sekunder (best effort): STB/server rumah (ARM64, 2 GB RAM) — diuji smoke test bila masuk scope; model lokal tidak ditargetkan di STB (riset Thread 01: tidak layak untuk LLM agen). Lingkungan baseline pengukuran = VPS Pro (atau spesifikasi setara) — lihat Thread 01/08.

## Fondasi engineering
Structured logging, correlation ID, error taxonomy, config validation, health/readiness, migration baseline, API skeleton/versioning, adapter skeleton, graceful shutdown, cancellation, feature flags bila perlu.
- **Error taxonomy:** kategori awal — `validation`, `provider`, `tool`, `policy_denied`, `timeout`, `resource`, `internal`. Setiap error membawa kode, pesan aman pengguna, dan detail internal terpisah (detail internal tidak bocor ke pengguna akhir).

## Reproducible development
Catat versi runtime, package manager, dependency lockfile, OS/container image, dan langkah build. Sediakan bootstrap script yang idempotent dan aman. Quick start diuji dari environment bersih, bukan hanya mesin pembuatnya.

## Supply-chain controls
- Pin dependency langsung dan transitif melalui lockfile.
- Tinjau lisensi dependency sebelum distribusi.
- Jalankan vulnerability/dependency scan.
- Hindari install script tak tepercaya saat startup.
- Catat provenance dan checksum artefak rilis.
- Pisahkan dependency development dan production.
- Tetapkan proses patch untuk vulnerability kritis.

## Mock provider — satu sumber kebenaran
Kontrak mock provider dimiliki thread ini: definisi perilaku mock (respons deterministik, simulasi latency/error/rate limit, pencatatan token simulasi) ditulis sekali di `mocks/` dan dipakai semua thread. Thread 05 mengimplementasikan mock sesuai kontrak ini; tidak ada kontrak mock kedua di thread lain. Mock memungkinkan development dan testing tanpa API berbayar.
Mock harus dapat mensimulasikan secara deterministik: success, malformed response, timeout, rate limit, auth failure, provider outage, dan variasi token/biaya simulasi.

## CI quality gates
Dependency install dari lockfile; formatting/lint; static/type checks; unit tests; integration/contract tests; build; dependency/security scan. Quality gate kritis memblokir merge/release.
- **Gate kritis (default):** lint + type check lulus; unit test lulus; dependency/security scan tanpa temuan critical; build reproducible. Gate lain (coverage, benchmark) bersifat peringatan hingga ditetapkan ambangnya di Thread 08.
- **Coverage:** jangan menetapkan persentase coverage tanpa baseline; mulai dengan coverage report dan target bertahap.
- **Flaky test:** test yang flaky harus ditandai dan diperbaiki, bukan diabaikan.

## Developer experience
Quick start teruji; perintah test; seed data aman; mock provider agar development tidak selalu memerlukan API berbayar; debugging/troubleshooting guide.
- **Target DX:** developer baru mencapai "hello task" pertama dalam ≤ 30 menit mengikuti quick start; quick start diuji ulang tiap rilis minor.

## Deliverables
Repo; struktur modul; toolchain terkunci; local/test/staging setup; config loader; CI; logging/error/health; migration baseline; API skeleton; mock provider; developer guide.

## Kriteria selesai
Developer baru dapat menyiapkan environment dari dokumentasi; build/test reproducible; secret aman; CI berjalan; fondasi siap menerima Thread 05. Tidak membangun agent business logic penuh di sini.
