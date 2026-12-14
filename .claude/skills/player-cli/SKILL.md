---
name: player-cli
description: The arch_gm player's commands and what they show — commands, actions, observables, alert rules and their conditions, the wait, notices, offers, signals, receivables and upcoming payments, sites and their hardware, the backups and restores of the data, and the player's advice. Use whenever playing an arch_gm game through `archgm game ...`, before writing a command, an alert condition or an action, before answering an offer, and whenever an answer or a refusal needs reading.
---

# The player's command line

Everything a player can do and see goes through `archgm game ...`, one
request to the game's server per command. The full reference is
`reference.md`, beside this file; it is generated from the game itself,
so it is exact. Read the section you need before you use it:

| Section of `reference.md` | Read it for |
|---|---|
| Commands | every `archgm game` command and its options, the exit statuses, how the server and the game are found, how durations and parameters are written |
| Actions | the actions a player may meet (`archgm game act <kind> <target> ...` on a box, a site or a part, `archgm game act accept_offer <offer>`), their parameters, what a player sees of them, and how offers are answered |
| Observables | every quantity a player can see, its name and unit (the signals `<segment>.tickets` and `social` included), and the sensors that grant the technical ones, the hardware sensor's codes on a site's parts, arrays and power included |
| Alert rules | how a rule is named, the conditions it may watch, its states, how alerts hold the speed at x1, and the errors alert actions are refused with |
| The wait | what `archgm game wait` returns, when, and why nothing between two waits is missed |
| Notices | the messages the game sends, and their severity |
| The player's advice | what a player running the service should watch |

## What to keep in mind

- The server comes from `ARCHGM_SERVER`, which your environment sets.
  Never pass `--server`, and never ask for `--view omniscient`: in the
  player-only mode you play in, both are refused (`forbidden_for_player`),
  as is every command that is not `archgm game ...` or `archgm version`.
  Without `ARCHGM_SERVER` a command is refused; there is no default
  address to fall back on.
- `archgm game new`, with no scenario id, creates a game of the one
  scenario your server holds.
- The game is `--game <id>`, else the server's only unfinished game.
  A game that has ended is not unfinished: name it.
- Exit status 0 is success, 1 a rejection (an unavailable action, a bad
  parameter, a held speed, a game already ended), 2 a usage, I/O or
  connection error. A rejection names its reason: read it, then decide.
- `archgm game actions` lists what you can do now, on which boxes, sites
  and parts, with the values each parameter may take. Ask it rather than
  guess.
- `--json` gives the server's documents in full, where the short text is
  not enough.
- No command waits for you: the game runs at the speed you set while
  you read and think. `archgm game wait` only watches; it never holds the
  clock.

## Offers

The game may offer a deal: a new customer, a contract, a discount, a
tool. `archgm game state` lists every offer that has opened: its id,
category, title and status, its deadline while open, the terms and
requirements in words, and, line by line, what accepting it would do.

- **An offer opening drops the speed to x1,** once, and
  `archgm game wait` returns with the reason `offer`. Nothing holds the
  speed there: the game goes on at x1 until you set the speed again.
- **The deadline is game time.** At x10,000 a day passes in seconds:
  read the offer and decide at x1, before setting the speed again.
- **Answer** with `archgm game act accept_offer <offer>` or
  `archgm game act decline_offer <offer>`, `<offer>` the id the state
  shows. Accepting applies its effects in order; declining closes it.
  Unanswered at its deadline it lapses, the same as declining.
  `archgm game actions` lists the answers available now.
- **Read the requirements:** they are words, but an offer may attach an
  objective that holds you to them; the objectives in
  `archgm game state` show it once accepted. A new account loads the
  server from the next 00:00 UTC, and its invoices pay weeks later.
- An answer to an offer no longer open is refused with
  `action_unavailable`; a second answer at the same tick with
  `already_pending`.

## Signals

Customers who are badly served write in and talk about it, late:
`<segment>.tickets` is the support tickets a segment's customers wrote
in the last 60 minutes, `social` the company's mentions on social media,
every segment's. They are business figures, not monitoring: no sensor
grants them, and they always have a reading. Read them with
`archgm game history <segment>.tickets` or `archgm game history social`,
not with `state`: `archgm game state` gives each segment's customers and
its MRR, but not its tickets nor `social`. The `support_tickets` and
`social_spike` notices tell of them too.

Alert rules may watch them, as integers: `archgm game alert set
complaints <segment>.tickets>=3`, `archgm game alert set buzz
social>=5`. Where a segment's tickets are the first sign of an outage,
an alert on them is how you hear of it in time. `<segment>.mrr` is a
segment's monthly recurring revenue, watched as money:
`<segment>.mrr<1000.00`.

## Cash: receivables and upcoming

Cash moves every day at 00:00 UTC, not only on the 1st, and the game can
be lost on any day. `archgm game state` shows:

- **receivables:** each open invoice, by segment and account, its amount,
  when it was issued and when it is due. An invoice is owed, not cash:
  the bank sees it only on the day it is paid.
- **upcoming:** the cash movements due in the next 30 days that the
  company knows of, dated and labelled: subscription revenue by billing
  day, invoice payments, recurring expenses and payroll, the next 1st's
  hosting. Revenue and hosting are estimates.

Read both before spending money and before accepting a deal: a month
can be profitable and still run out of cash between a payroll and an
invoice's payment. `archgm game ledger` lists what was booked.

## Sites and their hardware

Some boxes run on a site of the company's own (an office, a coworking
space, a rack) rather than in the cloud: on hardware that ages and
fails, behind a switch and an internet line. `archgm game state` lists
the sites, their boxes, their parts and the spares on their shelves.

- **No data may mean unreachable.** A site box shows no data for a
  minute you cannot reach it: when it is down, and just as much when it
  runs but its site's switch, its internet line or its power has
  failed. From afar the two look the same. The alert on `<box>.cpu=nodata`
  still wakes you; what it means is found by looking, not guessed.
- **Go on site to see.** `archgm game act go_on_site <site>` books the
  trip's cost at once; you are there after the travel time, and
  `archgm game wait` returns `arrived`. On the site you reach its boxes
  even when its line is down, and see its parts as they are. A site
  granted the `hardware_health` sensor shows its parts' status, its
  boxes' arrays and its power from afar, as codes.
- **Repairs take parts and time.** `order_part` fills a site's shelf
  after the model's lead time; `swap_part` puts a spare in, by you on
  site or by the site's remote hands or a contractor at their cost;
  `rebuild_array` rebuilds a degraded array onto a swapped disk;
  `open_ticket` asks a supplier (the internet provider, the landlord,
  the vendor under a support contract) to fix a part, by its clock.
  The Actions and Notices sections of `reference.md` give each one's
  parameters, refusals and notices.
- An action on a box you cannot reach changes nothing: it ends with
  `action_failed` and the reason `unreachable`, whatever the cause.

## Backups, restores and lost data

A box may hold data (`data.<id>`), and the service's copies of it are
yours to keep. `archgm game state` lists each policy, its next run, its
reports, its copies (what, when, where, whether proved, failed or
untested), each continuous policy's restorable window, the restores and
tests in progress, and the removable disks. The Actions section of
`reference.md` gives the parameters of each action below.

- **`set_policy`** creates, changes or deletes a policy: what it
  protects (`data.<id>`, `image.<box>`, or another policy's copies),
  its kind (`full`, `incremental`, `continuous`), when, where (one to
  three targets, in order), how long it keeps copies, whether it
  tests them. **`archgm game estimate`** gives a policy's estimate with
  nothing saved: its run's size and time, what it asks of the source and
  the line, and the restore from its latest copy. Read it before saving.
- **`backup`** runs a policy now, outside its schedule.
- **`restore`** brings back a copy of a data, a point in time, a share of
  it (a partial restore) or a box's image; with `into` it is a **test**:
  the copy is restored into another box and discarded, to prove it. A
  restore on a box whose array was lost, or which an attack encrypted,
  has two sources: an image copy, or a **reinstall** when none is usable.
  The box is `restoring` while it runs: it serves nothing, billed as up.
- **A copy is only a backup once it has been restored.** An untested copy
  restores 1.5 times slower and starts later; a test proves it, or
  fails it. A test that finds an unusable copy ends with a **critical**
  `test_finished` and `usable` false; so does a restore with a critical
  `restore_failed`: the broken backup is revealed, and re-saving the
  policy on that target is the fix.
- **Every restore says when it ends.** `restore_started` tells the box,
  what, the mode, whether it is a test (`test` true or false) and the
  expected end; `archgm game state` shows each restore's phase, progress
  and expected end, worked out again at each read from where the restore
  stands, at nominal rates from now: a paused one's is as if the way
  came back now, so it moves later while the way is down.
- **The way matters.** A restore moves data over lines: a line or the
  copy's target down pauses it (`restore_paused`, then `restore_resumed`
  when the way is back); an image restore of a site box needs its
  console reachable, as `rebuild_array` does; a carried removable disk
  waits for the courier.
- **Lost data is told, or it is not.** `data_lost` (critical) says what
  was lost, the cause and the share; a slow corruption raises none, and
  customers' tickets are its only sign. A lost share fails that share of
  the calls at the box until a restore. `box_encrypted` (critical) is the
  ransom note. Copies taken after a corruption hold it: only a copy from
  before the loss gives the data back.
- **Disk space:** `<box>.disk`, the share of a data-holding box's
  capacity in use (copies kept there included), is read with the host
  metrics sensor, and an alert may watch it: a full disk rejects writes
  while reads go on. Object storage has no CPU or memory to read; its
  stored size shows on the bill.
- **Money:** storage is billed with the hosting on the 1st, egress as
  data leaves the cloud for a site, a courier at each trip.
