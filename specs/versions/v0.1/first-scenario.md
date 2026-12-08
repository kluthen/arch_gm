# v0.1: the simplest scenario ever

Status: draft v2 (2026-12-08: alerts, mechanics review). Feeds the
master spec §18; the master spec is authoritative.

The scenario that proves the foundation end to end: written by the GM
from the brief below, validated, playtested live by the playtester,
replayed identically on both architectures (D40). Its folder is
`scenarios/first-server/`. It is the most basic scenario on purpose: it
only has to prove the whole stack as it exists (owner, 2026-12-08).

## 1. The brief given to the GM

> Write the first arch_gm scenario. A small software business: ten
> paying customers, all small businesses in one time zone, using the
> service in office hours on weekdays. One server, one database, on a
> cloud provider. The player has a modest cash cushion and a healthy
> margin. Over about six weeks, two crashes of the server happen: one at
> night, which no customer notices, and one during business hours, which
> customers notice unless the player reacts. The player can restart a box
> and resize it, and set alert rules on the free basic metrics. The
> player wins by surviving to the end with at least eight customers. The
> lesson: crashes happen; only those customers perceive count; a crash
> nobody fixes costs customers, and customers are the cash; an alert on
> missing metrics is what lets you play fast and still react in time.

## 2. What the result must show

| Property | Checked by |
|---|---|
| validator passes: the night crash `expect: unnoticed`, the day crash `expect: felt` | `archgm validate` |
| the idle run (no player action) is **lost**: the day crash, never fixed, costs enough customers to fail the customer objective | validator report |
| **a player with an alert on no data wins:** an alert rule on the server's metrics going blank wakes the player at any speed, and a restart within minutes keeps the customer count | the playtest's reference solution |
| the scenario is **viable**: won in one of the playtest's allowed games; the first, blind game is reported separately | the playtest summary |
| the night crash leaves satisfaction, customers and cash bit-identical to a run without it | validator stage 6 |
| the day crash is windowed (a seeded draw inside business hours), so the seed matters | the scenario file |

## 3. Indicative parameters

The GM chooses the values; these are the ones the spec's example uses
([scenario-format.md](../../scenario-format.md) §4) and that the numbers
in the customer model were checked against:

- start Monday 2027-01-04 00:00 UTC, end Monday 2027-02-15 (six weeks,
  3,628,800 ticks), so one billing day (1 February) falls inside;
- segment: 10 customers at $49/month, UTC+01:00, active 09:00–18:00 local
  on weekdays, idle at night and at weekends; 0.5 requests per second
  per active customer; acquisition 4 a month;
- server 1 vCPU / 2 GB at $15, 40 ms of CPU per request: about 20%
  utilisation with ten customers, saturating near fifty; database
  1 vCPU / 2 GB at $25, three queries of 4 ms per request;
- starting cash $800, $40 of monthly expenses;
- night crash Tuesday 12 January 03:00 local, auto-recovery after 25
  minutes; day crash Wednesday 20 January, windowed 10:00–15:00 local,
  manual recovery.

With these values the healthy response time is about 63 ms against an
Apdex threshold of 500 ms (eight times over, so a healthy service keeps
its score); satisfaction climbs from 0.95 to about 0.98 before the day
crash; a restart within three minutes of it moves satisfaction to about
0.92 and costs no customer; the idle run ends with one or two customers.
The full table, outage by outage, is in the customer model
([customer-model.md](../../customer-model.md) §3).

**What this scenario does not teach, knowingly** (owner, 2026-12-08):

- **Cash cannot run out.** Costs are $80 a month (the two boxes and the
  expenses) against $490 of revenue and $800 of cash, and one billing
  day falls in the game: even with no customers left the balance stays
  positive. This scenario teaches customers, not cash; scenarios meant
  to teach cost use the GM's reference P&L and a founder's salary
  ([agents.md](../../agents.md) §2).
- **Growth never outgrows the server.** Sign-ups slow down as quality
  drops, so the count would level off around 45 customers on the small
  server, with mediocre service, rather than break it; in six weeks it
  goes from 10 to about 14. The capacity lesson comes with v0.3's
  marketing pushes.
- **The win is wide.** "At least eight at the end" is still won by a
  player who reacts hours late (9 to 11 customers); one who reacts only
  the next morning sits at the edge (about 8, depending on the crash
  time); only a crash never fixed loses. The bar stays: this scenario
  proves the stack, and tighter objectives belong to later scenarios.

The validator will warn that the server never passes 50% utilisation
while `resize` is available, and that the runway at zero customers
(about ten months) is longer than the game; for this scenario both
warnings are expected (resize is there so the player meets the action,
not because the scenario needs it).
