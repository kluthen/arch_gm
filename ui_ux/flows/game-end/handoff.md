# Game end: handoff

What happens when a game ends: the result replaces the game screen,
the final game screen stays reachable read-only, and an ended game is
reviewed from home. The reasoning is in [intent.md](intent.md).
Screens: [game](../../screens/game/handoff.md),
[result](../../screens/result/handoff.md),
[home](../../screens/home/handoff.md).

## Flow

```mermaid
flowchart TD
  playing[game, playing or watching] -->|stream sends end| result[result]
  home[home] -->|Review on an ended game| result
  home -->|Resume refused with game_ended| result
  reopen([/games/id opened with this tab's lease, game found ended]) --> result
  reconnect([game screen reconnecting, game found ended]) --> result
  result -->|See the final game screen| final[game, Ended: read-only]
  final -->|Ended banner: See the result| result
  result -->|Back to games| home
  link([/games/id opened without a lease, game ended]) --> final
```

## The Live End

- **Trigger.** The stream's `end` message, which carries the result.
  It arrives once; the frames and notices before it (the
  `objective_failed` and `game_ended` notices among them) are applied
  as usual first.
- **Replace.** The UI replaces `/games/{id}` with `/games/{id}/result`
  in the history (proposed: replace, not push, so Back does not return
  to a screen that has just been superseded) and shows the result from
  the `end` message, with no loading.
- **For a watcher too.** A tab watching the game does the same: the
  result replaces the watched screen.
- **What closes.** Any open drawer, popover, dialog or term tip on the
  game screen closes with it; an unsent form is dropped (the game can
  no longer change). An action the player sent at the same moment comes
  back refused with `game_ended` and is not shown: the result says
  everything.
- **The lease.** The tab forgets the game's lease (a lease on an ended
  game holds nothing). No leave is sent.
- **Focus.** On the result's outcome heading ("Won" or "Lost").
- **In a background tab.** The same; the tab's title becomes the
  result's ("Lost · first-server-2 · arch_gm").

## The Final Game Screen

- **Reached from the result.** "See the final game screen" opens
  `/games/{id}`, which shows the game as it was at its last tick, in the
  game screen's Ended state: read-only, every control that changes the
  game absent, the stream's last frame shown, the decorative dots
  still.
- **Ended banner.** The game screen's ended banner (`.banner-ended`,
  copy in the game screen's handoff, States: Ended) carries a "See the
  result" link to `/games/{id}/result`. That is the way back.
- **Reads still work.** Selecting a box, its history, the costs, the
  customers, the alert log and the notices all read as usual; the
  briefing drawer opens, without its running note.

## Reviewing Later

- **From home.** An ended game's row offers "Review" →
  `/games/{id}/result`, read with `GET /v1/games/{id}/result`.
- **Ended while away.** The player's game ended while they were not on
  its screen (a tab closed at speed: the game runs on for up to 30
  seconds). They find it one of four ways, and each lands on the
  result:
  - **While reconnecting.** The game screen's reconnection finds the
    game ended, by its state or after its lease was refused
    (`flows/connection`, Game Left; Routing Rules): the result opens
    as at a live end, except that no `end` message brought it: the
    result is read, with its Loading state (`screens/result`, States:
    Loading).
  - **On home.** The row says "Ended · lost" or "Ended · won" with its
    reason, and offers Review.
  - **Resume from a stale row.** `game_ended` on join: the result opens,
    not an error.
  - **Reopening the game's address.** `/games/{id}` reloaded or reopened
    while the tab still holds the game's lease, and the game found
    ended: the result opens in its place (proposed), as at a live end,
    except that it is read, with its Loading state (`screens/result`,
    States: Loading).

## Routing Rules

- **End message.** On the game screen, playing or watching:
  `/games/{id}/result`, replacing the history entry.
- **See the final game screen.** From the result: `/games/{id}`, Ended
  state.
- **See the result.** From the Ended banner: `/games/{id}/result`.
- **Back to games.** From the result: `/`.
- **Review.** From home's ended row: `/games/{id}/result`.
- **Resume, game ended.** From home: `/games/{id}/result`.
- **Ended game, tab holds its lease.** `/games/{id}` opened and the game
  found ended: `/games/{id}/result` (proposed); the lease is forgotten.
- **Ended while reconnecting.** The game screen's reconnection finds the
  game ended (`flows/connection`, Routing Rules): `/games/{id}/result`,
  replacing the history entry; the lease is forgotten.
- **Ended game, no lease.** `/games/{id}` opened by a link, a watcher's
  reload, or the result's button: the game screen in its Ended state.
- **Result of a game not ended.** `/games/{id}/result` for a game still
  waiting or being played: the result screen's Not ended state, with
  "Open the game".
