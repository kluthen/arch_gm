# coworking-space: brief and design notes

## The brief, as given

> ## Brief: the coworking space (scenario id `coworking-space`)
>
> Source: v0.4 master spec §15.2 ("the coworking space (the landlord's
> outage and ticket, a second site)"), §1's lessons, §6 sites, §8.4
> network outages, §8.5 reachability, §10's open_ticket (read with
> `doc-get spec <section>`), and `docs/domain_hardware_lessons.atom.md`.
>
> A previous pass established that v0.4 has no way for the player to
> move the service to another site (that is v0.11), so this brief does
> NOT ask for one. The lesson is the spec's:
>
> - **The landlord's network is not yours:** on shared premises, when it
>   fails, you open a ticket and wait, on the landlord's schedule.
>   **Every box behind that one line shares its fate** (a failure
>   domain), and **from afar an unreachable server looks exactly like a
>   dead one** (no data either way).
> - **The second site** is part of the setting, not an escape: the
>   company's own office, where the player works (and could own a box,
>   your call), and the coworking space (a `shared` site, the landlord's
>   switch and line) where the service's server sits. The player at the
>   office sees the coworking box as no data during the landlord's
>   trouble and cannot tell unreachable from dead without going on site
>   (travel time) or reading the signals.
> - **Events** (scripted, so every game meets them): a short
>   `network_outage` at the coworking space early on, which only teaches
>   what it looks like (nothing to do but wait; a ticket then closes as a
>   known incident). Later a scripted `part_failure` on the landlord's
>   line or switch, timed so a ticket's business clock matters (e.g. late
>   in the week), which only a landlord ticket repairs: a player who
>   notices fast (an alert rule on no data) and opens the ticket at once
>   is back up the next business day; one who never opens it stays
>   offline. Consider whether a distractor fits the lesson (e.g. a crash
>   of the box itself, fixed by a restart, so "no data" does not always
>   mean the line). Your call within the catalogue.
> - Length, economy, objectives: yours, within the tuning notes. Winnable
>   by a player who notices and opens the ticket in time; lost by one who
>   does nothing (or the lesson clearly felt).
>
> Rules: write only `scenarios/coworking-space/`; never edit engine code,
> tests, other scenarios or generated files; a missing mechanic is a
> request. In brief.md, record the brief as given, including that the
> second site is the setting and why (no move between sites before
> v0.11). Hand over only once `bin/archgm validate` passes and every
> warning is fixed or understood. Check the lines of play on the author
> path (idle, the ticket opened at once, the ticket opened late, a
> restart-only line if you add a crash).

## Why the second site is the setting

