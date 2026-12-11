// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

// Situs dokumentasi IDNBot (Astro Starlight).
// Isi halaman ada di src/content/docs/<bahasa>/docs/…; slug sama di kedua
// bahasa agar tombol ganti bahasa membuka halaman padanannya.
export default defineConfig({
	integrations: [
		starlight({
			title: 'IDNBot',
			description: 'Asisten AI pribadi yang berjalan di perangkatmu sendiri.',
			logo: { src: './src/assets/logo.png', alt: 'IDNBot' },
			favicon: '/favicon.png',
			defaultLocale: 'id',
			locales: {
				id: { label: 'Bahasa Indonesia', lang: 'id' },
				en: { label: 'English', lang: 'en' },
			},
			social: [
				{ icon: 'github', label: 'GitHub', href: 'https://github.com/agungmyid-git/idnbot' },
			],
			customCss: ['./src/styles/custom.css'],
			sidebar: [
				{
					label: 'Mulai di sini',
					translations: { en: 'Start here' },
					items: [
						{ slug: 'docs/start/what-is-idnbot' },
						{ slug: 'docs/start/install' },
						{ slug: 'docs/start/first-run' },
						{ slug: 'docs/start/troubleshooting' },
					],
				},
			],
		}),
	],
});
