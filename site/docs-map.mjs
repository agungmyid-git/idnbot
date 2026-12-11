// Peta situs dokumentasi: urutan sidebar dan asal setiap halaman.
//
// Halaman dengan `src` dibuat otomatis oleh scripts/sync-docs.mjs dari berkas
// di folder docs/ (sumber tunggal; jangan sunting hasilnya di site/src).
// Halaman tanpa `src` ditulis tangan di src/content/docs/<bahasa>/<slug>.md.
//
// src.id / src.en:
//   { file }                  seluruh berkas (judul pertama dibuang)
//   { file, h: '## 3.' }      satu bagian, dari judul yang diawali teks itu
//   { file, h: [a, b, …] }    beberapa bagian digabung; bagian ke-2 dst.
//                             tetap tampil dengan judulnya sendiri
// Terjemahan Inggris dokumen yang tidak punya padanan di docs/ ada di
// docs/en/. Bila src.en tidak ada (mis. CHANGELOG), halaman bahasa Inggris
// memakai versi Indonesia (Starlight menampilkan pemberitahuan
// "belum diterjemahkan").

export const groups = [
	{
		label: { id: 'Mulai di sini', en: 'Start here' },
		pages: [
			{ slug: 'docs/start/what-is-idnbot', title: { id: 'Apa itu IDNBot?', en: 'What is IDNBot?' } },
			{
				slug: 'docs/start/install',
				title: { id: 'Memasang', en: 'Install' },
				description: {
					id: 'Memasang IDNBot di Windows, Linux, STB Armbian, Raspberry Pi, atau VPS.',
					en: 'Install IDNBot on Windows, Linux, an Armbian set-top box, a Raspberry Pi, or a VPS.',
				},
				src: { id: { file: 'docs/PANDUAN.md', h: '## 1.' }, en: { file: 'docs/GUIDE.md', h: '## 1.' } },
			},
			{
				slug: 'docs/start/first-run',
				title: { id: 'Setup pertama', en: 'First run' },
				description: {
					id: 'Lima langkah setup: bot Telegram, pemilik, model AI, plafon biaya, simpan.',
					en: 'Five setup steps: Telegram bot, owner, AI model, spending cap, save.',
				},
				src: { id: { file: 'docs/PANDUAN.md', h: '## 2.' }, en: { file: 'docs/GUIDE.md', h: '## 2.' } },
			},
			{
				slug: 'docs/start/troubleshooting',
				title: { id: 'Bila ada masalah', en: 'When it does not work' },
				description: {
					id: 'Gejala yang sering muncul dan cara mengatasinya.',
					en: 'Common symptoms and how to fix them.',
				},
				src: { id: { file: 'docs/PANDUAN.md', h: '## 12.' }, en: { file: 'docs/GUIDE.md', h: '## 12.' } },
			},
		],
	},
	{
		label: { id: 'Manual', en: 'Manual' },
		pages: [
			{
				slug: 'docs/manual/dashboard',
				title: { id: 'Dashboard', en: 'The dashboard' },
				src: { id: { file: 'docs/PANDUAN.md', h: '## 3.' }, en: { file: 'docs/GUIDE.md', h: '## 3.' } },
			},
			{
				slug: 'docs/manual/chat',
				title: { id: 'Mengobrol', en: 'Chatting' },
				src: { id: { file: 'docs/PANDUAN.md', h: '## 4.' }, en: { file: 'docs/GUIDE.md', h: '## 4.' } },
			},
			{
				slug: 'docs/manual/agents',
				title: { id: 'Tim agent', en: 'Agent team' },
				src: { id: { file: 'docs/PANDUAN.md', h: '## 5.' }, en: { file: 'docs/GUIDE.md', h: '## 5.' } },
			},
			{
				slug: 'docs/manual/memory',
				title: { id: 'Memori & vault Obsidian', en: 'Memory & Obsidian vault' },
				src: {
					id: { file: 'docs/PANDUAN.md', h: ['## 6.', '### Profil orang'] },
					en: { file: 'docs/GUIDE.md', h: ['## 6.', '### People profiles'] },
				},
			},
			{
				slug: 'docs/manual/skills-tools',
				title: { id: 'Skill & tools', en: 'Skills & tools' },
				src: { id: { file: 'docs/PANDUAN.md', h: '## 7.' }, en: { file: 'docs/GUIDE.md', h: '## 7.' } },
			},
			{
				slug: 'docs/manual/learning',
				title: { id: 'Belajar dari pengalaman', en: 'Learning from experience' },
				src: {
					id: { file: 'docs/PANDUAN.md', h: '### Belajar dari pengalaman' },
					en: { file: 'docs/GUIDE.md', h: '### Learning from experience' },
				},
			},
			{
				slug: 'docs/manual/missions',
				title: { id: 'Misi', en: 'Missions' },
				src: { id: { file: 'docs/PANDUAN.md', h: '### Misi' }, en: { file: 'docs/GUIDE.md', h: '### Missions' } },
			},
			{
				slug: 'docs/manual/approvals',
				title: { id: 'Persetujuan & keamanan', en: 'Approvals & security' },
				src: { id: { file: 'docs/PANDUAN.md', h: '## 9.' }, en: { file: 'docs/GUIDE.md', h: '## 9.' } },
			},
			{
				slug: 'docs/manual/other-users',
				title: { id: 'Pengguna lain', en: 'Other users' },
				src: {
					id: { file: 'docs/PANDUAN.md', h: '### Pengguna lain' },
					en: { file: 'docs/GUIDE.md', h: '### Other users' },
				},
			},
			{
				slug: 'docs/manual/backup',
				title: { id: 'Cadangan & pindah komputer', en: 'Backups & moving computers' },
				src: { id: { file: 'docs/PANDUAN.md', h: '## 10.' }, en: { file: 'docs/GUIDE.md', h: '## 10.' } },
			},
			{
				slug: 'docs/manual/updates',
				title: { id: 'Pembaruan', en: 'Updates' },
				src: { id: { file: 'docs/PANDUAN.md', h: '## 11.' }, en: { file: 'docs/GUIDE.md', h: '## 11.' } },
			},
		],
	},
	{
		label: { id: 'Kanal & akses', en: 'Channels & access' },
		pages: [
			{
				slug: 'docs/channels/voice',
				title: { id: 'Pesan suara (Telegram)', en: 'Voice messages (Telegram)' },
				src: {
					id: { file: 'docs/PANDUAN.md', h: '### Pesan suara' },
					en: { file: 'docs/GUIDE.md', h: '### Voice messages' },
				},
			},
			{
				slug: 'docs/channels/whatsapp',
				title: { id: 'WhatsApp', en: 'WhatsApp' },
				src: { id: { file: 'docs/PANDUAN.md', h: '### WhatsApp' }, en: { file: 'docs/GUIDE.md', h: '### WhatsApp' } },
			},
			{
				slug: 'docs/channels/webhooks',
				title: { id: 'Webhook', en: 'Webhooks' },
				src: { id: { file: 'docs/PANDUAN.md', h: '### Webhook' }, en: { file: 'docs/GUIDE.md', h: '### Webhooks' } },
			},
			{
				slug: 'docs/channels/remote-access',
				title: { id: 'Akses dari HP & luar rumah', en: 'Access from your phone & away' },
				src: {
					id: {
						file: 'docs/PANDUAN.md',
						h: ['### Buka dari HP lewat Tailscale', '### Lewat domain sendiri', '### Pasang dashboard di HP'],
					},
					en: {
						file: 'docs/GUIDE.md',
						h: ['### Open from your phone via Tailscale', '### Via your own domain', '### Install the dashboard on your phone'],
					},
				},
			},
		],
	},
	{
		label: { id: 'Model & integrasi', en: 'Models & integrations' },
		pages: [
			{
				slug: 'docs/models/costs',
				title: { id: 'Model AI, biaya & token', en: 'AI models, costs & tokens' },
				src: { id: { file: 'docs/PANDUAN.md', h: '## 8.' }, en: { file: 'docs/GUIDE.md', h: '## 8.' } },
			},
			{
				slug: 'docs/models/calendar-email',
				title: { id: 'Kalender & email lewat MCP', en: 'Calendar & email via MCP' },
				src: {
					id: { file: 'docs/PANDUAN.md', h: '### Kalender & email' },
					en: { file: 'docs/GUIDE.md', h: '### Calendar & email' },
				},
			},
			{
				slug: 'docs/models/weather',
				title: { id: 'Cuaca (/cuaca)', en: 'Weather (/cuaca)' },
				src: { id: { file: 'docs/PANDUAN.md', h: '### Cuaca' }, en: { file: 'docs/GUIDE.md', h: '### Weather' } },
			},
			{
				slug: 'docs/models/syra-lp',
				title: { id: 'Syra LP (riset Solana)', en: 'Syra LP (Solana research)' },
				src: { id: { file: 'docs/SYRA-LP.md' }, en: { file: 'docs/en/SYRA-LP.md' } },
			},
		],
	},
	{
		label: { id: 'Arsitektur', en: 'Architecture' },
		pages: [
			{
				slug: 'docs/architecture/overview',
				title: { id: 'Arsitektur & teknologi', en: 'Architecture & stack' },
				src: { id: { file: 'docs/ARSITEKTUR.md' }, en: { file: 'docs/en/ARCHITECTURE.md' } },
			},
			{
				slug: 'docs/architecture/security',
				title: { id: 'Keamanan', en: 'Security' },
				src: { id: { file: 'docs/SECURITY.md' }, en: { file: 'docs/en/SECURITY.md' } },
			},
			{
				slug: 'docs/architecture/compatibility',
				title: { id: 'Kompatibilitas & versi', en: 'Compatibility & versions' },
				src: { id: { file: 'docs/KOMPATIBILITAS.md' }, en: { file: 'docs/en/COMPATIBILITY.md' } },
			},
		],
	},
	{
		label: { id: 'Deployment', en: 'Deployment' },
		pages: [
			{
				slug: 'docs/deployment/vps',
				title: { id: 'Server / VPS', en: 'Server / VPS' },
				src: { id: { file: 'docs/DEPLOYMENT.md' }, en: { file: 'docs/en/DEPLOYMENT.md' } },
			},
			{
				slug: 'docs/deployment/runbook',
				title: { id: 'Runbook operasi', en: 'Operations runbook' },
				src: { id: { file: 'docs/RUNBOOK.md' }, en: { file: 'docs/en/RUNBOOK.md' } },
			},
			{
				slug: 'docs/deployment/windows-source',
				title: { id: 'Windows dari kode sumber', en: 'Windows from source' },
				src: { id: { file: 'docs/INSTALL-WINDOWS.md' }, en: { file: 'docs/en/INSTALL-WINDOWS.md' } },
			},
		],
	},
	{
		label: { id: 'Pengembang', en: 'Developers' },
		pages: [
			{
				slug: 'docs/developer/guide',
				title: { id: 'Panduan pengembang', en: 'Developer guide' },
				src: { id: { file: 'docs/DEVELOPER.md' }, en: { file: 'docs/en/DEVELOPER.md' } },
			},
			{
				slug: 'docs/developer/roadmap',
				title: { id: 'Roadmap', en: 'Roadmap' },
				src: { id: { file: 'docs/ROADMAP.md' }, en: { file: 'docs/en/ROADMAP.md' } },
			},
		],
	},
	{
		label: { id: 'Referensi', en: 'Reference' },
		pages: [
			{ slug: 'docs/reference/cli', title: { id: 'Perintah', en: 'Commands' } },
			{ slug: 'docs/reference/environment', title: { id: 'Environment variable', en: 'Environment variables' } },
			{
				slug: 'docs/reference/changelog',
				title: { id: 'Catatan perubahan', en: 'Changelog' },
				src: { id: { file: 'CHANGELOG.md' } },
				frontmatter: { tableOfContents: { minHeadingLevel: 2, maxHeadingLevel: 2 } },
			},
		],
	},
];

export const repo = 'https://github.com/agungmyid-git/idnbot';

// Sidebar Starlight dari peta di atas.
export function sidebar() {
	return groups.map((g) => ({
		label: g.label.id,
		translations: { en: g.label.en },
		items: g.pages.map((p) => ({ slug: p.slug, label: p.title.id, translations: { en: p.title.en } })),
	}));
}
