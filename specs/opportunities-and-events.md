# Opportunities, marketing pushes, event timings and objectives (v0.3)

Status: draft v1 (2026-12-09), written under the owner's delegation of
v0.3's preparation (spec D208–D211). Feeds the v0.3 master spec §8 and
§10; the master spec is authoritative.

v0.3 gives the game master three new levers beside the crash: an
**offer** the player accepts or declines (the roadmap's *opportunity*,
P14), a **marketing push** that brings prospects, and two new timings
(a background rate, a conditional trigger). Objectives gain a period.

## 1. Events in general (v0.3)

- An event's top-level `target` is now required or refused by its kind:
  `crash` requires a box (as before), `marketing_push` a segment,
  `opportunity` refuses one.
- `expect` takes the values its kind allows: `felt` or `unnoticed`
  (`crash`, as before); `felt` (`marketing_push`); `offered`
  (`opportunity`, §2). The validator checks each
  ([validator.md](validator.md) §5).
- An event fires in the Queue phase's event class, in file order, as
  before; each occurrence of a background event fires there too.

## 2. Offers: event kind `opportunity` (D208)

The game master schedules an **offer**: its terms, its requirements in
words, and a deadline to answer. The player accepts or declines it.
Accepting applies its **effects**. Every later version reuses this to
bring its theme in ("a colocation provider offers a cage").

```yaml
- id: big-deal
  kind: opportunity
  timing: {window: {from: "2027-02-01T09:00:00Z", to: "2027-02-05T17:00:00Z"}}
  expect: offered
  params:
    category: business                 # business or tech: a label only
    title: "Hartley Group wants a pilot"
    offer: |
      Hartley Group (400 users) will sign a 12-month contract at
      $36,000 a year, invoiced quarterly at net 60.
    requirements: |
      They expect the service to stay up during UK office hours.
    answer_within: "3d"
    effects:
      - {kind: add_account, segment: firms,
         account: {id: hartley, label: "Hartley Group", users: 400,
                   contract_value: "36000.00", term_months: 12,
                   invoicing: quarterly, payment_terms_days: 60}}
      - {kind: add_objective, objective: {kind: account_renews,
         params: {segment: firms, account: hartley}}}
```

- **On firing**, an offer opens, with id the event's id (a background
  occurrence `n`, from 1: `<id>:<n>`, a colon no identifier contains:
  D222). The player view lists open
  offers (id, category, title, offer and requirements text, deadline,
  each effect described) and a notice `offer_received` (info) says so.
- **Two actions**, `accept_offer` and `decline_offer`, target an open
  offer. Like every action, the scenario must list them in
  `availability.actions` (stage 3 requires both when it has an
  `opportunity` event). Their precondition is that the offer is open,
  which the player sees: availability stays free of hidden state.
- **Accepting** applies the effects in order, at the action's tick;
  notice `offer_accepted`. **Declining** closes it; notice
  `offer_declined`. **Unanswered at the deadline** (fired tick +
  `answer_within`, 1h–30d), it lapses: notice `offer_lapsed`, the same
  as declining.
- **Requirements are words.** What is checked is what the effects
  attach: an objective, a constraint written as one. Preconditions to
  accept (the player must have a bigger server first) were rejected:
  they make the offer a puzzle about the listing, and a precondition on
  anything but what the player sees would leak state.

### Effects

Each effect is a typed entry (`kind` plus its fields) of a new registry,
**offer effects**. 1 to 16 per offer.

| Effect | Fields | What accepting does |
|---|---|---|
| `cash` | `amount` (signed money) | books an `offer_payment` entry at once (a signing fee, a price to pay); the cash checks run |
| `add_expense` | `expense` (a recurring expense line, `due` included) | adds the line; it is first paid on its next due date |
| `activate_segment` | `segment` | a segment declared `active: false` becomes active with its `initial_customers` (or accounts); it generates no traffic, pays nothing and is not in the player view before |
| `add_account` | `segment` (a `contract` segment), `account` (§10 of the customer model, without `started`) | the account joins; its term starts at the next 00:00 UTC, its first invoice issued then |
| `add_objective` | `objective` | adds the objective after the scenario's, in acceptance order; its instants may be written as offsets from the acceptance (`"+30d"`) |
| `unlock_actions` | `actions` (action kinds) | adds them to the availability state |
| `unlock_sizes` | `box`, `sizes` | adds sizes to the box's resize list (a discount or a free tier is a cheaper size made available) |
| `start_push` | the `marketing_push` parameters and `segment`, optional `delay` | starts a push (§3) at the acceptance tick plus `delay` |

