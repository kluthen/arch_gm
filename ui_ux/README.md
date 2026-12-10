# arch_gm: UI/UX

> **Changes since v0.2**
> - *New:* the root's v0.3 work and its specimens ([v0.3 at the Root](#v03-at-the-root))
> - *Changed:* the root no longer reads as v0.2 (the introduction)
> - *Removed:* nothing

The interface design for arch_gm's browser UI, which v0.2 adds to the
game: a dark operations console (direction A, "Control Room") where the
player runs a service on a map of boxes and lines, with gauges, a speed
control, alert rules, the game's notices, and the customers and money
that decide the game. The behaviour it serves is the v0.2 master spec
([specs/versions/v0.2/master-spec.md](../specs/versions/v0.2/master-spec.md));
the words are the [lexicon](../docs/lexicon.md)'s.

v0.2, the UI's first version, is frozen as built in
[versions/v0.2/](versions/v0.2/README.md), with the specimens the owner
reviewed, and released. v0.2's working record is in
[archive/v0.2/](archive/v0.2/README.md).

**[v0.3 changed]** The root states v0.3, "Customers and business, in
depth"
([specs/versions/v0.3/master-spec.md](../specs/versions/v0.3/master-spec.md),
section 14), marked against v0.2 (see below). v0.3's design is frozen at
its release gate in [versions/v0.3/](versions/v0.3/README.md), its
working record in [archive/v0.3/](archive/v0.3/README.md). The owner's
review of the calls made in the owner's stead and of the specimens is
still to come; a change it asks for becomes a correction. Work on the
next version has not started.

## v0.3 at the Root

**[v0.3 new]** What the root adds for v0.3, and how to find it.

- **What v0.3 adds.** Offers (a new flow and a new rail tab), several
  segments on the map, contract accounts with their outlook, signals,
  cash timing beside cash, objectives over a period, the result's
  per-segment additions, the briefing's segments, and every new notice
  and term.
- **Finding the changes.** Each changed document opens with a
  "Changes since v0.2" block; changed items carry `[v0.3 new]` or
  `[v0.3 changed]` (`grep -rn "v0.3 new\|v0.3 changed" ui_ux`); a
  document new in v0.3 says so under its title. The token source marks
  its v0.3 blocks in comments.
- **Prepared under delegation.** The owner was unavailable while v0.3
  was designed: every call made in the owner's stead is logged as a
  delegated call, for the owner's end review.
- **Specimens.** v0.3's new components are drawn, in every state, in
  [specimens/](specimens/index.html), as v0.2's were before its build.
  They are review material, not design source. In this run the build
  does not wait for the owner's specimen review: the review follows,
  and a change it asks for becomes a correction to the design and the
  build.

| Frozen version | What |
|---|---|
| [v0.2](versions/v0.2/README.md) | The first browser UI: game screen, home, briefing, result, alert rules, glossary |
| [v0.3](versions/v0.3/README.md) | Offers, several segments, contract accounts, signals, cash timing; its specimens still at the root for the owner's review |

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
| `versions/` | Approved versions' designs, frozen, each with a README of its decisions worth keeping: [v0.2](versions/v0.2/README.md) (with the specimens the owner reviewed), [v0.3](versions/v0.3/README.md) |
| [explorations/](explorations/README.md) | The three style directions mocked up before the choice; A is the one taken |
| [archive/](archive/README.md) | Closed milestones' working records, kept verbatim |

The flows and screens are listed, with links, in the strategy's
[Flow Index](strategy.md#flow-index). Screens are specified once, in
`screens/`, and flows refer to them by name.

Builders read the tier documents a piece at a time: `doc-get toc --ui
screens/game` lists a document's sections and labelled items, and
`doc-get ui game "States: Held"` prints one.
