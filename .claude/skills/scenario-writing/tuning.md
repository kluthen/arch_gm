# Tuning notes

Worked notes for setting a scenario's numbers, for any scenario. The
figures in the examples are the template scenario's (`template.yaml`)
with the customer model at its defaults, and from "Segments and time
zones" on the v0.3 example's (`example-v03.yaml`); the formulas are the
engine's (v0.1's master spec sections 7 to 9, v0.3's sections 6 to 9).
Every figure here is an estimate to aim with: the validation report and
the author path give the real ones, and they decide.

## Capacity

How many customers a size serves before it saturates, from the journey's
CPU demand and the activity table.

A box serves `vcpu / (cpu_ms / 1000)` calls per second. A request makes
`calls` calls to each step's box (1 by default). At the busiest hour, the
segment sends `customers × requests_per_customer_per_second × peak
activity` requests per second, where the peak activity is the largest
value of the `weekly_table`. So a box saturates at about:

```
customers at saturation = vcpu × 1000 / (cpu_ms × calls × requests_per_customer_per_second × peak activity)
utilisation at the peak = customers × requests_per_customer_per_second × peak activity × cpu_ms × calls / (vcpu × 1000)
```

The template: 0.5 requests per second per customer, peak activity 1.

| Box, size | CPU per request | Saturates near | Utilisation with 10 customers |
|---|---|---|---|
| app, `vm-1` (1 vCPU) | 40 ms × 1 call | 50 customers | 20% |
| app, `vm-2` (2 vCPUs) | 40 ms × 1 call | 100 customers | 10% |
| db, `db-1` (1 vCPU) | 4 ms × 3 calls | 166 customers | 6% |

What happens on the way there:

- **The knee.** On one vCPU the response time is about
  `cpu_ms / (1 − utilisation)`: twice the CPU time at 50%, five times at
  80%, ten times at 90%. More vCPUs flatten the curve at the same
  utilisation. Saturation shows in response times (and so in Apdex)
  well before it shows as rejected requests.
- **Past saturation** the backlog grows by the excess each second, up to
  `max_queue`, then requests are rejected.
- **Memory.** A box uses `base_mem_mb + in flight × mem_per_inflight_mb`
  MB; requests in flight grow with the backlog, and on the server also
  with a slow database. Above its size's RAM the box runs out of memory
  (OOM) and restarts for its `boot_time`. With the components' defaults
  a full backlog stays under 2 GB; a scenario about OOM raises
  `mem_per_inflight_mb` or `max_queue` (master spec section 7.3).
- **Growth.** Acquisition slows as satisfaction drops, so a segment that
  outgrows its server levels off with mediocre service rather than
  breaking it. Six weeks at 4 sign-ups a month takes 10 customers to
  about 14: growth alone does not saturate the template's server.
- **The validator warns** when `resize` is available and the server
  never passes 50% utilisation in the idle run (`resize_pointless`).
  Either the scenario teaches capacity and the load must rise, or resize
  is there only so the player meets the action, and the warning is
  expected: say which in `gm_notes`.

Check on the author path: `app.utilisation`, `app.response`,
`app.backlog`, `app.mem_mb` in the omniscient view, `app.cpu` and
`app.mem` in the player view.

## The Apdex threshold

Set `apdex_t` at least five times the healthy response time, or a
healthy service already loses score.

The healthy response time is about the CPU time of a request at low
load, each step's `cpu_ms × calls` added up, plus a little queueing:
40 + 3 × 4 = 52 ms in the template, which the validator measures at
about 66 ms. Five times that is about 330 ms; the template's 500 ms
leaves margin. A request is satisfied within `apdex_t`, tolerated
within four times it, frustrated after; `timeout` must be at least four
times `apdex_t`.

The validation report gives the healthy run's mean response time, its
lowest active Apdex and its settle level. It warns when `apdex_t` is
under five times the mean response time
(`apdex_t_below_five_response_times`), when an active minute of the
healthy run falls under `adequacy` (`healthy_apdex_below_adequacy`), and
when the healthy run settles under the churn threshold
(`healthy_settles_below_churn_threshold`): customers would suffer with no
incident at all. Treat each of these as a mistake unless the brief asks
for a service that is slow from the start.

## What outages cost

