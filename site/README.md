# Situs dokumentasi IDNBot

Dibangun dengan [Astro Starlight](https://starlight.astro.build/), dua bahasa
(Indonesia dan Inggris), dan diterbitkan ke GitHub Pages oleh
`.github/workflows/docs.yml` setiap ada perubahan di `main`.

```sh
cd site
npm ci
npm run dev      # http://localhost:4321
npm run build    # hasil statis di site/dist/
```

## Dari mana isinya

**Folder `docs/` tetap sumber utamanya.** `scripts/sync-docs.mjs` (jalan
otomatis sebelum `dev` dan `build`) memecah `docs/PANDUAN.md` dan
`docs/GUIDE.md` menjadi satu halaman per bagian, menyalin dokumen lain
(`ARSITEKTUR.md`, `DEPLOYMENT.md`, `DEVELOPER.md`, …) dan `CHANGELOG.md`,
serta menulis ulang tautan antardokumen. Hasilnya tidak di-commit
(`src/content/docs/.gitignore` ditulis oleh skrip itu). Jadi: **sunting
`docs/`, bukan `site/src/content/`**.

Yang ditulis tangan di `src/content/docs/<bahasa>/`:

- `index.mdx` — beranda;
- `docs/start/what-is-idnbot.md` — "Apa itu IDNBot?";
- `docs/reference/cli.md` dan `docs/reference/environment.md`.

`docs-map.mjs` mengatur urutan sidebar, judul ID/EN, dan asal setiap
halaman. Menambah halaman = tambah satu entri di sana. Dokumen yang hanya
ada dalam bahasa Indonesia tampil juga di `/en/` dengan pemberitahuan
"belum diterjemahkan".

Skrip juga membuat `public/llms.txt` dan `public/llms-full.txt` (seluruh
dokumentasi dalam satu berkas, untuk agent AI).
