# IDNBot security (current state)

> Indonesian version: [SECURITY.md](../SECURITY.md)

A summary of the security measures in the current version (v0.60.0). The old
security assessment in `framework/release/SECURITY-ASSESSMENT-G6.md` assessed
v0.1-rc1 and is kept as an archive of the design phase.

## Dashboard access
- The **dashboard token** is compared in constant time; you can also sign in
  with a **6-digit code** sent to the owner's Telegram (30-day session).
- **Access from outside** (Tailscale / Cloudflare Tunnel) always needs a
  token or session; from the machine itself (`127.0.0.1`) no token is needed.
- **Repeated-login lockout:** 10 failures in 10 minutes → that address is
  locked for 15 minutes. Every login from outside is reported to Telegram; the
  **Sign out all devices** button cancels every session.
- **Sign in with Google/GitHub** (optional, OAuth 2.0 + PKCE + `state`): only
  accounts in `IDNBOT_LOGIN_ALLOW` (verified email or `github:name`) are
  accepted. If a client ID is set without that list, IDNBot refuses to start.
  Other accounts count as failed attempts and are recorded in the audit log.
  The result is an ordinary dashboard session, so **Sign out all devices**
  cancels it too.
- **Security headers** on every page: `X-Frame-Options: DENY`,
  `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`,
  `Permissions-Policy` (camera, microphone, location off).
- **Rate limit** per address (2/second, burst 120).
- **`localhost` only:** direct requests to the IDNBot port with any other host
  name are refused (blocks *DNS rebinding*), and so are state-changing requests
  the browser marks as coming from another site (blocks CSRF). Without this, a
  malicious site open on the same computer could fill in the setup page before
  setup was finished (fixed in v0.61.1).

## Secrets
- API keys, the bot token, the GitHub token, and other secrets in the
  settings file are **encrypted with AES-256-GCM** (`enc1:`); the key is in
  `idnbot.key` (mode 0600) next to the settings file.
- Known secrets are **masked** before text is sent to an AI model.
- Secrets are never shown in full in the dashboard (only masked) and are not
  included in backups unless chosen.

## Agent actions
- Risky tools (internet, writing, creating issues, etc.) **wait for the
  owner's approval** on the Home page or in Telegram. "Always approve" is only
  for medium-risk tools and can be revoked in the Tools menu.
- **Spending caps:** monthly, per agent, per task, and per mission.
- **Guest mode:** other users only get safe tools, separate memory, no access
  to the owner's memory/vault/chats, and their own spending limit.
- **MCP servers** not marked trusted always ask for approval.
- **Teamwork between agents** (`ask_agent`, `delegate`, `message_agent`):
  receiving agents only use safe tools, can't split work further, and never
  raise approvals midway. Limits: `delegate` up to 4 parts per call and 8 per
  task, `message_agent` up to 3 per task and 10 pending, and how many run at
  once is set by `IDNBOT_TEAM_PARALLEL`. **Handoff** (`handoff`) only works
  in the owner's direct chats. None of this is available to guests, and every
  agent's cost still counts toward the caps.
- **Webhooks:** secret URL (token hashed), at most 30 calls/hour; the payload
  is treated as data, not instructions. The WhatsApp webhook is verified with
  an HMAC signature (`X-Hub-Signature-256`).

## Skills & learning from experience
- Skills only **guide and restrict** the agent; they cannot add tool
  permissions or skip approvals.
- Skills written by IDNBot are checked: registered tools only, no dangerous
  instructions, and **refused if they contain a password, token, key, or IP
  address**. Every skill or fix can be undone (the old version is kept).
- Guest, scheduled, webhook, mission, and evaluation tasks are not learned
  from.

## API keys in outgoing requests
- Keys in custom headers (e.g. Brave's `X-Subscription-Token`) are dropped if
  a request is redirected to another host.

## Code & updates
- IDNBot **does not change its own code**: the GitHub tools only read and
  create issues/comments (with approval). Code changes go through PRs
  reviewed by the owner.
- **Updates** are downloaded from GitHub Releases and **verified with
  SHA-256** (`SHA256SUMS.txt`) before they are installed; a safety backup is
  made automatically.
- Vault tools cannot delete notes.

## Reporting a security issue
Not through a public issue. Report it privately via
[Security → Report a vulnerability](https://github.com/agungmyid-git/idnbot/security/advisories/new);
see [SECURITY.md](../../SECURITY.md).
