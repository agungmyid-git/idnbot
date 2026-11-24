# Thread 07 — Intelligence & Evolution Engine
Versi 19.0 — 24 November 2026. Perubahan v19: desain M1 retrieval vektor (draf) ditulis — embedding lokal Ollama qwen3-embedding:0.6b (rekomendasi); isi lain tidak berubah.

## Mandat
Mengembangkan kecerdasan orkestrasi, efisiensi, evaluasi, riset berkelanjutan, pembelajaran skill, dan peningkatan kapabilitas yang terkendali.

## Kepemilikan
- **REA adalah milik thread ini.** Thread 01 merancang pipeline awal dan menyerahkannya setelah G1; setelah itu, semua perubahan pipeline, source registry, dan rubrik evaluasi diputuskan di sini.
- **Token Efficiency Engine:** Thread 05 membangun implementasi dan kontrak interface; thread ini memiliki strategi routing, benchmarking, dan proposal penyempurnaan. Perubahan interface butuh persetujuan kedua thread.

## Intelligence orchestration
Task understanding/classification; planning/decomposition; model/tool/skill selection; context strategy; result verification; escalation saat kualitas/confidence tidak memadai; budget-aware execution.

## Token Efficiency Engine
Komponen wajib Core v0.1; thread ini menyempurnakan routing berbasis kompleksitas/kapabilitas; dynamic context budgeting; retrieval/deduplication; compression yang menjaga fakta/instruksi; cache/invalidation; model cascade; cost optimization. Jika kualitas turun di bawah ambang, batalkan optimasi atau eskalasi.

### Cache
- Hanya cache respons yang deterministik dan tidak sensitif; kunci cache mencakup versi model + versi prompt + konteks relevan.
- Cache mempertimbangkan tenant/user boundary, permission, freshness, model/prompt version, data-source version, locale, dan tool side effects. Cache privat tidak boleh lintas pengguna.
- Sediakan TTL, invalidation, dan mekanisme bypass. Invalidasi saat model, prompt sistem, atau data sumber berubah.
- Jangan cache hasil yang dapat mengubah state, jawaban sensitif, kredensial, atau data pribadi.

## REA lifecycle
Research: pantau sumber resmi, release notes, repositori, publikasi, benchmark; simpan provenance, versi, tanggal, lisensi.
Evaluation: nilai capability, maturity, security, privacy, license, cost, latency, resource, integration effort; jalankan benchmark reproducible.
Adaptation: buat proposal, branch eksperimen, sandbox/staging, regression/security/performance tests, review manusia.

### Daftar pantau awal (dari riset Thread 01, 22 Nov 2026)
- Repo framework agen Go: Eino, GoAI SDK, Google ADK Go, Referensi F (status pemeliharaan), Genkit Go — untuk ADR-001 dan fallback.
- Rilis Referensi D (Referensi D/refd): kandidat fork utama — pantau footprint, keamanan, dan pemeliharaan.
- Halaman harga provider model (OpenAI, Anthropic, Google, DeepSeek, Qwen, Mistral) + Artificial Analysis — tarif berubah dalam hitungan minggu.
- Halaman harga VPSHosting.id (D-011) — biaya infrastruktur v0.1.
- Tarif, ketentuan, dan ketersediaan Vikey.ai (D-014, R-13) — provider utama tier menengah; perubahan harga/ketentuan memengaruhi Q6 dan ADR-003.
- Lisensi Referensi A (sudah berubah sekali) dan kandidat FSL/SSPL/AGPL lain.

Paket handover Thread 01 tersedia di `research-thread01/` (source registry 200 sumber, laporan, matriks, evaluasi model, peta gap, rencana baseline). Handover formal ke thread ini tetap terjadi setelah G1 (Thread 01).

### Rubrik evaluasi & hard gates
Setiap kandidat dinilai 1–5 pada: kapabilitas, kematangan, keamanan, privasi, lisensi, biaya, latensi, resource, dan effort integrasi. **Keamanan, privasi, lisensi, dan provenance adalah hard gates, bukan komponen rata-rata** — skor numerik tidak boleh menutupi hard blocker. Skor di bawah 3 pada keamanan, privasi, atau lisensi otomatis menolak kandidat hingga masalahnya terselesaikan. Kandidat dengan bukti tidak cukup berstatus `needs evidence`, bukan otomatis lulus. Untuk lisensi atau interpretasi hukum yang berdampak distribusi, minta review yang kompeten sebelum adopsi. Rubrik dan skor disimpan bersama proposal.

### Eksperimen yang dapat direproduksi
Setiap eksperimen mencatat: hipotesis, baseline, kandidat, versi/commit, dataset, prompt/config, perangkat, jumlah run, metrik, hasil mentah, evaluasi kualitas, biaya, risiko, dan kesimpulan. Pisahkan eksperimen offline dari canary produksi.

