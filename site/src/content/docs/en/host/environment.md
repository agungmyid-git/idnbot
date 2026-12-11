---
title: Environment variables
description: Every IDNBOT_* setting and its default.
---

Most users never need this list: the setup page and the dashboard menus write
settings to `idnbot.config.json`. Environment variables are useful on servers
(e.g. `/etc/idnbot/idnbot.env`, see [Server / VPS](../vps/)) and
for advanced settings.

Sources in order, later wins: defaults → `idnbot.config.json` → environment
variables. For on/off settings, `1` means on and `0` means off.

## Basics

| Variable | Default | Meaning |
|---|---|---|
| `IDNBOT_PORT` | `47200` | Dashboard and API port. When set, IDNBot does not move to another port if this one is busy |
| `IDNBOT_DB_PATH` | `idnbot.db` | SQLite database file |
| `IDNBOT_CONFIG_PATH` | `idnbot.config.json` | Settings file written by the setup page |
| `IDNBOT_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |
| `IDNBOT_LOG_FILE` | — | Write the log to this file. Without a terminal (e.g. `idnbot-bg.exe`) it goes to `idnbot.log` |
| `IDNBOT_AUTH_TOKEN` | — | Bearer token for the dashboard and API. **Required on a VPS** |
| `IDNBOT_GOOGLE_CLIENT_ID` / `IDNBOT_GOOGLE_CLIENT_SECRET` | — | Google OAuth client for the **Sign in with Google** button. Callback: dashboard address + `/auth/google/callback` |
| `IDNBOT_GITHUB_CLIENT_ID` / `IDNBOT_GITHUB_CLIENT_SECRET` | — | GitHub OAuth App for the **Sign in with GitHub** button. Callback: dashboard address + `/auth/github/callback` |
| `IDNBOT_LOGIN_ALLOW` | — | **Required** when Google/GitHub sign-in is used: verified emails or `github:name` allowed in, comma-separated. Other accounts are always refused. If empty while a client ID is set, IDNBot refuses to start |
| `IDNBOT_PUBLIC_URL` | — | Public dashboard address (e.g. `https://bot.example.com`) so the callback address is right behind a domain or proxy |
| `IDNBOT_TZ` | system zone | Time zone for schedules. If the system clock is UTC (common on boxes and VPSes), `Asia/Jakarta` is used |
| `IDNBOT_IPV4` | `0` | `1` = all outgoing connections use IPv4 |
| `IDNBOT_NO_BROWSER` | `0` | `1` = do not open the browser on the first run |

## Telegram & WhatsApp

| Variable | Default | Meaning |
|---|---|---|
| `IDNBOT_TELEGRAM_TOKEN` | — | Bot token from @BotFather. Empty = Telegram off |
| `IDNBOT_TELEGRAM_ALLOW` | — | User IDs allowed to chat, comma-separated. The first ID is the owner |
| `IDNBOT_TELEGRAM_API` | `https://api.telegram.org` | Your own Bot API server (or for testing) |
| `IDNBOT_TRANSCRIBE` | on | `0` = turn off voice message transcription |
| `IDNBOT_WA_TOKEN` | — | WhatsApp Cloud API access token |
| `IDNBOT_WA_PHONE_ID` | — | Phone number ID |
| `IDNBOT_WA_APP_SECRET` | — | App secret (checks incoming message signatures) |
| `IDNBOT_WA_VERIFY_TOKEN` | — | Webhook verify token |
| `IDNBOT_WA_ALLOW` | — | Allowed numbers (format `628…`); the first is the owner |
| `IDNBOT_GUEST_CAP` | `10000` | Monthly spending limit per guest user (Rp) |

WhatsApp turns on when all five `IDNBOT_WA_*` variables are set. See
[WhatsApp](../../use/whatsapp/).

## AI models

| Variable | Default | Meaning |
|---|---|---|
| `IDNBOT_ANTHROPIC_API_KEY` | — | Claude API key from the Claude Console. A Claude Pro/Max subscription does **not** give API access |
| `IDNBOT_VIKEY_API_KEY` | — | Vikey API key |
| `IDNBOT_VIKEY_BASE_URL` | `https://api.vikey.ai/v1` | Vikey API address |
| `IDNBOT_DIRECT_API_KEY` | — | API key for an OpenAI-compatible provider |
| `IDNBOT_DIRECT_BASE_URL` | `https://api.openai.com/v1` | That provider's address |
| `IDNBOT_PRIMARY_PROVIDER` | first provider with a key | `vikey`, `anthropic`, or `direct`; the others become fallbacks |
| `IDNBOT_LOCAL_MODEL` | `1` | Tier 0 uses Ollama. `0` = use the cheapest API model (small servers) |
| `IDNBOT_OLLAMA_BASE_URL` | `http://localhost:11434` | Ollama address |
| `IDNBOT_OLLAMA_MODEL` | `qwen3:4b` | Ollama model for tier 0 |
| `IDNBOT_RATES` | — | Model rates (Rp per million tokens) as JSON, e.g. `{"model":{"input_per_1m":1080,"output_per_1m":5400}}` |
| `IDNBOT_USD_IDR` | — | Rp per USD, to compute Claude rates from official prices |
| `IDNBOT_MAX_STEPS` | `10` | Maximum model calls per task (1–100) |
| `IDNBOT_TEAM_PARALLEL` | `3` | How many agents may work at the same time in teamwork (`delegate`, `message_agent`), 1–8. Lower it to 1–2 on an STB or with a limited API quota |

