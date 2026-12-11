# first-server

## The brief, as given

> Write the first arch_gm scenario. A small software business: ten paying
> customers, all small businesses in one time zone, using the service in
> office hours on weekdays. One server, one database, on a cloud provider.
> The player has a modest cash cushion and a healthy margin. Over about six
> weeks, two crashes of the server happen: one at night, which no customer
> notices, and one during business hours, which customers notice unless the
> player reacts. The player can restart a box and resize it, and set alert
> rules on the free basic metrics. The player wins by surviving to the end
> with at least eight customers. The lesson: crashes happen; only those
> customers perceive count; a crash nobody fixes costs customers, and
> customers are the cash; an alert on missing metrics is what lets you play
> fast and still react in time.

## Design notes

### The lesson

Crashes happen, and only the ones customers perceive count. A crash
nobody fixes costs customers, and customers are the cash. An alert rule
on no data from the app server is what lets you play fast and still react
in time.

### The business

Atelier Planning, a scheduling and invoicing service for ten small
architecture practices around Lyon, EUR 39 a month each, used in office
hours on weekdays (UTC+01:00, fixed; the game ends on 22 March, before
the change to summer time on 28 March). One app server (`vm-1`, 1 vCPU,
EUR 15) in front of one managed database (`db-1`, EUR 25).

- **Activity:** 0.3 at 08:00 and 17:00 local, 1 from 09:00 to 12:00 and
  13:00 to 17:00, 0.6 over lunch, 0 at night and at weekends.
- **Journey:** the catalogue's typical values (0.5 requests per second per
  active customer, 40 ms on the server, 3 × 4 ms on the database,
  `apdex_t` 500 ms, timeout 30 s). The validator measures a healthy mean
  response time of 63 ms, so `apdex_t` is about eight times it.
- **Capacity:** about 20% of `vm-1` at the peak with 10 customers, 22% at
  most in the idle run. The scenario is not about capacity.
- **Customer model:** `asymmetric_stock` and `linear_hazard` at their
  defaults; `steady_rate` at 2 sign-ups a month: a little word of mouth,
  so that the customers not won show in the result, and enough buffer
  that base churn alone never loses the game (the healthy run ends with
  13).

### The events

| Event | When | Recovery | Declared | What it teaches | What a good player does |
|---|---|---|---|---|---|
| `night-crash` | Thu 11 Feb, 02:30 local (01:30Z) | auto, 40 min | unnoticed | Crashes happen; at night, nobody active, nobody notices | Nothing is needed; the no-data alert fires, a restart or waiting both pass |
| `day-crash` | Wed 24 Feb, window 09:00 to 15:00 local (seed 20270208 draws 12:12 local) | manual | felt | A crash in business hours stays down until someone acts, and costs customers | Hears of it from the no-data alert within a minute and restarts |

The night crash is also the player's rehearsal: a player with the no-data
alert is woken by it, sees the gap in `app.cpu` and `app.mem`, and sees
that no customer left. A player without it may see only a gap in the
history, if they look.

### The objectives

`survive`, and `customer_count` at least 8 on 22 March (the end): a
floor, 8 of the segment's 10 practices at the start, which the briefing
words "keep at least eight of your ten practices".

### Reference P&L (one month at the start)

| Line | Amount |
|---|---|
| Revenue: 10 × 39.00 | 390.00 |
| Hosting: 15.00 + 25.00 | 40.00 |
| Recurring expenses (domain, e-mail, accounting) | 30.00 |
| Margin | 320.00 |
| Starting cash | 600.00 |
| Runway at zero customers: 600.00 / 70.00 | 8.6 months |

A modest cushion and a healthy margin, as the brief asks. The one billing
day in the game, 1 March, falls five days after the day crash: the
customers lost by then are missing from its revenue (429.00 in the good
line, 390.00 an hour late, 351.00 two or three hours late, in the
lagging-indicator line and in the idle run). Most of the idle run's
losses come after 1 March: within the game they show in the MRR, not yet
in the cash.

### Lines of play checked on the author path

All with the scenario as handed over; the day crash at 11:12:04Z (12:12
local).

| Line | What the player does | End |
|---|---|---|
| Healthy run (validator) | no event, no action | won, 13 customers |
| Good | alert rule `app.cpu=nodata` at the start; restart on each firing (02:31 local at night, 12:14 local by day) | **won**, 13 customers, no customer lost to the service; 1 March revenue 429.00 |
| Late by 1 h | no alert; restart at 13:12 local | **won**, 11 customers (1 lost unhappy) |
| Late by 2 h | no alert; restart at 14:12 local | **won** narrowly, 8 customers (3 lost unhappy) |
| Late by 3 h | no alert; restart at 15:12 local | **lost**, 7 customers (4 lost unhappy) |
| Lagging indicator | alert rule `customers<10` only; restart when it fires, Thu 25 Feb 17:59 local | **lost**, 6 customers; 1 March revenue 351.00 |
| Idle run (validator) | nothing | **lost**, 2 customers |

So a player has about two hours of business time to restart the server.
At x1 or x10 a player watching the metrics can see the blank cpu and mem
in time; at x1000 or more, two hours pass in seconds or less, and only an
alert rule on no data stops the clock in time. An alert rule on the
customer count fires only the next day, when customers have already left
(a lagging indicator), and loses.

Resizing the app server instead of restarting it also brings the box
back (it boots at the new size), at EUR 15 a month more; that line was
not played on the author path.

### Warnings, accepted

- `resize_pointless`: the server never passes 22% CPU. The brief gives
  the player the resize action so that they meet it; the lesson is not
  capacity, and resizing is a costlier way to bring a crashed box back.
- `runway_longer_than_game`: 8.6 months of runway at zero customers
  against a 1.4-month game, so bankruptcy cannot happen. The brief asks
  for a modest cushion and a healthy margin, and the lesson is customers;
  the cash shows the cost as the revenue missing on 1 March, and in the
  MRR the result reports.

### Observed on the author path, for the owner

The tick-0 fire of an `app.cpu=nodata` rule is ruled: no data waits for the first minute's end (spec D166).

## v0.4 rewording (player character)

From [the game master's brief G7](../../specs/versions/v0.4/gm-brief-player-character.md),
Part A1 (audit row A8; rule OW2, OW5 of `specs/player-character.md` §6).
The briefing's objective "have at least eight customers then" read as a
target to reach; the objective is a floor on customers the player
already has, so it now reads "keep at least eight of your ten
practices", in the player's verb. Only that sentence changed: the
objectives' YAML (`customer_count` `at_least: 8`) and everything else
are as before, and the scenario plays as before (the validation's runs
are unchanged but for the scenario's hash).
