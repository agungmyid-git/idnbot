---
title: "First run"
description: "Five setup steps: Telegram bot, owner, AI model, spending cap, save."
---


The setup page (`http://localhost:47200/setup`) has 5 steps:

1. **Telegram bot** — in Telegram, search for **@BotFather**, send `/newbot`,
   give it a name and a username ending in `bot`. Paste the token and click
   **Check**.
2. **Owner** — send any message (e.g. `halo`) to your bot, then click
   **This is me** next to your name. Only the owner can chat and approve
   actions.
3. **AI model** — pick a provider (OpenRouter, Vikey, Kenari, Claude, OpenAI, Gemini,
   DeepSeek, Groq, Ollama, …) or enter your own: name, endpoint, API key,
   model ID. Click **Test connection**. Token prices are optional.
   **Want it free?** If Ollama runs on this computer, click **Use Ollama
   (free)**; providers marked 🆓 have free models or quotas.
4. **Cost limit & mode** — monthly cost cap (Rp). *Light mode* is recommended
   for laptops, set-top boxes, and small VPSs.
5. **Save & run** — copy the **dashboard token** shown and keep it in a
   password manager. It signs you in from other browsers and is shown only
   once.

Every setting can be changed later in **Settings**.

**Signing in to the dashboard:** click **📨 Send code to Telegram**, then type
the 6 digits the bot sends to your Telegram (valid for 5 minutes). Tick
*Remember this device* to stay signed in for 30 days. The dashboard token
still works under *Sign in with the dashboard token*. **Sign out** is at the
bottom left.

