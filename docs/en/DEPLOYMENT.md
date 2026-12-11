# Deploying IDNBot — VPS guide

> Indonesian version: [DEPLOYMENT.md](../DEPLOYMENT.md)

No dedicated IPv4 needed: the Telegram channel (long polling to
api.telegram.org) and the model APIs are outbound — port forwarding is not
required either if the dashboard is reached through an SSH tunnel.

## 0. Pick a server size

IDNBot itself is very light (measured 24 Nov 2026, production binary):
16.8 MB binary, about 15 MB of RAM idle and about 26 MB under load (200 chats
+ 100 memories + 1 evaluation), under 1 second of CPU for that load, and a
0.24 MB database. What is heavy is a **local AI model** (Ollama), if used:

| Option | Minimum spec | Configuration |
|---|---|---|
| **A. All models through APIs** (recommended, lightest) | 1 vCPU, 512 MB–1 GB RAM, 5–10 GB disk | `IDNBOT_LOCAL_MODEL=0` + API key (Claude and/or Vikey) |
| B. API + local embeddings (vector memory) | 1–2 vCPU, 2 GB RAM | A + Ollama + `IDNBOT_EMBED=1` (`qwen3-embedding:0.6b` about 1 GB) |
| C. API + local chat model | 2 vCPU, 4 GB RAM (e.g. VPS Pro D-011) | `IDNBOT_LOCAL_MODEL=1` + `ollama pull qwen3:4b` (slow on CPU) |

You can test on your own laptop first (no VPS): Telegram only needs an
outgoing connection. Stop the laptop instance before running on the VPS — one
bot token may only be used by one process.

## 1. Prepare the VPS

1. Order a VPS matching the option above (e.g. VPS Pro at vpshosting.id for
   option C). Choose Ubuntu 24.04 LTS.
2. SSH into the VPS as root.
3. Install Go 1.27.4 + Caddy:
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

## 2. Build and install

```sh
git clone https://github.com/agungmyid-git/idnbot.git
cd idnbot
CGO_ENABLED=0 go build -o idnbot ./cmd/idnbot
sudo ./deploy/install.sh ./idnbot
sudo nano /etc/idnbot/idnbot.env   # fill in IDNBOT_AUTH_TOKEN + API keys + rates
sudo systemctl enable --now idnbot
curl localhost:47200/healthz        # {"status":"ok"}
```

## 3. TLS + domain (optional, for a remote dashboard)

1. Point a subdomain (e.g. `idnbot.example.com`) at the VPS IP.
2. Copy `deploy/Caddyfile` to `/etc/caddy/Caddyfile` and change the domain.
3. `sudo systemctl reload caddy`
4. Open `https://idnbot.example.com` — sign in with the token.

Without a domain, reach the dashboard through an SSH tunnel:
`ssh -L 47200:127.0.0.1:47200 root@<vps>` then open `http://localhost:47200`.

## 4. Telegram channel (the main channel)

1. In Telegram, open **@BotFather** → `/newbot` → give it a name and a
   username (must end in `bot`). Keep the token it gives you — it is SECRET.
2. Set it in `/etc/idnbot/idnbot.env`: `IDNBOT_TELEGRAM_TOKEN=<token>`, then
   `sudo systemctl restart idnbot`.
3. Open a chat with your bot and send `/id` → the bot replies with your
   Telegram user ID (a number).
4. Set `IDNBOT_TELEGRAM_ALLOW=<user ID>` (the first ID is the owner; add other
   IDs separated by commas if needed), restart again.
5. Send "hello" → the bot replies. The Telegram section of the dashboard
   should show `connected`.

Security note: only private chats from user IDs on the allowlist are
processed — groups, channels, and other people are ignored. Approvals are
answered with "setuju" (approve) / "tolak" (reject). Scheduled reports, the
80% cost alert, evaluation reports, and new skill drafts (tap
`/skill_ok_<id>` to approve) are sent to the owner's chat. If the token
leaks: `/revoke` in @BotFather, replace the token in the env file, restart.

## 5. Post-deploy checks

- `curl localhost:47200/healthz` → ok
- Dashboard: sign in with the token, send the chat "hello", check the task
  completed.
- `POST /api/v1/backup` → a backup is created.
- Message the Telegram bot → it replies; send a risky task (e.g. read a web
  page if `IDNBOT_WEB_FETCH=1`) → reply "setuju" → the task continues.
- `sudo journalctl -u idnbot -f` — no repeating errors.

## Rollback

1. Stop the service: `sudo systemctl stop idnbot`.
2. Restore the database from a backup: copy the backup file to
   `/opt/idnbot/idnbot.db`.
3. Install the previous binary (from `git checkout <tag/commit>` + build).
4. `sudo systemctl start idnbot` and check healthz.
