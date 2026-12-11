---
title: "Install"
description: "Install IDNBot on Windows, Linux, an Armbian set-top box, a Raspberry Pi, or a VPS."
---


**Windows (recommended):** download two files from the latest
[Releases](https://github.com/agungmyid-git/idnbot/releases) page:

- `idnbot-vX.Y.Z-windows-amd64.exe` → rename to **`idnbot.exe`**
- `idnbot-vX.Y.Z-windows-amd64-bg.exe` → rename to **`idnbot-bg.exe`**
  (windowless version that runs in the background)

Put both in one folder (e.g. `C:\Users\Name\idnbot`) and run `idnbot.exe`.
Your browser opens the setup page automatically.

Building from source? Follow [INSTALL-WINDOWS.md](https://github.com/agungmyid-git/idnbot/blob/main/docs/INSTALL-WINDOWS.md).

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

