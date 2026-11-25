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

  const NAV = [
    { href: '/', ico: '🏠', label: 'Beranda' },
    { href: '/chat', ico: '💬', label: 'Chat' },
    { href: '/agents', ico: '🤖', label: 'Agent' },
    { href: '/memory', ico: '🗂️', label: 'Memori' },
    { href: '/skills', ico: '🧩', label: 'Skill' },
    { href: '/tools', ico: '🔧', label: 'Tools' },
    { href: '/models', ico: '🧠', label: 'Model AI' },
    { href: '/setup', ico: '⚙️', label: 'Pengaturan' },
  ];
  const path = location.pathname.replace(/\/+$/, '') || '/';
  const el = document.getElementById('sidebar');
  if (el) {
    el.className = 'sidebar';
    const nav = NAV.map(n => {
      const active = (n.href === '/' ? path === '/' : path.startsWith(n.href)) ? ' class="active" aria-current="page"' : '';
      return '<a href="' + n.href + '"' + active + '><span class="ico">' + n.ico + '</span>' + n.label + '</a>';
    }).join('');
    el.innerHTML =
      '<a class="brand" href="/"><img class="logo" src="/assets/logo.png" alt=""><div><b>IDNBot</b><span class="tagline">Ultralight · Supersmart · Effortless</span></div></a>' +
      '<button class="icon menu-btn" id="menu-btn" aria-label="Menu">☰</button>' +
      '<nav class="nav">' + nav + '</nav>' +
      '<div class="sidebar-foot">' +
      '<nav class="nav"><a href="/about"' + (path === '/about' ? ' class="active" aria-current="page"' : '') + '><span class="ico">ℹ️</span>Tentang IDNBot</a></nav>' +
      '<div class="status-line"><span class="dot" id="health-dot"></span><span id="health-text">memeriksa…</span></div>' +
      '<div class="row"><button class="ghost small" id="theme-btn"></button>' +
      '<button class="ghost small danger" id="quit-btn" title="Hentikan IDNBot">⏻ Hentikan</button></div>' +
      '<a class="credit" href="https://agung.my.id" target="_blank" rel="noopener">dikembangkan oleh agung.my.id</a>' +
      '</div>';
    document.getElementById('menu-btn').onclick = () => el.classList.toggle('open');
    document.getElementById('theme-btn').onclick = () => setTheme(root.dataset.theme === 'dark' ? 'light' : 'dark');
    setTheme(root.dataset.theme);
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

  const IDN = window.IDN = {
    markdown,
    token() { try { return sessionStorage.getItem('idnbot-token') || ''; } catch { return ''; } },
    setToken(t) { try { sessionStorage.setItem('idnbot-token', t); } catch {} },
    headers(extra) { const t = IDN.token(); return Object.assign({}, extra || {}, t ? { Authorization: 'Bearer ' + t } : {}); },
    showSidebar() { document.body.removeAttribute('data-shell'); },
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
    } catch { dot.className = 'dot bad'; txt.textContent = 'IDNBot tidak terjangkau'; }
  }
  document.addEventListener('DOMContentLoaded', () => {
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
