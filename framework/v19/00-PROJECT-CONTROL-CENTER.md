# Thread 00 — Project Control Center
Versi 19.0 — 24 November 2026. Perubahan v19: COND-G6-001(a) DITUTUP (retensi final disetujui + diimplementasikan); uji E2E O-04 lulus; desain M1 retrieval vektor (draf) ditulis; status proyek G7 persiapan; roadmap diperbarui.

## Mandat
Pusat kendali seluruh proyek IDNBot: visi, roadmap, dependensi, keputusan, risiko, status, dan handover. Pekerjaan substantif tetap dilakukan pada thread bidang masing-masing.

## Identitas
IDNBot = My Independent Bot. Produk diarahkan menjadi asisten/agen AI yang ultralight, supersmart, effortless, hemat biaya, provider-agnostic, aman, dan terus berkembang secara terkendali.

## Versi framework vs versi produk
- **Versi framework** (v1, v2, v3, v4, v5, v6, v7, …) adalah versi dokumen kerja ini. **Versi produk** (v0.1, v0.x, v1.0) adalah versi perangkat lunak IDNBot. Keduanya tidak berhubungan: framework v7 mengatur pembangunan produk v0.1.
- Setiap dokumen mencantumkan versi framework-nya di baris pertama. Perubahan framework mengikuti kebijakan pemeliharaan di akhir dokumen ini.

## Peta thread resmi
00 Project Control Center; 01 Research & Technical Audit; 02 Product Requirements & Strategy; 03 System Architecture & Security; 04 Development Environment & Foundation; 05 Core Development; 06 Dashboard & UX; 07 Intelligence & Evolution Engine; 08 Testing, Deployment & Release.
Dokumen pendukung (bukan thread): `TEMPLATES.md` (template + contoh terisi), `IMPLEMENTATION-CHECKLIST-vX.md` (checklist eksekusi), `README-INDEX-vX.md` (indeks paket), `CHANGELOG-vX.md` (riwayat perubahan framework), `SHA256SUMS.txt` (checksum paket). Di sini `vX` berarti versi framework yang sedang berjalan; nama berkas berversi memakai nomor versi itu.

## Kepemilikan lintas thread
- **REA (Research, Evaluation & Adaptation): pemilik tunggal Thread 07.** Thread 01 melakukan riset awal dan menyerahkan pipeline REA ke 07 setelah G1; Thread 02, 05, dan 08 cukup merujuk ke 07, bukan mendefinisikan ulang.
- **Token Efficiency Engine: dibangun Thread 05, disempurnakan Thread 07.** Thread 05 memiliki implementasi dan kontrak interface; Thread 07 memiliki strategi routing, benchmarking, dan proposal penyempurnaan. Perubahan interface butuh persetujuan kedua thread.
- **Mock provider: kontrak dimiliki Thread 04** (skeleton + kontrak adapter); Thread 05 mengimplementasikan perilaku mock sesuai kontrak itu. Satu sumber kebenaran, tidak ada kontrak mock kedua.
- **Template dan contoh kerja: dimiliki Thread 00** (`TEMPLATES.md`); thread lain merujuk, bukan menyalin.

## Tata kelola
- Setiap thread mengikuti mandat, dependensi, deliverables, dan kriteria selesai.
- Bedakan fakta terverifikasi, asumsi, hipotesis, dan keputusan.
- Catat perubahan scope beserta alasan dan dampaknya.
- Jangan menyatakan selesai hanya karena diskusi berhenti.
- Buat handover bila thread dilanjutkan di percakapan lain (format di bawah).
- Setiap klaim faktual memakai label: **terverifikasi** (sumber primer + tanggal), **parsial** (sebagian terverifikasi), **tidak tersedia** (dicari, tidak ditemukan), atau **belum terverifikasi**.
- **Status yang diizinkan:** `PROPOSED`, `IN PROGRESS`, `BLOCKED`, `IN REVIEW`, `APPROVED`, `REJECTED`, `DEPRECATED`. Hindari label "selesai" tanpa bukti dan reviewer. Checklist eksekusi memakai kosakata yang sama: item baru berstatus `PROPOSED`, item selesai berstatus `APPROVED` (dengan bukti); `N/A` hanya dengan alasan dan persetujuan pemilik proyek.

### Urutan otoritas (bila ada konflik antar-dokumen)
1. Keputusan terbaru berstatus disetujui di Decision Log.
2. Requirement/ADR yang disetujui.
3. Dokumen thread terbaru yang telah disetujui.
4. Draf, asumsi, dan usulan.
Tanggal file yang lebih baru tidak otomatis mengalahkan keputusan yang belum dicabut.

## Gerbang proyek
G0 discovery; G1 PRD; G2 arsitektur/security; G3 engineering ready; G4 core alpha; G5 feature complete; G6 release candidate; G7 production release.

### Definisi gerbang, bukti, dan kriteria lulus
Sebuah gerbang lulus hanya bila artefak buktinya ada, diverifikasi, dan dicatat di sini. Verifikator adalah pemilik thread terkait + pemilik Thread 00 (dua pasang mata; bila proyek solo, verifikasi dilakukan lewat checklist tertulis dan bukti artefak, bukan dari ingatan). Template catatan gate review: `TEMPLATES.md` (T6).

