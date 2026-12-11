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

Yang ditulis tangan:

- `src/components/Landing.astro` — beranda (dipakai `src/pages/id/` dan
  `src/pages/en/`), di luar tata letak Starlight;
- `src/content/docs/<bahasa>/intro/what-is-idnbot.mdx` — "Apa itu IDNBot?";
- `src/content/docs/<bahasa>/host/cli.md` dan `host/environment.md`.

`docs-map.mjs` mengatur menu: empat topik di bilah atas (Kenalan, Pakai,
Server, Di balik layar), grup sidebar di tiap topik, judul ID/EN, dan asal
setiap halaman. Menambah halaman = tambah satu entri di sana. Dokumen yang
hanya ada dalam bahasa Indonesia tampil juga di `/en/` dengan pemberitahuan
"belum diterjemahkan".

Tampilan diatur di `src/styles/theme.css` dan komponen pengganti di
`src/components/` (`Header`, `Sidebar`, `PageTitle`, `Footer`).

Skrip juga membuat `public/llms.txt` dan `public/llms-full.txt` (seluruh
dokumentasi dalam satu berkas, untuk agent AI).
