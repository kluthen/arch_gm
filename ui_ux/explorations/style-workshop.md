# Style C: Workshop

Mockup: [style-workshop.html](style-workshop.html). Scene:
[reference-scene.md](reference-scene.md).

## Mood and Intent

A tidy, toy-like factory floor seen from above. Boxes are machines with
coloured nameplates and LED columns, lines are conveyor belts, requests
are tokens riding them, and each machine has a **staging bay** in front
of it where tokens wait their turn. Regions are halls with walls and a
sign, networks are lines painted on the floor, and the bill is a row of
crates. It takes the factory and logistics genre the owner's brief asks
for ("factorio-like") and renders it light, flat and friendly, with thick
outlines and a warm concrete floor. No dark industrial palette, no
sprites, no isometric view, no item art from any game: belts are plain
rubber lanes and tokens are plain circles and squares.

Its teaching bet is that a queue you can *see filling* teaches the
utilisation knee better than any number: app-1's bay sits at 9 of 12
while app-2's is empty, and the player sees why before reading a gauge.

## Who It Serves

- **The public and younger students** first. It is the most game-like of
  the three and the most fun to watch.
- **Students in a course** well, for capacity and queueing lessons.
- **The owner** least, for expert play: the playful framing hides some
  of the real vocabulary, so the selected-machine view must still show
  proper metric names.

## Visual Language

- **Boxes.** White machines with a 3 px ink outline and a coloured
  nameplate by kind: teal for the edge (load balancer, later CDN and
  DNS), blue for compute, violet for data, ochre for customer gates.
  Customer gates sit outside the hall, like loading docks. External
  services are dashed outlines with a padlock and "OFF-SITE", outside the
  hall wall.
- **Lines and dots.** Belts are 16 px dark lanes with a faint centre dash
  for direction. Tokens ride them: **circle for segment 1, square for
  segment 2**, each with its own colour. **Density is rate, belt speed is
  latency.** The queue is the staging bay, a grid of slots in front of the
  machine with a count ("9/12"). Errors (not in the scene) would be
  tokens tipped into a reject bin beside the bay, with a count.
- **Gauges.** Vertical LED columns of ten segments on the machine face
  (CPU, RAM, DSK) with the value under each. Lit segments are outlined
  in ink, so lit vs unlit does not depend on colour. Warning turns the
  lit segments amber and adds "▲".
- **Grouping.** A region is a hall: a lighter floor plate, a thick wall
  and a black sign ("HALL · EU CENTRAL"). A network is a dashed line of
  dark-yellow floor paint with its name painted in a corner.
- **Not monitored.** The gauge slot is covered by a riveted grey plate
  with "?", and the machine says "disk gauge not fitted". The metaphor
  makes the purchase obvious: you fit a gauge.
- **Alerts.** A beacon on the machine (amber, with blinking rays; steady
  under reduced motion) and a hazard-striped band under its nameplate.
  An alarm card at the map's corner: hazard stripe, what, when, what the
  brake did, and a "✓ seen" acknowledgement. Critical (not in the scene)
  is a vermilion beacon, full stripes and "◆".
- **Speed control.** A gearbox lever in the dark control desk: a slot
  with notches x1, x10, x100, x1000 and an amber knob on the current one,
  a round pause button, and a "BRAKES TO x1 ON ALARM" badge that is
  struck through when no alert rule exists. The clock is an odometer.
- **Cost panel.** "This month's bill" on a clipboard: a row of crates
  whose widths are proportional to each item's cost, the selected box's
  crate amber with selection handles and a tag ("app-1 · $80"). Below, a
  short list with the selected row bold, the kit total, and team and
  fixed costs.
- **Customers panel.** One row per segment, led by its token shape:
  large Apdex, a five-step mood scale (leaving, grumbling, fine, happy,
  fans) with a pointer at the satisfaction value, then trend, a "▲ under
  target" tag and the renewal date. The gate on the map shows the same
  mood pips.
