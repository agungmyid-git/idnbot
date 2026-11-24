---
name: ringkasan-pagi
description: Ringkasan pagi berisi tanggal, hari, dan hal penting yang diingat tentang pengguna
triggers: ringkasan pagi, briefing pagi, rangkuman pagi, agenda hari ini, ringkasan hari ini
tools: time_now, memory_search
---
1. Panggil `time_now` untuk mengetahui tanggal, hari, dan jam sekarang (WIB).
2. Panggil `memory_search` dengan kata kunci yang relevan (mis. "jadwal",
   "agenda", "pengingat", "rutin") untuk menemukan hal yang pernah diingat.
3. Susun ringkasan singkat dalam Bahasa Indonesia:
   - Sapaan sesuai waktu (pagi/siang/sore/malam) + hari dan tanggal.
   - Daftar poin hal penting dari memori (bila ada). Jangan mengarang
     agenda yang tidak ada di memori.
   - Satu saran praktis untuk hari ini bila relevan.
4. Maksimal sekitar 10 baris. Bila memori kosong, katakan terus terang dan
   tawarkan untuk mencatat agenda.
