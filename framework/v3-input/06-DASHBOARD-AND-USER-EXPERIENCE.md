# Thread 06 — Dashboard & User Experience
Versi 2.0 — 22 November 2026. Perubahan v2: dependensi UI REA ke Thread 07; bahasa UI menunggu discovery Q3; baseline aksesibilitas WCAG 2.1 AA; kriteria uji usability.

## Mandat
Menyediakan antarmuka sederhana untuk menjalankan tugas, mengelola agen, memantau biaya, dan mengendalikan otonomi.

## Prinsip UX
Minimal, intuitif, responsif, mobile-friendly; status transparan; stop/cancel tersedia bila didukung; approval jelas; error memberi langkah pemulihan. UI bukan satu-satunya lapisan keamanan.

## Bahasa UI (v2)
Bahasa utama UI mengikuti jawaban discovery Q3 (Thread 02). Sampai diputuskan, prototipe memakai Bahasa Indonesia sebagai default (bahasa kerja pemilik proyek), dengan struktur string yang memungkinkan penambahan bahasa kedua tanpa refactor besar (file string terpisah, bukan teks hardcode di komponen).

## Prioritas layar
P0: overview/health, chat/workspace, task/activity status, token/cost usage, approval queue, basic settings.
P1: agent/model/provider, tools/skills, scheduler, execution history/logs.
P2: memory/knowledge management, REA proposals, benchmark/analytics, advanced governance.

### Dependensi (v2)
- Layar **REA proposals (P2)** bergantung pada pipeline REA Thread 07; tidak dibangun sebelum kontrak proposal REA tersedia.
- Tampilan biaya/token bergantung pada telemetry Thread 05; format angka biaya mengikuti standar yang sama (mata uang, pembulatan) di UI dan API.

## User journeys
Memulai task; memantau progress; melihat tool/action; menghentikan task; menyetujui/menolak aksi; memeriksa biaya; mengelola agen/provider/job/permission.

## Desain dan implementasi
Information architecture; user journey; wireframe/prototype; design tokens/components; API/state contract; implementasi P0; integrasi; P1/P2 sesuai prioritas; usability/accessibility/responsive tests.
- **Aksesibilitas (v2):** target WCAG 2.1 AA untuk alur utama (lihat target angka Thread 02): navigasi keyboard, kontras memadai, label form, dan status yang terbaca screen reader.
- **Uji usability (v2):** sebelum G5, minimal 3 sesi uji dengan pengguna yang belum pernah memakai IDNBot; skenario mencakup memulai task, menyetujui aksi, dan memeriksa biaya. Temuan dicatat di usability report beserta tindak lanjutnya.

## State wajib
Loading, empty, success, error, offline, provider unavailable, task running/cancelled, approval pending, permission denied, budget exceeded, stale data.

## Deliverables
Sitemap/journey; prototype; design system; UI P0 terintegrasi; layar P1/P2 sesuai scope; responsive layout; approval flow; usage view; usability report; dokumentasi dan backlog.

## Kriteria selesai
Alur utama dapat digunakan tanpa bantuan teknis; status/biaya dipahami; approval tidak dapat dilewati melalui UI; error/offline tertangani; desktop dan mobile memenuhi acceptance criteria.

## Penyempurnaan v3 — UX operasional dan transparansi

### Transparansi task
Untuk setiap task tampilkan status, waktu mulai/berjalan, ringkasan langkah, tool yang digunakan (sesuai kebijakan), model/provider bila relevan, estimasi/biaya aktual, dan alasan bila menunggu approval atau gagal. Jangan tampilkan chain-of-thought privat; tampilkan ringkasan aktivitas dan alasan tindakan yang aman.

### Approval UX
Dialog approval harus memuat aksi yang akan dilakukan, target/objek, dampak, data yang dikirim ke layanan eksternal bila ada, biaya bila ada, dan opsi approve/reject. Approval harus diverifikasi di backend; UI hanya mengirim keputusan, bukan menjadi enforcement.

### Pengaturan biaya
Tampilkan batas dan pemakaian dengan periode, mata uang, zona waktu, serta pembedaan estimasi dan biaya aktual. Sediakan peringatan budget dan status saat task dihentikan karena batas.

### Accessibility dan usability
WCAG 2.1 AA adalah target desain yang perlu diuji, bukan klaim otomatis. Catat hasil audit keyboard, focus order, contrast, labels, screen reader, dan error identification. Sesi usability minimal tiga orang adalah smoke test awal, bukan bukti statistik; catat profil peserta secara non-identifying, task, completion, waktu, kesalahan, dan temuan.
