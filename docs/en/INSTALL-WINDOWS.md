# Installing IDNBot on Windows with PowerShell

> Indonesian version: [INSTALL-WINDOWS.md](../INSTALL-WINDOWS.md)

Every step is typed in **PowerShell** (Start → type "PowerShell" → Enter).
No administrator rights are needed, except when winget installs Git/Go
(Windows will ask for permission).

## 1. Install Git and Go (once)

```powershell
winget install --id Git.Git -e
```

```powershell
winget install --id GoLang.Go -e
```

**Close PowerShell and open it again** (so the `git` and `go` commands are
recognized), then check:

```powershell
git --version
go version
```

The installed Go may be older than 1.27.4 — on the first build Go downloads
the version it needs automatically (`go: downloading go1.27.4`).

## 2. Get the IDNBot code

```powershell
cd $HOME
git clone https://github.com/agungmyid-git/idnbot.git
cd idnbot
```

## 3. Build

```powershell
$env:CGO_ENABLED = "0"
go build -o idnbot.exe ./cmd/idnbot
```

The first build takes a few minutes (it downloads dependencies). The result
is `idnbot.exe` (about 20 MB).

## 4. Prepare the IDNBot folder and run it

Settings and the database are stored in the folder IDNBot runs from, so use a
dedicated `idnbot-app` folder — **its name must differ from the code folder
`idnbot`**: Windows does not distinguish upper and lower case, so `IDNBot`
and `idnbot` are the same folder.

```powershell
New-Item -ItemType Directory -Force "$HOME\idnbot-app" | Out-Null
Copy-Item .\idnbot.exe "$HOME\idnbot-app\"
cd "$HOME\idnbot-app"
.\idnbot.exe
```

The browser opens **http://localhost:47200/setup** automatically — follow
the 5 steps (Telegram bot token, owner, AI model, cap, save). If the browser
does not open, open that address yourself.

Keep the PowerShell window open while you use IDNBot. To stop: press
**Ctrl+C**.

## 5. Running it again later

```powershell
cd "$HOME\idnbot-app"
.\idnbot.exe
```

## 6. Run without a terminal (Desktop icon + start with Windows)

Build the **windowless** version (`idnbot-bg.exe`) in the same folder as
`idnbot.exe` and its settings. The normal `idnbot.exe` is still used for
`diag` and for terminal use.

```powershell
cd $HOME\idnbot-app        # change this if your IDNBot runs from another folder
$env:CGO_ENABLED = "0"
go build -ldflags "-H=windowsgui" -o idnbot-bg.exe $HOME\idnbot\cmd\idnbot
```

(If you run IDNBot straight from the code folder `$HOME\idnbot`, just
`cd $HOME\idnbot` then `go build -ldflags "-H=windowsgui" -o idnbot-bg.exe ./cmd/idnbot`,
and use `$HOME\idnbot` in the shortcut commands below.)

Create an **IDNBot icon on the Desktop** and **start automatically with
Windows** (once):

```powershell
$dir = (Get-Location).Path
Copy-Item "$HOME\idnbot\internal\api\assets\favicon.ico" "$dir\idnbot.ico" -Force -ErrorAction SilentlyContinue
$ws  = New-Object -ComObject WScript.Shell
$d = $ws.CreateShortcut("$([Environment]::GetFolderPath('Desktop'))\IDNBot.lnk")
$d.TargetPath = "$dir\idnbot-bg.exe"; $d.Arguments = "open"; $d.WorkingDirectory = $dir
$d.IconLocation = "$dir\idnbot.ico"; $d.Save()
$s = $ws.CreateShortcut("$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Startup\IDNBot.lnk")
$s.TargetPath = "$dir\idnbot-bg.exe"; $s.WorkingDirectory = $dir; $s.Save()
```

Already have a Desktop icon from an earlier version? Switch its picture to
the IDNBot logo (run from the folder where `idnbot-bg.exe` is):

