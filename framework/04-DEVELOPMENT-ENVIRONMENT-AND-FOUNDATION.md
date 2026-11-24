# Thread 04 — Development Environment & Foundation
## Mandat
Menyiapkan repository, toolchain, environment, standar engineering, CI, dan fondasi operasional sebelum business logic Core dibangun.
## Repository
Tentukan struktur package/module, branch strategy, naming, README, CONTRIBUTING, LICENSE, changelog, issue/PR templates, dan ownership.
## Toolchain
Pilih dan pin bahasa/runtime, package manager, dependency lock, formatter, linter, type checker, test runner, database/migration, build/package tools, dan container/dev environment bila diperlukan.
## Environment
Pisahkan local, automated test, staging, production. Sediakan `.env.example`; validasi config saat startup. Secret tidak boleh masuk source, image, log, atau artefak publik.
## Fondasi engineering
Structured logging, correlation ID, error taxonomy, config validation, health/readiness, migration baseline, API skeleton/versioning, adapter skeleton, graceful shutdown, cancellation, feature flags bila perlu.
## CI quality gates
Dependency install dari lockfile; formatting/lint; static/type checks; unit tests; integration/contract tests; build; dependency/security scan. Quality gate kritis memblokir merge/release.
## Developer experience
Quick start teruji; perintah test; seed data aman; mock provider agar development tidak selalu memerlukan API berbayar; debugging/troubleshooting guide.
## Deliverables
Repo; struktur modul; toolchain terkunci; local/test/staging setup; config loader; CI; logging/error/health; migration baseline; API skeleton; mock provider; developer guide.
## Kriteria selesai
Developer baru dapat menyiapkan environment dari dokumentasi; build/test reproducible; secret aman; CI berjalan; fondasi siap menerima Thread 05. Tidak membangun agent business logic penuh di sini.
