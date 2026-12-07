# Customer model (v0.1)

Status: draft v1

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

| Variable | Type | Meaning |
|---|---|---|
| `N` | integer ≥ 0 | customers |
| `S` | float in `[0, 1]` | satisfaction stock |
| `F_churn` | float in `[0, 1)` | churn accumulator (fraction of a customer) |
| `F_acq` | float in `[0, 1)` | acquisition accumulator |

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
  full activity. With the defaults (1 h, 72 h), one hour of total failure
  in business hours takes `S` from 0.95 to about 0.35, and climbing back
  to 0.7 takes about 56 active hours of good service: six business days
  of nine active hours. A three-minute failure moves `S` from 0.95 to
  about 0.90 only.

## 3. Churn (minute layer) — D14

```
g        = clamp((θ − S) / θ, 0, 1)               dissatisfaction below the threshold
h        = base_per_month / 30  +  dissatisfied_per_day · g      hazard per customer per day
F_churn += N · h / 1440
lost     = floor(F_churn);  F_churn −= lost;  N −= lost
```

- `θ` (`threshold`) is the satisfaction under which customers start
  leaving. The base rate stands for churn that has nothing to do with the
  service (budgets, closures, failed cards).
- The accumulator makes churn deterministic: only whole customers leave,
  at the minute their expected losses add up to one.
- **Form chosen for v0.1:** linear in the shortfall, capped at
  `dissatisfied_per_day` when `S = 0`. The research's exponential form
  (`h0 · exp(β · (θ − R))`) with its suggested β barely reacts to an outage
  (an hour-long outage would cost about a tenth of a customer out of ten),
  and a large β makes it hard to tune. The linear form is monotone, bounded
  and easy for the GM to reason about. v0.3 replaces it with the full model.
- **Orders of magnitude with the defaults,** ten customers, outage at
  full activity: three minutes cost nothing; thirty minutes cost about
  0.4 expected customers over the following days; one hour about two to
  three; a server left down for the rest of a business day, most of them.
- Churn uses the held `S` at night and at weekends: a segment that went
  to bed unhappy keeps leaving at the higher rate until it is served well
  again.

## 4. Acquisition (minute layer) — D15

```
w      = clamp((S − θ_acq) / (1 − θ_acq), 0, 1)   word of mouth proxy
m      = 1 − N / market_size   (1 when no market_size is set; clamped at 0)
F_acq += per_month / (30 · 1440) · w · m
won    = floor(F_acq);  F_acq −= won;  N += won
```

A steady rate, scaled down as satisfaction falls (unhappy customers do
not recommend the service) and, optionally, as the market fills. Bass
diffusion, marketing and reputation are v0.3.

Order inside the minute: satisfaction, then churn, then acquisition. New
customers count from the next tick; they first pay at the next billing
([economy.md](economy.md)).

## 5. Parameters and defaults

All under the segment's trait blocks ([scenario-format.md](scenario-format.md)).
Defaults are engine constants used when the scenario omits the
parameter.

| Parameter | Block | Default | Range |
|---|---|---|---|
| `initial` (`S` at start) | `satisfaction` | 0.90 | 0–1 |
| `adequacy` (`a`, the Apdex under which a minute counts as bad, used by the validator) | `satisfaction` | 0.85 | 0–1 |
| `fall_time` | `satisfaction` | 1h | 1m–30d |
| `rise_time` | `satisfaction` | 72h | 1m–90d, ≥ `fall_time` |
| `threshold` (`θ`) | `churn` | 0.70 | 0.05–0.95 |
| `base_per_month` | `churn` | 0.03 | 0–0.5 |
| `dissatisfied_per_day` | `churn` | 0.10 | 0–1 |
| `per_month` | `acquisition` | 0 | 0–10,000 |
| `threshold` (`θ_acq`) | `acquisition` | 0.70 | 0–0.95 |
| `market_size` | `acquisition` | none | ≥ initial customers |

The defaults are first guesses, to be calibrated by the first playtests
(O5). The base churn of 3% a month sits between the research's figures
for low-price (6–7%) and higher-price (1–2%) self-serve SaaS.

## 6. What the player sees

The customer count, the subscription revenue it brings, and a notice
each minute in which customers leave or join
([visibility-and-availability.md](visibility-and-availability.md)).
Satisfaction itself is hidden: a business owner does not see it, and the
signals that hint at it (tickets, social media) are v0.3.
