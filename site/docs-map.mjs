// Peta situs dokumentasi: tab menu (topik), kelompok sidebar, dan asal
// setiap halaman.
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

export const topics = [
	{
		id: 'intro',
		label: {
			id: 'Kenalan',
			en: 'Get started'
		},
		icon: 'rocket',
		groups: [
			{
				label: {
					id: 'Kenalan',
					en: 'Get started'
				},
				pages: [
					{
						slug: 'intro/what-is-idnbot',
						title: {
							id: 'Apa itu IDNBot?',
							en: 'What is IDNBot?'
						}
					},
					{
						slug: 'intro/install',
						title: {
							id: 'Pasang',
							en: 'Install'
						},
						description: {
							id: 'Memasang IDNBot di Windows, Linux, STB Armbian, Raspberry Pi, atau VPS.',
							en: 'Install IDNBot on Windows, Linux, an Armbian set-top box, a Raspberry Pi, or a VPS.'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '## 1.'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '## 1.'
							}
						}
					},
					{
						slug: 'intro/setup',
						title: {
							id: 'Setup pertama',
							en: 'First setup'
						},
						description: {
							id: 'Lima langkah setup: bot Telegram, pemilik, model AI, plafon biaya, simpan.',
							en: 'Five setup steps: Telegram bot, owner, AI model, spending cap, save.'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '## 2.'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '## 2.'
							}
						}
					},
					{
						slug: 'intro/troubleshooting',
						title: {
							id: 'Kalau ada kendala',
							en: 'Troubleshooting'
						},
						description: {
							id: 'Gejala yang sering muncul dan cara mengatasinya.',
							en: 'Common symptoms and how to fix them.'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '## 12.'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '## 12.'
							}
						}
					}
				]
			}
		]
	},
	{
		id: 'use',
		label: {
			id: 'Pakai',
			en: 'Use it'
		},
		icon: 'comment',
		groups: [
			{
				label: {
					id: 'Sehari-hari',
					en: 'Every day'
				},
				pages: [
					{
						slug: 'use/chat',
						title: {
							id: 'Ngobrol',
							en: 'Chatting'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '## 4.'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '## 4.'
							}
						}
					},
					{
						slug: 'use/dashboard',
						title: {
							id: 'Dashboard',
							en: 'The dashboard'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '## 3.'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '## 3.'
							}
						}
					},
					{
						slug: 'use/agents',
						title: {
							id: 'Tim agent',
							en: 'Agent team'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '## 5.'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '## 5.'
							}
						}
					},
					{
						slug: 'use/memory',
						title: {
							id: 'Memori & vault Obsidian',
							en: 'Memory & Obsidian vault'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: [
									'## 6.',
									'### Profil orang'
								]
							},
							en: {
								file: 'docs/GUIDE.md',
								h: [
									'## 6.',
									'### People profiles'
								]
							}
						}
					},
					{
						slug: 'use/missions',
						title: {
							id: 'Misi',
							en: 'Missions'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '### Misi'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '### Missions'
							}
						}
					},
					{
						slug: 'use/other-users',
						title: {
							id: 'Keluarga & tim',
							en: 'Family & team'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '### Pengguna lain'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '### Other users'
							}
						}
					}
				]
			},
			{
				label: {
					id: 'Kemampuan',
					en: 'Abilities'
				},
				pages: [
					{
						slug: 'use/skills-tools',
						title: {
							id: 'Skill & tools',
							en: 'Skills & tools'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '## 7.'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '## 7.'
							}
						}
					},
					{
						slug: 'use/learning',
						title: {
							id: 'Belajar dari pengalaman',
							en: 'Learning from experience'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '### Belajar dari pengalaman'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '### Learning from experience'
							}
						}
					},
					{
						slug: 'use/models-costs',
						title: {
							id: 'Model AI, biaya & token',
							en: 'AI models, costs & tokens'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '## 8.'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '## 8.'
							}
						}
					},
					{
						slug: 'use/calendar-email',
						title: {
							id: 'Kalender & email lewat MCP',
							en: 'Calendar & email via MCP'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '### Kalender & email'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '### Calendar & email'
							}
						}
					},
					{
						slug: 'use/weather',
						title: {
							id: 'Cuaca (/cuaca)',
							en: 'Weather (/cuaca)'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '### Cuaca'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '### Weather'
							}
						}
					}
				]
			},
			{
				label: {
					id: 'Kanal',
					en: 'Channels'
				},
				pages: [
					{
						slug: 'use/voice',
						title: {
							id: 'Pesan suara (Telegram)',
							en: 'Voice messages (Telegram)'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '### Pesan suara'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '### Voice messages'
							}
						}
					},
					{
						slug: 'use/whatsapp',
						title: {
							id: 'WhatsApp',
							en: 'WhatsApp'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '### WhatsApp'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '### WhatsApp'
							}
						}
					},
					{
						slug: 'use/webhooks',
						title: {
							id: 'Webhook',
							en: 'Webhooks'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '### Webhook'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '### Webhooks'
							}
						}
					},
					{
						slug: 'use/remote-access',
						title: {
							id: 'Buka dari HP',
							en: 'Open from your phone'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: [
									'### Buka dari HP lewat Tailscale',
									'### Lewat domain sendiri',
									'### Pasang dashboard di HP'
								]
							},
							en: {
								file: 'docs/GUIDE.md',
								h: [
									'### Open from your phone via Tailscale',
									'### Via your own domain',
									'### Install the dashboard on your phone'
								]
							}
						}
					}
				]
			},
			{
				label: {
					id: 'Data & keamanan',
					en: 'Data & safety'
				},
				pages: [
					{
						slug: 'use/approvals',
						title: {
							id: 'Persetujuan & keamanan',
							en: 'Approvals & security'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '## 9.'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '## 9.'
							}
						}
					},
					{
						slug: 'use/backup',
						title: {
							id: 'Cadangan & pindah komputer',
							en: 'Backups & moving computers'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '## 10.'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '## 10.'
							}
						}
					},
					{
						slug: 'use/updates',
						title: {
							id: 'Pembaruan',
							en: 'Updates'
						},
						src: {
							id: {
								file: 'docs/PANDUAN.md',
								h: '## 11.'
							},
							en: {
								file: 'docs/GUIDE.md',
								h: '## 11.'
							}
						}
					}
				]
			}
		]
	},
	{
		id: 'host',
		label: {
			id: 'Server',
			en: 'Self-host'
		},
		icon: 'laptop',
		groups: [
			{
				label: {
					id: 'Menjalankan',
					en: 'Running it'
				},
				pages: [
					{
						slug: 'host/vps',
						title: {
							id: 'Server / VPS',
							en: 'Server / VPS'
						},
						src: {
							id: {
								file: 'docs/DEPLOYMENT.md'
							},
							en: {
								file: 'docs/en/DEPLOYMENT.md'
							}
						}
					},
					{
						slug: 'host/windows-source',
						title: {
							id: 'Windows dari kode sumber',
							en: 'Windows from source'
						},
						src: {
							id: {
								file: 'docs/INSTALL-WINDOWS.md'
							},
							en: {
								file: 'docs/en/INSTALL-WINDOWS.md'
							}
						}
					},
					{
						slug: 'host/android',
						title: {
							id: 'HP Android (Termux)',
							en: 'Android phone (Termux)'
						},
						description: {
							id: 'Menjalankan IDNBot di HP Android lama lewat Termux dan Debian, tanpa root.',
							en: 'Run IDNBot on an old Android phone through Termux and Debian, no root needed.'
						},
						src: {
							id: {
								file: 'docs/ANDROID.md'
							},
							en: {
								file: 'docs/en/ANDROID.md'
							}
						}
					},
					{
						slug: 'host/runbook',
						title: {
							id: 'Runbook operasi',
							en: 'Operations runbook'
						},
						src: {
							id: {
								file: 'docs/RUNBOOK.md'
							},
							en: {
								file: 'docs/en/RUNBOOK.md'
							}
						}
					}
				]
			},
			{
				label: {
					id: 'Referensi',
					en: 'Reference'
				},
				pages: [
					{
						slug: 'host/cli',
						title: {
							id: 'Perintah',
							en: 'Commands'
						}
					},
					{
						slug: 'host/environment',
						title: {
							id: 'Environment variable',
							en: 'Environment variables'
						}
					}
				]
			}
		]
	},
	{
		id: 'inside',
		label: {
			id: 'Di balik layar',
			en: 'Under the hood'
		},
		icon: 'puzzle',
		groups: [
			{
				label: {
					id: 'Rancangan',
					en: 'Design'
				},
				pages: [
					{
						slug: 'inside/architecture',
						title: {
							id: 'Arsitektur & teknologi',
							en: 'Architecture & stack'
						},
						src: {
							id: {
								file: 'docs/ARSITEKTUR.md'
							},
							en: {
								file: 'docs/en/ARCHITECTURE.md'
							}
						}
					},
					{
						slug: 'inside/security',
						title: {
							id: 'Keamanan',
							en: 'Security'
						},
						src: {
							id: {
								file: 'docs/SECURITY.md'
							},
							en: {
								file: 'docs/en/SECURITY.md'
							}
						}
					},
					{
						slug: 'inside/compatibility',
						title: {
							id: 'Kompatibilitas & versi',
							en: 'Compatibility & versions'
						},
						src: {
							id: {
								file: 'docs/KOMPATIBILITAS.md'
							},
							en: {
								file: 'docs/en/COMPATIBILITY.md'
							}
						}
					}
				]
			},
			{
				label: {
					id: 'Pengembangan',
					en: 'Development'
				},
				pages: [
					{
						slug: 'inside/developer',
						title: {
							id: 'Panduan pengembang',
							en: 'Developer guide'
						},
						src: {
							id: {
								file: 'docs/DEVELOPER.md'
							},
							en: {
								file: 'docs/en/DEVELOPER.md'
							}
						}
					},
					{
						slug: 'inside/roadmap',
						title: {
							id: 'Roadmap',
							en: 'Roadmap'
						},
						src: {
							id: {
								file: 'docs/ROADMAP.md'
							},
							en: {
								file: 'docs/en/ROADMAP.md'
							}
						}
					},
					{
						slug: 'inside/changelog',
						title: {
							id: 'Catatan perubahan',
							en: 'Changelog'
						},
						src: {
							id: {
								file: 'CHANGELOG.md'
							}
						},
						frontmatter: {
							tableOfContents: {
								minHeadingLevel: 2,
								maxHeadingLevel: 2
							}
						}
					}
				]
			}
		]
	}
];

// Semua halaman, untuk scripts/sync-docs.mjs dan llms.txt.
export const groups = topics.flatMap((t) => t.groups);

export const repo = 'https://github.com/agungmyid-git/idnbot';

// Topik untuk starlight-sidebar-topics: setiap tab di header punya
// sidebarnya sendiri.
export function sidebarTopics() {
	return topics.map((t) => ({
		id: t.id,
		label: t.label,
		icon: t.icon,
		link: `/${t.groups[0].pages[0].slug}/`,
		items: t.groups.map((g) => ({
			label: g.label.id,
			translations: { en: g.label.en },
			items: g.pages.map((p) => ({ slug: p.slug, label: p.title.id, translations: { en: p.title.en } })),
		})),
	}));
}
