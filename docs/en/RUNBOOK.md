# IDNBot operations runbook

> Indonesian version: [RUNBOOK.md](../RUNBOOK.md)

## Daily commands

| Action | Command |
|---|---|
| Status | `sudo systemctl status idnbot` |
| Start/stop/restart | `sudo systemctl start\|stop\|restart idnbot` |
| Log (live) | `sudo journalctl -u idnbot -f` |
| Log (last hour) | `sudo journalctl -u idnbot --since "1 hour ago"` |
| Health | `curl localhost:47200/healthz` |
| Manual backup | `sudo -u idnbot /opt/idnbot/backup.sh` or `POST /api/v1/backup` |
| List backups | `GET /api/v1/backups` |

## Backup & restore

- Automatic backups: install a daily timer that calls `deploy/backup.sh`
  (or cron: `0 3 * * * /opt/idnbot/backup.sh`).
- Backups are kept in `IDNBOT_BACKUP_DIR` (default `/opt/idnbot/backups`);
  the 7 newest are kept.
- Restore: stop the service, copy the backup file to `idnbot.db`, start the
  service, check healthz + one chat.
- Test restores regularly: copy a backup to another machine, run Core with
  `IDNBOT_DB_PATH` pointing at the copy, check the data.

## Upgrade

1. Back up first (`POST /api/v1/backup`).
2. `git pull` + build the new binary + `sudo ./deploy/install.sh ./idnbot`.
3. `sudo systemctl restart idnbot`; check healthz + chat.
4. If it fails: roll back (see DEPLOYMENT.md).

## Incidents

### Telegram does not reply
- Check the status in the dashboard (Telegram section) or
  `GET /api/v1/telegram/status`.
- `error` + "Unauthorized": the token is wrong or revoked → replace
  `IDNBOT_TELEGRAM_TOKEN`, restart. Core retries every 5 minutes.
- Other `error`: check the VPS network (`curl -I https://api.telegram.org`);
  polling retries automatically with a growing delay (up to about 1 minute).
- `connected` but messages are ignored: the user ID is not in
  `IDNBOT_TELEGRAM_ALLOW` (send `/id` to the bot), or the message came from a
  group (only private chats are processed). Look for "pesan Telegram
  diabaikan" (Telegram message ignored) in the log.
- Only ONE process may use a given token (two polling processes → a
  "Conflict" error from Telegram).

### Model provider fails
- The gateway fails over to the backup provider automatically (≤1 retry).
- If every provider fails: the task fails with a clear message; check the API
  keys and rates in `/etc/idnbot/idnbot.env`; check the log.
- With no API key, the system runs in degraded mode (mock).

### Spending cap reached
- New tasks fail with a "plafon" (cap) message. Check this month's cost in
  the dashboard.
- Action: wait for next month, raise `IDNBOT_MONTHLY_CAP` (restart), or check
  the audit log for wasteful tasks.

### Disk full
- Check `df -h`. Old backups (beyond the 7 newest) are deleted automatically.
- If the database has grown: `VACUUM` through a backup (a new backup is a
  compacted database), then swap the file while the service is stopped.

### Service will not start
- `sudo journalctl -u idnbot -n 50` — read the first error.
- Common causes: port in use, invalid `idnbot.env`, damaged database (restore
  from a backup).

## Monitoring

- Health endpoint: `GET /healthz` (no auth) — add it to an uptime monitor.
- Metrics: `GET /metrics` (Prometheus format; needs the token).
- Costs: watch this month's total in the dashboard; an alert is sent to
  Telegram at 80% of the cap.
