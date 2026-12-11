# Motion

> **Changes since v0.3**
> - *New:* sites, gear, power and status chips, the location chip and the "You are here" mark change in one step ([Never Animated](#never-animated): Sites and their chips)
> - *New:* a trip draws no moving marker ([Never Animated](#never-animated): A trip)
> - *New:* a rebuild's progress, a trip's and an order's time left move only with game time ([Never Animated](#never-animated): Hardware time)
> - *New:* no hardware state claims attention ([Never Animated](#never-animated): Hardware states)
> - *New:* the repair and order forms and the More info and More disclosures open at once ([Never Animated](#never-animated): Disclosures and inline forms)
> - *New:* reduced motion changes nothing more for sites and hardware ([Reduced Motion](#reduced-motion): Sites and hardware)
> - *Changed:* nothing
> - *Removed:* nothing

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
- **The one claim on attention: a firing alert.** See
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
- **Later.** When a sensor grants a line's rate and latency (v0.6),
  density will carry the rate, speed the latency, and colour a hop over
  its threshold. The tempo will still never follow the game speed.

## Alert Attention

A firing alert is the moment the game drops to x1 and needs the player.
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
- **Several at once.** Each row runs its own attention; rows beyond
  `--alert-rows-max` are counted in "+n more firing" without animation.
- **What does not move.** The speed control shows the drop to x1 by its
  pressed state and its reason text, without animation. The browser
  tab's title shows the count of firing, unacknowledged alerts while the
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
- **A segment appearing.** A segment an offer activates
  is drawn on the map at once; the map is laid out again without a
  transition, and the other nodes move to their new places in one step.
- **[v0.4 new]** **Sites and their chips.** A site's frame, its gear
  and power chips, a part's, an array's or a site's status chip, the
  attended chip, the location chip and the "◉ You are here" mark change
  in one step, with no transition: a state is replaced, never faded or
  tweened into the next. A frame or a box appearing (a part installed,
  a site opened) lays the map out again at once, as a segment does.
- **[v0.4 new]** **A trip.** Nothing travels across the map while the
  player is on the way. The location chip's words change ("You:
  travelling to The office · arrives 11:22"), and on arrival the "You
  are here" mark appears on the site's frame in one step.
- **[v0.4 new]** **Hardware time.** A rebuild's progress bar, a trip's
  and an order's time left move only as game time moves, as the
  progress of an action does: each is the server's figure, replaced at
  each clock update with no tween.
- **[v0.4 new]** **Hardware states.** No hardware state has an
  attention pulse or any motion of its own: a failed part, a degraded
  or lost array, a site on battery or with its power off is shown by
  its chip, steady. The attention treatment stays the player's firing
  alert's; a rule the player sets on a hardware observable gets it when
  it fires, as any alert does.
- **[v0.4 new]** **Disclosures and inline forms.** A part's "More info",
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
- **[v0.4 new]** **Sites and hardware.** Nothing more changes for them:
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
