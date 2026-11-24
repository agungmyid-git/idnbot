# CHANGELOG-v19.md — Perubahan Framework v19.0
Tanggal: 24 November 2026. Dasar: v18.0 + penutupan COND-G6-001(a) (retensi
final) + uji E2E O-04 + desain M1 (24 Nov 2026, ~05:50–06:25 WIB).

## Ringkasan
v19 melipat keputusan retensi final pemilik beserta implementasinya yang
sudah di-push ke GitHub. Dua pekerjaan lain ikut dilipat: uji E2E O-04 via
API live yang lulus dan desain M1 retrieval vektor (draf). G7 tetap belum
lulus.

## Perubahan per thread
- **Thread 00:** status proyek diperbarui (repo commit `77605ea`, 53 berkas;
  snapshot ke-6 `79b0853`); langkah berikutnya diperbarui (tersisa API key +
  VPS).
- **Thread 02:** kebijakan retensi final diputuskan.
- **Thread 05:** CleanupExpired ditulis ulang (retensi final).
- **Thread 07:** desain M1 retrieval vektor (draf) ditulis.
- **Thread 08:** uji E2E O-04 via API live lulus.
- **Thread 01, 03, 04, 06, TEMPLATES:** hanya header versi (isi tidak berubah).
- **IMPLEMENTATION-CHECKLIST-v19.md:** EX-005 + EX-008 diperbarui.
- **README-INDEX-v19.md:** indeks 60 berkas.

## Bukti yang dilipat
- **Keputusan retensi:** pemilik menyetujui usulan apa adanya, 24 Nov 2026
  06:15 WIB (via opsi di chat). `release/RETENTION-PROPOSAL.md` ditandai
  DITUTUP; catatan penutupan di
  `gate-reviews/COND-G6-001a-CLOSURE-2026-11-24.md`.
- **Repo:** `~/workspace/idnbot/` — commit `77605ea` (3 berkas, +219/-29):
  `CleanupExpired()` ditulis ulang (mengembalikan `CleanupReport`; memori
  tidak pernah auto-hapus; pesan 30 hari; task terminal + anak 90 hari;
  cost record 365 hari; audit + approval 90 hari); konstanta retensi final;
  tanpa perubahan skema. Tes `TestCleanupExpired` baru.
- **Verifikasi:** `gofmt` bersih; `go vet` lulus; `go build` lulus;
  `go test ./...` lulus (12 paket).
- **Uji E2E O-04 (24 Nov 2026 ~05:51 WIB):** fresh clone `d721584` + provider
  OpenAI palsu lokal — approval budget:continue → setujui via API → resume
  → selesai, total Rp2.002; catatan di
  `research-thread01/notes/e2e-o04-2026-11-24.md`.
- **Desain M1:** `release/DESAIN-M1-retrieval-vektor.md` (DRAF) — embedding
  lokal Ollama, default `qwen3-embedding:0.6b` (1024 dim, multilingual),
  cadangan `nomic-embed-text`; embedding Vikey BELUM TERVERIFIKASI.
- **Push:** snapshot ke-6 `79b0853` (53 berkas, tanpa ci.yml). Run CI dari
  push ini belum diverifikasi (butuh browser; katalog MCP GitHub 49 tool
  tidak punya tool workflow-runs — dikonfirmasi 24 Nov 2026).

## Audit konsistensi v19
- Semua header versi thread (00–08) + TEMPLATES menyebut 19.0 dan
  menggambarkan perubahan v19 sendiri.
- Status COND-G6-001(a) konsisten: Thread 00 (status proyek), Thread 02
  (header), Thread 05 (header), checklist v19 (EX-005), README v19,
  dokumen usulan retensi (DITUTUP), catatan penutupan.
- COND-G5-001 + COND-G6-001(b) tetap OPEN dan konsisten di semua tempat.
- Paket: 60 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas
  kecuali dirinya sendiri.

## Isu yang masih terbuka
- COND-G5-001: verifikasi live WhatsApp (tenggat 30 Nov 2026) — butuh HP
  pemilik + jaringan target.
- COND-G6-001(b): API key Vikey untuk baseline live (tenggat 30 Nov 2026)
  — butuh tindakan pemilik.
- Tier berbayar (Vikey/direct) belum pernah dipanggil live — baseline
  kualitas + biaya per task (O-05/O-06) menunggu API key.
- VPS belum dipesan — deployment belum pernah dilakukan ke target nyata;
  baseline qwen3:4b di VPS (2 vCPU) belum diukur (DEF-008).
- Validasi G7: pengukuran laporan 30 hari (FR-015), uji jaringan 7 hari
  (FR-023), uji instalasi non-teknis (FR-021).
- FR Should ditunda ke v0.2 (D-G5-01): FR-011 skills Markdown, FR-014
  retrieval dokumen, FR-025 Telegram.
- Ambang sqlite-vec (sisa O-08) — ikut FR-014 ke v0.2 (spike membuktikan
  mekanismenya; ambang skala tetap diukur di M1).
- Defect tersisa: DEF-001 (FTS5 80% — perbaikan nyata via vektor di v0.2),
  DEF-002 (WhatsApp live), DEF-003-sisa (tier berbayar belum live), DEF-005
  (token tunggal), DEF-007 (biner 19,5 MB — membaik, tetap dicatat low),
  DEF-008 (latensi/kualitas 1,7B).
- Run CI dari push ke-2 s.d. ke-6 belum diverifikasi (butuh browser).
- G7 belum lulus: gate review final setelah ≥7 hari observasi di VPS (paling
  cepat awal Des 2026).
- Harga model berubah cepat — tarif di laporan riset dan tarif Vikey berlaku
  per tanggal akses dan wajib diverifikasi ulang di baseline.
