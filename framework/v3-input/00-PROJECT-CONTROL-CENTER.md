# Thread 00 — Project Control Center
Versi 2.0 — 22 November 2026. Perubahan v2: gate evidence checklist; decision log terisi (D-001–D-007); risk register terisi (R-01–R-09); kepemilikan REA & Token Efficiency Engine; bagian lisensi, anggaran/jadwal, pemilik & ritme kerja; glosarium; format handover konkret.

## Mandat
Pusat kendali seluruh proyek IDNBot: visi, roadmap, dependensi, keputusan, risiko, status, dan handover. Pekerjaan substantif tetap dilakukan pada thread bidang masing-masing.

## Identitas
IDNBot = My Independent Bot. Produk diarahkan menjadi asisten/agen AI yang ultralight, supersmart, effortless, hemat biaya, provider-agnostic, aman, dan terus berkembang secara terkendali.

## Peta thread resmi
00 Project Control Center; 01 Research & Technical Audit; 02 Product Requirements & Strategy; 03 System Architecture & Security; 04 Development Environment & Foundation; 05 Core Development; 06 Dashboard & UX; 07 Intelligence & Evolution Engine; 08 Testing, Deployment & Release.

## Kepemilikan lintas thread (v2)
- **REA (Research, Evaluation & Adaptation): pemilik tunggal Thread 07.** Thread 01 melakukan riset awal dan menyerahkan pipeline REA ke 07; Thread 02, 05, dan 08 cukup merujuk ke 07, bukan mendefinisikan ulang.
- **Token Efficiency Engine: dibangun Thread 05, disempurnakan Thread 07.** Thread 05 memiliki implementasi dan kontrak interface; Thread 07 memiliki strategi routing, benchmarking, dan proposal penyempurnaan. Perubahan interface butuh persetujuan kedua thread.
- **Mock provider: kontrak dimiliki Thread 04** (skeleton + kontrak adapter); Thread 05 mengimplementasikan perilaku mock sesuai kontrak itu. Satu sumber kebenaran, tidak ada kontrak mock kedua.

## Tata kelola
- Setiap thread mengikuti mandat, dependensi, deliverables, dan kriteria selesai.
- Bedakan fakta terverifikasi, asumsi, hipotesis, dan keputusan.
- Catat perubahan scope beserta alasan dan dampaknya.
- Jangan menyatakan selesai hanya karena diskusi berhenti.
- Buat handover bila thread dilanjutkan di percakapan lain (format di bawah).
- Setiap klaim faktual memakai label: **terverifikasi** (sumber primer + tanggal), **parsial** (sebagian terverifikasi), **tidak tersedia** (dicari, tidak ditemukan), atau **belum terverifikasi**.

## Gerbang proyek
G0 discovery; G1 PRD; G2 arsitektur/security; G3 engineering ready; G4 core alpha; G5 feature complete; G6 release candidate; G7 production release.

### Gate evidence checklist (v2)
Sebuah gerbang lulus hanya bila artefak buktinya ada, diverifikasi, dan dicatat di sini. Verifikator adalah pemilik thread terkait + pemilik Thread 00 (dua pasang mata; bila proyek solo, verifikasi dilakukan lewat checklist tertulis dan bukti artefak, bukan dari ingatan).

