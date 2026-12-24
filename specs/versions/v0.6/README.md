# v0.6: observability and alerting

The player buys the means to see: request and disk figures, an outside
check, alerts with two levels, in a window of its own.

Status: **master spec and specimens approved** (2026-12-23, D689); the
[build plan](build-plan.md) is approved (2026-12-24, D692). The scope, the main
rules and the structural design are ruled (spec D661–D675, D685, D687);
the calls made in the owner's stead (D676–D684) are accepted (D686).
Wave 1 is in progress: see the [wave log](wave-log.md).

## Contents

| Document | What it is |
|---|---|
| [owner-brief.md](owner-brief.md) | The owner's words, and how they were read |
| [master-spec.md](master-spec.md) | What v0.6 builds and how done is judged; its section 17 lists the calls to review |
| [build-plan.md](build-plan.md) | How v0.6 is built: chunks, waves, gates. Approved |
| [design.md](design.md), [map.md](map.md) | The architect's structural design, approved, and the code as it was found |
| [probes.md](probes.md) | What the design had never tried, tried before building: results, and two points the owner has since ruled on |
| [player-sessions.md](player-sessions.md) | What to observe when two or three people play, whenever they are available |
| [pre-spec-review/](pre-spec-review/) | What had been written for v0.6, checked against `main` at 4ee5aff7: [product](pre-spec-review/spec.md) (S1–S28), [structure](pre-spec-review/architecture.md) (A1–A19), [design](pre-spec-review/ux.md) (U1–U18). Dated reviews: where they differ from the rulings, the rulings win |

## Ruled

| Subject | Ruling | Decision |
|---|---|---|
| Scope | request and disk figures, an outside check, buying and cancelling in play, alerts on backups, the backup overview; no map editing | D661, D482 |
| The window | apart from the side column; up to three pinned graphs per box, and a default for all | D662 |
| Alerts | warning (speed unchanged) or critical (drops to x1); averages over a period | D663 |
| Alerts that act by themselves | later; the alert's shape leaves room | D664 |
| Logs and traces | counts of errors and warnings; detail in v0.8 | D665 |
| Sources | handmade, bought, service; paid ones stopped at any time | D667 |
| Today's metrics and alerts | stay free | D668 |
| A figure that stops | shown as stopped, its alert not resolved, the cause never given | D669 |
| A told data loss | drops the speed to x1 | D670 |
| Reach of bought monitoring | every box connected to its host; all dark when the host dies | D672 |
| Structure | the design's four calls and defaults | D673 |
| The window's place | a third view beside Boxes and Lanes; the Alerts tab moves into it | D674 |
| Size of `sim.Game`, the packages and the screens' folders | checked by the quality gate, which fails; a rule for every version | D675, D687 |
| The history file | up to 128 MiB | D685 |
| The default pinned graphs | changing them leaves customised boxes alone; "Apply to all boxes" replaces | D690 |
| A box on the map | shows its pinned figures | D691 |
| The size plan's corrections | `avail`'s planned size, two current cuts, two rows measured with chunk 1's code in | D693 |
| The names other programs read | as recommended; the list of figures' short names, units and groups still to be shown | D694 |
| Buying monitoring with too little cash | never refused: booked, as a hardware order is; bankruptcy below the overdraft | D696 |
| Several reasons on one tick | critical alert, then data loss, then offer, for the speed and the `wait`; for the `wait`, a warning comes between the last two | D697, D705 |
| The size check's ways round | closed by a fix chunk that opens wave 2 | D701 |
| A site cut off | software installed there goes silent unless the player is on that site; a rented service is readable from anywhere | D702 |
| A scenario event on a sold figure | fires whether or not the player bought monitoring | D703 |
| The gate's acceptance test | closed on every figure but the game's own | D704 |
| Whole graphs on a 1440 × 900 screen | about two is kept, judged when the owner plays it | D695 |
| Capacity estimate, board meeting | v1.x | D666, D671 |

## Calls accepted by the owner (D686)

In plain words, with what else was possible: the
[master spec](master-spec.md) §17.

| Decision | Subject | §17's rows |
|---|---|---|
| D676 | which source shows what | 1, 5, 16 |
| D677 | the hardware sensor for sale | 7 |
| D678 | alert details | 3, 8, 10, 11, 12, 19 |
| D679 | logged errors and warnings | 2 |
| D680 | backup figures, the 3-2-1 rule, backup storage | 4, 6, 17 |
| D681 | "no requests" | 9 |
| D682 | buying, stopping, starting prices | 14, 15, 19 |
| D683 | which lines connect | 18 |
| D684 | a push's visitors count | 20 |
| D670 | a told loss holds nothing | 13 |

## Open, for the owner

- Before chunk 7 is built: the list of each figure's short name, unit and
  group (G5).
- Before the build's second stop: O103, who checks the new screens with a
  screen reader.
- To review, blocking nothing: D706, a scenario event may depend on a sold
  figure only where the scenario sells it; D711, an author's "run until"
  waiting for "has no data" on a figure only an event watches is refused
  (both the architect's calls).
- Before chunk 12: O108, `sim/monitoring`'s planned size raised or not.
- Before chunk 20's author's path: O109, whether an author's run stops by
  itself on a told data loss.
- Blocking nothing: whether a short explanation of a finished game comes
  before v1.0; O95, automated remediation, a later version.

## Next

1. Wave 1 is built and gated.
2. documentalist brings the declared intent in line with the master spec
   (G4), before wave 2.

**Whenever people are available,** holding up nothing (D699): two or three
play first-server and coworking-space
([player-sessions.md](player-sessions.md) says on which build). Finding
them is the owner's (D688). What they teach goes into the waves not yet
built. Not held yet (G3).
