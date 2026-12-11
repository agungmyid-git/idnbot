# IDNBot developer guide

> Indonesian version: [DEVELOPER.md](../DEVELOPER.md)

## Prerequisites

- **Go 1.27.4** — pinned in `go.mod` (`go` + `toolchain`). Download from
  https://go.dev/dl/ or use your system package manager. `go version` must
  print `go1.27.4`.
- **Git** to clone the repo.
- No other system dependencies: SQLite is used through `modernc.org/sqlite`
  (pure Go, no CGO), HTTP through the stdlib `net/http`.

## Setup

```sh
git clone https://github.com/agungmyid-git/idnbot.git
cd idnbot
go mod download   # download dependencies (pinned in go.sum)
go test ./...     # check: every test must pass
```

## Running

```sh
make run          # build + run on 127.0.0.1:47200
```

Configuration through the environment:

| Variable | Default | Meaning |
|---|---|---|
| `IDNBOT_CONFIG_PATH` | `idnbot.config.json` | Settings file written by the Setup page (env always wins over it) |
| `IDNBOT_NO_BROWSER` | — | `1` = do not open the browser automatically while unconfigured |
| `IDNBOT_IPV4` | — | `1` = all outgoing connections over IPv4 only (networks with broken IPv6). Diagnosis: `idnbot diag` |
| `IDNBOT_PORT` | `47200` | HTTP API port (bound to localhost). Without an explicit value and with the port in use, IDNBot tries up to 20 following ports; with an explicit value (e.g. a VPS behind Caddy) there is no fallback |
| `IDNBOT_DB_PATH` | `idnbot.db` | SQLite file path (`:memory:` for in-memory) |
| `IDNBOT_LOG_LEVEL` | `info` | Log level: debug, info, warn, error |
| `IDNBOT_VIKEY_API_KEY` | — (empty) | Vikey.ai API key; empty = vikey provider off |
| `IDNBOT_VIKEY_BASE_URL` | `https://api.vikey.ai/v1` | Vikey API base URL |
| `IDNBOT_DIRECT_API_KEY` | — (empty) | Direct API key (OpenAI-compatible) |
| `IDNBOT_DIRECT_BASE_URL` | `https://api.openai.com/v1` | Direct API base URL |
| `IDNBOT_ANTHROPIC_API_KEY` | — (empty) | Claude API key from the Claude Console (not a Claude Pro subscription); empty = anthropic provider off |
| `IDNBOT_USD_IDR` | — (empty) | Rp per USD for Claude rates from official USD prices; without it (and without `IDNBOT_RATES`) Claude calls are refused |
| `IDNBOT_PRIMARY_PROVIDER` | — (automatic) | `vikey` / `anthropic` / `direct`; empty = the first provider with an API key; the next active provider = fallback |
| `IDNBOT_LOCAL_MODEL` | `1` | `0` = no local model: tier 0 uses the cheapest API model, Ollama is not used for chat |
| `IDNBOT_OLLAMA_BASE_URL` | `http://localhost:11434` | Local Ollama base URL |
| `IDNBOT_OLLAMA_MODEL` | `qwen3:4b` | Tier 0 Ollama model (e.g. `qwen3:1.7b` for little RAM) |
| `IDNBOT_MONTHLY_CAP` | `100000` | Monthly API spending cap (Rp) |
| `IDNBOT_TASK_CAP` | `500` | Spending cap per task (Rp) |
| `IDNBOT_COMPLEX_TASK_CAP` | `1500` | Complex task cap (Rp) — between the task cap and this, a task runs + audit note; above it, the task asks for approval (the proposed cap = 2×) |
| `IDNBOT_RATES` | — (empty) | Model rates as JSON, e.g. `{"gpt-5.6-luna":{"input_per_1m":1080,"output_per_1m":5400}}` |
| `IDNBOT_TELEGRAM_TOKEN` | — (empty) | Bot token from @BotFather (SECRET); empty = Telegram channel off. The main channel |
| `IDNBOT_TELEGRAM_ALLOW` | — (empty) | Telegram user IDs (numbers, comma-separated) allowed to chat; the first ID = owner (target of reports/alerts). Send `/id` to the bot to see your ID |
| `IDNBOT_WA_TOKEN` / `IDNBOT_WA_PHONE_ID` / `IDNBOT_WA_APP_SECRET` / `IDNBOT_WA_VERIFY_TOKEN` / `IDNBOT_WA_ALLOW` | — | WhatsApp Cloud API (secrets: token, app secret, verify token); webhook at `/wa/webhook` |
| `IDNBOT_GUEST_CAP` | `10000` | Monthly spending limit (Rp) per other (guest) user on the Telegram allowlist |
| `IDNBOT_TRANSCRIBE` | `1` | `0` = turn off Telegram voice message transcription (Groq/OpenAI picked automatically from registered providers) |
| `IDNBOT_WEB_SEARCH` | `1` | `0` = turn off the web_search tool |
| `IDNBOT_SEARCH_PROVIDER` | `duckduckgo` | `duckduckgo` (no key) / `brave` / `tavily` / `searxng` |
| `IDNBOT_SEARCH_KEY` | — | Brave/Tavily API key (secret) |
| `IDNBOT_SEARCH_URL` | — | Your own SearXNG address |
| `IDNBOT_WEEKLY_REPORT` | `1` | `0` = turn off the weekly report to Telegram (Monday 07:13 in the schedule zone, no model) |
| `IDNBOT_MEMORY_TIDY` | `1` | `0` = turn off the nightly memory tidy-up (people profiles + merging duplicate memories, 02:30 in the schedule zone) |
| `IDNBOT_AUTH_TOKEN` | — (empty) | Bearer token for the dashboard + API; empty = no auth (local only; REQUIRED on a VPS) |
| `IDNBOT_GOOGLE_CLIENT_ID` / `_SECRET` | — | Google OAuth client for dashboard sign-in (both or neither) |
| `IDNBOT_GITHUB_CLIENT_ID` / `_SECRET` | — | GitHub OAuth App for dashboard sign-in (both or neither) |
| `IDNBOT_LOGIN_ALLOW` | — | Required when Google/GitHub sign-in is on: verified emails or GitHub usernames (`github:name`), comma-separated |
| `IDNBOT_PUBLIC_URL` | — | The dashboard's outside address for the OAuth callback, e.g. `https://bot.example.com`; empty = from the browser's `Host` |
| `IDNBOT_BACKUP_DIR` | `backups` | SQLite backup directory (the 7 newest are kept) |
| `IDNBOT_MAX_STEPS` | `10` | Maximum model calls per task (1–100), total across resumes after approval |
| `IDNBOT_TEAM_PARALLEL` | `3` | How many agents may work at the same time when work is split (`delegate` tool), 1–8 |
| `IDNBOT_SKILLS_DIR` | `skills` | Directory of extra Markdown skills (`*.md` or `*/SKILL.md`); missing = built-in skills only |
| `IDNBOT_EMBED` | `0` | `1` turns on hybrid memory retrieval (FTS5 + vectors) through local Ollama embeddings |
| `IDNBOT_EMBED_MODEL` | `qwen3-embedding:0.6b` | Ollama embedding model (`ollama pull` it first); changing the model = automatic re-backfill |
| `IDNBOT_EMBED_MIN_SIM` | `0.5` | Cosine similarity threshold for vector results (0–1); calibrate with the live benchmark |
| `IDNBOT_EVAL_CRON` | — (empty) | REA evaluation schedule (5-field cron, e.g. `0 2 * * 0` = Sunday 02:00); empty = manual only |
| `IDNBOT_EVAL_TIERS` | `0,1,2,3` | Tiers to evaluate (evaluation costs are recorded and count toward the cap) |
| `IDNBOT_SKILL_DRAFT_CRON` | — (empty) | Schedule for drafting skills from request patterns (5-field cron, e.g. `0 3 * * 1`); empty = manual only |
| `IDNBOT_SKILL_DRAFT_TIER` | `2` | Model tier that writes drafts (0–3) |
| `IDNBOT_WEB_FETCH` | `0` | `1` registers the `web_fetch` tool (GET public pages, SSRF-guarded); every fetch still needs approval. Also available in the Tools menu |
| `IDNBOT_VAULT_DIR` | empty | Obsidian vault folder as structured memory (indexes notes, links, backlinks, tags; `vault_*` tools). Also available in the Tools menu |
| `IDNBOT_VAULT_WRITE_FOLDER` | `IDNBot` | Vault subfolder where IDNBot writes its own notes |
| `IDNBOT_TELEGRAM_API` | `https://api.telegram.org` | Telegram Bot API address (your own Bot API server / testing) |
| `IDNBOT_TZ` | automatic | Schedule time zone (e.g. `Asia/Jakarta`, `Asia/Makassar`). Default: the system zone, or Asia/Jakarta if the system is UTC |
| `IDNBOT_MONITOR_ALERTS` | `1` | `0` turns off computer condition alerts (disk/RAM/CPU/temperature) to Telegram |
| `IDNBOT_BACKUP_DAILY` | `1` | `0` turns off the automatic daily backup (the last 10 are kept in `IDNBOT_BACKUP_DIR`) |
| `IDNBOT_BACKUP_COPY_DIR` | empty | Extra backup copy folder (e.g. a Google Drive folder). Also available under Home → Data & backups |
| `IDNBOT_UPDATE_REPO` | `agungmyid-git/idnbot` | GitHub repository for automatic updates. A private repo uses the GitHub token (Tools menu) with Contents: Read permission |
| `IDNBOT_UPDATE_CHECK` | `1` | `0` turns off the periodic release check (every 6 hours) and update notices to Telegram |
| `IDNBOT_UPDATE_API` | `https://api.github.com` | Release API address (GitHub Enterprise / testing) |

