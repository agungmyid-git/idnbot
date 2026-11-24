# Thread 06 — Dashboard & User Experience
Versi 13.0 — 23 November 2026. Perubahan v13: dashboard P0 selesai (gate review G5) — satu halaman HTML+JS terekam (overview, chat, task, biaya, approval, memori, jadwal, WhatsApp/QR) di atas API Core; memori persisten + retrieval FTS5 selesai; kanal WhatsApp terimplementasi (verifikasi live menjadi COND-G5-001).

## Mandat
Menyediakan antarmuka sederhana untuk menjalankan tugas, mengelola agen, memantau biaya, dan mengendalikan otonomi.

## Prinsip UX
Minimal, intuitif, responsif, mobile-friendly; status transparan; stop/cancel tersedia bila didukung; approval jelas; error memberi langkah pemulihan. UI bukan satu-satunya lapisan keamanan.

## Bahasa UI
Bahasa utama UI mengikuti jawaban discovery Q3 (Thread 02). Sampai diputuskan, prototipe memakai Bahasa Indonesia sebagai default (bahasa kerja pemilik proyek), dengan struktur string yang memungkinkan penambahan bahasa kedua tanpa refactor besar (file string terpisah, bukan teks hardcode di komponen).

## Prioritas layar
P0: overview/health, chat/workspace, task/activity status, token/cost usage, approval queue, basic settings.
P1: agent/model/provider, tools/skills, scheduler, execution history/logs.
P2: memory/knowledge management, REA proposals, benchmark/analytics, advanced governance.

### Dependensi
- Layar **REA proposals (P2)** bergantung pada pipeline REA Thread 07; tidak dibangun sebelum kontrak proposal REA tersedia.
- Tampilan biaya/token bergantung pada telemetry Thread 05; format angka biaya mengikuti standar yang sama (mata uang, pembulatan) di UI dan API.

## User journeys
Memulai task; memantau progress; melihat tool/action; menghentikan task; menyetujui/menolak aksi; memeriksa biaya; mengelola agen/provider/job/permission.

## Transparansi task
Untuk setiap task tampilkan status, waktu mulai/berjalan, ringkasan langkah, tool yang digunakan (sesuai kebijakan), model/provider bila relevan, estimasi/biaya aktual, dan alasan bila menunggu approval atau gagal. Status task memakai himpunan state kanonis Thread 05 (`queued`, `running`, `waiting_approval`, `completed`, `failed`, `cancelled`, `expired`, `rejected`); UI tidak menciptakan status task sendiri. Jangan tampilkan chain-of-thought privat; tampilkan ringkasan aktivitas dan alasan tindakan yang aman.

## Approval UX
Dialog approval harus memuat aksi yang akan dilakukan, target/objek, dampak, data yang dikirim ke layanan eksternal bila ada, biaya bila ada, dan opsi approve/reject. Approval harus diverifikasi di backend; UI hanya mengirim keputusan, bukan menjadi enforcement.

## Pengaturan biaya
Tampilkan batas dan pemakaian dengan periode, mata uang, zona waktu, serta pembedaan estimasi dan biaya aktual. Sediakan peringatan budget dan status saat task dihentikan karena batas.

## Desain dan implementasi
Information architecture; user journey; wireframe/prototype; design tokens/components; API/state contract; implementasi P0; integrasi; P1/P2 sesuai prioritas; usability/accessibility/responsive tests.
- **Aksesibilitas:** target WCAG 2.1 AA untuk alur utama (lihat target angka Thread 02): navigasi keyboard, kontras memadai, label form, dan status yang terbaca screen reader. WCAG 2.1 AA adalah target desain yang perlu diuji, bukan klaim otomatis. Catat hasil audit keyboard, focus order, contrast, labels, screen reader, dan error identification.
- **Uji usability:** sebelum G5, minimal 3 sesi uji dengan pengguna yang belum pernah memakai IDNBot; skenario mencakup memulai task, menyetujui aksi, dan memeriksa biaya. Tiga sesi adalah **smoke test awal, bukan bukti statistik**; catat profil peserta secara non-identifying, task, completion, waktu, kesalahan, dan temuan di usability report beserta tindak lanjutnya.

### Privasi dan keamanan antarmuka
Jangan menampilkan secret, credential, prompt sistem privat, chain-of-thought, atau data personal yang tidak diperlukan. Log dan detail task harus memiliki redaction serta kontrol akses. Aksi destruktif/berdampak tinggi memakai konfirmasi yang menyebut target dan konsekuensi. Status approval harus jelas dan tidak boleh disamarkan sebagai sekadar notifikasi.

## State wajib
Loading, empty, success, error, offline, provider unavailable, task running/cancelled, approval pending, permission denied, budget exceeded, stale data.

## Deliverables
Sitemap/journey; prototype; design system; UI P0 terintegrasi; layar P1/P2 sesuai scope; responsive layout; approval flow; usage view; usability report; dokumentasi dan backlog.

## Kriteria selesai
Alur utama dapat digunakan tanpa bantuan teknis; status/biaya dipahami; approval tidak dapat dilewati melalui UI; error/offline tertangani; desktop dan mobile memenuhi acceptance criteria.
