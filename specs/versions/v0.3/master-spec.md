# arch_gm v0.3 — master spec: customers and business, in depth

Consolidated 2026-12-09 under the owner's delegation of v0.3's
preparation (the owner unavailable for the whole run; the delegation
stands in for the owner's "ready"); amended the same day on an
independent review's should-fix items (sections 2, 5, 6.3, 6.4, 7.3,
7.5, 7.6, 8.1, 8.2, 9.1–9.3, 10, 15.2). Companions: the standing
[personas document](../../personas.md); v0.2's
[access model](../v0.2/access-model.md), which v0.3 keeps (section 16);
the UI/UX design set in [`ui_ux/`](../../../ui_ux/README.md), which
ux-writer extends for v0.3 from section 14. Every call made in the
owner's stead is listed in the [review register](review.md) for the
owner's end review.

**This document adds to the [v0.1 master spec](../v0.1/master-spec.md)
and the [v0.2 master spec](../v0.2/master-spec.md), which stay
authoritative for everything this document does not change.** Where it
says "v0.1 §n" or "v0.2 §n" it means that section of those documents.
Every v0.1 model, kind and rule keeps its meaning: v0.3 adds entries
beside them. It carries no reference into the spec tree's registers.

## 1. Purpose and objective

arch_gm is a teaching game about service architecture and site
reliability engineering. v0.1 built the engine and the simplest
customer model (one segment, one journey, a satisfaction stock, churn,
steady acquisition, billing on the 1st); v0.2 made it playable in a
browser. The roadmap names the customer model as the project's main
risk: "if it feels arbitrary, nothing else matters". **v0.3 brings the
full customer model and the business around it**, before most technical
themes, so that every later version's lesson lands on customers and cash
that behave plausibly.

The objective: **a player runs a company with several kinds of
customers, who use the service differently, remember how they were
treated, and pay at different times; hears about trouble through the
signals a business gets without monitoring; and decides on offers and
marketing pushes knowing the service has to hold up.** A teacher-author
gets the levers to write lessons about it: segments, contracts,
renewals, offers, pushes, recurring and conditional events, objectives
over a period.

What the player learns:

- **Segments differ:** active hours, the endpoints they use, what they
  tolerate, what they pay, how they leave. An outage at 3 a.m. in
  London is mid-afternoon for a segment in Sydney.
- **The traffic mix:** a rare, heavy endpoint can be most of a box's
  load, and makes cheap requests wait behind it.
- **Customers remember the worst and the repeated:** one bad hour, or
  the fifth short incident this month, costs more than an average says.
- **Contracts defer the bill:** a business account does not cancel
  during the outage; it decides months later, at renewal, on how the
  whole term went and how it ended.
- **Growth runs on word of mouth and reputation:** unhappy customers
  turn prospects away; a public spike of complaints dents the company's
  standing for weeks.
- **Signals arrive late:** support tickets half an hour after the
  outage, social media minutes after, refunds days after.
- **Cash moves at its own times:** revenue at each customer's billing
  date, invoices paid 60 days after they are sent, payroll at month end;
  a profitable company can still run out of cash.
- **An offer is a trade-off:** a big account brings revenue and
  obligations; a marketing push brings prospects and load.

## 2. Scope

