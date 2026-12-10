---
name: scenario-writing
description: Use whenever an arch_gm scenario is written from a brief, changed, or tuned — writing scenarios/<id>/scenario.yaml and brief.md, choosing the lesson and its events, setting the customers, capacity, Apdex threshold and economy, running archgm validate until it passes and its warnings are understood, and checking a player's line of play on the author path. Holds the procedure, the template scenario (template.yaml), a v0.3 example (example-v03.yaml) and the tuning notes (tuning.md).
---

# Scenario writing

The procedure for writing a scenario from a brief, and for handing it
over only once the validator passes. The kinds, models and their
parameters are in the `scenario-catalog` skill's `catalog.md`; the
format is master spec section 10; the numbers are set with this skill's
`tuning.md`. `template.yaml` is the scenario to copy; `example-v03.yaml`,
beside it, shows v0.3's mechanics written out (several segments, a
journey mix, the full customer model, signals, contracts, cash timing,
a marketing push, an offer): take from it the blocks a brief needs.

`archgm` below is the engine's command line, `bin/archgm` from the
repository root, built by `make build`. Every command named here is
listed by `archgm help`, and `archgm <command> --help` gives its flags.

## What a scenario folder holds

```
scenarios/<id>/
  scenario.yaml      the scenario: the only file the engine reads
  brief.md           the brief as given, and the design notes
  validation.json    the last validation report (archgm validate --write)
```

The id is the folder's name, lowercase letters, digits and dashes,
starting with a letter, at most 40 characters. The playtest adds a
`playtest/` folder later; the game master never writes in it. There is
no briefing file: the player's briefing is `scenario.yaml`'s `title`
and `briefing`, the text the player sees when the game starts.

## The procedure

1. **Read the brief.** Note what it fixes (the business, the customers,
   the architecture, the length, the objectives, the events) and what it
   leaves to you. If it needs something the catalogue lacks (a kind of
   box, event, action or objective, a parameter), stop: report it to the
   owner as a request, naming what is missing and what the scenario
   would use it for. Never work around a missing mechanic, and never
   change engine code.

