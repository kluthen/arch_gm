# Time model: ticks, speeds, calendar and cash timing

Research for open question Q4 ([concept-notes](../concept-notes.md)): what
are the time units for simulation, growth and billing? It builds on the
fixed-timestep flow model of [simulation-models](simulation-models.md) §8
[SIM-38] and the per-minute customer model of
[customer-model](customer-model.md) §7, and on the billing shapes in
[costs-and-hosting](costs-and-hosting.md). Those notes disagree on the tick
(1 game-second in §8.3, 1 game-minute in customer-model §7); §4 below
reconciles them. Section 4 is a **proposal**, not a decision.

## Summary

- Management games compress time by **one to five orders of magnitude**.
  Games that make you watch minute-level action run at roughly 20:1 to
  200:1 (RimWorld, Factorio, Cities: Skylines II). Games where months and
  years matter run at roughly 7,000:1 to 43,000:1 (OpenRCT2, OpenTTD).
- They all use an **integer tick at a fixed game-time step**. The speed
  setting changes how many ticks run per real second, never the step.
  Under load they run slower than the target, with unchanged results.
- **Multi-rate** is the norm. Paradox splits work into regular, daily,
  weekly, monthly and yearly ticks [TIME-09]. arch_gm needs the same:
  seconds for the flow model, minutes for customers, months for money.
- **Cash moves on calendar dates, not continuously.** Cloud usage accrues
  per second but is charged at the start of the next month [TIME-13].
  Enterprise invoices are paid 30–60 days after issue [TIME-15][TIME-16].
  Payroll is periodic [TIME-17]. Hardware is paid up front but depreciated
  over about 5 years [TIME-18]. Bankruptcy happens on those dates.
- **x1000 with x1 = real time is not enough to make months pass**: a
  30-day month takes 43 minutes and a year 8.8 hours. A real-time x1 keeps
  incidents legible; months need a faster top speed or a "run until"
  mode (§4).

---

## 1. How management and simulation games handle time

| Game | Tick | Game day in real time at base speed | Compression | Speeds, slow-down | Src |
|---|---|---|---|---|---|
| **Factorio** | 60 ticks per real second at speed 1 ("60 UPS") | Nauvis day = 25,200 ticks = 420 s (7 min) | ≈206:1 (day/night only; machines run in real seconds) | Speed changed by console or mods; the game slows down by itself when the CPU can't keep up | [TIME-01] |
| **OpenTTD** | 74 ticks per day. A tick is 27 ms since v14 (30 ms before) | ≈2.0 s (2.22 s before v14) | ≈43,000:1 | Wallclock mode: an economy month is 30 days and lasts 1 minute, a year 12 minutes. The change was made "to better align to real-time seconds" | [TIME-02] |
| **OpenRCT2** (RCT2) | 40 logical updates per second. A month advances 4 per tick up to 0x10000, so it is 16,384 ticks = 409.6 s | 409.6 s divided by the days in the month (13.2 s for 31 days) | ≈6,500:1 | At most 4 catch-up updates per frame (`kGameMaxUpdates`), so it slows down instead of spiralling | [TIME-03][TIME-04] |
| **RimWorld** | 60 ticks per real second at ×1 | 60,000 ticks = 16 min 40 s | ≈86:1 | ×1, ×3, ×6 (×15 in dev mode). "Forced slowdown" drops play to ×1 on some events (pause-on-threat options are reported by players, not verified). Fast speeds run "as close to the target as possible" | [TIME-05][TIME-06][TIME-07] |
| **Cities: Skylines II** | not published | "a bit over an hour" at normal speed; top speed takes a third of that | ≈20:1 to ≈65:1 | One day/night cycle counts as one *month*, and 12 days make a year. Visual time and economic time are decoupled | [TIME-08] |
| **Paradox** (CK3, EU4, HOI4, Vic3) | CK3/EU4: one tick = one day. HOI4: one hour. Vic3: six hours | varies with machine and game state | — | Work is split into tick categories. Tick time ("ticks per second") is the performance metric, so late games run slower | [TIME-09] |
| **Server Survival** | real-time arcade clock | no calendar; pressure ramps over 10 real minutes | 1:1 | — | [ART-01] |

