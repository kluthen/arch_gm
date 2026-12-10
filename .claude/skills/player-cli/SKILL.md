---
name: player-cli
description: The arch_gm player's commands and what they show — commands, actions, observables, alert rules and their conditions, the wait, notices, offers, signals, receivables and upcoming payments, and the player's advice. Use whenever playing an arch_gm game through `archgm game ...`, before writing a command, an alert condition or an action, before answering an offer, and whenever an answer or a refusal needs reading.
---

# The player's command line

Everything a player can do and see goes through `archgm game ...`, one
request to the game's server per command. The full reference is
`reference.md`, beside this file; it is generated from the game itself,
so it is exact. Read the section you need before you use it:

| Section of `reference.md` | Read it for |
|---|---|
| Commands | every `archgm game` command and its options, the exit statuses, how the server and the game are found, how durations and parameters are written |
| Actions | the actions a player may meet (`archgm game act <kind> <box> ...`, `archgm game act accept_offer <offer>`), their parameters, what a player sees of them, and how offers are answered |
| Observables | every quantity a player can see, its name and unit (the signals `<segment>.tickets` and `social` included), and the sensors that grant the technical ones |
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
- `archgm game actions` lists what you can do now, on which boxes, with
  the values each parameter may take. Ask it rather than guess.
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
grants them, and they always have a reading. `archgm game state` shows
them at the last minute's end (`nodata` before the first minute has
ended): each segment's line gives its customers, its MRR and its
tickets, and `social` has a line of its own. Their past is in
`archgm game history <segment>.tickets` or `archgm game history social`;
the `support_tickets` and `social_spike` notices tell of them too.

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