- **Signals.** Tickets are letters: an envelope with a count waits under
  the customer gate on the map, and the Mailbox clipboard lists them with
  their token shape and time, plus "Social media: quiet".

## Palette and Typography

Light with a dark control desk.

| Token | Value | Use |
|---|---|---|
| `--ws-floor` / `--ws-hall` | `#E4DFD5` / `#F2EFE9` | outside / inside a region |
| `--ws-wall` | `#8C857A` | hall walls |
| `--ws-ink` | `#2A2723` (13:1 on hall) | outlines, text, control desk |
| `--ws-ink-2` | `#5E574F` (6.2:1) | secondary text |
| `--ws-belt` | `#3A3632` | belts |
| `--ws-plate-edge` / `-compute` / `-data` / `-client` | `#1F7F77` / `#2F6DB5` / `#7448A8` / `#A35F0C` | nameplates; white text on each ≥ 4.8:1 |
| `--ws-token-1` / `--ws-token-2` | `#F5C542` circle / `#8EC5FF` square | segment tokens, ≥ 6.6:1 on the belt |
| `--ws-ok` | `#3CC8B4` | steady lamp, lit LEDs (always ink-outlined) |
| `--ws-warn` | `#F2A900` | beacon, stripes, warning LEDs |
| `--ws-crit` | `#E0452B` | critical beacon, with full stripes and ◆ |
| `--ws-paint` | `#9C7A00` (3.5:1) | network floor paint |
| `--ws-cover` | `#A8A196` | cover plate: not monitored |

- **Type.** `--ws-font`: a rounded sans (SF Pro Rounded, Nunito, Varela
  Round, falling back to Trebuchet MS and the system sans) for names.
  `--ws-font-num`: a condensed DIN-like face (DIN Alternate, Bahnschrift,
  Roboto Condensed) for numbers. Sizes 11 / 12 / 14 / 18 / 26 px.
- **Colour-blind safety.** Segments differ by token shape first and
  colour second. States use a beacon *plus* stripes *plus* a glyph
  (▲ warning, ◆ critical). The one red in the set (critical) is never
  paired with green, and "ok" is teal. Lamps and LEDs carry ink outlines,
  because amber and teal on a light face fall under 3:1 on their own.

## Growth and Speed

- **v0.1 to v0.6.** Charming at this size: three machines and two belts
  make a readable diorama.
- **v0.8, multi-region.** Heaviest. Each machine is large, and bays and
  belts take room, so a multi-region system needs two zoom levels: the
  floor (machines, bays, tokens) and a site plan, where each hall becomes
  one block with summary lamps and only the belts between halls show.
  Belts that cross regions become "freight lines" between halls. Without
  that, the floor becomes the spaghetti factory games are known for.
- **x1000.** Tokens keep their tempo. The beacons and the blinking need
  a rate limit at speed (one blink per real second at most), or the
  floor flickers when many alarms fire.

## Strengths, Risks, Weight

- **Strengths.** Queues are visible as physical piles, which is the core
  capacity lesson; the most game-like and memorable look; strong
  metaphors for paying to see ("fit a gauge") and for cost (crates); a
  grid floor suits a future editing mode (place and snap machines).
- **Risks.** Closest to the factory-game genre, so it will be compared
  with Factorio and shapez even with its own palette and no borrowed art;
  the art direction must stay disciplined. The metaphor can hide the
  real terms (a "sorter" is a load balancer); labels must keep the real
  names. Largest drawing cost, and the worst scaling of the three without
  the site-plan zoom.
- **Implementation weight: large (about 2.5×).** Many custom drawn
  components (machine faces, bays, LED columns, beacons, belts with
  corners, crates, the lever), a tile grid with snapping, two zoom levels,
  and probably a Canvas or PixiJS layer for tokens earlier than the other
  two, because tokens are bigger and more numerous. Tailwind helps the
  panels only; the map is bespoke SVG or Canvas.