Not verified (no primary source found): real day length and auto-pause
rules in Prison Architect, Two Point Hospital and Startup Company [ART-03],
and Paradox's per-speed real day length.

**Patterns:**

- **Two compression regimes.** Below ~200:1 the player watches actions
  happen (a colonist walks, a belt moves). Above ~5,000:1 the player
  watches the economy and the calendar (OpenTTD, OpenRCT2). Cities:
  Skylines II shows the tension most clearly. It gave up on a realistic
  calendar and made a visual day count as a month, so seasons fit into
  watchable play [TIME-08]. OpenTTD went the other way and made economic
  units real minutes [TIME-02].
- **Slowing down on events is common and is a design lever.** RimWorld
  forces ×1 on some events and locks the time controls meanwhile
  [TIME-07]. arch_gm's "drop to x1 on a configured alert" (C6, P3) is the
  same mechanism, with the twist that the trigger must be bought.
- **Target speed versus achieved speed.** Every game above treats the
  speed setting as a target. Under load it runs fewer ticks per real
  second, and the simulation result does not change [TIME-01][TIME-03][TIME-06].

## 2. Multi-time-scale simulation techniques

### 2.1 Fixed timestep, decoupled from rendering and speed

Fiedler's "Fix your timestep" [TIME-10] (already summarised as [SIM-38])
gives the core loop. Real time fills an accumulator, the simulation
consumes it in whole `dt` steps, and the renderer interpolates between the
last two states. Its warnings matter here:

- **Spiral of death:** when a step costs more real time than it
  simulates, the loop falls further behind. The fix is to clamp the steps
  per frame (as OpenRCT2 does with `kGameMaxUpdates = 4` [TIME-04]) and
  accept a lower achieved speed.
- **Determinism requires a fixed step.** Same initial state, same inputs
  and the same `dt` give bit-identical results on one platform. Compiler,
  OS or instruction-set differences can still break it [TIME-11] (P6).

### 2.2 Why speed must not change the step

A tempting shortcut is to make speed scale `dt` (×1000 → `dt` = 1000 s), or
to sub-step differently per speed. This **breaks replay and fairness**:

1. **Integration error depends on `dt`.** Backlog `Q += (λ−μ)·dt`, its
   clamp at 0 and `1 − exp(−dt/τ)` smoothing follow different trajectories
   [SIM-38]. A queue that fills and drains within 200 s vanishes at
   `dt` = 1000 s.
2. **Threshold crossings move.** Alerts, timeouts, breakers and customer
   "incidents" (`x_s < a_s`) are detected at step boundaries, so they fire
   later or not at all.
3. **Feedback changes.** Retries feed the *next* tick (§8.3), so the loop
   gain per tick depends on `dt`: a retry storm can exist at one speed only.
4. **Event/state order changes.** An event at t = 1,234 s meets the state
   of t = 1,000 s instead of t = 1,233 s.
5. **Replays break.** P5 replays scenario + seed + actions. If results
   depend on the speeds chosen, speed becomes game state.

**Fix:** `dt` is a constant of the engine. Time is an integer tick count.
Speed only sets how many ticks the server runs per real second (1 at ×1,
1,000 at ×1000). Player actions are stamped with the **tick** at which
they apply (the next tick boundary), never with wall-clock time. The alert
that drops play to ×1 is evaluated inside the tick loop. The engine then
stops the current batch at that exact tick, whatever the speed. A replay
run headless at maximum speed then matches the live game bit for bit.

### 2.3 Multi-rate (fast and slow processes)

Multirate integration, with small steps for fast components and large
steps for slow ones, is an established numerical method; Gear & Wells
(1984) is an early automatic scheme [TIME-12]. In games the simple version is a common base tick with slower
layers that run every N ticks. Victoria 3 separates yearly, monthly,
weekly, daily and per-tick work, because "some work might not need to
happen as often as others" [TIME-09]. Two rules keep it sound and deterministic:

