---
name: catatan-obsidian
description: Mencari, menelusuri, dan menulis catatan di vault Obsidian pemilik dengan tautan dan tag yang rapi
triggers: obsidian, vault, catatanku, di catatan, catat di obsidian, buat catatan, backlink, wikilink
tools: vault_search, vault_read, vault_write, vault_append, time_now
---
## Mencari & memahami konteks
1. Panggil `vault_search` dengan kata kunci inti pertanyaan (nama orang, proyek, tanggal, topik).
2. Buka catatan paling relevan dengan `vault_read`. Perhatikan bagian "Menautkan ke" dan
   "Ditautkan dari": bila pertanyaan menyangkut hal yang terhubung (mis. orang, rapat,
   keputusan), baca juga 1–3 catatan terkait itu. Jangan membaca lebih dari ±6 catatan.
3. Jawab berdasarkan isi catatan, sebutkan sumbernya sebagai [[Judul Catatan]].
   Bila catatan tidak memuat jawabannya, katakan terus terang — jangan mengarang.

## Menulis catatan baru (`vault_write`, folder IDNBot)
- Judul singkat dan jelas; untuk catatan harian/rapat awali tanggal (panggil `time_now`), mis. `2026-11-26 Rapat Anggaran`.
- Mulai dengan properti (frontmatter):
  ```
  ---
  tags: [rapat, anggaran]
  dibuat: 2026-11-26
  ---
  ```
- Tautkan catatan lain yang sudah ada dengan `[[Judul Persis]]` (cek dulu lewat `vault_search`),
  atau `[[Judul|teks tampil]]`, `[[Judul#Bagian]]`. Tautan ke catatan yang belum ada boleh,
  menjadi "catatan yang perlu dibuat".
- Pakai `#tag` untuk topik; callout untuk hal penting: `> [!note]`, `> [!warning]`, `> [!todo]`.
- Daftar tugas: `- [ ] tugas` dan `- [x] selesai`.
- Mode `append` untuk menambah ke catatan IDNBot yang sama (mis. log harian).

## Mengubah catatan milik pemilik
- Jangan menimpa catatan pemilik. Untuk menambah isi, pakai `vault_append` (pemilik akan
  diminta persetujuan) dan jelaskan singkat apa yang ditambahkan.
