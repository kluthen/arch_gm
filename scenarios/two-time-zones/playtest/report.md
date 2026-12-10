# Playtest report: Two time zones and a renewal

Verdict proposed: viable

Played blind: from the briefing and the player's commands only.

## Game 1 (played blind)

- Outcome: won (end). Both objectives met: survive until 2027-03-08 and Harbourside renewed on 2027-03-03. Final cash was EUR 7,755 and the lowest balance EUR 4,000.
- Plan: The briefing pointed to two working days that barely overlap: Europe works 08–17 CET and Sydney works roughly 21:00–07:00 UTC. It also stressed Harbourside's renewal. I expected an outage, or maintenance timed for "night" in Europe, to land in Sydney's office hours, and so to hurt Harbourside. The only actions were restarts of `app` and `db`, with no resize. I set these alert rules at x1 before changing the speed:
  - `app.cpu=nodata`, `db.cpu=nodata`
  - `app.cpu>80`, `app.mem>85`, `db.cpu>80`, `db.mem>85`
  - `customers<53`, `cash<1000.00`
  - `sydney.tickets>=1`, `europe.tickets>=3`
- Play:
  - 02-01 00:00Z, x1 → x100 → x1000: the metrics stayed flat for three weeks. `app` ran at 30–36 % CPU and 25 % memory in office hours, `db` at about 6 % CPU and 25 % memory. On 02-15 the Southern Cross invoice was paid (+2,100). In Europe one customer was won and one lost "for other reasons".
  - 02-22 23:43Z (Tuesday 10:43 in Sydney), x1000: the `app-nodata` alert fired and the speed dropped to x1. `app` showed no data, with no earlier warning in CPU or memory. Within about one game minute I ran `restart app` and acknowledged the alert. The app was back up at 23:45Z, so it was down about 2–3 minutes. At 23:55Z one Sydney support ticket arrived (`syd-tix` fired, and I acknowledged it). Harbourside stayed `on_track`. I watched at x100 for a while, then went back to x1000.
  - 03-01: billing booked +1,785 in revenue, –40 for hosting and –90 in expenses. 03-02: one European customer cancelled for "other reasons".
  - 03-03 00:00Z: `account_renewed` for Harbourside, and objective 1 was met.
  - 03-08 00:00Z: the game ended, won.
- What a player could see, and what they could not: The crash was visible only as no data on `app`. No trend in CPU or memory warned of it, so a no-data alert was the only timely signal. Support tickets came about 10 minutes later, and only one. The account manager's outlook (`on_track`) was visible in `state` throughout. I could not see why the app crashed, or whether a longer outage would have put the renewal at risk: I never let one run.
- Anything that looked broken: nothing. Three small observations:
  - The Sydney segment's MRR shows as "0.00 a month" per customer in `state`, but as 3,000 in the result.
  - No payroll or other expenses appeared before 03-01, so cash was never under pressure.
  - My shell pipelines and loops were refused by the session's permission mode. That came from my tooling, not the game.

## Game 2

- Outcome: won (end). Both objectives met, with the same figures as game 1: final cash EUR 7,755 and lowest balance EUR 4,000.
- Changes from game 1: none of substance. I had already created this game (the server allowed it) before deciding whether to play again, so I played it to its end to confirm the line of play. The alert rules were the same, apart from `customers<52`. I played at x1000 from the start.
- Play:
  - 02-01 to 02-22: quiet. The same events as game 1 happened at the same ticks: one customer won, one lost for "other reasons", and the invoice paid on 02-15.
  - 02-22 23:43:59Z: `app-nodata` fired at exactly the same tick as in game 1. I ran `restart app` at 23:44:01Z, and the app was up at 23:45:01Z.
  - 23:55Z: one Sydney ticket arrived, and I acknowledged it.
  - 03-03: Harbourside renewed. 03-08: the game ended, won.
- What a player could see: the same as game 1. The scenario looks deterministic.
- Anything that looked broken: nothing.

## Summary

One line of play wins the scenario. Set a no-data alert on each box, play at x1000, and restart `app` as soon as it goes down during Sydney's office hours. That keeps the outage to a few minutes: Harbourside stays on track and renews, and cash is never in danger. The essential part is the no-data alert on `app`: the crash came with no warning in any metric, at night in Europe.
