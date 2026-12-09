# Alerts: handoff

Setting an alert rule, seeing it listed, its alert firing, acknowledging
it, deleting the rule, the alert resolving by itself and firing again,
and the alert log. Why it is shaped this way: [intent.md](intent.md).

Screens: [screens/alert-rules](../../screens/alert-rules/handoff.md)
(the "Alerts" tab), [screens/game](../../screens/game/handoff.md)
(regions `topbar`, `alert-strip`, `map`, `rail-tabs`),
[screens/box-details](../../screens/box-details/handoff.md) (the Box tab
and its History Chart). The speed control's side of each step is
[flows/control-speed](../control-speed/handoff.md); the refusals' words
are [flows/connection](../connection/handoff.md) (Refusals in Words).

The server decides everything about an alert: whether a condition is
valid, when it fires and resolves, what holds the speed. The UI sends
the player's actions and shows the state the stream and the rules
endpoint report; it never infers a state change of its own.

## Flow

```mermaid
flowchart TD
  T["alert-rules: Rules view"] -->|New rule| F["alert-rules: rule form"]
  B["box-details: New rule on this box"] -->|game opens the Alerts tab| F
  F -->|required field empty| F
  F -->|Set rule| S{server}
  S -->|refused| F
  S -->|applied| R["rule listed, alert resolved"]
  S -->|applied, condition already holds| X
  R -->|condition holds at an evaluation| X["alert firing, not acknowledged"]
  X --> G["game: alert-strip row, speed x1 and held, map box marked, tab badge"]
  X -->|Acknowledge: alert-strip, Alerts tab or held explanation| K["alert firing, acknowledged"]
  X -->|condition false at an evaluation| R
  K -->|condition false at an evaluation| R
  R & X & K -->|Delete, confirmed| D["rule gone, its alert resolved"]
  X -.->|every change| L["alert-rules: Log view"]
```

What the screen shows in each state of an alert:

| Alert | Alert strip | Speed | Map box (box-metric rule) | Rule's chip | Tab badge |
|---|---|---|---|---|---|
| resolved | no row | not held by it | default edge | "● RESOLVED" | not counted |
| firing, not acknowledged | a row | held at x1 | `data-alert="firing"` | "▲ FIRING" | counted |
| firing, acknowledged | no row | not held by it | `data-alert="acknowledged"` | "△ FIRING · ACKNOWLEDGED" | not counted |

## Setting a Rule

- **Where it starts.** "New rule" in the Alerts tab's Rules view, or
  "New rule on this box" in the Box tab, which opens the Alerts tab with
  the form and that box's CPU chosen
  ([screens/alert-rules](../../screens/alert-rules/handoff.md), Opening
  the Tab: Open the form with an observable).
- **Composing.** The player chooses what to watch, a condition and a
  value; the form proposes a rule id and shows the sentence and the raw
  condition (screens/alert-rules, Composing the Condition).
- **Sending.** "Set rule" checks only that the required fields are
  filled, then sends `POST /v1/games/{id}/alerts` `{rule, condition}`
  with the composed condition, and turns busy.
- **Applied.** The rule is an action applied at the game's next tick.
  When the stream reports it (the `action` message for it), the UI
  reads the rules again, the form closes, the rule takes its place in
  the list in order of id, and focus moves to it. The count goes up by
  one.
- **Fires at once.** A rule whose condition already holds when it is set
  fires at the tick it is created: the same tick lists it as firing, and
  everything in An Alert Fires follows. The UI shows it as it comes; it
  never warns beforehand (the form's "Now" line shows the value, not a
  verdict).