| Gerbang | Definisi | Artefak bukti wajib | Verifikator | Kriteria lulus |
|---|---|---|---|---|
| G0 discovery | Persona awal, tujuan, konteks penggunaan, platform kandidat, dan masalah utama dipahami | Laporan riset Thread 01 + jawaban discovery Thread 02 (Q1–Q8) | 00 + 01 + 02 | Semua area riset utama berlabel; tidak ada pertanyaan discovery kritis yang belum dijawab. Belum berarti PRD final |
| G1 product baseline | PRD v0.1, scope, requirement IDs, metrik, dan out-of-scope disetujui | PRD + requirement register + scope rilis + matriks prioritas | 00 + 02 | PRD dapat dipakai engineering & QA tanpa menebak; target angka ditetapkan (final atau sementara berlabel) |
| G2 architecture baseline | ADR, diagram, kontrak, threat model, permission matrix, dan data lifecycle disetujui | C4 + sequence/deployment diagrams + ERD + kontrak API/event + threat model + permission matrix + ADR stack | 00 + 03 | Semua requirement terpetakan; failure path jelas; setiap risiko arsitektur punya mitigasi |
| G3 engineering ready | Repository, CI, environment, mock contract, dan quick start teruji | Repo + toolchain terkunci + CI hijau + mock provider + developer guide | 00 + 04 | Developer baru bisa setup dari dokumentasi; build/test reproducible |
| G4 core alpha | Jalur inti berjalan end-to-end dengan test otomatis | Core v0.1 end-to-end + Token Efficiency Engine + test kritis lulus | 00 + 05 | Satu task end-to-end berjalan; provider dapat diganti tanpa mengubah business logic; biaya tercatat |
| G5 feature complete / UX validated | Scope rilis terimplementasi, usability dan integrasi utama diuji | Semua fitur scope v0.1 + UI P0 + scheduler + multi-agent sesuai scope | 00 + 05 + 06 | Acceptance criteria tiap requirement terpenuhi; tidak ada fitur scope v0.1 yang tertunda tanpa keputusan |
| G6 release candidate | Acceptance, security, benchmark, backup/restore, upgrade/rollback, dan runbook diperiksa | Test reports + benchmark + security assessment + defect register bersih dari blocker/critical | 00 + 08 | Semua acceptance gate lulus; risiko residual diterima eksplisit dan tercatat |
| G7 production release | Deployment disetujui, monitoring aktif, pemilik operasi ditetapkan, periode observasi awal selesai | Deployment guide + monitoring aktif + backup/restore & rollback teruji + release notes | 00 + 08 | Deployment repeatable; restore & rollback teruji; owner operasi jelas |

### Definition of Done lintas-thread
Sebuah deliverable baru dianggap selesai jika: file/artefak tersedia dan memiliki versi; reviewer/penanggung jawab disebut; acceptance criteria diperiksa; bukti (test, benchmark, sumber, atau keputusan) dilampirkan; risiko dan keterbatasan dicatat; dependensi dan thread penerima diperbarui.

### Aturan keputusan gerbang
- Setiap gate menghasilkan satu catatan `PASS`, `PASS WITH CONDITIONS`, atau `FAIL`; status bersyarat wajib memiliki pemilik, tenggat, dan bukti penutupan.
- Tidak boleh meluluskan gate dengan blocker/critical terbuka. Temuan high hanya dapat diterima melalui risk acceptance tertulis oleh pemilik yang berwenang dan tidak boleh menyangkut pelanggaran hukum, kebocoran aktif, atau kontrol keamanan wajib yang gagal.
- Bukti harus menunjuk artefak yang dapat diperiksa (commit, laporan test, benchmark, ADR, konfigurasi non-secret). Pernyataan "sudah dites" tanpa bukti bukan bukti.
- Gate bukan sekadar rapat status. Keputusan, pengecualian, dan syarat harus tercatat sebelum pekerjaan pada gate berikutnya dianggap dimulai.

### Register kondisi gerbang
Setiap kondisi dari status `PASS WITH CONDITIONS` dicatat di register ini (format: `COND-ID | gate | kondisi | pemilik | tenggat | bukti penutupan | status`). Kondisi yang melewati tenggat tanpa bukti penutupan mengubah status gate terkait menjadi `FAIL` hingga diselesaikan atau diterima ulang secara eksplisit. Register diperbarui pada setiap gate review berikutnya; kondisi yang belum tertutup ikut terbawa dan terlihat.

| ID | Gate | Kondisi | Pemilik | Tenggat | Bukti penutupan | Status |
|---|---|---|---|---|---|---|
| COND-001 | G0 | Pemilik mengonfirmasi atau mengubah jawaban provisional Q1–Q4, Q7–Q8 | Agung | 30 Nov 2026 | Konfirmasi tertulis pemilik 23 Nov 2026 ("1. setuju") dicatat di `DISCOVERY-DRAF-PROVISIONAL.md` | **CLOSED** 23 Nov 2026 |
| COND-002 | G1 | Pemilik menyetujui PRD v0.1-draf-02 (atau meminta amendemen) | Agung | 30 Nov 2026 | Persetujuan tertulis pemilik 23 Nov 2026 ("2. setuju") dicatat di riwayat perubahan PRD | **CLOSED** 23 Nov 2026 |
| COND-003 | G1 | Keputusan lisensi/distribusi IDNBot (open source / source-available / freemium) | Agung | 7 Des 2026 | Keputusan pemilik 23 Nov 2026 ("3. opensource") dicatat sebagai D-015 | **CLOSED** 23 Nov 2026 |
| COND-004 | G1 | Review eksternal interpretasi lisensi diperoleh, atau pemilik mencatat risk acceptance tertulis dengan tanggal tinjau ulang | Agung (keputusan) + Muse (penyiapan) | 7 Des 2026 | Risk acceptance tertulis pemilik 23 Nov 2026 ("4. ok terima semua") | **CLOSED** 23 Nov 2026 |
| COND-G3-001 | G3 | Repo di-push ke GitHub (`github.com/agungmyid-git/idnbot`, PRIVAT) dan GitHub Actions terkonfirmasi hijau | Agung + Muse | 30 Nov 2026 | Snapshot push commit `e51824f` (23 Nov 19:42 WIB) + workflow CI commit `f3db0b1` + run CI #1 HIJAU 2 mnt 3 dtk (https://github.com/agungmyid-git/idnbot/actions/runs/45177215251); catatan penutupan `gate-reviews/COND-G3-001-CLOSURE-2026-11-23.md` | **CLOSED** 23 Nov 2026 |
| COND-G5-001 | G5 | Verifikasi live WhatsApp: pairing dengan HP pemilik, kirim/terima pesan sungguhan, laporan tugas terjadwal terkirim | Agung + Muse | 30 Nov 2026 | Percakapan WhatsApp nyata + laporan terjadwal terkirim | OPEN |
| COND-G6-001 | G6 | Keputusan pemilik: (a) kebijakan retensi final (usulan siap di `release/RETENTION-PROPOSAL.md`); (b) API key Vikey untuk baseline live tier berbayar; (c) visibilitas repo + lisensi — SELESAI SEBAGIAN: repo diputuskan PRIVAT 23 Nov 2026, lisensi ditunda ke rilis publik | Agung | 30 Nov 2026 | Keputusan tertulis pemilik + API key tersimpan | OPEN (sebagian) |