- **Business offers** bring customers and deals (`add_account`,
  `activate_segment`, `start_push`); **tech offers** bring tools,
  discounts or free tiers (`unlock_sizes`, `unlock_actions`, `cash`,
  `add_expense`). Providers and monitoring tools arrive with their own
  versions (v0.6, v0.10), as more effects or more unlockable entries.
- **Availability becomes game state that changes** (v0.1 MS §13.3
  foresaw it): the unlocked actions and sizes are part of the state, its
  hash and the save's replay; `more_locked` keeps its meaning against
  the current availability.
- Stage 3 checks every reference in every effect (segment, box, sizes
  in the catalogue, action kinds, a segment to activate declared
  `active: false` and activated by at most one offer), and that an
  inline objective is valid.

## 3. Marketing pushes: event kind `marketing_push` (D209)

A campaign, a conference talk, a forum post: a burst of **prospects**
who try the service. They convert into customers according to how it
held up while they tried it.

| Parameter | Default | Range | Meaning |
|---|---|---|---|
| `target` (top-level) | required | a `self_serve` segment | who the prospects would become |
| `prospects` | required | 1–100,000 | how many come over the push |
| `duration` | required | 10m–30d | over which they arrive, evenly |
| `visit_length` | 10m | 1m–4h | how long each prospect's trial visit lasts |
| `conversion` | 0.1 | 0–1 | the share who sign up if the service held up |
| `min_apdex` | 0.5 | 0–0.95 | at or below this Apdex, nobody signs up |
| `announce` | `none` | `none`, `at_start`, `ahead` | the notice the player gets |
| `ahead` | — | 1h–30d, with `announce: ahead` only | how long before the start |

- **Traffic.** Prospects arrive at `prospects / duration` per minute.
  Each visits for `visit_length` at full activity, whatever the hour
  (the push brings them), on the segment's journeys at its
  per-customer rates: visitors in the system = arrivals per minute ×
  visit length in minutes. A large push is a flash crowd.