- **Refused.** The form stays open with what the player wrote; the
  refusal shows under the field it concerns (see
  [Refusals](#refusals)). Nothing is retried.
- **At the limit.** At the server's `limit` (32 rules in v0.2) "New
  rule" is unavailable and says why;
  a `too_many_rules` refusal can still arrive if the limit was reached
  while the form was open.

## Seeing the Rules

- **The rule list.** Every rule, in order of id, with its alert's state
  chip, its condition in words and raw, the observed value and since
  when; a hold line on an unacknowledged firing one; Acknowledge on an
  unacknowledged firing one; Delete on every one.
- **Live.** Each `alert` message on the stream updates its rule's chip,
  observed value, "since", hold line and buttons in place; rules never
  move.
- **Thresholds on the charts.** A threshold rule (any condition but
  "has no data") is drawn as a dashed line on its observable's history
  chart, wherever that chart is shown, labelled with its rule id (the
  chart is specified in
  [screens/box-details](../../screens/box-details/handoff.md), History
  Chart). A rule deleted removes its line.

## An Alert Fires

The stream's `alert` message (state firing) and its `speed` message
(reason `alert`, with the rule among those holding the speed)
arrive for the same tick, in either order; the UI applies both and
depends on neither order.

- **The strip.** A row enters the game screen's alert strip
  ([screens/game](../../screens/game/handoff.md), region `alert-strip`):
  the "▲ ALERT" tag, the rule id, the condition, the observed value, the
  time it fired, "Holds speed at x1", "Acknowledge" and "Rules". Its
  attention runs once ([motion.md](../../motion.md), Alert Attention).
  The strip announces it to assistive technology; the Alerts tab does
  not.
- **The speed.** The speed drops to x1 and is held: the faster options
  and run until show as held, naming the rule
  ([flows/control-speed](../control-speed/handoff.md)).
- **The map.** For a rule on `<box>.cpu` or `<box>.mem`, that box's
  outline turns firing (`data-alert="firing"`) and pulses with the
  strip's attention; its gauge for that metric turns `data-state="alert"`.
  A rule on a business figure marks no box.
- **The tab.** The "Alerts" tab's `.tab-badge-alert` counts the alerts
  firing and not acknowledged. The rule's chip reads "▲ FIRING", its
  hold line and Acknowledge appear.
- **The background tab.** While the browser tab is in the background,
  its title starts with the count of firing, unacknowledged alerts
  ([screens/game](../../screens/game/handoff.md)).
- **The log.** A "▲ fired" entry at the top of the alert log.
- **Several at once.** Each alert gets its own strip row, up to
  `--alert-rows-max`, then "+n more firing"; the speed stays held while
  any of them is firing and not acknowledged.

## Acknowledging

- **Three places, one request.** "Acknowledge" on the alert's strip row,
  on its rule in the Alerts tab, or beside it in the held explanation
  (the speed control's popover) sends `POST
  /v1/games/{id}/alerts/{rule}/ack`. It never asks. The button pressed
  turns busy; the others for the same alert stay as they are.
- **Applied.** When the stream's `alert` message reports it
  acknowledged: the strip row leaves (no exit animation), the rule's
  chip reads "△ FIRING · ACKNOWLEDGED" and its hold line and Acknowledge
  go, the map box's edge turns dashed (`data-alert="acknowledged"`), the
  gauge stays `data-state="alert"` (the alert still fires), the tab
  badge counts one less, and the log gains "△ acknowledged".
- **The speed is released, not restored.** If no other alert is firing
  unacknowledged, the speed options stop being held, and the speed
  stays at x1: the player chooses a speed again. The speed control
  says so ([flows/control-speed](../control-speed/handoff.md)). With
  another alert still firing unacknowledged, the speed stays held,
  naming the ones left.
- **No more notifications.** An acknowledged alert never returns to the
  strip and cannot fire again until it has resolved.
- **Focus.** In the Alerts tab, focus goes to the rule's id
  (screens/alert-rules, Focus and Keyboard: After acknowledging). From
  the strip and the held explanation, as their own screens say.

## Deleting a Rule

- **Only in the Alerts tab.** "Delete" on a rule asks inline; the
  question says what will happen: the alert resolves, and, for an
  unacknowledged firing one, stops holding the speed. "Delete" confirms
  and sends `DELETE /v1/games/{id}/alerts/{rule}`.
- **Applied.** When the stream's `alert` message reports the rule
  deleted: the rule leaves the list, the count goes down by one, a
  strip row for it leaves, the map box and gauge lose its marks, its
  threshold leaves the charts, and the log gains "rule deleted".
- **The speed.** Deleting an unacknowledged firing rule releases the
  speed as Acknowledging does: not held by it any more, still at x1.
- **Not undone.** Setting the rule again is the player's choice, through
  the form, as a new rule.

## Resolving by Itself

- **Applied.** When the stream's `alert` message reports the alert
  resolved: the rule's chip reads "● RESOLVED" with the observed value
  and the time it resolved; a strip row for it leaves; the map box and
  gauge return to their default; the tab badge counts one less if it
  was counted; the log gains "● resolved".
- **The speed.** An unacknowledged alert that resolves stops holding the
  speed; the speed stays at x1 until the player sets it. The held
  explanation drops the alert, and closes when no alert holds the speed
  any more. When it was the last holding alert, the speed control's
  reason line keeps naming it and says when it resolved
  ([flows/control-speed](../control-speed/handoff.md#drop-to-x1): Hold
  ended by resolution), so a player back from an interruption sees why
  the game is at x1 even though the strip is empty.
- **While a control was in use.** If the player was about to
  acknowledge it, the Acknowledge button disappears; focus, if it was
  on it, goes to the rule's id.

## Firing Again

- **Only after resolving.** A firing alert, acknowledged or not, does
  not fire again while its condition keeps holding. Once it has
  resolved, the next evaluation where the condition holds fires it
  anew: a new strip row with its attention, the speed dropped to x1 and
  held, everything in An Alert Fires.
- **An acknowledged alert that keeps firing** stays "△ FIRING ·
  ACKNOWLEDGED" for as long as its condition holds, with no strip row,
  however long that is.

## The Alert Log

- **Reached from the rules.** The Alerts tab's "Log" view: every
  firing, resolution, acknowledgement and deleted rule, newest first,
  with its time, rule id, change and observed value.
- **Complete after a reconnection.** On every connection, the first
  included, the UI reads the alert log journal as every journal is read
  ([flows/connection](../connection/handoff.md#connecting), Connecting:
  Then the reads; Apply), then follows the stream's `alert` messages;
  entries missed while disconnected take their place in tick order.
- **Readable by everyone.** In Watching and Ended, the log is complete
  and the rules readable.

## Refusals

Words: [flows/connection](../connection/handoff.md), Refusals in Words.
Where they show: next to the control that caused them; the UI never
retries.

- **invalid_params.** Set, `path` `rule` (a malformed rule id): under
  Rule id.
- **invalid_condition.** Set: under the form's Value, or under
  Condition for "has no data".
- **unknown_observable.** Set: under Watch.
- **rule_exists.** Set: under Rule id.
- **too_many_rules.** Set: above the form's buttons.
- **no_such_rule.** Acknowledge or Delete: under the rule's actions, or
  beside the strip's or the held explanation's Acknowledge.
- **not_firing.** Acknowledge: as no_such_rule.
- **already_pending.** Any alert action: beside the control.
- **not_joined.** Any alert action: beside the control; the game is no
  longer this tab's, and the game screen shows Game left (Routing
  Rules: Not joined).
- **game_ended.** Any alert action: the game screen gives way to the
  result (Routing Rules: Game ended).
- **Unknown code.** The server's own message, beside the control.
- **Already explained.** A refusal of an Acknowledge or a Delete whose
  control has already gone (the stream reported the alert acknowledged,
  resolved or deleted before the refusal arrived) is not shown: the
  screen already says what happened.

## Routing Rules

- **Strip's Rules.** "Rules" on an alert strip row: the game screen
  opens the Alerts tab, which shows that rule (screens/alert-rules,
  Opening the Tab: Open on a rule).
- **More firing.** "+n more firing" under the strip: the Alerts tab,
  Open on the firing rules.
- **See rules.** "See rules" in the held explanation: the Alerts tab,
  Open on the firing rules; the explanation closes.
- **New rule on this box.** In the Box tab: the Alerts tab, Open the
  form with an observable.
- **Acknowledge stays put.** Acknowledging from the strip, the tab or
  the held explanation changes no tab and opens nothing.
- **Not joined.** A `not_joined` refusal: the game screen's Game left
  state ([flows/connection](../connection/handoff.md)).
- **Game ended.** A `game_ended` refusal, or the stream's `end` message
  while the form is open or an alert fires: the result
  ([flows/game-end](../game-end/handoff.md)); an unsent draft is
  discarded.
- **Watching or ended.** The game screen shows no alert controls: no
  "New rule", form, Acknowledge or Delete in the tab, and no Acknowledge
  in the strip; "Rules" and "+n more firing" still open the tab to read.
- **Reconnecting.** The alert controls stay in place and wait
  (`aria-disabled`, "Reconnecting…"); nothing routes until the
  connection is back.
