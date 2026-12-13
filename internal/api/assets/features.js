// IDNBot — penjelasan rinci setiap fitur (dua bahasa) untuk halaman Tentang.
// Teks ditulis langsung per bahasa, sehingga tidak melewati penerjemah otomatis.
window.IDN_FEATURES = [
  {
    id: 'chat', cat: 'work', ico: '💬', href: '/chat',
    title: { id: 'Chat', en: 'Chat' },
    short: { id: 'Mengobrol dari browser; panggil agent dengan @nama; grup chat dengan pemimpin.', en: 'Chat from the browser; call agents with @name; group chats with a lead.' },
    what: {
      id: 'Halaman Chat adalah tempat mengobrol dengan IDNBot langsung dari browser, tanpa membuka Telegram. Di sisi kiri ada daftar percakapan; setiap percakapan bisa dengan satu agent atau sebuah grup berisi beberapa agent. Jawaban ditampilkan rapi (tebal, miring, daftar, tabel, kode).',
      en: 'The Chat page lets you talk to IDNBot straight from the browser, without opening Telegram. The left side lists your conversations; each one is with a single agent or a group of several agents. Answers are nicely formatted (bold, italics, lists, tables, code).',
    },
    steps: {
      id: ['Klik "+ Chat baru", lalu pilih agent yang ingin diajak bicara.', 'Tulis pesan dan tekan Enter (Shift+Enter untuk baris baru).', 'Ketik @nama-agent di tengah pesan untuk memanggil agent lain di percakapan yang sama.', 'Pilih "Grup baru" untuk membuat diskusi beberapa agent sekaligus. Pilih Pemimpin bila ingin satu agent yang menjawab dan membagi kerja ke anggota.', 'Pakai tombol 📎 untuk melampirkan PDF/TXT/MD/CSV.'],
      en: ['Click "+ New chat", then choose the agent to talk to.', 'Type a message and press Enter (Shift+Enter for a new line).', 'Type @agent-name in a message to call another agent into the same conversation.', 'Choose "New group" to let several agents discuss together. Pick a Lead if you want one agent to answer and split the work among the members.', 'Use the 📎 button to attach a PDF/TXT/MD/CSV file.'],
    },
    examples: {
      id: ['ingat: saya lebih suka jawaban singkat dalam bentuk poin', '@penulis buatkan caption Instagram untuk promo akhir pekan', 'Ringkas berkas yang saya lampirkan dalam 5 poin'],
      en: ['remember: I prefer short answers in bullet points', '@writer make an Instagram caption for a weekend promo', 'Summarize the attached file in 5 points'],
    },
    tips: {
      id: ['Percakapan dari Telegram juga tampil di sini, tetapi hanya bisa dibaca.', 'Awali pesan dengan "ingat:" untuk langsung menyimpan memori.', 'Di grup berpemimpin, @nama langsung ke anggota itu dan @semua memanggil semua anggota.', 'Bila agent menyerahkan percakapan, Chat menandai "🤝 Percakapan diserahkan ke …" dan pesan berikutnya dijawab agent itu. Mulai chat baru untuk kembali ke IDNBot.', 'Balasan dari agent yang bekerja di latar (✉️) masuk sendiri ke percakapan yang sedang dibuka.'],
      en: ['Telegram conversations also appear here, but are read-only.', 'Start a message with "ingat:" (remember) to save a memory right away.', 'In a group with a lead, @name goes straight to that member and @semua (@everyone) calls all members.', 'When an agent hands the conversation over, Chat shows "🤝 Conversation handed to …" and that agent answers your next messages. Start a new chat to go back to IDNBot.', 'Replies from agents working in the background (✉️) appear in the open conversation by themselves.'],
    },
    how: { id: ["Setiap pesan menjadi tugas: IDNBot memilih tingkat model (tier) sesuai kesulitan, memasukkan memori & catatan relevan, lalu boleh memanggil tool beberapa langkah sebelum menjawab.", "Riwayat yang dikirim ke model dibatasi 10 pesan terakhir; yang lebih lama diwakili ringkasan otomatis agar hemat token.", "Di grup tanpa pemimpin, setiap agent menjawab bergiliran dan melihat jawaban agent lain. Dengan pemimpin, hanya pemimpin yang menjawab lalu membagi kerja ke anggota bila perlu — lebih hemat."], en: ["Each message becomes a task: IDNBot picks a model tier by difficulty, adds relevant memories & notes, and may call tools over several steps before answering.", "History sent to the model is limited to the last 10 messages; older ones are represented by an automatic summary to save tokens.", "In groups without a lead, each agent answers in turn and sees the others' answers. With a lead, only the lead answers and splits work among members when needed — cheaper."] },
  },
  {
    id: 'agents', cat: 'work', ico: '🤖', href: '/agents',
    title: { id: 'Tim agent', en: 'Agent team' },
    short: { id: 'Agent dengan peran, model, skill, tool, memori, dan anggaran sendiri — bisa bekerja sebagai tim.', en: 'Agents with their own role, model, skills, tools, memory, and budget — able to work as a team.' },
    what: {
      id: 'Agent adalah "anggota tim" IDNBot dengan keahlian masing-masing — misalnya Penulis, Peneliti, atau Analis. Setiap agent punya instruksi, model AI, skill, tool, cara memakai memori, dan plafon biaya bulanan sendiri, sehingga kamu bisa membagi pekerjaan seperti dalam tim sungguhan.',
      en: 'Agents are IDNBot "team members" with their own expertise — for example Writer, Researcher, or Analyst. Each agent has its own instructions, AI model, skills, tools, memory mode, and monthly budget, so you can split work like a real team.',
    },
    steps: {
      id: ['Buka menu Agent → "Agent baru". Cara tercepat: tulis satu kalimat di kotak "Jelaskan agent yang kamu mau" lalu klik Susun otomatis — atau mulai dari templat.', 'Isi nama, ikon, peran singkat, dan instruksi khusus (gaya bahasa, hal yang boleh/tidak).', 'Pilih model (Otomatis disarankan), skill, dan tool yang boleh dipakai.', 'Atur memori: Bersama, Pribadi, atau Mati — lalu plafon bulanan bila perlu.', 'Simpan, lalu panggil di Chat dengan @nama.', 'Mau langsung satu tim? Klik "🧩 Templat tim" → Pasang tim: agent-agentnya dibuat sekaligus dan grup chat dengan pemimpinnya langsung terbuka.'],
      en: ['Open Agents → "New agent". Fastest: write one sentence in "Describe the agent you want" and click Draft it for me — or start from a template.', 'Fill in name, icon, short role, and custom instructions (tone, dos and don\'ts).', 'Choose the model (Automatic recommended), skills, and allowed tools.', 'Set memory: Shared, Private, or Off — and a monthly cap if needed.', 'Save, then call it in Chat with @name.', 'Want a whole team at once? Click "🧩 Team templates" → Set up team: its agents are created together and a group chat with its lead opens.'],
    },
    tips: {
      id: ['Agent saling membantu: misalnya Penulis otomatis bertanya ke Peneliti bila butuh fakta (tool "Tanya agent lain", maks 3 kali per tugas). Isi peran agent dengan jelas agar mereka tahu siapa ahli apa.', 'Klik "Detail & aktivitas" pada kartu agent untuk melihat status kerjanya, riwayat tugas, biaya 30 hari per model, memori pribadi, dan percakapannya.', 'Salah ubah instruksi atau model? Buka Detail & aktivitas → tab Riwayat: setiap versi agent tersimpan (50 terakhir) dan bisa dipulihkan sekali klik.', 'Memori "Pribadi" cocok untuk agent yang mengurus hal rahasia (mis. data pribadi).', 'Biaya per agent tercatat terpisah, terlihat di kartu agent.', 'Matikan agent yang jarang dipakai agar daftar tetap rapi.', 'Untuk pekerjaan berbagian, minta saja: "bagi ke Peneliti, Analis, dan Penulis lalu gabungkan hasilnya" — mereka bekerja bersamaan. Pantau di Papan tim (di bawah daftar agent).', 'Untuk pekerjaan panjang: "minta Peneliti riset soal …, kabari saya nanti" — IDNBot langsung menjawab, balasannya menyusul (✉️).', 'Simpan atau bagikan agent sebagai berkas: ⬇️ Ekspor .md di pengaturan agent, 📄 Impor dari berkas Markdown saat membuat agent baru.'],
      en: ['Agents help each other: e.g. Writer automatically asks Researcher when it needs facts (the "Ask another agent" tool, up to 3 times per task). Write clear roles so they know who is expert in what.', 'Click "Details & activity" on an agent card to see its working status, task history, 30-day cost per model, private memory, and conversations.', 'Changed an instruction or model by mistake? Open Details & activity → History tab: every agent version is saved (last 50) and can be restored in one click.', '"Private" memory suits agents handling sensitive things (e.g. personal data).', 'Each agent\'s cost is tracked separately and shown on its card.', 'Disable rarely used agents to keep the list tidy.', 'For work with several parts, just ask: "split this between Researcher, Analyst, and Writer, then combine the results" — they work at the same time. Follow it on the Team board (below the agent list).', 'For long jobs: "ask Researcher to look into …, let me know later" — IDNBot answers right away and the reply follows (✉️).', 'Save or share an agent as a file: ⬇️ Export .md in the agent settings, 📄 Import from a Markdown file when creating a new agent.'],
    },
    how: { id: ["Bagian yang dibagikan ke agent lain membawa tujuan besarnya (tujuan misi, perintah jadwal, atau permintaan awal), jadi agent tahu untuk apa bagiannya — kecuali tugas dari webhook, yang isinya data layanan luar.", "Kotak \"Jelaskan agent yang kamu mau\" meminta model menyusun nama, ikon, peran, instruksi, dan mode memori — tidak ada yang tersimpan sebelum kamu klik Simpan.", "Agent bisa meminta bantuan agent lain (tool \"Tanya agent lain\", maks 3 kali per tugas). Agent yang ditanya hanya memakai tool aman, tidak bisa bertanya balik, dan biayanya tercatat atas namanya.", "Kerja tim memakai empat tool: delegate (membagi kerja yang dikerjakan bersamaan, maks 4 bagian per panggilan dan 8 per tugas), message_agent (pesan tanpa menunggu, maks 3 per tugas), handoff (menyerahkan percakapan), dan ask_agent. Agent penerima hanya memakai tool aman dan tidak bisa membagi lagi.", "Jumlah agent yang bekerja bersamaan dibatasi IDNBOT_TEAM_PARALLEL (bawaan 3) agar tetap ringan di STB.", "Daftar tool & skill per agent membatasi apa yang boleh ia lakukan; plafon bulanan agent berlaku di samping plafon IDNBot."], en: ["Work handed to another agent carries the big goal (the mission goal, the schedule prompt, or the original request), so the agent knows what its part is for — except webhook tasks, whose content is data from an outside service.", "The \"Describe the agent you want\" box asks the model to draft the name, icon, role, instructions, and memory mode — nothing is saved until you click Save.", "Agents can ask other agents for help (\"Ask another agent\" tool, max 3 times per task). The agent asked only uses safe tools, can't ask back, and its cost is recorded under its own name.", "Teamwork uses four tools: delegate (split work done at the same time, max 4 parts per call and 8 per task), message_agent (messages without waiting, max 3 per task), handoff (hand the conversation over), and ask_agent. Receiving agents only use safe tools and can't split work further.", "The number of agents working at once is limited by IDNBOT_TEAM_PARALLEL (default 3) to stay light on an STB.", "Per-agent tool & skill lists limit what it may do; the agent's monthly cap applies on top of IDNBot's cap."] },
  },
  {
    id: 'missions', cat: 'work', ico: '🎯', href: '/missions',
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
    how: { id: ["Langkah 1: model menyusun 1–7 langkah. Langkah 2: setiap langkah dikerjakan sebagai tugas agent biasa dan menerima hasil langkah sebelumnya. Langkah 3: laporan akhir dirangkum dari semua hasil.", "Biaya dihitung per misi (perencanaan + semua langkah + laporan) dan misi berhenti sendiri di batasnya; maks 2 misi berjalan bersamaan.", "Misi tidak bisa memulai misi lain; bila IDNBot mati di tengah jalan, misi terjeda dan bisa dilanjutkan dari langkah terakhir."], en: ["Step 1: the model plans 1–7 steps. Step 2: each step runs as a normal agent task and receives the previous results. Step 3: a final report summarizes everything.", "Cost is counted per mission (planning + all steps + report) and the mission stops itself at its limit; max 2 missions run at once.", "A mission can't start another mission; if IDNBot stops midway, the mission pauses and can resume from its last step."] },
  },
  {
    id: 'telegram', cat: 'tools', ico: '✈️', href: '/setup',
    title: { id: 'Telegram', en: 'Telegram' },
    short: { id: 'Chat, pesan suara, foto, persetujuan, laporan, dan peringatan langsung ke HP.', en: 'Chat, voice messages, photos, approvals, reports, and alerts straight to your phone.' },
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
    how: { id: ['Pesan suara diubah ke teks lewat Whisper di Groq (ada kuota gratis) atau OpenAI — dipilih otomatis dari menu Model AI; transkripnya dikirim balik dulu agar kamu tahu IDNBot mendengar dengan benar. Voice note pendek (≤ 1 menit) = perintah; pesan suara yang diteruskan, berkas audio, atau rekaman panjang hanya ditranskrip lalu IDNBot bertanya mau diapakan; caption = perintah atas transkripnya. Maks 10 menit.', "Hanya pemilik dan ID yang diizinkan yang bisa mengobrol; pesan lain diabaikan.", "Balas setuju / selalu / tolak untuk permintaan izin. Kode masuk dashboard, laporan misi, hasil webhook, peringatan biaya & sistem juga datang lewat sini."], en: ['Voice messages are transcribed via Whisper on Groq (free quota) or OpenAI — picked automatically from AI Models; the transcript is sent back first so you know IDNBot heard you right. Short voice notes (≤ 1 minute) are commands; forwarded voice messages, audio files, or long recordings are only transcribed and IDNBot asks what to do; a caption is the command for its transcript. Max 10 minutes.', "Only the owner and allowed IDs can chat; other messages are ignored.", "Reply setuju / selalu / tolak to approval requests. Dashboard sign-in codes, mission reports, webhook results, cost & system alerts also arrive here."] },
  },
  {
    id: 'memory', cat: 'memory', ico: '🗂️', href: '/memory',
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
    how: { id: ["Setiap pesan, 5 memori paling relevan (kata kunci, atau makna bila vektor aktif) ditambah profil orang yang namanya disebut ikut dikirim ke model.", "Perapian malam (02.30) hanya MENGGABUNGKAN yang dobel dan memperbarui profil orang — tidak pernah menghapus memori karena dianggap usang. Setiap penggabungan tercatat di audit.", "Memori \"Pribadi\" milik agent tertentu tidak terlihat agent lain."], en: ["Each message, the 5 most relevant memories (keywords, or meaning when vectors are on) plus profiles of people mentioned by name are sent to the model.", "The nightly tidy-up (02:30) only MERGES duplicates and updates people profiles — it never deletes memories as outdated. Every merge is audited.", "\"Private\" memories of an agent are invisible to other agents."] },
  },
  {
    id: 'recall', cat: 'memory', ico: '🔎', href: '/chat',
    title: { id: 'Ingatan percakapan', en: 'Conversation recall' },
    short: { id: 'Cari semua obrolan lama; percakapan panjang diringkas otomatis.', en: 'Search all past chats; long conversations are summarized automatically.' },
    what: {
      id: 'IDNBot tidak melupakan obrolan lama. Kotak "Cari di semua percakapan" di halaman Chat menemukan pesan dari dashboard maupun Telegram, dan agent bisa mencarinya sendiri saat kamu bertanya "apa yang kita bahas minggu lalu soal …?". Percakapan yang panjang diringkas otomatis, sehingga konteks lama tetap terbawa tanpa membuat biaya membengkak.',
      en: 'IDNBot doesn\'t forget old chats. The "Search all conversations" box on the Chat page finds messages from the dashboard and Telegram, and agents can search on their own when you ask "what did we discuss last week about …?". Long conversations are summarized automatically, so old context carries over without inflating cost.',
    },
    steps: {
      id: ['Buka Chat, ketik kata kunci di kotak cari di atas daftar percakapan.', 'Klik hasil untuk membuka percakapannya — kata yang cocok disorot.', 'Atau tanyakan langsung di chat; agent memakai tool "Cari obrolan lama".'],
      en: ['Open Chat and type a keyword in the search box above the conversation list.', 'Click a result to open that conversation — matching words are highlighted.', 'Or just ask in chat; the agent uses the "Search old chats" tool.'],
    },
    examples: {
      id: ['apa yang kita bahas soal rencana liburan bulan lalu?', 'cari obrolan tentang harga sewa'],
      en: ['what did we discuss about the holiday plan last month?', 'find the chat about rental prices'],
    },
    how: { id: ["Semua pesan diindeks dengan pencarian teks penuh SQLite (FTS5) di perangkatmu — cepat dan tanpa layanan tambahan.", "Ringkasan dibuat di latar oleh model murah setelah percakapan bertambah panjang, lalu dipakai sebagai pengganti pesan lama."], en: ["All messages are indexed with SQLite full-text search (FTS5) on your device — fast, with no extra service.", "Summaries are made in the background by a cheap model once a conversation grows, then used in place of old messages."] },
  },
  {
    id: 'vault', cat: 'memory', ico: '📒', href: '/tools',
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
    how: { id: ["Catatan diindeks di database IDNBot (judul, alias, tag, [[tautan]], backlink, teks penuh) dan diperbarui otomatis bila berkas berubah.", "Setiap pesan membawa ±3 catatan paling relevan beserta catatan yang terhubung (maks ±2.500 karakter) — vault tidak pernah dikirim utuh.", "Menulis ke vault hanya di folder IDNBot dan selalu minta persetujuan."], en: ["Notes are indexed in IDNBot's database (title, aliases, tags, [[links]], backlinks, full text) and refreshed automatically when files change.", "Each message brings about 3 most relevant notes plus linked notes (max ~2,500 characters) — the vault is never sent whole.", "Writing to the vault only happens in the IDNBot folder and always asks for approval."] },
  },
  {
    id: 'files', cat: 'work', ico: '📎', href: '/chat',
    title: { id: 'Berkas, PDF & foto', en: 'Files, PDF & photos' },
    short: { id: 'Baca PDF, TXT, MD, CSV — dan lihat foto (struk, dokumen, papan tulis).', en: 'Read PDF, TXT, MD, CSV — and see photos (receipts, documents, whiteboards).' },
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
    how: { id: ['PDF hasil pindaian (tanpa teks) dikenali otomatis saat disimpan dan dikirim langsung ke model yang bisa membaca PDF (Claude, GPT-4o/4.1, Gemini lewat OpenRouter) — tanpa OCR berat di perangkatmu.', 'Foto dari Telegram (atau gambar JPG/PNG/WebP lewat 📎) dikirim langsung ke model yang bisa melihat gambar — mis. Claude, GPT-4o/4.1, Gemini, Qwen-VL, Llama 3.2 Vision, atau Ollama gemma3/qwen2.5vl.', 'Gambar hanya dikirim untuk pesan yang sedang dijawab (riwayat lama tidak dikirim ulang) — hemat token. Bila model tidak bisa membaca gambar, IDNBot mencoba lagi tanpa gambar dan memberi tahu cara menggantinya.', "Teks diambil dari PDF/TXT/MD/CSV di komputermu sendiri; hanya potongan yang relevan yang dikirim ke model.", "Mengunduh PDF dari internet selalu minta persetujuan (atau atur Setujui selalu di Tools)."], en: ['Scanned (image-only) PDFs are detected on save and sent straight to models that can read PDFs (Claude, GPT-4o/4.1, Gemini via OpenRouter) — no heavy OCR on your device.', 'Telegram photos (or JPG/PNG/WebP images via 📎) go straight to models that can see images — e.g. Claude, GPT-4o/4.1, Gemini, Qwen-VL, Llama 3.2 Vision, or Ollama gemma3/qwen2.5vl.', 'Images are only sent for the message being answered (old history isn\'t re-sent) — saving tokens. If the model can\'t read images, IDNBot retries without them and explains how to switch.', "Text is extracted from PDF/TXT/MD/CSV on your own computer; only the relevant parts go to the model.", "Downloading a PDF from the internet always asks for approval (or set Always approve in Tools)."] },
  },
  {
    id: 'skills', cat: 'work', ico: '🧩', href: '/skills',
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
      id: ['Pasang skill hanya dari sumber yang kamu percaya — isinya dibaca sebagai perintah.', 'Skill panjang dibaca bertahap, jadi tetap hemat token.', 'Riwayat pemasangan mencatat semua percobaan, termasuk yang gagal.', 'IDNBot juga belajar sendiri: setelah tugas yang tidak sepele, pelajarannya menjadi skill baru atau perbaikan skill (lihat bagian Pelajaran & usulan skill). Atur di Tools → Lanjutan.'],
      en: ['Only install skills from sources you trust — their content is read as instructions.', 'Long skills are read in parts, so they stay token-efficient.', 'The install history records every attempt, including failures.', 'IDNBot also learns on its own: after non-trivial tasks, the lesson becomes a new skill or a skill improvement (see Lessons & skill proposals). Configure it in Tools → Advanced.'],
    },
    how: { id: ["Skill adalah berkas SKILL.md: IDNBot memilihnya bila pesanmu memuat kata pemicu, lalu memuat instruksinya sebelum menjawab.", "Skill bisa membatasi tool yang boleh dipakai saat ia aktif."], en: ["A skill is a SKILL.md file: IDNBot picks it when your message contains a trigger word and loads its instructions before answering.", "A skill can restrict which tools may be used while it is active."] },
  },
  {
    id: 'tools', cat: 'tools', ico: '🔧', href: '/tools',
    title: { id: 'Tools', en: 'Tools' },
    short: { id: 'Kemampuan agen, aturan persetujuan per tool, webhook, dan pengaturan lanjutan.', en: 'Agent capabilities, per-tool approval rules, webhooks, and advanced settings.' },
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
    how: { id: ["Setiap tool punya tingkat risiko: rendah jalan otomatis, menengah & tinggi minta persetujuan.", "Aturan per tool: Setujui selalu (hanya risiko menengah), Tanya dulu (tool aman yang ingin diawasi), atau Matikan (tidak ditawarkan ke model). Tool risiko tinggi selalu bertanya.", "Setiap pemakaian tool dan setiap persetujuan otomatis tercatat di audit."], en: ["Each tool has a risk level: low runs automatically, medium & high ask for approval.", "Per-tool rules: Always approve (medium risk only), Ask first (safe tools you want to supervise), or Turn off (not offered to the model). High-risk tools always ask.", "Every tool use and every automatic approval is audited."] },
  },
  {
    id: 'websearch', ico: '🔍', href: '/tools', cat: 'tools',
    title: { id: 'Pencarian web', en: 'Web search' },
    short: { id: 'Cari informasi terbaru di internet — tanpa API key.', en: 'Find current information on the internet — no API key needed.' },
    what: {
      id: 'Agent bisa mencari di internet saat jawabannya butuh informasi terbaru: berita, harga, jadwal, dokumentasi. Hasilnya 5 teratas (judul, alamat, cuplikan); untuk membaca isi halaman, agent melanjutkan dengan "Baca halaman web".',
      en: 'Agents can search the internet when an answer needs current information: news, prices, schedules, documentation. They get the top 5 results (title, address, snippet); to read a page, the agent continues with "Read web page".',
    },
    steps: {
      id: ['Langsung tanya di chat, mis. "cari kabar terbaru tentang …".', 'Setujui pencarian pertama — atau atur "Setujui selalu" untuk tool Cari di web di menu Tools.', 'Ganti mesin pencari di Tools → Pengaturan lanjutan → Pencarian web.'],
      en: ['Just ask in chat, e.g. "search for the latest news on …".', 'Approve the first search — or set "Always approve" for the Web search tool in Tools.', 'Change the search engine in Tools → Advanced settings → Web search.'],
    },
    examples: {
      id: ['cari jadwal libur nasional tahun depan', 'cari ulasan terbaru laptop di bawah 8 juta lalu bandingkan'],
      en: ['search next year\'s public holidays', 'search recent reviews of laptops under 8 million and compare them'],
    },
    how: {
      id: ['DuckDuckGo dipakai tanpa API key; Brave dan Tavily memakai key (disimpan terenkripsi); SearXNG untuk server pencari milikmu sendiri.', 'Kata kunci keluar ke mesin pencari, jadi tool ini berisiko menengah (minta izin). Rahasia di dalam pesan tetap disamarkan sebelum sampai ke model.'],
      en: ['DuckDuckGo needs no API key; Brave and Tavily use a key (stored encrypted); SearXNG is for your own search server.', 'Keywords leave to the search engine, so this tool is medium risk (asks permission). Secrets in messages are still masked before reaching the model.'],
    },
  },
  {
    id: 'whatsapp', ico: '💬', href: '/tools#wa-card', cat: 'tools',
    title: { id: 'WhatsApp (resmi)', en: 'WhatsApp (official)' },
    short: { id: 'Mengobrol lewat WhatsApp memakai Cloud API resmi Meta — tanpa aplikasi tambahan.', en: 'Chat via WhatsApp using Meta\'s official Cloud API — no extra app.' },
    what: {
      id: 'Selain Telegram, IDNBot bisa dihubungi lewat WhatsApp memakai jalur resmi Meta (WhatsApp Cloud API). Cukup HTTP: Meta meneruskan pesan ke alamat IDNBot-mu, balasan dikirim balik — tanpa pustaka WhatsApp yang berat. Nomor pertama yang diizinkan adalah pemilik; nomor lain memakai mode tamu.',
      en: 'Besides Telegram, IDNBot can be reached on WhatsApp via Meta\'s official route (WhatsApp Cloud API). Plain HTTP: Meta forwards messages to your IDNBot address, replies go back — no heavy WhatsApp library. The first allowed number is the owner; other numbers use guest mode.',
    },
    steps: {
      id: ['Pastikan IDNBot punya alamat HTTPS publik (mis. domain lewat Cloudflare Tunnel).', 'Di developers.facebook.com: buat aplikasi Business, tambahkan WhatsApp, catat Phone number ID, access token permanen, dan App secret.', 'Isi semuanya di Tools → WhatsApp (resmi) beserta nomor yang diizinkan, lalu simpan.', 'Di Meta → WhatsApp → Configuration: tempel alamat webhook & verify token dari kartu itu, langganan messages.'],
      en: ['Make sure IDNBot has a public HTTPS address (e.g. a domain via Cloudflare Tunnel).', 'On developers.facebook.com: create a Business app, add WhatsApp, note the Phone number ID, a permanent access token, and the App secret.', 'Enter them in Tools → WhatsApp (official) with the allowed numbers, then save.', 'In Meta → WhatsApp → Configuration: paste the webhook address & verify token from that card, subscribe to messages.'],
    },
    tips: {
      id: ['Saat ini pesan teks; foto, suara, dan berkas lewat Telegram.', 'Kabar otomatis (laporan, peringatan, hasil misi) tetap dikirim lewat Telegram.', 'Biaya percakapan mengikuti ketentuan WhatsApp Business dari Meta.'],
      en: ['Text messages for now; photos, voice, and files via Telegram.', 'Automatic notices (reports, alerts, mission results) still go via Telegram.', 'Conversation pricing follows Meta\'s WhatsApp Business terms.'],
    },
    how: {
      id: ['Setiap pesan masuk diperiksa tanda tangannya (HMAC dengan App secret) — pesan palsu yang mengaku dari nomormu ditolak. Pesan yang dikirim ulang oleh Meta tidak diproses dua kali.', 'Token, app secret, dan verify token disimpan terenkripsi seperti rahasia lain.'],
      en: ['Every incoming message\'s signature is checked (HMAC with the App secret) — forged messages claiming to be from your number are rejected. Messages Meta re-sends aren\'t processed twice.', 'The token, app secret, and verify token are stored encrypted like other secrets.'],
    },
  },
  {
    id: 'github', cat: 'tools', ico: '🐙', href: '/tools',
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
      id: ['Agent "Pengembang" (templat di menu Agent) + skill catat-ide-bug: ucapkan "catat ide: …" atau "ada bug: …" — dicatat ke vault IDNBot/Ide & Bug.md, dan dijadikan issue GitHub bila kamu minta.', 'Tanpa token hanya repositori publik, maks 60 permintaan per jam.', 'Beri token izin seminimal mungkin (hanya repositori yang perlu).'],
      en: ['The "Developer" agent (template in Agents) + the catat-ide-bug skill: say "note an idea: …" or "there\'s a bug: …" — it\'s logged to the vault note IDNBot/Ide & Bug.md, and turned into a GitHub issue when you ask.', 'Without a token only public repositories, max 60 requests per hour.', 'Give the token the least permissions possible (only the repositories needed).'],
    },
    how: { id: ["Memakai token GitHub milikmu (disimpan terenkripsi). Membaca langsung jalan; membuat issue dan komentar minta persetujuan.", "Token juga dipakai pembaruan otomatis bila repositori IDNBot dibuat privat."], en: ["Uses your GitHub token (stored encrypted). Reading runs directly; creating issues and comments asks for approval.", "The token is also used by automatic updates if the IDNBot repository is private."] },
  },
  {
    id: 'mcp', cat: 'tools', ico: '🔌', href: '/tools',
    title: { id: 'Server MCP', en: 'MCP servers' },
    short: { id: 'Tambah tool dari server MCP — lewat alamat HTTP atau program lokal (npx/uvx).', en: 'Add tools from MCP servers — via an HTTP address or a local program (npx/uvx).' },
    what: {
      id: 'MCP (Model Context Protocol) adalah standar terbuka untuk menghubungkan AI dengan layanan lain — kalender, basis data, aplikasi kantor, dan banyak lagi. Setiap server MCP yang kamu tambahkan membawa tool-nya sendiri, sehingga kemampuan IDNBot bisa bertambah tanpa menunggu pembaruan.',
      en: 'MCP (Model Context Protocol) is an open standard for connecting AI to other services — calendars, databases, office apps, and more. Each MCP server you add brings its own tools, so IDNBot gains new abilities without waiting for an update.',
    },
    steps: {
      id: ['Buka Tools → Server MCP → Tambah server.', 'Isi nama, alamat endpoint (mis. https://…/mcp), dan token bila diminta.', 'Klik Uji untuk melihat daftar tool-nya, lalu Tambah ke daftar.', 'Klik Simpan server MCP & muat ulang.'],
      en: ['Open Tools → MCP servers → Add server.', 'Enter a name, the endpoint (e.g. https://…/mcp), and a token if required.', 'Click Test to see its tools, then Add to list.', 'Click Save MCP servers & reload.'],
    },
    tips: {
      id: ['Kalender & email: tambahkan server MCP Google Calendar/Gmail/Outlook/CalDAV (alamat HTTP dari layanan, atau perintah npx/uvx) — lalu Setujui selalu untuk tool baca saja; kirim email & buat acara tetap Tanya dulu.', 'Saat ini mendukung transport HTTP (Streamable HTTP).', 'Tool dari server yang tidak ditandai "dipercaya" selalu minta persetujuan.'],
      en: ['Calendar & email: add a Google Calendar/Gmail/Outlook/CalDAV MCP server (an HTTP address from a service, or an npx/uvx command) — then Always approve only read tools; keep send-email & create-event on Ask first.', 'Currently supports the HTTP transport (Streamable HTTP).', 'Tools from servers not marked "trusted" always ask for approval.'],
    },
    how: { id: ['Server berupa program (stdio) dijalankan IDNBot sendiri saat dibutuhkan, berhenti bersama IDNBot, dan dinyalakan ulang otomatis bila mati. Di STB, cache npx/uvx disimpan di folder data IDNBot.', "IDNBot tersambung ke server MCP lewat HTTP (Streamable HTTP) dan mendaftarkan setiap tool-nya sebagai tool IDNBot berawalan mcp_.", "Tool server yang tidak ditandai dipercaya berisiko menengah (minta persetujuan) — bisa diubah per tool di daftar Tools."], en: ['Program (stdio) servers are started by IDNBot when needed, stop together with IDNBot, and restart automatically if they crash. On an STB, the npx/uvx cache lives in IDNBot\'s data folder.', "IDNBot connects to MCP servers over HTTP (Streamable HTTP) and registers each of their tools as an IDNBot tool prefixed mcp_.", "Tools from servers not marked trusted are medium risk (ask for approval) — changeable per tool in the Tools list."] },
  },
  {
    id: 'models', cat: 'tools', ico: '🧠', href: '/models',
    title: { id: 'Model AI', en: 'AI Models' },
    short: { id: 'Pilih penyedia dan model per tingkat — termasuk pilihan gratis (Ollama, 🆓).', en: 'Choose providers and models per tier — including free options (Ollama, 🆓).' },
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
    how: { id: ["Tier 0–4: pesan ringan memakai model murah/lokal, tugas berat model kuat; bila gagal atau tool sering salah, IDNBot naik satu tier otomatis (maks tier 3).", "Saat setup, IDNBot mendeteksi Ollama di komputer ini dan menyarankan model yang muat di RAM; penyedia dengan pilihan gratis diberi label 🆓."], en: ["Tiers 0–4: light messages use cheap/local models, heavy tasks strong models; on failure or repeated tool errors IDNBot escalates one tier automatically (max tier 3).", "During setup IDNBot detects Ollama on this computer and suggests a model that fits the RAM; providers with free options are marked 🆓."] },
  },
  {
    id: 'approvals', cat: 'control', ico: '✅', href: '/',
    title: { id: 'Persetujuan', en: 'Approvals' },
    short: { id: 'Tindakan berisiko menunggu izinmu di Beranda (pita Perlu perhatianmu) atau Telegram.', en: 'Risky actions wait for your OK on Home (the Needs your attention bar) or Telegram.' },
    what: {
      id: 'Sebelum melakukan hal yang berisiko — membuka internet, mengunduh berkas, menulis ke catatanmu, membuat issue GitHub, atau memakai tool MCP yang belum dipercaya — IDNBot berhenti dan meminta izinmu. Kamu tetap memegang kendali penuh.',
      en: 'Before doing anything risky — going online, downloading files, writing to your notes, creating GitHub issues, or using untrusted MCP tools — IDNBot stops and asks for your permission. You stay fully in control.',
    },
    steps: {
      id: ['Permintaan muncul di pita Perlu perhatianmu di Beranda dan dikirim ke Telegram.', 'Periksa rinciannya: tool apa, dengan data apa.', 'Klik Setujui/Tolak, atau balas "setuju"/"tolak" di Telegram.'],
      en: ['Requests appear in the Needs your attention bar on Home and are sent to Telegram.', 'Check the details: which tool, with what data.', 'Click Approve/Reject, or reply "setuju"/"tolak" on Telegram.'],
    },
    tips: {
      id: ['Bosan menyetujui tool yang sama berulang kali? Klik "Setujui selalu" (atau balas "selalu" di Telegram) — atau atur tiap tool di menu Tools: Setujui selalu, Tanya dulu, atau Matikan.', 'Permintaan yang tidak dijawab dalam 24 jam akan kedaluwarsa.'],
      en: ['Tired of approving the same tool again and again? Click "Always approve" (or reply "selalu" in Telegram) — or set each tool in Tools: Always approve, Ask first, or Turn off.', 'Requests not answered within 24 hours expire.'],
    },
    how: { id: ["Tugas yang butuh izin berhenti dan menyimpan seluruh percakapannya; setelah kamu setujui, ia lanjut tepat dari titik itu.", "Permintaan kedaluwarsa setelah 24 jam."], en: ["A task needing approval stops and saves its whole conversation; once approved, it resumes exactly from there.", "Requests expire after 24 hours."] },
  },
  {
    id: 'costs', cat: 'control', ico: '💰', href: '/usage',
    title: { id: 'Biaya & plafon', en: 'Costs & caps' },
    short: { id: 'Biaya setiap jawaban dalam rupiah dan batas bulanan.', en: 'The cost of each answer in rupiah, and monthly limits.' },
    what: {
      id: 'IDNBot menghitung biaya setiap jawaban dalam rupiah berdasarkan jumlah token dan harga model. Plafon bulanan mencegah tagihan membengkak: peringatan dikirim saat mencapai 80%, dan model berbayar berhenti dipakai saat plafon habis.',
      en: 'IDNBot calculates the cost of every answer in rupiah based on tokens and model prices. A monthly cap prevents bill shock: you get an alert at 80%, and paid models stop being used when the cap runs out.',
    },
    steps: {
      id: ['Atur plafon bulanan di Pengaturan (langkah 4).', 'Buka menu Pemakaian, pilih rentang (Hari ini, 7 hari, 30 hari, Bulan ini, Bulan lalu, atau tanggal sendiri).', 'Lihat grafik harian (biaya, token, atau permintaan); klik batang untuk rincian hari itu.', 'Kelompokkan tabel per tanggal, model, agent, atau penyedia untuk tahu ke mana biaya terpakai.', 'Atur plafon khusus per agent di menu Agent bila perlu.'],
      en: ['Set the monthly cap in Settings (step 4).', 'Open Usage, pick a range (Today, 7 days, 30 days, This month, Last month, or custom dates).', 'View the daily chart (cost, tokens, or requests); click a bar for that day in detail.', 'Group the table by date, model, agent, or provider to see where the money goes.', 'Set a per-agent cap in the Agents menu if needed.'],
    },
    tips: {
      id: ['Isi harga model di menu Model AI agar biayanya ikut dihitung.', 'Routing per tier membuat pesan ringan tetap murah.'],
      en: ['Fill in model prices in AI Models so their cost is counted.', 'Tier routing keeps light messages cheap.'],
    },
    how: { id: ["Biaya dihitung dari token × harga model yang kamu isi, dibulatkan ke atas ke rupiah penuh agar plafon tidak terlewati.", "Ada tiga lapis batas: plafon bulanan IDNBot, plafon per agent, dan batas per tugas/misi."], en: ["Cost = tokens × the model price you entered, rounded up to whole rupiah so caps are never exceeded.", "Three layers of limits: IDNBot's monthly cap, per-agent caps, and per-task/mission limits."] },
  },
  {
    id: 'schedules', cat: 'work', ico: '⏰', href: '/missions#sched-card',
    title: { id: 'Jadwal', en: 'Schedules' },
    short: { id: 'Perintah otomatis — tulis waktunya dengan kalimat biasa.', en: 'Automatic prompts — write the time in plain words.' },
    what: {
      id: 'Jadwal menjalankan perintah secara otomatis pada waktu tertentu — misalnya ringkasan pagi setiap hari, pengingat mingguan, atau laporan bulanan — dan hasilnya dikirim ke Telegram.',
      en: 'Schedules run prompts automatically at set times — such as a daily morning briefing, a weekly reminder, or a monthly report — and send the result to Telegram.',
    },
    steps: {
      id: ['Buka Misi → tab Jadwal, tulis kapan jadwal berjalan dengan kalimat biasa — pratinjaunya langsung muncul.', 'Tulis perintah untuk agen, lalu klik Tambah.', 'Matikan sementara dengan sakelar, atau hapus jadwal yang tidak diperlukan.', 'Bisa juga lewat chat: "ingatkan saya setiap Jumat jam 4 sore untuk …".'],
      en: ['Open Missions → Schedules tab, write when it should run in plain words — a preview appears right away.', 'Write the prompt for the agent, then click Add.', 'Pause it with the switch, or delete schedules you no longer need.', 'Or just ask in chat: "remind me every Friday at 4 pm to …".'],
    },
    examples: {
      id: ['setiap hari kerja jam 6 pagi', 'tiap Senin dan Kamis pukul 08.30', 'tanggal 1 setiap bulan jam 8', 'setiap 2 jam'],
      en: ['weekdays at 6 am', 'every Monday and Thursday at 8:30', 'on the 1st every month at 8', 'every 2 hours'],
    },
    tips: {
      id: ['Waktu jadwal mengikuti zona waktu yang tampil di kartu Jadwal (bawaan WIB bila komputer memakai UTC; ubah dengan IDNBOT_TZ).', 'Permintaan persetujuan dari jadwal tetap dikirim ke Telegram.'],
      en: ['Times follow the time zone shown on the Schedules card (WIB by default when the computer uses UTC; change it with IDNBOT_TZ).', 'Approval requests from schedules are still sent to Telegram.'],
    },
    how: { id: ["Kalimat waktu diubah menjadi jadwal tanpa memanggil model (gratis): hari, jam, \"hari kerja\", \"setiap N menit/jam\", tanggal bulanan — Indonesia & Inggris.", "Zona waktu: IDNBOT_TZ bila diisi; bila komputer memakai UTC (umum di STB/VPS) dipakai WIB.", "Agent bisa membuat, melihat, dan menghapus jadwal sendiri; menghapus selalu minta persetujuan. Maks 50 jadwal."], en: ["Time phrases are turned into schedules without calling a model (free): days, times, \"weekdays\", \"every N minutes/hours\", monthly dates — Indonesian & English.", "Time zone: IDNBOT_TZ if set; if the computer uses UTC (common on STBs/VPSs) WIB is used.", "Agents can create, list, and delete schedules themselves; deleting always asks for approval. Max 50 schedules."] },
  },
  {
    id: 'eval', cat: 'control', ico: '📈', href: '/tools',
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
    how: { id: ["Evaluasi memakai IDNBot terpisah tanpa memorimu dan hanya tool aman, jadi tidak bisa mengubah apa pun.", "Draf skill disusun dari pola permintaan yang sering muncul dan baru aktif setelah kamu setujui di Telegram/dashboard."], en: ["Evaluation uses a separate IDNBot without your memories and only safe tools, so it can't change anything.", "Skill drafts come from frequently repeated requests and only take effect after you approve them in Telegram/dashboard."] },
  },
  {
    id: 'webhooks', cat: 'work', ico: '🔔', href: '/tools#webhook-card',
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
    how: { id: ["URL berisi token acak 48 karakter; yang disimpan hanya hash-nya, jadi URL tidak bisa dilihat ulang — hanya diganti.", "Isi kiriman (JSON dirapikan, teks, parameter URL) ditempel setelah instruksimu dan diberi tanda DATA; rahasia di dalamnya disamarkan sebelum ke model.", "Token salah dan ID salah sama-sama dijawab 404; maks 30 panggilan/jam dan 64 KB per kiriman; setiap panggilan tercatat di audit."], en: ["The URL holds a random 48-character token; only its hash is stored, so the URL can't be viewed again — only replaced.", "The payload (pretty JSON, text, URL parameters) is appended after your instructions and marked as DATA; secrets inside are masked before reaching the model.", "Wrong token and wrong ID both get 404; max 30 calls/hour and 64 KB per call; every call is audited."] },
  },
  {
    id: 'language', cat: 'system', ico: '🌐', href: '',
    title: { id: 'Dua bahasa', en: 'Two languages' },
    short: { id: 'Dashboard dalam Bahasa Indonesia atau Inggris.', en: 'Dashboard in Indonesian or English.' },
    what: {
      id: 'Seluruh dashboard tersedia dalam Bahasa Indonesia dan Inggris. IDNBot sendiri membalas dalam bahasa yang kamu pakai saat menulis pesan.',
      en: 'The whole dashboard is available in Indonesian and English. IDNBot itself replies in the language you write your message in.',
    },
    steps: {
      id: ['Klik tombol 🌐 EN / 🌐 ID di kiri bawah, di sebelah tombol tema.', 'Pilihan bahasa diingat di browser ini.'],
      en: ['Click the 🌐 EN / 🌐 ID button at the bottom left, next to the theme button.', 'Your choice is remembered in this browser.'],
    },
    tips: {
      id: ['Isi chat, memori, dan catatan tidak diterjemahkan.'],
      en: ['Chat, memory, and note content are not translated.'],
    },
  },
  {
    id: 'system', cat: 'system', ico: '🖥️', href: '/system',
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
      id: ['Laporan mingguan dikirim ke Telegram setiap Senin pagi (biaya, tugas, misi, jadwal, webhook) — tanpa biaya model; atur di kartu Peringatan.', 'Peringatan: disk > 90%, RAM > 92% selama 10 menit, CPU > 90% selama 15 menit, suhu > 80°C selama 5 menit.', 'Celah pada grafik berarti IDNBot atau komputernya sedang mati.', 'Pemantauan memakai sangat sedikit sumber daya (sekali ukur per menit).'],
      en: ['A weekly report goes to Telegram every Monday morning (cost, tasks, missions, schedules, webhooks) — no model cost; set it in the Alerts card.', 'Alerts: disk > 90%, RAM > 92% for 10 minutes, CPU > 90% for 15 minutes, temperature > 80°C for 5 minutes.', 'Gaps in the chart mean IDNBot or the computer was off.', 'Monitoring uses very few resources (one measurement per minute).'],
    },
    how: { id: ["Diukur setiap menit dari /proc dan /sys (Linux) atau API Windows — tanpa agen tambahan; disimpan ringkas tiap 5 menit selama 30 hari.", "Peringatan Telegram hanya bila masalah bertahan (mis. RAM > 92% selama 10 menit), dan sekali lagi saat pulih."], en: ["Measured every minute from /proc and /sys (Linux) or the Windows API — no extra agent; stored compactly every 5 minutes for 30 days.", "Telegram alerts only when a problem persists (e.g. RAM > 92% for 10 minutes), and once more on recovery."] },
  },
  {
    id: 'backup', cat: 'system', ico: '💾', href: '/system#data-card',
    title: { id: 'Cadangan & pulihkan', en: 'Backup & restore' },
    short: { id: 'Cadangan harian otomatis; pulihkan atau pindah komputer dengan sekali klik.', en: 'Automatic daily backups; restore or move computers in one click.' },
    what: {
      id: 'Cadangan IDNBot berupa satu berkas .zip berisi database (memori, percakapan, agent, biaya, jadwal), skill buatanmu, dan — bila dipilih — pengaturan beserta kunci API. Cadangan dibuat otomatis setiap hari dan bisa disalin ke Google Drive/OneDrive. Berkas yang sama bisa dipakai untuk memulihkan data atau memindahkan IDNBot ke komputer lain, misalnya STB.',
      en: 'An IDNBot backup is a single .zip file with the database (memories, conversations, agents, costs, schedules), your own skills, and — if chosen — settings with API keys. Backups are made automatically every day and can be copied to Google Drive/OneDrive. The same file can restore your data or move IDNBot to another computer, such as a set-top box.',
    },
    steps: {
      id: ['Sistem → tab Data & cadangan → Buat cadangan sekarang (centang "Sertakan pengaturan" untuk pindah komputer).', 'Untuk memulihkan: klik Pulihkan pada cadangan di daftar, atau Unggah cadangan… dari komputer lain.', 'Periksa ringkasan isinya (jumlah memori, pesan, agent), lalu klik Pulihkan sekarang.', 'Atur cadangan otomatis dan folder salinan di bagian "Cadangan otomatis".'],
      en: ['System → Data & backups tab → Back up now (tick "Include settings" to move computers).', 'To restore: click Restore on a backup in the list, or Upload backup… from another computer.', 'Check the summary (number of memories, messages, agents), then click Restore now.', 'Set up automatic backups and a copy folder under "Automatic backups".'],
    },
    tips: {
      id: ['Sebelum memulihkan, IDNBot selalu membuat cadangan "Pengaman" dari keadaan sekarang — jadi pemulihan bisa dibatalkan.', 'Cadangan yang berisi pengaturan memuat kunci API: simpan di tempat aman.', 'Cadangan dari IDNBot versi lebih baru ditolak — perbarui IDNBot dulu.'],
      en: ['Before restoring, IDNBot always creates a "Safety" backup of the current state — so a restore can be undone.', 'Backups with settings contain API keys: keep them somewhere safe.', 'Backups from a newer IDNBot version are rejected — update IDNBot first.'],
    },
    how: { id: ["Cadangan = satu .zip berisi database, skill, dan (bila dipilih) pengaturan + idnbot.key.", "Sebelum memulihkan atau memperbarui, IDNBot selalu membuat cadangan pengaman dulu. Cadangan dari versi yang lebih baru ditolak sebelum ada data yang diganti."], en: ["A backup = one .zip with the database, skills, and (if chosen) settings + idnbot.key.", "Before restoring or updating, IDNBot always makes a safety backup first. Backups from a newer version are refused before any data is replaced."] },
  },
  {
    id: 'update', cat: 'system', ico: '🔄', href: '/about#update-card',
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
    how: { id: ["Unduhan diperiksa dengan checksum SHA-256 dari rilis resmi; program lama disimpan sebagai .old dan dihapus otomatis setelah berhasil.", "Di STB/VPS yang dipasang dengan idnbot install, systemd menyalakan ulang IDNBot setelah pembaruan."], en: ["Downloads are verified with the SHA-256 checksum from the official release; the old program is kept as .old and removed after success.", "On an STB/VPS installed with idnbot install, systemd restarts IDNBot after updating."] },
  },
  {
    id: 'server', cat: 'system', ico: '📦', href: '',
    title: { id: 'Jalan 24 jam di STB/VPS', en: 'Runs 24/7 on an STB/VPS' },
    short: { id: 'Satu perintah memasang IDNBot sebagai layanan yang menyala sendiri.', en: 'One command installs IDNBot as a service that starts by itself.' },
    what: {
      id: 'Di Linux (STB Armbian, Raspberry Pi, VPS), perintah sudo ./idnbot install memasang IDNBot sebagai layanan systemd: menyala otomatis saat perangkat hidup, dinyalakan ulang bila berhenti, dan bisa memperbarui dirinya dari dashboard. Program, data, dan pengaturan ditempatkan di folder yang benar dengan izin yang ketat.',
      en: 'On Linux (Armbian STB, Raspberry Pi, VPS), sudo ./idnbot install sets IDNBot up as a systemd service: it starts when the device boots, restarts if it stops, and can update itself from the dashboard. Program, data, and settings go into the right folders with strict permissions.',
    },
    steps: {
      id: ['Unduh berkas untuk perangkatmu dari GitHub Releases (linux-arm64 untuk kebanyakan STB).', 'Jalankan: sudo ./idnbot install', 'Buka dashboard, selesaikan setup, lalu nyalakan Akses dari luar bila perlu.', 'Cek status: ./idnbot service — lepas: sudo ./idnbot uninstall (data tetap disimpan).'],
      en: ['Download the file for your device from GitHub Releases (linux-arm64 for most STBs).', 'Run: sudo ./idnbot install', 'Open the dashboard, finish setup, then turn on Remote access if needed.', 'Check status: ./idnbot service — remove: sudo ./idnbot uninstall (data is kept).'],
    },
    tips: {
      id: ['Memakai ±20–40 MB RAM — cocok untuk STB 1–2 GB.', 'Pemasangan lama dipakai ulang; folder program yang terkunci dibuka agar pembaruan sekali klik bisa jalan.'],
      en: ['Uses about 20–40 MB of RAM — fits a 1–2 GB STB.', 'An existing install is reused; a locked program folder is opened up so one-click updates work.'],
    },
    how: { id: ["Layanan systemd memakai pengguna sistem khusus 'idnbot', folder data terpisah, dan pengamanan ProtectSystem=strict — hanya folder IDNBot yang bisa ditulis.", "Restart=always: bila program berhenti atau selesai memperbarui diri, systemd menyalakannya lagi dalam hitungan detik."], en: ["The systemd service uses a dedicated 'idnbot' system user, a separate data folder, and ProtectSystem=strict hardening — only IDNBot's folders are writable.", "Restart=always: if the program stops or finishes updating itself, systemd starts it again within seconds."] },
  },
  {
    id: 'install', cat: 'system', ico: '📲', href: '',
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
    how: { id: ["Dashboard adalah PWA: manifest + service worker kecil yang selalu mengambil data baru dari IDNBot; percakapan & data API tidak pernah disimpan di HP.", "Pemasangan penuh butuh HTTPS — alamat Tailscale (.ts.net) sudah HTTPS."], en: ["The dashboard is a PWA: a manifest + a small service worker that always fetches fresh data from IDNBot; conversations & API data are never stored on the phone.", "A full install needs HTTPS — the Tailscale (.ts.net) address already is."] },
  },
  {
    id: 'security', cat: 'control', ico: '🛡️', href: '/system#remote-card',
    title: { id: 'Keamanan & rahasia', en: 'Security & secrets' },
    short: { id: 'Rahasia terenkripsi, disamarkan sebelum ke model, login terlindungi.', en: 'Encrypted secrets, masked before reaching the model, protected sign-in.' },
    what: {
      id: 'IDNBot menjaga datamu berlapis: data tersimpan di perangkatmu sendiri, token dan API key di berkas pengaturan dienkripsi, teks yang mirip rahasia disamarkan sebelum dikirim ke model AI, tindakan berisiko menunggu izinmu, dan login dashboard dilindungi dari tebak-tebakan.',
      en: 'IDNBot protects your data in layers: data stays on your own device, tokens and API keys in the settings file are encrypted, secret-looking text is masked before it reaches the AI model, risky actions wait for your OK, and dashboard sign-in is protected against guessing.',
    },
    steps: {
      id: ['Tidak perlu diatur — semuanya aktif otomatis.', 'Simpan berkas idnbot.key selalu bersama idnbot.config.json (keduanya ikut cadangan "dengan pengaturan").', 'Bila curiga ada yang masuk, buka Sistem → Keluarkan semua perangkat.'],
      en: ['Nothing to set up — everything is on automatically.', 'Always keep idnbot.key together with idnbot.config.json (both are included in backups "with settings").', 'If you suspect someone signed in, open System → Sign out all devices.'],
    },
    tips: {
      id: ['Jangan pernah membagikan token bot, API key, token dashboard, atau idnbot.key.', 'Bila token bot bocor, buat ulang dengan /revoke di @BotFather.', 'Model lokal (Ollama) menerima teks apa adanya karena data tidak keluar dari komputer.'],
      en: ['Never share your bot token, API keys, dashboard token, or idnbot.key.', 'If the bot token leaks, regenerate it with /revoke in @BotFather.', 'A local model (Ollama) gets text as-is because data never leaves the computer.'],
    },
    how: { id: ['Pengguna lain di allowlist Telegram (selain ID pertama = pemilik) memakai mode tamu: memori sendiri, tanpa akses ke memori/vault/obrolan/jadwal pemilik, hanya tool aman, tidak bisa menyetujui, dan batas biaya bulanan per orang.', "Token & API key di idnbot.config.json disimpan dengan AES-256-GCM; kuncinya berkas idnbot.key (izin 0600) yang dibuat otomatis.", "Sebelum ke model: email, nomor HP, API key berformat dikenal (OpenAI/Claude/OpenRouter, GitHub, Google, AWS, Slack, Groq), token bot, JWT, kunci privat, kata sandi/PIN yang ditulis, dan semua token IDNBot sendiri diganti [RAHASIA].", "Login: kode Telegram sekali pakai (5 menit) atau token; 10 kali salah dalam 10 menit → alamat dikunci 15 menit dan kamu dikabari. \"Keluarkan semua perangkat\" mengganti token sehingga semua sesi lain batal.", "Isi dokumen, halaman web, dan kiriman webhook selalu diperlakukan sebagai data, bukan perintah."], en: ['Other users in the Telegram allowlist (besides the first ID = owner) use guest mode: their own memory, no access to the owner\'s memories/vault/chats/schedules, safe tools only, no approvals, and a monthly cost limit per person.', "Tokens & API keys in idnbot.config.json are stored with AES-256-GCM; the key is idnbot.key (mode 0600), created automatically.", "Before reaching the model: emails, phone numbers, known-format API keys (OpenAI/Claude/OpenRouter, GitHub, Google, AWS, Slack, Groq), bot tokens, JWTs, private keys, written passwords/PINs, and all of IDNBot's own tokens are replaced with [RAHASIA].", "Sign-in: one-time Telegram code (5 minutes) or token; 10 failures in 10 minutes → the address is locked for 15 minutes and you're notified. \"Sign out all devices\" rotates the token so all other sessions end.", "Document content, web pages, and webhook payloads are always treated as data, never as commands."] },
  },
  {
    id: 'remote', cat: 'control', ico: '🌐', href: '/system#remote-card',
    title: { id: 'Akses dari luar', en: 'Remote access' },
    short: { id: 'Buka dashboard dari HP/laptop lain lewat Tailscale — tanpa membuka port.', en: 'Open the dashboard from your phone/laptop via Tailscale — no open ports.' },
    what: {
      id: 'IDNBot (misalnya di STB) hanya mendengarkan di komputernya sendiri, jadi tidak bisa diserang dari internet. Untuk membukanya dari HP atau laptop lain, pakai Tailscale Serve: jaringan pribadi terenkripsi yang hanya berisi perangkatmu, lengkap dengan alamat HTTPS seperti https://stb.nama-tailnet.ts.net. Setiap login dari luar dikabarkan ke Telegram.',
      en: 'IDNBot (e.g. on an STB) only listens on its own computer, so it can\'t be attacked from the internet. To open it from a phone or another laptop, use Tailscale Serve: a private encrypted network with only your devices, with an HTTPS address like https://stb.your-tailnet.ts.net. Every remote sign-in is reported to Telegram.',
    },
    steps: {
      id: ['Pasang Tailscale di komputer/STB IDNBot dan masuk ke akunmu.', 'Jalankan sekali: sudo tailscale serve --bg 47200 (port dashboard; lihat Sistem → Akses dari luar).', 'Pasang aplikasi Tailscale di HP, masuk dengan akun yang sama, buka alamat https://….ts.net.', 'Masuk dengan kode Telegram, centang "Ingat saya", lalu pasang sebagai aplikasi (📲).'],
      en: ['Install Tailscale on the IDNBot computer/STB and sign in.', 'Run once: sudo tailscale serve --bg 47200 (dashboard port; see System → Remote access).', 'Install the Tailscale app on your phone, sign in with the same account, open the https://….ts.net address.', 'Sign in with a Telegram code, tick "Remember me", then install it as an app (📲).'],
    },
    tips: {
      id: ['Alamat .ts.net hanya bisa dibuka perangkat di tailnet-mu — orang lain tidak bisa.', 'Webhook juga bisa dipanggil lewat alamat ini dari perangkat di tailnet.', 'Matikan kapan saja: sudo tailscale serve --https=443 off.', 'Membuka lewat domain sendiri? Bisa juga masuk dengan Google atau GitHub: isi IDNBOT_GOOGLE_CLIENT_ID/_SECRET atau IDNBOT_GITHUB_CLIENT_ID/_SECRET dan IDNBOT_LOGIN_ALLOW (akun yang boleh masuk). Lihat Panduan bagian 2.'],
      en: ['The .ts.net address only opens for devices in your tailnet — nobody else can.', 'Webhooks can also be called via this address from devices in your tailnet.', 'Turn it off any time: sudo tailscale serve --https=443 off.', 'Opening it through your own domain? You can also sign in with Google or GitHub: set IDNBOT_GOOGLE_CLIENT_ID/_SECRET or IDNBOT_GITHUB_CLIENT_ID/_SECRET plus IDNBOT_LOGIN_ALLOW (the accounts allowed in). See the Guide, part 2.'],
    },
    how: { id: ["IDNBot tetap hanya mendengarkan di 127.0.0.1; Tailscale Serve di perangkat yang sama meneruskan HTTPS dari tailnet ke sana.", "IDNBot mengenali permintaan dari luar (header Tailscale/penerus) dan menolaknya bila login dashboard belum aktif.", "Header keamanan (anti-iframe, HSTS saat HTTPS) dipasang otomatis; setiap login dari luar dicatat di audit beserta akun Tailscale & perangkatnya."], en: ["IDNBot still only listens on 127.0.0.1; Tailscale Serve on the same device forwards HTTPS from your tailnet to it.", "IDNBot recognizes remote requests (Tailscale/forwarding headers) and refuses them if dashboard sign-in isn't enabled.", "Security headers (anti-iframe, HSTS over HTTPS) are set automatically; every remote sign-in is audited with the Tailscale account & device."] },
  },
  {
    id: 'settings', cat: 'system', ico: '⚙️', href: '/setup',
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
    how: { id: ["Pengaturan disimpan di idnbot.config.json (rahasia terenkripsi) dengan nomor format; versi lama dimigrasikan otomatis, versi lebih baru tidak pernah ditimpa.", "Environment variable (IDNBOT_*) selalu menang atas nilai di berkas — kolom yang dikunci environment ditandai di dashboard."], en: ["Settings live in idnbot.config.json (secrets encrypted) with a format number; older versions are migrated automatically, newer ones are never overwritten.", "Environment variables (IDNBOT_*) always win over the file — fields locked by the environment are marked in the dashboard."] },
  },
  {
    id: 'weather', cat: 'tools', ico: '🌤️', href: '/tools#adv-card',
    title: { id: 'Cuaca hari ini', en: 'Weather today' },
    short: { id: 'Ketik /cuaca di Telegram — langsung dijawab, tanpa biaya model.', en: 'Type /cuaca on Telegram — answered instantly, no model cost.' },
    what: {
      id: 'Perintah /cuaca menjawab cuaca hari ini secara langsung: kondisi dan suhu sekarang, kisaran suhu hari ini, peluang hujan, kelembapan, dan angin. Data dari Open-Meteo (gratis, tanpa API key) dan dijawab tanpa memanggil model AI, jadi cepat dan tanpa biaya. Pertanyaan biasa seperti "hari ini di Bogor hujan nggak?" juga dijawab lewat tool cuaca.',
      en: 'The /cuaca command answers today\'s weather directly: current conditions and temperature, today\'s range, chance of rain, humidity, and wind. Data comes from Open-Meteo (free, no API key) and is answered without calling an AI model, so it is fast and free. Plain questions like "will it rain in Bogor today?" are answered with the weather tool too.',
    },
    steps: {
      id: ['Telegram/WhatsApp: ketik /cuaca untuk kota bawaan, atau /cuaca Bandung untuk kota lain.', 'Atur kota bawaan di Tools → Lanjutan → Kota cuaca bawaan.', 'Untuk laporan pagi, buat jadwal di Misi → Jadwal: "setiap hari jam 6 kirimkan cuaca hari ini".'],
      en: ['Telegram/WhatsApp: type /cuaca for your default city, or /cuaca Bandung for another city.', 'Set the default city in Tools → Advanced → Default weather city.', 'For a morning report, add a schedule in Missions → Schedules: "every day at 6 send today\'s weather".'],
    },
    how: { id: ["Nama kota diubah ke koordinat lewat geocoding Open-Meteo, lalu prakiraan saat ini & harian diambil; hasilnya disimpan 10 menit agar tidak memanggil layanan berulang.", "Hanya nama kota yang dikirim ke layanan cuaca; tool ini juga boleh dipakai tamu."], en: ["The city name is converted to coordinates via Open-Meteo geocoding, then the current & daily forecast is fetched; results are cached for 10 minutes to avoid repeated calls.", "Only the city name is sent to the weather service; guests may use this tool too."] },
  },
];

