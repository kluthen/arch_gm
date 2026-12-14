# launch-week

## The brief, as given

> Launch week (MS v0.3 §13, scenario 2). A self-serve segment with a
> cheap journey and a heavy export journey; a marketing push (announced
> ahead) that is a flash crowd on a server sized for normal days; `bass`
> acquisition. Teaches: the traffic mix, flash crowds, conversion by
> service quality, word of mouth.
>
> (So: on normal days the server copes, though the rare heavy export
> makes most of the load and makes cheap requests wait; the push,
> announced ahead so a player who reads it can prepare, brings prospects
> and load; a player who sizes up in time converts the crowd and grows by
> word of mouth; one who does not loses the crowd and the reputation.)

## Design notes

### The lesson

A marketing push is a flash crowd on a server sized for normal days.
Prospects sign up only if the service holds while they try it, and the
customers the push wins load the server from then on: size up before the
crowd, and stay sized for the customers it brings.

### The business

Stockroom, a stock-keeping service for independent UK shops, GBP 29 a
month each, 50 shops at the start, billed on each shop's own date
(`anniversary`). UTC+00:00 throughout (the game ends on 15 March, before
British Summer Time on 28 March). One app server (`vm-1`, 1 vCPU,
GBP 15) in front of one managed database (`db-1`, GBP 25). The app server
may be resized to `vm-2` (GBP 30) or `vm-4` (GBP 60); the database
cannot be resized: the lesson is the server's capacity, and `db-1` stays
under 40% busy even in the push.

- **Activity:** shop hours: 0.3 at 08:00, 1 from 09:00 to 17:00 with 0.8
  at 12:00, 0.6 at 17:00, 0.3 at 18:00; at weekends 0.3 from 09:00 to
  17:00.
- **The traffic mix** (`journey_mix`): per active shop, *Check stock*
  0.3 requests a second, 15 ms on the server, 2 × 2 ms on the database,
  `apdex_t` 400 ms, weight 1; *Stock report export* 0.01 a second
  (one in 31 requests), 600 ms on the server, 2 × 50 ms on the database,
  `apdex_t` 5 s, timeout 60 s, weight 2. Server CPU per active shop:
  4.5 ms/s of stock checks and 6 ms/s of exports, so the rare export is
  57% of the server's load, and stock checks wait behind exports in the
  one queue. 50 shops at the peak use 52% of `vm-1` (the validator's
  healthy mean response time is 74 ms; lowest active Apdex 0.999). About
  95 active shops saturate `vm-1`, 190 `vm-2`.
- **Customer model:** v0.3's at its defaults: `peak_end`,
  `remembered_hazard`, `bass` (`market_size` 1,000, required: twenty
  times the starting shops), `delayed_signals` (tickets, mentions,
  refunds of half the shops lost unhappy).

### The event

| Event | When | Declared | What it teaches | What a good player does |
|---|---|---|---|---|
| `launch` | `marketing_push`, Wed 17 Feb 08:00 to 20:00 UTC; announced Mon 15 Feb 08:00 (`ahead` 2d) | felt | A push is a flash crowd: 3,600 prospects over 12 hours with 10-minute visits, about 50 visitors at a time, each loading the server like an active shop. On `vm-1` with 50 shops it saturates from 09:00 (utilisation 110%, check Apdex 0.04); on `vm-2` it peaks at 74%. Conversion 0.015 when the service holds: about 54 shops. | Reads the announcement and resizes the app server to `vm-2` before 09:00 on the 17th (best at night: a resize is a minute of downtime), and keeps it there afterwards |

The briefing says only that marketing launches Stockroom nationally this
quarter and aims at 75 shops by 15 March, theirs as a target, with the
service the shops try the player's; it gives no date. The push itself is
announced in game, two days ahead.

### The objectives

- `survive` until 15 March (the end).
- `push_prospects_lost_at_most` 5 over `launch`: the player's part in
  marketing's launch, the prospects the push would have converted but
  did not, for poor service (each minute's arrivals × conversion ×
  (1 − q), summed and rounded down). With the service holding the push
  converts about 54 (3,600 × 0.015); 5 is about a tenth of that. Judged
  from the push's start to its end: failed, and the game lost, as soon
  as the sixth prospect goes unwon.
