---
title: "Troubleshooting"
description: "Common symptoms and how to fix them."
---


| Symptom | Try |
|---|---|
| The dashboard won't open | Make sure IDNBot is running (Desktop icon), then open `http://localhost:47200`. If the port is taken, IDNBot uses the next one — check `idnbot.log`. |
| "Sign in to IDNBot" keeps appearing | Click **Send code to Telegram**. If Telegram isn't connected, use the dashboard token (see `auth_token` in `idnbot.config.json`). |
| Sign out every device | Change the dashboard token (`auth_token`) — all sign-in sessions end immediately. |
| Telegram doesn't reply | Home → Telegram status should say *connected* (details in System → Checks). Office/public networks sometimes block Telegram; try a phone hotspot. |
| "Model price not set" | Add the price in AI Models, or leave it (cost isn't counted). |
| The vault isn't indexed | The path must be the folder containing `.obsidian`. Click **Reindex**. |
| A PDF can't be read | Scanned PDFs aren't supported yet (needs OCR). |
| Update failed: repository not found | Private repository → add a GitHub token in Tools. |
| IDNBot refuses to start: "made by a newer IDNBot" | The data/settings come from a newer version. Install the latest version, or restore an older backup. |

Still stuck? Check `idnbot.log` in the IDNBot folder, or open an issue on
GitHub.

