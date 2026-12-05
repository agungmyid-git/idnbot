> **Arsip.** Manifest rilis kandidat v0.1-rc1 (Nov 2026). Rilis terkini ada di GitHub Releases dan [`CHANGELOG.md`](../../CHANGELOG.md).

# Manifest Rilis v0.1-rc1 — IDNBot
Tanggal: 23 November 2026. Status: release candidate (bukan rilis produksi).

## Versi & artefak
- Commit: `6e771ec` (git main, `~/workspace/idnbot/`, 51 berkas).
- Repo ZIP: `~/workspace/your_files/IDNBot_Repo_G6.zip`.
- Framework: v14.0 (`IDNBot_Framework_v14_Threads_00-08.zip`).
- Biner: Go 1.27.4, statis (CGO_ENABLED=0), ~28,5 MB, RSS idle ~20 MB.

## Dependency lock (go.mod)
- modernc.org/sqlite v1.63.0 (pure Go, tanpa CGO).
- go.mau.fi/whatsmeow (2026-11-16) + github.com/skip2/go-qrcode.
- Stdlib untuk HTTP, logging, crypto. go.sum ter-commit.
- govulncheck (23 Nov 2026): **no vulnerabilities found**.

## Konfigurasi non-secret
Lihat `deploy/idnbot.env.example` (port, path DB, plafon Rp100.000/bln
provisional + Rp500/task, tarif wajib per model). Tidak ada secret di repo.

## Migrasi database
Skema v3 (v1 sesi/pesan/biaya; v2 task/tool/approval/scheduler/audit;
v3 memori + FTS5 + konteks task). Migrasi otomatis saat startup, maju saja
(forward-only); rollback = pulihkan backup + biner lama.

## Test & benchmark
- 12 paket test lulus (`go test ./...`); gofmt bersih; go vet lulus.
- Benchmark injeksi FR-022: 3/3 skenario lulus.
- Benchmark memori FR-013: 8/10 retrieval (mock); 2 celah sinonim (DEF-001).
- Uji instalasi bersih: clone + build + run + chat 6,8 detik (cache hangat).
- Smoke test auth (401/401/200), backup + restore (data pulih utuh).
- Penilaian keamanan: `release/SECURITY-ASSESSMENT-G6.md`.
- Defect register: `release/DEFECT-REGISTER-G6.md` (0 blocker/critical).

## Known issues
- Pairing WhatsApp live belum terverifikasi (COND-G5-001).
- Provider nyata belum pernah dipanggil live (belum ada API key).
- Retrieval memori 80% (sinonim) — vektor di v0.2.
- Tanpa rate limiting API; token tunggal; tanpa TLS di Core (Caddy).
- Kebijakan retensi final belum diputuskan (usulan di
  `release/RETENTION-PROPOSAL.md`).

## Approval
Gate review G6: `gate-reviews/G6-2026-11-23.md` — PASS WITH CONDITIONS.
Kondisi yang masih terbuka: COND-G3-001 (GitHub push), COND-G5-001
(WhatsApp live), COND-G6-001 (keputusan retensi final + kunci API untuk
baseline live).

## Deployment & rollback
Panduan: `docs/DEPLOYMENT.md`; operasi: `docs/RUNBOOK.md`. Rollback:
hentikan service → pulihkan backup → pasang biner lama → start →
verifikasi healthz.