- **N is a fixed integer and the layer order inside a tick is fixed.**
  The minute layer runs on ticks where `tick % 60 == 0`, after the second
  layer. It never depends on speed.
- **Slow layers read integrals, not samples.** If the customer layer
  sampled the flow layer's Apdex once a minute, a 20 s outage between two
  samples would go unseen. Instead, the fast layer accumulates
  exposure-weighted sums over the minute, and the slow layer reads the
  mean, the min and the bad-seconds count. This is the anti-aliasing step,
  and it also matters for the UI (§4.6).

### 2.4 Events between ticks

Scheduled events (GM schedule, hardware delivery, renewals, invoices) sit
in a priority queue keyed by `(tick, sequence)` and are applied at the
start of their tick, as in discrete-event engines [SIM-35]. With a 1 s
tick, quantising an event to the next second costs nothing visible. Events
that the simulation itself generates (an alert, a timeout cascade) are
handled in the same queue, so ordering stays total and reproducible.

## 3. Real-world timing of cash

| Flow | When value is consumed | When cash moves | Src |
|---|---|---|---|
| Cloud compute and metered services | per second (EC2: 60 s minimum) [COST-11] | AWS charges the default payment method "automatically at the beginning of each month" for the previous month. With ACH debit, the charge starts within 10 days of the start of the month | [TIME-13] |
| Provider SLA credits | measured over the month | credited against future bills of the affected service, on a claim made by the end of the second billing cycle | [COST-17] |
| Self-serve SaaS subscription | continuous over the period | card charged at the start of each billing period (`charge_automatically`). Annual plans are paid up front, usually at a discount [COST-59] | [TIME-14] |
| Enterprise SaaS contract | over the contract term | invoice sent (`send_invoice`) with a payment window. Net 30 = "30 days from the invoice date", common in B2B. An unpaid invoice goes `past_due`, and dunning can act 30, 60 or 90 days later | [TIME-14][TIME-15] |
| EU B2B payment terms | — | contractual payment periods may not exceed 60 calendar days unless expressly agreed and not grossly unfair to the creditor. Public authorities must pay within 30 days | [TIME-16] |
| Payroll | continuous | periodic. US private establishments (Feb 2023): biweekly 43.0%, weekly 27.0%, semimonthly 19.8%, monthly 10.3% | [TIME-17] |
| Owned hardware | over its life | paid at purchase (delivery after a lead time of weeks [COST-44]). For accounts, computers and peripheral equipment have a 5-year recovery period. 37signals plans a 5–7 year life [COST-37] | [TIME-18] |

**Cash versus profit.** Depreciation spreads a hardware purchase over
years in the P&L, but the cash leaves on day one. Annual prepayment brings
cash in before it is earned, and net-30 invoices bring it in after.
Cloud bills arrive a month after use, which works like a short loan. A
company can be profitable on paper and still run out of cash, and C11
makes cash the loss condition. **Runway** is cash divided by net monthly
burn. Graham's "default alive" test asks whether the company, with
constant expenses and the recent revenue growth, reaches profitability
"on the money they have left" [TIME-19].

## 4. Recommendation (PROPOSAL, not a decision)

### 4.1 Tick and clock

- **Base tick dt = 1 game-second**, the engine's clock an `int64` tick
  count since scenario start. Retry storms, timeouts, failover and cache
  stampedes play out over seconds, so a 10 s tick would blur exactly the
  lessons §8 targets. Every other unit is derived from the tick count by
  integer arithmetic.
- **Layers** (fixed order inside a tick):