Sumber: catatan gate review G0/G1, 23 Nov 2026 (`gate-reviews/G0-G1-2026-11-23.md`), seksi "Penutupan kondisi". Kedua gerbang kini PASS penuh. COND-G3-001 dari catatan gate review G3 (`gate-reviews/G3-2026-11-23.md`).

### Traceability wajib
Setiap requirement harus dapat ditelusuri: `Requirement ID → desain/ADR → modul/PR → test case → hasil/bukti → status release`. Requirement tanpa test atau alasan pengecualian tidak boleh dianggap terpenuhi. Template matriks: `TEMPLATES.md` (T5).

### Pengelolaan perubahan
Perubahan scope, target angka, interface, lisensi, atau kewenangan otonomi harus memiliki change request: alasan, alternatif, dampak biaya/resource/security, thread terdampak, keputusan, dan tanggal berlaku. Breaking change wajib memperbarui kontrak, test, migration, dan changelog. Template: `TEMPLATES.md` (T4).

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
| D-007 | 2026-11-22 | Target angka v0.1 memakai nilai sementara berlabel hingga divalidasi baseline Thread 01 | Gerbang tidak boleh diblokir ketiadaan baseline, tapi angka tanpa validasi tidak boleh dianggap final | 01, 02, 08 | Berlaku (diperkuat D-010) |
| D-008 | 2026-11-22 | Versi framework dibedakan dari versi produk; perubahan framework mengikuti kebijakan pemeliharaan framework | Mencegah kebingungan antara "framework version" dan "produk v0.1"; perubahan dokumen harus terkendali seperti perubahan kode | Semua | Berlaku |
| D-009 | 2026-11-22 | Sinyal rollback (penurunan task success, kenaikan error/biaya) adalah pemicu investigasi, bukan perintah rollback otomatis | Ambang mentah dapat terpicu fluktuasi provider atau sampel kecil; keputusan rollback oleh operator sesuai runbook, kecuali containment segera untuk Sev-1 | 07, 08 | Berlaku |
| D-010 | 2026-11-22 | Target angka menjadi acceptance final hanya setelah: Q1–Q5 dijawab, platform dipilih, baseline Thread 01 tersedia, dan pemilik proyek menyetujui | Satu syarat saja tidak cukup; keempatnya bersama-sama memberi dasar yang dapat dipertanggungjawabkan | 01, 02, 08 | Berlaku |
| D-011 | 2026-11-22 | Platform utama v0.1: VPSHosting.id VPS Pro (2 vCPU, 4 GB RAM, 60 GB NVMe, Rp32.000/bln, Jakarta, bandwidth unlimited); STB/server rumah sebagai platform sekunder best effort | Keputusan pemilik proyek: VPS lokal jauh lebih murah daripada Contabo, bayar rupiah via QRIS, latensi rendah ke pengguna Indonesia; harga terverifikasi dari vpshosting.id 22 Nov 2026 | 01, 02, 03, 04, 08 | Berlaku |
| D-012 | 2026-11-22 | Angka anggaran (plafon biaya, biaya infrastruktur) tidak boleh dikarang oleh tim riset/framework; bila pemilik belum menetapkan, status dicatat OPEN disertai worksheet perhitungan (T11), bukan angka usulan yang tampak seperti keputusan | Draf discovery Q6 memuat angka Rp150.000/bln yang dikarang tim riset dan ditolak pemilik proyek; angka karangan mengaburkan apa yang diputuskan vs diasumsikan | 00, 02 | Berlaku |
| D-013 | 2026-11-22 | ADR-001: Core ditulis di Go tanpa framework orkestrasi berat; agent loop langsung di atas klien HTTP OpenAI-compatible; fallback GoAI SDK, lalu Eino bila butuh graph/multi-agent | Audit ekosistem agen Go (Thread 01, v7): Referensi F ditolak (170+ dependensi, pemeliharaan lambat); framework berat bertentangan dengan target ultralight. DIKUNCI 23 Nov 2026 dari baseline: Go terukur 8 ms / 5,7 MB; Referensi D gateway 4,2 dtk melanggar target startup (ADR-001) | 01, 03, 04, 05 | Berlaku |
| D-014 | 2026-11-23 | Q6: plafon biaya model/API Rp100.000/bulan (provisional), bentuk hybrid — Vikey.ai pay-as-you-go sebagai provider utama tier menengah, tier murah via Luna (Vikey/direct) atau lokal, API langsung sebagai fallback. Token Plan Vikey tidak dipilih sebagai jalur utama | Keputusan pemilik proyek (23 Nov 2026, 01.05 WIB). Tarif Vikey terverifikasi dari vikey.ai: Terra Rp5.400 masuk/Rp36.000 keluar per 1 jt token, Luna Rp1.080 masuk; endpoint OpenAI-compatible (api.vikey.ai/v1), bayar QRIS. Token Plan ditolak sebagai jalur utama: satu model id pilihan Vikey, kuota fair-use tidak dipublikasikan, routing 5 tier tidak dapat berfungsi melaluinya | 00, 02, 03, 05 | Berlaku |
| D-015 | 2026-11-23 | Lisensi/distribusi: **open source, lisensi permissive** (pilihan MIT vs Apache-2.0 DITUNDA ke rilis publik pertama; repo PRIVAT selama pengembangan — keputusan pemilik 23 Nov 2026 18:52 WIB) | Keputusan pemilik proyek (23 Nov 2026, 07.34 WIB). Menutup COND-003. Riset Thread 01 sudah menilai kandidat dengan asumsi distribusi publik, jadi tidak ada dampak mendesak ke dependensi; Referensi A tetap REJECT sebagai basis kode (FSL melarang produk pesaing) | 00, 01, 03, 04, 08 | Berlaku |
| D-G2-01 | 2026-11-23 | Arsitektur satu proses Core Go (ADR-001) + SQLite WAL in-process (ADR-002); Dashboard P0 klien tipis di atas API Core, tanpa state sendiri | Disetujui pemilik (23 Nov 2026, 15.36 WIB, gate review G2 PASS). Membuat NFR-001 (≤256 MB) dan NFR-003 (≤3 dtk) dapat dicapai — baseline Go 5,7 MB / 8 ms | 03, 05, 06 | Berlaku |
| D-G2-02 | 2026-11-23 | Kanal WhatsApp v0.1 polling-first; Telegram (Should) ditunda sampai kanal WhatsApp stabil | Disetujui pemilik (gate review G2 PASS). Tanpa IPv4 dedicated, webhook inbound tidak diandalkan (ADR-005) | 03, 05 | Berlaku |
| D-G2-03 | 2026-11-23 | Kontrak API berversi `/api/v1` + event `idnbot.*`; perubahan breaking menaikkan major | Disetujui pemilik (gate review G2 PASS). Sesuai kebijakan versioning Thread 03 | 03, 05, 06 | Berlaku |
| D-G2-04 | 2026-11-23 | Matriks permission final (Owner/Operator/Viewer/Agent) seperti di `G2-permission-matrix.md` | Disetujui pemilik (gate review G2 PASS). Agent tidak pernah menyetujui aksinya sendiri; aksi di luar scope v0.1 selalu ditolak | 03, 05 | Berlaku |
| D-G2-05 | 2026-11-23 | Sandbox tetap tanpa eksekusi kode arbitrer di v0.1 (ADR-004); tool berjalan sebagai proses OS terisolasi dengan batas resource | Disetujui pemilik (gate review G2 PASS). Konsisten dengan ADR-004 | 03, 05 | Berlaku |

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
| R-10 | Framework bloat / drift dokumentasi (aturan ganda, kontradiksi antar-thread) | S | S | Aturan konsolidasi: integrasi, bukan lampiran berlapis; satu glosarium; audit referensi silang tiap versi framework | 00 | Terbuka |
| R-11 | VPSHosting.id: belum terverifikasi apakah paket VPS sudah termasuk IPv4 publik (IP dedicated tercantum sebagai add-on +Rp20.000/bln) | S | S | Verifikasi ke halaman paket/client area sebelum order; bila add-on diperlukan, masukkan ke worksheet T11 | 04, 08 | **Tertutup 23 Nov 2026** — terverifikasi dari FAQ vpshosting.id/vps: akses publik via port forwarding (SSH + 40 port bebas); IPv4 dedicated add-on +Rp20.000/bln; diputuskan mulai tanpa add-on (ADR-005) |
| R-12 | Ekosistem framework agen Go masih muda; kandidat utama (Referensi F) pemeliharaannya lambat | S | S | Core tanpa framework orkestrasi berat (D-013); dependensi minimal; REA memantau Eino/GoAI SDK/ADK Go | 01, 03, 05, 07 | Terbuka |
| R-13 | Ketergantungan reseller Vikey.ai: diskon 55–88% di bawah harga resmi mekanismenya tidak dijelaskan; ketentuan/harga dapat berubah; data melewati pihak ketiga (klaim tidak disimpan — tidak terverifikasi) | S | S | API provider langsung dipertahankan sebagai fallback (D-014, ADR-003); gateway mencatat provider per request untuk audit; REA memantau perubahan tarif/ketentuan Vikey | 03, 05, 07 | Terbuka |

