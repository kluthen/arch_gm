# Lanes: handoff

> **Changes since v0.5**
> - *New:* a journey's row leads to its graphs ([Lanes Panel](#lanes-panel): Graphs)
> - *Changed:* the reading slot ([Lanes Panel](#lanes-panel): Reading slot)
> - *Removed:* nothing

The map's Lanes view, in the game screen's `map` region
([screens/game](../game/handoff.md#map)): the lines drawn as strands,
one per group of traffic sources crossing them, the lanes panel docked
at the region's left, the legend in the map bar, a lane's route shown
on demand, and the lanes through a selected box. The steps around it
are [flows/read-the-lanes](../../flows/read-the-lanes/handoff.md); why
it is shaped this way: [intent.md](intent.md).

Every visual value is a token or class of
[ui_common.css](../../ui_common.css) (1.4's lane colours, 4.41, 4.42,
5.8); every string is given verbatim and goes into the message file.
The example is the game screen's v0.5 example
([screens/game](../game/handoff.md#game-screen-handoff)): segments
"Bakeries" (journeys "Log in", "Checkout", "Catalogue images") and
"Accounting firms" (journeys "Log in", "Reports"), the workload
"Nightly export", the third party "Payment provider".

## Layout Tree

```
section region "map" (screens/game)          a row in the Lanes view:
  div role="status" .visually-hidden         (before the panel, never in it: announces the view,
                                             a route shown or hidden, a filter)
  div.lanes-panel                            (4.42; --lanes-panel-w; collapsible)
    div.lanes-head                           h2.caps "Lanes" · colour switch · collapse button
    div.lanes-filter                         (only while a box is selected) "Through API gateway" · Show all
    ol.lanes-list
      li.lanes-group-caption "Customers"
        li.lane-row (a segment's head row)   swatch · "Bakeries" · Show route · reading slot
          li.lane-row[data-depth="1"] × journey   swatch · "Log in" · Show route · reading slot
          (ol.lane-route-words under a row whose route is shown)
      li.lanes-group-caption "Internal traffic"
        li.lane-row × workload
      li.lanes-group-caption "Third parties"
        li.lane-row × third party
  div (positioned)                            the drawing's frame, the rest of the row
    button.location-chip                      (screens/game, Map: Location chip) over the
                                              drawing's top left, beside the panel
    div.map-scroller
      svg.map-canvas                          the map in its compact form (screens/game, Map),
                                              each line's path.map-line replaced by its strands:
        g.lane-line × line                    (an unstyled group) path.lane-strand[data-group] × group
                                              (5.8) + the line's arrows
        path.lane-strand[data-route="true"]   (only while a route is shown, over the others)
        g.lane-order × box on the route       (only while a route is shown)
        circle.lane-dot × strand              (decorative)
div.map-bar                                   legend: the strands' samples; controls as in Boxes
```

- **Same map.** The Lanes view draws the same layout as the Boxes view
  in its compact form ([screens/game](../game/handoff.md#map): Compact
  form; Columns): the nodes stand where they stand, so switching views
  never moves a box. The box form control is absent; the gauges, alert
  marks, selection and busy marks are the compact box's.
- **Width.** The panel takes `--lanes-panel-w` from the region's left;
  the drawing's frame takes the rest, its scroller filling it, and the
  map fits into it ([screens/game](../game/handoff.md#map): Fit).
  Collapsed, the panel keeps `--hit-std` for its head.
- **Status.** The panel's live region stands before the panel, a child
  of the region: the collapsed panel hides everything but its head, so
  a status inside it would announce nothing.
- **Location chip.** In the drawing's frame, over its top left: beside
  the panel, never over the collapsed panel's button.

## Components and Content

- **Data sources.** Each lane's source, name and route from the player
  view: the segments' journeys (segment, journey label, their call
  trees' steps: box and calling step), the workloads (label, steps) and
  the third parties (label, the workloads they are the source of).
  Nothing else: no rate, weight, `requires`, driver or schedule
  reaches the player view, and the panel shows none.
- **A lane.** One per traffic source: a segment's journey, a
  workload, a third party's inbound events (each workload sourced by
  that third party is one lane under it). A segment's head row stands
  for all its journeys together.

### Strands

- **Groups.** Each lane belongs to one colour group: under "Colour by
  segment" (the default), a customer lane's group is its segment;
  under "Colour by journey", its journey label, the same label in two
  segments being one group ("Log in" of Bakeries and of Accounting
  firms). The first three customer groups, in first-reach order
  (segments in the player view's order; journey labels in the order
  the segments and their journeys list them), take `--color-lane-1`,
  `-2`, `-3`; every further customer group is "Other customers"
  (`--color-lane-other`). Internal traffic is one group, third parties
  one group, whatever their number. A group keeps its colour while
  the game screen stays open: a segment appearing later takes the next
  free slot or "Other", never repaints another. The memory is the
  page's: a reload, or opening the game again, assigns the slots afresh
  in first-reach order.
- **Group attribute.** Each strand, its dots and each swatch carry
  `data-group`: "1", "2", "3" for the three hued customer groups in
  order, "other", "internal" or "third" (ui_common.css 5.8), which
  alone gives their colour and pattern.
- **Strands on a line.** A line carries one strand per group with a
  lane whose call tree uses that line, in either direction: at most
  six (`--lane-strands-max`), in the legend's order, `--lane-gap`
  apart, centred on the line's path, through its waypoints and arcs as
  the line ([screens/game](../game/handoff.md#map): Waypoints; Back
  line). The line's arrows stay, in `--color-edge`. No "⊘ not
  monitored" tag on a strand: the reading slots say it.
- **Entry stubs.** A workload's lane starts at a box, not at a node:
  its strand begins with a stub `--space-4` long into the box's left
  edge from the canvas, so the lane has a visible start; a box that
  only a workload starts at has its stub and nothing else.
- **Constant width.** Every strand is `--lane-w`: in the player's view
  nothing says how much traffic a lane carries, so nothing draws it.
- **Lane dots.** Per [motion.md](../../motion.md#decorative-dots): Lane
  dots.

### Map Bar in the Lanes View

- **Legend.** `p.map-bar-legend` opens with "⊘ not monitored · ", so
  a legend cut at its end never loses it, then lists the groups
  present on the map, in order, each a `.legend-item`: a
  `.lane-swatch` (an inline SVG holding a short `path.lane-strand` of
  the group) and its name: "Bakeries", "Accounting firms", the third
  group's, "Other customers", "Internal traffic", "Third parties".
  "Internal traffic", "Third parties" and "not monitored"
  are `.term`s (the glossary's "internal traffic", "third party", "not
  monitored"). The swatches are `aria-hidden`.
- **Controls.** As in the Boxes view
  ([screens/game](../game/handoff.md#map): Map key), without the box
  form.

### Lanes Panel

- **Head.** `div.lanes-head`, two rows: first `h2.caps` "Lanes" (a
  `.term`: lane) and, at the row's end, `.btn .btn-quiet .btn-sm` "‹"
  (`aria-label` "Collapse the lanes panel", the `.tip` "Collapse",
  `aria-expanded="true"`, `aria-controls` the list); then the colour
  switch alone on the second row. The button collapses
  the panel to its head: the panel takes `data-collapsed="true"`
  (ui_common.css 4.42), the button `aria-expanded="false"`; expanding
  removes both. Collapsed, the button is the head's only
  content: it shows "›" (`aria-expanded="false"`, `aria-label` "Show
  the lanes panel") with the `.tip` "Lanes", opened on hover or
  focus. The tip's wrapper around the button is an ordinary box, the
  tip's anchor; collapsing hides the heading and the colour switch by
  name (ui_common.css 4.42), never by "everything but the button".
- **Colour switch.** `.view-switch .seg-control` labelled "Colour by"
  (`aria-label`), options "Segment" and "Journey", "Segment" pressed
  on entry, the choice held for the page. Pressing one regroups the
  strands, the legend and the rows' swatches at once.
- **Group captions.** `li.lanes-group-caption` "Customers", "Internal
  traffic", "Third parties", each only when it has a row shown (none
  for a group the box filter hides whole).
- **Segment row.** `li.lane-row`: its `.lane-swatch` (the segment's
  group under "Colour by segment"; under "Colour by journey", none:
  its journeys carry theirs), `span.lane-name` the segment's label,
  its show button, and its reading slot.
- **Journey row.** `li.lane-row[data-depth="1"]` under its segment, in
  the segment's journey order: swatch, `span.lane-name` the journey's
  label ("Log in"), show button, reading slot.
- **Workload row.** Under "Internal traffic", in the view's order:
  swatch (dashed), its label ("Nightly export").
- **Third party row.** Under "Third parties": swatch (dotted), its
  label, "Payment provider: inbound events".
- **Show route.** `.btn .btn-quiet .btn-sm.lane-show` "Show route",
  `aria-pressed`, its accessible name "Show route of Bakeries, Log
  in". Pressed, it shows that row's route (a segment row: all its
  journeys' routes at once) and unpresses any other: one route at a
  time. Pressed again, the route is hidden.
- **[v0.6 changed]** **Reading slot.** `div.lane-reading`, under the name: "⊘ not
  monitored" in the player's view, for every row. It is the place the
  omniscient view's reading fills
  ([Omniscient Readings](#omniscient-readings)); nothing else may use
  it. Whether a journey's figures are measured is settled per journey,
  not per lane: a journey that has some still reads "⊘ not
  monitored" here, for its volume box by box, and has "Graphs".
- **[v0.6 new]** **Graphs.** On a journey row with a figure
  something reads: `.btn .btn-quiet .btn-sm` "Graphs", accessible name
  "Graphs of Bakeries, Log in", after Show route: opens the
  observability window on that journey
  ([flows/watch-and-pin](../../flows/watch-and-pin/handoff.md#routing-rules)).
  Absent otherwise.
- **Route in words.** Under a row whose route is shown,
  `ol.lane-route-words`. Its first line names the source: "From
  Bakeries", "From Payment provider"; a workload's route has none, its
  row's label already naming it and its first call being where it
  starts. Then one `li` per call in the tree's order, its `data-depth`
  the call's depth (0 for the first box): "1 API gateway", "2 Auth
  database, from API gateway", "3 Service B, from API gateway", "4
  Main database, from Service B". A box called twice appears twice,
  each with its place. A segment row with several journeys gives each
  journey a line of its own label ("Log in"), then that journey's
  calls, numbered from 1.

### Route on the Map

- **Shown route.** While a route is shown: every strand not on it is
  dimmed (`data-dim="true"`); the route is drawn over them as one
  `path.lane-strand[data-route="true"]` per call, in
  `--color-lane-route` at `--lane-route-w`, from the source node (or
  the stub) along the lines its calls take; each box it reaches gets a
  `g.lane-order` with its call places ("1", "2 · 4"). A segment's
  route, several journeys at once, marks each box with the union of
  its places in those journeys, ascending, each once: the words under
  the row give each journey's own. The boxes keep their own marks; the
  route never selects a box.
- **Out of view.** Showing a route scrolls the scroller so the route's
  first box is in view, with the least movement.
- **Route announced.** The panel's status says "Route of Bakeries, Log
  in, shown: 4 calls, through API gateway, Auth database, Service B,
  Main database." and "Route hidden."

### Lanes Through a Box

- **Filter.** While a box is selected (the game screen's selection,
  unchanged: a box still opens the Box tab), the panel shows
  `div.lanes-filter`: "Through API gateway" and `.btn .btn-quiet
  .btn-sm` "Show all", and lists only the lanes whose route reaches
  that box (`data-outside="true"` hides the others; a segment row
  stays when one of its journeys does). On the map, strands of groups
  with no lane through the box are dimmed. "Show all" deselects the
  box (the game screen's deselection).
- **Filter announced.** The panel's status says "Lanes through API
  gateway: 3." (the number of lanes through the box, 0 included).
- **None through it.** A box no lane reaches: the list reads "No lane
  reaches API gateway." in place of the rows.
- **With a route.** A shown route stays shown when a box is selected,
  even outside the filter: its row stays listed, marked by its pressed
  button.

### Omniscient Readings

(proposed) What the reading slots, the strands and the boxes show when
the UI gains an omniscient view for an author: built only with that
view, which is not in the player's game.

- **Journey row.** "41.2 req/s · Apdex 0.91 · errors 0.4% · blocked
  0.0/s" (rate, Apdex, error rate, blocked requests, as minute means).
- **Call line.** Each line of the route in words adds the call's
  offered and admitted calls per second: "3 Service B, from API
  gateway · 12.0/s offered · 11.8/s admitted".
- **Workload row.** "8.0 calls/s · success 100%".
- **Third party row.** "lost 3 events in the last hour" (its
  `third_party.<id>.lost`, per hour of game time).
- **Strand width.** A strand's width follows its group's offered calls
  per second on that line, from `--lane-w` up to three times it, on a
  logarithmic scale, so a heavy hitter's lane stands out; strands are
  then spaced by the line's widest strand plus `--lane-gap`.
- **Segment row.** No figure of its own: "see its journeys", as the
  UI adds nothing up.
- **Boxes.** An "IO" gauge (the disk's busy share) after DISK on a
  box with I/O, and its I/O backlog in the Box tab
  ([screens/box-details](../box-details/handoff.md#omniscient-readings)).
- **Mark.** A `.chip` "OMNISCIENT" in the top bar's title area, so a
  projected game never passes for a player's.

## Focus and Keyboard

- **Order.** In the Lanes view the Tab order is the DOM's: the
  panel's stops first (the collapse button, the colour switch's
  options, "Show all" when shown, each row's "Show route" in list
  order), then the map's roving stop, then the map bar (the legend's
  terms, the view switch, the dots toggle).
- **Switching to Lanes.** Focus stays on the view switch, which now
  sits after the panel; the panel's status announces "Lanes view: 9
  lanes, listed before the map." so a keyboard user knows to go back
  (Shift+Tab) to reach them.
- **Rows.** Each "Show route" is a Tab stop; Enter or Space toggles
  it and focus stays on it. Up and Down are not captured: the list is
  read with Tab and the screen reader's list keys.
- **Collapse.** Collapsing keeps focus on the button (now "›");
  expanding too.
- **Show all.** Focus moves to the map's roving stop, on the box that
  was selected.
- **Escape.** Escape on a pressed "Show route" hides the route, focus
  staying; elsewhere, the game screen's Escape order applies
  ([screens/game](../game/handoff.md#focus-and-keyboard): Escape
  order), a box's deselection clearing the filter.
- **Back to Boxes.** Switching to Boxes hides the route and the panel;
  the rows' state is not kept.

## Responsive Behavior

- **Compact.** The panel at its compact `--lanes-panel-w`; it opens
  collapsed when the map region is narrower than the panel's width
  plus one compact column's and gap's; the player's expand holds.
- **Standard.** As specified: the panel open on entry.
- **Wide.** The wide `--lanes-panel-w`.
- **Short.** The list scrolls on its own inside the panel; the head
  and the filter stay.
- **Projection mode.** The tokens of 1.13 apply (wider panel, thicker
  strands and route); at compact in Projection mode the panel opens
  collapsed.

## States

Each state's name is the strategy's ([Edge-case
Mapping](../../strategy.md#edge-case-mapping)) or this screen's own.

- **Not monitored:** every reading slot "⊘ not monitored"; the
  legend's "⊘ not monitored"; strands of constant width.
- **Empty:** a game with no lane (a map no source reaches): the list
  reads "No lanes: no traffic source calls a box on this map." and the
  map draws its lines as in the Boxes view.
- **Loading:** none of the panel's own. The lanes come from the
  state, and the map, the Lanes view with it, is drawn only once the
  state's opening read has answered: until then the map region's
  Loading shows ([screens/game](../game/handoff.md#states)).
- **Error:** none of the panel's own. An opening read that fails is
  the map region's Error; a re-read that fails later keeps the last
  lanes, as the map keeps its boxes.
- **Route shown:** per [Route on the Map](#route-on-the-map).
- **Filtered:** per [Lanes Through a Box](#lanes-through-a-box).
- **Watching:** the same view, every control present: none changes
  the game.
- **Ended:** as Watching.
- **Reconnecting:** the last lanes stay, the reading slots in ink-3
  (`data-stale="true"`); the dots stand still. Every control of the
  view stays usable: none changes the game.
- **Server unreachable:** as Reconnecting.
- **Game left:** as Watching; the dots stand still.
- **Omniscient:** (proposed) per [Omniscient Readings](#omniscient-readings).
