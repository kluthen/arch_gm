# Customer model (v0.1, and v0.3's full model)

Status: draft v3 (2026-12-09, v0.3's full model added as Part II under
the owner's delegation: spec D202–D207, D216); v2 (2026-12-08,
mechanics review applied). Part I feeds the v0.1 master spec §8; Part
II feeds the v0.3 master spec §6–§7. The master specs are
authoritative.

# Part I — the v0.1 model (unchanged in v0.3)

The simplest customer model that makes the core loop work: customers who
are served badly grow unhappy, unhappy customers leave and stop paying,
happy customers bring more. It is a strict subset of the research's
proposed model (customer-model research §7): one segment, one journey, a
satisfaction stock, a churn hazard and a steady acquisition rate. No
worst-episode memory, grievances, word-of-mouth diffusion, reputation,
contracts or signals; those are v0.3. Every parameter is scenario data
with an engine default, so the GM can tune without code (roadmap risk:
"the customer model carries the game").

The segment is a **self-serve** segment: small businesses on a monthly
subscription, all with the same price, activity pattern and journey.

## 1. State

| Variable | Type | Start | Meaning |
|---|---|---|---|
| `N` | integer ≥ 0 | `initial_customers` | customers |
| `S` | float in `[0, 1]` | `initial` | satisfaction stock |
| `F_base` | float in `[0, 1)` | 0.5 | base churn accumulator (fraction of a customer) |
| `F_dis` | float in `[0, 1)` | 0.5 | dissatisfaction churn accumulator |
| `F_acq` | float in `[0, 1)` | 0.5 | acquisition accumulator |
| `NW` | float ≥ 0 | 0 | customers not won: expected sign-ups lost to poor satisfaction |

The accumulators start at one half, so that expected losses and gains
round to the nearest whole customer instead of always down (D48).

## 2. Satisfaction (minute layer) — D13

From the minute's integrals ([flow-model.md](flow-model.md) §4):
offered requests `E`, request-weighted Apdex sum `XE`, activity sum
`Asum`.

```
if E < 1e-9:  nothing changes                     no traffic, no effect
X  = XE / E                                       the minute's Apdex as customers felt it
f  = Asum / 60                                    share of the minute customers were active
τ  = fall_time  if X < S  else  rise_time        bad is faster than good
k  = 1 − exp(−60·f / τ)                           exp is detmath.Exp
S  = S + k · (X − S)
```

- **No traffic, no effect.** A minute in which nobody uses the service
  leaves `S` untouched: a crash at 3 a.m. that ends before anyone is
  active costs nothing. There is no idle drift in v0.1.
- **Active time.** `fall_time` and `rise_time` count active time:
  a minute at half activity moves the stock as much as half a minute at
  full activity. With the defaults (1 h, 72 h) and a healthy service,
  `S` climbs from its start of 0.95 to about 0.98 in two weeks; one hour
  of total failure in business hours then takes it to about 0.36, and
  climbing back to 0.7 takes about 55 active hours of good service: six
  business days of nine active hours. A crash noticed within three
  minutes (four minutes down, the restart included) moves `S` only to
  about 0.92.
- **Where satisfaction settles under a repeated pattern.** When every
  active day brings `h_b` hours at Apdex `X_b` and `h_g` hours at `X_g`,
  the stock settles near the level where its falls and its climbs
  balance:

  ```
  S* ≈ (h_b · X_b / fall_time + h_g · X_g / rise_time) / (h_b / fall_time + h_g / rise_time)
  ```

  With the defaults, one slow lunchtime hour a day at Apdex 0.4 and eight
  good hours give `S* ≈ 0.46`, below the churn threshold: a daily slow
  hour loses customers steadily (six of ten over the first scenario's six
  weeks), far more than its average Apdex suggests. The direction is the
  lesson (repeated incidents and peaks matter more than averages); the
  scale is calibration (O5). The validator reports the settle level of
  the healthy run, so a scenario writer sees it coming
  ([validator.md](validator.md) §3).

## 3. Churn (minute layer) — D14, D48

