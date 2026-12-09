# Tuning notes

Worked notes for setting a scenario's numbers, for any scenario. The
figures in the examples are the template scenario's (`template.yaml`)
with the customer model at its defaults; the formulas are the engine's
(master spec sections 7 to 9). Every figure here is an estimate to aim
with: the validation report and the author path give the real ones, and
they decide.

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

## Ending on or after a 1st

Customers pay in advance, on the 1st: a customer lost after the game's
last billing day costs no cash within the game, only MRR (which the
result still shows). So either end the scenario after a 1st that follows
its felt events, or place those events early enough that a billing day
falls after them.

The game runs from `start` up to, not including, `end`: a game that
ends at 00:00 on a 1st ends before that day's billing. The template
ends on 12 April, so its last billing day, 1 April, falls inside the
game and after its day crash. The validator warns when a felt event
fires after the game's last billing day, or when the game has none
(`felt_event_after_last_billing`).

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