- `customers_lost_at_most` 15, shops lost unhappy over the whole game:
  the lesson's second half, "stay sized for the customers it brings".
  The shops the push wins are about 105 at the peak, past `vm-1`'s
  capacity on every working day; a player who sizes back down loses
  them unhappy. A customer count could not catch that line (it still
  ends above the 50 at the start).

Marketing's 75 shops is not an objective: the player owns the service
the visitors meet, not how many marketing brings (rule OW, v0.4).

### Reference P&L (one month at the start)

| Line | Amount |
|---|---|
| Revenue: 50 × 29.00 | 1,450.00 |
| Hosting: 15.00 + 25.00 | 40.00 |
| Recurring expenses (domain, e-mail, accounting) | 60.00 |
| Margin | 1,350.00 |
| Starting cash | 2,000.00 |
| Runway at zero customers: 2,000.00 / 100.00 | 20.0 months |

Resizing to `vm-2` adds GBP 15 a month, against GBP 29 a month per shop
won: the push pays for the larger server with its first shop.

### Lines of play checked on the author path

All with the scenario as handed over (seed 20270201, `at_most` 5,
`count` 15), re-checked for v0.4's objectives. Each line was stepped with
`archgm author` (`run --until time=…`, `act resize`, `alert set`,
`advance` to the end, `result --json --view omniscient`), twice: once
with the scenario as handed over, for the outcome; once with a scratch
copy whose two bounds were set out of reach, for the full counts of a
line the objectives end early. "Prospects not won" is the segment's
`not_won` (unrounded; the objective counts it rounded down).

| Line | What the player does | Prospects not won | Shops lost unhappy | End |
|---|---|---|---|---|
| Healthy run (validator) | no event, no action | none (no push) | 0 | **won** (see below), 53 customers |
| Good, at night | resize app to `vm-2` Tue 16 Feb 22:00 | 0 | 0 | **won**, 106 customers (60 won, 54 by the push), cash 5,779.53, MRR 3,074.00 |
| Good, on the announcement | resize to `vm-2` Mon 15 Feb 08:01 | 0 | 0 | **won**, 106 customers, cash 5,778.68 (15 bad-service customer-minutes from the resize's minute of downtime at 08:01) |
| Alert | alert rule `app.cpu>80` at the start, resize to `vm-2` when it fires (Wed 17 Feb 09:01) | 0.2 (0) | 0 | **won**, 106 customers, cash 5,779.77 |
| Reference solution | the whole-game case's actions: ten alert rules, resize to `vm-4` at the start | 0 | 0 | **won**, 106 customers, cash 5,741.00 (as recorded) |
| Late by 35 min | resize at 09:35 on the push day (just after the first tickets) | 2.7 (2) | 11 | **won**, 92 customers, cash 5,402.79 |
| Late by 45 min | resize at 09:45 | 3.5 (3) | 14 | **won**, 89 customers |
| Late by 50 min | resize at 09:50 | 3.9 (3) | 16 | **lost** by the shops lost, on Wed 24 Feb |
| Late by 1 h 40 | resize at 10:40 | 7.7 (7) | 24 | **lost** at 10:20 on the push day, the sixth prospect gone unwon, before the resize; with the bounds out of reach it would end with 74 customers |
| Sized down after the push | resize to `vm-2` Tue 16 Feb 22:00, back to `vm-1` Wed 17 Feb 22:00 | 0.5 (0) | 53 | **lost** by the shops lost, at the sixteenth on Fri 19 Feb 15:17; with no bound, 53 customers, three social spikes, reputation down to 0.8 |
| Idle run (validator) | nothing | 36.3 (36) | 24 | **lost** at 10:20 on the push day, by the push objective |

The counts of a line lost early (1 h 40 late, sized down, idle) are
those of the full game, measured with the bounds out of reach. The
bounds sit inside the measured gaps: `at_most` 5 between the 2 of the
line 35 minutes late and the 7 of the line 1 h 40 late (any value from
2 to 6 gives the same outcomes); `count` 15 between the 11 of the line
35 minutes late and the 24 of the line 1 h 40 late and the 53 of the
line sized back down (any value from 11 to 23 gives the brief's table;
15 also keeps the line 45 minutes late a win).

So the player has the two days of the announcement, and in practice
until about 09:45 on the push day, to resize. A player who misses the
announcement but has an alert rule on high cpu still wins. A player who
reads the push as a one-day affair and sizes back down loses on the
shops lost: the shops the push won are 105 at the peak, past `vm-1`'s
capacity every working day.

### What the push costs when the server does not hold (for the calibration record)

Against the good line (106 customers, cash 5,779.53 at the end):

- **Idle (`vm-1` through the push):** about 9 hours of saturation in
  the shops' working day. 36 prospects not won (the push's conversion
  share met with Apdex under `min_apdex`), 24 shops lost unhappy over the
  following days, 12 refunds (GBP 348). Ends with 46 customers instead of
  106 (60 fewer), MRR 1,334.00 instead of 3,074.00, cash 1,646.53 less.
