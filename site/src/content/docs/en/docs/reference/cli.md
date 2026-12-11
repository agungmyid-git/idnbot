---
title: Commands
description: Command-line commands the idnbot program understands.
---

With no arguments, `idnbot` runs IDNBot: the dashboard at
`http://localhost:47200`, the Telegram/WhatsApp channels, schedules, and
background jobs. On the first run, your browser opens the setup page.

| Command | What it does |
|---|---|
| `idnbot` | Runs IDNBot |
| `idnbot open` | Opens the dashboard in the browser (used by the Desktop shortcut) |
| `idnbot version` | Prints the version and commit (`--version` and `-v` work too) |
| `idnbot diag` | Checks connections to `api.telegram.org` and `api.anthropic.com`, then tests Telegram token verification if a token is set |
| `sudo idnbot install` | Linux/set-top box: installs IDNBot as a systemd service |
| `sudo idnbot service` | Linux/set-top box: service status |
| `sudo idnbot uninstall` | Linux/set-top box: removes the service; data is kept |

## `idnbot install`

Puts the program in `/opt/idnbot/bin` and data in `/opt/idnbot/data`, then
creates a service that starts at boot and restarts itself if it stops. If
IDNBot was installed before, the existing folders and data are reused.

| Option | Default | Meaning |
|---|---|---|
| `--dir` | `/opt/idnbot` or the previous install folder | Install folder |
| `--data` | `<dir>/data` or the previous data folder | Data folder |
| `--user` | `idnbot` | System user that runs IDNBot |
| `--port` | `47200` | Dashboard port |
| `--dry-run` | off | Show the steps without changing the system |

`idnbot uninstall --dry-run` is available too.

## Everyday commands on Linux

```bash
sudo systemctl status idnbot      # status
sudo journalctl -u idnbot -f      # live log
curl localhost:47200/healthz      # {"status":"ok"}
```

See also the [operations runbook](../../deployment/runbook/).

## If IPv6 is broken on your network

If `idnbot diag` hangs on IPv6, run with `IDNBOT_IPV4=1` so all outgoing
connections use IPv4. The full list of settings is in
[Environment variables](../environment/).
