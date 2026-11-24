# Thread 07 — Intelligence & Evolution Engine
Versi 2.0 — 22 November 2026. Perubahan v2: kepemilikan tunggal REA; format proposal REA; rubrik evaluasi; pemicu rollback; aturan cache/invalidation; serah terima dari Thread 01.

## Mandat
Mengembangkan kecerdasan orkestrasi, efisiensi, evaluasi, riset berkelanjutan, pembelajaran skill, dan peningkatan kapabilitas yang terkendali.

## Kepemilikan (v2)
- **REA adalah milik thread ini.** Thread 01 merancang pipeline awal dan menyerahkannya setelah G1; setelah itu, semua perubahan pipeline, source registry, dan rubrik evaluasi diputuskan di sini.
- **Token Efficiency Engine:** Thread 05 membangun implementasi dan kontrak interface; thread ini memiliki strategi routing, benchmarking, dan proposal penyempurnaan. Perubahan interface butuh persetujuan kedua thread.

## Intelligence orchestration
Task understanding/classification; planning/decomposition; model/tool/skill selection; context strategy; result verification; escalation saat kualitas/confidence tidak memadai; budget-aware execution.

## Token Efficiency Engine
Komponen wajib Core v0.1; thread ini menyempurnakan routing berbasis kompleksitas/kapabilitas; dynamic context budgeting; retrieval/deduplication; compression yang menjaga fakta/instruksi; cache/invalidation; model cascade; cost optimization. Jika kualitas turun di bawah ambang, batalkan optimasi atau eskalasi.
- **Cache (v2):** hanya cache respons yang deterministik dan tidak sensitif; kunci cache mencakup versi model + versi prompt + konteks relevan; invalidasi saat model, prompt sistem, atau data sumber berubah; tidak pernah cache kredensial, data pribadi, atau hasil tool yang efeknya tidak idempotent.

## REA lifecycle
Research: pantau sumber resmi, release notes, repositori, publikasi, benchmark; simpan provenance, versi, tanggal, lisensi.
Evaluation: nilai capability, maturity, security, privacy, license, cost, latency, resource, integration effort; jalankan benchmark reproducible.
Adaptation: buat proposal, branch eksperimen, sandbox/staging, regression/security/performance tests, review manusia.

### Rubrik evaluasi kandidat (v2)
Setiap kandidat dinilai 1–5 pada: kapabilitas, kematangan, keamanan, privasi, lisensi, biaya, latensi, resource, dan effort integrasi. Skor di bawah 3 pada keamanan, privasi, atau lisensi otomatis menolak kandidat hingga masalahnya terselesaikan. Rubrik dan skor disimpan bersama proposal.

### Format proposal REA (v2)
Setiap proposal berisi: ID; tanggal; kandidat + versi; masalah yang diselesaikan; bukti evaluasi (skor rubrik + hasil benchmark); risiko & mitigasi; rencana eksperimen (branch, sandbox, test); kriteria sukses/gagal; dampak (biaya, resource, dependensi); rekomendasi (adopsi/tunda/tolak); status (diajukan/disetujui/ditolak/diterapkan/dibatalkan).

## Skill learning
Manifest, versioning, source, permissions, tests; evaluasi keberhasilan, biaya, latency, risiko; sandbox sebelum aktif; disable/rollback jika gagal.

## Feedback dan memory improvement
Kelola provenance, confidence, retensi, koreksi, ekspor/penghapusan; bedakan preferensi, fakta, instruksi, data sementara; hindari penyimpanan berlebihan dan inferensi sensitif.
- **Larangan inferensi sensitif (v2):** sistem tidak boleh menyimpulkan atau menyimpan atribut sensitif (kesehatan, politik, agama, keuangan detail) dari perilaku pengguna kecuali pengguna menyatakannya eksplisit untuk disimpan.

## Siklus evolution
Observe → Discover → Triage → Benchmark → Experiment → Review → Approve → Deploy → Monitor → Rollback bila perlu.

### Pemicu rollback (v2)
Rollback otomatis dipertimbangkan bila setelah deploy: task success rate turun > 10 poin persentase, error rate naik 2×, biaya per task naik > 50%, atau ada temuan keamanan. Keputusan rollback dicatat dengan alasan dan bukti metrik.

## Larangan self-modification
Tidak boleh mengubah produksi langsung, menaikkan permission sendiri, mengganti kredensial tanpa izin, menghapus audit, menonaktifkan guardrail, atau memperluas otonomi sendiri. Wajib sandbox, version control, reproducible test, security review, changelog, approval sesuai risiko, rollback.

## Metrik
Task success/quality; token dan biaya per task berhasil; latency; routing/escalation accuracy; cache hit; skill success; regression; proposal acceptance; resource; rollback rate.

## Deliverables
Orchestration design; REA pipeline/source registry; evaluation rubric; benchmark harness; skill lifecycle; feedback/memory policy; sandbox/approval workflow; versioning/audit/rollback; eksperimen dan roadmap.

## Kriteria selesai
REA menemukan dan mengevaluasi kandidat; eksperimen terisolasi dan reproducible; proposal berbukti; perubahan produksi terkontrol; rollback tersedia; optimasi tidak mengorbankan kualitas melewati ambang.
