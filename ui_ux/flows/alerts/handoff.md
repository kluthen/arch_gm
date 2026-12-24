# Alerts: handoff

> **Changes since v0.5**
> - *Changed:* rules are set from a graph or the window's Alerts section, up to two at once ([Flow](#flow); [Setting a Rule](#setting-a-rule))
> - *New:* a warning's own path: it notifies and holds nothing ([A Warning Fires](#a-warning-fires))
> - *New:* a rule whose figure stops ([The Figure Stops](#the-figure-stops))
> - *New:* every critical alert acknowledged at once ([Acknowledging](#acknowledging): All at once)
> - *Changed:* a critical alert's strip row and marks ([An Alert Fires](#an-alert-fires); [Seeing the Rules](#seeing-the-rules): Thresholds on the charts)
> - *Changed:* resolving, and where a refusal shows ([Resolving by Itself](#resolving-by-itself): Applied; [Refusals](#refusals): invalid_params; invalid_condition; unknown_observable; not_monitored; rule_exists)
> - *Changed:* where each link leads ([Routing Rules](#routing-rules))
> - *Changed:* words that follow from the above ([Flow](#flow); [An Alert Fires](#an-alert-fires): The strip; The map; The badge; The background tab; The log; Several at once; [Alerts: handoff](#alerts-handoff); [Acknowledging](#acknowledging): Focus; One request, wherever; Applied; [Deleting a Rule](#deleting-a-rule): In the window only; [Firing Again](#firing-again): An acknowledged alert that keeps firing; [The Alert Log](#the-alert-log): Reached from the rules; [Routing Rules](#routing-rules): Acknowledge stays put)
> - *Removed:* the routes to the [Alerts tab](../../versions/v0.5/flows/alerts/handoff.md#routing-rules)

Setting an alert rule, seeing it listed, its alert firing, acknowledging
it, deleting the rule, the alert resolving by itself and firing again,
and the alert log. Why it is shaped this way: [intent.md](intent.md).

**[v0.6 changed]** Screens: [screens/alert-rules](../../screens/alert-rules/handoff.md)
(the window's Alerts section and the alert form),
[screens/observability](../../screens/observability/handoff.md) (the
graphs alerts are set on), [screens/game](../../screens/game/handoff.md)
(regions `topbar`, `alert-strip`, `map`),
[screens/box-details](../../screens/box-details/handoff.md) (the Box tab,
and the History Chart). The speed control's side of each step is
[flows/control-speed](../control-speed/handoff.md); the refusals' words
are [flows/connection](../connection/handoff.md) (Refusals in Words).

The server decides everything about an alert: whether a condition is
valid, when it fires and resolves, what holds the speed. The UI sends
the player's actions and shows the state the stream and the rules
endpoint report; it never infers a state change of its own.

## Flow

```mermaid
flowchart TD
  %% v0.6 changed: the entries, one rule per level, warnings, a stopped figure
  T["alert-rules: Rules view"] -->|New alert| F["the alert form"]
  C["observability: a graph"] -->|Set an alert| F
  B["box-details: Set an alert"] -->|window opens on the box| F
  F -->|required field empty| F
  F -->|Set alert: one request per level| S{server}
  S -->|refused| F
  S -->|applied| R["rule listed, alert resolved"]
  S -->|applied, condition already holds| X
  R -->|condition holds at an evaluation| X["alert firing, not acknowledged"]
  X -->|critical| G["game: alert-strip row, speed x1 and held, map box marked, badge"]
  X -->|warning| W["game: warnings line, map box marked, badge; speed unchanged"]
  R -->|its figure stops| N["cannot judge: figure stopped"]
  N -->|figure read again| R
  X -->|Acknowledge: alert-strip, a graph, Alerts section or held explanation| K["alert firing, acknowledged"]
  X -->|condition false at an evaluation| R
  K -->|condition false at an evaluation| R
  R & X & K -->|Delete, confirmed| D["rule gone, its alert resolved"]
  X -.->|every change| L["alert-rules: Log view"]
```

What the screen shows in each state of an alert:

| **[v0.6 changed]** Alert | Alert strip | Speed | Map box (a box's figure) | Rule's chip | Badge |
|---|---|---|---|---|---|
| resolved | no row | not held by it | default edge | "● RESOLVED" | not counted |
| **[v0.6 changed]** critical, firing, not acknowledged | a row | held at x1 | `data-alert="firing"` | "▲ CRITICAL · FIRING" | "▲" count |
| **[v0.6 new]** warning, firing, not acknowledged | the warnings line | unchanged | `data-alert="warning"` | "! WARNING · FIRING" | "!" count |
| **[v0.6 changed]** firing, acknowledged | no row | not held by it | `data-alert="acknowledged"` | "△ CRITICAL · ACKNOWLEDGED" or "△ WARNING · ACKNOWLEDGED" | "△" count |
| **[v0.6 new]** not firing, its figure stopped | nothing | unchanged | default edge, its gauge "■ stopped" | "■ FIGURE STOPPED" | not counted |
| **[v0.6 new]** firing, its figure stopped | its row or line, "■ stopped" | as before the stop | as before the stop, its gauge "■ stopped" | its firing chip and "■ FIGURE STOPPED"; a "has no data" rule, its firing chip alone | counted as before |
| **[v0.6 new]** not firing, its monitoring cancelled | nothing | unchanged | default edge, its gauge "⊘ not monitored" | "⊘ NOT MONITORED" | not counted |
| **[v0.6 new]** firing, its monitoring cancelled | its row or line, "⊘ not monitored" | a critical one holds x1 until acknowledged or deleted | as before, its gauge "⊘ not monitored" | its firing chip and "⊘ NOT MONITORED" | counted as before |

## Setting a Rule

- **[v0.6 changed]** **Where it starts.** "Set an alert" on a graph, the
  usual way; "Set an alert" in the Box tab, which opens the window on
  that box with the form open; "Set an alert" on a figure without a graph
  (a hardware status, the outside check's answer, a backup's figure),
  which opens the form in the Alerts section; or "New alert" there.
- **[v0.6 changed]** **Composing.** The player chooses what to watch
  (settled, from a graph), each minute or an average, a condition, and a
  warning value, a critical value or both; the form proposes the rule ids
  and shows a sentence per level
  ([screens/alert-rules](../../screens/alert-rules/handoff.md#alert-form)).
- **[v0.6 changed]** **Sending.** "Set alert" checks only that the required fields are
  filled, then sends `POST /v1/games/{id}/alerts` once per level filled,
  with its condition, its level and its average (the fields' names are
  the server's), and turns busy.
- **[v0.6 new]** **Half refused.** One level accepted and one refused:
  the accepted rule stands; the refused one stays in the form with its
  words.
- **Applied.** The rule is an action applied at the game's next tick.
  When the stream reports it (the `action` message for it), the UI
  reads the rules again, the form closes, the rule takes its place in
  the list in order of id, and focus moves to it. The count goes up by
  one.
- **[v0.6 changed]** **Fires at once.** A rule whose condition already holds when it is set
  fires at the tick it is created: the same tick lists it as firing, and
  everything in An Alert Fires follows. The UI shows it as it comes; it
  never warns beforehand (the form's "Latest minute" line shows the value, not a
  verdict).
- **Refused.** The form stays open with what the player wrote; the
  refusal shows under the field it concerns (see
  [Refusals](#refusals)). Nothing is retried.
- **[v0.6 changed]** **At the limit.** At the server's `limit`, "New
  alert" and "Set an alert" are unavailable and say why;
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
- **[v0.6 changed]** **Thresholds on the charts.** A threshold rule (any condition but
  "has no data") is drawn as a line on its observable's history
  chart, wherever that chart is shown, dashed for a critical alert,
  dotted for a warning, labelled with its value (the
  chart is specified in
  [screens/box-details](../../screens/box-details/handoff.md), History
  Chart). A rule deleted removes its line.

## An Alert Fires

**[v0.6 changed]** This section is a critical alert's; a warning's is
[A Warning Fires](#a-warning-fires).

The stream's `alert` message (state firing) and its `speed` message
(reason `alert`, with the rule among those holding the speed)
arrive for the same tick, in either order; the UI applies both and
depends on neither order.

- **[v0.6 changed]** **The strip.** A row enters the game screen's alert strip
  ([screens/game](../../screens/game/handoff.md), region `alert-strip`):
  the "▲ CRITICAL" tag, the rule id, the condition, the observed value, the
  time it fired, "Holds speed at x1", "Acknowledge" and "Graph". Its
  attention runs once ([motion.md](../../motion.md), Alert Attention).
  The strip announces it to assistive technology; the window does
  not.
- **The speed.** The speed drops to x1 and is held: the faster options
  and run until show as held, naming the rule
  ([flows/control-speed](../control-speed/handoff.md)).
- **[v0.6 changed]** **The map.** For a rule on a box's figure, that box's
  outline turns firing (`data-alert="firing"`) and pulses with the
  strip's attention; its gauge for that figure, when pinned, turns
  `data-state="alert"`.
  A rule on a business figure marks no box.
- **[v0.6 changed]** **The badge.** The view switch's Observability option counts the
  critical alerts firing and not acknowledged. The rule's chip reads "▲
  CRITICAL · FIRING", its hold line and Acknowledge appear, on its graph
  and in the Alerts section.
- **[v0.6 changed]** **The background tab.** While the browser tab is in the
  background, its title starts with the count of critical alerts firing
  and not acknowledged
  ([screens/game](../../screens/game/handoff.md)).
- **[v0.6 changed]** **The log.** A "▲ critical fired" entry at the top of the alert log.
- **[v0.6 changed]** **Several at once.** Each alert gets its own strip row, up to
  `--alert-rows-max`, then "+n more critical"; the speed stays held while
  any of them is firing and not acknowledged.

## A Warning Fires

**[v0.6 new]**

- **The line.** The strip's one warnings line shows it, or counts it
  with the others
  ([screens/game](../../screens/game/handoff.md#alert-strip): Warnings
  line). No attention, no pulse on the map.
- **The speed.** Unchanged, run until included. A `wait` on the command
  line ends; nothing in the browser depends on it.
- **The marks.** Its box's "!" and thin amber edge, its figure "! 84%",
  its chip, the "!" badge when no critical alert is firing, "! warning
  fired" in the log.
- **Resolved unseen.** The line keeps "1 warning alert fired and resolved
  since…" until the player opens the alerts or dismisses it.
- **Both levels at once.** A figure past both values has two alerts:
  a critical row and the warnings line. Each is acknowledged apart; the
  box and the figure wear the critical's mark.

## The Figure Stops

**[v0.6 new]**

- **Not firing.** The rule reads "■ FIGURE STOPPED" with its last
  observed value and when. Nothing fires, no speed changes, nothing is
  announced: going blind is silent unless a "has no data" rule watches
  for it.
- **Firing.** It stays firing; a critical one keeps holding the speed
  until acknowledged or deleted. Its row reads "■ stopped" in place of
  the observed value.
- **Read again.** The next evaluation decides, as for any rule: it
  resolves, fires, or stays firing.
- **In the log.** Each rule concerned gains an entry when its figure
  stops (`stopped`) and when it is read again (`read_again`), worded by
  [screens/alert-rules](../../screens/alert-rules/handoff.md#log).
- **Monitoring cancelled.** The player's own act, not a stop: the rule is
  no longer judged and keeps its state, firing or not. Its row reads "⊘
  not monitored" in place of the observed value; a critical one goes on
  holding the speed until acknowledged or deleted.
- **Many at once.** Monitoring software watches every box it has a path
  to; when the box it runs on dies, everything it read stops in the
  same minute. Then:
  - **Not firing.** No row and no line appears: the Alerts section counts
    the rules that cannot be judged, the map's boxes read "■ stopped".
  - **Firing before.** The strip's rows stay, each "■ stopped" in place of
    its observed value; the warnings line keeps its warnings.
  - **"Has no data" rules.** Each fires as a rule of its own: the newest
    critical ones take `--alert-rows-max` rows, the rest "+n more
    critical"; warnings share their one line. The layout moves once,
    and "Acknowledge all" answers them together.
  - **Announced once.** Critical alerts fired on the same tick are
    announced in one sentence: "12 critical alerts firing: app-nodata,
    db-nodata, gw-nodata and 9 more. The speed is held at x1."
  - **No cause.** Nothing says that they share one, and nothing marks the
    box the monitoring runs on.

## Acknowledging

- **[v0.6 changed]** **One request, wherever.** "Acknowledge" on the alert's strip row or
  the warnings line,
  on its rule on a graph or in the Alerts section, or beside it in the held explanation
  (the speed control's popover) sends `POST
  /v1/games/{id}/alerts/{rule}/ack`. It never asks. The button pressed
  turns busy; the others for the same alert stay as they are.
- **[v0.6 new]** **All at once.** With several critical alerts, "+n more
  critical" or "See alerts" leads to the Alerts section, whose
  "Acknowledge all 5" names each, asks once, and sends one request per
  alert. The held explanation offers the same button.
- **[v0.6 changed]** **Applied.** When the stream's `alert` message reports it
  acknowledged: the strip row leaves (no exit animation), the rule's
  chip reads "△ CRITICAL · ACKNOWLEDGED" and its hold line and Acknowledge
  go, the map box's edge turns dashed (`data-alert="acknowledged"`), the
  gauge stays `data-state="alert"` (the alert still fires), the
  badge counts one less, and the log gains "△ acknowledged".
- **The speed is released, not restored.** If no other alert is firing
  unacknowledged, the speed options stop being held, and the speed
  stays at x1: the player chooses a speed again. The speed control
  says so ([flows/control-speed](../control-speed/handoff.md)). With
  another alert still firing unacknowledged, the speed stays held,
  naming the ones left.
- **No more notifications.** An acknowledged alert never returns to the
  strip and cannot fire again until it has resolved.
- **[v0.6 changed]** **Focus.** In the window, focus goes to the rule's id
  (screens/alert-rules, Focus and Keyboard: After acknowledging). From
  the strip and the held explanation, as their own screens say.

## Deleting a Rule

- **[v0.6 changed]** **In the window only.** On a graph or in the Alerts
  section, "Delete" on a rule asks inline; the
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

- **[v0.6 changed]** **Applied.** When the stream's `alert` message reports the alert
  resolved: the rule's chip reads "● RESOLVED" with the observed value
  and the time it resolved; a strip row for it leaves; the map box and
  gauge return to their default; the badge counts one less if it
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
- **[v0.6 changed]** **An acknowledged alert that keeps firing** stays
  acknowledged for as long as its condition holds, with no strip row,
  however long that is.

## The Alert Log

- **[v0.6 changed]** **Reached from the rules.** The Alerts section's "Log" view: every
  firing, resolution, acknowledgement, deleted rule and figure stopped or
  read again, newest first,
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

- **[v0.6 changed]** **invalid_params.** Set, `path` `rule` (a malformed
  rule id): under that id in Rule ids.
- **[v0.6 changed]** **invalid_condition.** Set: under the warning or the
  critical value it concerns, or under Condition for "has no data".
- **[v0.6 changed]** **unknown_observable.** Set: under Watch, or in the form's
  `form-error` on a graph, which has no Watch.
- **[v0.6 new]** **not_monitored.** Set: as unknown_observable.
- **[v0.6 changed]** **rule_exists.** Set: under that id in Rule ids.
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

- **[v0.6 changed]** **Links to the window.** The strip's "Graph", "+n
  more critical" and "See alerts", the held explanation's "See alerts"
  and the Box tab's "Set an alert" open the window where
  [flows/watch-and-pin](../watch-and-pin/handoff.md#routing-rules) says.
- **[v0.6 changed]** **Acknowledge stays put.** Acknowledging anywhere changes no view, no
  tab, and opens nothing.
- **Not joined.** A `not_joined` refusal: the game screen's Game left
  state ([flows/connection](../connection/handoff.md)).
- **Game ended.** A `game_ended` refusal, or the stream's `end` message
  while the form is open or an alert fires: the result
  ([flows/game-end](../game-end/handoff.md)); an unsent draft is
  discarded.
- **[v0.6 changed]** **Watching or ended.** The game screen shows no alert controls: no
  "New alert", "Set an alert", form, Acknowledge or Delete in the window, and no Acknowledge
  in the strip; "Graph" and "+n more critical" still open the window to read.
- **Reconnecting.** The alert controls stay in place and wait
  (`aria-disabled`, "Reconnecting…"); nothing routes until the
  connection is back.
