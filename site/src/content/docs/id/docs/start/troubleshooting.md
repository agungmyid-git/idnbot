---
title: "Masalah umum"
description: "Gejala yang sering muncul dan cara mengatasinya."
---


| Gejala | Coba |
|---|---|
| Halaman dashboard tidak terbuka | Pastikan IDNBot berjalan (ikon di Desktop), lalu buka `http://localhost:47200`. Bila port terpakai, IDNBot memakai port berikutnya — lihat `idnbot.log`. |
| "Masuk ke IDNBot" terus muncul | Klik **Kirim kode ke Telegram**. Bila Telegram belum terhubung, pakai token dashboard (lihat `auth_token` di `idnbot.config.json`). |
| Ingin semua perangkat keluar | Ganti token dashboard (`auth_token`) — semua sesi masuk langsung batal. |
| Telegram tidak membalas | Beranda → status Telegram harus *terhubung* (rinciannya di Sistem → Pemeriksaan). Jaringan kantor/publik kadang memblokir Telegram; coba hotspot HP. |
| "Harga model belum diisi" | Isi harga di Model AI, atau biarkan (biaya tidak dihitung). |
| Vault tidak terindeks | Path harus folder yang berisi `.obsidian`. Klik **Indeks ulang**. |
| PDF tidak terbaca | PDF hasil pindaian butuh model yang bisa membaca PDF (Claude, GPT-4o/4.1, Gemini) — atau kirim foto halamannya. |
| Pembaruan gagal: repositori tidak ditemukan | Repositori privat → isi token GitHub di Tools. |
| IDNBot menolak menyala: "dibuat oleh IDNBot yang lebih baru" | Data/pengaturan berasal dari versi yang lebih baru. Pasang versi terbaru, atau pulihkan cadangan lama. |

Masih bermasalah? Lihat `idnbot.log` di folder IDNBot, atau buka issue di
GitHub.

