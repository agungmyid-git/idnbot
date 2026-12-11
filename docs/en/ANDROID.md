# IDNBot on an Android phone (Termux)

> Indonesian version: [ANDROID.md](../ANDROID.md)

An old Android phone you no longer use can become an IDNBot server that stays
on all the time. IDNBot has no Android app (APK). Its Linux program runs inside
**Debian**, installed in the **Termux** app through `proot-distro`. The phone
**does not need to be rooted**.

> **Status: experimental.** This has not been tested on many phones yet. If it
> works or fails on yours, let us know in a GitHub issue, with the brand,
> Android version, and the output of `uname -m`.

Why Debian: IDNBot's Linux program looks for DNS in `/etc/resolv.conf` and for
HTTPS certificates in `/etc/ssl`. Android has neither, so IDNBot run directly
in Termux cannot reach Telegram or the AI providers. Inside Debian both exist.

## What you need

| | |
|---|---|
| Android | **7 or newer** (a Termux requirement). Android 5–6 can only use an old, unmaintained Termux build — not recommended. |
| Processor | 64-bit ARM (`aarch64`) or **32-bit ARM (`armv7l`/`armv8l`)** — old 32-bit phones work too. |
| Free space | About 1 GB (Termux + Debian about 600 MB, IDNBot about 20 MB, the rest for data). |
| RAM | IDNBot itself uses only about 30 MB. On phones with 2 GB of RAM or less, Android closes Termux sooner — close other apps. |
| Also | A charger (the phone stays on), Wi-Fi, a Telegram bot token, and an AI model API key. |

> **Already running IDNBot somewhere else (e.g. a set-top box)?** IDNBot on the
> phone is a second, separate IDNBot with its own data. Give it **its own
> Telegram bot** (a new token from @BotFather). Two IDNBots sharing one token
> fight over the messages.

## 1. Install Termux

Download it from [F-Droid](https://f-droid.org/packages/com.termux/) or from
[Termux on GitHub](https://github.com/termux/termux-app/releases) (pick the
`universal` APK if unsure). **Not from Google Play** — that build is different
and less complete. Termux and its add-ons (Termux:Boot) must come from the
same source.

Open Termux, wait for `~ $`, then check the processor:

```bash
uname -m
```

`aarch64`, `armv7l`, or `armv8l` → carry on. Anything else → this phone cannot
run IDNBot yet.

## 2. Keep Android from killing Termux

Do this before installing anything:

- **Battery:** Settings → Apps → Termux → Battery → **Unrestricted** (menu
  names differ per brand).
- **Wake lock:** pull down the Termux notification → **Acquire wakelock**. The
  script below also does this automatically.
- **Xiaomi, Oppo, Vivo, etc.:** open the recent apps list, long-press Termux →
  the **lock** icon.
- **Android 12 and later:** see [Android 12+](#android-12-and-later-phantom-process-killer).

## 3. Install IDNBot

In Termux:

```bash
pkg install -y curl
```

```bash
curl -fsSLO https://raw.githubusercontent.com/agungmyid-git/idnbot/main/deploy/android.sh
```

```bash
sh android.sh install
```

The script installs `proot-distro` and Debian (about a 50 MB download), then
downloads the latest IDNBot for the phone's processor and verifies its
checksum. If `pkg update` asks anything, press Enter. It is safe to run again.

When it finishes, the script is also saved as `~/idnbot-android.sh`. The script
prints its messages in Indonesian; every command has an English name
(`install`, `start`, `stop`, `restart`) as well as an Indonesian one (`pasang`,
`mulai`, `berhenti`, `ulang`).

## 4. Start it

```bash
sh ~/idnbot-android.sh start
```

The first time, the phone's browser opens **http://localhost:47200/setup**.
Follow the usual 5 setup steps (see the [User Guide](../GUIDE.md#2-first-setup)).

After that, **do not type `exit` in Termux** — just switch to another app. The
Termux notification is what keeps IDNBot alive.

Other commands:

| Command | What it does |
|---|---|
| `sh ~/idnbot-android.sh status` | Whether IDNBot is running |
| `sh ~/idnbot-android.sh log` | Follow the log (Ctrl+C to leave) |
| `sh ~/idnbot-android.sh stop` | Stop IDNBot |
| `sh ~/idnbot-android.sh restart` | Stop, then start again |
| `sh ~/idnbot-android.sh boot` | Start automatically when the phone turns on |

## 5. Open the dashboard from a laptop

The IDNBot dashboard only listens on `localhost`, so from a laptop you open it
through an SSH tunnel to Termux. In Termux, once:

```bash
pkg install -y openssh
```

```bash
passwd
```

```bash
sshd
```

The phone's address is in Settings → Wi-Fi → the connected network. On the
laptop:

```bash
ssh -p 8022 -L 47200:localhost:47200 phone-address
```

Then open `http://localhost:47200` in the laptop's browser. Another way that
works from anywhere: [Tailscale](../GUIDE.md#open-from-your-phone-via-tailscale).

## Keeping it running

### After the phone restarts

Without Termux:Boot, IDNBot does not start by itself. Open Termux, then:

```bash
sh ~/idnbot-android.sh start
```

To make it automatic: install the **Termux:Boot** app (from the same source as
Termux), open it once, then run `sh ~/idnbot-android.sh boot`.

### Android 12 and later: phantom process killer

Android 12+ kills an app's child processes when there are more than 32 of them
or they use a lot of CPU in the background. Debian and IDNBot are child
processes of Termux, so they can be killed too. Turn this check off in one of
these ways:

- **Developer options → Disable child process restrictions** (Android 14+, if
  present). Developer options appear after tapping *Build number* 7 times in
  *About phone*.
- **With `adb`** from a computer (USB debugging on):

  ```bash
  adb shell device_config set_sync_disabled_for_tests persistent
  ```

  ```bash
  adb shell device_config put activity_manager max_phantom_processes 2147483647
  ```

  ```bash
  adb shell settings put global settings_enable_monitor_phantom_procs false
  ```

Android 7–11 do not have this limit.

## Updates, backups, and data

- **Updates** through the dashboard as usual (About IDNBot → Updates): IDNBot
  replaces its own program and restarts.
- **Data** lives in `/root/idnbot` inside Debian, or from Termux at
  `$PREFIX/var/lib/proot-distro/installed-rootfs/debian/root/idnbot`. It holds
  the same files as on a computer: `idnbot.config.json`, `idnbot.key`,
  `idnbot.db`, `backups/`, and so on.
- **Backups** still run daily. Download a backup to a computer from the
  dashboard now and then — if Termux is uninstalled, all data goes with it.

## Removing it

```bash
sh ~/idnbot-android.sh stop
```

```bash
proot-distro remove debian
```

The second command deletes Debian along with **all IDNBot data**. Download a
backup first if you still need it.

## Common problems

| Symptom | Try |
|---|---|
| `prosesor … belum didukung` (processor not supported) | This phone is not ARM/x86_64; IDNBot cannot run on it yet. |
| IDNBot stops when the screen turns off | Check the battery setting, wake lock, the lock in recent apps, and (Android 12+) the phantom process killer. |
| `IDNBot belum menjawab setelah 60 detik` (no answer after 60 seconds) | Run `sh ~/idnbot-android.sh log` to see why. Slow phones sometimes need longer — check again with `status`. |
| Telegram does not reply | Make sure IDNBot runs through this script (inside Debian), not directly in Termux. Also make sure no other IDNBot uses the same bot token. |
| Schedules run at the wrong time | The script uses the phone's time zone; check Settings → Date & time. |
