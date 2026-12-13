## Roadmap to v1.0

> Indonesian version: [ROADMAP.md](../ROADMAP.md)

Where things stand: **v0.68** — all of P0, P1, and P2 are done, plus further
features (learning from experience, the new Home page, the Usage menu with
cost-source details, the /cuaca command), the whole **Team collaboration**
plan (parallel work, handoff, inbox, team templates, sign-in with
Google/GitHub), and three lessons from Paperclip (agent history, atomic
mission claims, goal context). CI runs the tests with the race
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
  (see the [trial checklist](#trial-checklist-toward-v10) below).
- P1 done (v0.40–v0.44), P2 done (v0.45–v0.48). Further features and team
  collaboration: v0.49–v0.66.

### Trial checklist toward v1.0

v1.0 is declared when every box below is ticked in real use on the STB (and
the Android items on a phone), **without opening a terminal** unless stated.
Failed items are logged as issues, fixed, and tested again.

**A. Everyday use** (through Telegram)

- [ ] Send "ingat: I like answers as bullet points" → the next answers use
      bullet points, also the next day.
- [ ] Ask "every day at 7 am send today's weather" → it shows up under
      **Missions → Schedules** and the weather message arrives on time two
      days in a row.
- [ ] Give the mission "draft 10 blog post ideas about frugal living" → the
      mission finishes in the background and the result is sent to Telegram.
- [ ] Ask "What did we talk about yesterday?" → the answer matches
      yesterday's chat.
- [ ] Send a voice message and a photo of a document → both are understood.
- [ ] A risky tool (e.g. reading a web page) asks for approval, and replying
      "setuju" in Telegram lets it continue.

**B. Teamwork**

- [ ] **Agents → 🧩 Team templates → Set up team** → the agents are created
      and a group chat with its lead opens.
- [ ] Ask for work with several parts ("split this between Researcher,
      Analyst, and Writer, then combine") → the parts show up at the same time
      on the **Team board**, then the results are combined.
- [ ] Ask "have Researcher look into …, let me know later" → IDNBot answers
      right away and the ✉️ reply follows.
- [ ] Handoff: ask for a task that suits another agent → that agent answers;
      `/utama` in Telegram goes back to IDNBot.

**C. STB resilience**

- [ ] Unplug the STB and power it on again → IDNBot starts by itself and
      Telegram answers within 2 minutes, with no data lost.
- [ ] Cut the internet for 10 minutes and reconnect → IDNBot recovers by
      itself and messages sent during the outage still get answered.
- [ ] Runs 7 days untouched → no crash restarts (the **System** page), memory
      stays under 100 MB.
- [ ] Updating through **About IDNBot → Update now** works, and settings,
      memories, and agents stay intact.
- [ ] Daily backups are made automatically. One backup is restored on another
      computer (a laptop), not on the STB, and is complete.
- [ ] A month's cost stays under the cap; the 80% warning arrives when the
      cap is lowered temporarily for the test.

**D. Access & security**

- [ ] The dashboard opens from a phone through the domain address, signing in
      with a Telegram code; a "sign-in from outside" notice reaches Telegram.
- [ ] **Sign out all devices** makes the phone sign in again.

**E. Old Android phone** (optional for v1.0, with a separate Telegram bot)

- [ ] Installing with `deploy/android.sh` works (note the brand, Android
      version, and `uname -m`).
- [ ] IDNBot still answers after the screen has been off for 1 hour and after
      the phone restarts (with Termux:Boot).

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

### Team collaboration (kept as light as possible)

Agents work as a team without adding weight: IDNBot stays one Go program and
one SQLite file.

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

### Lessons from Paperclip

[Paperclip](https://github.com/paperclipai/paperclip) (MIT) is a *control
plane* for "companies" of AI agents: Node.js + Postgres, hundreds of tables.
Its ideas were taken only as far as needed, still in one Go binary + SQLite:

| # | Paperclip idea | In IDNBot | Status |
|---|---|---|---|
| 1 | Governance with rollback | Agent configuration history + restore | ✅ v0.67.0 |
| 2 | Atomic task checkout | Atomic mission claims (resume/create/cancel) | ✅ v0.68.0 |
| 3 | Goal ancestry | Delegated work carries the mission/schedule/original goal | ✅ v0.68.0 |
| 4 | Routines → tickets | Already there: schedules create tasks + `task_runs` | ✅ earlier |
| 5 | Allowed / Ask / Off action permissions | Already there: per-tool rules | ✅ earlier |

Not taken: adapters to external coding agents (Claude Code, Codex) and
worktree/sandbox execution — in line with "deliberately not built" above;
multi-company and multi-level org charts — overkill for a personal assistant.
