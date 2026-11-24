# Defect Register G6 — IDNBot v0.1-rc1
Tanggal: 23 November 2026.

## Blocker / Critical
Tidak ada.

## Medium
| ID | Temuan | Dampak | Rencana |
|---|---|---|---|
| DEF-001 | Retrieval memori FTS5: 80% pada suite 10 kasus (2 celah sinonim: pekerjaan↔pengembang, hobi↔mendaki) | Agen kadang tidak menemukan memori yang relevan | Retrieval vektor (sqlite-vec, FR-014) di v0.2; kriteria PRD 90% diukur dengan provider nyata |
| DEF-002 | Verifikasi live WhatsApp belum dilakukan (COND-G5-001) | Kanal belum terbukti end-to-end | Pemilik pairing + uji di jaringannya; tenggat 30 Nov 2026 |
| DEF-003 | Provider nyata belum pernah dipanggil live (belum ada API key) | Kualitas tier murah + biaya per task belum terukur (O-05/O-06) | Butuh API key Vikey; baseline setelah kunci tersedia |

## Low
| ID | Temuan | Dampak | Rencana |
|---|---|---|---|
| DEF-004 | Tanpa rate limiting API | Penyalahgunaan bila token bocor | Rate limit di reverse proxy / v0.2 |
| DEF-005 | Token autentikasi tunggal | Tanpa peran terpisah di dashboard | Cukup untuk satu pengguna; v0.2 bila multi-pengguna |
| DEF-006 | `whatsapp.db` mengandalkan izin direktori | Kredensial sesi terekspos bila direktori bocor | Dokumentasi di runbook; umask ketat di install |
| DEF-007 | Biner 28,5 MB (whatsmeow + protobuf) | Ukuran unduhan lebih besar | Diterima; RSS idle ~20 MB masih jauh di bawah plafon |

## Ditutup di G6
| ID | Temuan | Perbaikan |
|---|---|---|
| F-G5-02 | Status WhatsApp salah lapor saat koneksi gagal | Status terekspos sejak awal + retry latar 30 detik |
| F-G4-01 | Task tier 1+ gagal tanpa API key | Mode terdegradasi mock |
| F-G4-02 | Format waktu DB tercampur | Penyimpanan UTC |
| F-G4-03 | Resume menolak tool yang sudah disetujui | ExecuteApproved |
