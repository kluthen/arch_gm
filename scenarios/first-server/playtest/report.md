# Playtest report: First server

Verdict proposed: viable

Played blind: from the briefing and the player's commands only.

## Game 1 (played blind)

- Outcome: won (end). Result: both objectives met (survive, customer_count); 10 → 13 customers (3 won, 0 lost), MRR 390 → 507, cash 969 at the end (lowest balance 600).
- Plan: the briefing (one app server, one managed DB, free cpu/mem metrics, restart/resize, EUR 600 cash, 10 × EUR 39) made me expect a box failing or saturating, most likely during Lyon office hours. Remedy: restart a box that goes dark or leaks; resize (vm-2 at EUR 30/mo, db-2 at EUR 50/mo) if saturation persists. Alert rules set at x1, before any speed change: `app.cpu=nodata`, `db.cpu=nodata`, `app.cpu>80`, `app.mem>85`, `db.cpu>80`, `db.mem>85`, `customers<10`, `cash<200`.
- Play:
  - 2027-02-08 00:00Z, x1: created and joined the game, set the 8 rules, then went to x1000. At 02-10 19:53Z, after seeing quiet metrics (night cpu 0, mem 25 % on both boxes), went to x10000.
  - 2027-02-11 01:31Z (02:31 Lyon, at night): `app-nodata` fired, so the speed dropped to x1. The app had shown no data since 01:30, with cpu 0 and mem 25 before that. I restarted the app, acknowledged the alert and set x100. The app was up again at 01:32 and nobody left. I went back to x10000.
  - 2027-02-16 09:37Z: 1 customer subscribed (notice).
  - 2027-02-24 11:14Z (12:14 Lyon, a Wednesday in office hours): `app-nodata` fired again. Before it, the app had shown mem 25 and cpu 22, then 13, with no warning sign. I restarted at once, at x1, within about a minute of game time. The app was up again at 11:15. No customer left. I acknowledged the alert, waited at x100, then went back to x10000.
  - 2027-03-01: billing, revenue 429, hosting 30, expenses 30, balance 969.
  - 03-04 and 03-20: one customer subscribed each time. The game ended on 2027-03-22 00:00Z, won.
  - I never resized: no cpu or mem threshold alert ever fired.
- What a player could see, and what they could not: the app crashing showed only as no data in its metrics. No notice explained it, and the metrics gave no warning before it: mem stayed flat at 25 % and cpu was low. Only the nodata rule woke me. Under the alert rules, an outage lasted about 1–2 game minutes: the minute that had to end before the rule fired, plus the 1-minute boot. Customers did not react to outages that short. What a player could not see: why the box crashed, and whether a crash left alone would have lasted, or cost customers.
- Anything that looked broken: nothing. After the game ended, `archgm game result` and `state` without `--game` were refused ("no unfinished game: pass --game <id>"). That is documented behaviour, but it is a small surprise. In my first setup step I used a shell loop to set the rules, and the environment refused it. I then set each rule with its own command. That came from my tooling, not from the game.

## Summary

A player can resolve the scenario: I won the first game. What wins is a `<box>.cpu=nodata` alert rule on the app, set before speeding up, and a restart as soon as it fires. The app went dark twice, once at night and once in office hours. Each time a restart brought it back within about a minute, and no customer was lost. Cash never came close to being a problem. Because the game was won and I could see no better line of play to test, I did not start a second game.
