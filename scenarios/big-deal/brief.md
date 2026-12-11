# big-deal

## The brief, as given

> MS §13, scenario 3, "The big deal": A small company offered a large
> account with quarterly invoices at net 60, while payroll falls on the
> last working day and hosting must grow for the new users; a tech offer
> of a discounted size. Teaches: offers as trade-offs, cash timing,
> receivables versus cash.
>
> (So: accepting the account is profitable on paper but the cash arrives
> late while payroll and the larger hosting are paid now; the player must
> see receivables versus cash and judge whether, and how, to take the
> deal and serve its load — the discounted size being one way to make it
> fit. Declining, accepting carelessly and accepting with care should end
> differently.)

## Design notes

### The lesson

Revenue is not cash. A deal that nearly triples the MRR can still bankrupt
a small company: its invoice is a receivable for 60 days, while the
payroll and the bigger hosting its users need are paid now. Taking the
deal well means serving its load from its first day and fitting its costs
into the cash you have until the money arrives.

### The business

Rosterly, staff rota and timesheet software for independent cafés and
shops in South Africa (UTC+02:00, no summer time, so the fixed offset
holds through the ten weeks).

- **Shops** (self-serve): 70 at $49 a month, anniversary billing (paying
  through the month, about $122 a day), working-day activity (1 from
  08:00 to 17:00 local, 0.8 at lunch, a little on Saturday mornings).
  Journey: 0.4 requests a second per active shop, 40 ms on the server,
  2 × 4 ms on the database, `apdex_t` 500 ms, timeout 30 s; the validator
  measures a healthy mean response time of 64 ms. Customer model: v0.1's
  (`asymmetric_stock`, `linear_hazard`) at its defaults, `steady_rate`
  at 3 sign-ups a month so that growth roughly offsets base churn
  (healthy run: 70 to 72).
- **Retail chains** (contract, `active: false`, no account at the start):
  opened by the deal. Store staff use it 06:00 to 19:00 local on
  weekdays and through the weekend at half strength. Journey: 0.05
  requests a second per active user, 60 ms on the server, 3 ms on the
  database. The kind's defaults for everything else (`peak_end`,
  `contract_invoice`, `logistic_renewal`, `delayed_signals`: 0.05 tickets
  per user per hour of bad service, 10 minutes late).
- **Capacity:** the shops alone use about 56% of `vm-2` (2 vCPUs) at their
  peak. Kestrel's 3,000 users add 3,000 × 0.05 × 60 ms = 9 vCPUs at their
  busiest hour: about 10 vCPUs in all, which saturates `vm-2`, `vm-4`
  and `vm-8` (126%) and fills `vm-16` to about 63%. The database
  (`db-2`) stays under 40% either way.
- **Sizes:** server `vm-2` $70, `vm-4` $140, `vm-8` $280, `vm-16` $640
  (on-demand), and `vm-16c` $320, the same 16 vCPUs and 32 GB, unlocked
  only by the tech offer; database `db-2` $120, `db-4` $240.

### The events

| Event | When | Answer within | Declared | What it teaches | What a good player does |
|---|---|---|---|---|---|
| `kestrel-deal` (business offer) | Wed 3 March, window 10:00 to 12:00 local (seed 20270303 draws 10:06) | 3 days | offered | A big account: $72,000 a year, $18,000 invoiced each quarter at net 60, 3,000 users from the next 00:00 UTC | Works out the cash to 3 May, then accepts and has the server on 16 vCPUs before the shops' first busy hour after the users arrive |
| `cloud-commit` (tech offer) | Wed 3 March, window 15:00 to 17:00 local (draws 15:02) | 7 days | offered | A committed-use discount: `vm-16c` at $320 instead of $640, $150 up front; a trade-off (cash now for less later), useless without the deal | Takes it with the deal, and resizes the server to `vm-16c` |

Neither offer is felt by customers (they are judged as `offered`). The
deal's offer text, brought by the player's co-founder for their
approval, gives Kestrel's IT team's estimate of 9 vCPUs at Kestrel's
peak, so the lesson is the cash, not guessing the load. The one-year
commitment is in the offer's words only; the game ends long before it
would bind (see "Requests").