**Rates must be configured for paid providers.** Models without rates are
refused (fail-closed) so costs are never recorded without a basis. Rates come
from the provider's official pricing page — never make up numbers. Local tiers
(Ollama/mock) are always Rp0.

Check the server:

```sh
curl localhost:47200/healthz
curl -X POST localhost:47200/api/v1/chat \
  -H 'Content-Type: application/json' \
  -d '{"message":"hello"}'
curl localhost:47200/api/v1/tasks
curl localhost:47200/api/v1/costs
curl localhost:47200/api/v1/tools
```

## make commands

| Command | Meaning |
|---|---|
| `make build` | Build the `./idnbot` binary |
| `make test` | Run every test |
| `make vet` | `go vet` (static analysis) |
| `make fmt` | Format the code (`gofmt`) |
| `make run` | Build + run |
| `make clean` | Delete the binary + local database |

CI (`.github/workflows/ci.yml`) runs the same steps on every push and pull
request: format → vet → build → test.

## Code layout

```
cmd/idnbot/            entrypoint: config → store → gateway → tools → agent → API + scheduler
internal/
  agent/               agent loop: canonical state, tier classification, tools, approval, resume
  api/                 HTTP server: /healthz, /metrics, /api/v1/{chat,tasks,approvals,costs,tools,schedules}
  config/              configuration from environment variables
  gateway/             model providers (Vikey/direct/Ollama/mock) + tier routing + failover + PII redaction
  observability/       JSON logger (slog)
  policy/              permission matrix + risk classes
  scheduler/           scheduled tasks (cron) + task runs
  store/               SQLite: schema migrations, sessions, messages, tasks, tool calls, approvals, schedules, audit, costs
  tee/                 Token Efficiency Engine: tier classification + spending caps
  tools/               tool registry + executor (idempotency, timeout, output limit)
docs/                  this guide
```

