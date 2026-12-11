## Roadmap to v1.0

> Indonesian version: [ROADMAP.md](../ROADMAP.md)

Where things stand: **v0.60** — all of P0, P1, and P2 are done, plus further
features (learning from experience, the new Home page, the Usage menu with
cost-source details, the /cuaca command). CI runs the tests with the race
detector. The Syra LP research moved to a separate add-on (branch
`addon/syra-lp`) and will be reconsidered after v1.0. What remains is everyday use testing
before declaring v1.0. v1.0 means *stable for everyday use without opening a
terminal*: easy to install and update, data kept safe, and a configuration
format that no longer keeps changing.

Estimates are in **sessions** (one session ≈ one development conversation
with Claude, about 1–3 hours) and include testing.

### P0 — required before v1.0

| # | Feature | Why | Estimate |
|---|---|---|---|
| 1 | ✅ **Automatic updates** (v0.21.0): binary releases on GitHub Releases + an "Update" button in the dashboard | Every update used to need a manual `git pull` and `go build` | 2 sessions |
| 2 | ✅ **Installer for Armbian set-top boxes / Linux** (v0.28.0: `sudo ./idnbot install`): a one-line script + a systemd service (starts automatically, restarts on crash) | Main target: a 2 GB set-top box as a 24-hour server | 1 session |
| 3 | ✅ **Backup & restore from the dashboard** (v0.22.0): download/upload backups, scheduled backups to another folder (e.g. Google Drive) | Backups could be made but not restored from the UI | 1 session |
| 4 | ✅ **Safe dashboard access from outside** (v0.39.0: Tailscale Serve, repeated-login lockout, notices for logins from outside, "Sign out all devices"): Tailscale/Cloudflare Tunnel guide + a stronger sign-in page | A set-top box has no screen; the dashboard must be opened from a laptop/phone | 1 session |
| 5 | ✅ **Format freeze** (v0.24.0): versioned configuration migration, bilingual server error messages, full user documentation | A condition for "stable" — updates must not break old data | 1–2 sessions |

### P1 — very useful

| # | Feature | Why | Estimate |
|---|---|---|---|
| 6 | ✅ **MCP over stdio** (v0.43.0) (running local MCP servers, e.g. `npx …`) | Most popular MCP servers use stdio, not HTTP | 1 session |
| 7 | ✅ **Images & photos** (v0.42.0) from Telegram (vision models) | Photos of documents, whiteboards, receipts | 1 session |
| 8 | ✅ **Web search** (v0.41.0) (the `web_search` tool, e.g. Brave/Tavily/SearXNG) | It could only read URLs that were already known | 1 session |
| 9 | ✅ **Developer agent** (v0.44.0): IDNBot records ideas/bugs to the vault and creates GitHub issues to work on | A first step toward "developing itself" while staying under control | 1 session |
| 10 | ✅ **Periodic reports** (v0.40.0): a weekly summary of costs, tasks, and new notes to Telegram | Monitoring without opening the dashboard | 0.5 session |

### P2 — later

| # | Feature | Estimate |
|---|---|---|
| 11 | ✅ Telegram voice messages → text (v0.45.0) | 1 session |
| 12 | ✅ Scanned PDFs — read directly by models that support PDFs (v0.46.0) | 1 session |
| 13 | ✅ Calendar & email integration through MCP — a guide (v0.45.0) | 1 session |
| 14 | ✅ Multiple users with separate memory per person — guest mode (v0.47.0) | 2 sessions |
| 15 | ✅ Extra channels: official WhatsApp through the Cloud API (v0.48.0); Discord postponed (needs websockets) | 2 sessions |

### Total estimate

- **P0 (required for v1.0)** — all done. Remaining for v1.0: real-use trials
  (see the trial checklist).
- P1 done (v0.40–v0.44), P2 done (v0.45–v0.48). Further features: v0.49–v0.58.

### Already done (from the idea list)

- [x] Version & build status page: the **About IDNBot** menu and `/healthz` (version + commit)
- [x] Memory management: the **Memory** menu (view, add, edit, delete, test recall)
- [x] Development log per release: automatic notes in `IDNBot/Rilis/` in the vault (v0.20.0)
- [x] Vault write test: the **Test write** button → `IDNBot/tes-koneksi.md` (v0.20.0)

### Extra features toward v1.0 (filtered: light · smart · easy)

| # | Feature | Status |
|---|---|---|
| 1 | One-command installer + systemd service | ✅ v0.28.0 |
| 2 | Search across all past chats (FTS5) | ✅ v0.29.0 |
| 3 | Automatic summaries of long conversations (saves tokens) | ✅ v0.29.0 |
| 4 | Schedules in plain language ("every Monday at 7") | ✅ v0.30.0 |
| 5 | Create an agent from one sentence | ✅ v0.31.0 |
| 6 | Agents asking each other for help (`ask_agent`) | ✅ v0.32.0 |
| 7 | Missions: one goal, worked on to completion in the background | ✅ v0.33.0 |
| 8 | Approval levels + "always approve this tool" | ✅ v0.34.0 |
| 9 | People profiles + nightly memory tidy-up | ✅ v0.35.0 |
| 10 | Dashboard installable on a phone (PWA) | ✅ v0.31.0 |
| 11 | Ollama detection + free models during setup | ✅ v0.36.0 |
| 12 | Webhooks that trigger agents | ✅ v0.38.0 |
| 13 | Encrypted secrets + masked before reaching the model | ✅ v0.37.0 |
| 14 | Learning from experience: new skills & skill fixes after tasks | ✅ v0.49.0 |

### Team collaboration (inspired by OpenBot, kept as light as possible)

Concepts taken from [OpenBot](https://github.com/nightly-labs/openbot)
(an Electron desktop app under a noncommercial license — no code copied).
IDNBot stays one Go program and one SQLite file.

| # | Feature | Status |
|---|---|---|
| 1 | Split work in parallel across agents (`delegate`) + concurrency limit | ✅ v0.62.0 |
| 2 | Team board: who works on what, status, results | ✅ v0.62.0 |
| 3 | Hand a conversation over to another agent (`handoff`) | ✅ v0.63.0 |
| 4 | Groups with a lead: `@name` goes straight to members with no model call, otherwise the lead splits the work | ✅ v0.63.0 |
| 5 | Agent-to-agent mailbox (async, replies return to the conversation) | ✅ v0.64.0 |
| 6 | One-click team templates (e.g. Research → Write → Review) + agents as Markdown files | ✅ v0.65.0 |
| 7 | Dashboard sign-in with Google/GitHub (OAuth) | ✅ v0.66.0 |

Deliberately not built: unofficial WhatsApp/Discord libraries (heavy), heavy
coding agents (≥512 MB RAM), agents that install system packages or control
the computer (risky), a separate desktop app (heavy), and many sandbox
backends (too complex for a personal assistant).
