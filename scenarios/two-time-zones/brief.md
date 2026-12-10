# two-time-zones

## The brief, as given

> MS §13, scenario 1, "Two time zones and a renewal":
> A self-serve segment in Europe and a contract segment of three accounts
> in another time zone; a night-time crash for one is office hours for the
> other; tickets are the only signal; one account's renewal falls inside
> the game. Teaches: segments, active hours, contracts deciding late,
> signals.
>
> (So: the player sees no alerting telemetry that would reveal the outage
> directly unless they set rules on it, and the outage that matters
> arrives during Europe's night, which is the contract accounts' working
> day; the self-serve side barely notices, the contract accounts do, and
> the player hears of it through `<segment>.tickets` with its delay. The
> renewal draw, late in the game, decides on the whole term and how it
> ended.)

## Design notes

### The lesson

One server serves every time zone its customers work in: Europe's night
is Sydney's working day. An outage nobody in Europe sees is an outage for
the contract accounts; they say so only through support tickets, never
cancel mid-term, and decide weeks later, at their renewal, on how the
term went and how it ended.

### The business

Dispatchly, a job-scheduling service for field technicians. One app
server (`vm-1`, 1 vCPU, EUR 15) in front of one managed database (`db-1`,
EUR 25). Only `restart` is available: the lesson is not capacity.

| Segment | Kind | Who | Local time | Active (UTC, weekdays) |
|---|---|---|---|---|
| `europe` | self-serve | 50 plumbing and electrical firms, EUR 35 a month, billed on the 1st | UTC+01:00 (CET; the game ends before 28 March) | 07:00 to 18:00 |
| `sydney` | contract | 3 facilities-management companies, 300 users | UTC+11:00 (AEDT; ends 4 April, after the game) | 21:00 to 08:00 (the day before, in UTC) |

The two segments are never active in the same hour, and on weekdays the
server has no quiet hour: whenever Europe sleeps, Sydney works.

| Account | Users | Contract value | Invoicing | Renewal |
|---|---|---|---|---|
| Harbourside Facilities | 140 | 16,800.00 a year | annual, net 30 | **3 March 2027, inside the game** |
| Coastline Property Services | 90 | 10,800.00 a year | quarterly, net 30 | 1 July 2027 |
| Southern Cross Maintenance | 70 | 8,400.00 a year | quarterly, net 45 | 1 October 2027 |

- **Activity:** the same office-hours table for both, on each one's local
  time: 0.3 at 08:00 and 18:00, full 09:00 to 18:00, 0.8 over lunch, 0 at
  night and at weekends.
- **Journeys:** one `request_response` each, 30 ms on the server and
  2 × 3 ms on the database, `apdex_t` 300 ms, timeout 10 s; Europe 0.2
  requests per second per firm, Sydney 0.04 per user. The validator
  measures healthy mean response times of 49 ms (Europe) and 52 ms
  (Sydney): `apdex_t` is about six times them.
- **Capacity:** at most 30% of `vm-1` at Europe's peak, 36% at Sydney's
  (`app.cpu` peaks at 36 on the author path).
- **Customer model:** the kinds' defaults. Europe: `asymmetric_stock`,
  `linear_hazard`, `steady_rate` at 2 sign-ups a month; `delayed_signals`
  at its defaults, so that the firms write tickets too and tickets are
  every segment's signal. Sydney: the contract kind's defaults
  (`peak_end`, `contract_invoice`, `logistic_renewal`, `delayed_signals`
  with 0.05 tickets per user-hour, 10 minutes late, no mentions).

### The event

| Event | When | Recovery | Declared | What it teaches | What a good player does |
|---|---|---|---|---|---|
| `sydney-morning` | window Mon 22 Feb 22:00Z to Tue 23 Feb 01:00Z (Tue 09:00 to 12:00 in Sydney, Mon 23:00 to Tue 02:00 in Europe); seed 20270204 draws 23:42:26Z, 10:42 in Sydney, 00:42 in Europe | auto, after 5 h (04:00 to 07:00 in Europe, before the firms' day) | felt (by Sydney only) | Europe's night is someone's working day; contract customers complain through tickets and decide at renewal | Hears of it from an alert rule (no data from the app server, or Sydney's tickets) and restarts the server |

Europe feels nothing in any line: 0 bad-service customer-minutes in the
idle run. Sydney's 300 users write their first ticket 12 minutes after
the crash, then about 15 an hour; the `support_tickets` notice comes then
and once an hour after. No customer cancels, and nothing in the cash
moves: the provider brings the box back before Europe wakes, and a
player who reads only Europe's customers or the ledger sees a quiet
night. Harbourside renews eight days later, its worst episode still
fresh.

The account manager's outlook comes at the start (the renewal is within
30 days of it) and says on track: there is no second hint after the
crash. That is the lesson's sting, contracts deciding late; the outlook
is a reading at one moment, not a forecast.

An earlier draft had a rehearsal crash at the weekend (Saturday 02:00Z,
nobody active in either time zone), declared unnoticed. The validator
judged it felt by an artefact (see "For the owner" below), so it was
removed: the scenario has one event and one lesson.

### The objectives

`survive`, and `account_renews` for Harbourside (judged at its renewal,
3 March). A lost Harbourside fails the objective and ends the game that
tick.

