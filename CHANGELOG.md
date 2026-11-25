# Catatan perubahan IDNBot

Format versi: **MAYOR.MINOR.PATCH** (lihat `internal/version/version.go`).

- **PATCH** — perbaikan kecil atau tampilan (0.9.0 → 0.9.1).
- **MINOR** — fitur baru yang tetap cocok dengan konfigurasi lama (0.9.x → 0.10.0).
- **MAYOR** — perubahan besar; **1.0.0** = rilis stabil pertama.

Versi yang berjalan tampil di kiri bawah dashboard dan di `/healthz`.

## 0.10.1
- Halaman **Tentang IDNBot** (menu di bagian bawah sidebar): apa itu IDNBot,
  tiga prinsipnya, cara IDNBot membantu, daftar fitur (tautan ke menunya),
  versi yang berjalan, dan pengembang (agung.my.id).
- Keterangan "dikembangkan oleh agung.my.id" di bawah sidebar.

## 0.10.0
- Menu **Memori**: semua memori (sampai 1000 terbaru) dengan pencarian kata,
  filter jenis (fakta/preferensi/instruksi), ubah, hapus, tambah; statistik;
  **Uji ingatan** untuk melihat memori yang dipakai IDNBot bagi suatu pesan;
  penjelasan batasan.
- Menu **Tools**: daftar tool beserta tingkat risikonya; sakelar tool
  opsional (Baca halaman web); daftar tool berikutnya (PDF, Obsidian,
  GitHub, MCP).
- **Pengaturan lanjutan** pindah dari environment variable ke dashboard:
  batas langkah agen, pencarian memori vektor (Ollama), jadwal evaluasi,
  jadwal & tier draf skill. Disimpan ke konfigurasi lalu IDNBot dimuat
  ulang otomatis; environment variable tetap menang bila diisi.
- Beranda menampilkan 5 memori terbaru (kelola di menu Memori).

## 0.9.1
- Lebar halaman sama di semua menu: ruang scrollbar selalu disediakan, jadi
  kotak tidak bergeser saat pindah dari halaman panjang ke halaman pendek
  (Pengaturan) di Windows.
- Versi ditampilkan sebagai nomor versi (v0.9.1), bukan kode commit.

## 0.9.0
Versi bernomor pertama. Berisi semua fitur sejauh ini:
- Agen dengan eskalasi tier, memori hybrid, skill Markdown, evaluasi berkala,
  dan draf skill yang disetujui lewat Telegram.
- Kanal Telegram; setup lewat browser (penyedia AI bebas, harga opsional).
- Menu Model AI (penyedia & model, daftar model, harga otomatis OpenRouter/Claude).
- Dashboard: Beranda, Chat (daftar percakapan), Skill (pasang dari GitHub,
  tulis sendiri, aktif/mati, hapus), Model AI, Pengaturan; tema terang/gelap.
- Berjalan tanpa terminal di Windows (idnbot-bg.exe), satu instance, port 47200.