Other providers (OpenRouter, Gemini, DeepSeek, Groq, etc.) are set in the
**AI models** menu. See [AI models, costs & tokens](../../use/models-costs/).

## Costs

| Variable | Default | Meaning |
|---|---|---|
| `IDNBOT_MONTHLY_CAP` | `100000` | Monthly spending cap (Rp); warning at 80% |
| `IDNBOT_TASK_CAP` | `500` | Spending cap per task (Rp) |
| `IDNBOT_COMPLEX_TASK_CAP` | `1500` | Between the per-task cap and this, a task runs with an audit note; above it, it asks for approval |

## Tools & integrations

| Variable | Default | Meaning |
|---|---|---|
| `IDNBOT_WEB_FETCH` | `0` | `1` = web page reading tool (always asks for approval) |
| `IDNBOT_WEB_SEARCH` | `1` | Web search tool |
| `IDNBOT_SEARCH_PROVIDER` | `duckduckgo` | `duckduckgo` (no key), `brave`, `tavily`, or `searxng` |
| `IDNBOT_SEARCH_KEY` | — | Search engine API key |
| `IDNBOT_SEARCH_URL` | — | SearXNG address |
| `IDNBOT_GITHUB` | `0` | `1` = GitHub tools |
| `IDNBOT_GITHUB_TOKEN` | — | GitHub token (private repositories, issues/comments); setting it also turns GitHub tools on |
| `IDNBOT_VAULT_DIR` | — | Obsidian vault folder |
| `IDNBOT_VAULT_WRITE_FOLDER` | `IDNBot` | Vault subfolder IDNBot writes to |
| `IDNBOT_FILES_DIR` | `files` | Folder for files you send |
| `IDNBOT_WEATHER_CITY` | `Jakarta` | Default city for `/cuaca` |

## Memory & skills

| Variable | Default | Meaning |
|---|---|---|
| `IDNBOT_EMBED` | `0` | `1` = meaning-based memory search through Ollama embeddings |
| `IDNBOT_EMBED_MODEL` | `qwen3-embedding:0.6b` | Embedding model (must already be pulled) |
| `IDNBOT_EMBED_MIN_SIM` | `0.5` | Similarity threshold (0–1) |
| `IDNBOT_MEMORY_TIDY` | on | `0` = turn off the nightly memory tidy-up (02:30) |
| `IDNBOT_SKILLS_DIR` | `skills` | Skills folder |
| `IDNBOT_SKILL_LEARN` | `ask` | Learning from experience: `off`, `ask`, or `auto` |
| `IDNBOT_SKILL_DRAFT_CRON` | — | Schedule for skill drafts from request patterns (5-field cron) |
| `IDNBOT_SKILL_DRAFT_TIER` | `2` | Model tier that writes drafts (0–3) |
| `IDNBOT_EVAL_CRON` | — | Schedule for model quality evaluation, e.g. `0 2 * * 0` |
| `IDNBOT_EVAL_TIERS` | `0,1,2,3` | Tiers to evaluate |

## Backups, updates & monitoring

| Variable | Default | Meaning |
|---|---|---|
| `IDNBOT_BACKUP_DIR` | `backups` | Backup folder |
| `IDNBOT_BACKUP_DAILY` | `1` | Automatic daily backup |
| `IDNBOT_BACKUP_COPY_DIR` | — | Extra copy folder (e.g. Google Drive) |
| `IDNBOT_UPDATE_CHECK` | `1` | Check for new versions periodically |
| `IDNBOT_UPDATE_REPO` | `agungmyid-git/idnbot` | Repository updates come from |
| `IDNBOT_UPDATE_API` | `https://api.github.com` | API address (GitHub Enterprise or testing) |
| `IDNBOT_MONITOR_ALERTS` | `1` | Disk, RAM, CPU, and temperature alerts to Telegram |
| `IDNBOT_WEEKLY_REPORT` | `1` | Weekly report (Monday morning) to Telegram |

Full example file for servers:
[`deploy/idnbot.env.example`](https://github.com/agungmyid-git/idnbot/blob/main/deploy/idnbot.env.example).
