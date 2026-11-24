# Review Framework IDNBot — oleh Muse
Tanggal review: 22 November 2026, 22.46 WIB
Sumber: `IDNBot_Framework_Complete_Threads_00-08.zip` (9 berkas Markdown, total ±18,7 KB, dibuat 22 Nov 2026 15.44 WIB)

## Ringkasan isi

Sembilan dokumen ini adalah **kerangka tata kelola dan spesifikasi kerja** (mandat per thread), bukan kode dan bukan produk jadi. Proyeknya: **IDNBot (My Independent Bot)** — asisten/agen AI mandiri yang ultralight, supersmart, effortless, provider-agnostic, aman, dan berevolusi secara terkendali.

| Thread | Fokus | Status isi |
|---|---|---|
| 00 | Project Control Center — visi, roadmap, gerbang G0–G7, decision log, risk register | Mandat lengkap; log & register masih kosong |
| 01 | Research & Technical Audit — audit Referensi A, Referensi B, Referensi E, Referensi C, Referensi D; evaluasi model/provider; REA | Rencana riset; belum ada hasil riset |
| 02 | Product Requirements & Strategy — persona, PRD, MoSCoW/RICE, metrik | Kerangka PRD; belum ada isi PRD |
| 03 | System Architecture & Security — komponen, threat model, otonomi bertingkat | Daftar komponen; belum ada keputusan stack |
| 04 | Dev Environment & Foundation — repo, toolchain, CI, DX | Standar fondasi; belum ada repo |
| 05 | Core Development — runtime, model gateway, tools, memory, scheduler, Token Efficiency Engine | Tahapan A–F; belum ada kode |
| 06 | Dashboard & UX — layar P0/P1/P2, approval flow | Prioritas layar; belum ada desain |
| 07 | Intelligence & Evolution Engine — orkestrasi, REA lifecycle, skill learning, larangan self-modification | Siklus evolution; belum ada pipeline |
| 08 | Testing, Deployment & Release — test strategy, benchmark protocol, release gates, runbook | Strategi; belum ada test/deploy |

**Posisi proyek saat ini: G0 (discovery).** Semua gerbang G1–G7 masih di depan; belum ada satu pun keputusan tercatat di decision log.

## Yang sudah kuat

- **Disiplin gerbang dan bukti.** "Jangan menyatakan selesai hanya karena diskusi berhenti" dan pelabelan klaim (terverifikasi/parsial/tidak tersedia/belum terverifikasi) adalah fondasi yang bagus.
- **Otonomi bertingkat yang eksplisit.** Risiko rendah otomatis, menengah dibatasi/log, tinggi wajib approval; larangan self-rewrite produksi tanpa review/test/approval/versioning/rollback.
- **Token Efficiency Engine wajib sejak v0.1**, lengkap dengan quality guardrail dan eskalasi — bukan sekadar optimasi biaya buta.
- **REA lifecycle lengkap** (Observe → Discover → Triage → Benchmark → Experiment → Review → Approve → Deploy → Monitor → Rollback) dengan provenance dan lisensi.
- **Keamanan dipikirkan sejak awal** (Thread 03 sebelum Thread 05), bukan ditempel belakangan.

## Celah dan temuan audit

### 1. Tidak ada target angka (kritis)
"Ultralight / supersmart / effortless" belum didefinisikan secara terukur di mana pun. Thread 02 sendiri mengakui target angka "harus berbasis baseline atau ditandai sementara" — tapi tidak ada satu pun angka sementara. Tanpa ini, gerbang G4–G6 tidak bisa dinilai lulus/gagal.
*Usulan:* tetapkan angka sementara v0.1, mis. RAM idle ≤ 256 MB, startup ≤ 3 detik, latensi p95 chat ≤ 5 detik, biaya ≤ Rp500 per task berhasil, setup ≤ 15 menit — lalu validasi lewat baseline Thread 01.

### 2. Belum ada keputusan stack
Bahasa, runtime, database, queue, observability — semuanya masih "untuk dievaluasi". Ini wajar di G0, tapi berarti Thread 03–05 belum bisa dieksekusi sampai Thread 01 selesai dan decision log terisi.

