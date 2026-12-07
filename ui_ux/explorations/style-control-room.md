# Style A: Control Room

Mockup: [style-control-room.html](style-control-room.html). Scene:
[reference-scene.md](reference-scene.md).

## Mood and Intent

The player sits on call in a dark operations room. The map is a live
instrument panel: thin vector lines on a near-black canvas, light
particles for traffic, monospace numbers everywhere, and colour held back
for state. Calm when things are fine, loud only where something is wrong.
It borrows the genre of the ops dashboard and the oscilloscope, not any
one product. It is deliberately not a retro green terminal. The game's
lesson that seeing costs money is native to this look: an unbought metric
is a dead channel on the panel ("N/M", hatched), the way a real console
shows a missing feed.

## Who It Serves

- **The owner and SRE-minded students** first. It looks like the tools
  they will use at work (metrics consoles, log streams, alert strips), so
  what they learn transfers.
- **The public** less well. It reads as serious and expert, which suits a
  teaching tool and puts off a casual player.

## Visual Language

- **Boxes.** Dark panels with a 1 px outline and a header strip carrying
  a kind tag in blue monospace caps (`LB`, `APP`, `DB`, `CLIENTS`). Client
  groups are boxes too, with their Apdex shown on the box. External
  services (the backup target) have a dashed outline, no fill, and the
  caption "no metrics".
- **Lines and dots.** Orthogonal 1.5 px lines. Dots are small glowing
  particles. **Density is rate** and **speed is latency**: slower dots
  mean slower answers. **Colour marks a hop slower than its journey
  threshold**: teal when within it, amber when over. The slow hop also
  gets a tag on the line ("▲ p95 410 ms"). A queue shows as dots packed
  at the box's input. Errors (not in the scene) are magenta hollow dots
  that leave the line.
- **Gauges.** One thin horizontal bar per metric (CPU, RAM, DSK), with
  the number in monospace at the right. A pale band behind the bar shows
  the min–max since the last frame, so a spike at x1000 is not lost
  between snapshots.
- **Grouping.** A region is four corner brackets with a spaced monospace
  caption ("REGION · EU-CENTRAL · ZONE A"). A network is a dotted
  rectangle with its range in small type.
- **Not monitored.** The gauge track is hatched, the value reads `N/M`,
  and a `⊘` caption names what is missing ("disk not monitored"). Nothing
  is greyed out to look "zero": unknown never looks like a value.
- **Alerts.** A full-width strip under the top bar: amber left border,
  `▲ ALERT` tag, rule, fire time, what happened to the speed, and an
  acknowledgement state at the right. On the map the box gets an amber
  frame, a `▲` in its header, and a slow pulse (off under reduced
  motion).
- **Speed control.** A segmented control: pause, x1, x10, x100, x1000,
  the current step inverted. Next to it an armed indicator, "AUTO-x1 ON
  ALERT · ARMED", which reads "OFF" when no alert rule exists. That is
  the no-monitoring case, where nothing slows the game down.
- **Cost panel.** A monospace ledger: total run-rate in the panel header,
  infrastructure rows with amount and share, team and fixed costs below.
  The selected box's row is inverted with a white bar at the left, and
  the stacked share bar under the table lights its segment white.
  Unbilled usage sits at the foot.
- **Customers panel.** One block per segment: large monospace Apdex, a
  24-hour sparkline against a dashed target line, a state chip ("▲ BELOW
  0.85"), then size, trend, satisfaction and MRR on one line.
- **Signals.** A timestamped log: tickets, alerts, speed changes, social
  spikes, each with a coloured kind column, and a footnote on how late
  tickets arrive. It is the no-monitoring UI and the incident timeline at
  once.

## Palette and Typography

Dark only in the mockup. A light "day shift" set is sketched below for
projectors in bright rooms.

| Token | Dark | Day shift (proposed) | Use |
|---|---|---|---|
| `--cr-bg-0` | `#0B0F14` | `#F4F6F8` | canvas |
| `--cr-bg-1` | `#111821` | `#FFFFFF` | panels, box body |
| `--cr-bg-2` | `#18212C` | `#E8EDF2` | box header, raised rows |
| `--cr-rule` | `#2A3644` | `#C7D0DA` | hairlines, idle lines |
| `--cr-ink-1` | `#E6EDF3` (16.3:1) | `#0E141B` | values, names |
| `--cr-ink-2` | `#A3B1BF` (8.8:1) | `#46525F` | secondary text |
| `--cr-ink-3` | `#7D8B9B` (5.1:1 on panel) | `#5F6B78` | labels, never values |
| `--cr-ok` | `#3DD6C6` (9.9:1) | `#00897B` | healthy flow, ok |
| `--cr-warn` | `#F2B544` (9.7:1) | `#A86A00` | warning, slow hop |
| `--cr-crit` | `#FF5FA2` (6.3:1) | `#C2185B` | critical, errors |
| `--cr-info` | `#7AA7FF` (7.5:1) | `#2F5FD0` | kind tags, info events |

- **Type.** `--cr-font-ui`: Inter, falling back to the system sans, for
  names. `--cr-font-data`: the system monospace (JetBrains Mono, SF Mono,
  Menlo, Consolas) with tabular numbers, for every number and code-like
  label. Sizes 11 / 12 / 13 / 16 / 24 px.
- **Colour-blind safety.** No red or green: the state ramp is teal,
  amber, magenta, which stay apart under deuteranopia and protanopia, and
  each state also has a glyph (● ok, ▲ warning, ◆ critical) and a text
  chip. Unknown is a hatch plus "N/M", never a colour. Ratios are WCAG
  contrast against the panel colour.

## Growth and Speed

- **v0.1 to v0.6.** Three to a dozen boxes fit with room to spare. The
  dense, small type is what lets it hold a lot.
- **v0.8, multi-region.** Holds up best of the three. Each region frame
  can collapse into a summary tile (aggregate gauges, worst state, one
  line in and out per neighbour), and lines between regions stay thin. The
  risk is a wall of numbers: it needs semantic zoom, with numbers hidden
  below a zoom threshold and only state glyphs left.
- **x1000.** Dots keep their tempo. Gauges show the min–max band, so a
  20-second spike stays visible. The signals log needs grouping at speed
  ("TICKET ×14 in the last game hour") or it scrolls away.

## Strengths, Risks, Weight

- **Strengths.** Highest information density; teaches the real vocabulary
  of the trade; "not monitored" is a first-class, believable state;
  cheapest to build; scales furthest.
- **Risks.** Looks like every system-design canvas (Breakscale, PaperDraw
  and most of the genre are dark boxes on a dark grid), so arch_gm would
  read as "another simulator" rather than a game. Customers live in the
  side panel, not on the map, which works against the game's core lesson
  that only what customers feel counts. Dark UIs wash out on many
  classroom projectors (hence the day-shift set). Austere for the public.
- **Implementation weight: small to medium (baseline 1×).** Rectangles,
  orthogonal lines and text in one SVG; a Vue component per box kind;
  Tailwind theme colours mapped to the CSS variables; panels are plain
  HTML. Only the glow filter costs anything, and it can go at scale. Dots
  in SVG are fine up to a few hundred, then move to a Canvas layer under
  the SVG boxes.
