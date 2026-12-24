# Control the speed: handoff

> **Changes since v0.5**
> - *Changed:* only a critical alert holds or drops the speed ([Held](#held); [Drop to x1](#drop-to-x1): When)
> - *Changed:* the held explanation leads to the window and acknowledges all ([Held](#held): Text; See alerts; Acknowledge all here)
> - *New:* a reported data loss drops the speed once ([Drop to x1](#drop-to-x1): A data loss; [Reason Lines](#reason-lines); [Control the speed: handoff](#control-the-speed-handoff))
> - *Changed:* run until says so ([Run Until](#run-until): Popover text)
> - *Changed:* words that follow from the above ([Flow](#flow); [Routing Rules](#routing-rules): See alerts from held; [Held](#held): Held options; Layout; [Drop to x1](#drop-to-x1): With an alert)
> - *Removed:* ["See rules"](../../versions/v0.5/flows/control-speed/handoff.md#held)

Setting the speed on the ladder, running until a bound, and what the
player sees when the speed is held, dropped to x1, or brought back by a
bound. All of it happens on `screens/game`, in the top bar's speed
group ([handoff](../../screens/game/handoff.md), Top Bar). Why it is
shaped this way: [intent.md](intent.md).

The API: `PUT /v1/games/{id}/speed` with `{speed: 1|10|100|1000|10000}`
or `{speed: "max", until: "month-end" | <instant>}`, the instant in
RFC 3339, UTC; the stream's `speed` messages (status, target, the
run-until bound `until`, the rule ids holding the speed, reason) and
each frame's `speed: {target, achieved}`; the state's speed, `until`
and the rule ids holding it at x1.

The `speed` message's reason gains `offer`: an offer
opened and the speed, above x1, dropped to x1 once
([flows/offers](../offers/handoff.md#arrival), Arrival).

**[v0.6 new]** It gains `data_loss` too: a data loss was reported and the
speed dropped the same way ([Drop to x1](#drop-to-x1): A data loss).

## Flow

```mermaid
flowchart TD
  %% v0.6 changed: critical alerts only, the way to the alerts, a data loss
  A[screens/game: speed control] -->|ladder option| B{held?}
  B -->|no| C[PUT speed n] --> D{answer}
  D -->|accepted| E[option pressed; readout target xn]
  D -->|speed_held| H
  D -->|other refusal| R[refusal line under the speed group]
  B -->|yes| H[held explanation popover]
  A -->|Run until| U{held?}
  U -->|yes| H
  U -->|no| P[run-until popover] -->|Run| V[PUT speed max + until] --> D
  P -->|Cancel / Escape| A
  H -->|last holding alert acknowledged, deleted or resolved| Q[popover closes; options free; speed stays x1]
  H -->|See alerts| T[screens/observability: Alerts section]
  E -->|critical alert fires| X[drop to x1: reason line, alert strip row]
  E -->|bound reached| Y[back at x1: reason line]
  E -->|offer arrives, or a data loss is told| O[drop to x1: its reason line; options free]
  O --> A
  X --> H2[held state] --> A
  Y --> A
```

## Choosing a Speed

- **Ladder options.** "x1", "x10", "x100", "x1000", "x10,000" are
  `.seg-option` buttons. Activating one that is not pressed and not held
  sends `PUT speed {speed: n}`. Activating the pressed one sends
  nothing.
- **While sending.** The whole `.seg-control` has `aria-busy="true"`
  until the answer, and the option sent has `data-sending="true"` (a
  trailing "…", ui_common.css 4.2); a second activation meanwhile is
  ignored (no second send).
- **Accepted.** The pressed option follows the target the server
  reports (the answer, then the `speed` message and frames); the UI
  never presses an option the server did not confirm.
- **Refused.** A refusal shows as a `.field-error` line in place of the
  reason line, worded from `flows/connection` (Refusals in Words), until
  the next speed change. `speed_held` instead opens the held explanation
  ([Held](#held)) listing the alerts the refusal names.
- **No pause.** There is no option below x1 and no pause button;
  leaving is the stop (`flows/leave-and-watch`).

## Run Until

- **Trigger.** The sixth `.seg-option`, "Run until", with
  `aria-haspopup="dialog"`. When not held, activating it opens the
  run-until popover under it (`.popover`, `role="dialog"`,
  `aria-labelledby` its heading); `aria-expanded="true"` while open. It
  is pressed while the target is run until.
- **Popover layout.** The popover's content is one `.stack`: heading,
  text, bound choice, fields, error, then a `.cluster` of Run and
  Cancel (ui_common.css 4.15, popover parts).
- **Popover heading.** `h3.popover-title` "Run until", its words a
  `.term` (the glossary's "run until"). It labels the popover and the
  bound choice.
- **[v0.6 changed]** **Popover text.** A `p`, first line: "As fast as
  this computer allows, until a critical alert fires, an offer arrives, a
  data loss is reported or the bound is reached. Then back to x1."
- **Bound choice.** A `fieldset.stack` with no legend,
  `aria-labelledby` the popover heading, of two radios, each a
  `label.choice` holding its native radio and its words:
  - **End of the month.** "The end of the month", checked by default.
  - **Chosen instant.** "A chosen instant". Choosing it shows two
    `.field`s side by side in a `.cluster`: "Date (UTC)" (`.input`, `type="date"`) and
    "Time (UTC)" (`.input`, `type="time"`, to the minute), with the
    `.field-hint` "The game ends Mon 2027-02-15 · 00:00 UTC; a run
    until a later instant stops there."
    Both start on the current game date and the next whole hour.
  - **Reopened.** Opening the popover while running until shows the
    current bound chosen.
- **Instant check.** Before sending, the UI checks that the chosen
  instant is after the current game time; otherwise the fields get
  `aria-invalid="true"` and a `.field-error`: "Choose an instant after
  the game's current time." An instant at or after the game's end is
  accepted: the run stops at the end, and the game ends
  ([Bound Reached](#bound-reached): The game's end). The server still
  decides, and its refusal (`invalid_params`, `path` `until`, when the
  game moved past the instant meanwhile) shows under the same fields.
- **Run.** `.btn .btn-primary` "Run" sends `PUT speed {speed: "max",
  until: "month-end"}` or `{speed: "max", until:
  "2027-01-19T09:00:00Z"}`, with `aria-busy` while sending. Accepted:
  the popover closes and focus returns to "Run until". Refused: the
  popover stays open with a `.field-error` above its buttons, worded
  from `flows/connection` (Refusals in Words); `speed_held` closes it
  and opens the held explanation.
- **Cancel.** `.btn .btn-quiet` "Cancel", Escape, or a click outside
  closes the popover without sending; focus returns to "Run until".
- **While running.** The reason line reads "Running until the end of
  the month." or "Running until Tue 2027-01-19 · 09:00:00 UTC.", from
  the bound in force (`until` in the state and the `speed` message), so
  a watcher reads the same line. An `until` of `month-end`, or an
  instant at the end of the game's current month, reads "the end of the
  month"; any other instant is written per Formats: Game instant.

## Held

**[v0.6 changed]** While a critical alert, firing and unacknowledged,
holds the speed at x1; a warning never does. The UI
takes the holding alerts from the rule ids the state and the `speed`
messages list, and drops one at once when an `alert` message ends its
hold; it does not decide them.

- **[v0.6 changed]** **Held options.** "x10", "x100", "x1000", "x10,000" and "Run until"
  get `data-held="true"` and `aria-disabled="true"`, and stay
  focusable; they are hatched with an amber edge, and carry no glyph
  of their own. The words are always on screen: every holding alert is
  firing and unacknowledged, so its alert strip row reads "‖ Holds
  speed at x1"; the reason line beside the control says "‖ Held" too
  where it is shown (not in Projection mode below wide).
  Their accessible description is "Held at x1 by a critical alert." "x1"
  stays pressed and is never held.
- **Held while reconnecting.** While reconnecting, a held option keeps
  its held marks (the hold is still the server's last word), its
  description becomes "Reconnecting…" as every control's, and
  activating it does nothing: the held explanation does not open.
- **Held explanation.** Activating a held option opens a `.popover`
  (`role="dialog"`, labelled by its heading) anchored to the control,
  instead of sending:
  - **[v0.6 changed]** **Layout.** One `.stack`: heading, text, the rows, then Acknowledge
    all and See alerts in a `.cluster`.
  - **Heading.** `h3.popover-title` "Speed held at x1"; the word "held"
    is a `.term`.
  - **[v0.6 changed]** **Text.** A `p`: "A critical alert holds the speed at x1 until you
    acknowledge it, delete its rule, or it resolves. Acknowledging does
    not change the speed: choose one afterwards."
  - **Holding alerts.** One `div.popover-row` per holding alert: "▲" + the rule id
    (`.data`, bold), the condition in words (as in the alert strip),
    "fired 14:12:00 UTC", and "Acknowledge" (`.btn .btn-alert
    .btn-sm`), which behaves as the alert strip's Acknowledge.
  - **[v0.6 new]** **Acknowledge all here.** With two rows or more,
    `.btn .btn-alert .btn-sm` "Acknowledge all 3": the rows above name
    them, so it acts at once, on the alerts listed.
  - **[v0.6 changed]** **See alerts.** `.btn .btn-quiet .btn-sm` "See alerts": closes the
    popover and opens the observability window's Alerts section.
  - **Released.** The popover drops each alert's row as it stops
    holding: acknowledged (here or in the strip), its rule deleted, or
    resolved by itself. When no alert holds the speed any more, the
    popover closes, the options lose `data-held`, and focus returns to
    the speed option that opened it, whichever way the last one went.
    Nothing is sent: the player chooses the speed.
- **Held reason line.** While held, when no drop line is showing (the
  alert fired at x1, or the screen was opened on a held game): "‖ Held
  at x1 by alert app-nodata." or "‖ Held at x1 by alerts app-nodata and
  db-nodata." (three or more: "‖ Held at x1 by alerts app-nodata,
  db-nodata and 1 more."). "Held" is a `.term`.

## Drop to x1

- **[v0.6 changed]** **When.** A critical alert fires while the speed is above x1, including
  during run until. The server drops the speed at the firing tick; the
  `speed` message carries the reason.
- **What shows.** At once, without motion on the control: "x1"
  pressed, the faster options held, and the reason line "‖ Dropped to
  x1: alert app-nodata fired." (several: "‖ Dropped to x1: alerts
  app-nodata and db-nodata fired."). The alert strip's row enters with
  its attention (`screens/game`, Alert Strip). The line keeps this text
  for as long as the speed is held, so the cause stays readable for a
  returning player; it changes to the released line when the hold ends.
- **Hold ended by resolution.** When the last holding alert resolves by
  itself, the line keeps naming it and adds when it resolved: "x1 since
  alert app-nodata fired at 03:00:00 UTC. It resolved at 03:25:00 UTC."
  (both times per [Formats](../../screens/game/handoff.md#formats):
  Short time). The same applies after a Held reason line. It stays
  until the player's next speed change, so a player back from an
  interruption sees why the game is at x1 though the strip is empty.
- **Already at x1.** An alert that fires at x1 changes no speed; the
  options become held and the reason line reads as Held.
- **An offer's arrival.** An offer that opens while the
  speed is above x1, run until included, drops it to x1 once; the
  `speed` message's reason is `offer`.
  - **What shows.** At once, without motion: "x1" pressed and the
    reason line "Dropped to x1: an offer arrived.", with no ‖ glyph and
    no held option: nothing holds the speed, and the player may choose
    any speed at once. The offer itself is told by its notice and the
    Offers tab's badge ([flows/offers](../offers/handoff.md#arrival),
    Arrival).
  - **How long.** The line stays until the player's next speed change,
    as a Bound Reached line does, so a player back from an
    interruption sees why the game is at x1.
  - **At x1.** An offer that opens at x1 changes no speed and writes no
    line.
  - **[v0.6 changed]** **With an alert.** When a critical alert fires on the tick an offer opens,
    the server's reason is `alert`, never `offer`: the offer's drop is
    subsumed, and the line is the alert's (the Held line or its drop
    line). The hold is what the player must act on, and the offer has
    its notice and badge.

- **[v0.6 new]** **A data loss.** A data loss the team is told of drops a
  speed above x1 to x1 once, as an offer does; the `speed` message's
  reason is `data_loss`. The reason line reads "Dropped to x1: a data
  loss was reported.", no ‖ glyph, no held option, the same "How long",
  "At x1" and "With an alert" rules. Its critical notice says what was
  lost.
  - **On the same tick.** The server gives one reason, the first of:
    critical alert, data loss, offer. With an offer, the line is the data
    loss's, and the offer keeps its notice and its badge. A warning never
    drops the speed, so it is never the reason here.

## Bound Reached

- **When.** Run until reaches its bound (the end of the month or the
  chosen instant). The server returns the speed to x1 and sends a
  `speed` message with that reason.
- **What shows.** "x1" pressed, and the reason line "Run until reached
  the end of the month. Back at x1." or "Run until reached Tue
  2027-01-19 · 09:00:00 UTC. Back at x1.", naming the last bound the
  screen knew (when it knew none, having opened at that very moment:
  "Run until reached its bound. Back at x1."). It stays until the
  player's next speed change.
- **The game's end.** Run until reaching the game's end ends the game:
  `flows/game-end`, not this line.

## Target and Achieved

- **Readout.** "target x100 · achieved x100" from the latest frame's
  `speed.target` and `speed.achieved` ([Formats](../../screens/game/handoff.md#formats):
  Speed). Run until: "target run until · achieved x41,200".
- **Behind.** A display rule, not a game rule: when the target is a
  ladder speed and the achieved speed has stayed under 90% of it for 2
  seconds of real time, the readout gets `data-behind="true"` and the
  achieved part reads "achieved x612 · behind"; it clears as soon as a
  frame's achieved speed is back at 90% or more. Run until is never
  behind.
- **Behind explained.** The readout's "achieved" term tip, in the
  glossary's "speed" entry, says the machine may deliver less than the
  target and that nothing is lost when it does.

## Reason Lines

The `.speed-reason` line, from the `speed` messages' `reason`, a
closed list, and from the `alert` messages: `alert_released` does not
say how the hold ended, so a release's wording comes from the `alert`
message that ended it (acknowledged, rule deleted or resolved), in
whichever order the two arrive. A release line is written only when no
rule holds the speed any more, by the UI's held set (Held), whichever
of the two messages came first; while others still hold it, the line
is the Held line naming the ones left, or keeps its drop line (Drop to
x1: What shows).

| Reason | Line |
|---|---|
| `join` | "Game resumed at x1." |
| `player`, to a ladder speed | (the line is cleared) |
| `player`, to run until | "Running until the end of the month." / "Running until Tue 2027-01-19 · 09:00:00 UTC." |
| `alert`, the speed was above x1 | "‖ Dropped to x1: alert app-nodata fired." |
| `alert` at x1, or the game opens held | "‖ Held at x1 by alert app-nodata." |
| `alert_released`, by acknowledgement | "Released: alert app-nodata acknowledged. Choose a speed." |
| `alert_released`, by deleting the rule | "Released: rule app-nodata deleted. Choose a speed." |
| `alert_released`, by the alert resolving | "x1 since alert app-nodata fired at 03:00:00 UTC. It resolved at 03:25:00 UTC." |
| `until_reached` | "Run until reached the end of the month. Back at x1." |
| `offer`, the speed was above x1 | "Dropped to x1: an offer arrived." |
| **[v0.6 new]** `data_loss`, the speed was above x1 | "Dropped to x1: a data loss was reported." |
| `leave`, `lease_expired`, `shutdown` | (no line: the screen leaves, or shows Game left or Waiting for its player) |
| `ended` | (no line: the game has ended, `flows/game-end`) |

- **Unknown reason.** A reason the UI does not know clears the line.
- **Not announced.** The reason line is not a live region; the alert
  strip's announcement already says the speed is held.

## Routing Rules

- **Ladder option, free.** Sends the speed; stays on `screens/game`.
- **Ladder option or Run until, held.** Opens the held explanation;
  sends nothing.
- **Run until, free.** Opens the run-until popover.
- **Offer arrives.** The speed drops to x1 and stays
  free; the screen stays as it is and no tab switches. The notice's
  "Read the offer" shows the Offers tab
  ([flows/offers](../offers/handoff.md#routing-rules), Routing Rules:
  Read the offer).
- **[v0.6 changed]** **See alerts from held.** Closes the held
  explanation; opens the observability window's Alerts section
  ([screens/alert-rules](../../screens/alert-rules/handoff.md#opening-the-section)).
- **Refusal not_joined.** The game has no player now: the screen
  re-reads the state and shows Game left (`flows/connection`, Game
  Left).
- **Refusal game_ended.** `flows/game-end`: the result replaces the
  screen.
- **Watching, ended, waiting or game left.** The speed control is
  absent; nothing here applies but the readout and reason line (none at
  all when ended).
- **Reconnecting.** Every option is `aria-disabled` with the description
  "Reconnecting…"; activating one does nothing, and an open popover
  closes.