### 3. Persona dan use case kosong
Thread 02 meminta persona dan jobs-to-be-done, tapi belum ada isinya. Pertanyaan paling menentukan: **IDNBot untuk siapa?** Pemakaian pribadi Agung saja, atau produk untuk publik? Jawabannya mengubah model auth, multi-tenancy, distribusi, dan dukungan.
*Catatan konteks:* pengguna membangun Portal Keluarga Cemari di [tautan dihapus] dan menulis seri blog tentang Referensi B — keduanya masuk daftar audit Thread 01, jadi risetnya punya relevansi pribadi.

### 4. Tumpang tindih kepemilikan
- Token Efficiency Engine ada di Thread 05 (wajib v0.1) dan Thread 07 (penyempurnaan) — batas kepemilikannya perlu dinyatakan eksplisit.
- REA muncul di Thread 01, 02, 05, 07, 08 — perlu satu pemilik tunggal (sebaiknya 07) dan thread lain cukup merujuk.
- UI proposal REA ada di Thread 06 P2, sementara pipeline REA di Thread 07 — dependensinya perlu dicatat.

### 5. Decision log dan risk register masih template kosong
Risiko yang disebut di Thread 00 (biaya model, vendor lock-in, kebocoran data, prompt injection, tool misuse, perubahan otonom, resource exhaustion, kehilangan data, kompleksitas) belum diberi probabilitas, dampak, mitigasi, dan pemilik.

### 6. Tidak ada definisi bukti per gerbang
Siapa yang memverifikasi gerbang, dan artefak apa yang membuktikan lulus G1–G7, belum didefinisikan. Tanpa ini, gerbang mudah dilewati secara informal.

### 7. Topik yang belum tercakup
- **Lisensi dan model distribusi:** open source / tertutup / freemium? (Mempengaruhi audit lisensi di Thread 01.)
- **Kepatuhan privasi:** UU PDP Indonesia bila menyimpan data pengguna.
- **Bahasa pertama:** UI dan dokumentasi Bahasa Indonesia atau Inggris? (Pengguna berkomunikasi dalam Bahasa Indonesia.)
- **Anggaran dan jadwal proyek:** tidak ada batas biaya pengembangan dan tidak ada tanggal target per gerbang.
- **Pemilik dan ritme kerja:** siapa mengerjakan apa (solo/tim?), dan seberapa sering review antar-thread dilakukan.
- **Teknologi sandbox spesifik** untuk eksekusi tool/kode (disebut sebagai mitigasi, belum dipilih).

### 8. Hal kecil
- Thread 04 menyebut mock provider; Thread 05 juga — konsisten, bagus, tapi perlu satu sumber kebenaran untuk kontrak mock-nya.
- Tidak ada glosarium (istilah REA, DLMM-style, Token Efficiency Engine didefinisikan tersebar).
- Tidak ada format handover antar-percakapan yang konkret meski Thread 00 mewajibkannya.

## Rencana penyempurnaan yang diusulkan (v2 framework)

1. **Tambahkan angka sementara** ke Thread 02 (target v0.1) dengan label "sementara, validasi di Thread 01".
2. **Isi decision log awal** (template + 3–5 keputusan pertama yang sudah implisit, mis. "Token Efficiency Engine wajib v0.1").
3. **Isi risk register awal** dari 9 risiko Thread 00 dengan probabilitas/dampak/mitigasi awal.
4. **Tambahkan gate evidence checklist** per gerbang G0–G7 di Thread 00 (artefak + verifikator).
5. **Tetapkan pemilik tunggal** untuk REA (07) dan Token Efficiency Engine (05 membangun, 07 menyempurnakan).
6. **Tambahkan bagian baru di Thread 00:** lisensi/distribusi, anggaran & jadwal target, pemilik, ritme review, glosarium.
7. **Tambahkan pertanyaan discovery** yang harus dijawab pengguna sebelum PRD (persona, pemakaian pribadi vs publik, bahasa UI).

## Langkah berikutnya yang mungkin

- **A. Sempurnakan framework (v2):** terapkan 7 perbaikan di atas ke sembilan dokumen, hasilkan ZIP v2.
- **B. Jalankan Thread 01:** riset dan audit nyata (Referensi A, Referensi B, Referensi E, Referensi C, Referensi D; perbandingan model/provider) dengan sumber primer dan label verifikasi.
- **C. Susun PRD (Thread 02):** butuh jawaban discovery dari pengguna dulu (persona, use case prioritas, pribadi vs publik).
- **D. Scaffold repo (Thread 04):** melompati gerbang — sebaiknya setelah 01–03; tidak disarankan sekarang.
