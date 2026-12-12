---
title: Environment variable
description: Semua pengaturan IDNBOT_* beserta nilai bawaannya.
---

Kebanyakan pengguna tidak perlu menyentuh daftar ini: halaman setup dan menu
dashboard menulis pengaturan ke `idnbot.config.json`. Environment variable
berguna di server (mis. `/etc/idnbot/idnbot.env`, lihat
[Server / VPS](../vps/)) dan untuk pengaturan lanjutan.

Urutan sumber, yang belakang menang: nilai bawaan → `idnbot.config.json` →
environment variable. Untuk pengaturan nyala/mati, `1` berarti nyala dan `0`
berarti mati.

## Dasar

| Variabel | Bawaan | Arti |
|---|---|---|
| `IDNBOT_PORT` | `47200` | Port dashboard dan API. Bila diisi, IDNBot tidak pindah ke port lain saat port terpakai |
| `IDNBOT_DB_PATH` | `idnbot.db` | Berkas database SQLite |
| `IDNBOT_CONFIG_PATH` | `idnbot.config.json` | Berkas pengaturan yang ditulis halaman setup |
| `IDNBOT_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, atau `error` |
| `IDNBOT_LOG_FILE` | — | Tulis log ke berkas ini. Tanpa terminal (mis. `idnbot-bg.exe`), log ke `idnbot.log` |
| `IDNBOT_AUTH_TOKEN` | — | Token Bearer dashboard dan API. **Wajib di VPS** |
| `IDNBOT_GOOGLE_CLIENT_ID` / `IDNBOT_GOOGLE_CLIENT_SECRET` | — | OAuth client Google untuk tombol **Masuk dengan Google**. Callback: alamat dashboard + `/auth/google/callback` |
| `IDNBOT_GITHUB_CLIENT_ID` / `IDNBOT_GITHUB_CLIENT_SECRET` | — | OAuth App GitHub untuk tombol **Masuk dengan GitHub**. Callback: alamat dashboard + `/auth/github/callback` |
| `IDNBOT_LOGIN_ALLOW` | — | **Wajib** bila login Google/GitHub dipakai: email terverifikasi atau `github:nama` yang boleh masuk, dipisah koma. Akun lain selalu ditolak. Bila kosong sementara Client ID diisi, IDNBot menolak menyala |
| `IDNBOT_PUBLIC_URL` | — | Alamat publik dashboard (mis. `https://bot.contoh.id`) agar alamat callback tepat bila dibuka lewat domain atau proxy |
| `IDNBOT_TZ` | zona sistem | Zona waktu jadwal. Bila jam sistem UTC (umum di STB/VPS), dipakai `Asia/Jakarta` |
| `IDNBOT_IPV4` | `0` | `1` = semua koneksi keluar lewat IPv4 |
| `IDNBOT_NO_BROWSER` | `0` | `1` = jangan buka browser saat pertama kali dijalankan |

## Telegram & WhatsApp

| Variabel | Bawaan | Arti |
|---|---|---|
| `IDNBOT_TELEGRAM_TOKEN` | — | Token bot dari @BotFather. Kosong = Telegram mati |
| `IDNBOT_TELEGRAM_ALLOW` | — | User ID yang boleh mengobrol, dipisah koma. ID pertama = pemilik |
| `IDNBOT_TELEGRAM_API` | `https://api.telegram.org` | Server Bot API sendiri (atau untuk pengujian) |
| `IDNBOT_TRANSCRIBE` | nyala | `0` = matikan transkripsi pesan suara |
| `IDNBOT_WA_TOKEN` | — | Access token WhatsApp Cloud API |
| `IDNBOT_WA_PHONE_ID` | — | Phone number ID |
| `IDNBOT_WA_APP_SECRET` | — | App secret (memeriksa tanda tangan pesan masuk) |
| `IDNBOT_WA_VERIFY_TOKEN` | — | Verify token webhook |
| `IDNBOT_WA_ALLOW` | — | Nomor yang diizinkan (format `628…`), nomor pertama = pemilik |
| `IDNBOT_GUEST_CAP` | `10000` | Batas biaya bulanan per pengguna tamu (Rp) |

WhatsApp aktif bila kelima variabel `IDNBOT_WA_*` terisi. Lihat
[WhatsApp](../../use/whatsapp/).

## Model AI

| Variabel | Bawaan | Arti |
|---|---|---|
| `IDNBOT_ANTHROPIC_API_KEY` | — | API key Claude dari Claude Console. Langganan Claude Pro/Max **tidak** memberi akses API |
| `IDNBOT_VIKEY_API_KEY` | — | API key Vikey |
| `IDNBOT_VIKEY_BASE_URL` | `https://api.vikey.ai/v1` | Alamat API Vikey |
| `IDNBOT_DIRECT_API_KEY` | — | API key penyedia yang kompatibel OpenAI |
| `IDNBOT_DIRECT_BASE_URL` | `https://api.openai.com/v1` | Alamat penyedia itu |
| `IDNBOT_PRIMARY_PROVIDER` | penyedia pertama yang punya key | `vikey`, `anthropic`, atau `direct`; yang lain menjadi cadangan |
| `IDNBOT_LOCAL_MODEL` | `1` | Tier 0 memakai Ollama. `0` = pakai model API termurah (server kecil) |
| `IDNBOT_OLLAMA_BASE_URL` | `http://localhost:11434` | Alamat Ollama |
| `IDNBOT_OLLAMA_MODEL` | `qwen3:4b` | Model Ollama untuk tier 0 |
| `IDNBOT_RATES` | — | Tarif model (Rp per juta token) dalam JSON, mis. `{"model":{"input_per_1m":1080,"output_per_1m":5400}}` |
| `IDNBOT_USD_IDR` | — | Kurs Rp per USD untuk menghitung tarif Claude dari harga resmi |
| `IDNBOT_MAX_STEPS` | `10` | Batas panggilan model per tugas (1–100) |
| `IDNBOT_TEAM_PARALLEL` | `3` | Jumlah agent yang boleh bekerja bersamaan saat kerja tim (`delegate`, `message_agent`), 1–8. Turunkan ke 1–2 di STB atau bila kuota API terbatas |

