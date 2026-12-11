## Arsitektur & tumpukan teknologi

> English version: [en/ARCHITECTURE.md](en/ARCHITECTURE.md)

- [x] **Model LLM — provider-agnostic.** Bisa memakai Claude (Anthropic), semua
  API yang kompatibel OpenAI (OpenRouter, Vikey, DeepSeek, Groq, OpenAI, Gemini),
  dan Ollama lokal. Model dibagi per *tier* 0–4: pesan ringan memakai model murah,
  tugas berat memakai model kuat. Model kedua di tier yang sama menjadi cadangan
  bila yang pertama gagal. Diatur di menu **Model AI**, tanpa restart; setiap agent
  juga boleh memakai model sendiri.
- [x] **Bahasa & framework — Go**, tanpa framework web. Hasilnya satu program
  (`idnbot.exe` / `idnbot`) sekitar 20 MB yang memakai ±20–30 MB RAM. Tidak butuh
  Node.js, Python, atau Docker. Dependensi utamanya hanya `anthropic-sdk-go`,
  `modernc.org/sqlite`, dan `ledongthuc/pdf`.
- [x] **Tempat berjalan — di mana saja.** Laptop Windows (berjalan di latar dengan
  `idnbot-bg.exe` dan menyala otomatis), Linux/VPS, atau STB Armbian (build
  `linux/arm64`). Docker dan serverless tidak diperlukan.
- [x] **Koneksi Telegram — BotFather + long polling (`getUpdates`).** Koneksinya
  keluar saja, jadi tidak perlu IP publik, domain, atau webhook. Hanya pemilik dan
  user ID yang diizinkan yang dilayani. Berkas (PDF, dll.) diterima lewat `getFile`.
  Balasan dikirim dalam format HTML Telegram, dengan teks polos sebagai cadangan.
- [x] **Dashboard** — halaman HTML dan JavaScript biasa yang tertanam di dalam
  program (`go:embed`), tanpa proses build.
  - Hanya mendengarkan di `127.0.0.1`, jadi tidak terbuka ke jaringan.
  - API memakai token Bearer (`auth_token`) yang dibuat saat setup pertama; token
    disimpan di `sessionStorage` browser.
  - Tersedia dalam dua bahasa (ID/EN).
  - Untuk akses dari luar, pakai tunnel (SSH, Cloudflare Tunnel, atau Tailscale).
- [x] **Penyimpanan memori — SQLite** (satu berkas `idnbot.db`, mode WAL).
  - **Memori:** fakta, preferensi, dan instruksi, dicari lewat FTS5 (kecocokan kata).
    Pencarian berbasis makna (vektor) bersifat opsional lewat embedding Ollama,
    tanpa vector DB terpisah.
  - **Vault Obsidian:** catatan, `[[tautan]]`, backlink, alias, dan tag diindeks ke
    SQLite. Catatannya sendiri tetap berupa berkas `.md` di vault.
  - **Lainnya:** percakapan, agent, biaya, audit, dan jadwal disimpan di database
    yang sama.
- [x] **Tool & skill**
  - **Tool:** ditulis di Go (`internal/tools`) dan didaftarkan ke *registry*. Setiap
    tool punya tingkat risiko: risiko rendah berjalan otomatis, risiko sedang/tinggi
    menunggu persetujuan. Tool tambahan bisa datang dari **server MCP** (HTTP)
    dengan nama `mcp_<server>_<tool>`.
  - **Skill:** pola **`SKILL.md`**, yaitu berkas Markdown dengan front matter YAML
    (`name`, `description`, `triggers`, `tools`). Skill dipasang dari
    tautan GitHub atau ditulis sendiri di menu **Skill**, lalu disimpan di folder
    `skills/`. Skill dipilih otomatis lewat kata pemicu atau dipanggil dengan
    `/nama-skill`. Skill yang panjang dibaca bertahap lewat tool `skill_read`.