- **35 minutes late:** 14 fewer customers, cash 376.74 less.
- **1 h 40 late:** 32 fewer customers, cash 753.72 less (measured with
  the bounds out of reach: as handed over the game is lost at 10:20).
- **Sized back down after the push:** every working day saturated until
  the end; 53 fewer customers, cash 864.07 less (most of the lost
  revenue falls after the end, in MRR: 1,537.00 against 3,074.00).
- **The resize's own minute of downtime** at 08:01 on a weekday: 15
  bad-service customer-minutes, no customer lost.

Saturation costs far more than its hours suggest: on a saturated server
remembered satisfaction falls from 0.99 to 0.31 within the first hour and
to 0.07 by the afternoon, and shops keep leaving for days after the
service is back.

Word of mouth (`bass` at its defaults) moves slowly in six weeks: 4 to 6
organic sign-ups in every line. Its weight shows in the not-won
prospects and, in the line sized back down, in the social spikes that
take the reputation to 0.8; a longer game would show it more.

### Warnings, accepted

- `runway_longer_than_game`: 20 months of runway at zero customers
  against a 1.4-month game, so bankruptcy cannot happen. The lesson is
  customers won and lost, not cash; the cost shows as the revenue and MRR
  the lost shops no longer bring.

- `heavy_hitter` (from v0.5, D511): `shops.report`, the stock report
  export, is 3.2% of `app`'s calls (one request in 31) and 57.1% of its
  processor use at its peak. That is the traffic mix the lesson is built
  on: a small, rare, heavy request makes most of the server's load and
  makes the cheap stock checks wait behind it in the one queue. The
  warning says what the scenario means; nothing to fix.

- The v0.3 warning `customer_count_above_start` is gone with the 75
  customers objective (v0.4, below).

### Not a warning, but noted

- **The healthy run is won**, with 53 customers and no shop lost
  unhappy: it has no push, so the push objective is met at its planned
  end with no prospect lost. In v0.3 it was lost by design, the
  75-customer objective being reachable only through the push. Its
  service is healthy (settle level 0.999, lowest active Apdex 0.999).
- **The idle run is lost at 10:20 on the push day**, when the sixth
  prospect goes unwon: there is no `push_objective_met_in_idle_run`.
- The validator's summary lines for the healthy run print "lowest active
  Apdex none (no active minute)" and "mean response time none (no
  traffic)" while the per-segment line gives 0.9992 and 0.074 s; reported
  to the owner as a likely reporting gap for `journey_mix` segments.
  Since settled (ISS-003): the text report prints "none (see each
  segment below)" there; the JSON keeps the nulls.

## v0.4 rewording (player character)

From [the game master's brief G7](../../specs/versions/v0.4/gm-brief-player-character.md),
Part A2 (audit row A9; spec D307, D404; rule OW3, OW4 of
`specs/player-character.md` §6). The player is the company's technical
co-founder: they own the service, not marketing's campaign. The
`customer_count` 75 objective put marketing's target to the player, a
figure above the start with no lever of theirs to reach it but the
service (the validator warned `customer_count_above_start`). Now:

- The briefing's last paragraph became two: marketing's launch and its
  75 shops named as theirs, the service the shops try as the player's;
  then the objectives. No date for the launch: the push's announcement
  stays the only time the player learns it.
- The objectives became `survive`, `push_prospects_lost_at_most` 5 over
  `launch`, and `customers_lost_at_most` 15 shops lost unhappy, tuned on
  the author path to the lines of play above (the boundary between the
  line 35 minutes late, won, and the line 1 h 40 late, lost, is the
  brief's).
- `gm_notes` follow the new objectives.

Lesson, event, timings, seed, sizes, customers, prices and economy are
unchanged. The healthy run now wins; the reference solution
(`testdata/wholegame/launch-week-solution`) still wins, replayed on the
author path with the same actions (106 customers, cash 5,741.00).
