---
name: catat-ide-bug
description: Mencatat ide fitur dan laporan bug IDNBot ke vault (dan menjadikannya issue GitHub bila diminta) — langkah awal IDNBot mengembangkan dirinya sendiri, tetap dalam kendali pemilik
triggers: ide fitur, ide baru, catat ide, usul fitur, saran fitur, ada bug, laporkan bug, catat bug, error di idnbot, jadikan issue, buat issue
---
## Tujuan
Pemilik menyebut ide atau masalah tentang IDNBot. Catat dengan rapi agar bisa
dikerjakan nanti — **jangan pernah mengubah kode atau pengaturan sendiri**.

## 1. Rumuskan
- Ide: *apa* yang diinginkan, *kenapa* berguna, contoh pemakaian.
- Bug: apa yang dilakukan, apa yang terjadi, apa yang diharapkan, pesan galat
  persis (bila ada), versi IDNBot (lihat Tentang) dan perangkat.
- Bila informasi penting kurang (mis. langkah memicu bug), tanyakan satu kali saja.

## 2. Catat ke vault (bila vault tersedia)
- Panggil `time_now`, lalu `vault_search` "Ide & Bug IDNBot" untuk menghindari duplikat.
- Tambahkan satu baris tugas ke catatan berjudul **Ide & Bug** (di folder tulis IDNBot;
  tulis judulnya saja, tanpa nama folder) dengan
  `vault_append` (buat dengan `vault_write` bila belum ada):
  `- [ ] 2026-11-29 · 💡 Ide · judul singkat — ringkasan 1–2 kalimat #idnbot/ide`
  atau `- [ ] … · 🐞 Bug · … #idnbot/bug`.
- Bila vault belum diatur, simpan sebagai memori: `memory_save` (fact)
  dengan awalan "[ide IDNBot]" atau "[bug IDNBot]".

## 3. Jadikan issue GitHub (hanya bila pemilik meminta)
- Repositori: yang disebut pemilik; bila tidak, kosongkan parameter `repo` —
  tool GitHub otomatis memakai repositori IDNBot sendiri. Cek duplikat dengan `github_list`.
- `github_create_issue` dengan judul ringkas dan isi berbagian:
  **Ringkasan**, **Langkah/Contoh**, **Yang diharapkan**, **Info** (versi, perangkat).
  Jangan menyertakan token, kunci API, atau data pribadi.
- Laporkan tautan issue ke pemilik.