With the default customer model (master spec section 8): satisfaction
falls fast on bad service (`fall_time` 1 h) and climbs back slowly
(`rise_time` 72 h), both in active time only; a minute nobody uses the
service changes nothing. Customers start leaving below the churn
threshold (0.70), and word of mouth stops below the acquisition
threshold (0.70).

**The cost of one outage.** Ten customers, four sign-ups a month, a
server crash on a Wednesday at 11:00 local time, fixed after the given
outage (the restart included), six weeks in all:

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

The figures move by a customer with the crash time. What they show: a
short outage costs more growth than churn (30 minutes loses no customer
but almost two not won), and customers are a lagging indicator (the
first cancellation comes days after a one-hour outage). One hour of
total failure in business hours takes satisfaction from about 0.98 to
about 0.36, and climbing back to 0.70 takes about six business days.

**Where satisfaction settles under a repeated pattern.** When every
active day brings `h_b` hours at Apdex `X_b` and `h_g` hours at `X_g`,
satisfaction settles near:

```
S* ≈ (h_b × X_b / fall_time + h_g × X_g / rise_time) / (h_b / fall_time + h_g / rise_time)
```

One slow lunchtime hour a day at Apdex 0.4 and eight good hours give
`S* ≈ 0.46`, under the churn threshold: a daily slow hour loses customers
steadily, far more than its average Apdex suggests. The validation report
gives the healthy run's settle level (the mean of its last seven days).

**Felt and unnoticed.** A crash at night that ends before anyone is
active is unnoticed: satisfaction, customers and the ledger stay
bit-identical to a run without it. Put an `unnoticed` event where the
activity table is 0 for its whole duration (a manual crash at night
stays down into the morning and is felt). A `felt` event must move
satisfaction by at least 0.01 or change the customer count; a crash in
the minutes when activity is just starting may do neither and is
rejected as ambiguous: move it.

**Objectives.** Set `customer_count`'s `at_least` from the table: a
little below the starting customers, so that the idle run (the felt
event never fixed) loses and a player who reacts in time wins. The
validator warns when the idle run is already won.

## The reference P&L

Work it out before writing `economy`, one month at the start:

| Line | Template |
|---|---|
| Revenue: starting customers × price | 10 × 49.00 = 490.00 |
| Hosting: each box's starting size | 15.00 + 25.00 = 40.00 |
| Recurring expenses | 40.00 |
| Margin | 410.00 |
| Starting cash | 800.00 |
| Runway at zero customers: starting cash / (hosting + recurring expenses) | 800.00 / 80.00 = 10.0 months |

How the money moves (master spec section 9):

- Every 1st at 00:00 UTC: revenue for the customers present, hosting for
  the month just ended (pro-rated to the second for a resize), recurring
  expenses for the month starting, in that order; then the cash checks.
- Cash moves only then, so bankruptcy (cash below `-overdraft`) can only
  happen on a 1st.
- The customers present at the start have paid the current month, and
  the current month's expenses are paid: the first billing is the first
  1st strictly after `start`. A customer who joins pays from the next
  1st; one who leaves is not refunded.

The validator reports the runway at zero customers and warns when it is
longer than the game (`runway_longer_than_game`): bankruptcy cannot
happen. That is right for a scenario about customers, wrong for one
about cost. **A scenario meant to teach cost** adds a recurring expense
such as a founder's salary, so that losing customers can bankrupt the
company. For example, 40 customers at 49.00 bring 1,960.00 a month; a
1,800.00 salary, 40.00 of tools and 55.00 of hosting leave a margin of
65.00; with 2,000.00 of starting cash the runway at zero customers is
about one month, and a few customers lost to an outage turn every
billing day into a loss. Check the load such a segment puts on the
server (section "Capacity" above) and use `keep_cash_above` when the
lesson is keeping a cushion rather than surviving.

## Ending after a 1st

A customer lost costs cash only from the next time they would have paid;
when that falls after the end, the loss shows in MRR (which the result
still shows), not in cash. When that is depends on the segment's billing
model:

- **`monthly_calendar`** (v0.1's, the default): customers pay in
  advance, on the 1st. So either end the scenario after a 1st that
  follows its felt events, or place those events early enough that a
  billing day falls after them.
- **`anniversary`**: each customer pays on their own billing day, so a
  customer lost stops paying within a month of leaving. For the whole
  cost of an outage to show in cash, end the game a month after its felt
  events; a shorter tail shows part of it.
- **`contract_invoice`** (a contract segment): an account never leaves
  during its term; it decides at its renewal, and what a lost account
  costs is its next term's invoices, which are never issued. Cash in the
  game shows nothing of it: the account's status, the MRR and an
  `account_renews` or `mrr_at_least` objective do. Put the renewal well
  inside the game, after the events that should weigh on it.

The game runs from `start` up to, not including, `end`: a game that
ends at 00:00 on a 1st ends before that day's billing. The template
ends on 12 April, so its last billing day, 1 April, falls inside the
game and after its day crash. The validator warns when a felt event
fires after the game's last 1st, or when the game has none
(`felt_event_after_last_billing`), whatever the billing model: hosting
and `first_of_month` expenses are still billed on the 1st. In a scenario
whose segments all bill by `anniversary` or by contract, the warning may
be understood rather than fixed: say so in `brief.md`.

## Cash timing

v0.3 moves cash every day, not only on the 1st (master spec v0.3
section 9). Work the month out day by day before writing `economy`:

- **The daily batch,** at 00:00 UTC, books in this order: the 1st's
  billing as in v0.1 (`monthly_calendar` revenue, hosting, the
  `first_of_month` expense lines); `anniversary` revenue due that day;
  invoice payments received; the `last_working_day` expense lines due
  that day. The cash checks run once after the batch, so **bankruptcy
  can happen on any day**. The first batch is the first 00:00 UTC
  strictly after `start`: what falls due at `start` is settled in
  `starting_cash`.
- **`anniversary` revenue** arrives through the month. The customers
  present at `start` are spread over billing days 1 to 28 (customer `k`
  of `N` on day `1 + floor(k × 28 / N)`); a sign-up pays at the next
  batch and keeps that day. With `period: year`, each pays a year up
  front (`annual_price`, 12 × the monthly price unless set): cash early,
  revenue counted in MRR at a twelfth.
- **Contract invoices** are owed, not cash: an invoice is issued at the
  start of each period of the term (annual, quarterly, monthly) and paid
  `payment_terms_days` later, at that day's batch. Until then it is a
  receivable: the player sees it, the bank does not. An account worth
  36,000.00 a year, invoiced quarterly at net 60, brings 9,000.00 two
  months after each quarter starts; an account added by an offer starts
  its term at the next 00:00 UTC, so its first payment comes 60 days
  after the acceptance, while its users load the server from the first
  day.
- **Payroll** is a recurring expense with `due: last_working_day`: paid
  on the month's last Monday to Friday, at that day's batch. Hosting
  stays on the 1st. A salary paid at the month's end while anniversary
  revenue trickles in and invoices wait on their terms is how a company
  with a profitable month runs out of cash in the middle of it.
- **The reference P&L** keeps its table; add a line per contract
  (`contract_value / 12`) and the payroll, and work the lowest balance
  of the first month: starting cash, plus each batch's revenue, minus
  each due expense, day by day. The example: 3,000.00 at the start,
  1,960.00 a month from the bakeries spread over the month, 2,500.00 of
  salary on 31 March, the firms' quarterly invoices on their dates; the
  runway at zero customers is 1.2 months.
- **A scenario about receivables versus cash** gives the player a deal
  whose revenue comes late (net 60, quarterly) and whose costs come
  first (more hosting for its users, payroll): set `starting_cash` so
  that the deal's first two months are tight, and check the accept run's
  lowest balance in the validation report.

## Segments and time zones

v0.3 accepts 1 to 8 segments on one server and one database: a line
from every segment to the server, one from the server to the database.
Each segment has its own `utc_offset` and activity table, so the server
is busy at different UTC hours for each. The example's bakeries (UTC+1)
work 07:00 to 17:00 UTC, its firms (UTC−8) 16:00 to 02:00 UTC: a crash
at 22:00 UTC is the firms' afternoon and the bakeries' night. One event
is then felt by one segment and unnoticed by the other; the validator
judges felt or unnoticed on every segment together.

- Capacity adds the segments active in the same hour: work out the
  busiest UTC hour, not each segment's own peak.
- A segment may start `active: false`: it exists in the file, generates
  nothing and is out of the player's view until an offer's
  `activate_segment` brings it in. The validator warns when no accept
  run activates it (`segment_never_active`).

## A heavy journey

A segment whose model is `journey_mix` uses the service through several
journeys, each with its own rate, CPU, Apdex threshold, timeout and
weight. Every journey meets the others in the same boxes: work out the
load per journey (`requests_per_customer_per_second × cpu_ms × calls`)
and add them. In the example, per active bakery, browsing costs
0.4 × 20 = 8 ms of server CPU a second and the export 0.005 × 400 =
2 ms: the export is a fifth of the server's load from one request in
eighty, and a backlog of exports makes the cheap requests wait behind
them. The weight says how much each journey matters to the customer
(the example's export: 3), whatever its share of requests: a slow
export with a fast browse is still a bad minute. The validation report
gives each journey's figures per segment.

## Memory, word of mouth and reputation

v0.1's customers feel each minute. v0.3's full model remembers:

- **`peak_end`** satisfaction adds a fading worst episode
  (`worst_weight` 0.3, halving every `worst_half_life` 7d) and
  grievances past a `patience` of 2 incidents (each costing
  `grievance_penalty` 0.1, halving every 30d). One bad hour costs more
  than the average says, and the fifth short outage of a month more than
  the first.
- **`remembered_hazard`** churn and **`bass`** acquisition read the
  remembered satisfaction; with `peak_end` and only v0.1's churn and
  acquisition models, the memories change nothing but the signals (the
  validator warns: `peak_end_with_simplest_models`).
- **`bass`** brings prospects by word of mouth while the remembered
  satisfaction is above one half and turns them away for good below it;
  a social spike dents the company's reputation, which scales how many
  come. `market_size` is required: a few times the initial customers.

Tune it on the author path: `<segment>.remembered`, `<segment>.worst`,
`<segment>.grievances` and `reputation` are omniscient observables.

## Signals

With `signals: {model: delayed_signals}` (a contract segment's default),
customers make bad service heard, late. Per minute of fully bad service
while fully active, a segment of `n` customers (users, for a contract)
writes `n × tickets_per_hour / 60` tickets, arriving `ticket_delay`
later, and posts `n × mentions_per_hour / 60` mentions, `social_delay`
later; the baseline adds `n × baseline_mentions_per_hour / 60` whatever
the service. The player sees `<segment>.tickets` and `social` (the
last 60 minutes) and may set alert rules on them.

- The example's bakeries (40, the model's defaults): 20 tickets an hour
  of full outage, half an hour late; 4 mentions an hour, 5 minutes late.
  Its firms (260 users, the contract kind's defaults): 13 tickets an
  hour, 10 minutes late, no mentions.
- A `social_spike` needs at least 3 mentions in 15 minutes and three
  times the baseline: 40 customers fully down for 15 minutes post one.
  A spike needs a larger segment, a higher `mentions_per_hour`, or a
  longer outage.
- Refunds (`refund_share` of the customers lost unhappy, after
  `refund_delay`, one month's price each) are self-serve only.
- A scenario whose lesson is "tickets are the only signal" makes the
  tickets arrive well before customers leave and sets the objectives so
  that acting on the first tickets wins. The validator warns when a felt
  event raises no ticket and no mention (`felt_event_unheard`).

## Contracts and the renewal draw

A contract account never leaves during its term. At its renewal it
renews with a probability that rises with its remembered satisfaction
over the term and at its end (`logistic_renewal`: about 0.86 at 0.85,
0.45 at 0.70, 0.05 at 0.50, with `renew_base` 0.95), drawn once from the
account's own random stream. The player's service changes the odds, not
the draw: the same seed draws the same number, and the validation
report gives each renewal's drawn value and probability in the healthy
and idle runs.

- Place the renewal in the game's second half, after the events that
  should weigh on it, and give it an `account_renews` objective when it
  is the stake. The example's Ledger Lane renews on 12 April; the idle
  run loses it, the line that restarts the server in time keeps it.
- `renewal_upcoming` gives the account manager's outlook `notice_ahead`
  (30d) before: the player's one hint.
- The validator warns when an account does not renew in the healthy run
  (`account_not_renewed_in_healthy_run`): a renewal lost with nothing
  going wrong teaches nothing. Lower `renew_base` only for a market
  where accounts leave for budgets and mergers, and say so.

## Marketing pushes

A `marketing_push` is a flash crowd: `prospects` arrive evenly over
`duration`, each visiting for `visit_length` at full activity on the
segment's journeys, whatever the hour. Visitors at a time are about
`prospects / duration × visit_length`: the example's 1,200 over 3 hours
with 10-minute visits is about 70 at a time, more than the 40 bakeries,
on a server sized for the bakeries.

- Each minute's arrivals sign up at `conversion × q`, `q` rising from 0
  at `min_apdex` to 1 at the segment's `adequacy`: a launch on a
  saturated server wins nobody. **Those won are customers at once,** and
  their own traffic adds to the crowd's for the rest of the push: size
  the push with them. On the author path the example's push, on vm-1,
  won 2 and lost 3 unhappy; on vm-2, won 25 and lost none.
- `announce: ahead` with `ahead` (2d) lets the player prepare; `none`
  makes the crowd a surprise met through load and sign-ups.
- The validator warns when a push converts nobody in the idle run
  (`push_converts_nobody`); a push started by an offer is not judged.

## Offers

An `opportunity` event opens an offer: terms in words, requirements in
words, effects applied in order on acceptance, and `answer_within`.
List `accept_offer` and `decline_offer` in `availability.actions`.

- Opening an offer drops a live game's speed to x1 once, and wakes the
  player's wait. Its deadline is game time: `answer_within` 1d to 3d
  gives a player time at x1 to read, check and decide; at x10,000 a
  day passes in under ten seconds.
- The requirements are words: bind them with an `add_objective` effect
  (an `account_renews`, a `customer_count` or `mrr_at_least` with
  `on: "+30d"`), or nothing holds the player to them.
- A deal's cost is what it loads and what it delays: an account's users
  add to the server's load from the next 00:00 UTC, its invoices pay
  `payment_terms_days` later ("Cash timing").
- The validator plays an accept run (the idle run with the offer
  accepted when it opens) and reports its outcome beside the idle run's;
  it warns when the accept run is lost while the idle run is not
  (`offer_accept_run_lost`). That is right for a trap offer, and wrong
  for one meant to be taken: say which in `gm_notes`.

## Tuning on the author path

The validation report gives the idle and healthy runs. To see how a
player's choices play out, step a game on the author path, in the
omniscient view, and read its replay stream. Keep the saves in a
scratch directory outside the repository; record what you learn in
`brief.md`'s design notes.

```
archgm author new scenarios/<id>/scenario.yaml --save <dir>/game.json
archgm author state <dir>/game.json --view omniscient
archgm author run <dir>/game.json --until app.cpu=nodata --view omniscient
archgm author act <dir>/game.json restart app
archgm author run <dir>/game.json --until for=2h --until 'florists.satisfaction<0.9' --view omniscient
archgm author advance <dir>/game.json 1d
archgm author history <dir>/game.json app.cpu --from 2027-03-17T13:40:00Z --to 2027-03-17T14:00:00Z
archgm author notices <dir>/game.json --since <tick>
archgm author ledger <dir>/game.json
archgm author run <dir>/game.json --until month-end
archgm author result <dir>/game.json --view omniscient
archgm replay <dir>/game.json --verify
archgm replay <dir>/game.json --events
archgm replay <dir>/game.json --stream <dir>/game.ndjson --cadence 1h --view omniscient
```

- `author state --view omniscient` shows each event's drawn time, each
  box's state, and every observable: `<segment>.satisfaction`,
  `journey.apdex`, `<box>.utilisation`, `<box>.response` and the rest.
  The player view, the default, shows what the player could know.
- `author run` stops after the first tick at which any `--until`
  condition holds, or at the game's end: `time=<instant>`, `for=<duration>`,
  `day-end`, `month-end`, `notice>=warning`, `alert`, a metric threshold
  (`app.cpu>80`), a metric gap (`app.cpu=nodata`), `customers<9`,
  `cash<100.00`, or with `--view omniscient` any observable
  (`journey.apdex<0.85`). A condition that already holds stops the run
  at the next check.
- `author act` and `author alert` act as a player would at the save's
  tick: play the line a good player takes (an alert rule on
  `app.cpu=nodata`, a restart when it fires) and the line a careless one
  takes, and check that the first wins and the second loses.
- `replay --stream` writes the game as NDJSON: one `frame` per
  `--cadence` of game time with each observable's min, max, mean and
  last over the span, plus every `notice`, `action`, `alert`, `ledger`
  message and the `end`. Read it to see when satisfaction fell, how far,
  and when customers left.
- Each command loads the save, does one thing and writes it back, so the
  same sequence of commands always gives the same game.
