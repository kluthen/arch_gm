# Read the lanes: handoff

> **New in v0.5.**

How the player moves from the map of boxes to the traffic crossing it:
switching to the Lanes view, regrouping the colours, showing one lane's
route, narrowing to the lanes through a box, and coming back. The
reasoning is in [intent.md](intent.md). Screens:
[game](../../screens/game/handoff.md) (the map, its bar, the
selection), [lanes](../../screens/lanes/handoff.md) (the view and its
panel), [box-details](../../screens/box-details/handoff.md) (the Box
tab a selected box opens).

## Flow

```mermaid
flowchart TD
  boxes[game: map, Boxes view] -->|map bar: Lanes| lanes[lanes: strands, panel open]
  lanes -->|map bar: Boxes| boxes
  lanes -->|Colour by: Journey or Segment| lanes
  lanes -->|row: Show route| route[lanes: route shown, others dimmed]
  route -->|same button, or Escape on it| lanes
  route -->|another row's Show route| route
  lanes -->|box activated on the map| filtered[lanes: filtered to the box + Box tab open]
  route -->|box activated on the map| filtered
  filtered -->|Show all, or the box deselected| lanes
  filtered -->|another box activated| filtered
  filtered -->|row: Show route| filtered
  boxes -->|box activated, then Lanes| filtered
```

## Entering and Leaving

- **Enter.** The map bar's "Lanes" ([screens/game](../../screens/game/handoff.md#map):
  Map key; View switch). The map redraws at once in the compact form
  with strands; the panel opens (collapsed at compact,
  [screens/lanes](../../screens/lanes/handoff.md#responsive-behavior)).
  A box already selected stays selected and filters the panel at once.
- **Leave.** "Boxes": the route hides, the panel goes, the map returns
  to the form it had (the fit's or the player's). The selection stays.
- **Not kept.** The view, the colour grouping and a shown route hold
  for the page only; a reload opens on Boxes.

## Showing a Route

- **One at a time.** A row's "Show route" shows that lane's route (a
  segment row: all its journeys'), hiding any other
  ([screens/lanes](../../screens/lanes/handoff.md#route-on-the-map)).
- **Into view.** The route's first box scrolls into view.
- **Hide.** The same button again, or Escape while it has focus.

## Through a Box

- **Filter by selection.** Activating a box selects it as in the Boxes
  view (the Box tab opens) and narrows the panel to its lanes
  ([screens/lanes](../../screens/lanes/handoff.md#lanes-through-a-box)).
- **Clear.** "Show all" deselects the box; so do activating it again
  and Escape, as in the Boxes view.

## Routing Rules

- **Map bar Lanes:** to the Lanes view, in every mode (Playing,
  Watching, Ended, Reconnecting): nothing in it changes the game.
- **A segment activated in the Lanes view:** opens the Customers tab,
  as in the Boxes view; it does not show a route.
- **A site head activated in the Lanes view:** selects the site and
  opens the Site tab, as in the Boxes view; the panel is not filtered
  by a site.
- **The game ends while in the Lanes view:** the result replaces the
  screen ([flows/game-end](../game-end/handoff.md)); the final game
  screen opens on Boxes.
