# Keamanan IDNBot

*English below.*

## Melaporkan celah keamanan

Menemukan celah keamanan di IDNBot? **Jangan laporkan lewat Issue publik**,
karena pengguna lain bisa diserang sebelum perbaikannya terbit.

Laporkan secara pribadi lewat
[**Security → Report a vulnerability**](https://github.com/agungmyid-git/idnbot/security/advisories/new)
di halaman GitHub IDNBot. Hanya pengelola yang bisa membacanya.

Sertakan bila bisa:

- versi IDNBot (kiri bawah dashboard, atau `/healthz`) dan sistem operasinya;
- langkah untuk memunculkan masalahnya;
- dampaknya menurut Anda (mis. kunci API bisa dibaca, tool berjalan tanpa
  persetujuan).

Yang bisa Anda harapkan:

- balasan pertama dalam **7 hari**;
- perbaikan untuk celah serius diterbitkan secepatnya, biasanya sebagai versi
  PATCH yang sampai ke pengguna lewat pembaruan otomatis;
- nama Anda dicantumkan di catatan rilis bila Anda mau.

Mohon beri waktu sampai perbaikan terbit sebelum membagikan detail celah ke
publik.

## Versi yang didukung

Hanya **versi terbaru**. Perbaikan keamanan tidak dibuat untuk versi lama;
perbarui lewat dashboard (Tentang → Perbarui).

## Cakupan

Yang termasuk:

- program IDNBot dan dashboard-nya (`cmd/`, `internal/`);
- skrip pemasangan di `deploy/` (termasuk `android.sh`);
- proses rilis dan pembaruan otomatis.

Yang tidak termasuk:

- celah di layanan pihak ketiga (Telegram, penyedia model AI, GitHub), kecuali
  IDNBot memakainya dengan cara yang tidak aman;
- serangan yang butuh akses penuh ke komputer pengguna sejak awal;
- dashboard yang sengaja dibuka ke internet tanpa token oleh pemiliknya.

## Rancangan keamanan singkat

- Dashboard hanya mendengarkan di `127.0.0.1`. Akses dari luar hanya lewat
  proxy (Tailscale, Cloudflare Tunnel, Caddy) dan selalu wajib token.
- Permintaan dengan nama host selain `localhost` dan permintaan lintas situs
  ditolak, untuk mencegah DNS rebinding dan CSRF dari situs jahat.
- Tindakan berisiko menunggu persetujuan pemilik.
- Rahasia (kunci API, token) disimpan di perangkat pengguna dan tidak dikirim
  ke mana pun selain penyedianya.

Rincian: [docs/SECURITY.md](docs/SECURITY.md) · [English](docs/en/SECURITY.md).

---

# IDNBot Security

## Reporting a vulnerability

Please **do not open a public issue** for security problems.

Report privately via
[**Security → Report a vulnerability**](https://github.com/agungmyid-git/idnbot/security/advisories/new)
on the IDNBot GitHub page. Only the maintainer can read it.

Include, if you can: the IDNBot version (bottom-left of the dashboard, or
`/healthz`) and OS, steps to reproduce, and the impact you expect.

You can expect a first reply within **7 days**, a fix for serious issues as
soon as possible (usually a PATCH release delivered through auto-update), and
credit in the release notes if you want it. Please allow time for the fix to
ship before disclosing details publicly.

## Supported versions

Only the **latest release** receives security fixes.

## Scope

In scope: the IDNBot program and dashboard (`cmd/`, `internal/`), the install
scripts in `deploy/`, and the release and auto-update process.

Out of scope: vulnerabilities in third-party services (Telegram, model
providers, GitHub) unless IDNBot uses them unsafely; attacks that already
require full access to the user's computer; dashboards deliberately exposed to
the internet without a token.