Dependency rule: `internal/*` depends only on the stdlib + `modernc.org/sqlite`.
No web framework, ORM, or agent framework — per ADR-001 (Go Core without a
heavy orchestration framework).

## Adding a model provider

1. Create a new type that implements `gateway.Provider`
   (`Name()` + `Complete(ctx, req)`).
2. Register it in `main.go` with `reg.Register(...)` and add its route to
   `gateway.DefaultRoutes()` if needed.
3. Add tests in `internal/gateway/` (use `httptest` — never call real APIs
   from tests).

## Claude (Anthropic) provider

`internal/gateway/anthropic.go` uses the official SDK
`github.com/anthropics/anthropic-sdk-go/v2` (Messages API beta endpoint):

- Tier → model: 1 `claude-haiku-5-5` (effort `low`), 2 `claude-sonnet-5-5`
  (`medium`), 3 `claude-opus-5-5` (`high`), 4 `claude-fable-5-2` (manual).
- Adaptive thinking (the model's default). Assistant messages that call tools
  are kept whole (`Message.Raw`) and replayed unchanged — signed thinking
  blocks must not be dropped or changed, including after a task is persisted
  while waiting for approval.
- Server-side fallback when the safety classifier refuses
  (`fallbacks: "default"`, beta `server-side-fallback-2026-07-01`) is on for
  Sonnet 5.5 / Opus 5.5 / Fable 5.2 (Haiku 5.5 does not support it). If it is
  still refused, the agent answers "request refused (category …)".
- Credentials come only from `IDNBOT_ANTHROPIC_API_KEY`: the SDK does not load
  `ANTHROPIC_API_KEY` / `ANTHROPIC_BASE_URL` / the `ant` profile from the host
  environment (`option.WithoutEnvironmentDefaults`).
- Cost: official USD price × `IDNBOT_USD_IDR`; `IDNBOT_RATES` always wins.
- **A Claude Pro/Max subscription cannot be used** — that is for claude.ai and
  Claude Code; API access is billed separately through a Console API key.

## Adding a tool

1. Create a new type that implements `tools.Tool` (`Name()`,
   `Description()`, `Risk()`, `Timeout()`, `MaxOutputBytes()`, `Execute()`).
2. If the tool takes arguments, also implement `Parameters()` (the
   `tools.Parameterized` interface) returning the arguments' JSON schema —
   helper `tools.ObjectSchema()`. Without a schema, the model does not know
   how to call the tool.
3. Register it in `tools.RegisterBuiltins()` (or a separate registry, e.g.
   `tools.RegisterMemoryTools()`).
4. Set its risk class honestly: a tool that changes external state or can
   send data out is Medium/High and goes into the approval queue
   automatically.
5. Return clear errors: tool errors are sent back to the model as the tool
   result (the model can fix its arguments); after 3 failures per task, the
   task stops.
6. Add tests in `internal/tools/`.

Built-in tools: `time_now`, `echo`, `memory_save` (facts/preferences only —
not instructions, so injected content cannot plant permanent instructions),
`memory_search`, and `web_fetch` (optional, medium risk).

## Adding a skill (FR-011)

A skill = a Markdown file in `IDNBOT_SKILLS_DIR` (`name.md` or
`name/SKILL.md`); active after a restart, with no code changes:

```markdown
---
name: check-weather
description: Check the weather forecast for the city the user names
triggers: weather, rain, forecast
tools: web_fetch
---
1. Steps for the agent, in free-form Markdown.
```

- `triggers`: phrases (comma-separated) that pick the skill when they appear
  in a message; the chosen skill = the most matching phrases. `/skill-name`
  at the start of a message picks one explicitly. Selection is deterministic,
  with no model cost.
- `tools`: only these tools are offered and may be called while the skill is
  active (empty = all). A skill that refers to an unregistered tool is
  refused.
- Invalid skills are refused with a clear reason in the log and in
  `GET /api/v1/skills` (`rejected`).
- Built-in skills (`internal/skills/builtin/`): `ringkasan-pagi`,
  `catat-preferensi`, `baca-halaman` (needs `IDNBOT_WEB_FETCH=1`). Skills in
  the directory override built-in skills of the same name.
- The agent has no tool to write skills (no self-modification).

## Hybrid memory retrieval (M1)

With `IDNBOT_EMBED=1`, every memory is embedded when saved/corrected (Ollama
`POST /api/embed`, local, Rp0). Search combines FTS5 (exact words) and cosine
similarity (meaning) with reciprocal rank fusion. If Ollama is unavailable:
saving still works, search uses FTS5 only, and a backfill (at start + every
hour) fills in missing vectors. Vector search is brute force (enough at
personal memory scale); sqlite-vec is considered if scale demands it (O-08).

Live benchmark: `IDNBOT_BENCH_OLLAMA_URL=http://localhost:11434 go test
-run TestMemoryBenchmarkHybrid -v ./internal/benchmark/`.

## Evaluation and adaptation proposals (M3, REA v1)

`internal/eval` runs a small suite (8 cases: arithmetic, knowledge, language,
summarizing, tool use) on every tier in `IDNBOT_EVAL_TIERS`, with the tier
forced and no escalation/skills so per-tier measurement stays clean. The
evaluator uses a separate agent loop: low-risk built-in tools only, no user
memory. Results (pass rate, cost, latency per tier) are stored in the
`eval_runs` table (migration v5) with proposals:

- a tier < 2 passing ≥90% → propose routing light analytical tasks to it;
- a tier passing <70% → propose a different model route or earlier
  escalation.

Proposals are **never applied automatically** (no self-modification): the
owner decides through the API, then changes the configuration themselves.

```sh
curl -X POST localhost:47200/api/v1/evals/run          # start (async)
curl localhost:47200/api/v1/evals                      # list + reports
curl -X POST localhost:47200/api/v1/evals/<id>/decide \
  -H 'Content-Type: application/json' -d '{"decision":"accepted"}'
```

A short report is sent to the owner's Telegram chat if the channel is on.

## Automatic skill drafts (controlled evolution, stage 2)

`internal/evolve` reads the user's requests from the last 30 days (not
evaluations/benchmarks/schedules), asks a model to find patterns repeated ≥3×,
then writes one SKILL.md draft. The draft is validated (format, new name,
registered tools, triggers ≥4 letters, no dangerous instruction patterns),
stored in `skill_proposals` (migration v6), and sent to the owner on
Telegram:

```
🧩 Draf skill baru: jadwal-sholat
Alasan: …
<skill content>
Setujui: /skill_ok_<id>   Tolak: /skill_no_<id>
```

- Only the owner (the first user ID on the allowlist) can decide.
- Approved → the file is written to `IDNBOT_SKILLS_DIR` (never overwriting an
  existing file) and the skill is **active without a restart**. Turn it off
  with `/skill_off_<id>` (the file is deleted only if its content was not
  changed).
- Skills only guide and restrict the agent; tool permissions and approvals do
  not change. The agent still cannot change its own code, configuration,
  permissions, or spending caps.
- Drafting costs are recorded and count toward the monthly cap.
- API: `GET /api/v1/skill-proposals`, `POST /api/v1/skill-proposals/draft`,
  `POST /api/v1/skill-proposals/{id}/decide` (`approved`/`rejected`),
  `POST /api/v1/skill-proposals/{id}/revert`.

## Agent conversation format

The agent loop sends a structured conversation (`gateway.Message`: system /
user / assistant with `tool_calls` / tool with `tool_call_id`) to the
provider, not flat text. When a task stops to wait for approval, the
conversation + pending tool call IDs are persisted as JSON in `tasks.context`
(version 2); old flat-text contexts can still be resumed. Text-based providers
(mock) receive `Request.Prompt` from `gateway.Flatten()`.