**In v0.3** (the roadmap's section "v0.3: customers and business, in
depth", whole):

1. **Several segments** (up to 8), each with its own active hours,
   journeys, Apdex thresholds, price and patience; segments share the
   one server and one database (section 6).
2. **Several journeys per segment** (up to 6), weighted by how much
   each matters to the customer: the traffic mix, endpoints of
   different costs, the read/write ratio (section 6).
3. **The full customer model:** a remembered worst episode, a grievance
   count with a patience, a remembered satisfaction; churn on it;
   contract segments that decide only at renewal; acquisition by Bass
   diffusion with signed word of mouth and a reputation (section 7).
4. **Signals without monitoring:** support tickets, social media
   mentions and spikes, refund requests, each arriving with a delay
   (section 7.5).
5. **Offers** (the roadmap's opportunities, minimal form): scheduled by
   the game master with terms, requirements and a deadline; accepted or
   declined; accepting adds a segment or an account, attaches an
   objective, unlocks actions or sizes, books money, starts a push
   (section 8.1). Business and tech offers. The roadmap's "objective or
   constraint" is one thing here: a constraint is written as an
   objective the offer attaches (a period of `keep_cash_above`, of
   `customer_count`), not as a separate effect.
6. **Marketing pushes:** a burst of prospects, converted by how the
   service held up; as an event, announced or not, or bought through an
   offer (section 8.2).
7. **Event timings completed:** background rates and conditional
   triggers (section 8.3).
8. **Cash at realistic times:** anniversary billing, monthly or yearly;
   contract invoices at net 30/60; payroll on the last working day;
   refunds; receivables and the next 30 days' cash movements in view
   (section 9).
9. **More objective types,** and every objective judged at an instant or
   over a period (section 10).
10. The player view, the availability listing, the API, the CLI and the
    UI for all of it (sections 11 and 14); the validator (section 12);
    the game master's and the playtester's skills, and new scenarios
    (section 13).

**Out of v0.3, deferred by design:**

- **Free-to-paid conversion** (a free tier as a segment that converts):
  for product evolution (v1.x). A free tier as a cheaper size, through a
  tech offer, is in.
- **A sales pipeline stock** (leads in negotiation that slip after a
  visible incident): offers stand in for it.
- **Net Promoter Score surveys**, noise on the signals, status-page and
  apology effects, credits and refunds as recovery actions the player
  takes: for later versions (v0.6 for status pages, v0.11 for credits).
- **Newcomer cohorts** that keep their own satisfaction for a while, and
  a pool of churned customers who come back: converts join the
  segment's stock, churned customers return to the market (section
  19 keeps the question open).
- **Late payers and bad debt; cloud usage charged on day 3 of the next
  month** (v0.9's rate cards); hardware paid at order (v0.4).
- **Batch journeys** judged at a deadline; **data loss** as a customer
  shock (v0.5).
- **More boxes** (load balancers, replicas, caches: v0.7). The topology
  stays one server and one database.
- **The omniscient view in the UI, the post-mortem** (v1.0).

**v0.2's open owner items.** v0.2 is built and merged on `main` but not
released: CI on GitHub, a first-time player, the owner's end review of
v0.2's delegated calls (with the atoms' promotions), the move to Node's
security patch, the projected check and the keyboard and screen-reader
pass are still the owner's. **v0.3 does not wait for them:** it builds
on `main` as it is. Should the owner's review reverse a v0.2 call, the
reversal becomes a ruling then, applied to v0.3's plan as any other.

## 3. Personas and goals served

The [personas document](../../personas.md) is unchanged by v0.3: who
arch_gm is for and their goals stay; one tension is added (below).

- **U1 — the Learner** (primary): a computing student or junior
  developer, in a browser, alone or in class.
- **U2 — the Teacher-Author** (secondary): knows SRE, writes scenarios
  through the game master, shows games to a class.
- **U3 — the Curious Player** (third): a management-game player with no
  teacher.

| Goal | Served by v0.3 | How |
|---|---|---|
| **U1.G1** See why a service fails: the cause, and what customers felt | more fully | customers lost by cause per segment; signals that say customers are suffering; accounts lost at renewal with the outlook before; the traffic mix showing which endpoint loads a box |
| **U1.G2** Practise trade-offs under real constraints: money, time, incomplete information | fully, newly | offers to accept or decline under a deadline; pushes that bring prospects and load; cash timing that makes a profitable company short of cash; signals as the incomplete information |
| **U1.G3** Learn from a finished game | partially | the result per segment (won, lost by cause, not won, from pushes, through offers; accounts renewed, lost, pending); the post-mortem stays v1.0 |
| **U2.G1** Get a scenario for a stated lesson by describing it | more fully | the game master gets segments, contracts, offers, pushes, background and conditional events, objectives over a period, all as scenario data |
| **U2.G2** Trust a scenario before students see it | more fully | the validator judges every segment's whole customer state, runs each offer accepted, warns when a felt event raises no signal or an account does not renew in a healthy service |
| **U2.G3** Show a game to a group | unchanged | the UI shows v0.3's figures with the same legibility rules |
| **U3.G1** A game with stakes that explains itself | more fully | signals and offers are told in words; every new term is in the glossary |

**Tension settled for v0.3: a contract renewal decided by a draw**
(U1.G2, practising under uncertainty, against U1's boundary, randomness
that feels unfair). The draw is fixed by the scenario's seed, so the
player changes only the odds, by how the account was served; the
account manager's outlook warns 30 days before; the game master sees
the odds in the validation report and can place a renewal where its
outcome teaches.

## 4. Glossary (additions)

The project's [lexicon](../../../docs/lexicon.md) holds every term; v0.3
adds these, which the game uses on screen:

| Term | Meaning |
|---|---|
| endpoint | One operation the service offers, with its own cost per request; in the game, one journey of a segment. |
| traffic mix | How a box's traffic splits between endpoints of different costs. |
| read/write ratio | The share of requests that read data versus those that change it; written as separate journeys. |
| flash crowd | A sudden surge of visitors. |
| worst episode (game) | The worst stretch of service a segment remembers; fades over days. |
| peak-end rule | People judge an experience mostly by its worst moment and its end. |
| grievance (game) | One incident a segment remembers; fades over weeks. |
| patience (game) | How many grievances a segment shrugs off before each further one costs satisfaction. |
| remembered satisfaction (game) | Satisfaction as customers remember it: the stock, the worst episode and the grievances past patience. |
| contract segment, account, user | Business customers under contract; an account is one customer with many users. |
| contract value, term, renewal | What an account pays a year; the contract's length; the date it decides to sign again. |
| invoice, payment terms (net 30, net 60), receivable | A bill sent to an account; the days it has to pay; money invoiced and not yet paid. |
| billing date, annual plan, payroll, refund | A customer's own day to pay; a year paid up front; salaries; money paid back. |
| prospect, conversion rate, market size | Someone who might become a customer; the share who do; how many ever could. |
| word of mouth, Bass diffusion, reputation (game) | Customers telling others; the standard model of adoption by innovation and imitation; the company's hidden public standing. |
| marketing push | A burst of prospects (a campaign, a talk, a post) who sign up by how the service held up. |
| offer (game); opportunity (engine) | A deal or proposal put to the player, with terms, requirements and a deadline; `opportunity` is the event kind that makes one. |
| signal (game): support ticket, social mentions, social spike | What a business hears without monitoring, each with a delay. |
| background rate, conditional trigger | An event recurring at random a mean interval apart; an event happening once a condition holds. |

## 5. What v0.3 builds on, and what stays identical

**Grounding.** Read against the code on `main` (2026-12-09). The
customer model lives in `internal/customers` (`Segment`, its `State`,
`Segment.Minute`, one file per model), the registries in
`internal/registry` (ten registries; trait lookup through the segment
kind's allow-list), the entries in `internal/content`, the simulation in
`internal/sim` (layers Queue, Flow, Minute, Checks, Alerts, Day), the
flow in `internal/flow` (one path per tick), the ledger in
`internal/ledger` (billing only on the 1st, cash checks only there),
availability in `internal/avail` (static, actions per box), the
validator in `internal/validate`. **The places v0.3 must change**,
because they assume v0.1's shape: the simulation builds exactly one
segment and runs one flow path from it; every segment receives the same
minute inputs; the topology check reads the first segment; journeys are
one model per segment; every event targets a box; actions target boxes
only and availability never changes; the ledger books only on the 1st
and checks cash only there; objectives are judged only on billing,
due and last ticks; notices are not game state, so a delayed signal
must live in a delay line that is.

**At risk of disruption:** the golden replays (any change to the flow's
arithmetic or to the state encoding moves their checkpoints), the
generated schema and references, the UI's generated API types, and the
performance budget.

**What stays identical (a requirement, checked by the definition of
done):**

- **The scenario format stays version 1.** Everything v0.3 adds is a
  new registry entry, a new optional field or block, a widened rule. A
  v0.2 engine meets a v0.3 scenario as unknown kinds and refuses it
  loudly, as intended.
- **The API stays `api` 1.** Every change is an addition: new fields in
  the state document, the listing's `target_kind`, new notice kinds,
  new observables, a new speed and wait reason (`offer`). No v0.1 or
  v0.2 name changes meaning.
- **The save format stays version 1.** The new actions are entries of
  the action log like any other.
- **v0.1's and v0.2's golden replays and whole-game saves replay to the
  same checkpoints, unchanged.** Two rules make it possible: the state
  encoding writes v0.3's state only for a scenario that has it (a
  section absent from a v0.1-shaped scenario is not encoded at all),
  and the generalised flow reduces bit for bit to v0.1's when a box
  carries one call class (section 6.3). In particular: the encoded
  next billing keeps its meaning (the next 1st); the daily batch
  (section 9.1) is a separate queue entry, encoded only when the
  scenario has day-level cash (an `anniversary` or `contract_invoice`
  segment, a `last_working_day` expense; refunds are booked outside
  any batch, at their minute, and need none); the
  availability state is encoded only when the scenario has an unlock
  effect; the offers, accounts, delay lines, reputation and per-journey
  state only when the scenario has them. If a chunk finds this
  impossible, it stops and asks: regenerating the golden replays is a
  ruling for the owner's stand-in, not a chunk's choice, and then the
  end states (customers, cash, ledger, result) must still be shown
  identical.
- **A scenario that names only v0.1's models plays exactly as before**,
  including its notices: v0.3's signals are off unless the scenario
  turns them on.
- The engine reports version **0.3.0** (it still reports 0.1.0 after
  v0.2; v0.3 sets it).

## 6. Segments, journeys and the traffic mix

### 6.1 The topology rule (v0.3)

v0.1's rule is widened, the format unchanged: **1 to 8 segments,
exactly one `server` box and one `database` box, a line from every
segment to the server and one from the server to the database; every
journey's steps are the server, then optionally the database.** When
no active journey reaches the database, it is still metered: its
sensors give idle readings (cpu 0, memory at its base), as v0.1's box
with no arrivals.
Anything else is refused with `topology_not_supported`, as before. A
segment may be declared `active: false`: it exists in the file but
generates nothing, pays nothing and is absent from the player view
until an offer activates it (section 8.1).

### 6.2 Journeys: model `journey_mix`

A new model of the `journey` trait, beside v0.1's `request_response`:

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

- 1 to 6 journeys (more is refused at stage 2 as `out_of_range`); ids
  unique within the segment (same syntax as other identifiers); a
  `label`, free text (a new parameter type, `text`, in the catalogue);
  each journey's other parameters have `request_response`'s
  names, units, ranges and rules (timeout at least four times
  `apdex_t`).
- **Per-journey omniscient observables** (`<segment>.<journey>.*`) are
  given for `journey_mix` journeys only. A `request_response` segment
  in a game of several segments, or beside other journeys, has none;
  its satisfaction and its segment observables still show what it
  felt. An author who wants its journey's figures writes it as a
  `journey_mix` of one journey.
- **A box several classes share:** its omniscient `<box>.calls` and
  `<box>.admitted_calls` are the classes' sum, `<box>.response` their
  mean weighted by calls; with one class, exactly v0.1's.
- **`weight`** (0.1–100, default 1): how much the journey matters to
  the customer, whatever its share of requests.
- **The read/write ratio is written as journeys:** a write journey
  costs more at the database. No write-specific mechanic in v0.3.
- **Arrivals** of journey `j` of segment `s` per tick:
  `λ_j = n_s · r_j · A_s(t)`, `n_s` the segment's customers
  (`self_serve`) or users (`contract`), plus a push's visitors
  (section 8.2).

### 6.3 Several call classes at one box

A **call class** is one step of one journey of one segment, as its box
sees it: `λ_c` calls per second, `D_c` seconds of CPU each. A box is
**one FIFO queue** shared by its classes; v0.1's per-step equations
(v0.1 §7.2) run once per box per tick, on the classes' totals:

```
Λ_b = Σ_c λ_c                                calls arriving at b
D̄_b = Σ_c λ_c · D_c / Λ_b                    mean CPU per call      (Λ_b > 0)
D̄_b = (Σ_c D_c) / n_b                        unweighted mean        (Λ_b = 0; n_b classes of active segments)
μ   = c_b / D̄_b
Q', rej, e_b, ρ, a, busy_b as v0.1 §7.2, with λ = Λ_b and D = D̄_b
W_b = Q' / μ + ErlangCWait(c_b, a, D̄_b)      queueing wait, the same for every class
R_c = W_b + D_c                              the class's time at b
λadm_c = λ_c · (1 − e_b)
```

- **Order:** the server's classes, then the database's; a database
  class's arrivals are its journey's admitted server calls times its
  step's `calls`.
- **Per journey:** `p_admit`, `R_tot`, Apdex `X_j` and error rate
  `err_j` follow v0.1 §7.2 with the journey's own `R_c` and the boxes'
  `e_b`. Memory: `L_b = Σ_c λadm_c · hold_c`.
- **Bit for bit with v0.1:** when a box carries a single class (every
  v0.1-shaped scenario), `D̄_b` is that class's `D_c` itself, taken, not
  computed by division, and every expression is v0.1's.
- **Documented approximations:** one queue, no priorities; the backlog
  is counted in calls and served at the current mix's mean; response
  times exponential for Apdex, as v0.1.

### 6.4 What a segment felt in a minute

Per segment `s`, over the minute's ticks:

```
E_s  = Σ_ticks Σ_j w_j · λ_j                 weighted exposure
XE_s = Σ_ticks Σ_j w_j · λ_j · X_j
X_s  = XE_s / E_s                            the minute's Apdex as the segment felt it
Asum_s = Σ_ticks A_s(t);   f_s = Asum_s / 60
```

With one journey of weight 1 these are v0.1's `E`, `XE`, `X`, `Asum`,
bit for bit. If `E_s < 1e-9`, nobody used the service: v0.1's rule (no
effect on satisfaction) holds per segment.

**A push's visitors are not customers:** their calls load the boxes
(section 6.3) but count neither in `E_s` and `XE_s` nor in incidents,
satisfaction, signals or renewals. They have their own minute integrals
`E_p = Σ_ticks Σ_j w_j · λ_{p,j}` and `XE_p = Σ_ticks Σ_j w_j ·
λ_{p,j} · X_j`, which only their conversion reads (section 8.2).

A box's classes, and `n_b`, count only the classes of active segments;
a segment declared `active: false` contributes none until activated.
Stage 3 requires at least one segment active at `start`.

## 7. The full customer model

Every model below is a new registry entry beside v0.1's, chosen per
segment; v0.1's `asymmetric_stock`, `linear_hazard`, `steady_rate` and
`monthly_calendar` are unchanged. The trait list grows by two:
**`renewal`** and **`signals`**. Order inside a segment's minute:
satisfaction, then signals, then churn (or nothing for `contract`),
then acquisition, then a push's conversion. A `contract` segment
accumulates each account's `R_term` at the satisfaction stage, where
`R` is computed. **The minute runs segment by segment,** in the file's
order, each segment through every stage before the next: what one
segment does to a company-wide figure (a social spike damaging
reputation) reaches the segments after it in the same minute.

### 7.1 Satisfaction model `peak_end`

v0.1's satisfaction stock `S` (v0.1 §8.2, unchanged) plus two memories,
combined into a **remembered satisfaction** `R`, which churn, renewal,
word of mouth and the validator read. State per segment: `S`, `P` (the
worst episode, 0–1, starts 0), `G` (grievances, ≥ 0, starts 0), `inc`
(an incident in progress, starts false).

