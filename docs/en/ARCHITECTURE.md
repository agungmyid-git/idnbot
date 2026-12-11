## Architecture & tech stack

> Indonesian version: [ARSITEKTUR.md](../ARSITEKTUR.md)

- [x] **LLM — provider-agnostic.** Works with Claude (Anthropic), every
  OpenAI-compatible API (OpenRouter, Vikey, DeepSeek, Groq, OpenAI, Gemini),
  and local Ollama. Models are split into *tiers* 0–4: light messages use a
  cheap model, heavy tasks use a strong one. A second model in the same tier
  is the fallback if the first fails. Set in the **AI models** menu, with no
  restart; each agent may also use its own model.
- [x] **Language & framework — Go**, with no web framework. The result is one
  program (`idnbot.exe` / `idnbot`) of about 20 MB that uses about 20–30 MB of
  RAM. No Node.js, Python, or Docker needed. Its main dependencies are just
  `anthropic-sdk-go`, `modernc.org/sqlite`, and `ledongthuc/pdf`.
- [x] **Where it runs — anywhere.** A Windows laptop (runs in the background
  with `idnbot-bg.exe` and starts automatically), Linux/VPS, or an Armbian
  set-top box (`linux/arm64` build). Docker and serverless are not needed.
- [x] **Telegram connection — BotFather + long polling (`getUpdates`).** The
  connection only goes out, so no public IP, domain, or webhook is needed.
  Only the owner and allowed user IDs are served. Files (PDF, etc.) arrive
  through `getFile`. Replies are sent as Telegram HTML, with plain text as a
  fallback.
- [x] **Dashboard** — plain HTML and JavaScript embedded in the program
  (`go:embed`), with no build step.
  - Listens only on `127.0.0.1`, so it is not exposed to the network.
  - The API uses a Bearer token (`auth_token`) created during first setup;
    the token is kept in the browser's `sessionStorage`.
  - Available in two languages (ID/EN).
  - For access from outside, use a tunnel (SSH, Cloudflare Tunnel, or
    Tailscale).
- [x] **Memory storage — SQLite** (one `idnbot.db` file, WAL mode).
  - **Memory:** facts, preferences, and instructions, searched with FTS5
    (word matching). Meaning-based (vector) search is optional through Ollama
    embeddings, with no separate vector DB.
  - **Obsidian vault:** notes, `[[links]]`, backlinks, aliases, and tags are
    indexed into SQLite. The notes themselves stay as `.md` files in the
    vault.
  - **Everything else:** conversations, agents, costs, audit, and schedules
    live in the same database.
- [x] **Tools & skills**
  - **Tools:** written in Go (`internal/tools`) and registered in a
    *registry*. Every tool has a risk level: low risk runs automatically,
    medium/high risk waits for approval. Extra tools can come from **MCP
    servers** (HTTP) named `mcp_<server>_<tool>`.
  - **Skills:** the **`SKILL.md`** pattern, a Markdown file with YAML front
    matter (`name`, `description`, `triggers`, `tools`). Skills are installed
    from a GitHub link or written in the **Skills** menu, then stored in the
    `skills/` folder. A skill is picked automatically by trigger words or
    called with `/skill-name`. Long skills are read in parts with the
    `skill_read` tool.
