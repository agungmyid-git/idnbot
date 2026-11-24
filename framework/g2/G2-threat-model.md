# G2 — Threat Model (DRAF)
Status: DRAF untuk gate review G2. Dasar: Thread 03 v9 (security baseline #1–#10 + pemetaan ancaman→kontrol), PRD v0.1 (FR-017, FR-018, FR-022–FR-024), ADR-003/ADR-004.

## 1. Trust boundaries
| # | Batas | Di satu sisi | Di sisi lain | Aturan |
|---|---|---|---|---|
| TB-1 | Pengguna ↔ API/Dashboard | Pengguna terautentikasi | Core | Auth token; cek permission backend setiap request |
| TB-2 | Core ↔ Provider model | Core (data pengguna) | Vikey.ai / provider langsung | Redaksi PII sebelum cloud (FR-024); data sensitif tidak ke provider tanpa ZDR |
| TB-3 | Core ↔ Tool/skill | Core | Tool eksternal / skill Markdown | Allowlist + schema; output tool = data tak tepercaya |
| TB-4 | Proses utama ↔ Subproses tool | Core | Proses OS terisolasi | Batas resource, timeout, output cap (ADR-004) |
| TB-5 | Dashboard ↔ API | Dashboard (klien tipis) | Core API | Dashboard tidak menyimpan state/kredensial; semua keputusan di Core |
| TB-6 | Data pengguna ↔ Telemetri | Data pengguna | (Tidak ada) | Tanpa telemetri phone-home (FR-023); telemetri dependensi dimatikan |
| TB-7 | Konten eksternal ↔ Agent | Web/dokumen/pesan pihak ketiga | Agent Loop | Konten = data; instruksi di dalamnya tidak dieksekusi tanpa persetujuan eksplisit (FR-022) |
| TB-8 | REA research ↔ Lingkungan eksperimen | Sumber riset | Lingkungan eksperimen terisolasi | REA tidak menyentuh produksi tanpa approval (Thread 07) |

## 2. Ancaman → kontrol (setiap ancaman punya ≥1 kontrol baseline — syarat Thread 03 sebelum G2)
| Ancaman | Dampak | Kontrol baseline utama | Kontrol pendukung | FR terkait | Status |
|---|---|---|---|---|---|
| Prompt injection (TB-7) | Agen mengeksekusi instruksi penyerang | #5 Execution (allowlist + schema) | #2 Authorization (approval aksi konsekuensial), #9 Audit | FR-022, FR-017 | Desain: mitigasi ada; uji injeksi di Thread 08 |
| Privilege escalation | Peran rendah memakai aksi Owner | #2 Authorization (deny-by-default, cek backend) | #9 Audit | FR-017 | Desain: mitigasi ada |
| Secret leakage | API key bocor via log/export | #3 Secrets (store, redaksi, rotasi) | #9 Audit (tanpa secret di log), #6 Data | FR-024 | Desain: mitigasi ada |
| Unauthorized access | Endpoint admin terbuka | #1 Authentication | #2 Authorization | FR-019 | Desain: mitigasi ada |
| Exfiltration | Data pengguna dikirim keluar | #4 Network (egress dibatasi) | #6 Data (isolasi, audit akses), #3 Secrets | FR-023, FR-024 | Desain: mitigasi ada |
| Malicious skill/dependency | Skill/dependensi jahat | #7 Updates (pin + scan) | #5 Execution (sandbox/allowlist) | FR-011, FR-009 | Desain: mitigasi ada; audit dependensi berkala (REA) |
| Unsafe code execution | Kode arbitrer merusak sistem | #5 Execution (kode arbitrer nonaktif default, ADR-004) | #8 Abuse controls | FR-009 | Desain: mitigasi ada (fitur tidak ada di v0.1) |
| Resource exhaustion | Loop/tool menghabiskan RAM/biaya | #8 Abuse controls (rate/concurrency/timeout/budget) | #9 Audit | FR-007, FR-008 | Desain: mitigasi ada |
| Runaway loop | Agen berputar tanpa henti | #8 Abuse controls (timeout, budget) | #9 Audit | FR-002, FR-007 | Desain: mitigasi ada |
| Autonomous production change | Agen mengubah produksi sendiri | #2 Authorization (approval gate) | #9 Audit, #7 Updates (rollback) | FR-017, Q7 | Desain: mitigasi ada |

Tidak ada ancaman di atas yang tanpa kontrol — syarat Thread 03 terpenuhi di tingkat desain. Verifikasi implementasi (uji) dilakukan di G3–G4.

## 3. Risiko residual (jujur — tidak ditutup-tutupi)
| # | Risiko | Mitigasi yang ada | Keputusan |
|---|---|---|---|
| R-G2-01 | Vikey.ai reseller: diskon 55–88% mekanismenya tidak dijelaskan; prompt melewati pihak ketiga | Fallback direct selalu tersedia; gateway mencatat provider per request; REA memantau tarif/ketentuan (R-13) | Diterima pemilik (D-014); tinjau bila ketentuan berubah |
| R-G2-02 | Kualitas tier murah belum terukur (O-05) | Default murah belum dikunci; baseline task suite sebelum kunci | Terbuka — pengukuran menunggu API key |
| R-G2-03 | SQLite satu penulis; throughput antrean belum diukur (O-08) | Eskalasi PostgreSQL bila ambang tercapai; benchmark sebelum G4 | Terbuka — benchmark |
| R-G2-04 | WhatsApp polling-first: keterlambatan laporan bila polling terganggu | Backoff + antrean keluar; kegagalan dilaporkan di dashboard | Diterima untuk v0.1 |
| R-G2-05 | Tanpa IPv4 dedicated: dashboard hanya via tunnel/port forwarding | Sesuai kebutuhan v0.1; add-on +Rp20.000/bln bila perlu | Diterima (ADR-005) |
| R-G2-06 | Lisensi dependensi (FSL/AGPL/SSPL) | Risk acceptance tertulis pemilik (COND-004); evaluasi lisensi dependensi berlandaskan D-015 | Diterima tertulis; review eksternal sukarela nanti |
| R-G2-07 | Model/provider berubah tarif/ketentuan cepat (mis. kenaikan Gemini 1 Des 2026 & 1 Jan 2027) | Tarif diverifikasi ulang di baseline; REA memantau | Terbuka — pemantauan berkelanjutan |