```
every minute (calendar time):
    P = P · exp(−ln2 · 60 / worst_half_life)
    G = G · exp(−ln2 · 60 / grievance_half_life)
if E_s ≥ 1e-9:
    S as v0.1 §8.2, from X_s and f_s
    b = max(0, adequacy − X_s) / adequacy          how bad the minute was
    P = max(P, b · f_s)                            the worst episode, scaled by who was there
    if X_s < adequacy:  inc = true
    elif inc:           inc = false;  G = G + 1    an incident ended: one more grievance
R = clamp((1 − worst_weight) · S + worst_weight · (1 − P)
          − grievance_penalty · max(0, G − patience), 0, 1)
```

- An **incident**, for a segment, is a run of active minutes with Apdex
  below `adequacy`; minutes with nobody active neither extend nor end
  it. `exp` is `detmath.Exp`; durations in seconds.
- For `asymmetric_stock`, `R = S`: every model that reads `R` works with
  either satisfaction model.
- **v0.1's models keep reading the stock `S`**, whatever the
  satisfaction model: `linear_hazard` and `steady_rate` keep their
  meaning (a registry entry never changes meaning). `remembered_hazard`,
  `bass`, `logistic_renewal` and the validator read `R`. A segment with
  `peak_end` and only v0.1's churn and acquisition models gets a
  validator warning: its memories change nothing but its signals.

| Parameter | Default | Range |
|---|---|---|
| `initial`, `adequacy`, `fall_time`, `rise_time` | as v0.1 §8.5 | as v0.1 §8.5 |
| `worst_weight` | 0.3 | 0–0.9 |
| `worst_half_life` | 7d | 1h–90d |
| `patience` | 2 | 0–20 incidents |
| `grievance_half_life` | 30d | 1d–365d |
| `grievance_penalty` | 0.1 | 0–1 |

**Why these defaults.** A minute-level script of the first scenario's
shape (ten customers, office hours, one outage on a Wednesday at 11:00,
six weeks, no acquisition) gives, as customers lost to the service:

| Outage | v0.1's models | `peak_end` with `remembered_hazard` |
|---|---|---|
| 4 minutes | 0 | 0 |
| 30 minutes | 0 | 1 |
| 1 hour | 2 | 2 |
| 2 hours | 3 | 3 |
| 4 hours | 4 | 4 |
| 3 minutes on 5 days running | 0 | 1 |
| 3 minutes on 8 days running | 0 | 4 |

One outage costs about what it costs in v0.1; repeated short incidents
now cost customers once they pass the segment's patience, which v0.1
cannot show. The research's suggested weight 0.5 and 30-day worst
episode were tried and rejected: they double what one outage costs.
These are first guesses; v0.3's playtests report what outages cost
(section 18).

### 7.2 Churn model `remembered_hazard`

v0.1's `linear_hazard` (v0.1 §8.3) with `R` in place of `S`: the same
parameters (`threshold`, `base_per_month`, `dissatisfied_per_active_day`),
defaults, accumulators and two causes. The research's exponential
hazard is rejected again, for v0.1's reason: with its suggested
sensitivity it barely reacts to an outage, and a large sensitivity is
hard to tune.

### 7.3 Segment kind `contract`

Business customers under contract. Each **account** is one customer
with many **users**, who make the traffic; accounts do not cancel along
the way, each decides at its **renewal**.

```yaml
- id: firms
  kind: contract
  label: "Accounting firms"
  utc_offset: "+00:00"
  accounts:
    - {id: acme, label: "Acme & Co", users: 120, contract_value: "12000.00",
       term_months: 12, started: "2026-06-01T00:00:00Z",
       invoicing: quarterly, payment_terms_days: 60}
  activity:     {model: weekly_table, weekdays: [...], weekend: [...]}
  journey:      {model: journey_mix, journeys: [...]}
  satisfaction: {model: peak_end, patience: 1}
```

- **Account fields:** `id` (unique in the segment), `label`, `users`
  (1–100,000), `contract_value` (money per year, at most
  10,000,000.00), `term_months` (1–36), `started` (an instant, before
  `start` allowed: the current term's start; required in the file,
  absent in an offer), `invoicing` (`annual`, `quarterly`, `monthly`),
  `payment_terms_days` (0–120, default 30). 0 to 100 accounts per
  segment, those offers add included. Stage 3 refuses a file account
  whose `started` is after `start` or whose next renewal is not
  strictly after `start` (both `account_not_in_term`). An inactive
  contract segment has 0 customers and its accounts are not stepped
  until it is activated. Renewals and their invoices happen at any
  instant through the contract step, not only at a batch. A contract
  segment's bad-service customer-minutes count accounts, not users.
- **Traits:** `activity` and `journey` required; `satisfaction`
  (default `peak_end`), `renewal` (default `logistic_renewal`),
  `billing` (default `contract_invoice`), `signals` (default
  `delayed_signals`). No `churn` or `acquisition` trait: accounts leave
  only at renewal and join only through offers.
- **Traffic** comes from the users of the segment's accounts;
  satisfaction is the segment's (the accounts share its journeys).
- **Customers** of the segment are its accounts; **MRR** is the sum of
  their `contract_value` / 12, rounded down to the micro-unit.