## Adding an endpoint

1. Add the handler in `internal/api/server.go` + register it in `New()`.
2. Follow the canonical error format of the G2 contract (`writeError`).
3. Add tests in `internal/api/server_test.go` (success + validation cases).

## Database

SQLite schema version 6 (automatic migrations in `internal/store/store.go`):
v1 (sessions/messages/costs), v2 (tasks/tools/approvals/scheduler/audit), v3
(memory + FTS5 + task context column), v4 (`memory_embeddings` — memory
vectors; deleted with the memory, dropped when the memory's content changes),
v5 (`eval_runs` — evaluation reports + proposals), v6 (`skill_proposals` —
skill drafts from the agent). Every time the application writes is stored as
UTC `"2006-01-02 15:04:05"` (the same as CURRENT_TIMESTAMP) — the modernc
driver returns DATETIME as RFC3339 when scanned into a string, so mixed
formats break SQL comparisons.

## Memory and retention (PROVISIONAL)

User memories are stored in the `memories` table and searched with FTS5
(`memories_fts`). Users save memories through the dashboard, the
`POST /api/v1/memory` API, or the chat command `ingat: ...`. The retention
numbers (memories 90 days, messages 30 days) are PROVISIONAL — the final
retention policy has not been decided by the owner; cleanup runs daily.

## Setup & Settings pages

`internal/setup`: a 5-step wizard at `/setup` (Telegram → owner → AI model →
cost & mode → save). It writes `idnbot.config.json` (`IDNBOT_CONFIG_PATH`,
mode 0600, atomic) then triggers an internal reload (`main` runs `run()` in a
loop; `setup.ErrRestart`) — no process restart.

- **Setup mode** (`Config.NeedsSetup()`: never saved and no Telegram token /
  API key from env): `/` redirects to `/setup`, the setup API only accepts
  direct loopback connections (proxy headers are refused), and the browser
  opens automatically on the first start (`IDNBOT_NO_BROWSER=1` turns that
  off).
- **After setup**: the page becomes Settings and requires the dashboard token
  (generated automatically, 48 hex characters, shown once).
- The owner is detected from the first message to the bot
  (`Telegram.OnStranger`); the token is verified with `getMe`; API keys are
  tested with one small message.
- Secrets are only sent to the browser masked; an empty secret field = keep
  the old value. Fields set by env are marked locked.
- Configuration source order: defaults → `idnbot.config.json` → env.

## AI models menu (`/models`)

Registers the providers and models in use, with no code edits:

- **Providers**: built-in (Claude/Vikey from Settings, local Ollama) + extra:
  type `anthropic` (Claude, another account / base URL), `openai`
  (OpenAI-compatible: OpenRouter, DeepSeek, Groq, OpenAI, Gemini, LM Studio,
  …) or `ollama` (Ollama on another computer). Data: name, unique ID, type,
  base URL, API key. Quick picks (presets) fill in the base URL.
- **Models**: provider, model ID exactly as in the API, tier 0–4,
  input/output price per million tokens (USD or Rupiah), active. A **Fetch
  model list** button (OpenAI-compatible `GET /models`, Anthropic Models API,
  Ollama `/api/tags`) and a per-model **Test** (latency + tokens).
- **Routing**: order = priority; the first model in a tier serves, the second
  is the fallback. An empty tier inherits the nearest tier below (or above).
  A preview is shown on the page.
- **Prices** enforce the cap: paid models must have a price > 0 (except the
  `:free` suffix); USD prices need the exchange rate in Settings.
  `IDNBOT_RATES` still wins. Extra `ollama` providers count as local (Rp0, no
  redaction).
- Saved in `idnbot.config.json` (`providers`, `models`), then IDNBot reloads.
  Without a model list, the built-in routes of the active providers are used
  (the page shows them as a starting point).
- API: `GET /api/v1/models-config`, `POST /api/v1/models-config/list`,
  `/test`, `/save` — same access as the Setup page (dashboard token).

## Telegram

The main chat channel. (The unofficial WhatsApp library was removed on 24 Nov
2026; since v0.48.0 WhatsApp is back through the official Cloud API at
`/wa/webhook`, with no extra library.) See [DEPLOYMENT.md](DEPLOYMENT.md)
section 4 to create a bot in @BotFather and set `IDNBOT_TELEGRAM_TOKEN` and
`IDNBOT_TELEGRAM_ALLOW`. Approvals are answered by replying `setuju`
(approve) / `tolak` (reject); skill drafts are decided with
`/skill_ok_<id>` / `/skill_no_<id>`.

## Authentication

If `IDNBOT_AUTH_TOKEN` is set, every endpoint except `/healthz` needs the
header `Authorization: Bearer <token>` (including `/metrics`). The dashboard
shows a login screen and keeps the token in sessionStorage. Without a token on
a VPS, the dashboard must not be exposed to the internet — Core logs a warning
at start.

**Sign in with Google/GitHub** (`internal/oauth`, no extra libraries):
`GET /auth/{google|github}/start` redirects to the provider (authorization
code + PKCE S256). The state, verifier and return path are kept in the
`idnbot_oauth` cookie (HttpOnly, SameSite=Lax, HMAC-signed with the dashboard
token, valid for 10 minutes). `GET /auth/{id}/callback` checks the state,
exchanges the code, reads the account (Google: verified email; GitHub:
username + verified emails), then checks `IDNBOT_LOGIN_ALLOW`. An allowed
account gets an ordinary dashboard session (`auth.NewSession`, 12 hours or
30 days), so **Sign out all devices** cancels it too. A disallowed account
counts as a failed sign-in (15-minute lockout) and is written to the audit
log. `GET /api/v1/auth/methods` includes the active `oauth` list.

Every endpoint except `/healthz` is also rate-limited per IP (token bucket:
refill 2/second, burst 120); anything over the limit gets 429 `RATE_LIMITED`
+ a `Retry-After` header. These numbers are loose for one user (dashboard chat
polling fits in the burst) and hold back request floods.

## Backup

`POST /api/v1/backup` makes a consistent copy of the database (VACUUM INTO)
in `IDNBOT_BACKUP_DIR`; `GET /api/v1/backups` lists backups. Restore: stop the
service, copy the backup file to `IDNBOT_DB_PATH`, start the service. See
[DEPLOYMENT.md](DEPLOYMENT.md) and [RUNBOOK.md](RUNBOOK.md) for VPS
deployment.

## Metrics & cost alerts

`GET /metrics` (needs the token) serves Prometheus metrics: tasks per state,
this month's API cost, provider call counts, pending approvals, memories, and
uptime. When this month's total cost reaches 80% of `IDNBOT_MONTHLY_CAP`, the
gateway fires an alert once per month — in a deployment, the alert goes to the
owner's Telegram chat (if the channel is on).

## Troubleshooting

- **`go: command not found`** — Go is not installed or not on PATH. Install
  Go 1.27.4, then check with `go version`.
- **`go.mod requires go >= 1.27.4`** — local Go is too old; update to 1.27.4.
- **Store tests fail** — make sure no other process locks the `.db` file;
  tests use `:memory:` so this should not happen.
- **Port 47200 in use** — IDNBot uses the next port automatically (see the
  `dashboard IDNBot` log line); for a fixed port: `IDNBOT_PORT=47300 make run`.

## Releases & automatic updates

1. Raise `Number` in `internal/version/version.go` and add a `## X.Y.Z`
   section to `CHANGELOG.md`.
2. Merge into `main`. The `.github/workflows/release.yml` workflow **runs
   only on `main`**: it detects the version
   change, runs the tests, builds binaries for every platform (`make dist`),
   and creates the GitHub Release `vX.Y.Z` with the binaries +
   `SHA256SUMS.txt`, with release notes from the CHANGELOG.
3. IDNBot on the user's computer checks for releases every 6 hours (and
   through the *Check now* button in About IDNBot), notifies the owner on
   Telegram, then installs the update from the *Update now* button:
   download → match SHA-256 → the old program is set aside as `*.old` → the
   new program runs with the same arguments. Under systemd, IDNBot exits with
   code 75 so systemd starts it again.

## Working rules: core features, optional features, and versions

These apply to every development session (including any Claude session):

1. **Releases come only from `main`.** Only what the owner has merged reaches
   the STB. Pushing to another branch never publishes a release.
2. **Do not bump the version on a working branch for experiments.** The
   version is raised only for changes that will be proposed to `main`.
3. **Optional/experimental features** (outside the core "light · smart ·
   easy", e.g. finance/trading research) live on an `addon/<name>` branch and
   are **not merged into `main`** without the owner's explicit approval.
4. **Merging another session's branch** into the main line is always asked
   of the owner first, with a summary of its content and impact.
5. Versions never go backwards. Removing a feature means a new, higher
   version; old database tables are dropped by a forward migration (see v19
   in `store.go`).

Available add-ons: `addon/syra-lp` (read-only Syra LP monitor, split from the
main line in v0.60.0).
