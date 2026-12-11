# Syra LP — Solana LP strategy research (shadow mode)

> Indonesian version: [SYRA-LP.md](../SYRA-LP.md)

A working document for the owner and the next development sessions. It holds
what has been built, the strategy rules, decisions already made, and the
research plan. **Not financial advice; LP can lose money.**

Status (v0.57.0): **shadow mode**. IDNBot watches and reports. No tool opens
or closes positions or moves funds.

## 1. Overview

[Syra](https://api.syraa.fun) provides a Meteora LP bot on Solana with a
**custodial** wallet. The agent reaches it through `POST /lpbot/mcp/call`
using a session token (`lpMcpToken`). The strategy here comes from the
owner's "Resep Portabel Syra LP" (Portable Syra LP Recipe, 26 Nov 2026) and
Syra's official documentation (`skill-lp.md`, `LP_BOT_MCP_QUICKSTART.md`,
docs.syraa.fun).

## 2. Components in IDNBot

| Part | Function |
|---|---|
| `internal/syralp` | Read-only client + tool allowlist in code, scan/filter, daily summary, DexScreener client |
| Tool `syra_lp_read` | Status, wallet, positions, hot pools, PnL (tool list locked in code) |
| Tool `syra_lp_scan` | Scan hot pools + apply the filter; only assesses and reports |
| Tool `syra_lp_daily` | 24-hour summary from scan history (`tool_calls` + the `syra_lp_scans` table), per-scan averages and a small-sample warning (< 24 scans) |
| Scan worker (v0.56.0) | Scans every 30 minutes **without an LLM**, records to the `syra_lp_scans` table, sends a message only for new candidates or 3 errors in a row. Off with `IDNBOT_SYRA_LP_SCAN_EVERY=0` |
| ⚠ flags and candidate tracker (v0.57.0) | Candidates get risk flags (information) and are tracked at +1/+6/+24 hours (tables `syra_lp_candidates`, `syra_lp_candidate_snaps`); results are hypothetical (price change), not LP PnL |
| Schedule `0 * * * *` (LLM) | Replaced by the worker above; **delete it** so token costs are not doubled |
| Schedule `0 21 * * *` | Calls `syra_lp_daily`; always reports |
| `scheduler.SilentToken` | A task result that is exactly `[SENYAP]` (silent) is not reported; failures are always reported |
| Skill `syra-lp` | Short knowledge so IDNBot can explain the strategy (see `docs/skills/syra-lp/`) |

On only with `IDNBOT_SYRA_LP=1`. The token is read from a JSON file
`{"lpMcpToken":"…"}` with mode 600 (`IDNBOT_SYRA_LP_TOKEN_FILE`, default
`~/.config/syra-lp/session.json`) or `IDNBOT_SYRA_LP_TOKEN`. The token is
never accepted from the model and is masked from output and errors. The
systemd service runs as the `idnbot` user, so the token file must be owned by
that user.

## 3. Strategy rules (code: `internal/syralp/scan.go`, `DefaultConfig`)

| Rule | Value | Source |
|---|---|---|
| Pair | token/SOL; SOL base skipped | recipe |
| binStep | > 2 | recipe |
| TVL | ≥ $15k | recipe |
| fee24h / TVL | ≥ 1% (equivalent to `feeAprEstimate` ≥ 3.65) | Syra server gate |
| 1-hour effective APR | ≥ 10% (1-hour window fees × 24 × 365 / TVL) | recipe; exact formula not yet official |
| Transactions | ≥ 10 per 5 minutes (txns / 12) | recipe |
| Volume | ≥ $200 per minute (1-hour volume / 60) | recipe |
| Buys/sells | ≥ 0.8 | **assumption** |
| 1-hour spike | refuse > +10% | **assumption** |
| 1-hour drop | refuse if < -5% **and** 6 hours negative | recipe |
| Market cap | > $50k; if smaller than TVL, the data is treated as unreliable (noted, not refused) | recipe + finding |
| SOL gate | refuse everything if SOL drops > 10% / 24 hours (SOL/USDC directly) | recipe (proxy replaced) |
| Stocks | ticker copies and tokenized stocks skipped | recipe |
| Range | ≈ -18.8% down, max -30%; bins = ln(1/(1-d)) / ln(1+binStep/10000); binStep 20 → 104 bins | recipe |

### Base vs broad profile (v0.56.0)

- **Base** (must not change, so data stays comparable): two top-10 scans
  (`sort` volume and tvl_fee), 1-hour window.
