# Situs dokumentasi IDNBot

Dibangun dengan [Astro Starlight](https://starlight.astro.build/). Dua bahasa:
Indonesia (`src/content/docs/id/`) dan Inggris (`src/content/docs/en/`).
Slug halaman sama di kedua bahasa agar tombol ganti bahasa membuka padanannya.

```sh
cd site
npm ci
npm run dev      # http://localhost:4321
npm run build    # hasil statis di site/dist/
```

Menambah halaman: buat berkas `.md` di kedua folder bahasa dengan path yang
sama, lalu daftarkan slug-nya di `sidebar` pada `astro.config.mjs`.
