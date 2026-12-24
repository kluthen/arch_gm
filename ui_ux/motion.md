# Motion

> **Changes since v0.5**
> - *Changed:* the attention is a critical alert's alone ([Alert Attention](#alert-attention))
> - *Changed:* the dots stay decorative after v0.6 too ([Decorative Dots](#decorative-dots): Later)
> - *New:* the window, the pins and the warnings line never move ([Never Animated](#never-animated): The observability window; Pins; Warnings; Graphs)
> - *Changed:* words that follow from the above ([When Motion Earns Its Place](#when-motion-earns-its-place): The one claim on attention; [Alert Attention](#alert-attention): Several at once; What does not move)
> - *Removed:* the [plan for v0.6's dots](versions/v0.5/motion.md#decorative-dots)

When arch_gm's interface moves, and when it must not. The timing values
are tokens in [ui_common.css](ui_common.css) (section 1.11); this page
says which token applies where and why.

The game itself is the fast thing on screen: at x10,000 a game day passes
in under nine seconds. Interface motion must never compete with that, add
to it, or be mistaken for it. So the interface moves very little, and
what moves means one of three things: something changed place, something
needs the player now, or something decorative that says so.

## When Motion Earns Its Place

- **Spatial continuity.** A drawer, a popover or a dialog enters from
  where it is anchored, so the eye follows it: `--ease-out-base`
  (`--dur-base`) for drawers and popovers, `--dur-slow` with `--ease-out`
  for the modal dialog.
- **Feedback on a press.** Hover and press backgrounds change over
  `--ease-out-fast`. Nothing else confirms a click by moving.
- **[v0.6 changed]** **The one claim on attention.** A critical alert: see
  [Alert Attention](#alert-attention).
- **Decoration that admits it.** The dots on the map's lines. See
  [Decorative Dots](#decorative-dots).

## Decorative Dots

- **Fixed tempo.** Dots travel along a line at `--flow-dot-speed` pixels
  per real second, spaced `--flow-dot-gap` apart, radius `--flow-dot-r`,
  in the map drawing's units: when the map scales down to fit, they
  scale with it, so the dots keep their place on the drawing. These
  never change with the game speed: at x10,000 the dots move as at
  x1. The clock and the speed control carry the speed; dots that sped up
  would claim the rate of requests rose, which nothing in v0.2 measures.
- **Neutral colour.** `--color-flow-decor`, never a state hue: teal dots
  would say "healthy".
- **They move only while it is true that the game runs.** Dots move when
  the game's status is running, the tab is visible, the system does
  not ask for reduced motion, and the map key's dots toggle is pressed
  (moving). The toggle can stop the dots; it can never start them while
  the system asks for reduced motion.
  Otherwise they stand still, evenly spaced,
  so the line still shows its direction: on a game left, ended, watched
  after its player left, reviewed, while reconnecting, and in a
  background tab.
- **A control on the page stops them.** The map key's "Moving dots"
  toggle (remembered per browser, pressed by default) stops and
  restarts them, as WCAG 2.2.2 asks of
  motion that starts on its own and lasts more than five seconds. It is
  in reach of a teacher projecting a game, without the system settings.
- **Requests only.** Dots travel from the customers towards the
  database, one direction; responses are not drawn.
- **Drawn cheaply.** One SVG path per line and a dash offset or a small
  set of circles moved by one animation frame loop shared by all lines;
  the loop stops entirely when the dots stand still.
- **Lane dots.** In the Lanes view
  ([screens/lanes](screens/lanes/handoff.md#strands)), the dots travel
  along each strand instead of along the line, in the strand's colour
  (ui_common.css 5.8), at the same fixed tempo, spacing and radius,
  under the same toggle and the same conditions: a lane's colour is
  its identity, so a coloured dot claims nothing about health or rate.
  They travel in the direction of the calls on that line, back lines
  included; on a line used both ways each strand's dots go its own
  lane's way. A dimmed strand's dots stand still and dim with it,
  whether a route or a box's filter dims it; while a route is shown,
  neither the route nor the strands it runs over (those of its lanes'
  groups) carry dots, so the route reads as a still, bright path. Internal traffic's and third parties' dots are the
  neutral ink, as their strands.
- **[v0.6 changed]** **Later.** When something measures a line's rate and
  latency (not in v0.6, proposed),
  density will carry the rate, speed the latency, and colour a hop over
  its threshold. The tempo will still never follow the game speed.

## Alert Attention

**[v0.6 changed]** A critical alert firing is the moment the game drops to x1 and needs the player.
It is the loudest thing the interface does, and it is bounded.

- **Entering.** The alert's row slides into the alert strip over
  `--dur-base` (8 px down, fading in).
- **Attention.** Then the row's background swells from
  `--color-warn-tint` to `--color-warn-tint-strong` and back, once per
  `--attention-period` (1.2 s, under one cycle a second),
  `--attention-cycles` times (3), and stops. On the map, the box the rule
  watches pulses its outline the same number of times, in step, then
  keeps its steady amber edge.
- **No strobe.** Under 1 Hz, a low-luminance change on a tinted area,
  and over in under four seconds: well inside WCAG 2.3.1 (three flashes)
  and 2.2.2 (anything moving more than five seconds can be stopped).
- **Never again for the same firing.** A row that has had its attention
  stays steady, including after a reload or a reconnection: attention
  runs only for an alert that fires while the screen is open.
- **[v0.6 changed]** **Several at once.** Each row runs its own attention; rows beyond
  `--alert-rows-max` are counted in "+n more critical" without animation.
- **[v0.6 changed]** **What does not move.** The speed control shows the drop to x1 by its
  pressed state and its reason text, without animation. The browser
  tab's title shows the count of firing, unacknowledged critical alerts while the
  tab is in the background, unchanging; it never blinks.

## Never Animated

- **Figures.** Gauges, the clock, customers, MRR, cash, costs and charts
  change at once, with no tween. At x10,000 updates arrive about ten
  times a second; a tween would always lag behind the value it shows and
  smear a spike the min–max whisker is there to keep.
- **Progress of an action.** The progress bar of a restart or a resize
  moves only as game time moves.
- **Notices.** A new notice appears at the top of the feed without
  sliding. If the player has scrolled the feed, it does not jump; a
  "new notices" button appears instead.
- **Loading.** Skeletons are static blocks, with no shimmer.
- **Selection.** Selecting a box marks it at once, on the map and in the
  cost rows.
- **Page changes.** Moving between home, briefing, game and result
  swaps the page without a transition.
- **Offers.** An offer arriving drops the speed to x1
  and adds a notice and a tab badge, without motion and without the
  alert's attention pulse: that pulse is the player's own alert's, and
  an offer is the game's. Its countdown is a figure, replaced at each
  clock update with no tween; an answered offer moves to the answered
  list at once.
- **[v0.6 new]** **The observability window.** It replaces the map, and
  the map it, in one step; so do its sections, its boxes, a form opening
  in a graph and a range changed. The graph a link leads to is scrolled
  into view at once and marked, without a flash.
- **[v0.6 new]** **Pins.** A graph pinned or unpinned appears and leaves
  the Box tab and the map box at once; the map's new layout too.
- **[v0.6 new]** **Warnings.** The warnings line appears, changes its
  words and leaves without motion, and a warning's box does not pulse: it
  asks for no attention.
- **[v0.6 new]** **Graphs.** The shared cursor and a threshold being
  written follow the pointer and the keys with no tween; a graph's line
  grows by replacement, never by scrolling.
- **A segment appearing.** A segment an offer activates
  is drawn on the map at once; the map is laid out again without a
  transition, and the other nodes move to their new places in one step.
- **Sites and their chips.** A site's frame, its gear
  and power chips, a part's, an array's or a site's status chip, the
  attended chip, the location chip and the "◉ You are here" mark change
  in one step, with no transition: a state is replaced, never faded or
  tweened into the next. A frame or a box appearing (a part installed,
  a site opened) lays the map out again at once, as a segment does.
- **A trip.** Nothing travels across the map while the
  player is on the way. The location chip's words change ("You:
  travelling to The office · arrives 11:22"), and on arrival the "You
  are here" mark appears on the site's frame in one step.
- **Hardware time.** A rebuild's progress bar, a trip's
  and an order's time left move only as game time moves, as the
  progress of an action does: each is the server's figure, replaced at
  each clock update with no tween.
- **Hardware states.** No hardware state has an
  attention pulse or any motion of its own: a failed part, a degraded
  or lost array, a site on battery or with its power off is shown by
  its chip, steady. The attention treatment stays the player's firing
  alert's; a rule the player sets on a hardware observable gets it when
  it fires, as any alert does.
- **The map's views and forms.** Switching between
  Boxes and Lanes, and between the full and compact box forms, redraws
  the map at once, in one step; the scroll keeps the selected box (or
  else the drawing's centre) where it was on screen. The lanes panel
  opens and collapses at once.
- **A shown route.** Showing a lane's route dims the
  other strands and draws the route and its order marks in one step;
  nothing travels along it to "reveal" it.
- **Panning.** The map scrolls as the pointer drags or
  the scrollbars move, with no momentum and no smooth scrolling of its
  own; focus moving to a node out of view scrolls it into view at once
  (`scrollIntoView` with `block: "nearest"`, no `smooth`).
- **A restore's progress.** A restore's or a restore
  test's bar moves only as the server's reported progress does, and
  its expected end is replaced in one step when the server's estimate
  changes, never tweened; a pause holds the bar where it stopped. The
  durability part adds no motion beyond the progress bars that exist.
- **The policy estimate.** The policy editor's estimate
  lines, its foot strip and the "✓ within the target" or "△ over the
  target" marks are replaced in one step when the server's answer
  arrives: no count-up, no fade, no highlight of the line that
  changed. What shows while one is awaited is the editor's
  ([screens/backup-policy](screens/backup-policy/handoff.md)), and
  never moves either.
- **Durability states.** A copy's state chip turning
  proved or failed test, a run's reported result, a box's "◆
  Encrypted" row and its "◆ ENCRYPTED" chip appear in one step, with
  no attention pulse: an encryption is the game's event, announced by
  its critical notice, and the pulse stays the player's firing alert's.
- **Disclosures and inline forms.** A part's "More info",
  the shop's "More: n not available now", the repair form and the order
  form open and close at once, with no height or fade animation; their
  buttons' hover and press backgrounds change over `--ease-out-fast`,
  as every button's.

## Reduced Motion

When the system asks for reduced motion (`prefers-reduced-motion:
reduce`):

- **Dots stand still**, evenly spaced, whatever the dots toggle says;
  the toggle is unavailable until the system stops asking.
- **Alerts arrive without movement:** no slide and no attention cycles;
  the row and the box's amber edge appear at once, at full weight.
- **Overlays appear and disappear at once.**
- **The reconnecting spinner** becomes a static "…".
- **Nothing else changes:** state, wording and layout are the same.
- **Sites and hardware.** Nothing more changes for them:
  they do not move with motion allowed either.

## Durations and Easing

| Token | Value | Used for |
|---|---|---|
| `--dur-fast`, `--ease-out-fast` | 120 ms, ease-out | hover, press, tab change |
| `--dur-base`, `--ease-out-base` | 160 ms, ease-out | drawers, popovers, an alert row entering |
| `--dur-slow` | 240 ms, ease-out | the modal dialog |
| `--attention-period` × `--attention-cycles` | 1.2 s × 3 | alert attention, then steady |
| `--tip-delay` | 300 ms | hover delay before a term tip opens (focus opens it at once) |
| `--tip-close-delay` | 300 ms | grace before a tip closes once the pointer leaves the term and the tip |
| `--flow-dot-speed`, `--flow-dot-gap` | 40 px/s, 28 px | decorative dots |
| `--skeleton-label-after` | 400 ms | when a skeleton gains a "Loading…" line |
| `--stale-after` | 2 s | when shown data is marked not current while reconnecting |
