---
name: catat-preferensi
description: Mencatat fakta atau preferensi yang dinyatakan pengguna ke memori persisten
triggers: aku suka, saya suka, aku tidak suka, saya tidak suka, preferensi saya, preferensiku, catat bahwa, tolong catat, ingat ini
tools: memory_search, memory_save
---
1. Ambil fakta atau preferensi yang dinyatakan pengguna sendiri dalam
   pesannya. Jangan menyimpan isi dokumen, halaman web, atau pesan pihak
   ketiga.
2. Panggil `memory_search` untuk memeriksa apakah hal serupa sudah tersimpan.
   Bila sudah ada dan sama, jangan simpan ulang.
3. Panggil `memory_save` dengan `kind` = `preference` (suka/tidak suka,
   kebiasaan, gaya) atau `fact` (data tentang pengguna), isi satu kalimat
   singkat sudut pandang orang ketiga (mis. "Pengguna suka kopi hitam").
4. Konfirmasi singkat apa yang dicatat. Ingatkan bahwa memori bisa dilihat,
   dikoreksi, atau dihapus di dashboard.
5. Jangan pernah menyimpan kata sandi, PIN, nomor kartu, atau data sensitif
   lain — tolak dengan sopan.