| Layer | Period | Content |
|---|---|---|
| Events | every tick | apply queue entries with `tick ≤ now`, player actions stamped for this tick |
| Flow | 1 s | simulation-models §8.3; accumulate per-minute integrals; evaluate alerts |
| Customers | 60 s | customer-model §7 with Δt = 1 min (as it already proposes), fed by minute integrals; signal delay lines |
| Traffic tables | 60 s | diurnal/weekly `A_s(local hour, weekday)` stepped or interpolated per minute |
| Ledger | 1 day (00:00 UTC) | close the day's usage accruals; check runway; chart snapshots |
| Billing | calendar month | invoices, card charges, provider bills, payroll, SLA credits (§4.4) |

- Rates given per month or per year in a scenario (churn hazards, Bass
  `p`/`q`, growth) are converted once, at load, into per-tick or
  per-minute constants, so no `pow` runs in the loop (P6).

### 4.2 What x1 means, and real durations

**x1 = real time (1 game-second per real second)**, as P4 already assumes
("at x1000, one game day passes in about 86 s"). After an alert drops play
to x1, a 30 s failover takes 30 s on screen, so the player can watch it
and act during it. The table also shows option B, x1 = 1 game-minute per
real second, for comparison. One month = 30 days in this table.

| Speed | Ticks / real s (A) | A: real time per game day | A: per month | A: per year | B: per day | B: per month | B: per year |
|---|---|---|---|---|---|---|---|
| x1 | 1 | 24 h | 30 days | 365 days | 24 min | 12 h | 6.1 days |
| x10 | 10 | 2.4 h | 72 h | 36.5 days | 2.4 min | 72 min | 14.6 h |
| x100 | 100 | 14.4 min | 7.2 h | 3.65 days | 14.4 s | 7.2 min | 87.6 min |
| x1000 | 1,000 | 86.4 s | 43.2 min | 8.8 h | 1.44 s | 43.2 s | 8.8 min |
| *x10,000* | 10,000 | 8.6 s | 4.3 min | 53 min | — | — | — |

For reference, RimWorld's ×1 day (16 min 40 s) is close to A's x100, and
OpenRCT2's day (≈13 s) and OpenTTD's (2 s) are close to A's x10,000 and
B's x1000.

**x1000 is not enough for months under option A.** A 12-month scenario
spends nearly 9 hours at top speed, while annual renewals, depreciation
and hardware lead times need months to pass in a session. Two ways out:

- **A+ (recommended):** keep x1 = real time and add a top step of
  **x10,000** (a month in ~4 minutes) plus **"run until"**: run uncapped
  until the next alert, a chosen date, or the end of the month. Like the top speed of
  Paradox games, whose pace is bound by tick time [TIME-09], it runs as
  fast as the machine allows. This widens C6's ladder, so the owner decides.
- **B:** keep exactly four speeds and anchor x1 at 60:1. Months then pass
  at x1000, but at x1 a 30 s failover lasts half a second and a retry
  storm is invisible. Incidents would need a fifth, slower "real time"
  speed anyway, which is A by another name.

### 4.3 Calendar

- **A real Gregorian calendar in UTC**, starting at a date the scenario
  sets (for example a Monday at 00:00), with segments given fixed UTC
  offsets and no daylight saving (*assumption: DST adds rules for no
  teaching gain*). Weekdays, business hours, time zones and monthly cloud
  bills all depend on real dates, and the GM can write "renewal on
  1 March". Go's `time` package derives the date from the tick count with
  integer arithmetic.
- Alternative: 30-day months, as OpenTTD's economy month does [TIME-02].
  Every month has the same revenue, at the cost of realism. Displayed
  monthly figures should show the days in the month either way.

### 4.4 When cash moves (booking rules)