```
g       = clamp((θ − S) / θ, 0, 1)                         dissatisfaction below the threshold
F_base += N · base_per_month / (30 · 1440)                 calendar time
F_dis  += N · dissatisfied_per_active_day · g · f / 1440   active time only; f = Asum / 60
lost_base = floor(F_base);  F_base −= lost_base
lost_dis  = floor(F_dis);   F_dis  −= lost_dis
N      −= lost_base + lost_dis
```

- `θ` (`threshold`) is the satisfaction under which customers start
  leaving. **Base churn** stands for churn that has nothing to do with
  the service (budgets, closures, failed cards); it runs on the calendar.
- **Dissatisfaction churn builds up in active time only,** like
  satisfaction: customers cancel while they use the service and find it
  wanting, not at 02:00 on a Saturday, and the same outage costs the
  same on a Friday afternoon as on a Monday morning.
  `dissatisfied_per_active_day` is the share of customers leaving per
  day of full activity (1,440 active minutes) at zero satisfaction.
- **Two accumulators, one per cause,** so the game can say why customers
  left: the `customers_lost` notice and the result give "unhappy with the
  service" and "other reasons" ([catalogue.md](catalogue.md) §7). A
  business owner learns cancellation reasons; the split does not reveal
  the satisfaction stock.
- The accumulators make churn deterministic: only whole customers leave,
  at the minute their expected losses add up to one.
- **Form chosen for v0.1:** linear in the shortfall, capped at
  `dissatisfied_per_active_day` when `S = 0`. The research's exponential
  form (`h0 · exp(β · (θ − R))`) with its suggested β barely reacts to an
  outage (even a service never fixed would lose only two customers of
  ten), and a large β makes it hard to tune. The linear form is monotone,
  bounded and easy for the GM to reason about. v0.3 replaces it with the
  full model.
- Churn uses the held `S` at night and at weekends, but dissatisfaction
  churn only advances when customers come back: a segment that went to
  bed unhappy resumes leaving the next morning, until it is served well
  again.

**Orders of magnitude with the defaults.** The first scenario's values
([versions/v0.1/first-scenario.md](versions/v0.1/first-scenario.md) §3):
ten customers at the start, four sign-ups a month, a server crash on
Wednesday 20 January at 11:00 local time, fixed after the given outage
(the restart included). Customers at the end of the six weeks:

| Outage | Customers at the end | Lost, unhappy | Lost, other reasons | Won | Not won |
|---|---|---|---|---|---|
| none | 14 | 0 | 1 | 5 | 0.2 |
| 4 minutes (noticed in 3) | 14 | 0 | 1 | 5 | 0.5 |
| 30 minutes | 13 | 0 | 1 | 4 | 1.8 |
| 1 hour | 11 | 2 | 0 | 3 | 2.3 |
| 2 hours | 10 | 3 | 0 | 3 | 2.6 |
| 4 hours | 9 | 4 | 0 | 3 | 2.7 |
| until 09:00 the next morning | 8 | 5 | 0 | 3 | 2.8 |
| never fixed | 1 | 11 | 0 | 2 | 3.4 |

These come from the spec-writer's minute-level script of this model, not
from the engine; they move by a customer with the crash time, so no test
pins an exact final count without pinning the crash time. What they
show: **a short outage costs more growth than churn** (30 minutes: no
customer lost, but almost two not won), and customers are a lagging
indicator (the first cancellation comes days after a one-hour outage).

## 4. Acquisition (minute layer) — D15, D48

```
w      = clamp((S − θ_acq) / (1 − θ_acq), 0, 1)   word of mouth proxy
v      = independent_share + (1 − independent_share) · w
m      = 1 − N / market_size   (1 when no market_size is set; clamped at 0)
F_acq += per_month / (30 · 1440) · v · m
won    = floor(F_acq);  F_acq −= won;  N += won
NW    += per_month / (30 · 1440) · (1 − v) · m
```

A steady rate, scaled down as satisfaction falls (unhappy customers do
not recommend the service) and, optionally, as the market fills.
**A small share of sign-ups does not depend on satisfaction**
(`independent_share`): people who find the service on their own, so a
service that was fixed slowly regrows. It is small on purpose: reviving
a service is what marketing pushes are for (v0.3). Bass diffusion,
marketing and reputation are v0.3.