- **Conversion, per minute,** of that minute's arrivals:
  `q = clamp((X − min_apdex) / (adequacy − min_apdex), 0, 1)`, `X` the
  minute's Apdex as the segment's journeys felt it (weighted, customer
  model §7), `adequacy` the segment's. `prospects_minute · conversion ·
  q` adds to an accumulator (starting at one half), whole customers
  join the segment at the minute's end (notice `customers_won`, reason
  *from the marketing push*); `prospects_minute · conversion · (1 − q)`
  adds to the segment's customers not won.
- **Notices.** `marketing_push_announced` (info) `ahead` before the
  start, or `marketing_push_started` (info) at the start, as
  `announce` says; nothing with `none` (the push still comes: the
  player meets it through load). A push started by an accepted offer is
  always announced at its start.
- **New customers join the segment's stock:** they have no satisfaction
  of their own; a cohort that keeps its own for a while (v0.1's
  extension-points idea) is not modelled (D209). Churned customers go
  back to the market (Bass) or simply leave (steady rate).
- Stage 3 refuses a push on a `contract` segment.

## 4. Timings: background and conditional (D210)

| Timing | Syntax | Ticks |
|---|---|---|
| fixed, windowed | v0.1's `at`, `window` | unchanged |
| **background** | `timing: {background: {mean_interval: "3d", from?, to?, max?}}` | a Poisson process: gaps drawn at load, exponential with mean `mean_interval` (1h–365d), rounded down to whole seconds and at least 1 s, from `from` (default `start`) until `to` (default `end`), at most `max` occurrences (default 100, at most 1,000), from stream `background:<id>` |
| **conditional** | `timing: {when: {observable, op, value, for?}, delay?}` | once: at the first minute's end where the condition has held for `for` (1m–30d, default 1m), plus `delay` (0–30d, default 0), as a queue entry |

- A background gap is `−mean · ln(1 − u)`, `u` uniform in `[0, 1)` from
  the event's stream, `ln` Go's `math.Log` (exact on x86-64, rule 2 of
  the arithmetic rules). Every occurrence fires the event kind with the
  same parameters; each counts as a firing.
- A conditional's `observable` is any **omniscient** observable name
  (`app.cpu`, `bakeries.customers`, `cash`, `bakeries.satisfaction`…):
  the game master's trigger is the game's, not the player's, so it may
  read hidden state; nothing of it is shown. `op` is `<`, `<=`, `>`,
  `>=`; `value` a decimal (or money for `cash`, `mrr`). Evaluated at
  each minute's end, after the customer model. It draws nothing.
- A conditional that never fires does not fire: the validator reports
  whether it fired in the idle run (a warning, not a finding: it may be
  meant for a line of play only, [validator.md](validator.md) §5).

## 5. Objectives: a period, and three new kinds (D211)

Every objective may take **`on: <instant>`** (judged at an instant) or
**`during: {from, to}`** (held over a period), not both; each kind has a
default. Instants follow v0.1's rule ("at the instant" means the state
after the last tick before it); `during` holds at every minute's end
and after every cash batch in `[from, to)`.

| Objective | Parameters | Default mode | Met | Failed |
|---|---|---|---|---|
| `survive` | none | the whole game | as v0.1 | as v0.1 |
| `customer_count` | `at_least`, `segment` (optional: all segments) | `on: end` | at `on`, or at the end of `during`, if it held | customers < `at_least` at `on`, or at any judging point in `during` |
| `keep_cash_above` | `amount` | `during` the whole game (v0.1's meaning) | at the end of the period | balance < `amount` at any judging point in it (or at `on`) |
| `mrr_at_least` (new) | `amount`, `segment` (optional) | `on: end` | MRR ≥ `amount` at `on` / throughout `during` | otherwise, when seen |
| `customers_lost_at_most` (new) | `count`, `segment` (optional), `cause` (`unhappy` default, `other`, `any`) | `during` the whole game | the period ends with at most `count` lost (accounts count as customers) | the count is exceeded |
| `account_renews` (new) | `segment`, `account` | its renewal | the account renews | it does not |

- An objective whose period has not started when the game ends is
  `unresolved`, as in v0.1; at `end`, every other one resolves.
- `account_renews` requires a renewal in `[start, end)` (stage 3), or,
  added by an offer, judges the first renewal after the acceptance
  (unresolved if none falls before `end`).
- An objective added by an offer (`add_objective`) has its index after
  the scenario's objectives, in acceptance order, for
  `objective_failed:<index>`.

## 6. New notice kinds

| Kind | Severity | When |
|---|---|---|
| `offer_received` | info | an offer opens |
| `offer_accepted`, `offer_declined` | info | the player answered |
| `offer_lapsed` | warning | the deadline passed unanswered |
| `marketing_push_announced`, `marketing_push_started` | info | §3 |
| `support_tickets`, `social_spike` | warning | customer model §12 |
| `refund_requested` | warning | customer model §12; economy §5.5 |
| `renewal_upcoming` | info (`on_track`), warning (`at_risk`) | customer model §10 |
| `account_renewed` | info | customer model §10 |
| `account_lost` | critical | customer model §10 |
| `segment_activated` | info | an offer activated a segment |

Each carries its fields (v0.2's rule, D133) beside the English sentence.
As in v0.1, nothing that happens to a box unprompted is a notice.

## 7. An offer drops the speed to x1 (D219)

An offer's deadline is game time: at x10,000 a three-day deadline is
26 real seconds. So **an offer opening stops the batch at that tick and
drops the speed to x1**, as a firing alert does, once: nothing holds it
there, and the player sets the speed again. The `speed` message's
reason is `offer`; the blocking `wait` returns with reason `offer` when
an offer opened since `since`, at once if one did. Notices still never
change the speed: this is the offer's own rule, in the engine's alert
step, not the notice's.