| Gerbang | Artefak bukti wajib | Verifikator | Kriteria lulus |
|---|---|---|---|
| G0 discovery | Laporan riset Thread 01 + jawaban discovery Thread 02 (Q1–Q8) | 00 + 01 + 02 | Semua area riset utama berlabel; tidak ada pertanyaan discovery kritis yang belum dijawab |
| G1 PRD | PRD + requirement register + scope rilis + matriks prioritas | 00 + 02 | PRD dapat dipakai engineering & QA tanpa menebak; target angka v0.1 ditetapkan (final atau sementara berlabel) |
| G2 arsitektur/security | C4 + sequence/deployment diagrams + ERD + kontrak API/event + threat model + permission matrix + ADR stack | 00 + 03 | Semua requirement terpetakan; failure path jelas; setiap risiko arsitektur punya mitigasi |
| G3 engineering ready | Repo + toolchain terkunci + CI hijau + mock provider + developer guide | 00 + 04 | Developer baru bisa setup dari dokumentasi; build/test reproducible |
| G4 core alpha | Core v0.1 end-to-end + Token Efficiency Engine + test kritis lulus | 00 + 05 | Satu task end-to-end berjalan; provider dapat diganti tanpa mengubah business logic; biaya tercatat |
| G5 feature complete | Semua fitur scope v0.1 + UI P0 + scheduler + multi-agent sesuai scope | 00 + 05 + 06 | Acceptance criteria tiap requirement terpenuhi; tidak ada fitur scope v0.1 yang tertunda tanpa keputusan |
| G6 release candidate | Test reports + benchmark + security assessment + defect register bersih dari blocker/critical | 00 + 08 | Semua acceptance gate lulus; risiko residual diterima eksplisit dan tercatat |
| G7 production release | Deployment guide + monitoring aktif + backup/restore & rollback teruji + release notes | 00 + 08 | Deployment repeatable; restore & rollback teruji; owner operasi jelas |

## Format laporan
Status; tujuan; pekerjaan selesai; bukti; keputusan; risiko; dependensi; pekerjaan tersisa; langkah berikutnya.

## Decision log
ID, tanggal, konteks, opsi, keputusan, alasan, dampak, thread terdampak, status.

| ID | Tanggal | Keputusan | Alasan | Thread terdampak | Status |
|---|---|---|---|---|---|
| D-001 | 2026-11-22 | Token Efficiency Engine wajib sejak v0.1, lengkap dengan quality guardrail dan eskalasi | Efisiensi biaya adalah nilai inti produk; tanpa guardrail, optimasi bisa merusak kualitas | 02, 05, 07, 08 | Berlaku |
| D-002 | 2026-11-22 | Core tidak bergantung pada dashboard | Core harus bisa jalan headless (CLI/API/scheduler); dashboard adalah lapisan opsional | 03, 05, 06 | Berlaku |
| D-003 | 2026-11-22 | Tidak ada self-rewrite produksi tanpa review, test, approval, versioning, dan rollback | Mencegah perubahan otonom yang tidak terkendali | 03, 05, 07, 08 | Berlaku |
| D-004 | 2026-11-22 | Provider-agnostic: provider/model dapat diganti tanpa mengubah business logic | Menghindari vendor lock-in; memungkinkan routing biaya/kualitas | 03, 05 | Berlaku |
| D-005 | 2026-11-22 | REA dimiliki Thread 07; Token Efficiency Engine dibangun 05 dan disempurnakan 07 | Menghindari definisi ganda dan konflik kepemilikan lintas thread | 01, 02, 05, 07, 08 | Berlaku |
| D-006 | 2026-11-22 | Bahasa dokumen framework: Bahasa Indonesia | Bahasa kerja pemilik proyek; keputusan bahasa UI produk masih terbuka (lihat Q3 discovery) | Semua | Berlaku |
| D-007 | 2026-11-22 | Target angka v0.1 memakai nilai sementara berlabel hingga divalidasi baseline Thread 01 | Gerbang tidak boleh diblokir ketiadaan baseline, tapi angka tanpa validasi tidak boleh dianggap final | 01, 02, 08 | Berlaku |

## Risk register
Probabilitas (R/S/T = Rendah/Sedang/Tinggi), dampak (R/S/T), mitigasi, pemilik, status.