`NW`, the customers not won, is the shortfall against the sign-ups the
segment would have had with full word of mouth; the result reports it
([catalogue.md](catalogue.md) §6).

Order inside the minute: satisfaction, then churn, then acquisition. New
customers count from the next tick; they first pay at the next billing
([economy.md](economy.md)).

## 5. Parameters and defaults

All under the segment's trait blocks ([scenario-format.md](scenario-format.md)).
Defaults are engine constants used when the scenario omits the
parameter.

| Parameter | Block | Default | Range |
|---|---|---|---|
| `initial` (`S` at start) | `satisfaction` | 0.95 | 0–1 |
| `adequacy` (`a`, the Apdex under which a minute counts as bad, used by the validator) | `satisfaction` | 0.85 | 0–1 |
| `fall_time` | `satisfaction` | 1h | 1m–30d |
| `rise_time` | `satisfaction` | 72h | 1m–90d, ≥ `fall_time` |
| `threshold` (`θ`) | `churn` | 0.70 | 0.05–0.95 |
| `base_per_month` | `churn` | 0.03 | 0–0.5 |
| `dissatisfied_per_active_day` | `churn` | 0.30 | 0–1 |
| `per_month` | `acquisition` | 0 | 0–10,000 |
| `threshold` (`θ_acq`) | `acquisition` | 0.70 | 0–0.95 |
| `independent_share` | `acquisition` | 0.05 | 0–1 |
| `market_size` | `acquisition` | none | ≥ initial customers (stage 3, D102) |

The defaults are first guesses, to be calibrated by the first playtests
(O5). `initial` is 0.95, close to the level a healthy service settles
at, so the first weeks are not a warm-up the player did not cause.
`dissatisfied_per_active_day` is 0.30 so that, now that this churn runs
in active time only, an outage costs about what it did when it ran
around the clock at 0.10 a calendar day (D48). The base churn of 3% a
month sits between the research's figures for low-price (6–7%) and
higher-price (1–2%) self-serve SaaS.

## 6. What the player sees

The customer count, the subscription revenue it brings (MRR), and a
notice each minute in which customers leave, with the reason, or join
([visibility-and-availability.md](visibility-and-availability.md)). The
customer count can be watched by an alert rule ([api.md](api.md) §3).
Satisfaction itself is hidden: a business owner does not see it, and the
signals that hint at it (tickets, social media) are v0.3. The customers
not won are told only at the end, in the result.

# Part II — v0.3: the full model

Everything in Part I stays: v0.3 adds models beside v0.1's, chosen per
segment (the extensible-registry rule), and a scenario that names only
v0.1's models plays exactly as it did (spec D201). Sources: the
customer-model research §7, simplified where noted.

## 7. Several segments, several journeys (D202)

- **A scenario may have 1 to 8 segments.** Each is a kind (`self_serve`
  or the new `contract`) plus one model per trait. Segments share the
  boxes: their requests add up at each box ([flow-model.md](flow-model.md)
  §6). Each keeps its own customers, activity table, UTC offset, price,
  journeys, Apdex thresholds and patience.
- **A segment may have several journeys** (the endpoints its customers
  use, each with its own cost), through the new journey model
  `journey_mix`; v0.1's `request_response` stays, for one journey.

  ```yaml
  journey:
    model: journey_mix
    journeys:
      - {id: browse, label: "Browse invoices", weight: 1,
         requests_per_customer_per_second: 0.4, apdex_t: "300ms", timeout: "10s",
         steps: [{box: app, cpu_ms: 20}, {box: db, cpu_ms: 2, calls: 2}]}
      - {id: export, label: "Month-end export", weight: 3,
         requests_per_customer_per_second: 0.005, apdex_t: "5s", timeout: "60s",
         steps: [{box: app, cpu_ms: 400}, {box: db, cpu_ms: 150, calls: 4}]}
  ```

  1 to 6 journeys per segment; journey ids unique within the segment.
  `weight` (0.1–100, default 1) is how much a journey matters to the
  customer: the export that fails at month end matters more than its
  share of requests. The **read/write ratio** is written as journeys:
  a write journey (saving an invoice) costs more at the database than a
  read journey; v0.3 adds no write-specific mechanic (replicas that serve
  reads are v0.8).
