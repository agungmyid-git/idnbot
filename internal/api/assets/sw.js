// IDNBot — service worker minimal agar dashboard bisa dipasang di HP.
// Selalu ambil dari jaringan (data selalu baru); salinan kerangka hanya
// dipakai bila IDNBot tidak terjangkau. API tidak pernah disimpan.
const CACHE = 'idnbot-shell-v2';
const SHELL = ['/assets/app.css', '/assets/app.js', '/assets/i18n-en.js', '/assets/icon-192.png'];

self.addEventListener('install', e => {
  e.waitUntil(caches.open(CACHE).then(c => c.addAll(SHELL)).then(() => self.skipWaiting()));
});
self.addEventListener('activate', e => {
  e.waitUntil(caches.keys()
    .then(keys => Promise.all(keys.filter(k => k !== CACHE).map(k => caches.delete(k))))
    .then(() => self.clients.claim()));
});

const OFFLINE = `<!doctype html><html lang="id"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1"><title>IDNBot — tidak terjangkau</title>
<style>body{font-family:system-ui,sans-serif;background:#fff;color:#1f2937;display:grid;place-items:center;min-height:100vh;margin:0;padding:16px;text-align:center}
@media (prefers-color-scheme:dark){body{background:#111827;color:#e5e7eb}}button{font:inherit;padding:8px 16px;border-radius:8px;border:0;background:#2563eb;color:#fff}</style></head>
<body><div><img src="/assets/icon-192.png" width="72" height="72" alt="">
<h1 style="font-size:20px">IDNBot tidak terjangkau</h1>
<p>Pastikan perangkat IDNBot menyala dan HP ada di jaringan yang sama.<br><i>IDNBot can't be reached — check that it's running and you're on the same network.</i></p>
<button onclick="location.reload()">Coba lagi / Retry</button></div></body></html>`;

self.addEventListener('fetch', e => {
  const req = e.request;
  const url = new URL(req.url);
  if (req.method !== 'GET' || url.origin !== location.origin || url.pathname.startsWith('/api/')) return;
  if (req.mode === 'navigate') {
    e.respondWith(fetch(req).catch(() => new Response(OFFLINE, { headers: { 'Content-Type': 'text/html; charset=utf-8' } })));
    return;
  }
  if (url.pathname.startsWith('/assets/')) {
    e.respondWith(fetch(req).then(res => {
      if (res.ok && SHELL.includes(url.pathname)) { const copy = res.clone(); caches.open(CACHE).then(c => c.put(req, copy)); }
      return res;
    }).catch(() => caches.match(req, { ignoreSearch: true })));
  }
});
