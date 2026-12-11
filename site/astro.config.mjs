// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import starlightSidebarTopics from 'starlight-sidebar-topics';
import { sidebarTopics } from './docs-map.mjs';

// Situs dokumentasi IDNBot (Astro Starlight dengan tampilan sendiri).
// Menu: tab topik di header (docs-map.mjs → starlight-sidebar-topics),
// setiap tab punya sidebarnya sendiri. Sebagian besar halaman dibuat dari
// folder docs/ oleh scripts/sync-docs.mjs. Beranda: src/pages/{id,en}/.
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
			customCss: [
				'@fontsource-variable/plus-jakarta-sans',
				'@fontsource-variable/jetbrains-mono',
				'./src/styles/theme.css',
			],
			expressiveCode: {
				themes: ['dark-plus', 'github-light'],
				styleOverrides: {
					borderRadius: '0.75rem',
					codeFontFamily: "'JetBrains Mono Variable', ui-monospace, monospace",
					uiFontFamily: "'Plus Jakarta Sans Variable', system-ui, sans-serif",
				},
			},
			components: {
				Header: './src/components/Header.astro',
				Sidebar: './src/components/Sidebar.astro',
				PageTitle: './src/components/PageTitle.astro',
				Footer: './src/components/Footer.astro',
				LanguageSelect: './src/components/LanguageSelect.astro',
			},
			plugins: [starlightSidebarTopics(sidebarTopics())],
		}),
	],
});
