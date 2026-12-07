# Style explorations

Three visual directions for arch_gm's game screen, for the owner to choose
from. They answer a style question only: how the map, its gauges and the
panels look and read. They are not a front-end design (no flows, no
screen inventory), and none of it is decided.

Each direction draws the same moment, described in
[reference-scene.md](reference-scene.md), so they can be compared on style
alone: two customer segments, a load balancer, two app servers (one at
88% CPU), a database with an unmonitored disk, an off-site backup, the
cost panel with app-1 selected, the customers panel, speed at x100 and one
active alert.

| Direction | Mockup | Notes |
|---|---|---|
| A. Control Room | [style-control-room.html](style-control-room.html) | [style-control-room.md](style-control-room.md) |
| B. Service Lines | [style-service-lines.html](style-service-lines.html) | [style-service-lines.md](style-service-lines.md) |
| C. Workshop | [style-workshop.html](style-workshop.html) | [style-workshop.md](style-workshop.md) |

Open the HTML files in any browser. They are self-contained (inline SVG
and CSS, no network). The dots move with SVG animation, so no script is
needed. A short inline script freezes them when the system asks for
reduced motion. They are drawn for a 1440 × 900 window.

## Comparison

| | A. Control Room | B. Service Lines | C. Workshop |
|---|---|---|---|
| **Genre borrowed** | ops console, oscilloscope | transit diagram | factory floor, logistics |
| **Theme** | dark (light "day shift" sketched) | light | light, dark control desk |
| **Serves first** | owner, SRE-minded students | students, public | public, younger students |
| **Where customers show** | client boxes and side panel | on the map: each segment is a line through the boxes it uses | token shapes on belts, gates with mood pips |
| **Rate / latency** | dot density / dot speed; amber dots on a hop over its threshold | rider density / rider speed | token density / belt speed |
| **Queue** | dots packed at the input, "queue 9" | riders bunched at the platform | staging bay, 9 of 12 slots full |
| **Not monitored** | hatched track, "N/M" | dashed ring, "?" | riveted cover plate, "gauge not fitted" |
| **Alert** | full-width strip, amber frame, pulse | notice flag pinned to the station, ring | beacon, hazard stripes, alarm card |
| **Speed control** | segmented buttons, "AUTO-x1 · ARMED" | pill, "Slow to x1 on alerts" switch | gearbox lever, "BRAKES TO x1" badge |
| **Cost panel** | monospace ledger, inverted row | stacked bar with callout, dotted list | crates sized by cost |
| **Colour-blind strategy** | teal / amber / magenta plus ● ▲ ◆ glyphs | Okabe-Ito lines plus line pattern and badge shape; rings for state | token shape first; beacon plus stripes plus glyph |
| **Teaching strength** | seeing costs money; real vocabulary | only what customers feel counts; dependencies | queues and the utilisation knee |
| **Scales to v0.8** | best: collapsible region tiles | hardest: needs bundling and segment focus | heavy: needs a site-plan zoom |
| **At x1000** | min–max bands keep spikes visible | calmest | beacons need a blink limit |
| **Main risk** | looks like every system-design simulator | line count grows with segments | closest to factory games; drawing cost |
| **Build weight (Vue + SVG)** | small to medium, 1× | medium, about 1.5× | large, about 2.5× |

Shared to all three, and worth keeping whichever is chosen:

- **Dot tempo never follows game speed.** Dots picture rates, so at x1000
  they move as at x1, and the clock and speed control carry the speed.
- **Unknown never looks like zero.** An unmonitored metric has its own
  pattern and wording, never an empty or grey bar that reads as "0".
- **State is never colour alone.** Every state has a glyph or pattern and
  a word.
- **The selected box is marked on the map and in the cost panel at
  once,** with the same treatment in both.

## Recommendation

*This is my recommendation; the owner chooses.*

**B, Service Lines, as the base**, with two borrowings:

- **from C, the staging bay:** a short strip of slots at each station's
  platform that fills as the queue grows. It is the clearest picture of
  the utilisation knee in the three mockups, and it fits a station as
  well as a machine;
- **from A, the min–max band** behind each gauge, and monospace tabular
  numbers in the readouts, so spikes survive x1000 and numbers line up.

Why B:

- **It shows the game's first principle on the map.** Only what customers
  feel counts, and in B every box shows which customers ride through it.
  In A they are in a side panel; in C they are token shapes you have to
  look for.
- **It looks like arch_gm, not like another simulator.** The
  system-design tools in the prior-art survey are mostly dark boxes on a
  dark grid, which is where A lands. B is distinct without copying a
  game.
- **It serves the audience the roadmap reaches first.** Students and a
  demonstration come before going public; a light, legible map projects
  well in a classroom and reads without SRE vocabulary.
- **Its cost is in one known place.** The line geometry (octilinear
  routing, parallel offsets) is a bounded problem, and hand-placed
  station positions from the scenario keep it manageable. C's cost is
  spread across many drawn components.

What would change my mind:

- **If v0.8's map density matters more than approachability, take A.** It
  scales furthest and costs least. Its weaknesses (customers off the map,
  the generic look) can be softened by tinting dots per segment.
- **If the public, not students, is the real first audience, C deserves
  a second look.** It is the most fun to watch, but it needs the
  site-plan zoom designed before v0.8 and a disciplined art direction.

B's own risk needs a rule before v0.8, not after: **a limit of about four
parallel lines per corridor, then a bundled band, and a "focus one
segment" mode that dims the others.** That belongs in the design system
once a direction is chosen.