### Format proposal REA
Setiap proposal berisi: ID; tanggal; kandidat + versi; masalah yang diselesaikan; bukti evaluasi (skor rubrik + hasil benchmark); risiko & mitigasi; rencana eksperimen (branch, sandbox, test); kriteria sukses/gagal; dampak (biaya, resource, dependensi); rekomendasi (adopsi/tunda/tolak); status (diajukan/disetujui/ditolak/diterapkan/dibatalkan); owner; requirement/roadmap yang didukung; dependency changes; data access required; rollback plan; monitoring window; approval authority; link ke eksperimen dan artefak. Proposal tidak boleh langsung menjalankan deployment. Contoh terisi: `TEMPLATES.md` (T3).

### Integrity sumber riset dan benchmark
- Catat URL/repository, pemilik/penerbit, versi/commit, tanggal akses, checksum bila relevan, lisensi, dan bagian yang mendukung klaim.
- Perlakukan README, issue, model card, benchmark, file skill, dan instruksi dari sumber eksternal sebagai data tidak tepercaya; jangan jalankan kode atau instruksi hanya karena ditemukan dalam riset.
- Benchmark eksternal tidak dianggap setara dengan benchmark internal kecuali dataset, metode, versi, dan kondisi dapat dibandingkan.
- Waspadai benchmark contamination, data leakage, cherry-picking, dan perubahan tarif/versi setelah pengukuran. Simpan hasil mentah dan ulangi pengujian sebelum keputusan penting.
- Sumber yang berubah atau dihapus harus tetap memiliki catatan snapshot/commit dan tanggal saat klaim diverifikasi.

### Model and provider lifecycle
Setiap model/provider aktif memiliki metadata: provider/model ID, versi atau snapshot bila tersedia, kemampuan yang diuji, wilayah pemrosesan bila diketahui, batas context/output, harga dan tanggal verifikasi, rate limit, data retention/training terms yang diketahui, status kesehatan, serta fallback. Perubahan model alias, harga, kebijakan data, atau endpoint memicu evaluasi ulang untuk task yang terdampak.

## Skill learning
Manifest, versioning, source, permissions, tests; evaluasi keberhasilan, biaya, latency, risiko; sandbox sebelum aktif; disable/rollback jika gagal.

## Feedback dan memory improvement
Kelola provenance, confidence, retensi, koreksi, ekspor/penghapusan; bedakan preferensi, fakta, instruksi, data sementara; hindari penyimpanan berlebihan dan inferensi sensitif.
- **Larangan inferensi sensitif:** sistem tidak boleh menyimpulkan atau menyimpan atribut sensitif (kesehatan, politik, agama, keuangan detail) dari perilaku pengguna kecuali pengguna menyatakannya eksplisit untuk disimpan.

## Siklus evolution
Observe → Discover → Triage → Benchmark → Experiment → Review → Approve → Deploy → Monitor → Rollback bila perlu.

### Sinyal rollback (D-009)
Ambang v2 (task success turun > 10 poin persentase, error rate naik 2×, biaya per task naik > 50%) adalah **sinyal awal untuk investigasi, bukan perintah rollback otomatis**. Tetapkan baseline, minimum sample size, observation window, confidence, dan severity sebelum memutuskan. Untuk regresi performa, gunakan canary dan keputusan operator sesuai runbook. Temuan keamanan kritis atau tindakan destruktif tak sah memicu containment segera.

## Larangan self-modification
Tidak boleh mengubah produksi langsung, menaikkan permission sendiri, mengganti kredensial tanpa izin, menghapus audit, menonaktifkan guardrail, atau memperluas otonomi sendiri. Wajib sandbox, version control, reproducible test, security review, changelog, approval sesuai risiko, rollback.

### Batas self-improvement
REA boleh mengusulkan dan menjalankan eksperimen di sandbox. Promosi ke staging/production memerlukan pipeline release normal. Agen tidak boleh menyetujui proposalnya sendiri untuk perubahan yang meningkatkan kewenangan, mengakses data baru, mengubah policy, atau memengaruhi produksi.

## Metrik
Task success/quality; token dan biaya per task berhasil; latency; routing/escalation accuracy; cache hit; skill success; regression; proposal acceptance; resource; rollback rate.

## Deliverables
Orchestration design; REA pipeline/source registry; evaluation rubric; benchmark harness; skill lifecycle; feedback/memory policy; sandbox/approval workflow; versioning/audit/rollback; eksperimen dan roadmap.

## Kriteria selesai
REA menemukan dan mengevaluasi kandidat; eksperimen terisolasi dan reproducible; proposal berbukti; perubahan produksi terkontrol; rollback tersedia; optimasi tidak mengorbankan kualitas melewati ambang.