- **What a segment felt in a minute.** Per segment `s`, over the
  minute's ticks, with `λ_j` the arrivals of journey `j` and `X_j` its
  Apdex in the tick:

  ```
  E_s  = Σ_ticks Σ_j w_j · λ_j            weighted exposure
  XE_s = Σ_ticks Σ_j w_j · λ_j · X_j
  X_s  = XE_s / E_s                       the minute's Apdex as the segment felt it
  ```

  With one journey of weight 1 these are v0.1's `E`, `XE` and `X`, bit
  for bit. A journey nobody uses that minute counts for nothing.

## 8. Satisfaction model `peak_end` (D203)

v0.1's satisfaction stock `S` (§2) plus two memories, combined into a
**remembered satisfaction** `R`, which churn, renewal and word of mouth
read. Customers remember the worst episode and how many times it went
wrong, not only the average (the peak-end rule; research §3).

State per segment: `S` (as §2), `P` (worst episode, 0–1), `G`
(grievances, ≥ 0), `inc` (an incident in progress, boolean).

```
every minute (calendar time):
    P = P · exp(−ln2 · 60 / worst_half_life)          the worst episode fades
    G = G · exp(−ln2 · 60 / grievance_half_life)       grievances fade
if E_s ≥ 1e-9 (someone used the service):
    S as §2, from X_s and f = Asum_s / 60
    b = max(0, adequacy − X_s) / adequacy              how bad the minute was
    P = max(P, b · f)                                  the worst episode, scaled by who was there
    if X_s < adequacy:  inc = true
    elif inc:           inc = false;  G = G + 1        an incident ended: one more grievance
R = clamp((1 − worst_weight) · S + worst_weight · (1 − P)
          − grievance_penalty · max(0, G − patience), 0, 1)
```

- An **incident**, for a segment, is a run of active minutes whose
  Apdex is below `adequacy`; minutes when nobody is active neither
  extend nor end it.
- `exp` is `detmath.Exp`; `ln2` the constant.
- For the other satisfaction model, `asymmetric_stock`, `R = S`: every
  v0.3 model that reads `R` works with either.

| Parameter | Default | Range |
|---|---|---|
| `initial`, `adequacy`, `fall_time`, `rise_time` | as §5 | as §5 |
| `worst_weight` (ω) | 0.3 | 0–0.9 |
| `worst_half_life` | 7d | 1h–90d |
| `patience` | 2 | 0–20 (incidents) |
| `grievance_half_life` | 30d | 1d–365d |
| `grievance_penalty` (γ) | 0.1 | 0–1 |

**Calibration (spec-writer's minute-level script, the first scenario's
shape: ten customers, office hours, an outage on a Wednesday at 11:00,
six weeks, no acquisition; customers lost to the service):**

| Outage | v0.1 (`asymmetric_stock`, `linear_hazard`) | v0.3 (`peak_end`, `remembered_hazard`) |
|---|---|---|
| 4 minutes | 0 | 0 |
| 30 minutes | 0 | 1 |
| 1 hour | 2 | 2 |
| 2 hours | 3 | 3 |
| 4 hours | 4 | 4 |
| 3 minutes on 5 days running | 0 | 1 |
| 3 minutes on 8 days running | 0 | 4 |

One outage costs about what it did in v0.1; **repeated short incidents
now cost customers** once they pass the segment's patience, which v0.1
could not show. The research's ω 0.5 and 30-day half-life were tried
and rejected: they double what one outage costs. The scale stays
calibration (O5, D216).

## 9. Churn model `remembered_hazard` (D204)

v0.1's `linear_hazard` (§3) with `R` in place of `S`; same parameters,
same defaults, same two accumulators and causes. The research's
exponential form is rejected again, for v0.1's reason (§3).

## 10. Segment kind `contract` (D205)

