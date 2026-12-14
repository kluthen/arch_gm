# Tuning notes

Worked notes for setting a scenario's numbers, for any scenario. The
figures in the examples are the template scenario's (`template.yaml`)
with the customer model at its defaults, and from "Segments and time
zones" on the v0.3 example's (`example-v03.yaml`); the formulas are the
engine's (v0.1's master spec sections 7 to 9, v0.3's sections 6 to 9).
Every figure here is an estimate to aim with: the validation report and
the author path give the real ones, and they decide.

## Where each note is

The notes are split by topic, one file each, in this skill:
`tuning-capacity.md` (load and response), `tuning-money.md` (revenue,
costs and cash), `tuning-customers.md` (what customers feel, remember
and say, pushes and offers), `tuning-hardware.md` (sites, parts and
their failures) and `tuning-data.md` (data, backups, tiers and loss
events). Read the one the block you are setting needs; a
section named in a scenario's comment or another note is in the file
this table gives.

| Section | File |
|---|---|
| Capacity | `tuning-capacity.md` |
| The Apdex threshold | `tuning-capacity.md` |
| What outages cost | `tuning-customers.md` |
| The reference P&L | `tuning-money.md` |
| Ending after a 1st | `tuning-money.md` |
| Cash timing | `tuning-money.md` |
| Segments and time zones | `tuning-capacity.md` |
| A heavy journey | `tuning-capacity.md` |
| Memory, word of mouth and reputation | `tuning-customers.md` |
| Signals | `tuning-customers.md` |
| Contracts and the renewal draw | `tuning-customers.md` |
| Marketing pushes | `tuning-customers.md` |
| Offers | `tuning-customers.md` |
| Tuning on the author path | `tuning.md` (below) |
| Naming boxes | `tuning-data.md` |
| Data growth | `tuning-data.md` |
| Tiers: RPO and RTO | `tuning-data.md` |
| Loss rates | `tuning-data.md` |
| What a backup costs | `tuning-data.md` |
| Policies, tests and the policy editor | `tuning-data.md` |
| Memory and I/O of a heavy journey | `tuning-capacity.md` ("A heavy journey") |
| Presets | `tuning-hardware.md` |
| The shop and shortages | `tuning-hardware.md` |
| Travel and hands | `tuning-hardware.md` |
| Repair delays | `tuning-hardware.md` |
| Arrays and rebuilds | `tuning-hardware.md` |
| The sensor | `tuning-hardware.md` |
| Hardware events | `tuning-hardware.md` |

## Tuning on the author path

The validation report gives the idle and healthy runs. To see how a
player's choices play out, step a game on the author path, in the
omniscient view, and read its replay stream. Keep the saves in a
scratch directory outside the repository; record what you learn in
`brief.md`'s design notes.

```
archgm author new scenarios/<id>/scenario.yaml --save <dir>/game.json
archgm author state <dir>/game.json --view omniscient
archgm author run <dir>/game.json --until app.cpu=nodata --view omniscient
archgm author act <dir>/game.json restart app
archgm author run <dir>/game.json --until for=2h --until 'florists.satisfaction<0.9' --view omniscient
archgm author advance <dir>/game.json 1d
archgm author history <dir>/game.json app.cpu --from 2027-03-17T13:40:00Z --to 2027-03-17T14:00:00Z
archgm author notices <dir>/game.json --since <tick>
archgm author ledger <dir>/game.json
archgm author run <dir>/game.json --until month-end
archgm author result <dir>/game.json --view omniscient
archgm replay <dir>/game.json --verify
archgm replay <dir>/game.json --events
archgm replay <dir>/game.json --stream <dir>/game.ndjson --cadence 1h --view omniscient
```

- `author state --view omniscient` shows each event's drawn time, each
  box's state, and every observable: `<segment>.satisfaction`,
  `journey.apdex`, `<box>.utilisation`, `<box>.response` and the rest.
  The player view, the default, shows what the player could know.
- `author run` stops after the first tick at which any `--until`
  condition holds, or at the game's end: `time=<instant>`, `for=<duration>`,
  `day-end`, `month-end`, `notice>=warning`, `alert`, a metric threshold
  (`app.cpu>80`), a metric gap (`app.cpu=nodata`), `customers<9`,
  `cash<100.00`, or with `--view omniscient` any observable
  (`journey.apdex<0.85`). A condition that already holds stops the run
  at the next check.
- `author act` and `author alert` act as a player would at the save's
  tick: play the line a good player takes (an alert rule on
  `app.cpu=nodata`, a restart when it fires) and the line a careless one
  takes, and check that the first wins and the second loses.
- `replay --stream` writes the game as NDJSON: one `frame` per
  `--cadence` of game time with each observable's min, max, mean and
  last over the span, plus every `notice`, `action`, `alert`, `ledger`
  message and the `end`. Read it to see when satisfaction fell, how far,
  and when customers left.
- Each command loads the save, does one thing and writes it back, so the
  same sequence of commands always gives the same game.
