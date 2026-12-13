# IDNBot User Guide

IDNBot is a personal AI assistant that runs on your own device — laptop,
set-top box, or VPS. You talk to it through **Telegram** or the **dashboard**
in your browser. It remembers what matters to you, works with the AI models
you choose, and always asks before doing anything risky.

> Versi Bahasa Indonesia: [PANDUAN.md](PANDUAN.md)

Contents:

1. [Installing](#1-installing)
2. [First setup](#2-first-setup)
3. [The dashboard at a glance](#3-the-dashboard-at-a-glance)
4. [Chatting: Telegram and Chat](#4-chatting-telegram-and-chat)
5. [Agent team](#5-agent-team)
6. [Memory and the Obsidian vault](#6-memory-and-the-obsidian-vault)
7. [Skills and tools](#7-skills-and-tools)
8. [AI models, costs, and token usage](#8-ai-models-costs-and-token-usage)
9. [Approvals and security](#9-approvals-and-security)
10. [Backups and moving computers](#10-backups-and-moving-computers)
11. [Updates](#11-updates)
12. [Troubleshooting](#12-troubleshooting)

---

## 1. Installing

**Windows (recommended):** download two files from the latest
[Releases](https://github.com/agungmyid-git/idnbot/releases) page:

- `idnbot-vX.Y.Z-windows-amd64.exe` → rename to **`idnbot.exe`**
- `idnbot-vX.Y.Z-windows-amd64-bg.exe` → rename to **`idnbot-bg.exe`**
  (windowless version that runs in the background)

Put both in one folder (e.g. `C:\Users\Name\idnbot`) and run `idnbot.exe`.
Your browser opens the setup page automatically.

Building from source? Follow [INSTALL-WINDOWS.md](INSTALL-WINDOWS.md).

**Linux / Armbian set-top box / Raspberry Pi / VPS** — pick the file for your
processor (check with `uname -m`): `aarch64` → `linux-arm64`, `armv7l` →
`linux-arm` (32-bit), `x86_64` → `linux-amd64`. Copy it to the device, then:

```bash
chmod +x idnbot
sudo ./idnbot install
```

IDNBot installs itself as a service: program in `/opt/idnbot/bin`, data in
`/opt/idnbot/data`, starts at boot, restarts if it stops, and can update itself
from the dashboard. An existing install's folders and data are reused.
Options: `--dir`, `--data`, `--user`, `--port`, `--dry-run`.

Open the dashboard from your laptop through an SSH tunnel:
`ssh -L 47200:localhost:47200 user@device`, then `http://localhost:47200`.
Also: `sudo ./idnbot service` (status), `journalctl -u idnbot -f` (logs),
`sudo /opt/idnbot/bin/idnbot uninstall` (remove the service; data is kept).

**Android phone (old 32-bit phones included)** — through Termux + Debian, no
root needed. Steps and script: [en/ANDROID.md](en/ANDROID.md).

All IDNBot data lives in the folder the program runs from:

| File / folder | Contents |
|---|---|
| `idnbot.config.json` | Settings; tokens & API keys inside are **encrypted** |
| `idnbot.key` | Key that unlocks the secrets in `idnbot.config.json` — keep together, never share |
| `idnbot.db` | Database: memories, conversations, agents, costs, schedules |
| `skills/` | Skills you installed |
| `files/` | Files you sent (PDFs, etc.) |
| `backups/` | Backups |
| `idnbot.log` | Work log (for troubleshooting) |

## 2. First setup

The setup page (`http://localhost:47200/setup`) has 5 steps:

1. **Telegram bot** — in Telegram, search for **@BotFather**, send `/newbot`,
   give it a name and a username ending in `bot`. Paste the token and click
   **Check**.
2. **Owner** — send any message (e.g. `halo`) to your bot, then click
   **This is me** next to your name. Only the owner can chat and approve
   actions.
3. **AI model** — pick a provider (OpenRouter, Vikey, Kenari, Claude, OpenAI, Gemini,
   DeepSeek, Groq, Ollama, …) or enter your own: name, endpoint, API key,
   model ID. Click **Test connection**. Token prices are optional.
   **Want it free?** If Ollama runs on this computer, click **Use Ollama
   (free)**; providers marked 🆓 have free models or quotas.
4. **Cost limit & mode** — monthly cost cap (Rp). *Light mode* is recommended
   for laptops, set-top boxes, and small VPSs.
5. **Save & run** — copy the **dashboard token** shown and keep it in a
   password manager. It signs you in from other browsers and is shown only
   once.

Every setting can be changed later in **Settings**.

**Signing in to the dashboard:** click **📨 Send code to Telegram**, then type
the 6 digits the bot sends to your Telegram (valid for 5 minutes). Tick
*Remember this device* to stay signed in for 30 days. The dashboard token
still works under *Sign in with the dashboard token*. **Sign out** is at the
bottom left.

**Sign in with Google or GitHub** (optional, handy when you open the
dashboard away from home):

1. Create an OAuth client.
   - Google: [Google Cloud Console](https://console.cloud.google.com/apis/credentials)
     → *Create credentials* → *OAuth client ID* → *Web application*.
   - GitHub: *Settings* → *Developer settings* → *OAuth Apps* → *New OAuth
     App*.
2. Set the callback URL to the dashboard address plus
   `/auth/google/callback` or `/auth/github/callback`, e.g.
   `https://bot.example.com/auth/github/callback`.
3. Put the Client ID and Secret in IDNBot's env file (see
   `deploy/idnbot.env.example`). Never paste them in a chat or commit them to
   Git.
4. Set `IDNBOT_LOGIN_ALLOW` to the emails or GitHub usernames allowed in,
   e.g. `me@gmail.com,github:myname`. Every other account is refused.
5. If the dashboard is reached through a domain or proxy, set
   `IDNBOT_PUBLIC_URL` (e.g. `https://bot.example.com`) so the callback URL
   is right.
6. Restart IDNBot. The sign-in screen then shows **Sign in with Google** or
   **Sign in with GitHub**.

This needs the dashboard token (`IDNBOT_AUTH_TOKEN` or the first-run setup).

## 3. The dashboard at a glance

Open `http://localhost:47200`. Menus on the left:

| Menu | What it's for |
|---|---|
| **Home** | Welcome page: a **Needs your attention** bar (approvals, new version, alerts), status, quick actions, highlights, and what's new |
| **Chat** | Chat from the browser, call agents with `@name`, groups |
| **Usage** | Cost, tokens, and requests by day/model/agent/provider/source, recent tasks & costs with details |
| **Agents** | Create and configure your agent team |
| **Missions** | **Missions** tab (big goals worked on in the background) and **Schedules** tab (recurring automatic prompts) |
| **Memory** | What IDNBot remembers |
| **Skills** | Install/disable ready-made expertise |
| **Tools** | Agent capabilities, Obsidian vault, GitHub, MCP servers, advanced settings |
| **AI Models** | Providers and models per tier, with prices |
| **System** | CPU, RAM, disk, temperature, 30-day history, health checks, Telegram alerts, **Data & backups**, remote access |
| **Settings** | Telegram bot, owner, cost cap, light mode |
| **About** | Every feature explained, version, and **Updates** |

Bottom left: IDNBot status, the **Dark/Light** button, the **🇬🇧 EN / 🇮🇩 ID**
language button, **Sign out** (when signed in from a browser), and **Stop**. You can **collapse** the sidebar for a wider page:
hover over it and click **«** — it becomes an icon rail (menu names appear on hover);
expand it again with **»**.

## 4. Chatting: Telegram and Chat

Message your Telegram bot, or use **Chat** in the dashboard. IDNBot replies
in the language you write in.

Useful commands:

| Write | Result |
|---|---|
| `ingat: I prefer short answers` | Saved to Memory |
| `@writer make a caption …` | Calls a specific agent |
| `remind me every Monday at 7 about the meeting` | Creates a recurring schedule |
| `/skill-name …` | Uses a specific skill |
| `/id` (Telegram) | Shows your user ID |
| `setuju` / `selalu` / `tolak` (Telegram) | Approve / always approve this tool / reject a request (change rules in Tools) |

Search old chats with the **Search all conversations…** box on the Chat page,
or just ask ("what did we discuss last week about X?"). Long conversations are
summarized automatically so IDNBot keeps the older context.

Send **files** (PDF, TXT, MD, CSV, max 20 MB) straight to the Telegram bot or
with the 📎 button in Chat, then ask for a summary or analysis. Scanned
(image-only) PDFs are detected automatically and sent straight to models that
can read PDFs (e.g. Claude, GPT-4o/4.1, Gemini via OpenRouter).

**Photos & images**: send a photo to the Telegram bot (or a JPG/PNG/WebP image
via 📎) — receipts, documents, whiteboards, screenshots — then ask about it.
This needs a model that can see images (e.g. Claude, GPT-4o/4.1, Gemini,
Qwen-VL, Ollama `gemma3`/`qwen2.5vl`); if the model can't, IDNBot tells you.
Tip: a photo of a document also works if your model can't read PDFs.

## 5. Agent team

**Agents** → **New agent**. Fastest: write one sentence in
**✨ Describe the agent you want** (e.g. "an agent that plans budget trips")
and click **Draft it for me** — the form fills in for you to review. You can
also start from a template. Each agent has:

- **Role & instructions** — how it works and its tone.
- **Model** — *Automatic* (recommended) or a specific model.
- **Skills & tools** — all, or a selection.
- **Memory** — *Shared* (main memory), *Private* (its own notes), or *Off*.
- **Monthly cap** — a cost limit just for this agent.

**Details & activity** (link on the agent card) shows its working status
(*Working*, *Waiting for approval*, *Ready*), this month's cost against its cap,
a 30-day cost chart, models used, task history (click to open the
conversation), private memory, and configuration. The **History** tab keeps
every version of the agent's configuration (last 50) with the fields that
changed; click **Restore this version** if a recent change made the agent work
worse. Restores are recorded too, so they can be undone.

Call it in Chat or Telegram with `@name`. For a discussion between several
agents, create a **New group** in Chat: members answer in turn.

### Agents working together

- **Asking** — an agent can ask a more expert agent (the `ask_agent` tool,
  up to 3 times per task).
- **Splitting work** — for work with several parts, an agent splits it
  across several agents at once (the `delegate` tool). All parts run **at the
  same time**, then the results are combined. Just ask in Chat, e.g. "split
  this between Researcher, Analyst and Writer and combine the results".
  Up to 4 parts per call and 8 per task.
- Receiving agents only use safe tools and cannot split work again, so no
  approval pops up midway and costs cannot spiral.
- Parts handed out (and questions and messages) carry the **big goal**: the
  mission goal, the schedule prompt, or your original request in the
  conversation — so the receiving agent knows what its part is for. Webhook
  tasks don't get this context because their content is data from an outside
  service.
- **Messaging without waiting** — for long work, an agent sends a message to
  another agent (the `message_agent` tool) and answers you right away. The
  recipient works in the background; its reply lands in the conversation as
  "✉️ Balasan untuk …" (and is sent via Telegram when the conversation is
  not from the dashboard). Up to 3 messages per task.
- **Handing over** — when the whole chat suits a specialist better, the
  agent hands it over (the `handoff` tool). The receiving agent answers your
  message right away, and your next messages go to it. On Telegram, send
  `/utama` to return to IDNBot; on the dashboard, start a new chat or pick
  another agent.
- **Groups with a lead** — when creating a group, pick a **Lead**. Messages
  without a mention are answered by the lead only, who splits work across
  members when needed and combines the results. `@name` goes straight to
  that member, `@semua` (or `@everyone`) to all members. Without a lead,
  all members answer in turn.
- The **Team board** (**Agents** menu, below the agent list; background
  messages marked ✉️ and cancellable) shows who is
  working on what, its status, and each part's result.
- How many agents may work at once is set by `IDNBOT_TEAM_PARALLEL`
  (default 3). Lower it to 1–2 on a set-top box or with tight API quotas.
- **Team templates** (**Agents** menu → **🧩 Team templates**): press
  **Set up team**. IDNBot creates the agents at once, then opens a group
  chat with its lead. The available templates are:
  - **Content Team** (Research → Write → Review)
  - **Research & Analysis Team** (Find → Calculate → Summarize)
  - **Teacher Team** (lesson plan → practice questions → review)

  An existing agent with the same ID is reused and never overwritten.
- **Agents as Markdown files**: open an agent's settings → **⬇️ Export
  .md** to download it. To add an agent from a file: **New agent** →
  **📄 Import from a Markdown file**. The format is:

  ```markdown
  ---
  name: Tax Expert
  emoji: 🧾
  role: Answers tax questions
  memory: shared          # shared | private | off
  tools: web_search       # empty = all tools
  ---
  Answer briefly and cite the rule.
  ```

## 6. Memory and the Obsidian vault

**Memory** holds facts, preferences, and instructions about you (max 500
characters each, unlimited count). Every message automatically uses the 5
most relevant memories. Use **Test recall** to see which ones are used.

The **Obsidian vault** (Tools → Obsidian vault) turns your Obsidian notes into
structured memory: IDNBot indexes notes, `[[links]]`, backlinks, aliases, and
tags, then brings relevant notes plus the notes linked to them.

- IDNBot only **writes** in the `IDNBot/` subfolder of your vault.
- Appending to your own notes always asks for approval.
- **Test write** checks that the vault folder is writable.
- Each new IDNBot version logs its release notes in `IDNBot/Rilis/`.

## 7. Skills and tools

**Skills** are ready-made instructions for specific tasks. **Skills** →
**Add skill** → paste a GitHub link (repository, folder, or `SKILL.md`) →
**Fetch** → review the preview → **Install skill**. Only install from sources
you trust.

**Tools** are agent capabilities:

| Tool | Approval |
|---|---|
| Time & date, save/search memory, read files, read skills | Automatic |
| Search/read Obsidian notes, write notes in the IDNBot folder | Automatic |
| Read GitHub issues/PRs/files | Automatic |
| Read web pages, download PDFs from links | Asks for approval |
| Append to your notes, create GitHub issues/comments | Asks for approval |
| Tools from MCP servers not marked *trusted* | Asks for approval |

**GitHub**: Tools → GitHub → tick *Enable*. For private repositories, add a
fine-grained token with the least permissions possible.

**MCP servers**: Tools → MCP servers → enter a name and address
(`https://…/mcp`) → **Test** → **Add to list** → **Save**.

## 8. AI models, costs, and token usage

**AI Models**: add providers, fetch their model lists, and set **tiers**:

| Tier | Used for |
|---|---|
| 0 | Very short messages |
| 1 | Casual chat |
| 2 | Analysis & summaries |
| 3 | Code & heavy tasks |
| 4 | Flagship — only on request |

The second model in a tier is the fallback if the first fails. Enter a price
per million tokens so its cost is counted; without a price, cost is neither
counted nor capped.

The **Usage** menu shows cost, requests, and input/output tokens for the
date range you pick (Today, 7 days, 30 days, This month, Last month, or custom
dates), with a daily chart and a breakdown by date, model, agent, provider,
or **source** (Telegram, evaluation, schedule, chat summary, etc.). Click a day
to see which models were used.

In **Recent tasks** and **Recent costs**, every row is labelled with its
source. Click a row to see the prompt, result, steps, and cost per model call.
Questions like "Berapa 17 dikali 23?" labelled **Evaluation** are built-in
quality tests (Tools → Periodic evaluation), not your prompts. Questions from
one evaluation run are grouped into a single "Automatic evaluation" row; click
it to see results per model tier.

The monthly cap (Settings) stops paid models when it runs out; you get a
Telegram alert at 80%.

## 9. Approvals and security

- Risky actions wait for approval in the **Needs your attention** bar on **Home** or in Telegram
  (reply `setuju` / `tolak`). Requests expire after 24 hours.
- IDNBot only listens on the computer it runs on (`127.0.0.1`); from a phone
  or another laptop, open it via Tailscale Serve (see *Open from your phone via
  Tailscale*). Sign
  in with a one-time code sent to the owner's Telegram (max 3 codes per 10
  minutes; 5 wrong tries void the code), or with the dashboard token.
- Personal data and secrets are masked before they reach the AI model:
  emails, phone numbers, API keys (OpenAI/Claude/OpenRouter, GitHub, Google,
  AWS, Slack, Groq), Telegram bot tokens, JWTs, private keys, written
  passwords/PINs (`password: …`), and all of IDNBot's own tokens/keys — the
  model only sees `[RAHASIA]`. A local model (Ollama) gets the text as-is
  because the data never leaves the computer.
- Tokens & API keys in `idnbot.config.json` are stored **encrypted**
  (AES-256-GCM); the key lives in `idnbot.key` (mode 0600) in the same folder.
  If the settings file is shared by accident without `idnbot.key`, the secrets
  stay safe. Backups "with settings" include both.
- Document content and tool results are treated as data, not instructions.
- **Never share** your bot token, API keys, dashboard token, or
  `idnbot.config.json`. If the bot token leaks, regenerate it with `/revoke`
  in @BotFather.

## 10. Backups and moving computers

**System → Data & backups tab**:

- **Back up now** creates one `.zip` file with the database and skills. Tick
  *Include settings & API keys* when moving computers.
- **Daily automatic backups** are on by default (last 10 kept). Fill in
  *Also copy to folder* with a Google Drive/OneDrive folder for a cloud copy.
- **Restore**: click *Restore* on a backup, or **Upload backup…** from another
  computer. IDNBot shows what's inside, creates a **safety backup** of the
  current state, then reloads with the backup's data.

Moving to another computer (e.g. laptop → set-top box): back up with settings →
install IDNBot on the new computer → finish a short setup → **Upload
backup…** → tick *Also restore settings* → **Restore now**.

## 11. Updates

IDNBot checks for new versions every 6 hours and tells you on Telegram. Open
**About IDNBot → Updates → Update now**: IDNBot downloads the new program,
verifies its checksum, swaps it in, and restarts itself. Your data and
settings are kept.

If the IDNBot repository is private, add a GitHub token (*Contents: Read*) in
Tools → GitHub so updates can be downloaded.

## 12. Troubleshooting

| Symptom | Try |
|---|---|
| The dashboard won't open | Make sure IDNBot is running (Desktop icon), then open `http://localhost:47200`. If the port is taken, IDNBot uses the next one — check `idnbot.log`. |
| "Sign in to IDNBot" keeps appearing | Click **Send code to Telegram**. If Telegram isn't connected, use the dashboard token (see `auth_token` in `idnbot.config.json`). |
| Sign out every device | Change the dashboard token (`auth_token`) — all sign-in sessions end immediately. |
| Telegram doesn't reply | Home → Telegram status should say *connected* (details in System → Checks). Office/public networks sometimes block Telegram; try a phone hotspot. |
| "Model price not set" | Add the price in AI Models, or leave it (cost isn't counted). |
| The vault isn't indexed | The path must be the folder containing `.obsidian`. Click **Reindex**. |
| A PDF can't be read | Scanned PDFs aren't supported yet (needs OCR). |
| Update failed: repository not found | Private repository → add a GitHub token in Tools. |
| IDNBot refuses to start: "made by a newer IDNBot" | The data/settings come from a newer version. Install the latest version, or restore an older backup. |

Still stuck? Check `idnbot.log` in the IDNBot folder, or open an issue on
GitHub.

### Open from your phone via Tailscale

1. On the IDNBot computer/STB (with Tailscale installed & signed in), run once:
   `sudo tailscale serve --bg 47200` (dashboard port; the exact command is in
   **System → Remote access**).
2. On your phone/laptop: install the Tailscale app, sign in with the same
   account, open `https://<device-name>.<tailnet>.ts.net`.
3. Sign in with a Telegram code, tick **Remember me**, then install it as an
   app (📲).

IDNBot still only listens on `127.0.0.1` — no ports are opened to the
internet. Every remote sign-in is reported to Telegram; 10 failures in 10
minutes lock that address for 15 minutes. Suspicious? **System → Sign out all
devices**. To turn off: `sudo tailscale serve --https=443 off`.

### Via your own domain (Cloudflare Tunnel)

If the dashboard is opened via a public domain (e.g. `https://idnbot.yourdomain.com`)
with Cloudflare Tunnel (`cloudflared` on the IDNBot device, pointing to
`http://localhost:<port>`), it is reachable from the whole internet — so:

- Make sure dashboard sign-in is on (it always is after browser setup).
  Without it IDNBot refuses all remote access.
- Sign in with a Telegram code; 10 failures lock that address for 15 minutes
  and you're notified. Every remote sign-in is reported too.
- The first-time setup page can never be opened via the domain — only from the
  device itself.
- Webhooks can be called by internet services via
  `https://idnbot.yourdomain.com/hook/…`.
- Extra layer (optional, recommended): *Cloudflare Access* (email/Google login
  in front of the dashboard) — exclude the `/hook/` path so webhooks still work.

### Webhooks — triggered by other services

**Tools → Webhooks**: enter a name, pick an agent, write instructions (e.g.
"Summarize this contact form message in 3 points and suggest a reply"), click
**Create webhook**, then copy the URL (shown only once). Other services send a
`POST` with JSON or text to it; the result goes to Telegram. Add `?wait=1` to
get the answer directly. IDNBot only listens on `127.0.0.1`: scripts on the
same computer can call it directly; from the internet you need a reverse proxy
(e.g. Caddy on a VPS) or a tunnel (e.g. Cloudflare Tunnel).

### WhatsApp (official Cloud API)

Needs a public HTTPS address (e.g. a domain via Cloudflare Tunnel) and a Meta
developer account.

1. developers.facebook.com → create an app (Business) → add the **WhatsApp**
   product → API Setup: note the **Phone number ID**; create a **permanent
   access token** via a System User (Business Settings).
2. App settings → Basic: note the **App secret**.
3. IDNBot → Tools → **💬 WhatsApp (official)**: enter the Phone number ID,
   access token, app secret, and **allowed numbers** (format 628…, first
   number = owner; others use guest mode). Save.
4. Meta → WhatsApp → Configuration → Webhook: paste
   `https://yourdomain/wa/webhook` and the **verify token** shown on that
   card, then subscribe to **messages**.

Text messages for now; photos, voice, and files stay on Telegram. Every
incoming message's signature (app secret) is checked — forged messages are
rejected. With Cloudflare Access, exclude `/wa/webhook` (and `/hook/`).
Conversation pricing follows Meta's WhatsApp Business terms.

### Other users (family/team)

Add other people's Telegram user IDs in Settings (comma-separated; the
**first** ID is the owner). They use IDNBot in **guest mode**:

- their own memory (`ingat:` and memories saved by agents are only theirs);
- no access to your memories, people profiles, vault, chats, schedules, or
  missions;
- safe tools only (time, their own memory, files they send) — no internet,
  GitHub, schedules, missions, or approvals;
- a monthly cost limit per person (default Rp10,000; change it in Tools →
  Advanced settings, or `IDNBOT_GUEST_CAP`).

Their usage appears in the weekly report; their memories show in Memory with a
👥 badge.

### Voice messages (Telegram)

Send a voice message to the bot — IDNBot first replies with the transcript
(🎤 "…"), then:

- **A short voice note (≤ 1 minute) you record directly** → treated as a
  command and handled like a normal message.
- **A forwarded voice message**, an **audio file**, or a **recording over 1
  minute** → treated as content: IDNBot only sends the transcript and asks
  what to do. Reply e.g. "summarize" or "what are the action items?".
- **A voice message with a caption** → the caption is the command for its
  transcript, e.g. caption "summarize in 3 points".

Needs a **Groq** provider
(model `whisper-large-v3-turbo`, free quota available) or **OpenAI** in AI
Models; chosen automatically (Groq first). Max 10 minutes per message. Turn off
with `IDNBOT_TRANSCRIBE=0`.

### Weather today (/cuaca)

Type **/cuaca** on Telegram or WhatsApp for your default city's weather, or
**/cuaca Bandung** for another city. It answers instantly (no AI model, no
cost): current conditions & temperature, today's range, chance of rain,
humidity, and wind — data from Open-Meteo (free, no API key). Set the default
city in **Tools → Advanced → Default weather city** (or `IDNBOT_WEATHER_CITY`).
Plain questions like "will it rain in Bogor today?" are answered with the
`weather_today` tool too.

### Calendar & email via MCP

IDNBot doesn't ship its own calendar/email integrations (to stay light); use
**MCP servers** — in Tools → MCP servers:

1. **HTTP MCP services** — many automation services and calendar/email
   providers now offer an MCP address (`https://…/mcp`) after you connect your
   account on their site. Paste the address + token, click **Test**.
2. **Local MCP servers** — search for "Google Calendar", "Gmail", "Outlook",
   or "CalDAV/IMAP" in an MCP server directory (e.g.
   `github.com/modelcontextprotocol/servers`), then paste the command
   (`npx -y …` or `uvx …`). Follow that server's login steps (usually once,
   storing a token on the IDNBot computer).

Safe setup: leave the server **untrusted** at first (every action asks), then
set **Always approve** only for read tools (e.g. "list events"), keeping
send-email/create-event tools on **Ask first**. Examples: *"what's on my
calendar tomorrow?"*, *"draft a reply to Rina's last email"*, or a schedule
*"every weekday at 6 am: summarize today's agenda"*.

### People profiles & automatic memory tidy-up

In **Memory**, the **People** type stores profiles of people you know
(`Rina: coworker, handles the monthly report`). Whenever the name comes up,
the profile is used. Every night (02:30) IDNBot updates profiles from that
day's chats and merges duplicate memories; a summary goes to Telegram. Click
**Tidy up now** to run it any time, or turn it off with `IDNBOT_MEMORY_TIDY=0`.

### Learning from experience (skills that grow)

After a **non-trivial** task finishes (several tool uses, a failure that was
overcome, or a correction from you such as "no, it should be…"), IDNBot
writes down the lesson as:

- a **new skill**, when no skill covers that kind of task yet, or
- an **improvement** to the skill the task used, e.g. a missing step. The
  previous version is kept.

Choose the mode in **Tools → Advanced → 🧠 Learn from experience**:

- **Ask first** (default): the lesson is sent to Telegram and used after you
  tap `/skill_ok_…` (or reject with `/skill_no_…`).
- **Automatic**: used right away; IDNBot tells you and offers `/skill_off_…`
  to undo (improvements go back to the previous version). This mode also
  applies to scheduled skill drafts from recurring requests.
- **Off**.

All lessons appear under **Skills → 🧠 Lessons & skill proposals**, with Use,
Reject, or Restore previous version buttons. The same safety rules apply:
skills never add tool permissions, and lessons containing passwords, tokens,
or IP addresses are rejected. Simple tasks never call the model, and lessons
are capped at 4 per day.

### Missions — big jobs in the background

**Missions** → write the goal (e.g. "research 5 small business ideas, compare
them, then recommend one") → choose the agent and cost limit → **Start
mission**. IDNBot plans the steps, works through them one by one, then sends
the final report to Telegram. From chat just write *"work on this in the
background: …"*. A stopped mission (cost limit reached or IDNBot shut down)
can be continued with **Resume**. Pressing Resume twice (or from the
dashboard and Telegram at once) is safe: the mission is only worked on once.

### Install the dashboard on your phone

- **Android (Chrome):** open the dashboard → ⋮ menu → *Install app* /
  *Add to Home screen*.
- **iPhone/iPad (Safari):** Share → *Add to Home Screen*.
- On a laptop, a **📲 Install app** button appears at the bottom left when available.

A full install (own window) needs an HTTPS or `localhost` address. Over a home
network address (`http://192.168.…`), Android creates a regular shortcut,
while iPhone still opens full screen.
