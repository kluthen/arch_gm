# v0.1: the simplest scenario ever

Status: draft v1

The scenario that proves the foundation end to end: written by the GM
from the brief below, validated, playtested by the test agent, replayed
identically on both architectures (D40). Its folder is
`scenarios/first-server/`.

## 1. The brief given to the GM

> Write the first arch_gm scenario. A small software business: ten
> paying customers, all small businesses in one time zone, using the
> service in office hours on weekdays. One server, one database, on a
> cloud provider. The player has a modest cash cushion and a healthy
> margin. Over about six weeks, two crashes of the server happen: one at
> night, which no customer notices, and one during business hours, which
> customers notice unless the player reacts. The player can restart a box
> and resize it. The player wins by surviving to the end with at least
> eight customers. The lesson: crashes happen; only those customers
> perceive count; a crash nobody fixes costs customers, and customers are
> the cash.

## 2. What the result must show

| Property | Checked by |
|---|---|
| validator passes: the night crash `expect: unnoticed`, the day crash `expect: felt` | `archgm validate` |
| the idle run (no player action) is **lost**: the day crash, never fixed, costs enough customers to fail the customer objective | validator report |
| a vigilant player **wins**: watching the server's metrics for a gap and restarting within minutes keeps the customer count | the playtest's reference solution |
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
Apdex threshold of 500 ms; a restart within three minutes moves
satisfaction from about 0.95 to 0.90 and costs no customer; the idle run
loses most customers by mid-February.

The validator will warn that the server never passes 50% utilisation
while `resize` is available; for this scenario the warning is expected
(resize is there so the player meets the action, not because the
scenario needs it).
