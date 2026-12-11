---
title: "Setup pertama"
description: "Lima langkah setup: bot Telegram, pemilik, model AI, plafon biaya, simpan."
---


Halaman setup (`http://localhost:47200/setup`) terdiri dari 5 langkah:

1. **Bot Telegram** — buka Telegram, cari **@BotFather**, kirim `/newbot`,
   beri nama dan username berakhiran `bot`. Tempel token yang diberikan, klik
   **Periksa**.
2. **Pemilik** — kirim pesan apa saja (mis. `halo`) ke bot-mu, lalu klik
   **Ini saya** pada namamu. Hanya pemilik yang bisa mengobrol dan menyetujui
   tindakan.
3. **Model AI** — pilih penyedia (OpenRouter, Vikey, Kenari, Claude, OpenAI, Gemini,
   DeepSeek, Groq, Ollama, …) atau isi sendiri: nama, endpoint, API key, ID
   model. Klik **Uji koneksi**. Harga per juta token boleh dikosongkan.
   **Ingin gratis?** Bila Ollama berjalan di komputer ini, klik **Pakai Ollama
   (gratis)**; penyedia berlabel 🆓 punya model atau kuota gratis.
4. **Batas biaya & mode** — plafon biaya per bulan (Rp). *Mode ringan*
   disarankan untuk laptop, STB, dan VPS kecil.
5. **Simpan & jalankan** — salin **token dashboard** yang ditampilkan dan
   simpan di pengelola kata sandi. Token ini dipakai untuk masuk ke dashboard
   dari browser lain dan hanya ditampilkan sekali.

Semua pengaturan bisa diubah kapan saja lewat menu **Pengaturan**.

**Masuk ke dashboard:** klik **📨 Kirim kode ke Telegram**, lalu ketik 6 angka
yang dikirim bot ke Telegram-mu (berlaku 5 menit). Centang *Ingat perangkat
ini* agar tidak perlu masuk lagi selama 30 hari. Token dashboard tetap bisa
dipakai lewat *Masuk dengan token dashboard*. Tombol **Keluar** ada di kiri
bawah.