### The objectives

`survive`; `customer_count` of shops at least 66 on 8 May (the end);
`mrr_at_least` $7,500 on 8 May. The MRR objective is out of reach
without the deal (the shops bring about $3,500), so declining is a
choice with a cost; the shops objective keeps the existing customers in
the deal's price, so accepting without serving the load is not a win.
The briefing words the shops objective as a floor, "keep at least 66 of
your 70 shops", and the MRR as the investors' figure, reached through a
deal the co-founder brings and the player approves.

### Reference P&L (one month at the start)

| Line | Without the deal | With the deal, `vm-16c` |
|---|---|---|
| Revenue: shops, 70 × 49.00 | 3,430.00 | 3,430.00 |
| Revenue: Kestrel, 72,000.00 / 12 | | 6,000.00 (invoiced, not cash) |
| Hosting: server + database | 70.00 + 120.00 | 320.00 + 120.00 |
| Recurring expenses: tools | 100.00 | 100.00 |
| Payroll (last working day) | 3,000.00 | 3,000.00 |
| Margin | 140.00 | 5,890.00 on paper |
| Starting cash | 450.00 | |
| Runway at zero customers: 450.00 / 3,290.00 | 0.1 months | |

Cash timing, day by day: the shops pay about $122 a day; payroll goes out
on 31 March and 30 April; hosting for the month before and the tools on
1 April and 1 May; Kestrel's first invoice ($18,000, issued at the term's
start, 4 to 7 March) is paid 3 to 6 May. So two payrolls and two hosting
bills fall due while the deal's money is a receivable, and the lowest
balances come on 1 April and 1 May, the day after each payroll.

### Lines of play checked on the author path

All with the scenario as handed over; the deal opens at 10:06 local on
Wed 3 March, the discount at 15:02. "Accept at once" means at 10:10.

