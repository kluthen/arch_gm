# arch_gm: UI/UX

The interface design for arch_gm's browser UI, which v0.2 adds to the
game: a dark operations console (direction A, "Control Room") where the
player runs a service on a map of boxes and lines, with gauges, a speed
control, alert rules, the game's notices, and the customers and money
that decide the game. The behaviour it serves is the v0.2 master spec
([specs/versions/v0.2/master-spec.md](../specs/versions/v0.2/master-spec.md));
the words are the [lexicon](../docs/lexicon.md)'s.

v0.2, the UI's first version, is frozen as built in
[versions/v0.2/](versions/v0.2/README.md), with the specimens the owner
reviewed, and released. The root is the work in progress towards v0.3,
"Customers and business, in depth"
([roadmap](../docs/roadmap.md)); that work has not started, so the root
still reads as v0.2 and nothing is marked as changed. v0.2's working
record is in [archive/v0.2/](archive/v0.2/README.md).

| Frozen version | What |
|---|---|
| [v0.2](versions/v0.2/README.md) | The first browser UI: game screen, home, briefing, result, alert rules, glossary |

## How to Read It

Start with [strategy.md](strategy.md): who the interface is for, what it
must make visible, the trade-offs, and the policy every screen applies
to its empty, loading, error and other states. Then the design system,
then the flow or screen you need.

| Document | What |
|---|---|
| [strategy.md](strategy.md) | Tier 1: problem, context of use, mental models, trade-offs, edge-case policy, the index of flows and screens, what later versions will strain |
| [ui_common.css](ui_common.css) | Tier 2: the design tokens and component classes, with each component's states. Imported by `web/`; read by Tailwind |
| [motion.md](motion.md) | Tier 2: what moves and what must not: dots, alert attention, reduced motion |
| `flows/<name>/` | Tier 3: each flow's `intent.md` (why) and `handoff.md` (the steps and routing, for builders) |
| `screens/<name>/` | Tier 3: each screen's `intent.md` (focal point, hierarchy) and `handoff.md` (layout tree, components, keyboard, breakpoints, states) |
| [todo.md](todo.md) | Where the work stands and what comes next. Read first when resuming |
| [open-questions.md](open-questions.md) | Questions still open, with stable IDs |
| [decisions.md](decisions.md) | Append-only log of design decisions |
| [versions/](versions/v0.2/README.md) | Approved versions' designs, frozen, each with a README of its decisions worth keeping; v0.2's holds the specimens the owner reviewed |
| [explorations/](explorations/README.md) | The three style directions mocked up before the choice; A is the one taken |
| [archive/](archive/README.md) | Closed milestones' working records, kept verbatim |

The flows and screens are listed, with links, in the strategy's
[Flow Index](strategy.md#flow-index). Screens are specified once, in
`screens/`, and flows refer to them by name.

Builders read the tier documents a piece at a time: `doc-get toc --ui
screens/game` lists a document's sections and labelled items, and
`doc-get ui game "States: Held"` prints one.