Business customers under a contract: each **account** is one customer
(the lexicon's *customer* is a paying account) with many **users**, who
make the traffic. They do not cancel along the way: each account
decides at its **renewal**.

```yaml
- id: firms
  kind: contract
  label: "Accounting firms"
  utc_offset: "+00:00"
  accounts:
    - {id: acme, label: "Acme & Co", users: 120, contract_value: "12000.00",
       term_months: 12, started: "2026-06-01T00:00:00Z",
       invoicing: quarterly, payment_terms_days: 60}
  activity: {...}
  journey:  {...}
  satisfaction: {model: peak_end, patience: 1}
  renewal:  {model: logistic_renewal}
  billing:  {model: contract_invoice}
  signals:  {model: delayed_signals}
```

- **Account fields:** `id` (unique in the segment), `label`, `users`
  (1–100,000), `contract_value` (money per year, at most 10,000,000.00),
  `term_months` (1–36), `started` (an instant, before `start` allowed:
  the current term's start), `invoicing` (`annual`, `quarterly`,
  `monthly`), `payment_terms_days` (0–120, default 30). 0 to 100
  accounts (more join through offers).
- **Traffic:** arrivals of journey `j` are `U · r_j · A(t)`, `U` the
  users of the segment's accounts; satisfaction is the segment's (the
  accounts share the journeys); only the term mean below is per
  account.
- **Customers** of the segment = its accounts; **MRR** = Σ
  `contract_value` / 12, rounded down to the micro-unit.
- **No churn or acquisition traits.** Accounts leave only at renewal and
  join only through offers ([opportunities-and-events.md](opportunities-and-events.md)).
- **Traits:** `activity`, `journey` (required); `satisfaction` (default
  `peak_end`), `renewal` (new trait; default `logistic_renewal`),
  `billing` (default `contract_invoice`), `signals` (default
  `delayed_signals`).

### Renewal model `logistic_renewal`

Per account, the mean of `R` over the active minutes of its current
term (`R_term`; `R` itself when the term has none). At the account's
renewal instant (`started` + `term_months` calendar months, Queue phase,
before scenario events):

```
R̄ = ½ · R_term + ½ · R                       the whole term, and how it ends
p = renew_base / (1 + exp(−steepness · (R̄ − threshold)))
u = the next draw in [0, 1) from stream renewal:<segment>:<account>
renews if u < p
```

| Parameter | Default | Range |
|---|---|---|
| `renew_base` | 0.95 | 0–1 |
| `steepness` | 15 | 1–50 |
| `threshold` | 0.70 | 0.05–0.95 |
| `notice_ahead` | 30d | 0–90d |

`p` is about 0.86 at `R̄` 0.85, 0.475 at 0.70, 0.05 at 0.50.

- The draw is the account's own stream, one value per renewal in
  order, so the same scenario draws the same `u`: what the player
  changes is `p`. A deterministic threshold was rejected (one cliff,
  no hedging); per-account satisfaction too (the accounts share the
  journeys).
- **Renewed:** a new term starts at the renewal instant; its first
  invoice is issued (economy §5). Notice `account_renewed`.
- **Not renewed:** the account leaves (customers −1, its users' traffic
  stops); notice `account_lost` (critical); its invoices already issued
  are still paid. The account stays listed in the state, status `lost`,
  to the end (spec D233).
- **The account manager's read:** at `notice_ahead` before the renewal
  (or at `start` if later), notice `renewal_upcoming` with the account,
  the date and an outlook, `at_risk` when `p`, computed then, is below
  0.5, else `on_track`. This is the one hint of a hidden figure, and a
  realistic one.
- A renewal at or after `end` is not decided; the result lists it as
  pending.

## 11. Acquisition model `bass` (D206)

Bass diffusion with signed word of mouth and the company's reputation
(research §4, §7.4). Per minute, for a `self_serve` segment:

```
nwom  = clamp(2R − 1, −1, 1)                    net word of mouth
U     = max(0, market_size − N − Lost)          prospects not yet reached
k     = 1 / (365 · 1440)                        per year → per minute
F_acq += (innovation + imitation · max(0, nwom) · N / market_size) · U · Rep · k
won   = floor(F_acq);  F_acq −= won;  N += won
Lost  += imitation · max(0, −nwom) · N / market_size · U · k
```

| Parameter | Default | Range |
|---|---|---|
| `market_size` | required | ≥ `initial_customers`, ≤ 10,000,000 |
| `innovation` (p, per year) | 0.03 | 0–1 |
| `imitation` (q, per year) | 0.38 | 0–5 |

- `Lost` (real, ≥ 0) is the prospects bad word of mouth turned away:
  the segment's **customers not won** for this model. Churned customers
  return to the market (they count in `U` again).
- `F_acq` starts at one half, like v0.1's (D48).
- **Reputation** `Rep` is company-wide, 0–1, hidden: it starts at
  `customers.reputation.initial` (default 1), each `social_spike`
  (§12) takes `spike_damage` (default 0.1) off it, and it recovers
  towards its initial value with `recovery_half_life` (default 30d),
  every minute. Optional block `customers.reputation`. A sales pipeline
  stock (research §7.4) is not modelled: offers stand in for it.

## 12. Signals without monitoring: model `delayed_signals` (D207)

What a business hears when its service fails, with a delay, before or
without any monitoring: **support tickets**, **social media mentions**
and **refund requests**. Signals are business figures, not monitoring:
no sensor grants them, and alert rules can watch them.

New trait `signals`, models `none` (the `self_serve` default, so v0.1's
scenarios are unchanged) and `delayed_signals` (the `contract`
default). Per minute, `b` and `f` as §8, `n` = customers (`self_serve`)
or users (`contract`):

```
tickets due at (this minute + ticket_delay)  += n · f · b · tickets_per_hour / 60
mentions due at (this minute + social_delay) += n · f · b · mentions_per_hour / 60
                                              + n · baseline_mentions_per_hour / 60
```

Whole tickets and mentions arrive through accumulators (one each,
starting at one half), at their due minute. A delay line holds what is
due, one slot per minute up to the delay.

| Parameter | Default | Range |
|---|---|---|
| `ticket_delay` | 30m (`contract`: 10m) | 1m–24h |
| `tickets_per_hour` | 0.5 (`contract`: 0.05 per user) | 0–10 |
| `social_delay` | 5m | 1m–6h |
| `mentions_per_hour` | 0.1 (`contract`: 0) | 0–10 |
| `baseline_mentions_per_hour` | 0.002 | 0–1 |
| `refund_share` | 0.5 (`contract`: 0) | 0–1 |
| `refund_delay` | 3d | 1h–30d |

- **Observables** (player view, business figures): `<segment>.tickets`,
  the tickets that arrived in the last 60 minutes; `social`, the
  mentions of the company (all segments) in the last 60 minutes. Each
  with history, each watchable by an alert rule.
- **Notices:** `support_tickets` (warning) at the first minute tickets
  arrive after an hour without any, then at most once an hour while
  they keep arriving, with the count since the last; `social_spike`
  (warning) when the mentions of the last 15 minutes reach at least 3
  and at least three times the baseline's 15 minutes, at most once
  every 6 hours; each spike also damages reputation (§11).
- *Amended (D220, D222): refunds are self-serve only; a lost renewal's
  cause, push visitors' integrals and each account's outlook are as the
  v0.3 master spec §6.4, §7.3, §7.5, §7.6 state.*
- **Refunds:** of the customers lost *unhappy with the service* in a
  minute, `refund_share` ask for a refund (accumulator) after
  `refund_delay`: one month's price each, booked as a `refund` ledger
  entry and a `refund_requested` notice (economy §5). Granted
  automatically.
- Delays are fixed parameters, not draws: the lesson is the lag, and a
  fixed lag reads the same in every game. Noise, NPS surveys and status
  page effects are not modelled (D200).

## 13. Prospects from a marketing push

A push brings prospects who try the service and convert according to
how it held up; see
[opportunities-and-events.md](opportunities-and-events.md) §3. They are
not customers until they convert: they have no satisfaction stock of
their own (D209).

## 14. What the player sees (v0.3)

Per segment: kind, label, customers (accounts for `contract`), MRR,
tickets; per account its label, users, contract value, term, renewal
date and invoicing; `social`; the notices above. Hidden as before:
`S`, `P`, `G`, `R`, reputation, accumulators, `p` (only the renewal
outlook hints at it), prospects not yet converted. The result adds per
segment the customers won from pushes and through offers, and per
contract segment the accounts renewed, lost and pending.
