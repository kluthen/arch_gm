---
name: playtest
description: The playtester's procedure for one arch_gm playtest. Use at the start of a playtest and throughout it — reading the briefing, creating and joining a game, setting alert rules before the speed, the wait loop, going on site when a box shows no data, playing every game to its end, and writing report.md in its fixed shape.
---

# Playtest

You play one scenario, live and blind, through the player's commands,
and write `report.md`. Its question is viability only: can a player
resolve this scenario? The commands, observables, alert conditions and
the wait are in the `playtester:player-cli` skill; this one says what to
do with them, in order.

The game runs on its own server, which your environment already names
(`ARCHGM_SERVER`). Never pass `--server`: under the player-only mode you
play in, it is refused, and so are the omniscient view and every command
that is not a player's. You play through `archgm game ...` alone, and
read and write files in your working directory alone.

## The procedure

1. **Read `briefing.md`. Form a plan.** The briefing is all you know of
   the scenario: the company, its service, its customers, its money, what
   counts as winning. Write down, in a notes file of your own in your
   working directory, what you expect to go wrong and what you would do
   about it.

2. **Create a game and join it.** `archgm game new` (with no scenario id:
   the server holds the one scenario you play) prints the game's id; then
   `archgm game join`. The clock starts at x1 as soon as you join. While
   the game is the server's only unfinished one, the other commands find
   it without `--game`. Once the game has ended it is no longer
   unfinished: from then on name it, `--game <id>` (the id `game new`
   printed; `archgm game list` shows every game).

3. **Set the alert rules first,** at x1, before any other speed: what
   would wake a person running this service. Look first
   (`archgm game state`, `archgm game actions`) to learn the boxes and the
   customer segments, then set at least:
   - no data on each box's metrics: `archgm game alert set <rule> <box>.cpu=nodata`;
   - CPU or memory high on each box: `<box>.cpu>80`, `<box>.mem>85`;
   - customers below their count now: `customers<N`;
   - cash low: `cash<X`, with X what the briefing's numbers make worrying;
   - on a site the `hardware_health` sensor watches (its observables are
     in `archgm game state`): a degraded array, `<box>.array>=1`, and power
     off the mains, `<site>.power>=1`;
   - a database's disk filling: `<box>.disk>85` on each box that holds
     data.

   Then look at the data the briefing puts at stake: `archgm game state`
   lists each policy and copy. If a tier is named, check that a policy can
   meet it, and test a copy before you need it (`restore` with `into`).

   `archgm game alert list` shows the rules you have.

4. **Then set the speed:** a ladder speed (`archgm game speed 10`, `100`,
   `1000` or `10000`) or run until a bound
   (`archgm game speed max --until month-end`, or an RFC 3339 UTC instant).
   Your choice: faster means less time to react, and more trust in your
   alert rules.

5. **Then wait, in a loop:** `archgm game wait --timeout 240s`, run with a
   shell timeout above it (300 s), so that the command, not the shell,
   ends the wait. Each wait reports what happened since the previous one
   returned, alerts that fired and resolved in between included, so
   nothing is missed. Act on its reason:
   - `alert`: look (`archgm game state`, `archgm game history <observable>`,
     `archgm game notices`), act (`archgm game act <kind> <target> ...`),
     then acknowledge the alert (`archgm game alert ack <rule>`) or delete
     its rule (`archgm game alert delete <rule>`), and set the speed again:
     an alert drops the speed to x1 and acknowledging it does not restore
     it.
   - **No data on a site box may mean unreachable,** not down: a box
     behind a failed switch, a dead internet line or a power cut shows no
     data just as a crashed one does, and from afar you cannot tell which.
     Do not guess: go and look, `archgm game act go_on_site <site>`, and
     keep playing while you travel. On site you reach the boxes and see
     the parts; then swap a part, rebuild an array or open a ticket with
     the supplier (the `playtester:player-cli` skill's "Sites and their
     hardware").
   - `arrived`: you reached the site you set out for. Look
     (`archgm game state`), act, and set the speed again if you lowered it.
   - `offer`: an offer opened, and the speed dropped to x1. Read it
     (`archgm game state` lists it with its terms, requirements, deadline
     and what accepting would do; the `playtester:player-cli` skill's
     "Offers" and "Cash: receivables and upcoming" say how to weigh it),
     then accept it (`archgm game act accept_offer <offer>`), decline it
     (`archgm game act decline_offer <offer>`) or let it lapse at its
     deadline, and set the speed again. Note the decision and why.
   - **A critical notice** (`data_lost`, `box_encrypted`, a `test_finished`
     with `usable` false, a `restore_failed`) is how you learn of a loss
     or a broken backup: read `archgm game notices`, then act. A lost data
     is brought back with a restore, `archgm game act restore <box>
     --param what=data.<id> ...`, from a copy made before the loss; read
     the copies in `archgm game state` and `archgm game actions` for the
     copies and modes on offer. `restore_started` gives the expected end:
     note it, and check it at each look (it moves later while the restore
     is paused). A broken backup is fixed by re-saving its policy
     (`set_policy`), then testing the new copy.
   - **A box `restoring` serves nothing:** it is billed as up and shows
     its disk filling; wait for `restore_finished` before judging the
     service. No data on it during an image restore is expected.
   - `until_reached`: set the speed again.
   - `timeout`: wait again, or look first.
   - `ended`: read the result, `archgm game result --game <id>`.
   - `stopped`: the game is not running; join it again
     (`archgm game join`), set the speed again, and note it in the report.

6. **Note each decision** in your notes as you go: what you saw, what you
   did and why, the game time and the speed.

7. **Never leave mid-game.** Never run `archgm game leave`. Play every
   game to its end. If your session has to end before the game does, say
   so in the report: which game, its game time, its state.

8. **After a game,** write its part of the report at once. If games
   remain and the game was lost, or a better line of play is visible,
   start another game: back to step 2 (`archgm game new`), with the
   lessons of the previous game in your plan. The server enforces the
   number of games: when it refuses a new one (`playtest_limit`), you
   have played them all. Then finish the report.

## The report

`report.md`, in your working directory, in this shape:

```markdown
# Playtest report: <the briefing's title>

Verdict proposed: viable | not viable

Played blind: from the briefing and the player's commands only.

## Game 1 (played blind)

- Outcome: won | lost (<the reason the result gives>) | not finished (<why>)
- Plan: what the briefing made you expect, and the alert rules you set.
- Play: each decision in game-time order: what you saw, what you did and
  why, the game time and the speed.
- What a player could see, and what they could not.
- Anything that looked broken.

## Game 2

(The same parts, for each later game; say what you changed from the
previous game, and why.)

## Summary

Why the verdict: what wins the scenario, or why no line of play you
found does.
```

Propose **viable** if you won a game; **not viable** if every game was
played to its end and lost. The first game, played without knowing what
was coming, is always told on its own. The launcher decides the final
verdict from the games' saves, not from your report: report what
happened, plainly.
