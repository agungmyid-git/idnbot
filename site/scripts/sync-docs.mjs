// Membuat halaman situs dari dokumen di folder docs/ (dan CHANGELOG.md)
// sesuai docs-map.mjs. Dijalankan otomatis sebelum `npm run dev` dan
// `npm run build`; hasilnya tidak di-commit (lihat .gitignore yang ditulis
// skrip ini di src/content/docs/).
import { mkdirSync, readFileSync, writeFileSync, existsSync, rmSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { groups, repo } from '../docs-map.mjs';

const site = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const root = path.resolve(site, '..');
const contentDir = path.join(site, 'src/content/docs');
const locales = ['id', 'en'];

// Berkas sumber yang dipetakan utuh ke satu halaman → slug-nya, untuk
// menulis ulang tautan antardokumen.
const fileSlug = new Map();
for (const g of groups)
	for (const p of g.pages)
		for (const loc of locales) if (p.src?.[loc] && !p.src[loc].h) fileSlug.set(p.src[loc].file, p.slug);
fileSlug.set('docs/PANDUAN.md', 'intro/what-is-idnbot');
fileSlug.set('docs/GUIDE.md', 'intro/what-is-idnbot');

const headingRe = /^(#{1,6})\s+(.*)$/;

// Baris berkas beserta penanda apakah baris itu di dalam blok kode.
function scan(text) {
	let fence = null;
	return text.split('\n').map((line) => {
		const m = line.match(/^\s*(`{3,}|~{3,})/);
		let inCode = fence !== null;
		if (m) {
			if (fence === null) fence = m[1][0];
			else if (m[1][0] === fence) fence = null;
			inCode = true;
		}
		const h = !inCode && line.match(headingRe);
		return { line, inCode, level: h ? h[1].length : 0, text: h ? h[2] : '' };
	});
}

function matches(line, prefix) {
	if (!line.startsWith(prefix)) return false;
	const next = line[prefix.length];
	return next === undefined || !/\d/.test(next);
}

// Satu bagian: judul yang diawali `prefix` sampai judul berikutnya yang
// setara atau lebih tinggi.
function section(rows, prefix, file) {
	const start = rows.findIndex((r) => r.level && matches(r.line, prefix));
	if (start < 0) throw new Error(`${file}: judul "${prefix}" tidak ditemukan`);
	const level = rows[start].level;
	let end = rows.findIndex((r, i) => i > start && r.level && r.level <= level);
	if (end < 0) end = rows.length;
	return { title: rows[start].text, body: rows.slice(start + 1, end) };
}

// Seluruh berkas tanpa judul pertama.
function whole(rows) {
	const first = rows.findIndex((r) => r.line.trim() !== '');
	return { title: '', body: rows[first]?.level ? rows.slice(first + 1) : rows };
}

// Geser judul agar judul teratas menjadi `top`.
function shift(rows, top) {
	const levels = rows.filter((r) => r.level).map((r) => r.level);
	if (!levels.length) return rows;
	const d = top - Math.min(...levels);
	return rows.map((r) =>
		r.level ? { ...r, line: '#'.repeat(Math.min(6, r.level + d)) + ' ' + cleanTitle(r.text) } : r,
	);
}

const cleanTitle = (t) => t.replace(/^\d+\.\s+/, '');

// Judul → anchor, seperti GitHub dan Starlight (github-slugger).
const slugify = (t) =>
	t
		.toLowerCase()
		.replace(/[^\p{L}\p{N}\s_-]/gu, '')
		.trim()
		.replace(/\s/g, '-');

// "berkas#anchor-github" → halaman dan anchor-nya di situs, supaya tautan ke
// bagian tertentu (mis. PANDUAN.md#2-setup-pertama) mendarat di halaman yang
// benar, bukan di halaman pertama.
const anchorMap = new Map();
{
	const cache = new Map();
	const rowsOf = (file) => {
		if (!cache.has(file)) cache.set(file, scan(readFileSync(path.join(root, file), 'utf8')));
		return cache.get(file);
	};
	// Judul yang dipilih langsung oleh sebuah halaman (src.h) menang atas
	// judul yang kebetulan ikut di dalam bagian halaman lain.
	const own = new Set();
	const add = (file, row, slug, anchor, chosen = false) => {
		const key = `${file}#${slugify(row.text)}`;
		if (own.has(key) || (anchorMap.has(key) && !chosen)) return;
		anchorMap.set(key, { slug, anchor });
		if (chosen) own.add(key);
	};
	for (const g of groups)
		for (const p of g.pages)
			for (const loc of locales) {
				const src = p.src?.[loc];
				if (!src) continue;
				const rows = rowsOf(src.file);
				if (!src.h) {
					const first = rows.findIndex((r) => r.line.trim() !== '');
					rows.forEach((r, i) => {
						if (r.level) add(src.file, r, p.slug, i === first ? '' : slugify(cleanTitle(r.text)));
					});
					continue;
				}
				(Array.isArray(src.h) ? src.h : [src.h]).forEach((h, i) => {
					const start = rows.findIndex((r) => r.level && matches(r.line, h));
					if (start < 0) return;
					const level = rows[start].level;
					add(src.file, rows[start], p.slug, i === 0 ? '' : slugify(cleanTitle(rows[start].text)), true);
					for (let j = start + 1; j < rows.length && !(rows[j].level && rows[j].level <= level); j++)
						if (rows[j].level) add(src.file, rows[j], p.slug, slugify(cleanTitle(rows[j].text)));
				});
			}
}

function rewriteLinks(text, srcFile, slug) {
	return text.replace(/(!?)\[([^\]]*)\]\(([^)\s]+)\)/g, (all, bang, label, href) => {
		if (/^([a-z]+:|\/)/i.test(href)) return all;
		if (href.startsWith('#') && !anchorMap.has(srcFile + href)) return all;
		const [p, anchor] = href.split('#');
		const target = p ? path.posix.normalize(path.posix.join(path.posix.dirname(srcFile), p)) : srcFile;
		const hit = anchor && anchorMap.get(`${target}#${anchor}`);
		const t = hit ? hit.slug : fileSlug.get(target);
		if (t && !bang) {
			const rel = (t === slug ? '' : path.posix.relative('/' + slug, '/' + t) + '/') + (hit?.anchor ? '#' + hit.anchor : '');
			return `[${label}](${rel || './'})`;
		}
		const kind = bang ? 'raw' : 'blob';
		const url = `${repo}/${kind}/main/${target}${anchor ? '#' + anchor : ''}`;
		return `${bang}[${label}](${url})`;
	});
}

function build(page, src) {
	const text = readFileSync(path.join(root, src.file), 'utf8');
	const rows = scan(text);
	let body;
	if (!src.h) {
		body = shift(whole(rows).body, 2);
	} else {
		const heads = Array.isArray(src.h) ? src.h : [src.h];
		body = [];
		heads.forEach((h, i) => {
			const s = section(rows, h, src.file);
			if (i === 0) body.push(...shift(s.body, 2));
			else body.push({ line: '' }, { line: '## ' + cleanTitle(s.title) }, { line: '' }, ...shift(s.body, 3));
		});
	}
	let out = body
		.filter((r) => r.inCode || !/^>\s*(English version|Indonesian version|Versi Bahasa Indonesia)/.test(r.line))
		.map((r) => (r.inCode || r.line.trim() !== '---' ? r.line : ''))
		.join('\n');
	out = rewriteLinks(out, src.file, page.slug)
		.replace(/\n{3,}/g, '\n\n')
		.trim();
	return out;
}

function frontmatter(page, loc, src) {
	const fm = {
		title: page.title[loc],
		...(page.description ? { description: page.description[loc] } : {}),
		editUrl: `${repo}/edit/main/${src.file}`,
		...(page.frontmatter ?? {}),
	};
	const lines = Object.entries(fm).map(([k, v]) => `${k}: ${JSON.stringify(v)}`);
	return `---\n${lines.join('\n')}\n---\n\n<!-- Dibuat otomatis dari ${src.file} oleh site/scripts/sync-docs.mjs. Sunting berkas sumbernya, bukan berkas ini. -->\n\n`;
}

const generated = [];
for (const g of groups) {
	for (const page of g.pages) {
		if (!page.src) {
			for (const loc of locales) {
				const f = path.join(contentDir, loc, page.slug + '.md');
				if (!existsSync(f) && !existsSync(f + 'x')) throw new Error(`halaman tulis-tangan belum ada: ${path.relative(site, f)}`);
			}
			continue;
		}
		for (const loc of locales) {
			const rel = path.posix.join(loc, page.slug + '.md');
			const f = path.join(contentDir, rel);
			const src = page.src[loc];
			if (!src) {
				// Bahasa ini memakai versi bahasa bawaan (fallback Starlight).
				rmSync(f, { force: true });
				continue;
			}
			mkdirSync(path.dirname(f), { recursive: true });
			writeFileSync(f, frontmatter(page, loc, src) + build(page, src) + '\n');
			generated.push('/' + rel);
		}
	}
}

writeFileSync(
	path.join(contentDir, '.gitignore'),
	'# Ditulis oleh site/scripts/sync-docs.mjs — halaman hasil sinkron dari docs/.\n' +
		generated.sort().join('\n') +
		'\n',
);
console.log(`sync-docs: ${generated.length} halaman dibuat dari docs/`);

// llms.txt (daftar halaman) dan llms-full.txt (seluruh isi) untuk agent AI,
// seperti situs dokumentasi lain yang menyediakannya.
{
	const base = (process.env.SITE_URL || '').replace(/\/$/, '') + (process.env.BASE_PATH || '/').replace(/\/?$/, '/');
	const strip = (t) => t.replace(/^---\n[\s\S]*?\n---\n/, '').replace(/^import .*\n/gm, '').replace(/<!--[\s\S]*?-->\n*/g, '').trim();
	const list = [];
	const full = [];
	for (const loc of locales) {
		for (const g of groups) {
			list.push('', `## ${g.label[loc]}${loc === 'en' ? ' (English)' : ''}`, '');
			for (const p of g.pages) {
				const find = (l) => [p.slug + '.md', p.slug + '.mdx'].map((n) => path.join(contentDir, l, n)).find(existsSync);
				const own = find(loc);
				const f = own ?? find('id');
				const url = `${base}${loc}/${p.slug}/`;
				list.push(`- [${p.title[loc]}](${url})`);
				if (loc === 'en' && !own) continue; // sama dengan versi Indonesia
				full.push(`# ${p.title[loc]}\n\nSumber / source: ${url}\n\n${strip(readFileSync(f, 'utf8'))}\n`);
			}
		}
	}
	const head = '# IDNBot\n\n> Asisten AI pribadi yang berjalan di perangkatmu sendiri. / A personal AI assistant that runs on your own device.\n\nSeluruh isi dalam satu berkas / everything in one file: ' + base + 'llms-full.txt\n';
	writeFileSync(path.join(site, 'public/llms.txt'), head + list.join('\n') + '\n');
	writeFileSync(path.join(site, 'public/llms-full.txt'), full.join('\n---\n\n'));
}
