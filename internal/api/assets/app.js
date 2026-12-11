// IDNBot — kerangka bersama: sidebar, tema terang/gelap, token, Hentikan.
// Dimuat SINKRON tepat setelah <aside id="sidebar"> agar sidebar sudah ada
// sebelum halaman pertama kali digambar (tanpa kedip).
(function () {
  const root = document.documentElement;
  const store = {
    get(k) { try { return localStorage.getItem(k); } catch { return null; } },
    set(k, v) { try { localStorage.setItem(k, v); } catch {} },
  };
  function setTheme(t) {
    root.dataset.theme = t;
    store.set('idnbot-theme', t);
    const btn = document.getElementById('theme-btn');
    if (btn) btn.textContent = t === 'dark' ? '☀️ Terang' : '🌙 Gelap';
  }
  if (!root.dataset.theme) root.dataset.theme = store.get('idnbot-theme') || 'light';

  // PWA: dashboard bisa dipasang di layar utama HP/laptop.
  (function pwa() {
    const head = document.head;
    if (!head.querySelector('link[rel="manifest"]')) head.append(Object.assign(document.createElement('link'), { rel: 'manifest', href: '/manifest.webmanifest' }));
    if (!head.querySelector('meta[name="theme-color"]')) head.append(Object.assign(document.createElement('meta'), { name: 'theme-color', content: '#2563eb' }));
    if (!head.querySelector('meta[name="apple-mobile-web-app-capable"]')) head.append(Object.assign(document.createElement('meta'), { name: 'apple-mobile-web-app-capable', content: 'yes' }));
    window.addEventListener('beforeinstallprompt', e => { e.preventDefault(); window.__idnInstall = e; window.dispatchEvent(new Event('idn-installable')); });
    window.addEventListener('appinstalled', () => { window.__idnInstall = null; const b = document.getElementById('install-btn'); if (b) b.classList.add('hidden'); });
    if ('serviceWorker' in navigator && (location.protocol === 'https:' || ['localhost', '127.0.0.1'].includes(location.hostname))) {
      window.addEventListener('load', () => navigator.serviceWorker.register('/sw.js').catch(() => {}));
    }
  })();

  // Sesi masuk lewat Telegram yang "diingat" (localStorage) dipakai ulang
  // di tab baru; sesi kedaluwarsa dibuang.
  function sessionExp(t) {
    try {
      if (!t || !t.startsWith('s1.')) return 0;
      const b = atob(t.slice(3).split('.')[0].replace(/-/g, '+').replace(/_/g, '/'));
      let n = 0; for (let i = 0; i < 8; i++) n = n * 256 + b.charCodeAt(i);
      return n * 1000;
    } catch { return 0; }
  }
  try {
    const saved = localStorage.getItem('idnbot-session');
    if (saved && sessionExp(saved) < Date.now()) localStorage.removeItem('idnbot-session');
    else if (saved && !sessionStorage.getItem('idnbot-token')) sessionStorage.setItem('idnbot-token', saved);
    const cur = sessionStorage.getItem('idnbot-token');
    if (cur && cur.startsWith('s1.') && sessionExp(cur) < Date.now()) sessionStorage.removeItem('idnbot-token');
  } catch {}

  // Bahasa antarmuka: 'id' (bawaan) atau 'en'. Kamus EN dimuat hanya bila
  // dipilih; halaman disembunyikan sebentar sampai selesai diterjemahkan.
  const lang = store.get('idnbot-lang') === 'en' ? 'en' : 'id';
  root.lang = lang;
  if (lang === 'en') {
    root.classList.add('i18n-pending');
    document.write('<script src="/assets/i18n-en.js' + ((document.currentScript && document.currentScript.src.match(/\?v=[^&]*/)) || [''])[0] + '"><\/script>');
    setTimeout(() => root.classList.remove('i18n-pending'), 1500); // pengaman
  }

  const NAV = [
    { href: '/', ico: '🏠', label: 'Beranda' },
    { href: '/chat', ico: '💬', label: 'Chat' },
    { href: '/usage', ico: '📊', label: 'Pemakaian' },
    { href: '/agents', ico: '🤖', label: 'Agent' },
    { href: '/missions', ico: '🎯', label: 'Misi' },
    { href: '/memory', ico: '🗂️', label: 'Memori' },
    { href: '/skills', ico: '🧩', label: 'Skill' },
    { href: '/tools', ico: '🔧', label: 'Tools' },
    { href: '/models', ico: '🧠', label: 'Model AI' },
    { href: '/system', ico: '🖥️', label: 'Sistem' },
    { href: '/setup', ico: '⚙️', label: 'Pengaturan' },
    { href: '/about', ico: 'ℹ️', label: 'Tentang' },
  ];
  const path = location.pathname.replace(/\/+$/, '') || '/';
  const el = document.getElementById('sidebar');
  // Menu samping bisa disembunyikan di layar lebar (halaman lebih luas);
  // pilihan diingat per browser.
  const setNav = hidden => { root.classList.toggle('nav-hidden', hidden); store.set('idnbot-nav', hidden ? 'hidden' : 'shown'); };
  if (store.get('idnbot-nav') === 'hidden') root.classList.add('nav-hidden');
  if (el) {
    el.className = 'sidebar';
    const nav = NAV.map(n => {
      const active = (n.href === '/' ? path === '/' : path.startsWith(n.href)) ? ' class="active" aria-current="page"' : '';
      return '<a href="' + n.href + '"' + active + ' title="' + n.label + '"><span class="ico">' + n.ico + '</span>' + n.label + '</a>';
    }).join('');
    el.innerHTML =
      '<a class="brand" href="/"><img class="logo" src="/assets/logo.png" alt=""><div><b>IDNBot</b><span class="tagline">Ultralight · Supersmart · Effortless</span></div></a>' +
      '<button class="icon menu-btn" id="menu-btn" aria-label="Menu">☰</button>' +
      '<button class="icon nav-hide" id="nav-hide"></button>' +
      '<nav class="nav">' + nav + '</nav>' +
      '<div class="sidebar-foot">' +
      '<div class="status-line"><span class="dot" id="health-dot"></span><span id="health-text">memeriksa…</span></div>' +
      '<div class="row"><button class="ghost small" id="theme-btn"></button>' +
      '<button class="ghost small" id="lang-btn" title="Bahasa / Language">' + (lang === 'en' ? '🌐 ID' : '🌐 EN') + '</button></div>' +
      '<div class="row"><button class="ghost small hidden" id="logout-btn" title="Keluar dari dashboard di browser ini">⎋ Keluar</button>' +
      '<button class="ghost small danger" id="quit-btn" title="Hentikan IDNBot">⏻ Hentikan</button></div>' +
      '<button class="linkish hidden" id="install-btn" title="Pasang dashboard sebagai aplikasi">📲 Pasang aplikasi</button>' +
      '<a class="credit" href="https://agung.my.id" target="_blank" rel="noopener">dikembangkan oleh agung.my.id</a>' +
      '</div>';
    document.getElementById('menu-btn').onclick = () => el.classList.toggle('open');
    // Lipat menu menjadi jalur ikon (logo & ikon tetap terlihat).
    const nh = document.getElementById('nav-hide');
    const syncNav = () => {
      const c = root.classList.contains('nav-hidden');
      nh.textContent = c ? '»' : '«';
      nh.title = c ? 'Lebarkan menu' : 'Ringkas menu';
      nh.setAttribute('aria-label', nh.title);
    };
    nh.onclick = () => { setNav(!root.classList.contains('nav-hidden')); syncNav(); };
    syncNav();
    document.getElementById('theme-btn').onclick = () => setTheme(root.dataset.theme === 'dark' ? 'light' : 'dark');
    setTheme(root.dataset.theme);
    const ib = document.getElementById('install-btn');
    const showInstall = () => { if (window.__idnInstall) ib.classList.remove('hidden'); };
    showInstall(); window.addEventListener('idn-installable', showInstall);
    ib.onclick = async () => { const p = window.__idnInstall; if (!p) return; window.__idnInstall = null; ib.classList.add('hidden'); try { await p.prompt(); } catch {} };
    const lo = document.getElementById('logout-btn');
    try { if (sessionStorage.getItem('idnbot-token') || localStorage.getItem('idnbot-session')) lo.classList.remove('hidden'); } catch {}
    lo.onclick = () => { try { sessionStorage.removeItem('idnbot-token'); localStorage.removeItem('idnbot-session'); } catch {} location.reload(); };
    document.getElementById('lang-btn').onclick = () => { store.set('idnbot-lang', lang === 'en' ? 'id' : 'en'); location.reload(); };
  }

  // Error JavaScript ditampilkan sebagai pesan kecil di pojok, agar masalah
  // di browser pengguna terlihat (bukan tombol yang diam saja).
  function showError(text) {
    let box = document.getElementById('idn-error');
    if (!box) {
      box = document.createElement('div'); box.id = 'idn-error';
      box.style.cssText = 'position:fixed;right:16px;bottom:16px;z-index:100;max-width:420px;padding:10px 14px;border-radius:10px;' +
        'background:var(--bad-soft);color:var(--bad);font-size:13px;box-shadow:0 6px 20px rgba(0,0,0,.15);cursor:pointer';
      box.title = 'Klik untuk menutup'; box.onclick = () => box.remove();
      document.body.appendChild(box);
    }
    box.textContent = '⚠ Terjadi kesalahan di halaman: ' + text;
  }
  // Abaikan catatan wajar browser: transisi halaman yang dibatalkan (klik
  // menu cepat / halaman dimuat ulang) dan permintaan yang dibatalkan.
  const benign = (name, msg) => name === 'AbortError' || name === 'InvalidStateError' ||
    /transition|aborted|ResizeObserver/i.test(msg || '');
  window.addEventListener('error', e => {
    const err = e.error || {};
    if (!benign(err.name, e.message)) showError(e.message || 'tidak diketahui');
  });
  window.addEventListener('unhandledrejection', e => {
    const r = e.reason || {}, m = r.message || String(e.reason);
    if (m !== 'unauthorized' && !benign(r.name, m)) showError(m);
  });


  // ---------- Markdown → HTML aman (untuk balasan model) ----------
  // Semua teks di-escape dulu; hanya pola Markdown yang diubah jadi tag.
  // Tautan hanya http(s)/mailto. Mendukung: judul, tebal, miring, coret,
  // kode, blok kode, kutipan, daftar (bertingkat), tabel, garis, tautan.
  const escMd = s => s.replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  function inline(raw) {
    const keep = [];
    const hold = html => '\u0000' + (keep.push(html) - 1) + '\u0000';
    let s = raw.replace(/`([^`\n]+)`/g, (_, c) => hold('<code>' + escMd(c) + '</code>'));
    s = s.replace(/\[([^\]\n]+)\]\(\s*(https?:\/\/[^\s)]+|mailto:[^\s)]+)\s*\)/g,
      (_, t, u) => hold('<a href="' + escMd(u) + '" target="_blank" rel="noopener noreferrer">' + inline(t) + '</a>'));
    s = s.replace(/(^|[\s(])(https?:\/\/[^\s<>()]+[^\s<>().,;:!?'"])/g,
      (_, pre, u) => pre + hold('<a href="' + escMd(u) + '" target="_blank" rel="noopener noreferrer">' + escMd(u) + '</a>'));
    s = escMd(s);
    s = s.replace(/\*\*\*([^*\n]+?)\*\*\*/g, '<strong><em>$1</em></strong>')
      .replace(/\*\*([^*\n]+?)\*\*/g, '<strong>$1</strong>')
      .replace(/(^|[^\w])__([^_\n]+?)__(?=[^\w]|$)/g, '$1<strong>$2</strong>')
      .replace(/(^|[^*\w])\*([^*\s][^*\n]*?)\*(?=[^*\w]|$)/g, '$1<em>$2</em>')
      .replace(/(^|[^\w])_([^_\s][^_\n]*?)_(?=[^\w]|$)/g, '$1<em>$2</em>')
      .replace(/~~([^~\n]+?)~~/g, '<del>$1</del>');
    return s.replace(/\u0000(\d+)\u0000/g, (_, i) => keep[+i]);
  }
  function markdown(text) {
    const lines = String(text || '').replace(/\r\n?/g, '\n').split('\n');
    const out = [];
    let i = 0;
    const isList = l => /^\s*([-*+]|\d+[.)])\s+/.test(l);
    const isTableSep = l => /^\s*\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?\s*$/.test(l) && l.includes('-');
    const cells = l => l.trim().replace(/^\|/, '').replace(/\|$/, '').split('|').map(c => c.trim());
    while (i < lines.length) {
      const line = lines[i];
      if (/^\s*```/.test(line)) {                       // blok kode
        const code = []; i++;
        while (i < lines.length && !/^\s*```/.test(lines[i])) code.push(lines[i++]);
        i++;
        out.push('<pre><code>' + escMd(code.join('\n')) + '</code></pre>');
        continue;
      }
      if (!line.trim()) { i++; continue; }
      let m;
      if ((m = line.match(/^\s*(#{1,6})\s+(.*?)\s*#*\s*$/))) {   // judul
        const lv = Math.min(6, m[1].length + 2);
        out.push('<h' + lv + '>' + inline(m[2]) + '</h' + lv + '>'); i++; continue;
      }
      if (/^\s*([-*_])(\s*\1){2,}\s*$/.test(line)) { out.push('<hr>'); i++; continue; }
      if (/^\s*>/.test(line)) {                         // kutipan
        const q = [];
        while (i < lines.length && /^\s*>/.test(lines[i])) q.push(lines[i++].replace(/^\s*>\s?/, ''));
        out.push('<blockquote>' + markdown(q.join('\n')) + '</blockquote>'); continue;
      }
      if (line.includes('|') && i + 1 < lines.length && isTableSep(lines[i + 1])) {   // tabel
        const head = cells(line); i += 2;
        let html = '<div class="md-table"><table><thead><tr>' + head.map(c => '<th>' + inline(c) + '</th>').join('') + '</tr></thead><tbody>';
        while (i < lines.length && lines[i].includes('|') && lines[i].trim()) {
          html += '<tr>' + cells(lines[i++]).map(c => '<td>' + inline(c) + '</td>').join('') + '</tr>';
        }
        out.push(html + '</tbody></table></div>'); continue;
      }
      if (isList(line)) {                               // daftar (bertingkat)
        const stack = []; let html = '';
        while (i < lines.length && (isList(lines[i]) || (lines[i].trim() && /^\s{2,}\S/.test(lines[i]) && stack.length))) {
          const l = lines[i];
          const lm = l.match(/^(\s*)([-*+]|\d+[.)])\s+(.*)$/);
          if (!lm) { html += '<br>' + inline(l.trim()); i++; continue; }   // lanjutan item
          const indent = lm[1].replace(/\t/g, '    ').length, tag = /\d/.test(lm[2]) ? 'ol' : 'ul';
          while (stack.length && indent < stack[stack.length - 1].indent) html += '</li></' + stack.pop().tag + '>';
          const top = stack[stack.length - 1];
          if (!top || indent > top.indent) {
            const start = tag === 'ol' && parseInt(lm[2], 10) > 1 ? ' start="' + parseInt(lm[2], 10) + '"' : '';
            html += '<' + tag + start + '>'; stack.push({ indent, tag });
          } else html += '</li>';
          const task = lm[3].match(/^\[([ xX])\]\s+(.*)$/);
          html += '<li>' + (task ? (task[1] === ' ' ? '☐ ' : '☑ ') + inline(task[2]) : inline(lm[3]));
          i++;
        }
        while (stack.length) html += '</li></' + stack.pop().tag + '>';
        out.push(html); continue;
      }
      const para = [];                                  // paragraf
      while (i < lines.length && lines[i].trim() && !/^\s*(```|#{1,6}\s|>)/.test(lines[i]) && !isList(lines[i]) &&
             !(lines[i].includes('|') && i + 1 < lines.length && isTableSep(lines[i + 1]))) para.push(lines[i++]);
      if (!para.length) { out.push('<p>' + inline(lines[i++]) + '</p>'); continue; }
      out.push('<p>' + para.map(inline).join('<br>') + '</p>');
    }
    return out.join('');
  }

  // ---- Terjemahan antarmuka (EN) ----
  const norm = t => t.replace(/\s+/g, ' ').trim();
  function tr(text) {
    const D = window.IDN_EN;
    if (lang !== 'en' || !D || typeof text !== 'string') return text;
    const key = norm(text);
    if (!key) return text;
    let out = D.exact[key];
    if (out == null) {
      for (const [a, b] of D.prefix) if (key.startsWith(a)) { const rest = key.slice(a.length); out = b + (D.exact[rest] ?? rest); break; }
    }
    if (out == null) {
      for (const [re, b] of D.patterns) if (re.test(key)) { out = key.replace(re, b); break; }
    }
    if (out == null) return text;
    const lead = text.match(/^\s*/)[0], tail = text.match(/\s*$/)[0];
    return lead + out + tail;
  }
  // Isi milik pengguna (chat, memori, catatan, kode) tidak diterjemahkan.
  const SKIP = 'script,style,pre,code,.md,.text,.mem-text,[data-raw],[contenteditable]';
  const ATTRS = ['placeholder', 'title', 'aria-label', 'alt'];
  function trNode(n) {
    if (n.nodeType === 3) {
      const p = n.parentElement;
      if (!p || p.closest(SKIP) || p.tagName === 'TEXTAREA') return;
      const v = tr(n.nodeValue);
      if (v !== n.nodeValue) n.nodeValue = v;
      return;
    }
    if (n.nodeType !== 1 || n.closest(SKIP)) return;
    for (const a of ATTRS) if (n.hasAttribute(a)) { const v = tr(n.getAttribute(a)); if (v !== n.getAttribute(a)) n.setAttribute(a, v); }
    if (n.tagName === 'INPUT' && (n.type === 'button' || n.type === 'submit') && n.value) n.value = tr(n.value);
    const w = document.createTreeWalker(n, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT, {
      acceptNode: c => c.nodeType === 1 && c.matches(SKIP) ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT,
    });
    let c; while ((c = w.nextNode())) {
      if (c.nodeType === 3) { if (c.parentElement.tagName === 'TEXTAREA') continue; const v = tr(c.nodeValue); if (v !== c.nodeValue) c.nodeValue = v; continue; }
      for (const a of ATTRS) if (c.hasAttribute(a)) { const v = tr(c.getAttribute(a)); if (v !== c.getAttribute(a)) c.setAttribute(a, v); }
    }
  }
  if (lang === 'en') {
    // Pesan galat dari server ikut berbahasa Inggris.
    const _fetch = window.fetch.bind(window);
    window.fetch = (input, init) => {
      init = init || {};
      try {
        const url = new URL(typeof input === 'string' ? input : input.url, location.href);
        if (url.origin === location.origin) {
          const h = new Headers(init.headers || (input instanceof Request ? input.headers : undefined));
          h.set('X-IDNBot-Lang', 'en');
          init = Object.assign({}, init, { headers: h });
        }
      } catch {}
      return _fetch(input, init);
    };
    const _c = window.confirm.bind(window), _a = window.alert.bind(window), _p = window.prompt.bind(window);
    window.confirm = m => _c(trLines(m));
    window.alert = m => _a(trLines(m));
    window.prompt = (m, d) => _p(trLines(m), d);
    function trLines(m) { return String(m).split('\n').map(tr).join('\n'); }
    const start = () => {
      if (!window.IDN_EN) return;
      document.title = tr(document.title);
      trNode(document.body);
      root.classList.remove('i18n-pending');
      new MutationObserver(ms => {
        for (const m of ms) {
          if (m.type === 'characterData') trNode(m.target);
          else if (m.type === 'attributes') { if (m.target.nodeType === 1) trNode(m.target); }
          else for (const a of m.addedNodes) trNode(a);
        }
      }).observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ATTRS });
    };
    document.addEventListener('DOMContentLoaded', start);
  }

  const IDN = window.IDN = {
    markdown,
    esc: s => escMd(String(s ?? '')),
    lang, tr,
    token() { try { return sessionStorage.getItem('idnbot-token') || ''; } catch { return ''; } },
    setToken(t) { try { sessionStorage.setItem('idnbot-token', t); } catch {} },
    headers(extra) { const t = IDN.token(); return Object.assign({}, extra || {}, t ? { Authorization: 'Bearer ' + t } : {}); },
    showSidebar() { document.body.removeAttribute('data-shell'); },
    // Tab halaman: hanya satu kelompok kartu tampil sekaligus agar halaman
    // tidak memanjang. defs = [[label, id, id…], …]; tautan #id membuka tab-nya.
    pageTabs(defs, before) {
      const groups = defs.map(([label, ...ids]) => ({ label, ids, els: ids.map(i => document.getElementById(i)).filter(Boolean) })).filter(g => g.els.length);
      if (!groups.length) return;
      const bar = document.createElement('nav'); bar.className = 'ptabs'; bar.setAttribute('role', 'tablist');
      groups.forEach((g, i) => { const b = document.createElement('button'); b.type = 'button'; b.setAttribute('role', 'tab'); b.textContent = g.label; b.dataset.i = i; bar.append(b); });
      (before || groups[0].els[0]).before(bar);
      const key = 'idn-tab:' + location.pathname;
      const find = id => groups.findIndex(g => g.ids.includes(id));
      const show = (i, scroll) => {
        groups.forEach((g, j) => g.els.forEach(e => { e.hidden = j !== i; }));
        bar.querySelectorAll('button').forEach((b, j) => b.setAttribute('aria-selected', String(j === i)));
        try { sessionStorage.setItem(key, i); } catch {}
        window.dispatchEvent(new Event('resize'));
        if (scroll) { const t = document.getElementById(location.hash.slice(1)); if (t) t.scrollIntoView({ block: 'start' }); }
      };
      bar.onclick = e => { const b = e.target.closest('button'); if (!b) return; show(+b.dataset.i); history.replaceState(null, '', location.pathname); };
      const fromHash = () => { const i = location.hash ? find(location.hash.slice(1)) : -1; if (i >= 0) show(i, true); return i >= 0; };
      window.addEventListener('hashchange', fromHash);
      if (!fromHash()) { let i = 0; try { i = +sessionStorage.getItem(key) || 0; } catch {} show(i < groups.length ? i : 0); }
    },
  };

  async function health() {
    const dot = document.getElementById('health-dot'), txt = document.getElementById('health-text');
    if (!dot) return;
    try {
      const r = await fetch('/healthz', { cache: 'no-store' });
      const ok = r.ok;
      dot.className = 'dot ' + (ok ? 'ok' : 'bad');
      let ver = '';
      try { ver = (await r.json()).version || ''; } catch {}
      txt.textContent = ok ? 'IDNBot berjalan' + (ver ? ' · ' + ver : '') : 'IDNBot bermasalah';
      if (ok && IDN.token()) {
        try {
          const u = await fetch('/api/v1/update', { headers: IDN.headers(), cache: 'no-store' });
          const s = u.ok ? await u.json() : null;
          let a = document.getElementById('upd-link');
          if (s && s.available) {
            if (!a) { a = document.createElement('a'); a.id = 'upd-link'; a.className = 'upd-link'; a.href = '/about#update-card'; txt.parentElement.after(a); }
            a.textContent = '🆕 v' + s.latest + ' tersedia — perbarui';
          } else if (a) a.remove();
        } catch {}
      }
    } catch { dot.className = 'dot bad'; txt.textContent = 'IDNBot tidak terjangkau'; }
  }
  // ---- Masuk lewat Google/GitHub atau Telegram (kode 6 angka) ----
  async function setupTelegramLogin() {
    const box = document.getElementById('login'), tokIn = document.getElementById('login-token'), tokBtn = document.getElementById('login-btn');
    if (!box || !tokIn || !tokBtn || box.dataset.tg) return;
    let m;
    try { m = await (await fetch('/api/v1/auth/methods', { cache: 'no-store' })).json(); } catch { return; }
    const accounts = (m && m.oauth) || [];
    if (!m || (!m.telegram && !accounts.length)) return;
    box.dataset.tg = '1';
    const card = box.querySelector('.card') || box;
    // Pindahkan isian token ke bagian "Masuk dengan token dashboard".
    let wrap = tokIn.parentElement;
    if (wrap === card) { wrap = document.createElement('div'); wrap.className = 'login-token-row'; tokIn.before(wrap); wrap.append(tokIn, tokBtn); }
    const alt = document.createElement('details'); alt.className = 'login-alt';
    alt.innerHTML = '<summary>Masuk dengan token dashboard</summary>';
    wrap.before(alt); alt.append(wrap);
    const lead = card.querySelector('.lead');
    if (lead) lead.textContent = m.telegram ? 'Kami akan mengirim kode masuk ke Telegram pemilik.' : 'Masuk dengan akun yang diizinkan pemilik.';
    if (accounts.length) {
      const oa = document.createElement('div'); oa.className = 'oauth-login';
      const icon = { google: 'G', github: '🐙' };
      accounts.forEach(a => {
        const b = document.createElement('button'); b.type = 'button'; b.className = 'oauth-btn oauth-' + a.id;
        const i = document.createElement('span'); i.className = 'oauth-ic'; i.textContent = icon[a.id] || '🔑';
        b.append(i, document.createTextNode('Masuk dengan ' + a.label));
        b.onclick = () => {
          const rem = oa.querySelector('.oauth-remember').checked ? '1' : '0';
          location.href = '/auth/' + encodeURIComponent(a.id) + '/start?remember=' + rem + '&next=' + encodeURIComponent(location.pathname + location.search);
        };
        oa.append(b);
      });
      const r = document.createElement('label'); r.className = 'check';
      r.innerHTML = '<input type="checkbox" class="oauth-remember" checked> Ingat perangkat ini (30 hari)';
      oa.append(r);
      if (m.telegram) { const or = document.createElement('div'); or.className = 'login-or'; or.textContent = 'atau'; oa.append(or); }
      alt.before(oa);
    }
    if (!m.telegram) return;
    const tg = document.createElement('div'); tg.className = 'tg-login';
    tg.innerHTML =
      '<button type="button" class="tg-send">📨 Kirim kode ke Telegram</button>' +
      '<div class="tg-step hidden">' +
        '<div class="hint tg-where"></div>' +
        '<input class="tg-code" inputmode="numeric" autocomplete="one-time-code" maxlength="7" placeholder="123456" aria-label="Kode masuk">' +
        '<label class="check"><input type="checkbox" class="tg-remember" checked> Ingat perangkat ini (30 hari)</label>' +
        '<button type="button" class="tg-verify">Masuk</button>' +
        '<button type="button" class="ghost small tg-resend">Kirim ulang kode</button>' +
      '</div>' +
      '<div class="msg bad hidden tg-msg"></div>';
    alt.before(tg);
    const $q = c => tg.querySelector(c);
    const say = (t, kind) => { const e = $q('.tg-msg'); e.className = 'msg ' + (kind || 'bad') + ' tg-msg' + (t ? '' : ' hidden'); e.textContent = t || ''; };
    const post = async (url, body) => {
      const r = await fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body || {}) });
      const j = await r.json().catch(() => ({}));
      if (!r.ok) throw new Error((j.error && (j.error.message || j.error)) || ('HTTP ' + r.status));
      return j;
    };
    const send = async () => {
      const b = $q('.tg-send'); b.disabled = true; say('');
      try {
        const r = await post('/api/v1/auth/code');
        $q('.tg-step').classList.remove('hidden'); b.classList.add('hidden');
        $q('.tg-where').textContent = 'Kode dikirim ke Telegram' + (r.bot ? ' lewat @' + r.bot.replace(/^@/, '') : '') + '. Berlaku 5 menit.';
        $q('.tg-code').value = ''; $q('.tg-code').focus();
      } catch (e) { say(e.message); }
      b.disabled = false;
    };
    const verify = async () => {
      const code = $q('.tg-code').value.replace(/\D/g, '');
      if (code.length !== 6) { say('Masukkan 6 angka dari Telegram.'); return; }
      const v = $q('.tg-verify'); v.disabled = true; say('');
      try {
        const remember = $q('.tg-remember').checked;
        const r = await post('/api/v1/auth/verify', { code, remember });
        try { sessionStorage.setItem('idnbot-token', r.token); if (remember) localStorage.setItem('idnbot-session', r.token); else localStorage.removeItem('idnbot-session'); } catch {}
        const lo = document.getElementById('logout-btn'); if (lo) lo.classList.remove('hidden');
        tokIn.value = r.token; tokBtn.click(); // lanjutkan alur masuk halaman ini
      } catch (e) { say(e.message); v.disabled = false; }
    };
    $q('.tg-send').onclick = send;
    $q('.tg-resend').onclick = send;
    $q('.tg-verify').onclick = verify;
    $q('.tg-code').addEventListener('input', e => { if (e.target.value.replace(/\D/g, '').length === 6) verify(); });
    $q('.tg-code').addEventListener('keydown', e => { if (e.key === 'Enter') verify(); });
  }

  document.addEventListener('DOMContentLoaded', () => {
    setupTelegramLogin();
    health();
    setInterval(health, 20000);
    const quit = document.getElementById('quit-btn');
    if (quit) quit.onclick = async () => {
      if (!confirm('Hentikan IDNBot? Bot tidak akan membalas pesan Telegram sampai dijalankan lagi.')) return;
      try {
        const r = await fetch('/api/v1/shutdown', { method: 'POST', headers: IDN.headers() });
        if (!r.ok) throw new Error(r.status === 401 ? 'masuk ke dashboard dulu' : 'HTTP ' + r.status);
        document.querySelector('.main').innerHTML =
          '<div class="page narrow"><div class="card"><h2>IDNBot dihentikan</h2>' +
          '<p class="lead">Jalankan lagi lewat ikon <b>IDNBot</b> di Desktop (atau <code>idnbot.exe</code>), lalu muat ulang halaman ini.</p></div></div>';
        const dot = document.getElementById('health-dot');
        if (dot) { dot.className = 'dot bad'; document.getElementById('health-text').textContent = 'dihentikan'; }
      } catch (e) { alert('Gagal menghentikan: ' + e.message); }
    };
  });
})();
