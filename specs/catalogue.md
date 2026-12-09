# v0.1 catalogue: the registry entries

Status: draft v3 (2026-12-09: v0.3's entries, §9); v2 (2026-12-08). Feeds the master spec §11; the master
spec is authoritative.

The simplest catalogue: one customer segment, one server, one database;
two actions; one event kind with two timings; three objective types; one
sensor. Each entry below is a registry entry in the sense of
[scenario-format.md](scenario-format.md) §5. The alert actions (set or
delete a rule, acknowledge an alert) are not registry entries: they
belong to the engine and are always available ([api.md](api.md) §3).

## 1. Components — D12

| Parameter | `server` default | `database` default | Range | Meaning |
|---|---|---|---|---|
| `boot_time` | 60s | 120s | 5s–30m | time from restart, resize or OOM to `up` |
| `base_mem_mb` | 512 | 512 | 0–RAM: at most the `ram_mb` of the box's size and of every size it may be resized to (stage 3; D99) | memory used at idle |
| `mem_per_inflight_mb` | 2 | 8 | 0–4096 | memory per request (server) or per active query (database) in flight |
| `max_queue` | 500 | 100 | 1–100,000 | backlog beyond which requests are rejected (worker queue; database connections) |

Both are boxes in the flow model ([flow-model.md](flow-model.md)); they
differ by defaults and by the role the v0.1 topology gives them. A box
has a `size` from the scenario's catalogue whose `for` matches its kind.

**Sizes** (`catalogue.sizes`): `id`, `for` (`server` or `database`),
`vcpu` (1–64), `ram_mb` (256–1,048,576), `disk_gb` (1–65,536; no mechanic
in v0.1, shown and priced only), `price_per_month` (money). Suggested
game prices, rounded from the research's hyperscaler and budget-cloud
figures (costs-and-hosting §3): 1 vCPU / 2 GB server about $15, 2 / 4 GB
about $30, 4 / 8 GB about $60; a small managed database about $25, the
next size about $50. They are labelled game prices.

## 2. Segment kind `self_serve` and its trait models

`self_serve` requires `initial_customers` (0–100,000), `price_per_month`
(money), `utc_offset` (`±HH:MM`), and the traits `activity` and
`journey`. `satisfaction`, `churn`, `acquisition` and `billing` default to
the v0.1 models with their defaults when omitted.

| Trait | Model | Parameters | Spec |
|---|---|---|---|
| activity | `weekly_table` | `weekdays[24]`, `weekend[24]`, each 0–1; both required (D103) | [scenario-format.md](scenario-format.md) §4 |
| journey | `request_response` | `requests_per_customer_per_second` (0–1,000), `apdex_t` (10ms–60s), `timeout` (≥ 4 × `apdex_t`, ≤ 300s), `steps[]` (at least one): `{box, cpu_ms (0.01–60,000), calls (default 1; 0–1,000)}`; every parameter required but `calls` (D103) | [flow-model.md](flow-model.md) |
| satisfaction | `asymmetric_stock` | `initial`, `adequacy`, `fall_time`, `rise_time` | [customer-model.md](customer-model.md) §2, §5 |
| churn | `linear_hazard` | `threshold`, `base_per_month`, `dissatisfied_per_active_day` | [customer-model.md](customer-model.md) §3 |
| acquisition | `steady_rate` | `per_month`, `threshold`, `independent_share`, `market_size` | [customer-model.md](customer-model.md) §4 |
| billing | `monthly_calendar` | none | [economy.md](economy.md) §2 |

## 3. Actions — D12

| Action | Target | Parameters | Available when (game state) | Effect |
|---|---|---|---|---|
| `restart` | a box | none | no restart or resize of the player's is in progress on the box | the box goes `restarting` for its `boot_time`, then `up` with an empty backlog |
| `resize` | a box | `size`: a size allowed for this box by the scenario, other than its current one | no restart or resize of the player's is in progress on the box | the box goes `resizing` for its `boot_time`, billed at the new size from now, then `up` at the new size |

Resizing costs downtime, as a stop-and-start resize of a cloud machine
does: resizing in business hours is felt. Neither action costs money
directly; the new size's price does.

The state condition depends only on what the player can know (D53): a
box that is up, down or restarting after running out of memory looks the
same to the player, so all three allow both actions, and only the
player's own restart or resize in progress blocks a new one
([visibility-and-availability.md](visibility-and-availability.md) §3).
A restart or resize issued during an out-of-memory restart replaces it.

## 4. Event kind `crash` — D19

The box stops: from the event's tick it is `down` and serves nothing.

| Parameter | Values | Default |
|---|---|---|
| `target` (top-level field) | a box id | required |
| `recovery` | `auto` (the provider or a watchdog brings it back) or `manual` (it stays down until the player restarts or resizes it) | required |
| `recover_after` | duration, 1m–7d; with `auto` only | required with `auto`, refused with `manual` (stage 3, D101) |

**Fires with effect** only if the target is `up` at the event's tick; a
crash on a box that is not up is recorded as fired without effect, and
the validator rejects a scenario in which that happens in the idle run
([validator.md](validator.md)).

**Every event declares `expect`:** `felt` or `unnoticed`. It is the GM's
stated intent, and the validator checks it. This resolves a tension in
the roadmap: the validator is to check that "every event fires and is
felt", while the simplest scenario's first crash is meant to go unnoticed.
Checking the declared intent covers both, and catches a "felt" crash that
lands at night as surely as an "unnoticed" one that lands at 10 a.m.

### Timings

| Timing | Syntax | Tick |
|---|---|---|
| fixed | `timing: {at: <instant>}` | the instant |
| windowed | `timing: {window: {from: <instant>, to: <instant>}}` | drawn at load, uniformly over the window's whole seconds, both ends included, from the stream `event:<id>` |

Background rates and conditional triggers are v0.3 timings, added beside
these.

## 5. Sensor `host_metrics_basic`

On every box in v0.1, free, not removable: the basic host metrics a
hosting provider shows. Each minute it publishes, for the box:

- `cpu`: the mean of `busy_b` over the minute's ticks the box was up, as
  an integer percent (rounded half up);
- `mem`: the mean of `mem_b / RAM_b` over the same ticks, as an integer
  percent, capped at 100.

If the box was up for none of the minute's ticks, the minute has **no
data** for both: the agent runs on the box and dies with it. History is
kept for 14 days. See
[visibility-and-availability.md](visibility-and-availability.md) §2.

## 6. Objectives — D18

| Objective | Parameters | Met | Failed |
|---|---|---|---|
| `survive` | none | at the end, if the game was not lost | at bankruptcy |
| `customer_count` | `at_least` (integer), `on` (instant, default `end`; may equal `end`) | customers ≥ `at_least` at the instant `on` | customers < `at_least` at `on` |
| `keep_cash_above` | `amount` (money) | at the end, if never failed | after any cash batch, balance < `amount` |

- "At the instant `on`" means the state after the last tick before `on`.
  An `on` equal to `start` has no tick before it: the objective is
  judged after tick 0, whose state still has the starting customers
  (D103).
- **An objective's status** is `pending` during play, then `met`,
  `failed`, or `unresolved`: the game ended before the objective could be
  judged (a `customer_count` dated after a loss, a `keep_cash_above` in a
  game lost to another objective) (D49).
- **The game ends at the first failure** (lost, reason
  `objective_failed:<index>`), or at bankruptcy (lost, `bankrupt`), or at
  `end`. At `end`, every objective resolves to met or failed; the game is
  won if all are met. When several failures fall on one tick, bankruptcy
  comes first, then the objectives in file order: the reason names the
  first, and the result lists them all.
- A scenario has at least one objective; `survive` is the usual first.
- **The result** at the end of the game (D50): outcome (`won` or `lost`), reason
  and every failure of the final tick, end instant, cash and the lowest
  balance reached, unbilled hosting, each objective's status; per
  segment, customers at the start and the end, customers won, customers
  lost by cause (unhappy with the service, other reasons), **customers
  not won** (rounded to one decimal, [customer-model.md](customer-model.md) §4),
  and **MRR** at the start and the end. MRR shows what late churn costs
  even when the game ends before the next bill. The omniscient result
  adds final satisfaction and the customer-minutes of bad service
  (minutes whose Apdex was below `adequacy`, times the customers active).

## 7. Notices

Player-visible, tick-stamped messages, each with a kind and a severity
(`info`, `warning`, `critical`). v0.1's kinds:

| Kind | Severity | When |
|---|---|---|
| `game_started` | info | tick 0, with the briefing |
| `customers_lost` | warning | a minute in which customers left, with the reason: "2 customers cancelled their subscription: 1 unhappy with the service, 1 for other reasons." |
| `customers_won` | info | a minute in which customers joined |
| `billing` | info | each billing batch: revenue, charges, expenses, balance |
| `action_started` | info | a player action applied |
| `action_completed` | info | a restart or resize finished |
| `objective_met` | info | an objective met before the end |
| `objective_failed` | critical | an objective failed |
| `game_ended` | critical if lost, info if won | the end of the game, with the result |

Nothing that happens to a box unprompted (a crash, an OOM, a recovery)
produces a notice: the player learns of it only through what they can
see, and through the alert rules they set on it.

**Notices are not alerts.** A notice is the game's own message; the
player does not define it, and it never changes the speed. An alert
comes from a rule the player set, can fire, resolve and be acknowledged,
and drops the speed to x1 ([api.md](api.md) §3).

## 8. Ledger entry kinds

`subscription_revenue`, `hosting_charge`, `recurring_expense`
([economy.md](economy.md) §2).

## 9. v0.3 entries

v0.3's entries are specified where their mechanics are: segment kind
`contract` and the new trait models in
[customer-model.md](customer-model.md) Part II and
[economy.md](economy.md) §5; event kinds `opportunity` and
`marketing_push`, the timings `background` and `when`, the offer
effects, the actions `accept_offer` and `decline_offer`, the objectives
and the notices in
[opportunities-and-events.md](opportunities-and-events.md); ledger
kinds in [economy.md](economy.md) §5.5. Every entry carries the
registry's four parts (name, parameters, implementation,
documentation), so the GM's catalogue and the player's reference are
generated with them.
