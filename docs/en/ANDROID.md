# IDNBot on an Android phone (Termux)

An old Android phone you no longer use can become an always-on IDNBot
server. IDNBot has no Android app (APK). Its Linux program runs inside
**Debian**, installed in the **Termux** app through `proot-distro`. The
phone does **not need to be rooted**.

> **Status: experimental.** This has not been tried on many phones yet. If it
> works (or fails) on yours, open an issue on GitHub with the brand, Android
> version, and the output of `uname -m`.

Why Debian: IDNBot's Linux program looks up DNS in `/etc/resolv.conf` and
HTTPS certificates in `/etc/ssl`. Android has neither, so IDNBot started
directly in Termux cannot reach Telegram or the AI provider. Inside Debian
both are there.

## What you need

| | |
|---|---|
| Android | **7 or newer** (a Termux requirement). Android 5–6 can only use an old, unmaintained Termux — not recommended. |
| Processor | ARM 64-bit (`aarch64`) or **ARM 32-bit (`armv7l`/`armv8l`)** — old 32-bit phones work too. |
| Free space | About 1 GB (Termux + Debian about 600 MB, IDNBot about 20 MB, the rest for data). |
| RAM | IDNBot itself uses only about 30 MB. On phones with 2 GB of RAM or less, Android closes Termux sooner — close other apps. |
| Also | A charger (the phone stays on), Wi-Fi, a Telegram bot token, and an API key for an AI model. |

> **Already running IDNBot somewhere else?** The phone is a second,
> separate IDNBot with its own data. Give it **its own Telegram bot** (a new
> token from @BotFather). Two IDNBots on one token fight over messages.

## 1. Install Termux

Download it from [F-Droid](https://f-droid.org/packages/com.termux/) or from
[Termux on GitHub](https://github.com/termux/termux-app/releases) (pick the
`universal` APK if unsure). **Not from Google Play** — that version is
different and incomplete. Termux and its add-ons (Termux:Boot) must come from
the same source.

Open Termux, wait for `~ $`, then check the processor:

```bash
uname -m
```

`aarch64`, `armv7l`, or `armv8l` → continue. Anything else → this phone
can't run IDNBot yet.

## 2. Keep Android from killing Termux

Do this before installing anything:

- **Battery:** Settings → Apps → Termux → Battery → **Unrestricted**
  (menu names differ per brand).
- **Wake lock:** pull down the Termux notification → **Acquire wakelock**.
  The script below also does this for you.
- **Xiaomi, Oppo, Vivo, etc.:** open the recent apps list, long-press
  Termux → the **lock** icon.
- **Android 12 and newer:** see [Android 12+](#android-12-and-newer-phantom-process-killer).

## 3. Install IDNBot

In Termux:

```bash
pkg install -y curl
```

```bash
curl -fsSLO https://raw.githubusercontent.com/agungmyid-git/idnbot/main/deploy/android.sh
```

```bash
sh android.sh pasang
```

(`pasang` is Indonesian for "install"; the script's commands are in
Indonesian.) It installs `proot-distro`, Debian (about a 50 MB download), then
downloads the latest IDNBot for the phone's processor and checks its
checksum. If `pkg update` asks anything, press Enter. Running it again is
safe.

Afterwards the script is also saved as `~/idnbot-android.sh`.

## 4. Start it

```bash
sh ~/idnbot-android.sh mulai
```

The first time, the phone's browser opens **http://localhost:47200/setup**.
Follow the usual 5 setup steps (see the [User Guide](../GUIDE.md#2-first-setup)).

After that **don't type `exit` in Termux** — just switch to another app.
The Termux notification keeps IDNBot alive.

Other commands:

| Command | What it does |
|---|---|
| `sh ~/idnbot-android.sh status` | Is IDNBot running? |
| `sh ~/idnbot-android.sh log` | Follow the log (Ctrl+C to leave) |
| `sh ~/idnbot-android.sh berhenti` | Stop IDNBot |
| `sh ~/idnbot-android.sh ulang` | Stop, then start again |
| `sh ~/idnbot-android.sh boot` | Start automatically when the phone boots |

## 5. Open the dashboard from a laptop

The IDNBot dashboard only listens on `localhost`, so from a laptop you open
it through an SSH tunnel into Termux. In Termux, once:

```bash
pkg install -y openssh
```

```bash
passwd
```

```bash
sshd
```

The phone's address is under Settings → Wi-Fi → the connected network. On
the laptop:

```bash
ssh -p 8022 -L 47200:localhost:47200 phone-address
```

Then open `http://localhost:47200` in the laptop's browser. To reach it from
anywhere instead: [Tailscale](../GUIDE.md#open-from-your-phone-via-tailscale).

## Keeping it running

### After the phone restarts

Without Termux:Boot, IDNBot does not start by itself. Open Termux, then:

```bash
sh ~/idnbot-android.sh mulai
```

To make it automatic: install the **Termux:Boot** app (from the same source
as Termux), open it once, then run `sh ~/idnbot-android.sh boot`.

### Android 12 and newer: phantom process killer

Android 12+ kills an app's child processes when there are more than 32 of
them or they use a lot of CPU in the background. Debian and IDNBot are child
processes of Termux, so they can be killed too. Turn this check off one of
these ways:

- **Developer options → Disable child process restrictions** (Android 14+,
  if present). Developer options appear after tapping *Build number* 7 times
  in *About phone*.
- **Through `adb`** from a computer (USB debugging on):

  ```bash
  adb shell device_config set_sync_disabled_for_tests persistent
  ```

  ```bash
  adb shell device_config put activity_manager max_phantom_processes 2147483647
  ```

  ```bash
  adb shell settings put global settings_enable_monitor_phantom_procs false
  ```

Android 7–11 has no such limit.

## Updates, backups, and data

- **Updates** work from the dashboard as usual (About IDNBot → Updates):
  IDNBot replaces its own program and restarts.
- **Data** lives in `/root/idnbot` inside Debian, or from Termux at
  `$PREFIX/var/lib/proot-distro/installed-rootfs/debian/root/idnbot`.
  It holds the same files as on a computer: `idnbot.config.json`,
  `idnbot.key`, `idnbot.db`, `backups/`, and so on.
- **Daily backups** still run automatically. Download a backup to a computer
  from the dashboard now and then — uninstalling Termux deletes all data.

## Removing it

```bash
sh ~/idnbot-android.sh berhenti
```

```bash
proot-distro remove debian
```

The second command deletes Debian together with **all IDNBot data**.
Download a backup first if you still need it.

## Common problems

| Symptom | Try |
|---|---|
| `prosesor … belum didukung` (processor not supported) | This phone is not ARM/x86_64; IDNBot can't run on it yet. |
| IDNBot stops when the screen turns off | Check the battery setting, wake lock, the lock in recent apps, and (Android 12+) the phantom process killer. |
| `IDNBot belum menjawab setelah 60 detik` (no answer after 60 seconds) | Run `sh ~/idnbot-android.sh log` to see why. Slow phones sometimes need longer — check again with `status`. |
| Telegram doesn't reply | Make sure IDNBot was started through this script (inside Debian), not directly in Termux. Also check that no other IDNBot uses the same bot token. |
| Scheduled times are off | The script uses the phone's time zone; check Settings → Date & time. |
