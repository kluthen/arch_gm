# Watch and pin: handoff

> **New in v0.6.**

From a box, a journey or an alert to its graphs, choosing the graphs kept
at hand, and back. Why it is shaped this way: [intent.md](intent.md).
Setting and answering alerts is [flows/alerts](../alerts/handoff.md).

Screens: [screens/observability](../../screens/observability/handoff.md)
(the window), [screens/game](../../screens/game/handoff.md) (the view
switch, the strip, the map),
[screens/box-details](../../screens/box-details/handoff.md) (the pinned
graphs), [screens/lanes](../../screens/lanes/handoff.md) (a journey's
row), [screens/alert-rules](../../screens/alert-rules/handoff.md),
[screens/backup-overview](../../screens/backup-overview/handoff.md).

## Flow

```mermaid
flowchart TD
  map["game: Boxes or Lanes view"] -->|"Observability on the switch"| last["observability: last shown,<br/>else the selected box, else All boxes"]
  tab["box-details: pinned graphs"] -->|"a graph's name"| card["observability: that box, that graph"]
  tab -->|"All graphs"| box["observability: Graphs of the box"]
  strip["game: alert strip"] -->|"Graph"| card
  strip -->|"+n more critical, See alerts"| alerts["alert-rules: firing rules"]
  lanes["lanes: a journey's Graphs"] --> journey["observability: Service, that journey"]
  last --> all["observability: All boxes"]
  all -->|"a box's name"| box
  box --> card
  card -->|"Pin / unpin"| pins{"follows the default?"}
  pins -->|yes| own["the box gets its own pins"]
  pins -->|no| changed["its pins change"]
  own & changed --> seen["box-details and the map box change at once"]
  box -->|"Make this the default"| def["every box following the default changes"]
  def -->|"Apply to all boxes, confirmed"| every["every box follows the default"]
  box -->|"Show on map, or Boxes"| map
```

## Looking

- **From a symptom.** An alert's "Graph", or a pinned graph's name, opens
  on the figure itself; the box's other graphs are around it, over the
  same minutes.
- **From nothing.** "Observability" with no box selected opens on All
  boxes.
- **From box to box.** The list, or the map's selection kept in step: the
  window follows the box selected.
- **Back.** "Boxes" or "Lanes" returns to the map as it was left; "Show
  on map" brings the current box into view.

## Pinning Graphs

- **One press.** Pin or unpin; no confirmation, nothing sent.
- **Seen at once.** The Box tab, beside the window, changes as the player
  presses; the map box has changed when they return to it.
- **A fourth.** Refused in place: "3 of 3 pinned: unpin one to pin
  another." Nothing is replaced for the player.
- **The default.** Making it touches the boxes that follow it, and says
  how many; replacing the others' own pins is a second, confirmed step.

## Routing Rules

- **Observability on the switch.** The window, as last left on this page.
- **All graphs.** The box selected, at the top.
- **A pinned graph's name.** That box and that card, focused.
- **Set an alert in the Box tab.** That box, the form open on its first
  pinned figure that is monitored, else its first graph whose figure is.
- **Set an alert on a figure without a graph.** The Alerts section, the
  form open on that figure.
- **Alert rules on this box.** That box, on the first card with a rule.
- **Graph in the strip or the warnings line.** The rule's figure: its
  box's card (selecting the box), a journey's or a business figure's
  card. A hardware status, a backup's figure or an outside check's
  answer: the Alerts section, on the rule.
- **More critical, See alerts.** The Alerts section, on the first firing
  rule not acknowledged.
- **Graphs in the Lanes panel.** That journey's graphs.
- **Open box in the backup overview.** The Boxes view is not forced: the
  box is selected, its Box tab shows in the rail, the overview stays.
- **A figure nobody monitors.** Its item, with the not-monitored line.
- **A figure gone.** The box or the figure no longer exists: All boxes,
  and `obs-status` says "That figure is no longer in the game."
- **A segment activated in the map.** Not reachable from the window; the
  Customers tab stays the rail's.
- **Watching, Ended, Game left.** Every route above that reads works;
  the ones that set an alert are absent.
- **Reconnecting.** Every reading route works on the last data.
- **The game ends.** [flows/game-end](../game-end/handoff.md); the pins
  stay in the browser.