v0.4 has no action that moves a box from one site to another (no
migration, no new box on a site): that arrives with v0.11. So the
office cannot be the player's escape from the landlord's network. It is
where the player sits: their desk, their own switch and internet line,
half an hour from the rack. From there the coworking space is "afar":
every reading of the boxes crosses the landlord's line, and when it
fails the boxes read no data exactly as if they had died. The office
owns no box (the topology is one server and one database, and both
stand behind the landlord's line to make the failure domain whole).

## The lesson

"When the coworking space's network fails, both my boxes go silent at
once; I can't fix the landlord's network, only open a repair ticket,
and the sooner I open it the sooner its business-day clock ends."

Three parts, each met through consequences:

- **The landlord's schedule.** The only repair is a repair ticket with
  Canal Coworking, resolved after 9 business hours (next business day,
  09:00 to 18:00, Monday to Friday). Opened Thursday afternoon, the line
  is back Friday afternoon; opened after Friday 09:00, Monday.
- **The failure domain.** The app server and the database stand behind
  one switch and one line: when the line fails, both go silent together.
- **Unreachable looks like dead.** From the office, no data on both
  boxes; a remote restart fails with "could not reach App server",
  which never says why. Going on site (30 minutes, 4.00) shows the boxes
  running (cpu 0, idle) and the line failed (the site is attended while
  the player is there).

## The events

| Event | Kind | When (local, UTC+01:00) | Felt | What a good player does |
|---|---|---|---|---|
| `router-reboot` | `network_outage` on `cowork`, 20 to 40 min | Wed 3 Feb, window 09:00-11:00 (drawn 09:20) | felt, lightly (satisfaction -0.03; 1 practice by ablation in the idle run, none in the played lines) | Sees both boxes go silent at once; waits. A ticket opened then closes "no fault found" the next day. |
| `app-hang` | `crash` on `app`, auto recovery after 2 h | Wed 10 Feb, window 10:00-15:00 (drawn 12:50) | felt (satisfaction -0.15, no practice lost) | Sees only the app silent, the database still reporting: restarts the app from the office (back in a minute). |
| `line-down` | `part_failure` on `line2`, the landlord's line | Thu 25 Feb, window 14:00-17:00 (drawn 16:00) | felt (7 practices by ablation in the idle run) | Sees both silent, a restart fails; opens a repair ticket on the line at once (or goes on site to look, then opens it). |

- **The short outage and the ticket's outcome.** The brief expected a
  ticket opened during the early outage to close as a known incident.
  The engine closes a ticket as "known incident" only when the outage
  is still running at the end of the supplier's clock (spec §10); a
  20-to-40-minute outage against the landlord's 9 business hours always
  ends first, so the ticket closes "no fault found" (the landlord found
  the line working). It teaches the same thing (nothing at your end,
  the outage was the landlord's and ended on its own), so the outage
  stays short as the brief asks, and the outcome is "no fault found".
  A known incident would need an outage longer than a business day,
  which is no longer the short, look-only event the brief wants.
- **The distractor.** `app-hang` makes "no data" mean the box once: one
  box silent while the other reports is the box, both silent is what
  they share. It recovers on its own after 2 hours (a conservative
  hardware watchdog, gm_notes only) because a manual crash never fixed
  would make the idle run's `line-down` unnoticed by ablation (the app
  being dead already). A player who restarts saves most of the 2 hours;
  one who waits loses no practice to it (checked below), only
  satisfaction.
- **The failing part is the line, not the switch:** a dead line leaves
  the site working inside (the boxes reach each other, and a player on
  site sees them run), which is the "offline, not dead" picture. The
  switch and line both being the landlord's, the player cannot swap or
  install either.

## Setting and numbers

- **Business:** Kiné Agenda, booking and invoicing for 40 physiotherapy
  practices around Lyon, EUR 49 a month, `monthly_calendar`. Office
  hours on weekdays, patients booking in the evening (0.2) and at the
  weekend (0.2 from 10:00 to 19:00). The weekend activity is what makes
  a ticket opened after Friday 09:00 cost more than its business hours:
  the landlord's clock stops for the weekend, the patients do not.
- **Capacity:** 40 practices at 0.3 req/s, 30 ms on the app, 3 calls of
  3 ms on the database: about 0.36 vCPU of 4 at the peak. Load is not
  the lesson: the healthy run's lowest Apdex is 1.0, settle level 1.0.
- **Customers:** `asymmetric_stock` with `fall_time` 12h and `rise_time`
  36h (patients can still phone the practice, so a day without online
  booking is an annoyance before it is a reason to leave);
  `linear_hazard` at its defaults; `steady_rate` 2 a month;
  `delayed_signals` at its defaults (20 support tickets an hour of full
  outage, half an hour late: a player without an alert rule still hears
  of the line within the business day). With the defaults (fall_time
  1h), one business day on the landlord's clock cost 9 practices even
  to a player who opened the ticket at once: the lesson then is "you
  lose whatever you do", not "the ticket's timing matters".
- **Sites:** the office (`office`, the player's start, `player_at:
  office`), a switch and a pro line of its own; Canal Coworking
  (`shared`, landlord Canal Coworking, `{business, 9}`), its switch and
  a pro line, both the landlord's (not billed, repaired on a ticket
  only). Travel 30 minutes and 4.00 either way. No sensor anywhere: the
  player sees host metrics only, and part statuses only on site. No
  remote hands nor contractor: nothing at the rack is theirs to swap in
  this lesson. Both boxes on mirrored 1 TB SSDs and one power supply,
  installed in 2025; the idle run draws no background failure.
- **Actions:** `restart`, `go_on_site`, `open_ticket`. No `order_part`,
  `swap_part` or `rebuild_array`: no failure of the player's own parts
  is drawn with this seed (the draws are fixed by the seed at install,
  and nothing is installed in play), so they would be dead entries.
- **Why a pro line at the coworking space:** with the consumer line
  model, the engine listed the consumer line's ISP among the player's
  suppliers covering nothing (the landlord's line is the landlord's).
  The landlord's line uses the same pro model as the office's line, so
  the one ISP listed covers the office's line, and the landlord covers
  the coworking space's network. Its repair clock is the landlord's,
  whatever the model.

### The reference P&L (one month)

| Line | Amount |
|---|---|
| Revenue: 40 × 49.00 | 1,960.00 |
| Hosting (site boxes) | 0.00 |
| Office rent | 450.00 |
| Rack space at Canal Coworking | 180.00 |
| Domain, e-mail, accounting | 40.00 |
| Service fee: the office's pro line | 70.00 |
| Margin | 1,220.00 |
| Starting cash | 1,500.00 |
| Runway at zero customers | 1,500.00 / 740.00 = 2.0 months |

Six weeks, Monday 1 February to Monday 15 March 2027 (before summer
time on 28 March); 1 March, the last billing day, falls after
`line-down`, so practices lost to it are missing from that billing.

## Objectives

- `survive`: stay in business until 15 March.
- `customers_lost_at_most`: lose at most 5 of the 40 practices to poor
  service (cause `unhappy`; acquisition cannot offset it).

## Lines of play on the author path

Each line sets alert rules on `app.cpu=nodata` and `db.cpu=nodata`,
waits out `router-reboot`, restarts the app at `app-hang` (except where
said), and differs at `line-down` (drawn Thursday 25 February, 16:00
local). Practices lost unhappy:

| Line | Ticket on line2 | Line back | Lost unhappy | Outcome |
|---|---|---|---|---|
| Idle (validator) | never | never | 6 by 1 March, still falling | lost, 1 March |
| At once | Thu 16:01 | Fri 16:01 | 3 | won |
| Go on site first (sees line2 failed, boxes idle) | Thu 16:32 | Fri 16:32 | 3 | won |
| At once, the hang left to its watchdog | Thu 16:01 | Fri 16:01 | 3 | won |
| Thursday evening | Thu 19:00 | Fri 18:00 | 4 | won |
| Friday before the landlord's day | Fri 08:30 | Fri 18:00 | 4 | won |
| Friday morning | Fri 10:00 | Mon 10:00 | 6 by 2 March | lost, 2 March |
| Monday | Mon 10:00 | Tue 10:00 | 6 by 1 March | lost, 1 March |
| Restart only, never a ticket | never | never | 6 by 1 March | lost, 1 March |
| Ticket on the switch only, then the line a day later | Fri 16:02 | Mon 16:02 | 6 by 1 March | lost, 1 March |
| Tickets on the switch and the line at once | Thu 16:01 | Fri 16:01 | 3 | won (the switch's closes "no fault found") |

The cliff is the landlord's business clock: any ticket opened before
Friday 09:00 ends Friday; any opened after, Monday or later, and the
weekend's bookings fall on the wrong side.

**A pitfall for the playtest:** a repair ticket names one part. From
the office the player cannot tell the landlord's switch from its line;
a ticket on the switch alone closes "no fault found" the next day and
the line is still down. Opening a ticket on both, or going on site
first to look (30 minutes, which still leaves the ticket on Thursday),
wins. That is the brief's "cannot tell unreachable from dead without
going on site or reading the signals", made sharp: it is accepted, and
worth watching in the playtest.

## Validation

Last run (`archgm validate --write`): valid, stages 1 to 7.

- Idle run: lost (objective_failed, `customers_lost_at_most`) on
  1 March at 18:12 local, 34 practices (6 lost unhappy).
- Healthy run: won, 41 practices, lowest active Apdex 1.0, settle level
  1.0.
- Events: all three fired with effect and felt as declared:
  `router-reboot` satisfaction -0.034 (1 practice by ablation in the
  idle run, none in the played lines), `app-hang` -0.149 (none),
  `line-down` -0.884 (7 by ablation).
- Hardware failures drawn in the idle run: none.

### Warnings, understood

- `runway_longer_than_game` (2.0 months against 1.4): bankruptcy cannot
  happen. Accepted: the lesson is the practices lost while waiting on
  the landlord, and the objective bounds them; the cash shows it as the
  revenue missing on 1 March. `survive` stays as the usual first
  objective.
