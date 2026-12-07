# Style B: Service Lines

Mockup: [style-service-lines.html](style-service-lines.html). Scene:
[reference-scene.md](reference-scene.md).

## Mood and Intent

The architecture drawn as a transit map on warm paper. **Each customer
segment is a coloured line**, and it runs through every box its requests
use: the Small shops line leaves its terminus, passes the load balancer,
branches to both app servers, and rejoins at the database. Where two
segments share a corridor they run side by side, as transit lines do.
The look is calm, legible signage: thick lines at 0°, 45° and 90°, white
stations with heavy outlines, bold sentence-case labels, pale fare-zone
tints for regions. It borrows the genre of transit diagrams. It does not
use Mini Metro's geometric station shapes, typed passengers or
line-drawing verb: stations are labelled boxes, and lines are fixed by the
architecture, not drawn by the player.

The point of the style is the game's first principle: only what customers
perceive counts. The map answers "who rides through this box?" at a
glance, so a hot app server is visibly a problem for both segments, and a
box no line passes through is visibly one nobody feels.

## Who It Serves

- **Students and the public** first. It is the most approachable of the
  three, reads like a diagram from a lecture, and projects well (light
  background, thick shapes).
- **The owner** well enough. Less dense than Control Room, so expert
  readouts sit behind selection or in the side panel.

## Visual Language

- **Boxes.** White rounded rectangles with a 3 px ink outline: stations.
  Client segments are termini with the line's badge (a circle "S" for
  segment 1, a rounded square "E" for segment 2: the badge shape differs,
  not only its colour). The load balancer is an interchange capsule where
  lines enter and branch. External services have a dashed outline and sit
  outside every zone.
- **Lines and dots.** 6 px lines in the segment's colour; segment 2 also
  carries a dashed dark core, so the two never differ by hue alone.
  Infrastructure-only traffic (backups, replication) is a thin grey dotted
  "night line" with its schedule written along it. Dots are small white
  riders on the line. **Density is rate, speed is latency.** A queue is
  riders bunched at the station's platform. The slow hop needs no extra
  colour: its riders crawl and pile up, and the station's subtitle gives
  the p95 ("410 ms").
- **Gauges.** Three small 270° arc gauges under each station (CPU, RAM,
  DISK), the value in the centre. A warning arc turns dark orange, gets
  thicker, and its key gains "▲".
- **Grouping.** A region is a pale tinted zone with a numbered zone badge
  and its name in spaced caps ("1 EU CENTRAL"). A network is a fine dotted
  contour inside it, labelled at a corner.