## Lisensi & distribusi (DIPUTUSKAN — D-015, 23 Nov 2026)
**Open source, lisensi permissive.** Pilihan spesifik (MIT vs Apache-2.0) diputuskan sebelum rilis publik pertama. Asumsi Thread 01 ("distribusi publik mungkin terjadi") kini terkonfirmasi sebagai keputusan; evaluasi lisensi kandidat di laporan riset tetap berlaku — Referensi A REJECT sebagai basis kode (FSL melarang produk pesaing), Referensi D MIT tetap referensi perilaku. Review eksternal interpretasi lisensi ditutup via risk acceptance tertulis pemilik (COND-004); review eksternal tetap dapat dilakukan sukarela di kemudian hari.

## Anggaran & jadwal target
- **Anggaran pengembangan (Q6 — DIPUTUSKAN, D-014):** plafon biaya model/API **Rp100.000/bulan (provisional)**, bentuk hybrid — Vikey.ai pay-as-you-go sebagai provider utama tier menengah, tier murah via Luna (Vikey/direct) atau lokal, API langsung sebagai fallback. Alert pada 80% (Rp80.000); saat limit tercapai, tugas berhenti atau meminta approval (FR-007). Ditinjau ulang setelah 30 hari pemakaian aktual atau bila tarif berubah material. Biaya infrastruktur: VPS Pro Rp32.000/bln (D-011); IPv4 dedicated opsional +Rp20.000/bln, tidak dipakai di awal (ADR-005).
- Nilai Q6 boleh berstatus `provisional`, tetapi tidak boleh kosong saat G1. Status provisional berarti angka sementara yang disetujui sebagai batas eksperimen, bukan komitmen biaya jangka panjang. Per D-012, angka Q6 yang belum ditetapkan pemilik dicatat OPEN — draf discovery yang memuat angka Rp150.000/bln (usulan tim riset) DITARIK dan tidak berlaku. Worksheet T11 menunjukkan apa yang dibeli berbagai plafon pada tarif terverifikasi agar pemilik menetapkan dengan angka, bukan menebak.
- Catat mata uang, periode, pajak/biaya tambahan, siapa yang berwenang menaikkan limit, dan perilaku sistem saat limit tercapai. Default aman: hentikan atau minta approval; jangan menaikkan limit otomatis.
- **Jadwal target per gerbang:** belum ditetapkan. Isi setelah jawaban discovery (Thread 02) tersedia. Format: `Gerbang — target tanggal — pemilik`.
- Aturan: tanggal target boleh berubah hanya lewat keputusan tercatat di decision log beserta alasannya; keterlambatan bukan kegagalan bila dicatat dan scope disesuaikan.

