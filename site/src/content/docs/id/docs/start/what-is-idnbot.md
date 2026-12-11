---
title: "Apa itu IDNBot?"
description: "IDNBot adalah asisten AI pribadi dalam satu program kecil yang berjalan di perangkatmu sendiri."
---

IDNBot (*My Independent Bot*) adalah asisten AI pribadi yang berjalan di
perangkatmu sendiri: laptop Windows, PC Linux, STB Armbian, Raspberry Pi, atau
VPS. Wujudnya satu program Go sekitar 20 MB yang memakai ±20–30 MB RAM. Semua
datanya ada di satu berkas SQLite.

Kamu mengobrol dengannya lewat **Telegram**, **WhatsApp** (Cloud API resmi),
atau **dashboard** di browser, dalam Bahasa Indonesia atau Inggris. IDNBot
mengingat hal penting tentangmu, bisa punya **tim agent** dengan peran dan
memori sendiri, dan selalu meminta izin sebelum melakukan hal yang berisiko.

## Yang bukan IDNBot

**Bukan model AI.** IDNBot tidak menjalankan model sendiri. Ia memanggil model
pilihanmu: Claude, OpenAI, Gemini, DeepSeek, Groq, lewat OpenRouter atau Vikey,
atau Ollama di komputer/jaringan rumahmu. Model bisa diganti kapan saja tanpa
restart.

**Bukan layanan awan.** Tidak ada akun IDNBot, server pusat, atau telemetri.
Data hanya keluar ke penyedia model yang kamu pilih, dan data pribadi serta
rahasia (email, nomor HP, API key, kata sandi) disamarkan menjadi `[RAHASIA]`
sebelum dikirim.

**Bukan tumpukan container.** Tidak butuh Docker, Node.js, atau Python. Satu
program, satu database, satu folder data. Memindahkannya ke komputer lain cukup
dengan satu berkas cadangan `.zip`.

## Untuk siapa

- Kamu yang ingin asisten AI di Telegram tanpa menyerahkan percakapan ke
  layanan pihak ketiga selain penyedia model.
- Kamu yang punya STB bekas, Raspberry Pi, atau VPS kecil dan ingin
  memanfaatkannya.
- Kamu yang ingin biaya AI terkendali: plafon bulanan dalam rupiah, peringatan
  di 80%, dan rincian pemakaian per hari, model, dan agent.
- Keluarga atau tim kecil: pengguna lain bisa ditambahkan dalam **mode tamu**
  dengan memori dan batas biaya sendiri.
- Pengguna Obsidian yang ingin vault-nya menjadi memori terstruktur bagi
  asisten.

## Cocok untuk STB dan Raspberry Pi

- **Build untuk ARM tersedia.** `linux-arm64` untuk STB dan Raspberry Pi
  64-bit, `linux-arm` untuk 32-bit (ARMv7), dan `linux-amd64` untuk PC atau VPS.
- **Ringan.** Program ±20 MB dan RAM ±20–30 MB saat berjalan. *Mode ringan*
  disarankan untuk perangkat kecil.
- **Memasang diri sebagai layanan.** `sudo ./idnbot install` menaruh program di
  `/opt/idnbot`, menyalakannya saat perangkat hidup, dan me-restart-nya bila
  mati.
- **Tanpa IP publik.** Telegram memakai long polling, jadi koneksinya keluar
  saja. Dashboard hanya mendengarkan di `127.0.0.1`; dari HP buka lewat
  Tailscale atau Cloudflare Tunnel.
- **Memantau dirinya sendiri.** Menu **Sistem** menampilkan CPU, RAM, disk,
  suhu, dan riwayat 30 hari, dengan peringatan ke Telegram.

## Gambaran besarnya

<pre class="diagram">
  Telegram ─┐                       ┌─ Claude / OpenAI / Gemini
  WhatsApp ─┼──▶  IDNBot  ◀──────▶  ├─ OpenRouter / Vikey / Groq
 Dashboard ─┘   (satu program)      └─ Ollama (lokal, opsional)
                     │
        ┌────────────┼──────────────┬─────────────┐
     Agent &       Memori &       Tool, skill    Jadwal,
     persetujuan   vault Obsidian & server MCP   misi & webhook
                     │
               idnbot.db (SQLite)
</pre>

Pesan masuk dari Telegram, WhatsApp, atau dashboard. IDNBot memilih agent,
mengambil memori yang relevan, lalu memilih model menurut **tier** (0 untuk
pesan singkat sampai 4 untuk model flagship), dengan model cadangan bila yang
pertama gagal. Tool berisiko rendah langsung berjalan; yang berisiko menunggu
persetujuanmu di Telegram atau dashboard.

## Yang bisa dilakukan agent

| Kemampuan | Contoh |
|---|---|
| Mengobrol & mengingat | `ingat: saya lebih suka jawaban singkat`, profil orang yang kamu kenal |
| Membaca berkas | PDF, TXT, MD, CSV, foto struk atau dokumen, pesan suara |
| Vault Obsidian | mencari catatan, mengikuti `[[tautan]]` dan backlink, menulis di folder `IDNBot/` |
| Web & GitHub | membaca halaman web, issue, PR, dan berkas repositori |
| Skill | memasang `SKILL.md` dari GitHub; IDNBot juga bisa menulis skill dari pengalaman |
| Server MCP | kalender, email, dan layanan lain lewat alamat MCP |
| Jadwal & misi | `ingatkan saya tiap Senin jam 7`, pekerjaan besar yang dikerjakan di latar |
| Webhook | dipicu layanan lain lewat `POST`, hasilnya dikirim ke Telegram |

## Biaya menjalankannya

| Hal | Angka |
|---|---|
| Ukuran program | ±20 MB (satu berkas) |
| RAM saat berjalan | ±20–30 MB |
| Penyimpanan | satu berkas `idnbot.db` (SQLite, mode WAL) |
| Sistem | Windows, Linux (amd64, arm64, arm), macOS |
| Biaya model | sesuai penyedia; plafon bulanan dalam rupiah, peringatan di 80% |
| Gratis sepenuhnya? | bisa, dengan Ollama atau penyedia berkuota gratis |
| Tidak butuh | Docker, Node.js, Python, IP publik, domain |

Dependensi utamanya hanya tiga: `anthropic-sdk-go`, `modernc.org/sqlite`, dan
`ledongthuc/pdf`. Sisanya pustaka standar Go. Dashboard tertanam di dalam
program, tanpa proses build terpisah.

## Selanjutnya

- [Memasang](../install/) di Windows, Linux, STB, atau VPS.
- [Setup pertama](../first-run/): lima langkah dari bot Telegram sampai plafon
  biaya.
- [Bila ada masalah](../troubleshooting/): gejala yang sering muncul dan cara mengatasinya.
- [Manual](../../manual/dashboard/): semua menu dan fitur, satu per halaman.