```powershell
$dir = (Get-Location).Path
Copy-Item "$HOME\idnbot\internal\api\assets\favicon.ico" "$dir\idnbot.ico" -Force
$ws = New-Object -ComObject WScript.Shell
$d = $ws.CreateShortcut("$([Environment]::GetFolderPath('Desktop'))\IDNBot.lnk")
$d.IconLocation = "$dir\idnbot.ico"; $d.Save()
```

Everyday use:

- **IDNBot icon on the Desktop** — double-click: IDNBot starts in the
  background (no window) and the dashboard opens in the browser. If IDNBot is
  **already** running, the icon only opens the dashboard — it never starts a
  second bot.
- **When Windows starts** — IDNBot starts by itself in the background.
- **Stopping** — dashboard → **⏻ Stop** button (bottom left, under the menu).
- **Log** — without a terminal, the log is written to `idnbot.log` in the
  same folder.

Undo start-with-Windows / remove the icon:

```powershell
Remove-Item "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Startup\IDNBot.lnk"
Remove-Item "$([Environment]::GetFolderPath('Desktop'))\IDNBot.lnk"
```

Note: IDNBot only answers Telegram while the computer is on and connected to
the internet. For a bot that is always on, 24 hours a day, run it on a VPS
([DEPLOYMENT.md](DEPLOYMENT.md)).

## 7. Updating IDNBot

Stop IDNBot first (Ctrl+C), then:

```powershell
cd $HOME\idnbot
git pull
$env:CGO_ENABLED = "0"
go build -o idnbot.exe ./cmd/idnbot
go build -ldflags "-H=windowsgui" -o idnbot-bg.exe ./cmd/idnbot
Copy-Item .\idnbot.exe, .\idnbot-bg.exe "$HOME\idnbot-app\" -Force
```

Stop IDNBot (dashboard → ⏻ Stop) before copying, because Windows does not
allow overwriting a program that is running.

If you run IDNBot straight from the code folder `$HOME\idnbot` (no
`idnbot-app` folder), skip the `Copy-Item` line — the build output is already
in place. To check which folder the Desktop icon uses:

```powershell
(New-Object -ComObject WScript.Shell).CreateShortcut("$([Environment]::GetFolderPath('Desktop'))\IDNBot.lnk").TargetPath
```

Settings (`idnbot.config.json`) and data (`idnbot.db`) in
`$HOME\idnbot-app` are not touched.

Releases can also be installed without building: dashboard → **About IDNBot →
Updates → Update now**.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `git`/`go` not recognized | Close and reopen PowerShell after `winget install`. |
| Port 47200 already in use | IDNBot uses the next port automatically (47201, 47202, …) — see the address in the `dashboard IDNBot` log line. For a fixed port: `$env:IDNBOT_PORT = "47300"; .\idnbot.exe`, then open `http://localhost:47300/setup`. |
| Setup: "cannot reach the Telegram server" (`context deadline exceeded`) | Not a wrong token — the network cannot reach api.telegram.org. Check `Test-NetConnection api.telegram.org -Port 443`. If `False`: an office/school network is blocking Telegram → try a phone hotspot, or run IDNBot on a VPS. If the network needs a proxy (`netsh winhttp show proxy`): `$env:HTTPS_PROXY = "http://proxy-address:port"; .\idnbot.exe`. |
| Telegram/model API fails although `curl.exe https://api.telegram.org` works | Run the diagnosis from the IDNBot folder: `.\idnbot.exe diag` — it tests connections from this program over IPv4/IPv6 and names the cause. If IPv6 is broken: `$env:IDNBOT_IPV4 = "1"; .\idnbot.exe`. If everything fails: allow `idnbot.exe` in your antivirus/firewall. |
| The Telegram bot does not reply | Make sure only **one** IDNBot runs with the same token (laptop *or* VPS). Check the status in the dashboard → Telegram section. |
| Forgot the dashboard token | Stop IDNBot, open `$HOME\idnbot-app\idnbot.config.json` in Notepad, look at `auth_token`. |
| Start from scratch | Stop IDNBot, delete `idnbot.config.json` (and `idnbot.db` to delete history) in `$HOME\idnbot-app`, run it again. |