## Pemilik, RACI & ritme kerja
- **Pemilik proyek:** Agung (pengambil keputusan akhir, verifikator gerbang).
- **Pemilik per thread:** isi nama saat thread dimulai (format: `Thread 0X — pemilik — mulai tanggal`).

### RACI mode solo (default hingga tim terbentuk)
| Aktivitas | Responsible | Accountable | Consulted | Informed |
|---|---|---|---|---|
| Keputusan produk & scope | Agung | Agung | — | (log) |
| Approval gerbang G0–G7 | Pemilik thread | Agung | — | (log) |
| Approval proposal REA | Thread 07 | Agung | Thread 01/03 bila relevan | (log) |
| Penanganan insiden Sev-1/Sev-2 | Agung | Agung | — | (postmortem) |
| Rilis produksi (GO/NO-GO) | Thread 08 | Agung | — | (release notes) |
Bila tim terbentuk, ganti default ini dengan RACI bernama; perubahan dicatat di decision log.

### Reviewer untuk proyek solo
Tidak ada reviewer kedua bukan berarti tanpa review. Setiap deliverable melewati **self-review checklist**: Definition of Done terpenuhi; bukti dilampirkan; perubahan dicatat di changelog; tidak ada secret/kredensial dalam artefak. **Review eksternal wajib** (oleh orang kompeten di luar penulis) untuk: perubahan autentikasi/otorisasi/sandbox; interpretasi lisensi atau hukum yang berdampak distribusi; perubahan yang menaikkan kewenangan agen atau akses data; dan risk acceptance atas temuan security critical/high.

- **Ritme:** checkpoint singkat tiap thread selesai satu deliverable; review antar-thread sebelum tiap gerbang; Thread 00 diperbarui setiap ada keputusan, perubahan scope, atau risiko baru — bukan hanya di akhir proyek.

## Kepatuhan privasi
Bila IDNBot menyimpan data pengguna (termasuk memori percakapan), patuhi UU Perlindungan Data Pribadi (UU PDP) Indonesia: persetujuan, hak akses/hapus, retensi minimal, dan keamanan data. Thread 03 memasukkan ini ke threat model; Thread 08 menguji alur export/delete. Catatan UU PDP adalah checklist kepatuhan yang perlu ditinjau sesuai konteks pemrosesan; dokumen ini bukan pernyataan bahwa sistem otomatis telah patuh hukum.

