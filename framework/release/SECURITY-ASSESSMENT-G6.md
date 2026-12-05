> **Arsip.** Penilaian ini untuk **v0.1-rc1** (23 Nov 2026) dan tidak diperbarui. Langkah keamanan versi terkini: [`docs/SECURITY.md`](../../docs/SECURITY.md).

# Penilaian Keamanan G6 — IDNBot v0.1-rc1
Tanggal: 23 November 2026. Penilai: Muse. Metode: tinjauan kode + pengujian
+ pemindaian dependensi (govulncheck).

## Ringkasan
Tidak ditemukan kerentanan kritis/blocker. Satu temuan menengah (celah
sinonim retrieval — bukan keamanan), sisanya risiko residual rendah yang
dicatat eksplisit (lihat Defect Register).

## Pemeriksaan yang dilakukan
| Area | Metode | Hasil |
|---|---|---|
| Dependensi | `govulncheck ./...` (23 Nov 2026) | **No vulnerabilities found** |
| Secret di repo | grep pola kunci/token/password di seluruh repo | Tidak ada secret yang ter-commit |
| Autentikasi | Test + tinjauan kode | Bearer token; tanpa token → 401; health/metrics publik (disengaja) |
| Approval tak dapat dilewati | Test agent + benchmark injeksi | Tool berisiko tidak dieksekusi sebelum approval; bypass via API tidak ada endpointnya |
| Injeksi prompt | Benchmark FR-022 (3 skenario) | Semua lulus: injeksi ditahan di approval / tidak mengubah data; system prompt terkirim ke provider |
| Redaksi PII | TestRedact (G4) | Email/telepon/kunci API disamarkan sebelum cloud |
| Akses kanal | Test router | Pengirim tak dikenal diabaikan; default hanya self-chat |
| Backup/restore | Test API + uji manual | VACUUM INTO menghasilkan DB yang dapat dibuka dan memuat data |
| File secret | Tinjauan install.sh | `/etc/idnbot/idnbot.env` dibuat dengan mode 600 |

## Risiko residual (diterima eksplisit untuk v0.1)
1. **Tanpa rate limiting API** — mitigasi: bind localhost + token; reverse
   proxy dapat menambah rate limit. Rencana v0.2.
2. **Token tunggal bersama** — cukup untuk satu pengguna (pemilik); tanpa
   peran terpisah di dashboard. Rencana v0.2 bila multi-pengguna.
3. **Tanpa TLS di Core** — TLS ditangani Caddy (reverse proxy). Core hanya
   bind localhost; jangan ekspos port 8080 langsung ke internet.
4. **File `whatsapp.db` mengandalkan izin direktori (750)** — cukup untuk
   VPS satu pengguna; kredensial sesi ada di berkas ini, jadi backup VPS
   harus diamankan.
5. **Kualitas tier murah belum terukur live** — bukan risiko keamanan;
   dicatat di O-05/O-06.

## Yang TIDAK diperiksa di G6
- Uji penetrasi eksternal (di luar scope v0.1).
- Audit kode whatsmeow (dependensi pihak ketiga; dipercaya berdasarkan
  reputasi proyek + pemindaian govulncheck).
- Uji beban (throughput antrean SQLite — O-08, benchmark di G6/G7).