### Reference P&L (one month at the start)

| Line | Amount |
|---|---|
| Subscription revenue: 50 × 35.00 | 1,750.00 |
| Contracts, as MRR: (16,800 + 10,800 + 8,400) / 12 | 3,000.00 |
| Hosting: 15.00 + 25.00 | 40.00 |
| Recurring expenses (domain, e-mail, accounting, support desk) | 90.00 |
| Margin (MRR basis) | 4,620.00 |
| Starting cash | 4,000.00 |
| Runway at zero customers: 4,000.00 / 130.00 | 30.8 months |

Cash in the game: Southern Cross's January invoice (2,100.00, net 45)
is paid on 15 February; 1 March brings Europe's subscriptions (1,785.00
for 51 firms on the author path) less hosting and expenses; Harbourside's
next annual invoice, 16,800.00, would be issued at its renewal and paid
after the game. Cash ends at 7,755.00 in every line played, won or lost.

### What the outage costs

| Line | Customers lost | Cash | What it costs |
|---|---|---|---|
| Restarted at once or within 45 minutes | none | 7,755.00 at the end | nothing: Harbourside renews |
| Restarted after an hour or more, or left alone | none mid-term; Harbourside lost at renewal | 7,755.00 at the end, the same | Harbourside's next term: 16,800.00 of invoices never issued, MRR down 1,400.00 (4,750.00 to 3,350.00), and the game (the idle run's Sydney MRR goes from 3,000.00 to 1,600.00) |

The outage costs no self-serve customer and no cash inside the game in
any line: its whole cost is the contract account, decided at renewal.

### Lines of play checked on the author path

All with the scenario as handed over: the crash at 23:42:26Z, the
renewal draw 0.680. The probability `p` is worked out from the replay
stream (`sydney.remembered`, hourly, over Sydney's active hours: half the
term's mean, half the value at the renewal); the script reproduces the
validator's idle-run figure (0.326 against 0.328).

| Line | What the player does | p at renewal | End |
|---|---|---|---|
| Healthy run (validator) | no event, no action | 0.938 | won, 53 customers |
| No-data alert | rule `app.cpu=nodata` from the start; restart when it fires (23:44Z, 2 minutes) | 0.895 | **won**, Harbourside renewed |
| Tickets alert | rule `sydney.tickets>=1` from the start; restart when it fires (23:55Z, 13 minutes) | 0.859 | **won**, Harbourside renewed |
| Restart at 30 minutes | restart at 00:12Z | 0.787 | **won** |
| Restart at 45 minutes | restart at 00:27Z | 0.716 | **won**, narrowly |
| Restart at 1 hour | restart at 00:42Z | 0.646 | **lost** at the renewal, 3 March |
| Restart at 2 hours | restart at 01:42Z | 0.477 | **lost** at the renewal |
| Idle run (validator) | nothing; the provider brings it back at 04:42Z | 0.328 | **lost** at the renewal |

So the player has about 50 minutes of Sydney's morning. At x1 or x10 a
player watching `app.cpu` or the notices can act in time; faster, only an
alert rule stops the clock. A rule on Europe's tickets never fires (no
firm is active during the outage), and a rule on the customer count
fires only on Europe's ordinary churn (one firm left for other reasons
on 10 February): a contract account does not leave mid-term, so the
count says nothing of Sydney until the renewal.

**The seed.** Seeds 20270201 to 20270212 were tried for their renewal
draw (from 0.047 to 0.92); 20270204 gives 0.680, between what a timely
restart gives (0.86 to 0.90) and what an hour's delay gives (0.65). A
draw above 0.938 would lose the healthy run; one below 0.328 would win
the idle run.

### Warnings, accepted

- `runway_longer_than_game`: 30.8 months of runway at zero customers
  against a 1.1-month game; bankruptcy cannot happen. The lesson is the
  contract, whose loss costs next term's invoices, never issued inside
  the game; the stake is the `account_renews` objective, as tuning.md
  says for a contract scenario.

### For the owner

- **Validator artefact at a game that ends on a renewal.** When the idle
  run is lost at a renewal (the account is lost in the queue phase of a
  tick at a minute boundary), the ablation in `internal/validate/ablation.go`
  compares the ablation run's customers at the last tick with the idle
  run's customers recorded at the last minute's end, which predates the
  loss. The draft's weekend crash (nobody active anywhere, satisfaction
  difference exactly 0) was therefore judged felt, "-1 customers lost",
  and refused as `unnoticed_event_felt`; and `sydney-morning` reports
  "0 customer(s) lost" where its absence keeps Harbourside (+1 expected).
  The comment there assumes customers move only at a minute's end, which
  renewals do not. Not fixed here (scenario files only); the unnoticed
  event was dropped instead. Since fixed (ISS-002): both runs are
  compared at the same tick, and `sydney-morning` reports 1 customer
  lost.
- The healthy run's top-level "lowest active Apdex" and "mean response
  time" print "none (no active minute)" / "none (no traffic)" in a
  scenario with two segments, while the per-segment lines have values;
  `example-v03.yaml` shows the same. Since settled (ISS-003): the text
  report prints "none (see each segment below)" there; the JSON keeps
  the nulls.