## Status proyek (23 November 2026)
- Framework v19.0; produk di **G7 persiapan (release candidate v0.1-rc1)** — gate review G6 PASS WITH CONDITIONS (23 Nov 2026); penilaian kesiapan G7 23 Nov 2026 menyatakan **G7 BELUM DAPAT LULUS** (`gate-reviews/G7-2026-11-23.md`) — deployment nyata + periode observasi belum terjadi. **COND-G3-001 DITUTUP 23 Nov 2026 19:47 WIB** (push + Actions hijau). Dua kondisi terbuka: COND-G5-001 (verifikasi live WhatsApp), COND-G6-001 (keputusan retensi final + API key Vikey) — keduanya tenggat 30 Nov 2026.
- Thread 01 (riset + audit): SELESAI — laporan, matriks, evaluasi model/provider, peta gap, source registry (200 sumber), rencana baseline di `research-thread01/`; koreksi v7 atas laporan dicatat di Thread 01 (K-01–K-05). Baseline lanjutan terukur 23 Nov 2026: Go 1.27.4 (HTTP 8 ms / 5,7 MB; SQLite 82 ms/1000 baris) dan Referensi D 0.4.2 (gateway 4,2 dtk / 159–172 MB).
- Discovery Q1–Q8: SEMUA TERJAWAB — Q1–Q5 answered, Q6 provisional (D-014, Rp100.000/bln hybrid), Q7–Q8 answered (dikonfirmasi pemilik 23 Nov 2026).
- PRD v0.1 DISETUJUI pemilik 23 Nov 2026 (baseline G1); ADR-001–ADR-006 selesai; ADR-001 dikunci (D-013 Berlaku). Deliverable G2 (C4, 6 sequence, ERD 16 entitas, 24 endpoint + 10 event, threat model, permission matrix, traceability) disetujui pemilik 23 Nov 2026.
- Repo IDNBot: `~/workspace/idnbot/` (git, main, commit `77605ea`, 53 berkas) — release candidate + persiapan G7: agent loop, TEE, provider Vikey/direct/Ollama/mock, tools + policy, scheduler + laporan, dashboard P0 + autentikasi Bearer, memori + FTS5, kanal WhatsApp, handler async, audit trail, ekspor, backup/restore, benchmark injeksi + memori, artefak deployment VPS, metrik Prometheus nyata + alert plafon 80%, model Ollama tier 0 dapat diatur (`IDNBOT_OLLAMA_MODEL`), rate limit API (DEF-004 ditutup), izin berkas sesi WhatsApp 0600 (DEF-006 ditutup), biner strip 19,5 MB (DEF-007 membaik), dua target biaya O-04 (plafon kompleks Rp1.500) + approval budget:continue, retensi final (COND-G6-001a ditutup), benchmark throughput SQLite (O-08 sebagian); skema SQLite v3; 12 paket test lulus; smoke test end-to-end + auth + backup/restore + rollback + rate limit live + E2E O-04 lulus. **Panggilan provider live pertama berhasil** 23 Nov 2026 (Ollama qwen3:1.7b, Rp0; latensi 37–73 dtk di VM, kualitas 1,7B terbatas — DEF-008). Repo GitHub `github.com/agungmyid-git/idnbot` (privat) TERISI: 6 snapshot (terakhir `79b0853`, 53 berkas, dasar lokal `77605ea`) + workflow CI commit `f3db0b1`; run CI #1 HIJAU (run dari push ke-2 s.d. ke-6 belum diverifikasi — butuh browser; katalog MCP GitHub tidak punya tool workflow-runs). Aturan: `ci.yml` selalu dikecualikan dari snapshot (App tanpa izin workflows); Muse push tiap tonggak (keputusan pemilik 23 Nov 2026).
- Platform: VPSHosting.id VPS Pro (D-011); R-11 TERTUTUP. Lisensi/distribusi: OPEN SOURCE, lisensi permissive (D-015; pilihan MIT vs Apache-2.0 ditunda ke rilis publik; repo PRIVAT selama pengembangan). Jadwal target per gerbang: BELUM DITETAPKAN.
- Langkah berikutnya: (1) pemilik memberi API key Vikey bila siap (O-04 DITUTUP — opsi A Rp1.500; retensi DITUTUP 24 Nov 2026); (2) pemilik memesan VPS Pro → Muse deploy + pairing WhatsApp + mulai periode observasi; (3) gate review G7 final setelah ≥7 hari observasi di VPS (paling cepat awal Des 2026). Baseline tier berbayar menunggu API key. Peta jalan v0.2 harness (draf) + desain M1 siap ditinjau setelah v0.1 lulus G7; spike sqlite-vec M1 sudah terbukti.

## Roadmap eksekusi G0→G1 (SELESAI, 23 Nov 2026 — keduanya PASS penuh)
1. ~~Jawab discovery Q1–Q8~~ — semua terjawab; Q5 terjawab (D-011); Q6 diputuskan (D-014); Q1–Q4, Q7–Q8 dikonfirmasi pemilik 23 Nov 2026 (COND-001 ditutup).
2. ~~Thread 01 riset + audit~~ — SELESAI 22 Nov 2026 (200 sumber; koreksi K-01–K-05). Baseline footprint Go + Referensi D terukur 23 Nov 2026; kualitas tier murah + biaya per task masih terbuka.
3. ~~Putuskan lisensi/distribusi dan isi anggaran~~ — anggaran terisi (D-014); lisensi diputuskan open source (D-015, COND-003 ditutup).
4. ~~Susun PRD, requirement register, dan scope v0.1~~ — PRD v0.1 disetujui pemilik (COND-002 ditutup).
5. ~~Gate review G0, lalu G1~~ — keduanya PASS WITH CONDITIONS, 23 Nov 2026; keempat kondisi ditutup 07.34 WIB — kini PASS penuh.

## Roadmap eksekusi G1→G2 (SELESAI, 23 Nov 2026 — G2 PASS penuh)
1. ~~Susun deliverable G2~~ — 7 berkas di `g2/` (C4, 6 sequence, ERD 16 entitas, 24 endpoint + 10 event, threat model, permission matrix, traceability).
2. ~~Tinjau formal ADR-001–ADR-006 di G2; matriks permission final disetujui di G2~~ — ADR diterima; matriks permission disetujui (D-G2-04).
3. Baseline lanjutan: kualitas tier murah + biaya per task pada task suite (menunggu API key); pengukuran di VPS target setelah order (EX-010) — masih terbuka, dibawa ke G3.
4. ~~Gate review G2~~ — PASS penuh, 23 Nov 2026; D-G2-01–05 Berlaku.

## Roadmap eksekusi G2→G3 (SELESAI, 23 Nov 2026 — G3 PASS WITH CONDITIONS)
1. ~~Siapkan repository + toolchain Go terkunci + CI hijau~~ — repo lokal `~/workspace/idnbot/` (git, 17 berkas, commit `012ffff`); Go 1.27.4 + toolchain dipin; workflow CI ditulis dan langkah-langkahnya diverifikasi lokal. Actions hijau di GitHub menjadi COND-G3-001.
2. ~~Mock provider + contract tests awal~~ — MockProvider tier 0 + test (gateway, api, store, config) lulus.
3. ~~Developer guide + quick start teruji~~ — `docs/DEVELOPER.md` + README; smoke test lulus (healthz, chat, metrics; RSS ~12 MB; startup <1 dtk).
4. ~~Gate review G3~~ — PASS WITH CONDITIONS, 23 Nov 2026; COND-G3-001 OPEN (tenggat 30 Nov 2026).

