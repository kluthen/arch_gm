# Customer model (v0.1)

Status: draft v2 (2026-12-08, mechanics review applied). Feeds the
master spec §8; the master spec is authoritative.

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