2. **Choose the lesson and the events that teach it.** One lesson, said
   in a sentence the player could repeat afterwards. For each event:
   what it teaches, when it fires (an `at` instant, or a `window` the
   seed draws from, a `background` rate, or a `when` condition), whether
   customers should feel it (`expect: felt`) or not (`expect:
   unnoticed`), or, for an offer, `expect: offered`, and what a good
   player does about it. Look each kind up in `catalog.md` (its "When to
   use" and "Typical values"), and the lesson in "v0.3's lessons" below.

3. **Write `brief.md`:** the brief, quoted as given; then the design
   notes: the lesson, each event and its purpose, the line of play
   expected to win and the one expected to lose, the reference P&L
   (`tuning.md`), and anything the warnings will say and why it is
   accepted. Keep adding to the notes as you tune: they are your working
   notes, kept beside the scenario.

4. **Write `scenario.yaml` from the template.** Copy
   `template.yaml` to `scenarios/<id>/scenario.yaml`, set `id` to the
   folder's name, and change every value to fit the brief, block by
   block, with `tuning.md`:
   - `title` and `briefing`: the business the player runs, its
     customers and what they expect, the objectives. Never the events,
     their times, or what the player should do.
   - `gm_notes`: the lesson and each event's purpose; never shown to the
     player.
   - `start` and `end`: whole minutes, UTC; mind "Ending after a 1st"
     in `tuning.md`.
   - the sizes, the boxes and their lines: 1 to 8 segments, one server,
     one database; a line from every segment to the server and one from
     the server to the database ("Segments and time zones").
   - each segment: its kind (`self_serve`, or `contract` with its
     accounts), customers, price and time zone, its activity table, its
     journey or journey mix ("Capacity", "The Apdex threshold", "A heavy
     journey"), its satisfaction, churn, acquisition, billing and
     signals models ("What outages cost", "Memory, word of mouth and
     reputation", "Signals", "Contracts and the renewal draw").
   - `economy` ("The reference P&L", "Cash timing"), `availability`
     (`accept_offer` and `decline_offer` when there is an offer),
     `objectives`, `events` ("Marketing pushes", "Offers").
   Leave a parameter out to take its default; set it only when the
   lesson needs another value, and say why in `gm_notes`.

5. **Validate, read the report, iterate.**

   ```
   archgm validate scenarios/<id>/scenario.yaml
   ```

   Exit 0 is valid, 1 invalid, 2 a usage or I/O error. An invalid
   scenario's findings each give a code, the path in the file and, for
   the file stages, the line: fix them all, then run it again. A valid
   one's report gives the idle run (every event, no player action), the
   runway at zero customers, the healthy run (no event, no action),
   each event's tick and how strongly it was felt, and the warnings.
   Iterate until it passes and every warning is either fixed or
   understood and explained in `brief.md`. Check in particular:
   - the idle run is lost when the lesson needs the player to act;
   - the healthy run is won, its settle level is above the churn
     threshold, and its lowest active Apdex is above `adequacy`;
   - each event fired with effect and is felt or unnoticed as declared,
     clearly (an event barely felt is rejected: move it);
   - each offer's accept run ends as the design notes say, beside the
     idle run's outcome;
   - each renewal's drawn value and probability, in the healthy and idle
     runs (`--json`), fit the lesson.

6. **Tune on the author path.** Step a game with the `archgm author`
   commands, in the omniscient view, playing the line you expect to win
   and the line you expect to lose; read `archgm replay --stream` to see
   when satisfaction fell and customers left. Change the scenario and
   validate again until each line ends as the design notes say.
   `tuning.md`, "Tuning on the author path", has the commands.

7. **Stop.** Write the final report into the folder and hand it over:

   ```
   archgm validate scenarios/<id>/scenario.yaml --write
   ```

   It writes `scenarios/<id>/validation.json`. Hand over only a scenario
   whose last validation passed. Tell the owner the lesson, the events,
   the warnings left and why, and what the author path showed. The
   playtest comes next, and it is not yours: the owner starts it, and the
   playtester plays the scenario blind to check that it can be won.

## v0.3's lessons

Each lesson v0.3 can teach, the mechanic that teaches it, and its
tuning note in `tuning.md`:

| Lesson | Mechanic | Tuning note |
|---|---|---|
| A server's night is someone's office hours | several segments, each its `utc_offset` and activity table | "Segments and time zones" |
| A rare, heavy operation is most of the load | `journey_mix` with a heavy journey | "A heavy journey" |
| Customers judge by the worst moment and count incidents | `peak_end`, `remembered_hazard`, `bass` | "Memory, word of mouth and reputation" |
| A business hears of an outage late, before or without monitoring | `delayed_signals`: tickets, mentions, refunds | "Signals" |
| Contracts decide late, on the whole term | a `contract` segment, `logistic_renewal`, `account_renews` | "Contracts and the renewal draw" |
| Cash, not profit, decides survival | `anniversary`, `contract_invoice`, payroll on `last_working_day` | "Cash timing" |
| A launch is a flash crowd on servers sized for normal days | `marketing_push`, announced ahead or not | "Marketing pushes" |
| A deal is a trade-off with a deadline | `opportunity`, its effects and an objective it attaches | "Offers" |

A scenario teaches one of them, or two that meet (a crash at night for
one segment and in office hours for another, heard through tickets).
Every v0.3 mechanic is off unless the scenario selects it: a scenario
that names only v0.1's models plays exactly as v0.1.

## Rules

- Write only in `scenarios/<id>/`. Read anything else (the spec, the
  catalogue, the engine's code, other scenarios), change nothing else.
- A scenario is untrusted input to the engine: at most 1 MiB, no YAML
  anchors, aliases, merge keys, tags or duplicate keys.
- Comments in `scenario.yaml` are welcome; they change nothing in the
  scenario hash.
- Use the terms of `docs/lexicon.md` in the briefing, the notes and
  `brief.md`: the player should leave knowing the words of the trade.
- Every value comes from the brief or from a reason written in
  `brief.md`; none is copied from the template because it was there.