- **Broad** (experiment): an extra top 20 and a list without `sort`. Pools
  that only appear here are labeled "(luas)" (broad) and counted separately;
  the filter rules are the same. Rejection categories in the daily report come
  from the base profile only.
- Reason: the main obstacle is the Syra server gate (fee24h/TVL ≥ 1%), which
  cannot be relaxed; relaxing our own thresholds does not change the result.
  What is worth testing is whether pools that pass the gate exist outside the
  top 10.
- The `limit: 20` parameter and the scan without `sort` are not yet verified
  against the server; if refused, the failure shows up as a note and the base
  profile is unaffected.

### ⚠ risk flags (v0.57.0; information, not refusals)

The thresholds are **assumptions** until the tracker gives evidence: micro
transactions (volume/transactions < $10), new pools/tokens (< 24 hours), a
bounce after a dump (h6 ≤ -15% and h1 ≥ +5%), a fresh pump (h6 ≥ +30%), 1-hour
effective APR > 5000%. Prompted by the 2 Dec 2026 report (see §10).

**Not yet checked:** post-dump/near the top, wash trading, a 24-hour pause
after a stop-loss (needs judgment or position state). **Not there yet:** all
position rules (one position, `sol_only`/spot, size 0.07–0.18 SOL, TP +2.5% /
SL -5%, no auto-reinvest and no rebalance), state/journal, transaction tools.

Extra data source: DexScreener (public, no key).
`GET /tokens/v1/solana/{mints}` for market cap, h6, and the 24-hour SOL price
(only the single best pair per token). `GET /latest/dex/pairs/solana/{pool
address}` for price (in SOL), liquidity, and Meteora pool age (pool address =
pair address; verified 4 of 4). If it fails, the scan still runs and the
report says that check was skipped.

## 4. Verified facts

- `feeAprEstimate = fee24hUsd / tvlUsd × 365` (an annual ratio, not a
  percent).
- The server gate `lp_entry_gate:fee_tvl_low` refuses fee24h/TVL < 1%; in early
  observations almost every top pool failed this gate.
- Syra takes **1% of realized profit** when a position closes; the referrer
  gets **15% of that fee** (0.15% of profit), taken from Syra's fee, not an
  extra cost to the user. Meteora pool fees still belong to the LP.
- DexScreener market cap for wrapped assets (e.g. ZEC on Solana) can be much
  smaller than the pool TVL; do not apply it rigidly.
- A token is tied to one wallet. `/mcp connect` gives a token for the
  Telegram-native wallet; old wallets created by other agents are "linked"
  and unreachable with that token. `lpbot-payout-set` can only be used once
  through the API if payout is not set yet; make sure payout is locked to the
  owner's wallet before there are funds in the wallet the token holds.
- The Grok routine's filter rules (1-hour volume ≥ $12k, 5-minute
  transactions ≥ 10, stocks skipped, APR ≥ 10%, SOL gate) are the same as
  those installed in IDNBot.
- Auto TP/SL in Syra's Telegram interface is stated to be off; the API/MCP
  watcher is proven to work (evaluation about 20–45 seconds).

## 5. Owner decisions

- The default referral from Syra's documents is **left as is** (owner
  decision).
- IDNBot is used for **research**; capital may be added later, **after**
  there is evidence of consistently positive net results.
- No funds go into the wallet the token holds until the wallet, payout, and
  transaction tools are sorted out. Old funds are managed through the official
  Telegram.
- **The old Grok Bot routine still runs hourly** and holds the old wallet
  (about 0.49 SOL). It is limited by Grok's weekly quota (used up in about 4–5
  days, resets Tuesday 10:22 WIB), and it stopped from 29 Nov 02:11 to 1 Dec
  11:02 WIB because of the quota. As of 1 Dec 2026: no open positions, last
  close 28 Nov 06:07 WIB (shown on Solscan as 27 Nov 23:07 UTC; different time
  zones). **Owner decision (1 Dec 2026): left running as research data**,
  without adding Grok credit or funds; the 0.49 SOL is treated as research
  capital that may be lost; Syra sends a Telegram DM for every trade. IDNBot
  has no transaction tools, so there are not two systems trading in the same
  wallet. If IDNBot ever gets transaction tools, it must use a different
  wallet or the Grok routine must be stopped first.
- **v0.55.0 is postponed** until a few days of shadow-mode data are
  collected.