| ID | Risiko | Prob. | Dampak | Mitigasi | Pemilik | Status |
|---|---|---|---|---|---|---|
| R-01 | Biaya model membengkak (penggunaan tak terkendali) | S | T | Token Efficiency Engine + budget limit + alert biaya + telemetry per task | 05, 07 | Terbuka |
| R-02 | Vendor lock-in (provider/model/framework) | S | S | Adapter contract provider-agnostic; evaluasi lisensi di Thread 01 | 01, 03 | Terbuka |
| R-03 | Kebocoran data / secret | R | T | Secret manager; redaction di log; enkripsi; audit akses; tidak ada secret di repo | 03, 04 | Terbuka |
| R-04 | Prompt injection | T | T | Validasi input; pemisahan instruksi/data; allowlist tool; approval aksi konsekuensial; regression test injeksi | 03, 05, 08 | Terbuka |
| R-05 | Tool misuse / runaway loop | S | T | Timeout, budget langkah, loop detection, cancellation, rate/concurrency limit | 05 | Terbuka |
| R-06 | Perubahan otonom yang merusak produksi | R | T | Larangan self-rewrite (D-003); sandbox; approval sesuai risiko; rollback teruji | 07, 08 | Terbuka |
| R-07 | Resource exhaustion (CPU/RAM/disk) | S | S | Budget resource; observability; load/soak test; graceful degradation | 05, 08 | Terbuka |
| R-08 | Kehilangan data (korupsi, hapus tak sengaja) | R | T | Backup terjadwal + uji restore; soft delete untuk data kritis; migration teruji | 03, 08 | Terbuka |
| R-09 | Kompleksitas berlebihan (over-engineering) | T | S | Prinsip "hindari komponen tanpa kebutuhan"; scope v0.1 minimum; review scope tiap gerbang | 00, 02, 03 | Terbuka |

## Lisensi & distribusi (v2 — BELUM DIPUTUSKAN)
Keputusan ini memengaruhi audit lisensi Thread 01 dan arsitektur Thread 03, jadi harus diputuskan **sebelum G1**. Opsi: (a) open source (lisensi permissive, mis. MIT/Apache-2.0); (b) source-available / tertutup; (c) freemium (core gratis, fitur lanjutan berbayar). Pertanyaan terkait: apakah IDNBot untuk pemakaian pribadi saja atau didistribusikan ke publik (lihat Q2 discovery, Thread 02). Sampai diputuskan, Thread 01 menilai kandidat dengan asumsi **distribusi publik mungkin terjadi** (pilih lisensi yang kompatibel dengan ketiga opsi bila memungkinkan).

## Anggaran & jadwal target (v2 — BELUM DIISI)
- **Anggaran pengembangan:** belum ditetapkan. Isi sebelum G1: batas biaya bulanan API model untuk development/testing, dan biaya infrastruktur (VPS/domain bila ada).
- **Jadwal target per gerbang:** belum ditetapkan. Isi setelah jawaban discovery (Thread 02) tersedia. Format: `Gerbang — target tanggal — pemilik`.
- Aturan: tanggal target boleh berubah hanya lewat keputusan tercatat di decision log beserta alasannya; keterlambatan bukan kegagalan bila dicatat dan scope disesuaikan.

## Pemilik & ritme kerja (v2)
- **Pemilik proyek:** Agung (pengambil keputusan akhir, verifikator gerbang).
- **Pemilik per thread:** isi nama saat thread dimulai (format: `Thread 0X — pemilik — mulai tanggal`).
- **Ritme:** checkpoint singkat tiap thread selesai satu deliverable; review antar-thread sebelum tiap gerbang; Thread 00 diperbarui setiap ada keputusan, perubahan scope, atau risiko baru — bukan hanya di akhir proyek.

## Kepatuhan privasi (v2)
Bila IDNBot menyimpan data pengguna (termasuk memori percakapan), patuhi UU Perlindungan Data Pribadi (UU PDP) Indonesia: persetujuan, hak akses/hapus, retensi minimal, dan keamanan data. Thread 03 memasukkan ini ke threat model; Thread 08 menguji alur export/delete.