| Line | What the player does | End | Lowest balance |
|---|---|---|---|
| Idle run (validator) | nothing: both offers lapse | **lost**, MRR objective failed; 72 shops, cash 1,759.00 | 450.00 (the start) |
| Healthy run (validator) | no event, no action | **lost**, MRR objective failed; 72 shops | |
| Decline | declines the deal | **lost**, MRR objective failed; 72 shops, cash 1,759.00 | 450.00 |
| Discount only | declines the deal, takes the discount | **lost**, MRR objective failed; cash 1,609.00 | 440.00 |
| Careful | accepts both, resizes to `vm-16c` at 22:00 local the same evening | **won**, 72 shops, MRR 9,528.00, cash 19,131.85 | 212.85 (1 April); 298.85 on 1 May |
| Careful, at the deadline | accepts both on Sat 6 March, resizes that evening | **won**, 72 shops | 237.04 |
| Careful, on an alert | alert rule `app.cpu>90`; accepts both; resizes when it fires (Thu 4 March 06:01 local, Kestrel's first staff) | **won**, 72 shops | 215.54 |
| Careful, with `db-4` too | as careful, also resizes the database | **won**, narrowly | 69.98 |
| Switch | accepts the deal, resizes to `vm-16` at list price, takes the discount on Mon 8 March and resizes to `vm-16c` | **won** | 160.81 |
| Careless: list price | accepts the deal, ignores the discount, resizes to `vm-16` that evening | **lost**, bankrupt on 1 May at -161.90, with $18,000 in receivables two days from payment; 72 shops | -161.90 |
| Careless: list price, at the deadline | the same on Sat 6 March | **lost**, bankrupt on 1 May at -106.74 | |
| Careless: too small | accepts, resizes to `vm-8` that evening | **lost**, bankrupt on 31 March at -737.00; 56 shops lost unhappy | |
| Careless: no resize (validator's accept run) | accepts at once, does nothing | **lost**, bankrupt on 31 March, 8 shops left | |
| Late resize, 07:00 local | accepts both, resizes to `vm-16c` on Thu 4 March at 07:00 | **won**, 72 shops | 215.87 |
| Late resize, 08:00 local | the same at 08:00 (the shops' first busy hour starting) | **won**, 71 shops (1 not won) | 167.21 |
| Late resize, 08:30 local | the same at 08:30 | **lost**, bankrupt on 1 May at -432.62; 6 shops lost unhappy, 65 at the end | |
| Late resize, 09:00 local | the same at 09:00 | **lost**, bankrupt on 1 April at -469.45; 13 shops lost unhappy, 56 left | |

So the three ways of answering end three ways: declining survives but
misses the growth (lost on MRR); accepting carelessly ends in bankruptcy,
either from the list-price hosting days before Kestrel pays, or from the
shops lost to a saturated server; accepting with care wins, with about
$210 to spare. A player has from the acceptance until the shops' first
busy hour (08:00 local the morning after) to resize: the server saturates
from 06:00 local, when Kestrel's first staff arrive, so an alert rule on
`app.cpu` gives two hours' warning, and Kestrel's support tickets arrive
10 minutes after the saturation starts.

### What outages cost here

The only incident is the saturation the deal brings when the server is
not resized in time; no crash is scheduled.

- **Half an hour of saturated service in the shops' busy hours** (resize
  at 08:30 local): 6 shops lost unhappy, 2 fewer won, MRR from the shops
  3,430.00 to 3,185.00; with the cash this tight, that is bankruptcy on
  1 May at -432.62, two days before Kestrel's $18,000 (the careful
  line's 1 May balance is 298.85).
- **One hour** (resize at 09:00 local): 13 shops lost unhappy, MRR from
  the shops down to 2,744.00, bankrupt on 1 April.
- **Never fixed on `vm-8`, or never resized**: 56 to 62 shops lost,
  bankrupt on 31 March, at the first payroll.
- **List-price hosting instead of the discount**: $320 a month more,
  about $610 of hosting by 1 May against the discount's $150 up front;
  no customer lost, bankrupt on 1 May at -161.90.

Each shop lost costs $49 a month in cash from its next billing date,
within the game, since anniversary billing spreads those dates over the
month.

### Warnings

None. The healthy and idle runs are both lost on the MRR objective, by
design: with no offer accepted the company cannot reach $7,500 of MRR
(no warning code covers a lost healthy run; the validator's
`idle_run_won` is rightly silent). The validator's accept run for the
deal (accept, do nothing) is bankrupt on 31 March, and the idle run is
lost too, so no `offer_accept_run_lost`: the deal is not a trap, it is
a deal that needs the player to act. The idle run's server peaks above
50% with the shops alone, so no `resize_pointless`.

### Requests

None needed for this lesson. For the owner: the tech offer's one-year
commitment is in words only; the engine has no commitment term that
would keep a committed size billed after a resize away from it. It does
not matter here (the game is ten weeks), but a scenario about
over-committing would need it. "Committed-use discount" is not yet in
`docs/lexicon.md`.

## v0.4 rewording (player character)

From [the game master's brief G7](../../specs/versions/v0.4/gm-brief-player-character.md),
Part A3 (audit rows A10, A11; rule OW2, OW3, OW4, OW6 of
`specs/player-character.md` §6). The player is the company's technical
co-founder: they approve the deals put to them, and own the platform
that carries them, but do not bring the deals themselves.

- The briefing's second paragraph now says who brings bigger accounts
  (the co-founder), that the investors want $7,500 of MRR, and that any
  deal is the player's to approve and the platform theirs to make carry
  it; the shops objective is worded as a floor, "keep at least 66 of
  your 70 shops". The MRR above the start (about $3,430) is allowed by
  OW3: an offer in the scenario brings it, and the briefing says who
  brings such deals.
- The Kestrel offer's text opens by naming who brings it ("Your
  co-founder brings a deal for your approval"), and its requirements
  give the 9 vCPUs as Kestrel's IT team's estimate, no longer "your
  engineer"'s: the player is the engineer.

Only text changed: objectives, effects, events and every figure are as
before, and the scenario plays as before (the validation's runs are
unchanged but for the scenario's hash).
