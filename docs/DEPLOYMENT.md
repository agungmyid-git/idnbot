# Deployment IDNBot — Panduan VPS

> English version: [en/DEPLOYMENT.md](en/DEPLOYMENT.md)

Tanpa IPv4 dedicated: kanal Telegram (long polling ke api.telegram.org) dan
API model bersifat outbound — port forwarding pun tidak wajib bila dashboard
diakses lewat SSH tunnel.

## 0. Pilih spesifikasi server

IDNBot sendiri sangat ringan (terukur 24 Nov 2026, biner produksi):
biner 16,8 MB, RAM ±15 MB saat diam dan ±26 MB di bawah beban (200 chat +
100 memori + 1 evaluasi), CPU < 1 detik untuk beban itu, database 0,24 MB.
Yang berat adalah **model AI lokal** (Ollama), bila dipakai:

| Pilihan | Spek minimum | Konfigurasi |
|---|---|---|
| **A. Semua model lewat API** (disarankan, paling ringan) | 1 vCPU, 512 MB–1 GB RAM, 5–10 GB disk | `IDNBOT_LOCAL_MODEL=0` + API key (Claude dan/atau Vikey) |
| B. API + embedding lokal (memori vektor) | 1–2 vCPU, 2 GB RAM | A + Ollama + `IDNBOT_EMBED=1` (`qwen3-embedding:0.6b` ±1 GB) |
| C. API + model chat lokal | 2 vCPU, 4 GB RAM (mis. VPS Pro D-011) | `IDNBOT_LOCAL_MODEL=1` + `ollama pull qwen3:4b` (lambat di CPU) |

Uji pertama bisa di laptop sendiri (tanpa VPS): Telegram hanya butuh
koneksi keluar. Hentikan instance laptop sebelum menjalankan di VPS — satu
token bot hanya boleh dipakai satu proses.

## 1. Siapkan VPS

1. Pesan VPS sesuai pilihan di atas (mis. VPS Pro vpshosting.id untuk
   pilihan C). Pilih Ubuntu 24.04 LTS.
2. SSH ke VPS sebagai root.
3. Pasang Go 1.27.4 + Caddy:
   ```sh
   apt update && apt install -y curl git
   curl -L https://go.dev/dl/go1.27.4.linux-amd64.tar.gz -o /tmp/go.tgz
   tar -C /usr/local -xzf /tmp/go.tgz
   echo 'export PATH=$PATH:/usr/local/go/bin' >> /root/.bashrc
   export PATH=$PATH:/usr/local/go/bin
   apt install -y debian-keyring debian-archive-keyring apt-transport-https
   curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
   curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | tee /etc/apt/sources.list.d/caddy-stable.list
   apt update && apt install -y caddy
   ```

## 2. Build dan pasang

```sh
git clone https://github.com/agungmyid-git/idnbot.git
cd idnbot
CGO_ENABLED=0 go build -o idnbot ./cmd/idnbot
sudo ./deploy/install.sh ./idnbot
sudo nano /etc/idnbot/idnbot.env   # isi IDNBOT_AUTH_TOKEN + kunci API + tarif
sudo systemctl enable --now idnbot
curl localhost:47200/healthz        # {"status":"ok"}
```

## 3. TLS + domain (opsional, untuk dashboard jarak jauh)

1. Arahkan subdomain (mis. `idnbot.example.com`) ke IP VPS.
2. Salin `deploy/Caddyfile` ke `/etc/caddy/Caddyfile`, ganti domainnya.
3. `sudo systemctl reload caddy`
4. Buka `https://idnbot.example.com` — masuk dengan token.

Tanpa domain, dashboard diakses lewat SSH tunnel:
`ssh -L 47200:127.0.0.1:47200 root@<vps>` lalu buka `http://localhost:47200`.

## 4. Kanal Telegram (kanal utama)

1. Di Telegram, buka **@BotFather** → `/newbot` → beri nama dan username
   (harus berakhiran `bot`). Simpan token yang diberikan — ini RAHASIA.
2. Isi di `/etc/idnbot/idnbot.env`: `IDNBOT_TELEGRAM_TOKEN=<token>`, lalu
   `sudo systemctl restart idnbot`.
3. Buka chat dengan bot-mu, kirim `/id` → bot membalas user ID Telegram-mu
   (angka).
4. Isi `IDNBOT_TELEGRAM_ALLOW=<user ID>` (ID pertama = pemilik; tambah ID
   lain dipisah koma bila perlu), restart lagi.
5. Kirim "halo" → bot membalas. Status di dashboard bagian Telegram harus
   `connected`.

Catatan keamanan: hanya chat pribadi dari user ID di allowlist yang
diproses — grup, kanal, dan orang lain diabaikan. Approval dibalas dengan
"setuju"/"tolak". Laporan terjadwal, alert biaya 80%, laporan evaluasi, dan
draf skill baru (ketuk `/skill_ok_<id>` untuk menyetujui) dikirim ke chat
pemilik. Bila token bocor: `/revoke` di @BotFather, ganti
token di env, restart.

## 5. Verifikasi pasca-deploy

- `curl localhost:47200/healthz` → ok
- Dashboard: login token, kirim chat "halo", cek task completed.
- `POST /api/v1/backup` → backup dibuat.
- Kirim pesan ke bot Telegram → bot membalas; kirim tugas berisiko (mis.
  baca halaman web bila `IDNBOT_WEB_FETCH=1`) → balas "setuju" → tugas lanjut.
- `sudo journalctl -u idnbot -f` — tidak ada error berulang.

## Rollback

1. Hentikan service: `sudo systemctl stop idnbot`.
2. Pulihkan database dari backup: salin berkas backup ke `/opt/idnbot/idnbot.db`.
3. Pasang biner versi sebelumnya (dari `git checkout <tag/commit>` + build).
4. `sudo systemctl start idnbot` dan verifikasi healthz.
