---
name: player-cli
description: The arch_gm player's commands and what they show — commands, actions, observables, alert rules and their conditions, the wait, notices, and the player's advice. Use whenever playing an arch_gm game through `archgm game ...`, before writing a command, an alert condition or an action, and whenever an answer or a refusal needs reading.
---

# The player's command line

Everything a player can do and see goes through `archgm game ...`, one
request to the game's server per command. The full reference is
`reference.md`, beside this file; it is generated from the game itself,
so it is exact. Read the section you need before you use it:

| Section of `reference.md` | Read it for |
|---|---|
| Commands | every `archgm game` command and its options, the exit statuses, how the server and the game are found, how durations and parameters are written |
| Actions | the actions a player may meet (`archgm game act <kind> <box> ...`), their parameters, and what a player sees of them |
| Observables | every quantity a player can see, its name and unit, and the sensors that grant the technical ones |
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
