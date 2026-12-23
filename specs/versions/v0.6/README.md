# v0.6: observability and alerting

The player buys the means to see: request and disk figures, an outside
check, alerts with two levels, in a window of its own.

Status: **draft master spec, every call accepted, approval pending with
the specimens** (2026-12-23). The scope, the main rules and the structural
design are ruled (spec D661–D675, D685, D687); the calls made in the
owner's stead (D676–D684) are accepted (D686). Nothing is built; there is
no build plan.

## Contents

| Document | What it is |
|---|---|
| [owner-brief.md](owner-brief.md) | The owner's words, and how they were read |
| [master-spec.md](master-spec.md) | What v0.6 builds and how done is judged; its section 17 lists the calls to review |
| [design.md](design.md), [map.md](map.md) | The architect's structural design, approved, and the code as it was found |
| [player-sessions.md](player-sessions.md) | What to observe when two or three people play, before the build |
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

- At the specimens: O96, whether changing the default pins overwrites a
  box's own; ux Q87, whether a box on the map shows its pinned figures.
- Blocking nothing: whether a short explanation of a finished game comes
  before v1.0; O95, automated remediation, a later version.

## Next

1. ux-writer finishes the specimens; the owner reviews them and approves
   the master spec with them.
2. The build plan, reviewed by the architect; its first chunk is the size
   check, engine and screens. The declared intent brought in line by
   documentalist.
3. **Before the build starts:** two or three people play first-server and
   one later scenario ([player-sessions.md](player-sessions.md)). Finding
   them is the owner's; steps 1 and 2 do not wait for it (D688).