// Fitur baru per rilis (terbaru dulu) — dipakai Beranda & Tentang IDNBot.
window.IDN_NEWS = [
  ['0.68', 'agents', { id: 'Misi tidak pernah jalan dobel & delegasi membawa tujuan besar', en: 'Missions never run twice & delegated work carries the big goal' }],
  ['0.67', 'agents', { id: 'Riwayat konfigurasi agent — pulihkan versi lama sekali klik', en: 'Agent configuration history — restore an older version in one click' }],
  ['0.66', 'remote', { id: 'Masuk dashboard dengan akun Google atau GitHub', en: 'Sign in to the dashboard with Google or GitHub' }],
  ['0.65', 'agents', { id: 'Templat tim sekali klik & agent sebagai berkas Markdown', en: 'One-click team templates & agents as Markdown files' }],
  ['0.64', 'agents', { id: 'Kotak pesan antar agent: kerja di latar, balasan menyusul', en: 'Agent inbox: work in the background, replies follow' }],
  ['0.63', 'chat', { id: 'Serah-terima percakapan & grup dengan pemimpin', en: 'Conversation handoff & groups with a lead' }],
  ['0.62', 'agents', { id: 'Kerja tim paralel & Papan tim', en: 'Parallel teamwork & the Team board' }],
  ['0.61', 'security', { id: 'Keamanan: halaman setup terlindung dari situs jahat', en: 'Security: the setup page is protected from malicious sites' }],
  ['0.59', 'costs', { id: 'Pemakaian: rincian untuk apa setiap task & biaya dipakai', en: 'Usage: details of what each task & cost was for' }],
  ['0.58', 'weather', { id: 'Perintah /cuaca — cuaca hari ini langsung, tanpa biaya model', en: 'The /cuaca command — today\'s weather instantly, no model cost' }],
  ['0.50', 'costs', { id: 'Beranda baru, menu Pemakaian, dan menu samping yang bisa diringkas', en: 'New Home, a Usage menu, and a collapsible sidebar' }],
  ['0.49', 'skills', { id: 'Belajar dari pengalaman: skill baru & perbaikan skill setelah tugas', en: 'Learning from experience: new skills & skill fixes after tasks' }],
  ['0.48', 'whatsapp', { id: 'Mengobrol lewat WhatsApp resmi (Cloud API)', en: 'Chat via official WhatsApp (Cloud API)' }],
  ['0.47', 'security', { id: 'Pengguna lain (keluarga/tim) dengan mode tamu yang terpisah', en: 'Other users (family/team) with separate guest mode' }],
  ['0.46', 'files', { id: 'PDF hasil pindaian dibaca langsung oleh model', en: 'Scanned PDFs read directly by the model' }],
  ['0.45', 'telegram', { id: 'Pesan suara jadi teks', en: 'Voice messages to text' }],
  ['0.44', 'github', { id: 'Agent Pengembang: catat ide & bug, jadikan issue', en: 'Developer agent: log ideas & bugs, turn them into issues' }],
  ['0.43', 'mcp', { id: 'Server MCP sebagai program lokal (npx/uvx)', en: 'MCP servers as local programs (npx/uvx)' }],
  ['0.42', 'files', { id: 'Kirim foto: struk, dokumen, papan tulis', en: 'Send photos: receipts, documents, whiteboards' }],
  ['0.41', 'websearch', { id: 'Cari di internet tanpa API key', en: 'Search the internet without an API key' }],
  ['0.40', 'system', { id: 'Laporan mingguan ke Telegram', en: 'Weekly report to Telegram' }],
  ['0.39', 'remote', { id: 'Buka dashboard dari HP lewat Tailscale, login terlindungi', en: 'Open the dashboard from your phone via Tailscale, protected sign-in' }],
  ['0.38', 'webhooks', { id: 'Layanan lain memicu agent lewat URL rahasia', en: 'Other services trigger agents via a secret URL' }],
  ['0.37', 'security', { id: 'Rahasia terenkripsi & disamarkan sebelum ke model', en: 'Secrets encrypted & masked before reaching the model' }],
  ['0.36', 'models', { id: 'Deteksi Ollama & pilihan model gratis saat setup', en: 'Ollama detection & free model options during setup' }],
  ['0.35', 'memory', { id: 'Profil orang & memori dirapikan tiap malam', en: 'People profiles & nightly memory tidy-up' }],
  ['0.34', 'tools', { id: '"Setujui selalu" & aturan persetujuan per tool', en: '"Always approve" & per-tool approval rules' }],
  ['0.33', 'missions', { id: 'Misi: satu tujuan dikerjakan sampai selesai', en: 'Missions: one goal worked on until done' }],
  ['0.32', 'agents', { id: 'Agent saling meminta bantuan', en: 'Agents ask each other for help' }],
  ['0.31', 'install', { id: 'Buat agent dari satu kalimat & pasang dashboard di HP', en: 'Create agents from one sentence & install the dashboard on your phone' }],
  ['0.30', 'schedules', { id: 'Jadwal dengan kalimat biasa', en: 'Schedules in plain words' }],
  ['0.29', 'recall', { id: 'Cari semua obrolan & ringkasan otomatis', en: 'Search all chats & automatic summaries' }],
  ['0.28', 'server', { id: 'Pasang di STB/VPS dengan satu perintah', en: 'Install on an STB/VPS with one command' }],
];
