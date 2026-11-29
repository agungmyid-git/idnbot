// IDNBot — penjelasan rinci setiap fitur (dua bahasa) untuk halaman Tentang.
// Teks ditulis langsung per bahasa, sehingga tidak melewati penerjemah otomatis.
window.IDN_FEATURES = [
  {
    id: 'chat', ico: '💬', href: '/chat',
    title: { id: 'Chat', en: 'Chat' },
    short: { id: 'Mengobrol dari browser; panggil agent dengan @nama; grup chat.', en: 'Chat from the browser; call agents with @name; group chats.' },
    what: {
      id: 'Halaman Chat adalah tempat mengobrol dengan IDNBot langsung dari browser, tanpa membuka Telegram. Di sisi kiri ada daftar percakapan; setiap percakapan bisa dengan satu agent atau sebuah grup berisi beberapa agent. Jawaban ditampilkan rapi (tebal, miring, daftar, tabel, kode).',
      en: 'The Chat page lets you talk to IDNBot straight from the browser, without opening Telegram. The left side lists your conversations; each one is with a single agent or a group of several agents. Answers are nicely formatted (bold, italics, lists, tables, code).',
    },
    steps: {
      id: ['Klik "+ Chat baru", lalu pilih agent yang ingin diajak bicara.', 'Tulis pesan dan tekan Enter (Shift+Enter untuk baris baru).', 'Ketik @nama-agent di tengah pesan untuk memanggil agent lain di percakapan yang sama.', 'Pilih "Grup baru" untuk membuat diskusi beberapa agent sekaligus.', 'Pakai tombol 📎 untuk melampirkan PDF/TXT/MD/CSV.'],
      en: ['Click "+ New chat", then choose the agent to talk to.', 'Type a message and press Enter (Shift+Enter for a new line).', 'Type @agent-name in a message to call another agent into the same conversation.', 'Choose "New group" to let several agents discuss together.', 'Use the 📎 button to attach a PDF/TXT/MD/CSV file.'],
    },
    examples: {
      id: ['ingat: saya lebih suka jawaban singkat dalam bentuk poin', '@penulis buatkan caption Instagram untuk promo akhir pekan', 'Ringkas berkas yang saya lampirkan dalam 5 poin'],
      en: ['remember: I prefer short answers in bullet points', '@writer make an Instagram caption for a weekend promo', 'Summarize the attached file in 5 points'],
    },
    tips: {
      id: ['Percakapan dari Telegram juga tampil di sini, tetapi hanya bisa dibaca.', 'Awali pesan dengan "ingat:" untuk langsung menyimpan memori.'],
      en: ['Telegram conversations also appear here, but are read-only.', 'Start a message with "ingat:" (remember) to save a memory right away.'],
    },
  },
  {
    id: 'agents', ico: '🤖', href: '/agents',
    title: { id: 'Tim agent', en: 'Agent team' },
    short: { id: 'Agent dengan peran, model, skill, tool, memori, dan anggaran sendiri.', en: 'Agents with their own role, model, skills, tools, memory, and budget.' },
    what: {
      id: 'Agent adalah "anggota tim" IDNBot dengan keahlian masing-masing — misalnya Penulis, Peneliti, atau Analis. Setiap agent punya instruksi, model AI, skill, tool, cara memakai memori, dan plafon biaya bulanan sendiri, sehingga kamu bisa membagi pekerjaan seperti dalam tim sungguhan.',
      en: 'Agents are IDNBot "team members" with their own expertise — for example Writer, Researcher, or Analyst. Each agent has its own instructions, AI model, skills, tools, memory mode, and monthly budget, so you can split work like a real team.',
    },
    steps: {
      id: ['Buka menu Agent → "Agent baru". Cara tercepat: tulis satu kalimat di kotak "Jelaskan agent yang kamu mau" lalu klik Susun otomatis — atau mulai dari templat.', 'Isi nama, ikon, peran singkat, dan instruksi khusus (gaya bahasa, hal yang boleh/tidak).', 'Pilih model (Otomatis disarankan), skill, dan tool yang boleh dipakai.', 'Atur memori: Bersama, Pribadi, atau Mati — lalu plafon bulanan bila perlu.', 'Simpan, lalu panggil di Chat dengan @nama.'],
      en: ['Open Agents → "New agent". Fastest: write one sentence in "Describe the agent you want" and click Draft it for me — or start from a template.', 'Fill in name, icon, short role, and custom instructions (tone, dos and don\'ts).', 'Choose the model (Automatic recommended), skills, and allowed tools.', 'Set memory: Shared, Private, or Off — and a monthly cap if needed.', 'Save, then call it in Chat with @name.'],
    },
    tips: {
      id: ['Agent saling membantu: misalnya Penulis otomatis bertanya ke Peneliti bila butuh fakta (tool "Tanya agent lain", maks 3 kali per tugas). Isi peran agent dengan jelas agar mereka tahu siapa ahli apa.', 'Klik "Detail & aktivitas" pada kartu agent untuk melihat status kerjanya, riwayat tugas, biaya 30 hari per model, memori pribadi, dan percakapannya.', 'Memori "Pribadi" cocok untuk agent yang mengurus hal rahasia (mis. data pribadi).', 'Biaya per agent tercatat terpisah, terlihat di kartu agent.', 'Matikan agent yang jarang dipakai agar daftar tetap rapi.'],
      en: ['Agents help each other: e.g. Writer automatically asks Researcher when it needs facts (the "Ask another agent" tool, up to 3 times per task). Write clear roles so they know who is expert in what.', 'Click "Details & activity" on an agent card to see its working status, task history, 30-day cost per model, private memory, and conversations.', '"Private" memory suits agents handling sensitive things (e.g. personal data).', 'Each agent\'s cost is tracked separately and shown on its card.', 'Disable rarely used agents to keep the list tidy.'],
    },
  },
  {
    id: 'missions', ico: '🎯', href: '/missions',
    title: { id: 'Misi', en: 'Missions' },
    short: { id: 'Satu tujuan besar, dikerjakan sampai selesai di latar, lalu dilaporkan.', en: 'One big goal, worked on in the background until done, then reported.' },
    what: {
      id: 'Misi cocok untuk pekerjaan yang terlalu panjang untuk satu jawaban — riset dan perbandingan, menyusun rencana, menulis lalu memeriksa tulisan. IDNBot memecah tujuanmu menjadi beberapa langkah, mengerjakan langkah demi langkah (hasil setiap langkah dipakai langkah berikutnya), lalu menyusun laporan akhir. Semua berjalan di latar: kamu boleh menutup browser, dan hasilnya dikirim ke Telegram.',
      en: 'Missions suit work that is too long for a single answer — research and comparisons, planning, writing then reviewing. IDNBot breaks your goal into steps, works through them one by one (each step uses the previous results), then writes a final report. Everything runs in the background: you can close the browser, and the result is sent to Telegram.',
    },
    steps: {
      id: ['Buka menu Misi, tulis tujuan selengkap mungkin.', 'Pilih agent yang mengerjakan dan batas biayanya (bawaan Rp5.000).', 'Klik Mulai misi — pantau rencana dan hasil tiap langkah di halaman yang sama.', 'Bisa juga dari chat atau Telegram: "kerjakan di latar: …".'],
      en: ['Open Missions and write the goal as completely as you can.', 'Choose the agent and the cost limit (default Rp5,000).', 'Click Start mission — follow the plan and each step\'s result on the same page.', 'Or from chat or Telegram: "work on this in the background: …".'],
    },
    examples: {
      id: ['Riset 5 ide usaha kecil modal di bawah 5 juta, bandingkan, dan rekomendasikan satu', 'Susun rencana belajar 4 minggu lengkap dengan materi per hari', 'Buat draf artikel 800 kata, lalu periksa dan rapikan'],
      en: ['Research 5 small business ideas under Rp5 million, compare them, and recommend one', 'Make a 4-week learning plan with daily materials', 'Draft an 800-word article, then review and polish it'],
    },
    tips: {
      id: ['Misi berhenti sendiri bila batas biaya tercapai; klik Lanjutkan untuk menaikkan batas dan meneruskan.', 'Langkah yang butuh izin (mis. membuka web) menunggu persetujuanmu seperti biasa.', 'Bila IDNBot dimatikan di tengah misi, misi terjeda dan bisa dilanjutkan.', 'Maksimal 2 misi berjalan bersamaan, masing-masing hingga 7 langkah.'],
      en: ['A mission stops by itself at its cost limit; click Resume to raise the limit and continue.', 'Steps that need permission (e.g. opening the web) wait for your approval as usual.', 'If IDNBot is shut down mid-mission, the mission pauses and can be resumed.', 'Up to 2 missions run at once, each with up to 7 steps.'],
    },
  },
  {
    id: 'telegram', ico: '✈️', href: '/setup',
    title: { id: 'Telegram', en: 'Telegram' },
    short: { id: 'Chat, persetujuan, laporan, dan peringatan biaya langsung ke HP.', en: 'Chat, approvals, reports, and cost alerts straight to your phone.' },
    what: {
      id: 'IDNBot terhubung dengan bot Telegram pribadimu, sehingga kamu bisa memakainya dari HP di mana saja. Persetujuan tindakan berisiko, laporan, draf skill, dan peringatan biaya juga dikirim ke Telegram. Hanya pemilik dan pengguna yang diizinkan yang bisa mengobrol.',
      en: 'IDNBot connects to your private Telegram bot so you can use it from your phone anywhere. Approvals for risky actions, reports, skill drafts, and cost alerts are also sent to Telegram. Only the owner and allowed users can chat.',
    },
    steps: {
      id: ['Buat bot di @BotFather dengan perintah /newbot dan salin tokennya.', 'Tempel token di menu Pengaturan, lalu klik Periksa.', 'Kirim "halo" ke bot, lalu pilih namamu sebagai pemilik.', 'Mulai mengobrol; kirim berkas PDF langsung ke bot bila perlu.'],
      en: ['Create a bot with @BotFather using /newbot and copy its token.', 'Paste the token in Settings, then click Check.', 'Send "halo" to the bot, then pick your name as the owner.', 'Start chatting; send PDF files directly to the bot when needed.'],
    },
    examples: {
      id: ['setuju / tolak — membalas permintaan persetujuan', '/id — melihat user ID', '@peneliti bandingkan 3 laptop terbaru di bawah 10 juta'],
      en: ['setuju / tolak — approve or reject a request', '/id — show your user ID', '@researcher compare 3 new laptops under 10 million rupiah'],
    },
    tips: {
      id: ['Token bot itu rahasia — jangan dibagikan. Bila bocor, buat ulang lewat /revoke di BotFather.', 'Bot juga dipakai untuk masuk ke dashboard: klik "Kirim kode ke Telegram" lalu ketik 6 angka yang dikirim bot.'],
      en: ['The bot token is secret — never share it. If it leaks, regenerate it with /revoke in BotFather.', 'The bot also signs you in to the dashboard: click "Send code to Telegram" and type the 6 digits it sends.'],
    },
  },
  {
    id: 'memory', ico: '🗂️', href: '/memory',
    title: { id: 'Memori', en: 'Memory' },
    short: { id: 'Hal yang diingat IDNBot — lihat, ubah, dan uji ingatannya.', en: 'What IDNBot remembers — view, edit, and test its recall.' },
    what: {
      id: 'Memori berisi fakta, preferensi, dan instruksi tentang dirimu. Setiap kali kamu mengirim pesan, IDNBot otomatis mengambil 5 memori paling relevan sebagai konteks, sehingga jawabannya makin sesuai dengan kebutuhanmu dari waktu ke waktu.',
      en: 'Memory holds facts, preferences, and instructions about you. For every message, IDNBot automatically pulls the 5 most relevant memories as context, so its answers fit you better over time.',
    },
    steps: {
      id: ['Tambah memori di menu Memori, atau tulis "ingat: …" di chat.', 'Pilih jenisnya: Fakta, Preferensi, atau Instruksi.', 'Pakai "Uji ingatan" untuk melihat memori mana yang dipakai untuk sebuah pesan.', 'Ubah atau hapus memori yang sudah tidak berlaku.'],
      en: ['Add memories in the Memory menu, or write "ingat: …" in chat.', 'Choose a type: Fact, Preference, or Instruction.', 'Use "Test recall" to see which memories would be used for a message.', 'Edit or delete memories that no longer apply.'],
    },
    tips: {
      id: ['Pilih jenis Orang untuk mencatat orang yang kamu kenal ("Rina: rekan kerja, mengurus laporan") — profilnya otomatis dipakai setiap kali namanya disebut.', 'Setiap malam IDNBot merapikan memori: memperbarui profil orang dari chat hari itu dan menggabungkan memori yang dobel. Bisa juga klik Rapikan sekarang.', 'Satu hal per memori, maksimal 500 karakter — jumlahnya tidak dibatasi.', 'Pencarian berbasis makna (vektor) bisa diaktifkan di Tools bila ada Ollama.', 'Untuk catatan panjang yang saling terkait, pakai Vault Obsidian.'],
      en: ['Choose the People type to note people you know ("Rina: coworker, handles reports") — the profile is used automatically whenever the name comes up.', 'Every night IDNBot tidies memory: it updates people profiles from that day\'s chats and merges duplicate memories. You can also click Tidy up now.', 'One thing per memory, up to 500 characters — no limit on how many.', 'Meaning-based (vector) search can be enabled in Tools if you run Ollama.', 'For long, interlinked notes, use the Obsidian vault.'],
    },
  },
  {
    id: 'vault', ico: '📒', href: '/tools',
    title: { id: 'Vault Obsidian', en: 'Obsidian vault' },
    short: { id: 'Catatanmu jadi memori terstruktur: tautan, backlink, tag.', en: 'Your notes become structured memory: links, backlinks, tags.' },
    what: {
      id: 'Hubungkan folder vault Obsidian, dan IDNBot akan mengindeks semua catatan beserta [[tautan]], backlink, alias, dan tag-nya. Saat menjawab, IDNBot membawa catatan yang relevan sekaligus catatan yang terhubung, sehingga ia memahami konteks yang saling berkaitan — seperti otak kedua.',
      en: 'Connect an Obsidian vault folder and IDNBot indexes all notes with their [[links]], backlinks, aliases, and tags. When answering, it brings relevant notes plus the notes linked to them, so it understands interconnected context — like a second brain.',
    },
    steps: {
      id: ['Buka Tools → Vault Obsidian.', 'Isi path folder vault (folder yang berisi .obsidian).', 'Klik Simpan & muat ulang; indeks dibuat otomatis dan diperbarui tiap 2 menit.', 'Uji dengan kotak pencarian untuk melihat catatan yang akan dipakai.'],
      en: ['Open Tools → Obsidian vault.', 'Enter the vault folder path (the folder containing .obsidian).', 'Click Save & reload; the index is built automatically and refreshed every 2 minutes.', 'Use the test box to see which notes would be used.'],
    },
    examples: {
      id: ['Apa saja yang sudah saya catat tentang rencana liburan?', 'Buat catatan ringkasan hari ini dan tautkan ke [[Jurnal Mingguan]]'],
      en: ['What have I noted about the holiday plan?', 'Create a summary note of today and link it to [[Weekly Journal]]'],
    },
    tips: {
      id: ['IDNBot hanya menulis di subfolder khususnya (bawaan: IDNBot).', 'Menambah teks ke catatanmu sendiri selalu meminta persetujuan.'],
      en: ['IDNBot only writes in its own subfolder (default: IDNBot).', 'Appending to your own notes always asks for approval.'],
    },
  },
  {
    id: 'files', ico: '📎', href: '/chat',
    title: { id: 'Berkas & PDF', en: 'Files & PDF' },
    short: { id: 'Baca PDF, TXT, MD, dan CSV dari Telegram, Chat, atau tautan.', en: 'Read PDF, TXT, MD, and CSV from Telegram, Chat, or a link.' },
    what: {
      id: 'IDNBot bisa membaca berkas yang kamu kirim — dokumen, laporan, jadwal, atau data CSV — lalu meringkas, menjawab pertanyaan, atau mengolah isinya. PDF dari internet juga bisa diunduh dan dibaca setelah kamu setujui.',
      en: 'IDNBot can read files you send — documents, reports, schedules, or CSV data — then summarize them, answer questions, or work with the content. PDFs from the internet can also be downloaded and read after your approval.',
    },
    steps: {
      id: ['Di Telegram: kirim berkas langsung ke bot, boleh dengan keterangan.', 'Di Chat: klik 📎, pilih berkas (maks 20 MB), lalu tulis perintahnya.', 'Untuk PDF online: kirim tautannya dan minta IDNBot membacanya.'],
      en: ['On Telegram: send the file directly to the bot, optionally with a caption.', 'In Chat: click 📎, pick a file (max 20 MB), then write your request.', 'For online PDFs: send the link and ask IDNBot to read it.'],
    },
    examples: {
      id: ['Ringkas dokumen ini dan buat daftar tugas dari isinya', 'Dari CSV ini, kategori pengeluaran mana yang paling besar?'],
      en: ['Summarize this document and make a task list from it', 'From this CSV, which spending category is the largest?'],
    },
    tips: {
      id: ['PDF hasil pindaian (gambar) tidak punya teks, sehingga belum bisa dibaca.', 'Berkas disimpan di folder files di komputermu sendiri.'],
      en: ['Scanned (image-only) PDFs have no text and can\'t be read yet.', 'Files are stored in the files folder on your own computer.'],
    },
  },
  {
    id: 'skills', ico: '🧩', href: '/skills',
    title: { id: 'Skill', en: 'Skills' },
    short: { id: 'Keahlian siap pakai; pasang dari GitHub atau tulis sendiri.', en: 'Ready-made expertise; install from GitHub or write your own.' },
    what: {
      id: 'Skill adalah instruksi siap pakai yang membuat IDNBot lebih ahli untuk tugas tertentu, misalnya menulis email resmi atau membaca halaman web. Skill dipilih otomatis bila pesanmu memuat kata pemicunya, atau dipanggil langsung dengan /nama-skill.',
      en: 'Skills are ready-made instructions that make IDNBot better at specific tasks, such as writing formal emails or reading web pages. A skill is chosen automatically when your message contains its trigger words, or called directly with /skill-name.',
    },
    steps: {
      id: ['Buka menu Skill → Tambah skill.', 'Tempel tautan GitHub (repositori, folder, atau SKILL.md), lalu klik Ambil — atau tulis sendiri.', 'Periksa pratinjau, lalu klik Pasang skill.', 'Aktifkan, matikan, atau hapus skill kapan saja tanpa restart.'],
      en: ['Open Skills → Add skill.', 'Paste a GitHub link (repository, folder, or SKILL.md), then click Fetch — or write your own.', 'Review the preview, then click Install skill.', 'Enable, disable, or remove skills anytime without restarting.'],
    },
    tips: {
      id: ['Pasang skill hanya dari sumber yang kamu percaya — isinya dibaca sebagai perintah.', 'Skill panjang dibaca bertahap, jadi tetap hemat token.', 'Riwayat pemasangan mencatat semua percobaan, termasuk yang gagal.'],
      en: ['Only install skills from sources you trust — their content is read as instructions.', 'Long skills are read in parts, so they stay token-efficient.', 'The install history records every attempt, including failures.'],
    },
  },
  {
    id: 'tools', ico: '🔧', href: '/tools',
    title: { id: 'Tools', en: 'Tools' },
    short: { id: 'Kemampuan agen (jam, memori, web, berkas) dan pengaturan lanjutan.', en: 'Agent capabilities (time, memory, web, files) and advanced settings.' },
    what: {
      id: 'Tool adalah "tangan" IDNBot: kemampuan yang bisa dipakai saat bekerja, seperti mengetahui jam, menyimpan memori, membaca halaman web atau berkas, dan mengakses GitHub. Tool berlabel "Otomatis" berjalan langsung; tool berlabel "Butuh persetujuan" menunggu izinmu.',
      en: 'Tools are IDNBot\'s "hands": capabilities it uses while working, such as knowing the time, saving memories, reading web pages or files, and accessing GitHub. "Automatic" tools run right away; "Needs approval" tools wait for your OK.',
    },
    steps: {
      id: ['Buka menu Tools untuk melihat semua tool dan statusnya.', 'Aktifkan tool tambahan (mis. Baca halaman web) dengan sakelar.', 'Atur Vault Obsidian, GitHub, dan server MCP di bagian bawah.', 'Pengaturan lanjutan: batas langkah agen, pencarian vektor, evaluasi, dan draf skill.'],
      en: ['Open Tools to see all tools and their status.', 'Enable extra tools (e.g. Read web page) with the switch.', 'Set up the Obsidian vault, GitHub, and MCP servers further down.', 'Advanced settings: agent step limit, vector search, evaluation, and skill drafts.'],
    },
    tips: {
      id: ['Setiap agent bisa dibatasi hanya memakai tool tertentu di menu Agent.'],
      en: ['Each agent can be limited to specific tools in the Agents menu.'],
    },
  },
  {
    id: 'github', ico: '🐙', href: '/tools',
    title: { id: 'GitHub', en: 'GitHub' },
    short: { id: 'Baca issue, PR, dan berkas; buat issue & komentar dengan persetujuan.', en: 'Read issues, PRs, and files; create issues & comments with approval.' },
    what: {
      id: 'IDNBot bisa membaca issue, pull request, dan berkas di repositori GitHub — cocok untuk memantau proyek, meringkas diskusi, atau membaca kode. Membuat issue dan menulis komentar juga bisa, tetapi selalu menunggu persetujuanmu.',
      en: 'IDNBot can read issues, pull requests, and files in GitHub repositories — great for tracking projects, summarizing discussions, or reading code. It can also create issues and write comments, but always waits for your approval.',
    },
    steps: {
      id: ['Buka Tools → GitHub, centang Aktifkan tool GitHub.', 'Untuk repositori privat, buat fine-grained token di GitHub dan tempel di sana.', 'Klik Uji token, lalu Simpan & muat ulang.'],
      en: ['Open Tools → GitHub and tick Enable GitHub tools.', 'For private repositories, create a fine-grained token on GitHub and paste it there.', 'Click Test token, then Save & reload.'],
    },
    examples: {
      id: ['Apa saja issue terbuka di repo pemilik/proyek?', 'Ringkas diskusi di PR nomor 12', 'Buat issue: tombol simpan di halaman agent tidak berfungsi'],
      en: ['What open issues are there in owner/project?', 'Summarize the discussion in PR number 12', 'Create an issue: the save button on the agent page doesn\'t work'],
    },
    tips: {
      id: ['Tanpa token hanya repositori publik, maks 60 permintaan per jam.', 'Beri token izin seminimal mungkin (hanya repositori yang perlu).'],
      en: ['Without a token only public repositories, max 60 requests per hour.', 'Give the token the least permissions possible (only the repositories needed).'],
    },
  },
  {
    id: 'mcp', ico: '🔌', href: '/tools',
    title: { id: 'Server MCP', en: 'MCP servers' },
    short: { id: 'Tambah tool dari server Model Context Protocol.', en: 'Add tools from Model Context Protocol servers.' },
    what: {
      id: 'MCP (Model Context Protocol) adalah standar terbuka untuk menghubungkan AI dengan layanan lain — kalender, basis data, aplikasi kantor, dan banyak lagi. Setiap server MCP yang kamu tambahkan membawa tool-nya sendiri, sehingga kemampuan IDNBot bisa bertambah tanpa menunggu pembaruan.',
      en: 'MCP (Model Context Protocol) is an open standard for connecting AI to other services — calendars, databases, office apps, and more. Each MCP server you add brings its own tools, so IDNBot gains new abilities without waiting for an update.',
    },
    steps: {
      id: ['Buka Tools → Server MCP → Tambah server.', 'Isi nama, alamat endpoint (mis. https://…/mcp), dan token bila diminta.', 'Klik Uji untuk melihat daftar tool-nya, lalu Tambah ke daftar.', 'Klik Simpan server MCP & muat ulang.'],
      en: ['Open Tools → MCP servers → Add server.', 'Enter a name, the endpoint (e.g. https://…/mcp), and a token if required.', 'Click Test to see its tools, then Add to list.', 'Click Save MCP servers & reload.'],
    },
    tips: {
      id: ['Saat ini mendukung transport HTTP (Streamable HTTP).', 'Tool dari server yang tidak ditandai "dipercaya" selalu minta persetujuan.'],
      en: ['Currently supports the HTTP transport (Streamable HTTP).', 'Tools from servers not marked "trusted" always ask for approval.'],
    },
  },
  {
    id: 'models', ico: '🧠', href: '/models',
    title: { id: 'Model AI', en: 'AI Models' },
    short: { id: 'Pilih penyedia dan model per tingkat, lengkap dengan harga.', en: 'Choose providers and models per tier, with prices.' },
    what: {
      id: 'IDNBot bisa memakai model AI dari penyedia mana pun: Claude, OpenRouter, Vikey, OpenAI, Gemini, DeepSeek, Groq, sampai Ollama. Model dikelompokkan per tier — pesan ringan memakai model murah, tugas berat memakai model kuat — dan model kedua di tier yang sama menjadi cadangan bila yang pertama gagal.',
      en: 'IDNBot can use AI models from any provider: Claude, OpenRouter, Vikey, OpenAI, Gemini, DeepSeek, Groq, and Ollama. Models are grouped into tiers — light messages use cheap models, heavy tasks use strong ones — and the second model in a tier is the fallback if the first fails.',
    },
    steps: {
      id: ['Buka Model AI → + Tambah penyedia; isi endpoint dan API key.', 'Klik Ambil daftar model, lalu pilih model yang ingin dipakai.', 'Atur tier (0–4) dan urutan prioritas; harga opsional.', 'Klik Uji pada model, lalu Simpan & terapkan.'],
      en: ['Open AI Models → + Add provider; enter the endpoint and API key.', 'Click Fetch model list, then pick the models to use.', 'Set the tier (0–4) and priority order; prices are optional.', 'Click Test on a model, then Save & apply.'],
    },
    tips: {
      id: ['Tanpa harga, biaya model tidak dihitung dan tidak terkena plafon bulanan.', 'Pratinjau routing menunjukkan model mana yang melayani tiap tier.'],
      en: ['Without a price, the model cost is not counted or capped.', 'The routing preview shows which model serves each tier.'],
    },
  },
  {
    id: 'approvals', ico: '✅', href: '/',
    title: { id: 'Persetujuan', en: 'Approvals' },
    short: { id: 'Tindakan berisiko menunggu izinmu di Beranda atau Telegram.', en: 'Risky actions wait for your OK on Home or Telegram.' },
    what: {
      id: 'Sebelum melakukan hal yang berisiko — membuka internet, mengunduh berkas, menulis ke catatanmu, membuat issue GitHub, atau memakai tool MCP yang belum dipercaya — IDNBot berhenti dan meminta izinmu. Kamu tetap memegang kendali penuh.',
      en: 'Before doing anything risky — going online, downloading files, writing to your notes, creating GitHub issues, or using untrusted MCP tools — IDNBot stops and asks for your permission. You stay fully in control.',
    },
    steps: {
      id: ['Permintaan muncul di Antrean approval (Beranda) dan dikirim ke Telegram.', 'Periksa rinciannya: tool apa, dengan data apa.', 'Klik Setujui/Tolak, atau balas "setuju"/"tolak" di Telegram.'],
      en: ['Requests appear in the Approval queue (Home) and are sent to Telegram.', 'Check the details: which tool, with what data.', 'Click Approve/Reject, or reply "setuju"/"tolak" on Telegram.'],
    },
    tips: {
      id: ['Bosan menyetujui tool yang sama berulang kali? Klik "Setujui selalu" (atau balas "selalu" di Telegram) — atau atur tiap tool di menu Tools: Setujui selalu, Tanya dulu, atau Matikan.', 'Permintaan yang tidak dijawab dalam 24 jam akan kedaluwarsa.'],
      en: ['Tired of approving the same tool again and again? Click "Always approve" (or reply "selalu" in Telegram) — or set each tool in Tools: Always approve, Ask first, or Turn off.', 'Requests not answered within 24 hours expire.'],
    },
  },
  {
    id: 'costs', ico: '💰', href: '/',
    title: { id: 'Biaya & plafon', en: 'Costs & caps' },
    short: { id: 'Biaya setiap jawaban dalam rupiah dan batas bulanan.', en: 'The cost of each answer in rupiah, and monthly limits.' },
    what: {
      id: 'IDNBot menghitung biaya setiap jawaban dalam rupiah berdasarkan jumlah token dan harga model. Plafon bulanan mencegah tagihan membengkak: peringatan dikirim saat mencapai 80%, dan model berbayar berhenti dipakai saat plafon habis.',
      en: 'IDNBot calculates the cost of every answer in rupiah based on tokens and model prices. A monthly cap prevents bill shock: you get an alert at 80%, and paid models stop being used when the cap runs out.',
    },
    steps: {
      id: ['Atur plafon bulanan di Pengaturan (langkah 4).', 'Di Beranda → Pemakaian token, pilih rentang (Hari ini, 7 hari, 30 hari, Bulan ini, Bulan lalu, atau tanggal sendiri).', 'Lihat grafik harian (biaya, token, atau permintaan); klik batang untuk rincian hari itu.', 'Kelompokkan tabel per tanggal, model, agent, atau penyedia untuk tahu ke mana biaya terpakai.', 'Atur plafon khusus per agent di menu Agent bila perlu.'],
      en: ['Set the monthly cap in Settings (step 4).', 'On Home → Token usage, pick a range (Today, 7 days, 30 days, This month, Last month, or custom dates).', 'View the daily chart (cost, tokens, or requests); click a bar for that day in detail.', 'Group the table by date, model, agent, or provider to see where the money goes.', 'Set a per-agent cap in the Agents menu if needed.'],
    },
    tips: {
      id: ['Isi harga model di menu Model AI agar biayanya ikut dihitung.', 'Routing per tier membuat pesan ringan tetap murah.'],
      en: ['Fill in model prices in AI Models so their cost is counted.', 'Tier routing keeps light messages cheap.'],
    },
  },
  {
    id: 'schedules', ico: '⏰', href: '/',
    title: { id: 'Jadwal', en: 'Schedules' },
    short: { id: 'Perintah otomatis — tulis waktunya dengan kalimat biasa.', en: 'Automatic prompts — write the time in plain words.' },
    what: {
      id: 'Jadwal menjalankan perintah secara otomatis pada waktu tertentu — misalnya ringkasan pagi setiap hari, pengingat mingguan, atau laporan bulanan — dan hasilnya dikirim ke Telegram.',
      en: 'Schedules run prompts automatically at set times — such as a daily morning briefing, a weekly reminder, or a monthly report — and send the result to Telegram.',
    },
    steps: {
      id: ['Di Beranda, bagian Jadwal, tulis kapan jadwal berjalan dengan kalimat biasa — pratinjaunya langsung muncul.', 'Tulis perintah untuk agen, lalu klik Tambah.', 'Matikan sementara dengan sakelar, atau hapus jadwal yang tidak diperlukan.', 'Bisa juga lewat chat: "ingatkan saya setiap Jumat jam 4 sore untuk …".'],
      en: ['On Home, in the Schedules section, write when it should run in plain words — a preview appears right away.', 'Write the prompt for the agent, then click Add.', 'Pause it with the switch, or delete schedules you no longer need.', 'Or just ask in chat: "remind me every Friday at 4 pm to …".'],
    },
    examples: {
      id: ['setiap hari kerja jam 6 pagi', 'tiap Senin dan Kamis pukul 08.30', 'tanggal 1 setiap bulan jam 8', 'setiap 2 jam'],
      en: ['weekdays at 6 am', 'every Monday and Thursday at 8:30', 'on the 1st every month at 8', 'every 2 hours'],
    },
    tips: {
      id: ['Waktu jadwal mengikuti zona waktu yang tampil di kartu Jadwal (bawaan WIB bila komputer memakai UTC; ubah dengan IDNBOT_TZ).', 'Permintaan persetujuan dari jadwal tetap dikirim ke Telegram.'],
      en: ['Times follow the time zone shown on the Schedules card (WIB by default when the computer uses UTC; change it with IDNBOT_TZ).', 'Approval requests from schedules are still sent to Telegram.'],
    },
  },
  {
    id: 'eval', ico: '📈', href: '/tools',
    title: { id: 'Evaluasi & perbaikan diri', en: 'Evaluation & self-improvement' },
    short: { id: 'Uji kualitas berkala dan draf skill yang kamu setujui.', en: 'Periodic quality tests and skill drafts you approve.' },
    what: {
      id: 'IDNBot bisa menguji kualitas jawabannya sendiri secara terjadwal dan mengusulkan perbaikan. Ia juga bisa mengenali permintaan yang sering kamu ulang, lalu menyusun draf skill baru. Semua usulan baru berlaku setelah kamu setujui.',
      en: 'IDNBot can test its own answer quality on a schedule and propose improvements. It can also spot requests you repeat often and draft new skills for them. Every proposal only takes effect after you approve it.',
    },
    steps: {
      id: ['Buka Tools → Pengaturan lanjutan.', 'Pilih jadwal Evaluasi berkala dan Draf skill otomatis.', 'Pilih tier model penyusun draf (tier 1 paling hemat).', 'Setujui atau tolak usulan yang dikirim ke Telegram.'],
      en: ['Open Tools → Advanced settings.', 'Choose schedules for Periodic evaluation and Automatic skill drafts.', 'Pick the drafting model tier (tier 1 is cheapest).', 'Approve or reject proposals sent to Telegram.'],
    },
    tips: {
      id: ['Fitur ini memakai sedikit biaya model; matikan bila tidak diperlukan.'],
      en: ['This uses a little model cost; turn it off if you don\'t need it.'],
    },
  },
  {
    id: 'webhooks', ico: '🔔', href: '/tools#webhook-card',
    title: { id: 'Webhook', en: 'Webhooks' },
    short: { id: 'Layanan lain bisa menyuruh agent bekerja lewat URL rahasia.', en: 'Other services can put an agent to work via a secret URL.' },
    what: {
      id: 'Webhook adalah URL rahasia. Setiap kali layanan lain — formulir, skrip, Home Assistant, Zapier, GitHub — mengirim data ke URL itu, agent yang kamu pilih mengerjakan instruksimu atas data tersebut, lalu mengirim hasilnya ke Telegram. Isi kiriman selalu diperlakukan sebagai data, bukan perintah.',
      en: 'A webhook is a secret URL. Whenever another service — a form, script, Home Assistant, Zapier, GitHub — sends data to it, the agent you chose carries out your instructions on that data and sends the result to Telegram. The payload is always treated as data, never as commands.',
    },
    steps: {
      id: ['Buka Tools → Webhook, isi nama, pilih agent, dan tulis instruksinya.', 'Klik Buat webhook lalu salin URL-nya (hanya ditampilkan sekali).', 'Tempel URL itu di layanan pengirim (metode POST, isi JSON atau teks).', 'Tambahkan ?wait=1 bila pengirim perlu jawaban langsung.'],
      en: ['Open Tools → Webhooks, enter a name, choose an agent, and write the instructions.', 'Click Create webhook and copy the URL (shown only once).', 'Paste the URL into the sending service (POST, JSON or text body).', 'Add ?wait=1 if the sender needs the answer directly.'],
    },
    examples: {
      id: ['Ringkas pesan formulir kontak dan beri saran balasan', 'Jelaskan isu GitHub baru dalam bahasa sederhana', 'Beri tahu saya bila sensor suhu melapor di atas batas'],
      en: ['Summarize contact form messages and suggest a reply', 'Explain new GitHub issues in plain language', 'Alert me when a temperature sensor reports above the limit'],
    },
    tips: {
      id: ['URL bocor? Klik Ganti URL — URL lama langsung mati.', 'Maks 30 panggilan per jam per webhook; isi maks 64 KB.', 'IDNBot hanya mendengarkan di komputer ini; untuk dipanggil dari internet perlu reverse proxy atau terowongan.'],
      en: ['URL leaked? Click New URL — the old one dies immediately.', 'Max 30 calls per hour per webhook; body max 64 KB.', 'IDNBot only listens on this computer; calling from the internet needs a reverse proxy or tunnel.'],
    },
  },
  {
    id: 'language', ico: '🌐', href: '',
    title: { id: 'Dua bahasa', en: 'Two languages' },
    short: { id: 'Dashboard dalam Bahasa Indonesia atau Inggris.', en: 'Dashboard in Indonesian or English.' },
    what: {
      id: 'Seluruh dashboard tersedia dalam Bahasa Indonesia dan Inggris. IDNBot sendiri membalas dalam bahasa yang kamu pakai saat menulis pesan.',
      en: 'The whole dashboard is available in Indonesian and English. IDNBot itself replies in the language you write your message in.',
    },
    steps: {
      id: ['Klik tombol 🇬🇧 EN / 🇮🇩 ID di kiri bawah, di sebelah tombol tema.', 'Pilihan bahasa diingat di browser ini.'],
      en: ['Click the 🇬🇧 EN / 🇮🇩 ID button at the bottom left, next to the theme button.', 'Your choice is remembered in this browser.'],
    },
    tips: {
      id: ['Isi chat, memori, dan catatan tidak diterjemahkan.'],
      en: ['Chat, memory, and note content are not translated.'],
    },
  },
  {
    id: 'system', ico: '🖥️', href: '/system',
    title: { id: 'Pemantauan sistem 24/7', en: '24/7 system monitoring' },
    short: { id: 'CPU, RAM, disk, suhu, dan kesehatan IDNBot — dengan riwayat & peringatan.', en: 'CPU, RAM, disk, temperature, and IDNBot health — with history & alerts.' },
    what: {
      id: 'Menu Sistem menunjukkan kondisi komputer tempat IDNBot berjalan: CPU, RAM, disk, suhu prosesor (di Linux/STB), dan berapa banyak yang dipakai IDNBot sendiri. IDNBot mengukur setiap menit dan menyimpan riwayatnya 30 hari, sehingga kamu bisa melihat pola 24 jam, 7 hari, atau 30 hari. Bila ada masalah, kabar dikirim ke Telegram — dan sekali lagi saat pulih.',
      en: 'The System menu shows the computer IDNBot runs on: CPU, RAM, disk, CPU temperature (on Linux/set-top boxes), and how much IDNBot itself uses. IDNBot measures every minute and keeps 30 days of history, so you can see patterns over 24 hours, 7 days, or 30 days. If something goes wrong you get a Telegram message — and another when it recovers.',
    },
    steps: {
      id: ['Buka menu Sistem; halaman diperbarui otomatis tiap 10 detik.', 'Lihat Riwayat: pilih CPU, RAM, Suhu, atau Memori IDNBot, lalu 24 jam / 7 hari / 30 hari.', 'Periksa bagian Pemeriksaan: database, Telegram, vault, server MCP, cadangan, pembaruan.', 'Nyalakan atau matikan Peringatan ke Telegram dengan sakelar.'],
      en: ['Open System; the page refreshes itself every 10 seconds.', 'View History: choose CPU, RAM, Temperature, or IDNBot memory, then 24 hours / 7 days / 30 days.', 'Look at Checks: database, Telegram, vault, MCP servers, backups, updates.', 'Turn Telegram alerts on or off with the switch.'],
    },
    tips: {
      id: ['Peringatan: disk > 90%, RAM > 92% selama 10 menit, CPU > 90% selama 15 menit, suhu > 80°C selama 5 menit.', 'Celah pada grafik berarti IDNBot atau komputernya sedang mati.', 'Pemantauan memakai sangat sedikit sumber daya (sekali ukur per menit).'],
      en: ['Alerts: disk > 90%, RAM > 92% for 10 minutes, CPU > 90% for 15 minutes, temperature > 80°C for 5 minutes.', 'Gaps in the chart mean IDNBot or the computer was off.', 'Monitoring uses very few resources (one measurement per minute).'],
    },
  },
  {
    id: 'backup', ico: '💾', href: '/#data-card',
    title: { id: 'Cadangan & pulihkan', en: 'Backup & restore' },
    short: { id: 'Cadangan harian otomatis; pulihkan atau pindah komputer dengan sekali klik.', en: 'Automatic daily backups; restore or move computers in one click.' },
    what: {
      id: 'Cadangan IDNBot berupa satu berkas .zip berisi database (memori, percakapan, agent, biaya, jadwal), skill buatanmu, dan — bila dipilih — pengaturan beserta kunci API. Cadangan dibuat otomatis setiap hari dan bisa disalin ke Google Drive/OneDrive. Berkas yang sama bisa dipakai untuk memulihkan data atau memindahkan IDNBot ke komputer lain, misalnya STB.',
      en: 'An IDNBot backup is a single .zip file with the database (memories, conversations, agents, costs, schedules), your own skills, and — if chosen — settings with API keys. Backups are made automatically every day and can be copied to Google Drive/OneDrive. The same file can restore your data or move IDNBot to another computer, such as a set-top box.',
    },
    steps: {
      id: ['Beranda → Data & cadangan → Buat cadangan sekarang (centang "Sertakan pengaturan" untuk pindah komputer).', 'Untuk memulihkan: klik Pulihkan pada cadangan di daftar, atau Unggah cadangan… dari komputer lain.', 'Periksa ringkasan isinya (jumlah memori, pesan, agent), lalu klik Pulihkan sekarang.', 'Atur cadangan otomatis dan folder salinan di bagian "Cadangan otomatis".'],
      en: ['Home → Data & backups → Back up now (tick "Include settings" to move computers).', 'To restore: click Restore on a backup in the list, or Upload backup… from another computer.', 'Check the summary (number of memories, messages, agents), then click Restore now.', 'Set up automatic backups and a copy folder under "Automatic backups".'],
    },
    tips: {
      id: ['Sebelum memulihkan, IDNBot selalu membuat cadangan "Pengaman" dari keadaan sekarang — jadi pemulihan bisa dibatalkan.', 'Cadangan yang berisi pengaturan memuat kunci API: simpan di tempat aman.', 'Cadangan dari IDNBot versi lebih baru ditolak — perbarui IDNBot dulu.'],
      en: ['Before restoring, IDNBot always creates a "Safety" backup of the current state — so a restore can be undone.', 'Backups with settings contain API keys: keep them somewhere safe.', 'Backups from a newer IDNBot version are rejected — update IDNBot first.'],
    },
  },
  {
    id: 'update', ico: '🔄', href: '/about#update-card',
    title: { id: 'Pembaruan otomatis', en: 'Automatic updates' },
    short: { id: 'Versi baru dipasang dengan satu klik — tanpa terminal.', en: 'New versions install with one click — no terminal.' },
    what: {
      id: 'IDNBot memeriksa rilis baru di GitHub setiap 6 jam dan mengabarimu lewat Telegram. Dengan satu klik, IDNBot mengunduh program baru, memastikan berkasnya utuh (checksum SHA-256), menggantinya, lalu menyala ulang sendiri. Data, memori, dan pengaturan tidak berubah.',
      en: 'IDNBot checks GitHub for new releases every 6 hours and lets you know on Telegram. With one click it downloads the new program, verifies it (SHA-256 checksum), swaps it in, and restarts itself. Your data, memory, and settings stay as they are.',
    },
    steps: {
      id: ['Buka Tentang IDNBot → kartu Pembaruan (atau klik tautan 🆕 di kiri bawah).', 'Baca catatan perubahannya.', 'Klik Perbarui sekarang dan tunggu ±10–30 detik — halaman memuat ulang sendiri.'],
      en: ['Open About IDNBot → the Updates card (or click the 🆕 link at the bottom left).', 'Read the release notes.', 'Click Update now and wait ±10–30 seconds — the page reloads by itself.'],
    },
    tips: {
      id: ['Bila repositori IDNBot dibuat privat, isi token GitHub (izin Contents: Read) di menu Tools → GitHub.', 'Unduhan yang checksum-nya tidak cocok selalu ditolak — program lama tetap dipakai.', 'Program lama disimpan sementara sebagai .old dan dihapus otomatis saat start berikutnya.'],
      en: ['If the IDNBot repository is made private, add a GitHub token (Contents: Read) in Tools → GitHub.', 'Downloads with a mismatching checksum are always rejected — the old program keeps running.', 'The old program is kept briefly as .old and removed automatically on the next start.'],
    },
  },
  {
    id: 'install', ico: '📲', href: '',
    title: { id: 'Pasang di HP', en: 'Install on your phone' },
    short: { id: 'Dashboard jadi ikon aplikasi di layar utama HP atau laptop.', en: 'The dashboard as an app icon on your phone or laptop home screen.' },
    what: {
      id: 'Dashboard IDNBot bisa dipasang seperti aplikasi: ikonnya muncul di layar utama, terbuka dalam jendela sendiri tanpa bilah alamat, dan punya pintasan ke Chat dan Sistem. Tidak perlu toko aplikasi dan tidak memakan ruang — isinya tetap diambil langsung dari IDNBot. Bila IDNBot tidak terjangkau, muncul halaman pemberitahuan yang jelas.',
      en: 'The IDNBot dashboard can be installed like an app: its icon sits on your home screen, it opens in its own window without an address bar, and it has shortcuts to Chat and System. No app store, no storage used — content still comes straight from IDNBot. If IDNBot can\'t be reached, a clear notice is shown.',
    },
    steps: {
      id: ['Android (Chrome): buka dashboard → menu ⋮ → "Instal aplikasi" atau "Tambahkan ke layar utama". Di laptop, tombol 📲 Pasang aplikasi muncul di kiri bawah bila tersedia.', 'iPhone/iPad (Safari): buka dashboard → tombol Bagikan → "Tambah ke Layar Utama".', 'Masuk sekali dengan kode Telegram dan centang "Ingat saya" agar tidak perlu masuk lagi.'],
      en: ['Android (Chrome): open the dashboard → ⋮ menu → "Install app" or "Add to Home screen". On a laptop, a 📲 Install app button appears at the bottom left when available.', 'iPhone/iPad (Safari): open the dashboard → Share → "Add to Home Screen".', 'Sign in once with a Telegram code and tick "Remember me" so you don\'t have to sign in again.'],
    },
    tips: {
      id: ['Pemasangan penuh (jendela sendiri) butuh alamat HTTPS atau localhost. Lewat alamat jaringan rumah (http://192.168.…), Android membuat pintasan biasa; iPhone tetap membuka layar penuh.', 'HP harus berada di jaringan yang sama dengan IDNBot, kecuali kamu menyiapkan akses jarak jauh yang aman.'],
      en: ['A full install (own window) needs an HTTPS or localhost address. Over a home network address (http://192.168.…), Android creates a regular shortcut; iPhone still opens full screen.', 'Your phone must be on the same network as IDNBot, unless you set up secure remote access.'],
    },
  },
  {
    id: 'settings', ico: '⚙️', href: '/setup',
    title: { id: 'Pengaturan', en: 'Settings' },
    short: { id: 'Bot Telegram, pemilik, model utama, plafon biaya, mode ringan.', en: 'Telegram bot, owner, main model, cost cap, light mode.' },
    what: {
      id: 'Pengaturan adalah tempat mengatur hal dasar IDNBot: bot Telegram dan pemiliknya, penyedia model AI utama, plafon biaya bulanan, dan mode ringan. Semua diatur dari browser — tanpa menyunting berkas.',
      en: 'Settings is where you configure IDNBot\'s basics: the Telegram bot and its owner, the main AI provider, the monthly cost cap, and light mode. Everything is done from the browser — no file editing.',
    },
    steps: {
      id: ['Buka menu Pengaturan dan masuk dengan token dashboard.', 'Ubah bagian yang diperlukan; kolom rahasia yang dikosongkan tetap memakai nilai lama.', 'Klik Simpan — IDNBot memuat ulang dirinya sendiri.'],
      en: ['Open Settings and sign in with the dashboard token.', 'Change what you need; secret fields left empty keep their old value.', 'Click Save — IDNBot reloads itself.'],
    },
    tips: {
      id: ['Mode ringan (tanpa model lokal) disarankan untuk laptop, STB, dan VPS kecil.', 'Simpan token dashboard di pengelola kata sandi.'],
      en: ['Light mode (no local model) is recommended for laptops, set-top boxes, and small VPSs.', 'Keep the dashboard token in a password manager.'],
    },
  },
];
