// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import { sidebar } from './docs-map.mjs';

// Situs dokumentasi IDNBot (Astro Starlight).
// Urutan sidebar dan asal halaman diatur di docs-map.mjs. Sebagian besar
// halaman dibuat dari folder docs/ oleh scripts/sync-docs.mjs.
// Untuk GitHub Pages: SITE_URL dan BASE_PATH diisi oleh workflow.
export default defineConfig({
	site: process.env.SITE_URL || undefined,
	base: process.env.BASE_PATH || '/',
	trailingSlash: 'always',
	integrations: [
		starlight({
			title: 'IDNBot',
			description: 'Asisten AI pribadi yang berjalan di perangkatmu sendiri.',
			logo: { src: './src/assets/logo.png', alt: 'IDNBot' },
			favicon: '/favicon.png',
			lastUpdated: false,
			defaultLocale: 'id',
			locales: {
				id: { label: 'Bahasa Indonesia', lang: 'id' },
				en: { label: 'English', lang: 'en' },
			},
			social: [
				{ icon: 'github', label: 'GitHub', href: 'https://github.com/agungmyid-git/idnbot' },
			],
			customCss: ['./src/styles/custom.css'],
			sidebar: sidebar(),
		}),
	],
});
