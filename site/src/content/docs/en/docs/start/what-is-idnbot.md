---
title: "What is IDNBot?"
description: "IDNBot is a personal AI assistant in one small program that runs on your own device."
---

IDNBot (*My Independent Bot*) is a personal AI assistant that runs on your own
device: a Windows laptop, a Linux PC, an Armbian set-top box, a Raspberry Pi,
or a VPS. It is one Go program of about 20 MB that uses roughly 20–30 MB of
RAM. All of its data lives in one SQLite file.

You talk to it through **Telegram**, **WhatsApp** (the official Cloud API), or
the **dashboard** in your browser, in Indonesian or English. IDNBot remembers
what matters to you, can run a **team of agents** with their own roles and
memory, and always asks before doing anything risky.

## What it is not

**Not an AI model.** IDNBot does not run a model itself. It calls the model you
choose: Claude, OpenAI, Gemini, DeepSeek, Groq, through OpenRouter or Vikey, or
Ollama on your own computer or home network. You can switch models at any time
without a restart.

**Not a cloud service.** There is no IDNBot account, central server, or
telemetry. Data only goes to the model provider you picked, and personal data
and secrets (emails, phone numbers, API keys, passwords) are masked as
`[RAHASIA]` before they are sent.

**Not a stack of containers.** No Docker, Node.js, or Python needed. One
program, one database, one data folder. Moving to another machine takes a
single `.zip` backup.

## Who it is for

- People who want an AI assistant in Telegram without handing their
  conversations to any third party other than the model provider.
- Anyone with a spare set-top box, Raspberry Pi, or small VPS to put to work.
- People who want AI costs under control: a monthly cap, a warning at 80%, and
  usage broken down by day, model, and agent.
- Families or small teams: other users can be added in **guest mode** with
  their own memory and spending limit.
- Obsidian users who want their vault to become structured memory for the
  assistant.

## Built for set-top boxes and Raspberry Pi

- **ARM builds included.** `linux-arm64` for 64-bit boxes and Raspberry Pi,
  `linux-arm` for 32-bit (ARMv7), and `linux-amd64` for PCs and VPSes.
- **Light.** About 20 MB on disk and 20–30 MB of RAM while running. *Light
  mode* is recommended for small devices.
- **Installs itself as a service.** `sudo ./idnbot install` puts the program in
  `/opt/idnbot`, starts it at boot, and restarts it if it stops.
- **No public IP.** Telegram uses long polling, so connections only go out. The
  dashboard only listens on `127.0.0.1`; reach it from your phone through
  Tailscale or Cloudflare Tunnel.
- **Watches itself.** The **System** menu shows CPU, RAM, disk, temperature,
  and 30 days of history, with alerts sent to Telegram.

## The shape of it

<pre class="diagram">
  Telegram ─┐                       ┌─ Claude / OpenAI / Gemini
  WhatsApp ─┼──▶  IDNBot  ◀──────▶  ├─ OpenRouter / Vikey / Groq
 Dashboard ─┘   (one program)       └─ Ollama (local, optional)
                     │
        ┌────────────┼──────────────┬─────────────┐
     Agents &      Memory &       Tools, skills  Schedules,
     approvals     Obsidian vault & MCP servers  missions & webhooks
                     │
               idnbot.db (SQLite)
</pre>

Messages come in from Telegram, WhatsApp, or the dashboard. IDNBot picks an
agent, pulls in the relevant memories, then picks a model by **tier** (0 for
short messages up to 4 for flagship models), with a fallback model if the first
one fails. Low-risk tools run right away; risky ones wait for your approval in
Telegram or the dashboard.

## What an agent can do

| Capability | Examples |
|---|---|
| Chat & remember | `ingat: I prefer short answers`, profiles of people you know |
| Read files | PDF, TXT, MD, CSV, photos of receipts or documents, voice messages |
| Obsidian vault | search notes, follow `[[links]]` and backlinks, write in the `IDNBot/` folder |
| Web & GitHub | read web pages, issues, PRs, and repository files |
| Skills | install `SKILL.md` from GitHub; IDNBot can also write skills from experience |
| MCP servers | calendar, email, and other services through an MCP address |
| Schedules & missions | "remind me every Monday at 7", large jobs done in the background |
| Webhooks | triggered by other services via `POST`, results sent to Telegram |

## What it costs to run

| Item | Figure |
|---|---|
| Program size | about 20 MB (one file) |
| RAM while running | about 20–30 MB |
| Storage | one `idnbot.db` file (SQLite, WAL mode) |
| Systems | Windows, Linux (amd64, arm64, arm), macOS |
| Model costs | set by the provider; monthly cap, warning at 80% |
| Completely free? | possible, with Ollama or providers that have free quotas |
| Needs no | Docker, Node.js, Python, public IP, domain |

It has only three main dependencies: `anthropic-sdk-go`, `modernc.org/sqlite`,
and `ledongthuc/pdf`. Everything else is Go's standard library. The dashboard
is embedded in the program, with no separate build step.

## Next

- [Install](../install/) on Windows, Linux, a set-top box, or a VPS.
- [First run](../first-run/): five steps from the Telegram bot to the spending
  cap.
- [When it does not work](../troubleshooting/): common symptoms and fixes.
- [Manual](../../manual/dashboard/): every menu and feature, one page each.