- **Not monitored.** The arc becomes a dashed grey ring with "?" in the
  centre, and a caption under the station says what is missing ("Disk not
  monitored").
- **Alerts.** A notice flag (speech-balloon shape, pale orange fill, dark
  orange border) pinned to the station: what, since when, acknowledged or
  not. The station gets an orange ring and a "!" warning triangle.
  Critical (not in the scene) is a double ring in vermilion with "◆".
- **Speed control.** A rounded pill: pause, x1, x10, x100, x1000, current
  step filled in ink. To its left a switch, "Slow to x1 on alerts", which
  shows off when no alert rule exists.
- **Cost panel.** Large total, then one stacked bar of the infrastructure
  split by box, with the selected box's slice filled in ink and a callout
  above it ("app-1 · $80 · 9.5%"). A dotted-leader list below, the
  selected row bold, team and fixed costs under a rule.
- **Customers panel.** One card per segment, led by its line badge: large
  Apdex with its target, then an **Apdex split bar** (satisfied in ink,
  tolerating in grey, frustrated hatched orange) with the three
  percentages written under it. The split shows *why* the score is what
  it is, which is the teaching value. Then size, trend, mood (the
  satisfaction stock) and a "below target" chip.
- **Signals.** Tickets appear twice: as a small tag hanging off the
  terminus that sent them (on the map, where the customer is), and as a
  row in the Notices card with the segment badge. Notices also hold the
  alert and the "no social spike" line.

## Palette and Typography

Light only. A dark variant is possible, but lines on paper are this
style's identity.

| Token | Value | Use |
|---|---|---|
| `--sl-paper` | `#F7F5F0` | page and map |
| `--sl-card` | `#FFFFFF` | stations, panels |
| `--sl-ink` | `#1B1E23` (15.3:1) | outlines, text |
| `--sl-ink-2` | `#555B66` (6.3:1) | secondary text |
| `--sl-rule` | `#DDD8CE` | rules, gauge track |
| `--sl-zone` | `#E9EEF4` | region tint |
| `--sl-seg-1` | `#0072B2` (4.4:1 on zone) | segment 1 line |
| `--sl-seg-2` | `#B05C8E` (3.8:1 on zone) + dashed ink core | segment 2 line |
| `--sl-sys` | `#727780` (3.9:1 on zone) | backup and replication lines |
| `--sl-warn` | `#B87400` (3.5:1) | warning ring and arc |
| `--sl-crit` | `#D55E00` | critical double ring |
| `--sl-unknown` | `#B9B4AA` dashed | not monitored |

- **Type.** `--sl-font`: Avenir Next, Segoe UI, Helvetica Neue, system
  sans; weights 500, 700, 800; tabular numbers. Sizes 11 / 12 / 14 / 18 /
  28 px. Signage rules: bold sentence case for names, small caps only for
  zone names.
- **Colour-blind safety.** Segment hues start from the Okabe-Ito set,
  darkened to reach 3:1 against the zone tint. The two segment colours
  have similar luminance, so they are also told apart by a line pattern
  (the dashed core) and a badge shape (circle, square). States use rings
  and glyphs (single ring ▲, double ring ◆, dashed ring ?), never colour
  alone. Segment colours and state colours never share an element type:
  lines carry segments, station rings carry state.
- **Segment palette beyond two.** Okabe-Ito gives about six more line
  colours, each paired with its own core pattern (none, dashed, dotted,
  double) and badge shape. Past six segments, lines need grouping (see
  below).

## Growth and Speed

- **v0.1 to v0.6.** Ideal. With one to three segments the map is clearer
  than a plain box diagram, because the lines say who depends on what.
- **v0.8, multi-region.** The hardest case of the three. Regions are
  natural (fare zones, and the map can follow geography), and most
  corridors carry only the segments of their own region. But a shared
  global component (DNS, a CDN, a cross-region database) collects every
  line. Mitigations: corridors carry at most about four parallel lines,
  then bundle into one striped band with badges; selecting a segment
  dims every other line; replication between regions stays a grey night
  line. Station positions come from the scenario (hand-placed), not from
  automatic layout.
- **x1000.** The calmest of the three: riders keep their tempo and
  nothing flashes. The Notices card groups repeats ("8 tickets from S in
  the last game hour").

## Strengths, Risks, Weight

- **Strengths.** Puts customers on the map, which is the game's
  differentiator and first principle; teaches dependency ("this box
  carries both segments") without words; the Apdex split bar teaches the
  metric itself; the most approachable for students and public; projects
  well; looks unlike the dark-canvas simulators.
- **Risks.** Line count grows with segments × corridors, so the v0.8+
  map needs the bundling and focus rules above, and they must be designed
  before v0.8, not after. A transit look can be mistaken for Mini Metro
  if anyone adds geometric station shapes or a line-drawing verb; keep
  stations as labelled boxes. Lower density means more readouts move
  into the side panel and the selected-box view.
- **Implementation weight: medium (about 1.5×).** Stations, arcs and
  panels are simple SVG and HTML. The cost is the line geometry:
  octilinear routing between hand-placed stations, and offsetting
  parallel lines through shared corridors (the mockup cheats with
  diagonal-safe translations; the general case needs polyline offsetting,
  a few hundred lines of geometry code). Vue Flow's stock edges won't draw
  parallel lines, so plan on a custom edge layer. Dots as in Control Room:
  SVG first, Canvas later.