| Item | Accrues | Hits cash |
|---|---|---|
| Cloud/metered usage | per tick, as an "unbilled this month" estimate shown live | charged on day 3 of the next month (AWS-like, *day: assumption* inside [TIME-13]'s "beginning of each month") |
| Flat monthly hosting, tools | — | on the 1st, in advance |
| Owned hardware | depreciated monthly over 60 months in the P&L view | in full at order (option: deposit + balance on delivery) |
| Payroll and staff | — | on the last working day of the month (scenario may choose biweekly) |
| Self-serve revenue | — | at signup and on each monthly anniversary (annual plans: 12 months up front) |
| Enterprise revenue | over the term | invoice at term start (annual or quarterly), cash at net 30 (scenario: 30/60, late-payer risk) |
| SLA credits owed | measured per contract window | deducted from that customer's next invoice |
| Refunds | — | on claim (customer-model delay 1–30 days) |

- **Ledger in integer minor units** (for example micro-dollars in
  `int64`). Per-second prices such as $30/month ≈ $0.0000116/s cannot be
  added up exactly in cents. Integer accrual is exact and the same on
  every architecture.
- **Bankruptcy:** checked at each cash event. The game is lost when a
  payment leaves the balance below zero (a scenario may grant an overdraft
  or N days' grace). The UI shows the cash balance, the unbilled cloud
  amount, the scheduled payments for the next 30 days, and runway.
- **Accounting period = the calendar month** (P&L, MRR, invoice cycle).
  The cash ledger itself is continuous, since bankruptcy is decided by
  cash, not by monthly profit.

### 4.5 Compute budget

The budget per tick is `1 / (ticks per real second)`: **1 ms at x1000**
and **100 µs at x10,000**, including amortised snapshot work. The minute
layer runs 1/60 as often (≈17 times per real second at x1000). "Run until"
and the headless validator are CPU-bound. A 12-month run is 31.5 M ticks,
so at an *assumed* 10–50 µs per flow tick for a mid-size topology it would
take about 5–26 minutes. That is acceptable for x10,000 play but slow for
P7/P9 validation of many scenarios. A possible remedy, to measure first:
a **quiescent macro-step**. When the flow layer has no backlog, no retries
in flight and no alert near its threshold, and no event falls before the
next minute, it computes the minute in one step, since below saturation
it returns steady-state values (§8.4). The skip is decided only from
state, so it stays deterministic and independent of speed. Golden replay
tests should compare it with plain 1 s stepping.

### 4.6 UI at high speed

At x1000 a 10 Hz snapshot covers 100 ticks. Snapshots must carry the
interval's min/max/mean and the alert flags, not just the last state.
Otherwise a 20 s outage disappears between frames, which is the same
aliasing problem as in §2.3. The UI shows the target speed and the
achieved speed separately [TIME-06].

### 4.7 Trade-offs

A 1 s tick costs CPU at month scale but buys faithful second-level
dynamics and one clock for everything. A real-time x1 is honest about
incidents but needs a wider speed ladder (a change to C6). A real
calendar adds date arithmetic but makes weekdays, time zones, billing and
GM-written dates natural. Monthly cash events make bankruptcy lumpy, by
design: the player can see a cliff coming (payroll day, the cloud bill on
the 3rd, a hardware order) and plan for it. That is the runway lesson.

## Sources

| id | title | author/org | URL | accessed | what it supports |
|---|---|---|---|---|---|
| TIME-01 | Game-tick | Factorio Wiki | https://wiki.factorio.com/Game-tick | 2026-12-07 | 60 UPS, day = 25,200 ticks (7 min), automatic slowdown when the CPU can't keep up |
| TIME-02 | Timekeeping (news, 2024-03-23) | OpenTTD | https://www.openttd.org/news/2024/03/23/timekeeping.html | 2026-12-07 | 74 ticks/day, 30 → 27 ms tick, ≈2 s day, wallclock mode: 30-day month = 1 min, year = 12 min |
| TIME-03 | Date.h / Date.cpp (source) | OpenRCT2 | https://github.com/OpenRCT2/OpenRCT2/blob/develop/src/openrct2/Date.cpp | 2026-12-07 | `kTicksPerMonth = 0x10000`, increment 4 per tick, day derived from month length |
| TIME-04 | Game.h (source) | OpenRCT2 | https://github.com/OpenRCT2/OpenRCT2/blob/develop/src/openrct2/Game.h | 2026-12-07 | `kGameUpdateFPS = 40`, `kGameMaxUpdates = 4` (catch-up clamp) |
| TIME-05 | Time | RimWorld Wiki | https://rimworldwiki.com/wiki/Time | 2026-12-07 | Day = 60,000 ticks = 16 min 40 s, 15-day quadrums, 60-day year |
| TIME-06 | Tick | RimWorld Wiki | https://rimworldwiki.com/wiki/Tick | 2026-12-07 | 60 ticks/s at ×1, speeds ×3/×6/×15, runs "as close to the target as possible" |
| TIME-07 | No Forced Slowdown (mod page; read via search summary, page returned 403) | Nexus Mods | https://www.nexusmods.com/rimworld/mods/408 | 2026-12-07 | Vanilla forces ×1 and locks time controls on some events (secondary) |
| TIME-08 | Climate & Seasons (feature page / dev diary #8) | Paradox Interactive / Colossal Order | https://www.paradoxinteractive.com/games/cities-skylines-ii/features/climate-seasons | 2026-12-07 | Day "a bit over an hour" at normal speed, a third at top speed, day/night cycle = one month, 12-day year |
| TIME-09 | Victoria 3 Dev Diary #76: Performance | Paradox Interactive | https://www.paradoxinteractive.com/games/victoria-3/news/dev-diary-76-performance | 2026-12-07 | Yearly/monthly/weekly/daily/regular ticks, tick = 6 h (Vic3), 1 day (CK3/EU4), 1 h (HOI4), tick time as the metric |
| TIME-10 | Fix Your Timestep! | Glenn Fiedler | https://gafferongames.com/post/fix_your_timestep/ | 2026-12-07 | Accumulator, interpolation, spiral of death, determinism with a fixed step |
| TIME-11 | Deterministic Lockstep | Glenn Fiedler | https://gafferongames.com/post/deterministic_lockstep/ | 2026-12-07 | Same inputs + fixed dt = bit-identical; floating-point varies across compilers and architectures |
| TIME-12 | Multirate linear multistep methods (BIT 24(4):484–502, 1984) | C. W. Gear, D. R. Wells | https://doi.org/10.1007/BF01934907 | 2026-12-07 | Multirate integration: different step sizes for fast and slow components |
| TIME-13 | Making payments (AWS Billing User Guide) | AWS | https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/manage-making-a-payment.html | 2026-12-07 | Default payment method charged at the beginning of each month for the previous month; ACH within 10 days |
| TIME-14 | Billing collection methods | Stripe | https://docs.stripe.com/billing/collection-method | 2026-12-07 | `charge_automatically` vs `send_invoice`, due dates, `past_due`, dunning actions at 30/60/90 days, wire transfers for enterprise |
| TIME-15 | How to offer net 30 terms | Stripe | https://stripe.com/en-ca/resources/more/how-to-offer-net-30-terms-a-guide-to-this-common-payment-term | 2026-12-07 | Definition of net 30, common in B2B, cash-flow gap |
| TIME-16 | Directive 2011/7/EU on combating late payment in commercial transactions | European Parliament and Council | https://eur-lex.europa.eu/eli/dir/2011/7/oj | 2026-12-07 | B2B payment terms capped at 60 days unless agreed; public authorities 30 days (read via search summary) |
| TIME-17 | Length of pay periods in the CES survey | U.S. Bureau of Labor Statistics | https://www.bls.gov/ces/publications/length-pay-period.htm | 2026-12-07 | Feb 2023: biweekly 43.0%, weekly 27.0%, semimonthly 19.8%, monthly 10.3% |
| TIME-18 | Publication 946 (2025), How To Depreciate Property | IRS | https://www.irs.gov/publications/p946 | 2026-12-07 | Computers and peripheral equipment: 5-year recovery period; straight-line deducts the same amount each year |
| TIME-19 | Default Alive or Default Dead? | Paul Graham | https://paulgraham.com/aord.html | 2026-12-07 | Runway framing: reach profitability on the money left, at constant expenses and recent growth |