## Roadmap eksekusi G3→G4 (SELESAI, 23 Nov 2026 — G4 PASS penuh)
1. ~~Agent loop + state task kanonis~~ — 8 state, klasifikasi tier, tool call, approval + resume, cancel.
2. ~~Token Efficiency Engine + routing 5 tier~~ — heuristik v1 + budget bulanan/per-task; routing tier di gateway.
3. ~~Provider nyata: Vikey PAYG + direct + Ollama lokal~~ — klien terimplementasi + teruji via httptest; verifikasi live menunggu API key.
4. ~~Tool registry + executor + scheduler~~ — allowlist, idempotency, timeout, batas output; cron 5 kolom + task run.
5. ~~Gate review G4~~ — PASS penuh, 23 Nov 2026; tanpa kondisi baru.

## Roadmap eksekusi G4→G5 (SELESAI, 23 Nov 2026 — G5 PASS WITH CONDITIONS)
1. ~~Dashboard P0 (overview, chat, status task, biaya, antrean approval, pengaturan)~~ — satu halaman HTML+JS terekam di atas API Core.
2. ~~Kanal WhatsApp polling-first (D-G2-02) + pelaporan tugas terjadwal~~ — adaptor whatsmeow + router + allowlist; verifikasi live menjadi COND-G5-001.
3. ~~Memori persisten + retrieval (FTS5; FR-012/013)~~ — CRUD + perintah "ingat:" + konteks di loop.
4. ~~Handler async (chat + decide-approval) + riwayat percakapan penuh di Resume~~ — 202 + polling; konteks tersimpan di task.
5. ~~Gate review G5~~ — PASS WITH CONDITIONS, 23 Nov 2026; satu kondisi COND-G5-001.

## Roadmap eksekusi G5→G6 (SELESAI, 23 Nov 2026 — G6 PASS WITH CONDITIONS)
1. ~~Validasi Thread 08: benchmark injeksi (FR-022), benchmark memori (FR-013, butuh API key), uji instalasi non-teknis (FR-021)~~ — injeksi 3/3 lulus; memori 8/10 retrieval (mock); instalasi bersih 6,8 detik; penguji non-teknis + pengukuran 30/7 hari diteruskan ke G7.
2. ~~Deployment VPS (VPSHosting.id VPS Pro): systemd unit, backup SQLite, TLS/reverse proxy, autentikasi dashboard~~ — artefak selesai + terverifikasi; deployment nyata menunggu pemesanan VPS.
3. ~~Penutupan COND-G3-001 (push GitHub + Actions hijau) dan COND-G5-001 (verifikasi live WhatsApp)~~ — belum tertutup (menunggu keputusan + aksi pemilik); repo sudah siap push.
4. ~~Keputusan kebijakan retensi final (tenggat terlewat dari "sebelum G4")~~ — usulan siap di `release/RETENTION-PROPOSAL.md`; keputusan menjadi COND-G6-001.
5. ~~Gate review G6~~ — PASS WITH CONDITIONS, 23 Nov 2026; satu kondisi COND-G6-001.

## Roadmap eksekusi G6→G7 (PERSIAPAN SELESAI, 23 Nov 2026 — G7 BELUM LULUS)
1. ~~Persiapan G7: metrik Prometheus nyata + alert plafon 80% + uji rollback + draf release notes + checklist UAT~~ — selesai 23 Nov 2026 (commit `7f8dbfc`); 12 paket test lulus.
2. ~~Panggilan provider live pertama (gratis)~~ — Ollama qwen3:1.7b, 2 panggilan berhasil, Rp0; baseline di `research-thread01/notes/baseline-ollama-live-2026-11-23.md`; DEF-003 tertutup sebagian; DEF-008 baru.
3. ~~Keputusan repo PRIVAT~~ — diputuskan pemilik 23 Nov 2026; lisensi ditunda ke rilis publik.
4. ~~Penilaian kesiapan G7~~ — `gate-reviews/G7-2026-11-23.md`: G7 BELUM DAPAT LULUS (7 blocker tercatat).
5. ~~Push ke GitHub + Actions hijau (COND-G3-001)~~ — DITUTUP 23 Nov 2026 19:47 WIB: snapshot `e51824f` + workflow `f3db0b1` + run CI #1 HIJAU (2 mnt 3 dtk). Catatan: `gate-reviews/COND-G3-001-CLOSURE-2026-11-23.md`.
6. Pesan VPS Pro + deployment nyata (ikuti `docs/DEPLOYMENT.md`) — BELUM.
7. Pairing WhatsApp live + uji kirim/terima (menutup COND-G5-001) — BELUM.
8. Keputusan retensi final + API key Vikey + baseline live tier berbayar (menutup COND-G6-001) — BELUM.
9. Periode observasi awal: pengukuran laporan 30 hari (FR-015), uji jaringan 7 hari (FR-023), uji instalasi non-teknis (FR-021) — BELUM DIMULAI.
10. Gate review G7 final — setelah ≥7 hari observasi di VPS; artefak: deployment guide + monitoring aktif + backup/restore & rollback teruji + release notes.