**Renewal model `logistic_renewal`.** Per account, `R_term` is the mean
of `R`, taken at each minute's end, over the minutes of its current term
in which the segment's exposure `E_s` was at least 1e-9 (someone used
the service; section 6.4) (`R` itself if the term has had none). At the renewal instant (`started` plus
`term_months` calendar months; the day of the month clamped to the
month's last), in the Queue phase before scenario events:

```
R̄ = ½ · R_term + ½ · R                       how the whole term went, and how it ends
p = renew_base / (1 + exp(−steepness · (R̄ − threshold)))
u = the next value in [0, 1) from stream renewal:<segment>:<account>
the account renews if u < p
```

| Parameter | Default | Range |
|---|---|---|
| `renew_base` | 0.95 | 0–1 |
| `steepness` | 15 | 1–50 |
| `threshold` | 0.70 | 0.05–0.95 |
| `notice_ahead` | 30d | 0–90d |

`p` is about 0.86 at `R̄` = 0.85, 0.475 (half of `renew_base`) at 0.70,
0.05 at 0.50.

- **The draw is the account's own stream**, one value per renewal in
  order: the same scenario draws the same `u`, and what the player
  changes is `p`. A deterministic threshold was rejected (one cliff,
  nothing to hedge); per-account satisfaction too (the accounts share
  the journeys).
- **Renewed:** a new term starts at the renewal instant and its first
  invoice is issued (section 9.3); notice `account_renewed`.
- **Not renewed:** the account leaves (customers −1; its users stop
  making traffic); notice `account_lost` (critical); invoices already
  issued are still paid. It stays listed, with status `lost`, for the
  rest of the game (section 11.1 item 2). **Its cause** (for the result's lost-by-cause
  figures and `customers_lost_at_most`): *unhappy with the service*
  when `R̄` is below `threshold`, *other reasons* otherwise (a draw
  that went against good odds: budgets, a merger).
- **The account manager's read:** at `notice_ahead` before the renewal
  (or at `start`, or at the term's start, whichever is latest: a term
  shorter than `notice_ahead` gets its notice right after
  `account_renewed`), notice `renewal_upcoming` with the
  account, the date and an outlook, `at_risk` when `p`, computed then,
  is below 0.5, else `on_track`. The one hint of a hidden figure, and a
  realistic one.
- A renewal at or after `end` is not decided. Its `renewal_upcoming`
  notice is still given when it falls in the game; the result lists
  the account as `pending` then, `in_term` when no notice came
  (section 11.1 item 8).

### 7.4 Acquisition model `bass`

Bass diffusion with signed word of mouth and the company's reputation,
for a `self_serve` segment, per minute:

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
| `market_size` | required | at least `initial_customers`, at most 10,000,000 |
| `innovation` (per year) | 0.03 | 0–1 |
| `imitation` (per year) | 0.38 | 0–5 |

- `Lost` (real, starts 0) is the prospects bad word of mouth turned
  away: the segment's **customers not won** under this model. Customers
  who leave return to the market. `F_acq` starts at one half, as v0.1's.
- **Reputation** `Rep` is company-wide, 0–1, hidden. It starts at
  `customers.reputation.initial` (default 1); each social spike takes
  `spike_damage` off it (default 0.1, range 0–1, floored at 0); every
  minute it recovers towards its initial value with
  `recovery_half_life` (default 30d, range 1d–365d). The block
  `customers.reputation` is optional; without a `bass` segment
  reputation is still kept (the validator reads it) but changes
  nothing.
- A sales pipeline is not modelled; offers stand in for it.

### 7.5 Signals without monitoring: model `delayed_signals`

What a business hears when its service fails, late, before or without
monitoring: **support tickets**, **social media mentions** and
**refund requests**. They are business figures, not monitoring: no
sensor grants them, and alert rules may watch them. Trait `signals`,
models `none` (the `self_serve` default, so v0.1's scenarios are
unchanged) and `delayed_signals` (the `contract` default).

Per minute, with `b` and `f_s` as section 7.1 (for `asymmetric_stock`,
`b` is computed the same way from the segment's `adequacy`) and `n` the
segment's customers (`self_serve`) or users (`contract`):

```
tickets due at minute + ticket_delay   += n · f_s · b · tickets_per_hour / 60
mentions due at minute + social_delay  += n · f_s · b · mentions_per_hour / 60
                                        + n · baseline_mentions_per_hour / 60
```

Each due amount waits in a **delay line** (one slot per minute up to
the delay, part of the game state); at its minute it adds to an
accumulator (one per signal per segment, starting at one half), and
whole tickets and mentions arrive. Delays are whole minutes; stage 3
refuses any other (`not_whole_minute`, the one rule for a whole-minute
duration, applied at stage 2 where the parameter's type sets it and at
stage 3 where a kind's default or a cross-field rule does).

**Defaults by segment kind:** a segment kind may supply its own
defaults for a trait model's parameters, overriding the model's (on
the kind's registry entry, per trait and parameter); they apply at
load, before the range checks, and the catalogue shows both. The
canonical form writes the defaults so resolved (no scenario before
v0.3 has these traits, so no hash moves). `contract` overrides
`delayed_signals` as the table's second column says.

| Parameter | Default (`self_serve`; `contract`) | Range |
|---|---|---|
| `ticket_delay` | 30m; 10m | 1m–24h |
| `tickets_per_hour` | 0.5; 0.05 (per user) | 0–10 |
| `social_delay` | 5m | 1m–6h |
| `mentions_per_hour` | 0.1; 0 | 0–10 |
| `baseline_mentions_per_hour` | 0.002; 0 | 0–1 |
| `refund_share` | 0.5; 0 | 0–1 |
| `refund_delay` | 3d | 1h–30d |

- **Observables** (player view, business figures, with history,
  watchable by alert rules): `<segment>.tickets`, the tickets that
  arrived in the last 60 minutes; `social`, the company's mentions, all
  segments, in the last 60 minutes.
- **Notices:** `support_tickets` (warning) at the first minute tickets
  arrive after an hour without any, then at most once an hour while
  they keep arriving, with the count since the last such notice and
  its `since` (the minute after the previous notice, or the game's
  start for the first); tickets that arrive within the hour after a
  notice wait for the next one, so the notices' counts plus the
  tickets still waiting equal the tickets that arrived;
  `social_spike` (warning) when the company's mentions of the last 15
  minutes are at least 3 and at least three times the company's
  baseline for 15 minutes, `Σ_s n_s · baseline_mentions_per_hour / 4`
  over every segment with `delayed_signals`, `n_s` its customers or
  users at that minute, at
  most once every 6 hours; each spike damages reputation (section 7.4).
- **Refunds:** of the customers lost *unhappy with the service* in a
  minute, `refund_share` of them (an accumulator) ask for a refund
  after `refund_delay`: one month's price each (with an annual plan,
  `annual_price` / 12 rounded down to the micro-unit), booked as a
  `refund` entry with a `refund_requested` notice (section 9.5),
  granted automatically. **Self-serve only:** stage 3 refuses
  `refund_share` above 0 on a `contract` segment (`refund_on_contract`) (accounts leave at
  renewal; SLA credits are v0.11).
- **Delays are fixed parameters, not draws:** the lesson is the lag,
  and a fixed lag reads the same in every game.

### 7.6 What the player sees of customers

Per segment: kind, label, customers (accounts for `contract`), MRR,
tickets; per account: label, users, contract value, term, renewal date,
invoicing, payment terms and **outlook** (`on_track` or `at_risk` from
its latest `renewal_upcoming` notice of the current term, absent before
one; so the UI holds no rule); `social`; the notices above. **Hidden:**
`S`, `P`, `G`, `R`, reputation, accumulators, delay lines, renewal
probabilities (only the outlook hints at them), prospects not yet
converted.

## 8. Offers, marketing pushes, event timings

**Events in general.** An event's `target` is required or refused by its
kind: `crash` a box (as v0.1), `marketing_push` a segment,
`opportunity` none. `expect` takes the values its kind allows: `felt`
or `unnoticed` (`crash`), `felt` (`marketing_push`), `offered`
(`opportunity`). Events fire in the Queue phase's event class, in file
order, as before; so does each occurrence of a background event.

### 8.1 Offers: event kind `opportunity`

The game master schedules an **offer**: its terms, its requirements in
words, and a deadline. The player accepts or declines. Every later
version reuses it to bring its theme in.

```yaml
- id: big-deal
  kind: opportunity
  timing: {window: {from: "2027-02-01T09:00:00Z", to: "2027-02-05T17:00:00Z"}}
  expect: offered
  params:
    category: business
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

- **Parameters:** `category` (`business` or `tech`, a label), `title`
  (text), `offer` (text), `requirements` (text, optional),
  `answer_within` (1h–30d), `effects` (1 to 16).
- **On firing,** an offer opens, its id the event's id (a background
  occurrence `n`, counted from 1: `<id>:<n>`, the colon being a
  character no identifier contains, so it cannot collide with another
  event's id); notice `offer_received`
  (info). **Opening an offer drops the speed to x1**, as a firing alert
  does, once: the batch of ticks stops at that tick and nothing holds
  the speed there. The `speed` message's reason is `offer`; the
  blocking wait returns with reason `offer` when an offer opened since
  `since` (at once if one did). An offer's deadline is game time,
  which passes in seconds at x10,000: the player and the playtester
  must meet it. (Rejected: an alertable count of open offers, which a
  player must think of first; holding x1 until answered, a hold the
  player did not ask for.) Notices still never change the speed: this
  is the offer's own rule, applied in the alert step.
- **Two actions,** `accept_offer` and `decline_offer`, target an open
  offer; the scenario lists both in `availability.actions` (required
  when it has an `opportunity` event). Their precondition is that the
  offer is open, which the player sees: availability stays free of
  hidden state. At most one answer per offer per tick (a second is
  `already_pending`).
- **Accepting** applies the effects in order at the action's tick;
  notice `offer_accepted`. **Declining** closes the offer; notice
  `offer_declined`. **Unanswered at the deadline** (the opening tick
  plus `answer_within`), it lapses: notice `offer_lapsed` (warning),
  the same as declining. An offer is answerable up to and including
  its deadline tick; it lapses after that tick's actions. An answer to
  a closed offer is `action_unavailable`.
- **What an offer brings is counted from when it takes effect:** an
  account added (or one an activation brings) is listed from the
  acceptance but counts nothing (customers, MRR, traffic) before its
  term starts at the next 00:00 UTC. A segment inactive at `start` has
  0 customers at start; once activated, its pipeline runs from the
  first minute's end after the activation. Accounts added and the
  customers an activation brings count in the segment's `won_offer`
  and so in `won`; activated self-serve customers come with
  `segment_activated`, no `customers_won` notice.
- **Requirements are words.** What is checked is what the effects
  attach, an objective; preconditions to accept (have a bigger server
  first) were rejected: they make the offer a puzzle about the listing,
  and one on anything the player cannot see would leak state.

**Effects,** a new registry (the eleventh), each a typed entry:

| Effect | Fields | What accepting does |
|---|---|---|
| `cash` | `amount` (signed money, at most 1,000,000,000.00 in absolute value) | books an `offer_payment` at once; the cash checks run |
| `add_expense` | `expense` (a recurring expense line, `due` included; stage 3 refuses an id a scenario expense line or another offer's `add_expense` already uses, and the effect in an offer with a `background` timing, `add_expense_in_background_offer`: each occurrence would add the same line) | adds the line; first paid on its next due date |
| `activate_segment` | `segment` | a segment declared `active: false` becomes active with its `initial_customers` (billing as customers present at `start` do, section 9.2) or accounts (their terms starting at the next 00:00 UTC; stage 3 refuses `started` on an inactive segment's accounts); notice `segment_activated`. Its observables are in the history from the game's start, without data while it was inactive |
| `add_account` | `segment` (a `contract` segment active at `start`, or activated by an earlier effect of the same offer; stage 3 refuses any other), `account` (without `started`) | the account joins; its term starts at the next 00:00 UTC, its first invoice issued then. Stage 3 refuses it in an offer with a `background` timing (each occurrence would add the same account) |
| `add_objective` | `objective` (an `account_renews` must name a file account or one an earlier `add_account` of the same offer adds; else `unknown_reference`) | adds it after the scenario's objectives, in acceptance order; its instants may be offsets from the acceptance, written `"+30d"`; a counting objective whose period starts at or before the acceptance takes its baseline at the acceptance |
| `unlock_actions` | `actions` (action kinds) | adds them to the availability state |
| `unlock_sizes` | `box`, `sizes` | adds sizes to the box's resize list (a discount or a free tier is a cheaper size made available) |
| `start_push` | `segment` and the `marketing_push` parameters but `announce` and `ahead`, optional `delay` (0–30d) | starts a push (section 8.2) at the acceptance tick plus `delay`, announced at its start |

- **Business offers** bring customers and deals; **tech offers** bring
  tools, discounts or free tiers. Providers and monitoring arrive with
  their versions as more effects or more unlockable entries.
- **Availability is now game state that changes:** the scenario layer
  (v0.1 §13.3) starts from the file and is widened by unlock effects; it
  is part of the state, its hash and the replay (encoded only when the
  scenario has an unlock effect, section 5). `more_locked` keeps its
  meaning against the current availability.
- The validator's references stage checks every effect's references
  (segments, boxes, sizes in the catalogue and their `for`, action
  kinds, a segment to activate declared `active: false` and activated
  by at most one offer, `base_mem_mb` against unlocked sizes) and
  validates an inline objective as a scenario objective.

### 8.2 Marketing pushes: event kind `marketing_push`

A campaign, a conference talk, a forum post: a burst of **prospects**
who try the service, and sign up by how it held up while they tried.

| Parameter | Default | Range | Meaning |
|---|---|---|---|
| `target` (top-level) | required | a `self_serve` segment | who the prospects would become |
| `prospects` | required | 1–100,000 | how many come over the push |
| `duration` | required | 10m–30d | over which they arrive, evenly |
| `visit_length` | 10m | 1m–4h | how long each trial visit lasts |
| `conversion` | 0.1 | 0–1 | the share who sign up if the service held up |
| `min_apdex` | 0.5 | 0–0.95 | at or below this Apdex nobody signs up |
| `announce` | `none` | `none`, `at_start`, `ahead` | the notice the player gets |
| `ahead` | — | 1h–30d, with `ahead` only | how long before the start |

- **Traffic:** prospects arrive at `prospects / duration` per minute;
  each visits for `visit_length` at full activity, whatever the hour,
  on the segment's journeys at its per-customer rates. Visitors in the
  system = arrivals per minute × visit length in minutes. A large push
  is a flash crowd.
- **Conversion, each minute, of that minute's arrivals,** by the
  Apdex the visitors met, `X_p = XE_p / E_p` (section 6.4; no
  arrivals, nothing converts):
  `q = clamp((X_p − min_apdex) / (adequacy − min_apdex), 0, 1)`;
  `arrivals · conversion · q` adds to an accumulator (starting at one
  half) and whole customers join the segment at the minute's end
  (notice `customers_won`, reason *from the marketing push*);
  `arrivals · conversion · (1 − q)` adds to the segment's customers not
  won (under `bass`, they leave the remaining market like its lost
  prospects). Push wins count in the segment's `won`, `won_push` being
  their part. Under anniversary billing they pay at the next daily batch.
- **Notices:** `marketing_push_announced` (info) `ahead` before the
  start, or `marketing_push_started` (info) at the start; nothing with
  `none`: the push still comes, and the player meets it through load
  and sign-ups.
- New customers join the segment's stock (no satisfaction of their
  own); customers who leave go back to the market (`bass`) or simply
  leave (`steady_rate`).
- A push may not target a `contract` segment
  (`push_target_not_self_serve`). Stage 3 also refuses a push
  targeting an `active: false` segment (`push_target_inactive`),
  `announce: ahead` with a `when` timing (`announce_ahead_with_when`),
  `ahead` given without `announce: ahead` or missing with it
  (`ahead_with_announce_ahead_only`), and `min_apdex` at or above the
  target's adequacy (`min_apdex_not_below_adequacy`).
- Visitors ramp at the push's edges (a partial first and last
  minute); `q = 0` when `E_p < 1e-9`. An `ahead` announcement that
  would fall before `start` is given at tick 0.

### 8.3 Timings: background and conditional

| Timing | Syntax | Ticks |
|---|---|---|
| fixed, windowed | `at`, `window` | as v0.1 §11.4 |
| **background** | `{background: {mean_interval, from?, to?, max?}}` | a Poisson process drawn at load: gaps `−mean_interval · ln(1 − u)`, `u` uniform in `[0, 1)` from stream `background:<event-id>`, rounded down to whole seconds and at least 1 s; occurrences from `from` (default `start`) while before `to` (default `end`); `mean_interval` 1h–365d; at most `max` (default 100, at most 1,000; 1,000 in all per scenario) |
| **conditional** | `{when: {observable, op, value, for?}, delay?}` | once, at the first minute's end where the condition has held for `for` (1m–30d, default 1m), plus `delay` (0–30d, default 0), through the queue |

- `ln` is Go's `math.Log`, which gives the same bits on every x86-64
  processor (only `Exp` needed a copy).
- Each background occurrence fires the event kind with the same
  parameters, and counts as a firing.
- A conditional's `observable` is any **omniscient** observable name
  (`app.cpu`, `bakeries.customers`, `cash`, `bakeries.remembered`): the
  trigger is the game master's, so it may read hidden state; nothing of
  it is shown. `op` is `<`, `<=`, `>`, `>=`; `value` a decimal (money
  for `cash`, `mrr`, `unbilled`). Evaluated at each minute's end after
  the customer model. It draws nothing.
- **A conditional's `observable` and `value` are checked when the game
  is built,** since observable names depend on the scenario: an
  unknown name is `unknown_observable`, a value breaking the alert
  conditions' rules (money at most 2 decimals; counts and percents
  whole) is `invalid_condition`, both stage-3 findings at
  `events[i].timing.when.observable` or `.value`.
- **The 1,000-occurrence limit** counts the occurrences actually drawn
  over the game (stage 3), not the sum of the events' `max`.
- **A conditional that never fires in the validator's run** is left
  out of the report's `events` list (which lists firings, each with
  its tick); the warning `conditional_event_not_fired` names it.

## 9. Cash at realistic times

A scenario that uses none of this books exactly as v0.1 (v0.1 §9).

### 9.1 The daily batch

Every day at 00:00 UTC, in the Queue phase's billing class, the engine
first decides the renewals due at that instant (section 7.3) and
issues the invoices that start then, then books what falls due that
day, in this order: v0.1's billing of the 1st, unchanged and in v0.1's
own order (subscription revenue of `monthly_calendar` segments, hosting
charges, then every `first_of_month` expense line, an offer's included);
subscription revenue of `anniversary` segments; invoice payments
received; then the `last_working_day` expense lines due that day. A
v0.1-shaped scenario books exactly v0.1's entries in v0.1's order.

**The start instant belongs to before the game,** as in v0.1 (the first
billing is the first 1st strictly after `start`): the first daily batch
is the first 00:00 UTC strictly after `start`. Whatever falls due at
`start` itself (an anniversary, an invoice payment, an expense) was
settled before the game and is reflected in `starting_cash`.
The cash checks (v0.1 §9.3) run once after the batch. Entries outside a
batch (a refund, an offer's payment) are booked at their tick and
checked at once. Bankruptcy can therefore happen on any day. A
`billing` notice sums each batch that booked anything. An author's
money stop conditions (`run --until`) are judged after every cash
check, each batch and each entry booked outside one, as objectives
are (an accepted offer's `cash` payment included: an author's money
stride ends right after it). **Alert rules keep v0.1's evaluation
points** (each minute's end): an alert on cash sees an offer's payment
at that minute's end.

### 9.2 Billing model `anniversary` (self-serve)

A customer pays at sign-up, then on the same day each month (or year).

| Parameter | Default | Meaning |
|---|---|---|
| `period` | `month` | `month` or `year` |
| `annual_price` | 12 × `price_per_month` | with `year`: what a customer pays each year (an annual plan's discount is written here) |

- **Customers are held in groups by billing day** (`month`: day of the
  month 1–31; `year`: month and day), as counts in a fixed array per
  segment (31 entries for `month`; 366 for `year`, indexed by the day
  of a leap year), iterated in index order; no map. A day missing from a
  month (the 31st, the 29th of February) bills on that month's last
  day.
- **Sign-ups pay at the next daily batch,** the first period up front;
  that day becomes their billing day. One `subscription_revenue` entry
  per segment per batch counts the group due and the sign-ups.
- **Customers present at `start`** have paid their current period;
  customer `k` of `N` (counted from 0) has the billing day
  `d = 1 + floor(k · 28 / N)`. With `month`, they bill on day `d` of
  each month. With `year`, their billing date is `start`'s date (UTC)
  plus `1 + floor(k · 365 / N)` days, so every one falls in the year
  after `start` and none before it, and the same date each year after;
  the 366-entry array keys it by its day of a leap year. A game spans
  at most 366 days, so a customer present at `start` pays at most once
  in it.
- **A customer who leaves** is taken from the largest group (ties: the
  earliest billing day), without refund unless a refund request follows.
- **MRR** stays customers × `price_per_month`; with `year`,
  `annual_price` / 12 per customer, rounded down to the micro-unit.

### 9.3 Billing model `contract_invoice`

Per account: the **term's total** is `contract_value · term_months / 12`,
rounded down to the micro-unit. The term is cut into invoicing periods
of 12, 3 or 1 months (`annual`, `quarterly`, `monthly`) from its
start: `ceil(term_months / period)` periods, the last one shorter when
the term is not a whole number of periods. An **invoice** is issued at
the start of each period: a full period's invoice is `contract_value ·
period / 12` rounded down, and the last invoice takes the remainder of
the term's total (so a 14-month term invoiced annually has invoices of
12 and 2 months' value). It is **paid at the first daily batch at or
after its issue instant plus `payment_terms_days` days**, as an
`invoice_payment` entry; since renewals and their invoices come before
the batch (section 9.1), a net-0 invoice issued at 00:00 is paid that
same day. Until paid it is a **receivable**, not cash. Invoices issued
before `start` and paid strictly after it (at a batch after the start
instant) are receivables at `start`: when `start` is not 00:00, an
invoice due between the previous midnight and `start` is one. An account that does not renew still pays what it was
invoiced. No late payers.

### 9.4 Expense schedules: payroll

A recurring expense line gains `due`: `first_of_month` (default, v0.1's
rule, paid in advance) or `last_working_day` (the month's last Monday
to Friday, UTC calendar, no public holidays, paid at that day's batch
for the month). Payroll is a line with `due: last_working_day`; its
ledger kind stays `recurring_expense`. **Hosting stays on the 1st.**
The canonical JSON writes `due` only when it is `last_working_day`
(the one exception to "defaults filled in": writing the default would
change every existing scenario's hash); loading fills it back.

### 9.5 Ledger entry kinds added

| Kind | Sign | Booked |
|---|---|---|
| `invoice_payment` | + | the day an account's invoice is paid |
| `refund` | − | when refund requests arrive: one month's price each, one entry (and one `refund_requested` notice) per segment per minute |
| `offer_payment` | ± | at the accepting tick, an accepted offer's `cash` effect |

### 9.6 Cash timing in the player view

- **Receivables:** each open invoice: account, amount, issued, due.
- **Upcoming:** the cash movements due in the next 30 days that the
  company knows of, dated and labelled: subscription revenue by billing
  day (the customers now in each group × the price, an estimate),
  invoice payments, recurring expenses and payroll, the next 1st's
  hosting (the unbilled hosting so far, an estimate). Computed by the
  view, not stored, not hashed. Invoice payments include the current
  term's invoices not yet issued whose payment falls in the window,
  never a next term's (its renewal is not known). Also listed: each
  `monthly_calendar` segment's revenue on the next 1st, an estimate
  ("Bakeries, billing day 1"); hosting, one row per box labelled by the
  box, for the next 1st only. The window holds the batches from the
  current tick (a batch due now and not yet applied counts) to 30 days
  after, both ends included, and does not stop at `end`. A movement of
  0 gets no row, nor one whose amount rounds to 0.00 (a box's hosting
  of under half a cent). Row labels: monthly anniversary groups
  "<segment>, billing day 14", yearly ones "<segment>, billing date 3
  February"; an invoice payment the account's label alone
  ("Brightbooks"; the UI shows the kind beside it), its subject the
  account id. The ledger entry booked when it is paid is described
  "<account>, invoice of 2027-03-01".
- **Open invoices due at one batch** are paid in issue order, ties by
  segment then account (the file's order).
- The ledger with the new kinds; the overdraft and the expense lines in
  `costs`, as v0.2.

## 10. Objectives

Every objective may take **`on: <instant>`** (judged at an instant) or
**`during: {from, to}`** (held over a period), not both; each kind has a
default. "At the instant" keeps v0.1's meaning (the state after the
last tick before it). A `during` objective is judged at every minute's
end and after every cash batch in `[from, to)`, and is met when the
period ends unbroken. Nothing is judged between those points: an
account lost at a renewal inside a minute counts at that minute's end,
not on the renewal's tick.

| Objective | Parameters | Default | Met | Failed |
|---|---|---|---|---|
| `survive` | none; **neither `on` nor `during`** (refused) | the whole game | as v0.1 | as v0.1 |
| `customer_count` | `at_least`, `segment` (optional: all) | `on: end` | as v0.1 at `on`; or the period held | below `at_least` at `on`, or at any judging point of the period |
| `keep_cash_above` | `amount` | `during` the whole game (v0.1's meaning) | at the period's end; or at `on` | balance below `amount` at a judging point, or at `on` |
| `mrr_at_least` | `amount`, `segment` (optional) | `on: end` | MRR ≥ `amount` at `on`, or throughout the period | otherwise, when seen |
| `customers_lost_at_most` | `count`, `segment` (optional), `cause` (`unhappy` default, `other`, `any`) | `during` the whole game | the period ends with at most `count` lost **inside it** (accounts count); `on: T` means the period from `start` to `T` | the count is exceeded |
| `account_renews` | `segment`, `account`; **neither `on` nor `during`** (refused) | the renewal | the account renews | it does not |

- An objective whose period had not ended when the game ended (lost) is
  `unresolved`, as v0.1; at `end` every other resolves, with one
  exception: an `account_renews` added by an offer whose renewal falls
  at or after `end` stays `unresolved`. **An unresolved objective never
  costs the win:** a game reaching `end` is won when no objective
  failed; the result lists the unresolved one as such.
- `account_renews` in the file requires a renewal in `[start, end)`;
  added by an offer, it judges the first renewal after acceptance and
  is unresolved if none falls before `end`.
- An objective added by an offer takes its index after the scenario's,
  in acceptance order, for `objective_failed:<index>`. 32 objectives at
  most, those offers add included.

## 11. The player view, availability and the API

**Added to the player view** (v0.1 §13.2): each segment's kind; per
contract segment its accounts (section 7.6); the signals
`<segment>.tickets` and `social`, and each segment's MRR
`<segment>.mrr`, as business observables with history;
the open offers (id, category, title, offer and requirements text,
deadline, each effect described in words) and the answered ones in the
log; receivables and the upcoming 30 days (section 9.6); each
objective's `on` or `during`. A segment declared `active: false` is
absent until activated. Hidden, added: the remembered satisfaction and
its parts, reputation, renewal probabilities, delay lines, prospects
not yet converted, the background schedule and conditional triggers.

**Omniscient observables added:** `<segment>.remembered`,
`<segment>.worst`, `<segment>.grievances`, `reputation`, and per
journey `<segment>.<journey>.apdex`, `.rate`, `.error_rate`, with
v0.1's `journey.*` semantics: `.apdex` and `.error_rate` the last
minute's (no data when it had no traffic), `.rate` the last tick's
arrival rate, as `journey.arrivals`. The names
`journey.*` stay, defined for a scenario of one segment with one
journey. `social` joins the reserved identifiers.

**Availability:** the scenario layer is game state, widened by accepted
offers. The listing's entries gain `target_kind` (`box` or `offer`);
`accept_offer` and `decline_offer` appear once per open offer. The rule
holds: a precondition depends only on what the player sees. The player
view's catalogue lists the sizes the scenario makes available now: a
size an offer's `unlock_sizes` adds appears once accepted, not before
(sizes the scenario lists but no box may use, where `resize` is not
available, stay listed, as v0.2; O23).

**API:** all additive, `api` stays 1: the state document gains the
above; the listing gains `target_kind` and the offer actions; notices
gain their kinds, each with its fields beside the English sentence (the
UI words them, as v0.2); frames carry the new observables; alert rules
may watch `<segment>.tickets`, `social` and `<segment>.mrr` (a business
figure with history, as `mrr` and `cash`); the `speed` message and the
wait gain the reason `offer`. The player's CLI acts on an offer as on a
box (`archgm game act accept_offer big-deal`). Refusal codes unchanged.

**Notices due at the start** (a `renewal_upcoming` at `start`, an
early announcement given at tick 0) are journaled when the game is
created, together with `game_started`, before anyone can connect: all
of tick 0's entries arrive together, as the UI's connection reads
assume. This must leave the golden replays' saves, checkpoints and
streams byte-identical; if it cannot, the builder stops and asks.

**New notice kinds:** `offer_received`, `offer_accepted`,
`offer_declined` (info); `offer_lapsed` (warning);
`marketing_push_announced`, `marketing_push_started` (info);
`support_tickets`, `social_spike`, `refund_requested` (warning);
`renewal_upcoming` (info when on track, warning at risk);
`account_renewed` (info); `account_lost` (critical);
`segment_activated` (info). `customers_won` gains the reason *from the
marketing push*. As before, nothing that happens to a box unprompted is
a notice.

**The result** adds, per segment: customers won from pushes and through
offers, customers not won (with Bass's lost prospects; as in v0.1,
customers not won are never shown during play, only in the result); per contract
segment: accounts renewed, lost and pending. The omniscient result adds
each segment's final remembered satisfaction and reputation.

### 11.1 Field-level additions (the UI reads, never derives)

Settled from the design's questions. The rule throughout: the server
gives every figure, label, default and status the UI shows; the UI
computes nothing but layout and the wording of fields. Arithmetic on
the server's instants for display (the time left before a deadline, a
segment's local time) is presentation, not a rule. Names below are
the JSON names; amounts are money as everywhere (exact micro-units
beside the decimal string); instants are RFC 3339.

1. **The scenarios listing** gains, per scenario, `segments`: each
   segment active at `start` with `id`, `label`, `kind`, `utc_offset`;
   and `accounts`: every account present at `start`, with `segment`,
   `id`, `label`. So the briefing names segments and the accounts its
   objectives name before a game exists.
2. **Segments in the state:** `id`, `label`, `kind`, `utc_offset`,
   `active`, `customers`, `mrr`, `price_per_month`, `billing_period`
   (`month`, `year`, or absent for `monthly_calendar` and `contract`),
   `annual_price` (with `year` only); since `start`: `won` (the total,
   every customer who joined) with `won_acquisition`, `won_push`,
   `won_offer`, then `lost_unhappy`, `lost_other`, the result's v0.1
   names (customers not won are not in the state: as in v0.1, the
   result alone reports them, item 8); contract segments: `accounts`, each with
   `id`, `label`, `users`, `contract_value`, `term_months`,
   `term_start`, `renewal`, `invoicing`, `payment_terms_days`,
   `outlook` (`on_track`, `at_risk`, or absent), and `status`:
   `active`, or `lost` with `lost_at` (instant) and `cause` (`unhappy`,
   `other`). Every account that has been in the game stays listed to
   the end, as `offers` keeps its answered ones, so receivables and
   objectives naming a lost account find its `label` there; a lost
   account counts in neither `customers` nor `mrr` and has no `outlook`
   or `renewal`. Segments not yet active are absent. Per-segment MRR is also a business observable,
   `<segment>.mrr`, with history, in frames like `mrr`. In a frame,
   v0.3's business figures are top-level keys named by the observable
   (`"bakeries.mrr": "2940.00"`, `"bakeries.tickets": 0`, `"social":
   0`), after the frame's other members; an inactive segment's are left
   out until it is activated. A segment's `kind` is a plain string in
   the schemas (the kinds are a registry), not an enum.
3. **Offers in the state:** `offers`, every offer that has opened, in
   opening order: `id`, `category`, `title`, `offer` (text),
   `requirements` (text or absent), `opened`, `deadline`, `status`
   (`open`, `accepted`, `declined`, `lapsed`), `answered` (instant, or
   absent while open), `effects`: each one object with its `kind`, its
   fields inline as the scenario writes them (no `params` key), and
   `text`, the server's English sentence describing it ("Adds the
   account Hartley Group to Accounting firms, 400 users, 36000.00 a
   year for 12 months, invoiced quarterly at net 60.": amounts written
   as the notices write them, segments and accounts by their labels).
   The UI shows `text`; it words no effect.
   An `add_objective` effect's sentence words the objective as the
   player sees objectives worded (the design's objective wording),
   never by its kind id: "A new objective: " then, per kind,
   `survive` "survive to the end without going bankrupt";
   `customer_count` "at least 8 customers in Bakeries" (accounts for a
   contract segment); `keep_cash_above` "keep cash above 100.00";
   `mrr_at_least` "MRR of at least 1000.00 in Bakeries";
   `customers_lost_at_most` "at most 2 customers lost in Bakeries,
   unhappy with the service" (", for other reasons" for `other`,
   nothing for `any`; "no customer lost" for 0);
   `account_renews` "Hartley Group in Accounting firms renews"; then
   its instant or period, an offset written from the acceptance ("by
   30 days after accepting", "from accepting to 30 days after"), an
   absolute instant as a date ("on 2027-02-15"), a whole-game period
   "throughout the game"; ending with a full stop.
4. **Cash timing in the state:** `receivables`: `total` and `invoices`
   (each `segment`, `account`, `amount`, `issued`, `due`); `upcoming`:
   rows in date order, each `date` (the batch's 00:00 UTC instant, RFC
   3339), `kind` (`subscription_revenue`,
   `invoice_payment`, `recurring_expense`, `hosting_charge`),
   `subject` (segment, account, expense line or box id), `label` (the
   server's English words: "Bakeries, billing day 14", "Salaries"),
   `amount` (signed: + in, − out), `estimate` (true for subscription
   revenue and hosting). `costs.recurring_expenses` lines gain `due`
   (`first_of_month`, `last_working_day`).
5. **Objectives in the state** carry their mode explicitly: `on`
   (instant) or `during` (`from`, `to`), defaults filled in, a mode
   written in the file shown as written (`customers_lost_at_most` with
   `on` stays `on`); never
   neither, except `survive` and `account_renews`, which carry `judged`
   (`whole_game`, `renewal`) instead. `offers`, `receivables` and
   `upcoming` are always present, empty when there are none.
   The scenarios listing's objectives carry their mode the same way.
   **The omniscient state** adds, in `omniscient.segments`, each
   segment's `remembered`, `worst`, `grievances` and `not_won`, and
   `omniscient.reputation`. The stream's `hello` lists
   every observable name the view may hold, inactive segments'
   included, without data until activation.
6. **Notices' fields** (beside `text`; ids, labels come from the state):

   | Kind | Fields |
   |---|---|
   | `billing` | v0.1's parts and names kept: `revenue` (subscription revenue, monthly and anniversary), `charges` (hosting), `expenses` (recurring expenses, payroll included), `balance`; plus `invoice_payments`, placed right after `revenue`, when the scenario has day-level cash (present in each of its batch notices, zero when nothing), absent otherwise, so a v0.1-shaped game's notice is v0.1's exactly |
   | `customers_won` | v0.1's; plus `source` (`acquisition`, `push`) only in a scenario with a `marketing_push` event or a `start_push` effect, so every other game's notice is exactly v0.1's |
   | `offer_received` | `offer`, `title`, `deadline` |
   | `offer_accepted`, `offer_declined`, `offer_lapsed` | `offer`, `title` |
   | `marketing_push_announced` | `segment`, `starts` |
   | `marketing_push_started` | `segment`, `ends` |
   | `support_tickets` | `segment`, `count`, `since` |
   | `social_spike` | `mentions` (the last 15 minutes) |
   | `refund_requested` | `segment`, `count`, `amount` |
   | `renewal_upcoming` | `segment`, `account`, `renewal`, `outlook` |
   | `account_renewed` | `segment`, `account`, `next_renewal` |
   | `account_lost` | `segment`, `account`, `cause` (`unhappy`, `other`) |
   | `segment_activated` | `segment` |

7. **Speed reasons on one tick:** when an alert fires and an offer
   opens on the same tick, the reason is `alert` (it may hold x1; the
   offer's drop is subsumed). The wait then returns `alert`, and its
   notices since `since` include the `offer_received`.
8. **The result** per segment keeps v0.1's fields and names
   (`customers_start`, `customers_end`, `won`, `lost_unhappy`,
   `lost_other`, `not_won`, `mrr_start`, `mrr_end`; `won` stays the
   total: every customer who joined counts, whatever brought them) and
   adds `id`, `kind`, `won_acquisition`, `won_push`, `won_offer`; per
   contract segment also `accounts`: each `id`, `label`, `outcome`
   (`renewed`: renewed in the game and not lost since; `lost`;
   `pending`: its next renewal at or after `end`, its
   `renewal_upcoming` notice given in the game; `in_term`: no notice
   yet; when several apply, the first of `lost`, `renewed`, `pending`,
   `in_term` wins), with `cause` for `lost`, and the counts
   `renewed`, `lost_accounts`, `pending`. A segment never activated is
   not listed.

## 12. Validator

- **References and semantics** gain v0.3's rules: the topology (section
  6.1), the account fields, the effects' references, both offer actions
  listed when there is an offer, renewals in the game for
  `account_renews`, a push's target a `self_serve` segment, targets
  required or refused by kind, `expect` allowed by kind, the limits
  (section 15.2).
- **Events fire:** a background event fires at least once in the idle
  run; an offer fires when it opens; a conditional event that does not
  fire in the idle run is a **warning**, not a finding (it may be meant
  for a line of play only; check it on the author path).
- **Felt or unnoticed, on each segment's whole customer state.**
  *Unnoticed*: at every minute, every segment's state is bit for bit
  the same in both runs (satisfaction stock and memories, accumulators,
  customers, accounts and their term means, delay lines), reputation
  too, and cash is the same at every minute's end (the ledger compared
  through cash, as v0.1). *Felt*: some segment's remembered
  satisfaction differs by at least 0.01 at some minute, or a customer
  count, the customers not won (by at least one), an account's outcome
  (renewed, lost, its cause) or cash at a minute's end differs; so a
  push whose prospects all turn away is felt, by what it failed to
  win. A difference in an account's term mean alone is in between.
  In between: refused (`barely_felt`), as v0.1. For v0.1's models the remembered satisfaction is the stock, so
  v0.1's verdicts do not change.
- **`expect: offered`:** the offer opens in the idle run, and an
  **accept run** (the idle run with the offer accepted at the tick it
  opens, every occurrence for a background offer) runs to its end
  without an engine error; the report gives its outcome and customers
  beside the idle run's. An offered event still gets its ablation run,
  reported as measured but never judged (the accept run decides): the
  report's `measured` gains `barely_felt` for offered events only, and
  `expect` gains `offered`.
- **New warnings:** a felt event that raises no ticket and no mention
  while some segment has `delayed_signals` (`felt_event_unheard`: the
  tickets and mentions series are identical with and without the
  event); a contract account that does not renew in the healthy run
  (`account_not_renewed_in_healthy_run`); a push event that converts
  nobody in the idle run (`push_converts_nobody`; pushes from offers
  are not judged); a segment active at `start` whose healthy settle
  level of remembered satisfaction is below its churn or renewal
  threshold (a segment an offer activates is judged by the accept
  run, not the healthy run); a
  segment declared inactive that no accept run activates
  (`segment_never_active`); an offer whose accept run ends lost while
  the idle run does not (`offer_accept_run_lost`).
- **Report:** per segment where v0.1 gave one figure (the healthy
  run's top-level `lowest_active_apdex` and `mean_response_time` keep
  v0.1's meaning for one segment with one journey and are null
  otherwise; the per-segment figures carry them for every shape; the
  text report prints that null as "none (see each segment below)", and
  v0.3 defines no overall figure); for each renewal,
  the drawn value and the probability in the healthy and idle runs (in
  the JSON, for the game master). The per-segment blocks
  (`idle.segments`, `healthy.segments`) appear only for a scenario not
  shaped as v0.1's (more than one segment, a journey model other than
  `request_response`, `peak_end`, or a renewal trait), and `renewals`
  and `accept` are left out when empty, so v0.1's and v0.2's reports
  stay byte-identical at format 1.
- **Cost:** one more run per offer. Runs are independent and may run in
  parallel, each in its own goroutine; nothing is shared between runs,
  so determinism holds (a tick still runs on one goroutine).

## 13. Scenarios, the game master and the playtester

- **Generated references:** the game master's catalogue and the
  player's reference are regenerated with every v0.3 entry, from the
  registries' documentation (v0.1 §16.4); the reference's
  business-observable lines and alert forms grow with v0.3's player
  observables (`<segment>.tickets`, `social`, `<segment>.mrr`).
- **`scenario-writing`** gains v0.3's lessons and tuning notes
  (segments in other time zones, a heavy endpoint, contracts and the
  renewal draw, offers and their deadlines, pushes as flash crowds,
  signals, cash timing), and a v0.3 example beside its template.
- **`player-cli`** gains offers (reading, accepting, declining, the
  drop to x1, the deadline), the signals and alert rules on them,
  receivables and upcoming payments.
- **The playtester's procedure is unchanged:** blind, from the briefing
  and the player's commands, acting on the wait's reason; answering an
  offer is one of its decisions. The playtest skill's wait loop gains
  the `offer` reason: read the offer, accept, decline or let it lapse,
  then set the speed again.
- **`scenario-writing`'s tuning notes** qualify "end after a 1st" by
  billing model and add v0.3's cash timing.
- **`first-server` is unchanged** and keeps its playtest and its
  reference solution.
- **Three new scenarios,** each written by the game master from a
  brief, passing the validator, and playtested (viable when any of the
  playtester's 3–5 games is won):
  1. **Two time zones and a renewal.** A self-serve segment in Europe
     and a contract segment of three accounts in another time zone;
     a night-time crash for one is office hours for the other; tickets
     are the only signal; one account's renewal falls inside the game.
     Teaches: segments, active hours, contracts deciding late,
     signals.
  2. **Launch week.** A self-serve segment with a cheap journey and a
     heavy export journey; a marketing push (announced ahead) that is a
     flash crowd on a server sized for normal days; `bass`
     acquisition. Teaches: the traffic mix, flash crowds, conversion
     by service quality, word of mouth.
  3. **The big deal.** A small company offered a large account with
     quarterly invoices at net 60, while payroll falls on the last
     working day and hosting must grow for the new users; a tech offer
     of a discounted size. Teaches: offers as trade-offs, cash timing,
     receivables versus cash.
  The game master may adjust the briefs' details to make each lesson
  land; a lesson that needs a mechanic v0.3 lacks comes back as a
  request.

## 14. The UI: what v0.3 adds (for ux-writer)

The UI holds no rule (v0.2): every figure, estimate and outlook comes
from the server; the UI words notices from their fields and shows what
the listing offers. **ux-writer designs these before any build chunk
implements them**, extending the existing design set (direction A,
Control Room), with component specimens for the owner's review:

1. **Offers.** An offer arriving (the drop to x1 and its notice), an
   offer's full terms (title, category, offer and requirements text,
   each effect in words, the deadline counting down in game time),
   accepting and declining (with whatever confirmation the design
   chooses), the offers answered and lapsed; an offer still open when
   the player returns to a game.
2. **Segments and accounts.** Several segments on the map, laid out
   along the journey (v0.2's rule) with several segment nodes feeding
   the server; each segment's kind, local time, customers or accounts,
   MRR and tickets; a contract segment's accounts with users, value,
   term, renewal date, invoicing and the latest outlook; a segment that
   appears when an offer activates it.
3. **Signals.** Tickets per segment and social mentions as figures with
   history charts; their notices; the alert rule form offering them,
   and each segment's MRR, as watchable business figures.
4. **Cash timing.** Receivables; the upcoming 30 days (dated, labelled,
   estimates marked); the ledger's new kinds; a billing notice on any
   day; bankruptcy possible on any day.
5. **Marketing pushes.** Their notices; customers won from a push in
   the customers' figures and the result.
6. **Objectives** with their instant or period, the new kinds, and
   their progress where the server gives one.
7. **The result** with the per-segment additions, the accounts renewed,
   lost and pending, the customers won from pushes and through offers.
8. **The briefing** naming several segments.
9. **Newly unlocked actions and sizes** appearing in place, and "More
   actions locked" against the current availability.
10. **Every new notice kind** worded from its fields, and **every new
    term** in the on-screen glossary, from the lexicon.

The E2E parity tests extend to offers: the UI offers exactly the
listing's offer actions in each tested state. No new runtime
dependency is expected; if the design needs one, it goes through the
dependency check first.

## 15. Quality, performance and limits

### 15.1 Tests

- Unit tests per new model and entry, each with fixed vectors
  (renewal draws, background gaps, anniversary groups, invoice
  remainders, delay lines).
- **The flow's bit-for-bit reduction** to v0.1's when a box carries one
  class, tested directly.
- **v0.1's and v0.2's golden replays unchanged;** new golden cases:
  several segments and journeys; a renewal each way; an offer accepted
  and one lapsed; a push; a background event; anniversary billing and
  invoices with a bankruptcy between two 1sts.
- One invalid fixture per new validator rule; the generated schema,
  catalogue, player reference, API types and golden streams regenerated.
- The E2E tests of section 14; the whole-game set gains the new
  scenarios' reference solutions.

### 15.2 Limits (input)

8 segments; 6 journeys per segment; 100 accounts per contract segment
(including those offers add); 64 events; 1,000 background occurrences
in all; 16 effects per offer; 32 objectives (including those offers
add). The file's 1 MiB and depth 32 caps stay. Billing-day groups are
fixed arrays (section 9.2), so their cost does not grow with customers.
Findings: more than 8 segments is `topology_not_supported` (the
topology rule); more than 6 journeys `out_of_range` (stage 2); more
than 64 events or 32 objectives `limit_exceeded`; every segment
`active: false` is `no_active_segment`.

### 15.3 Performance budget

- **`first-server` keeps v0.1's budget:** a tick at most 2 µs (ceiling
  10 µs), a six-week idle run at most 10 s, its validation at most 60 s.
- **A v0.3 reference scenario** (`testdata/scenarios/valid/v03-reference`:
  three segments, one `contract` with 10 accounts, seven journeys, two
  offers, a push, a background event, eight weeks): a tick at most 5 µs
  on average (ceiling 20 µs), an eight-week idle run at most 30 s, its
  full validation at most 3 minutes with the runs in parallel. Its
  models are those the fuzz seeding's stand-in registry knows
  (`peak_end`, `linear_hazard`, `steady_rate`, monthly billing,
  `delayed_signals`); `anniversary` and `contract_invoice` are timed
  by their golden case. The richest model set is a v0.4 question.
- Cost per tick grows with call classes (at most 96) and stays one
  Erlang C per box; per minute, with segments and accounts.
  `archgm bench` and `make bench` run both scenarios; checked on the
  reference machine.

## 16. Kinds of user, access and data

**Kinds of user and permissions are unchanged,** so v0.2's
[access model](../v0.2/access-model.md) stands for v0.3: the same
actors (player, watcher, author, game master, playtester, the
validator), the same views. Answering an offer is a player action like
a restart: allowed to the player who joined, refused to a watcher and
to an ended game with v0.2's codes; the game master's triggers and the
renewal probabilities are omniscient, as every hidden figure. No new
actor, view or permission.

**Data:** v0.3 adds no user data. Accounts, companies and people in
scenarios are fictional; the game stores no personal data, as before.

**Dependencies:** none new. Go's standard library (`math.Log`) and the
UI's existing stack; any package the design needs goes through the
dependency check first.

## 17. Architectural decisions and their reasoning

- **Additions only, versions held.** Format 1, API 1, saves 1, golden
  replays unchanged: v0.1's registry design promised that later
  versions add entries; holding the versions proves it, and a v0.1
  replay that still matches is the strongest check that nothing old
  moved. Rejected: a format version 2; regenerating the golden replays.
- **One queue per box at the mix's mean service time.** It keeps v0.1's
  equations and their lesson (the knee), adds the traffic mix's lesson
  (heavy calls delay cheap ones), costs one Erlang C per box, and
  reduces exactly to v0.1. Rejected: priority queues per class (a
  mechanic for v0.7's load shedding); a write share on steps (journeys
  already say it).
- **Remembered satisfaction as one figure.** Churn, renewal, word of
  mouth and the validator read one number per segment, whatever the
  satisfaction model; the worst episode and grievances are folded in
  with weights a game master can reason about. Defaults chosen by
  script so that one outage costs as before and repetition costs more.
- **Linear churn kept.** The research's exponential form was rejected in
  v0.1 for barely reacting and being hard to tune; nothing new argues
  for it.
- **A renewal is a draw against a probability.** It keeps a renewal
  uncertain (a player can hedge, not compute), the draw independent of
  the player (the account's own stream, one draw per renewal), and the
  odds visible to the game master. Rejected: a fixed threshold.
- **Signals as business observables with fixed delays.** A business
  hears tickets without monitoring, so no sensor grants them, and
  letting alert rules watch them is how a player learns to use the
  signal; fixed delays make the lag the lesson. Rejected: random delays
  and noise; notices only.
- **Offers: actions on visible state, effects from a registry.** The
  availability rule holds (the offer is visible), every later version
  adds effects rather than structure, and requirements stay words
  backed by objectives. Rejected: preconditions to accept.
- **An offer drops the speed to x1.** A game-time deadline passes in
  seconds at top speed; the drop is once, so it never becomes a hold.
- **Pushes convert by the service's quality, into the segment's
  stock.** The lesson (a launch is wasted by an outage) needs no cohort;
  cohorts would multiply state per push. Rejected: newcomer cohorts; a
  churned-customer pool.
- **Background and conditional timings.** Background draws happen at
  load on the event's own stream, so adding a source shifts no other
  draw; conditions read omniscient state because they are the game
  master's, never shown.
- **Cash at realistic times through a daily batch.** One more queue
  class instance per day, cash checks after every batch, customers
  grouped by billing day so cost is bounded; hosting stays on the 1st
  until rate cards exist (v0.9).
- **v0.3 does not wait for v0.2's owner items.** They concern the UI's
  release, CI and the owner's review; a reversal becomes a ruling.

## 18. Definition of done

v0.3 is done when all of these hold, on the reference machine:

1. Every mechanic of sections 6 to 10 is built as specified, each new
   registry entry with its four parts (name, parameters,
   implementation, documentation).
2. The scenario format is still version 1, `api` still 1, the save
   format still 1; the engine reports 0.3.0; the generated files are
   regenerated and committed.
3. **v0.1's and v0.2's golden replays and whole-game saves replay to
   their committed checkpoints, unchanged,** and `first-server`
   validates with the same report as before v0.3.
4. The new golden cases (section 15.1) pass; the flow's single-class
   reduction test passes; every new validator rule has its invalid
   fixture.
5. The validator implements section 12; its runs may be parallel and
   its determinism stage still passes.
6. The player view, listing, API, CLI, stream and alert rules carry
   section 11's additions; an offer opening drops the speed to x1 and
   wakes the wait.
7. The UI implements the v0.3 design set built from section 14 (the
   owner's review of its component specimens follows, after this run:
   the build does not wait for it);
   the E2E parity tests cover offers; the accessibility scan has no
   serious or critical finding.
8. The three new scenarios exist, pass the validator, and are
   playtested viable; the generated catalogue and player reference
   carry every v0.3 entry; the skills are updated.
9. **The playtests' reports say what outages and incidents cost in
   customers and cash,** and the owner's stand-in records at the
   release gate whether v0.1's and v0.3's customer defaults look
   plausible; changing a default is then a ruling.
10. The performance budget of section 15.3 is met.
11. The lexicon holds every term v0.3 shows, and the glossary matches.
12. The declared intent covers v0.3's business rules (the
    documentalist's spec ingestion of this document).

## 19. Known limits, deferred items and open questions

**Known limits accepted for v0.3:**

- One server and one database: segments and journeys share them; no
  replicas to separate reads from writes.
- One queue per box, no priorities; the backlog served at the current
  mix's mean.
- A push's converts join the segment's satisfaction at once.
- Reputation is one company-wide figure; only social spikes move it.
- A contract renewal is one draw; there is no negotiation, discount or
  partial renewal, and no late payer.
- Signals have fixed delays and no noise; no surveys.
- The upcoming payments are estimates for self-serve revenue and
  hosting.
- An offer opening drops the speed to x1 even when the player would
  rather let it lapse.

**Deferred by design:** section 2's list.

**Open questions, none blocking v0.3's build:**

- **Newcomer cohorts and a churned-customer pool.** The extension points
  foresaw customers from a push keeping their own satisfaction for a
  while, and churned customers going to a pool rather than straight
  back to the market. v0.3 does neither; revisit if its playtests show
  pushes teaching the wrong lesson.
- **Calibration.** The customer defaults, v0.1's and v0.3's, are first
  guesses kept because nothing yet argues against them; v0.3's
  playtests are the evidence (definition of done, item 9).
- Carried from earlier versions, unchanged: whether basic alerts stay
  free when monitoring is sold (v0.6); keeping scenarios from students
  who have the files (by v1.0); the omniscient view in the UI for
  authors (by v1.0); watching a playtest live.