## Glosarium (v2)
- **REA** — Research, Evaluation & Adaptation: siklus riset berkelanjutan untuk menemukan, menilai, dan mengadopsi kapabilitas baru secara terkendali.
- **Token Efficiency Engine (TEE)** — subsistem routing model, budgeting konteks/token, caching, dan akuntansi biaya per task.
- **Gerbang (G0–G7)** — titik keputusan proyek; lulus hanya dengan artefak bukti yang diverifikasi.
- **Handover** — dokumen serah-terima saat thread dilanjutkan di percakapan/sesi lain.
- **Sandbox** — lingkungan eksekusi terisolasi untuk kode, tool, dan eksperimen.
- **MoSCoW/RICE** — metode prioritisasi requirement (Must/Should/Could/Won't; Reach-Impact-Confidence-Effort).
- **ADR** — Architecture Decision Record: catatan keputusan arsitektur beserta konteks dan konsekuensi.
- **Quality guardrail** — ambang kualitas minimum; bila optimasi menurunkannya, optimasi dibatalkan atau dieskalasi.

## Format handover (v2)
Setiap handover antar-percakapan/sesi memakai format ini:
1. **Konteks:** thread, gerbang saat ini, ringkasan 3–5 kalimat.
2. **Keputusan yang sudah dibuat:** ID decision log + ringkasan.
3. **Pekerjaan selesai + bukti:** deliverable dan lokasi artefaknya.
4. **Pekerjaan berjalan:** status terakhir dan langkah berikutnya yang konkret.
5. **Risiko/asumsi terbuka:** ID risk register + asumsi yang belum terverifikasi.
6. **File terkait:** daftar path file yang relevan.

## Kriteria selesai
Thread ini aktif sepanjang proyek. Setiap gerbang hanya dilewati setelah keluaran thread terkait diverifikasi dan keputusan penting tercatat.

## Penyempurnaan v3 — kendali perubahan dan konsistensi proyek

### Status otoritatif
Dokumen ini adalah indeks tata kelola. Bila ada konflik, urutan otoritasnya:
1. keputusan terbaru berstatus **disetujui** di Decision Log;
2. requirement/ADR yang disetujui;
3. dokumen thread terbaru yang telah disetujui;
4. draf, asumsi, dan usulan.
Tanggal file yang lebih baru tidak otomatis mengalahkan keputusan yang belum dicabut.

### Definisi gerbang yang diperjelas
- **G0 — Discovery selesai:** persona awal, tujuan, konteks penggunaan, platform kandidat, dan masalah utama dipahami. Jawaban discovery minimum tercatat. Belum berarti PRD final.
- **G1 — Product baseline:** PRD v0.1, scope, requirement IDs, metrik, dan out-of-scope disetujui. Target yang belum punya bukti tetap berstatus provisional.
- **G2 — Architecture baseline:** ADR, diagram, kontrak, threat model, permission matrix, dan data lifecycle disetujui.
- **G3 — Engineering ready:** repository, CI, environment, mock contract, dan quick start teruji.
- **G4 — Core alpha:** jalur inti berjalan end-to-end dengan test otomatis.
- **G5 — Feature complete / UX validated:** scope rilis terimplementasi, usability dan integrasi utama diuji.
- **G6 — Release candidate:** acceptance, security, benchmark, backup/restore, upgrade/rollback, dan runbook diperiksa.
- **G7 — Production release:** deployment disetujui, monitoring aktif, pemilik operasi ditetapkan, dan periode observasi awal selesai.

### Traceability wajib
Setiap requirement harus dapat ditelusuri:
`Requirement ID → desain/ADR → modul/PR → test case → hasil/bukti → status release`.
Requirement tanpa test atau alasan pengecualian tidak boleh dianggap terpenuhi.

### Definition of Done lintas-thread
Sebuah deliverable baru dianggap selesai jika:
- file/artefak tersedia dan memiliki versi;
- reviewer/penanggung jawab disebut;
- acceptance criteria diperiksa;
- bukti (test, benchmark, sumber, atau keputusan) dilampirkan;
- risiko dan keterbatasan dicatat;
- dependensi dan thread penerima diperbarui.

### Pengelolaan perubahan
Perubahan scope, target angka, interface, lisensi, atau kewenangan otonomi harus memiliki change request: alasan, alternatif, dampak biaya/resource/security, thread terdampak, keputusan, dan tanggal berlaku. Breaking change wajib memperbarui kontrak, test, migration, dan changelog.

### Aturan status
Gunakan hanya: `PROPOSED`, `IN PROGRESS`, `BLOCKED`, `IN REVIEW`, `APPROVED`, `REJECTED`, `DEPRECATED`. Hindari label "selesai" tanpa bukti dan reviewer.