Penyedia lain (OpenRouter, Gemini, DeepSeek, Groq, dll.) diatur di menu
**Model AI**. Lihat [Model AI, biaya & token](../../use/models-costs/).

## Biaya

| Variabel | Bawaan | Arti |
|---|---|---|
| `IDNBOT_MONTHLY_CAP` | `100000` | Plafon biaya bulanan (Rp); peringatan di 80% |
| `IDNBOT_TASK_CAP` | `500` | Plafon biaya per tugas (Rp) |
| `IDNBOT_COMPLEX_TASK_CAP` | `1500` | Di atas plafon per tugas sampai angka ini, tugas jalan dengan catatan audit; di atasnya meminta persetujuan |

## Tool & integrasi

| Variabel | Bawaan | Arti |
|---|---|---|
| `IDNBOT_WEB_FETCH` | `0` | `1` = tool baca halaman web (selalu minta persetujuan) |
| `IDNBOT_WEB_SEARCH` | `1` | Tool pencarian web |
| `IDNBOT_SEARCH_PROVIDER` | `duckduckgo` | `duckduckgo` (tanpa key), `brave`, `tavily`, atau `searxng` |
| `IDNBOT_SEARCH_KEY` | — | API key mesin pencari |
| `IDNBOT_SEARCH_URL` | — | Alamat SearXNG |
| `IDNBOT_GITHUB` | `0` | `1` = tool GitHub |
| `IDNBOT_GITHUB_TOKEN` | — | Token GitHub (repositori privat, issue/komentar); mengisi ini juga menyalakan tool GitHub |
| `IDNBOT_VAULT_DIR` | — | Folder vault Obsidian |
| `IDNBOT_VAULT_WRITE_FOLDER` | `IDNBot` | Subfolder vault tempat IDNBot menulis |
| `IDNBOT_FILES_DIR` | `files` | Folder berkas kiriman |
| `IDNBOT_WEATHER_CITY` | `Jakarta` | Kota bawaan `/cuaca` |

## Memori & skill

| Variabel | Bawaan | Arti |
|---|---|---|
| `IDNBOT_EMBED` | `0` | `1` = pencarian memori berbasis makna lewat embedding Ollama |
| `IDNBOT_EMBED_MODEL` | `qwen3-embedding:0.6b` | Model embedding (harus sudah di-`pull`) |
| `IDNBOT_EMBED_MIN_SIM` | `0.5` | Ambang kemiripan (0–1) |
| `IDNBOT_MEMORY_TIDY` | nyala | `0` = matikan perapian memori tiap malam (02.30) |
| `IDNBOT_SKILLS_DIR` | `skills` | Folder skill |
| `IDNBOT_SKILL_LEARN` | `ask` | Belajar dari pengalaman: `off`, `ask`, atau `auto` |
| `IDNBOT_SKILL_DRAFT_CRON` | — | Jadwal draf skill dari pola permintaan (cron 5 kolom) |
| `IDNBOT_SKILL_DRAFT_TIER` | `2` | Tier model penyusun draf (0–3) |
| `IDNBOT_EVAL_CRON` | — | Jadwal evaluasi kualitas model, mis. `0 2 * * 0` |
| `IDNBOT_EVAL_TIERS` | `0,1,2,3` | Tier yang dievaluasi |

## Cadangan, pembaruan & pemantauan

| Variabel | Bawaan | Arti |
|---|---|---|
| `IDNBOT_BACKUP_DIR` | `backups` | Folder cadangan |
| `IDNBOT_BACKUP_DAILY` | `1` | Cadangan otomatis harian |
| `IDNBOT_BACKUP_COPY_DIR` | — | Folder salinan tambahan (mis. Google Drive) |
| `IDNBOT_UPDATE_CHECK` | `1` | Periksa versi baru berkala |
| `IDNBOT_UPDATE_REPO` | `agungmyid-git/idnbot` | Repositori sumber pembaruan |
| `IDNBOT_UPDATE_API` | `https://api.github.com` | Alamat API (GitHub Enterprise atau pengujian) |
| `IDNBOT_MONITOR_ALERTS` | `1` | Peringatan disk, RAM, CPU, dan suhu ke Telegram |
| `IDNBOT_WEEKLY_REPORT` | `1` | Laporan mingguan (Senin pagi) ke Telegram |

Contoh berkas lengkap untuk server:
[`deploy/idnbot.env.example`](https://github.com/agungmyid-git/idnbot/blob/main/deploy/idnbot.env.example).