## Glosarium
- **REA** — Research, Evaluation & Adaptation: siklus riset berkelanjutan untuk menemukan, menilai, dan mengadopsi kapabilitas baru secara terkendali.
- **Token Efficiency Engine (TEE)** — subsistem routing model, budgeting konteks/token, caching, dan akuntansi biaya per task.
- **Gerbang (G0–G7)** — titik keputusan proyek; lulus hanya dengan artefak bukti yang diverifikasi.
- **Handover** — dokumen serah-terima saat thread dilanjutkan di percakapan/sesi lain.
- **Sandbox** — lingkungan eksekusi terisolasi untuk kode, tool, dan eksperimen.
- **MoSCoW/RICE** — metode prioritisasi requirement (Must/Should/Could/Won't; Reach-Impact-Confidence-Effort).
- **ADR** — Architecture Decision Record: catatan keputusan arsitektur beserta konteks dan konsekuensi.
- **Quality guardrail** — ambang kualitas minimum; bila optimasi menurunkannya, optimasi dibatalkan atau dieskalasi.
- **Trust boundary** — batas antara zona kepercayaan berbeda (mis. Core vs provider eksternal); semua yang melintasinya divalidasi.
- **Hard gate** — syarat yang tidak dapat dikompensasi skor lain; gagal di sini berarti ditolak (berlaku untuk keamanan, privasi, lisensi, provenance di REA).
- **Change request** — permohonan perubahan tercatat untuk scope, target, interface, lisensi, atau otonomi.
- **Traceability** — kemampuan menelusuri requirement hingga desain, kode, test, bukti, dan status rilis.
- **Canary** — rollout bertahap ke sebagian kecil pengguna/sistem untuk observasi sebelum peluncuran penuh.
- **RPO / RTO** — Recovery Point Objective (maksimum kehilangan data yang dapat diterima) / Recovery Time Objective (target waktu pemulihan).
- **Evidence bundle** — paket bukti rilis (manifest, checksum, laporan test/keamanan, approval, log deployment, instruksi rollback).
- **Smoke test** — uji awal skala kecil untuk mendeteksi masalah besar; bukan bukti statistik.
- **Reviewer** — pihak yang memeriksa deliverable terhadap Definition of Done; pada proyek solo dapat berupa self-review checklist, kecuali untuk hal yang wajib review eksternal (lihat atas).
- **PASS WITH CONDITIONS** — status gerbang lulus bersyarat; setiap kondisi wajib memiliki pemilik, tenggat, dan bukti penutupan, dicatat di register kondisi gerbang.
- **Supported / best effort** — platform `supported` diuji eksplisit dan didukung penuh; platform `best effort` boleh jalan tetapi tidak diuji dan tidak dijamin (Thread 04).
- **Idempotency key** — kunci unik per aksi yang memastikan eksekusi ganda (mis. retry atau approval ganda) tidak menghasilkan efek samping ganda.
- **Atomic budget reservation** — pemeriksaan dan pencadangan budget dalam satu operasi atomik agar task paralel tidak melewati limit secara bersamaan.
- **Benchmark contamination** — kebocoran data benchmark ke data latih/evaluasi sehingga skor tidak lagi mengukur kemampuan sebenarnya; dikendalikan lewat provenance dan pengulangan pengujian (Thread 07).

## Format handover
Setiap handover antar-percakapan/sesi memakai format ini (ringkasan: `TEMPLATES.md` (T10)):
1. **Konteks:** thread, gerbang saat ini, ringkasan 3–5 kalimat.
2. **Keputusan yang sudah dibuat:** ID decision log + ringkasan.
3. **Pekerjaan selesai + bukti:** deliverable dan lokasi artefaknya.
4. **Pekerjaan berjalan:** status terakhir dan langkah berikutnya yang konkret.
5. **Risiko/asumsi terbuka:** ID risk register + asumsi yang belum terverifikasi.
6. **File terkait:** daftar path file yang relevan.

## Kebijakan pemeliharaan framework
- **Penomoran versi:** `vX.Y`. Mayor (X) naik saat restrukturisasi/konsolidasi atau perubahan aturan tata kelola; minor (Y) naik saat penambahan klarifikasi tanpa restrukturisasi.
- **Aturan konsolidasi:** setiap versi baru mengintegrasikan perubahan ke batang tubuh dokumen. Dilarang menambah seksi lampiran "Penyempurnaan vX" berlapis; satu dokumen, satu batang tubuh.
- **Changelog:** setiap versi framework wajib memiliki berkas changelog bernomor versi yang mencatat dasar, perubahan per thread, konflik yang diselesaikan, dan isu yang masih terbuka.
- **Audit konsistensi:** setiap versi baru memeriksa referensi silang antar-thread, konsistensi angka, dan duplikasi aturan. Hasil audit dicatat di changelog — temuan konkret dengan bukti, bukan klaim validasi tanpa isi.
- **Header versi:** baris versi di tiap dokumen menggambarkan perubahan versi itu sendiri, bukan mengulang uraian versi sebelumnya. Riwayat perubahan tinggal di changelog, bukan di header.
- **Penanda versi pada heading:** jangan membubuhkan nomor versi pada judul seksi (mis. "(v5)"); versi dokumen cukup di baris header dan changelog.
- **Penamaan berkas:** thread (`00`–`08`) dan `TEMPLATES.md` adalah berkas evergreen — namanya tetap, versinya di baris header. Indeks, changelog, dan checklist adalah snapshot berversi (`README-INDEX-vX.md`, `CHANGELOG-vX.md`, `IMPLEMENTATION-CHECKLIST-vX.md`); snapshot lama disimpan sebagai arsip dalam paket. `SHA256SUMS.txt` dibuat ulang tiap versi dan mencakup semua berkas paket kecuali dirinya sendiri.
- **Otoritas:** kebijakan ini tunduk pada urutan otoritas di atas; mengubah kebijakan ini sendiri memerlukan keputusan di decision log.

## Kriteria selesai
Thread ini aktif sepanjang proyek. Setiap gerbang hanya dilewati setelah keluaran thread terkait diverifikasi dan keputusan penting tercatat.
