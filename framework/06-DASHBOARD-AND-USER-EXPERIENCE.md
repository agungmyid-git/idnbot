# Thread 06 — Dashboard & User Experience
## Mandat
Menyediakan antarmuka sederhana untuk menjalankan tugas, mengelola agen, memantau biaya, dan mengendalikan otonomi.
## Prinsip UX
Minimal, intuitif, responsif, mobile-friendly; status transparan; stop/cancel tersedia bila didukung; approval jelas; error memberi langkah pemulihan. UI bukan satu-satunya lapisan keamanan.
## Prioritas layar
P0: overview/health, chat/workspace, task/activity status, token/cost usage, approval queue, basic settings.
P1: agent/model/provider, tools/skills, scheduler, execution history/logs.
P2: memory/knowledge management, REA proposals, benchmark/analytics, advanced governance.
## User journeys
Memulai task; memantau progress; melihat tool/action; menghentikan task; menyetujui/menolak aksi; memeriksa biaya; mengelola agen/provider/job/permission.
## Desain dan implementasi
Information architecture; user journey; wireframe/prototype; design tokens/components; API/state contract; implementasi P0; integrasi; P1/P2 sesuai prioritas; usability/accessibility/responsive tests.
## State wajib
Loading, empty, success, error, offline, provider unavailable, task running/cancelled, approval pending, permission denied, budget exceeded, stale data.
## Deliverables
Sitemap/journey; prototype; design system; UI P0 terintegrasi; layar P1/P2 sesuai scope; responsive layout; approval flow; usage view; usability report; dokumentasi dan backlog.
## Kriteria selesai
Alur utama dapat digunakan tanpa bantuan teknis; status/biaya dipahami; approval tidak dapat dilewati melalui UI; error/offline tertangani; desktop dan mobile memenuhi acceptance criteria.