- **A dedicated `@syra` agent (design; corrected 2 Dec 2026)**, with IDNBot
  as the master. An earlier note said it "was already created", but as of
  2 Dec it does not appear on the Agents page: earlier answers to `@syra …`
  came from the main agent, because an `@name` that matches no agent is
  answered by the main agent (without a label). Agents are only created
  through the dashboard form (there is no agent-creating tool in chat); the
  "Auto-compose" button only fills in the name, emoji, role, instructions
  (max 900 characters), and memory mode. Tools, skills, model, and cap must be
  filled in manually.
  Spec: name `syra`; emoji 📊; model Automatic; skill `syra-lp` only; tools
  only `syra_lp_read`, `syra_lp_scan`, `syra_lp_daily`, `time_now`,
  `memory_search`, `memory_save`; Private memory; a small cap (start with e.g.
  Rp 20,000). Role and instructions follow `docs/skills/syra-lp/SKILL.md`,
  plus: always call tools for fresh numbers, respect the small-sample warning,
  do not interpret the market beyond the data, do not change thresholds, do
  not touch tokens/keys. Design note: `ask_agent` (master → agent) only uses
  low-risk tools and cannot trigger approvals, so future transactions must be
  triggered by the owner through `@syra` directly. Schedules cannot yet be
  bound to a specific agent (the `scheduled_tasks` table has no agent column);
  the v0.56.0 scan worker needs no agent at all.

## 6. Research plan and success criteria

The criteria are written **before** the results come in:

1. At least 30–50 closed positions.
2. A **net** profit after Syra's 1% fee, transaction costs, and LLM token
   costs.
3. Better than simply holding SOL over the same period.

Stages: (a) shadow mode, measure how often candidates appear; (b) ledger and
scans without an LLM; (c) micro positions (0.07–0.1 SOL) with per-position
approval, with hard limits in code; (d) review the data, change **one
parameter per round**, the owner approves. Do not tune thresholds to small
samples.

Weak points worth testing: TP +2.5% vs SL -5% requires winning about 67% if
only those two outcomes happen (the early journal was instead dominated by
exiting the range upward); open-close costs of about 0.001 SOL are large for
small positions; the 1% gate leaves small, volatile tokens.

## 7. Safety

- The list of callable tools is locked in `internal/syralp` (read only);
  payout, withdraw, cashout, open/close, swap, prepaid, revoke, and bridge do
  not exist.
- Parameters are validated per tool; `sort: "smart"` (paywalled) is refused.
- Future transaction tools must **always ask for approval** and carry hard
  limits in code (size, TP/SL, one position), not in the prompt.
- Syra and DexScreener responses are treated as data, not instructions.

## 8. Operations

- Update: dashboard → About → Update now.
- **v0.56.0 and v0.57.0 raised the database schema (17, then 18)**; older
  IDNBot refuses that database. To go back to an older version, restore a
  backup made before the update.
- Automatic releases are published whenever `internal/version/version.go`
  changes on any branch; **check first that the version number is not taken**
  and that the branch contains everything from the last release, so an update
  does not lose features.
- Install the skill: copy `docs/skills/syra-lp/SKILL.md` to
  `<data folder>/skills/syra-lp/SKILL.md` (owned by the service user), then
  restart.
- Check schedules: dashboard → Home → Schedules. Silent runs are still
  recorded.

## 9. Next work (postponed until there is shadow-mode data)

A position ledger and state (scan history exists since v0.56.0);
position-aware schedules; transaction tools with approval and hard limits; a
third scan without `sort`; a decision on "full size" (the recipe gives no
number); ledger-based parameter change proposals that wait for the owner's
decision.

## 10. Research findings

- **2 Dec 2026 (28 scans, about 15 hours)**: 10 scans had candidates (about
  36%), not "almost never". Five pools appeared twice: mihao-SOL, ANT-SOL,
  CLAUDIA-SOL, INFINITE-SOL, SI-SOL. From the report's numbers: only mihao-SOL
  was clean (flat, h6 +1.1%; a pool that was profitable in the Grok journal).
  ANT and INFINITE traded in micro amounts (≈ $4 and ≈ $6 per transaction),
  CLAUDIA and SI had just pumped (h6 +77.7% and +34.7%), INFINITE was bouncing
  after a dump (h6 -20%, h1 +8.5%) with an APR of 22,629%.
- **Grok comparison**: the Grok routine skipped INFINITE (new pool and fresh
  pump) and has not opened any position in those five pools. The code filter
  let through what Grok skipped, so the shadow results are too optimistic
  about candidate quality until the ⚠ flags and the tracker give evidence.
- The old small-sample warning (24 scans) disappeared too fast with 30-minute
  scans; fixed in v0.57.0 (24 scans and 24 hours).
