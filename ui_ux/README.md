# arch_gm: UI/UX

> **Changes since v0.4**
> - *New:* v0.5's first part, more boxes, at the root, and its specimens ([The Root](#the-root): v0.5 at the root; v0.5's specimens)
> - *New:* v0.5's second part, durability, at the root ([The Root](#the-root): v0.5's durability at the root)
> - *New:* v0.5 frozen in [versions/v0.5/](versions/v0.5/README.md), its specimens with it (the introduction; [The Root](#the-root): v0.5's specimens)
> - *Changed:* the root's version (the introduction); finding v0.5's changes ([The Root](#the-root): Through v0.4; Finding v0.5's changes)
> - *New:* v0.5.2's two corrections at the root, with no frozen copy of their own (the introduction; [The Root](#the-root): Finding v0.5.2's changes)
> - *Removed:* v0.4's marks at the root, kept in [versions/v0.4/](versions/v0.4/README.md)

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

v0.3, "Customers and business, in depth"
([specs/versions/v0.3/master-spec.md](../specs/versions/v0.3/master-spec.md),
section 14), is frozen at its release gate in
[versions/v0.3/](versions/v0.3/README.md), its working record in
[archive/v0.3/](archive/v0.3/README.md). The owner's review of the calls
made in the owner's stead and of the specimens is still to come; a
change it asks for becomes a correction.

v0.4, "Sites and hardware"
([specs/versions/v0.4/master-spec.md](../specs/versions/v0.4/master-spec.md),
approved by the owner on 2026-12-10; section 16 for the UI), is frozen
at its release gate in [versions/v0.4/](versions/v0.4/README.md), with
the specimens the owner approved, its working record in
[archive/v0.4/](archive/v0.4/README.md). The owner's end review of the
calls made in the owner's stead is still to come; a change it asks for
becomes a correction.

**[v0.5 new]** The root works toward v0.5. Its first part, "more
boxes" (any map of boxes and lines, journeys as call trees, third
parties, object storage, disk usage:
[specs/topology-and-call-trees.md](../specs/topology-and-call-trees.md),
section 17 for the UI), is designed at the root, marked against v0.4,
and accepted by the owner. Its second part, durability
(backup policies, backups, restores and their tests:
[specs/data-durability.md](../specs/data-durability.md), section 16
for the UI; master spec v0.5
[§25](../specs/versions/v0.5/master-spec.md)), is designed at the root
too, marked the same way. v0.5 is released and its design frozen in
[versions/v0.5/](versions/v0.5/README.md), with the specimens the owner
approved, its working record in [archive/v0.5/](archive/v0.5/README.md).
The owner's end review of the calls made in the owner's stead is still
to come; a change it asks for becomes a correction. The root keeps
v0.5's marks until design work on the next version starts.

**[v0.5.2 new]** v0.5.2, the engine reorganized
([release notes](../specs/versions/v0.5.2/release-notes.md)), is
released. It had no design round: two handoffs changed, to say that a
disk failure can halt a rebuild. It has no folder in `versions/`: its
design is [versions/v0.5/](versions/v0.5/README.md) with those two
corrections, which the root holds and marks, and the release tag
`v0.5.2` keeps. `versions/v0.5/` keeps the earlier words, which are what
v0.5 shipped.

## The Root

What the root holds, and how its changes are found.

- **[v0.5 changed]** **Through v0.4.** The root's documents state
  every version's design up to v0.4 as one, unmarked: sites and
  hardware, offers, several segments, contract accounts, signals, cash
  timing, and everything v0.2 built.
- **[v0.5 changed]** **Finding v0.5's changes.** Each changed document
  opens with a "Changes since v0.4" block; changed items carry
  `[v0.5 new]` or `[v0.5 changed]`
  (`grep -rn "v0.5 new\|v0.5 changed" ui_ux`); a document new in v0.5
  says so under its title. The token source marks its v0.5 blocks in
  comments.
- **[v0.5.2 new]** **Finding v0.5.2's changes.** The two changed
  handoffs, [flows/repair-hardware](flows/repair-hardware/handoff.md)
  and [screens/game](screens/game/handoff.md), carry a "Changes since
  v0.5" block, and their changed items `[v0.5.2 new]` or
  `[v0.5.2 changed]`
  (`grep -rn "v0.5.2 new\|v0.5.2 changed" ui_ux`).
- **v0.3's specimens.** v0.3's new components are drawn, in every
  state, in [specimens/](specimens/index.html), as v0.2's were before
  its build. They are review material, not design source, and stay at
  the root until the owner's review of them (gate G7 of
  [v0.3's build plan](../specs/versions/v0.3/build-plan.md)); a change it asks for
  becomes a correction to the design and the build.
- **[v0.5 new]** **v0.5 at the root.** The map at v0.5's scale
  (columns by call depth, third parties, back lines of a circular
  dependency, the compact form, scrolling), the Lanes view and its
  panel ([screens/lanes](screens/lanes/intent.md), the Read the lanes
  flow), object storage and a NAS, the DISK gauge, a box's data, the
  backups' place on every box, object storage on the bill, a resize
  below the data refused, and the omniscient readings (proposed).
  Every call is logged for the owner's review.
- **[v0.5 new]** **v0.5's durability at the root.** A box's backups in
  its Box tab (each data's tier, its policies with their last run as
  reported and their copies, proved or not, "Back up now", "Restore…"),
  the policy editor ([screens/backup-policy](screens/backup-policy/intent.md))
  with its live estimate beside the tier, the restore dialog
  ([screens/restore](screens/restore/intent.md)), the Protect and
  restore flow ([flows/protect-and-restore](flows/protect-and-restore/intent.md)),
  a restore's and an encrypted box's rows on the map, the durability
  notices, the ledger's storage, egress and courier lines, and their
  terms. Every call is logged for the owner's review.
- **[v0.5 new]** **v0.5's specimens.** Drawn beside v0.3's, their
  pages suffixed `-v05`, approved by the owner, and moved with v0.5's
  freeze to
  [versions/v0.5/specimens/](versions/v0.5/specimens/index.html).
  Review material, not design source.
- **v0.4 at the root.** Sites as frames on the map
  with their network gear, the player's location, the Site tab (the
  asset inventory, power, spares, orders, repair tickets, the shop), a
  site box's hardware in the Box tab, the Suppliers drawer (repair
  tickets to the landlord, the ISP and the vendor), the Repair
  hardware flow, and the new notices, ledger kinds, observables and
  terms. The screens' "you" is the player character
  ([specs/player-character.md](../specs/player-character.md)). Every call taken
  in the owner's stead is logged as a delegated call for the owner's
  review.
- **v0.4's specimens.** Drawn beside v0.3's, their
  pages suffixed `-v04`, approved by the owner with no change asked,
  and moved with v0.4's freeze to
  [versions/v0.4/specimens/](versions/v0.4/specimens/index.html).
  Review material, not design source.

| Frozen version | What |
|---|---|
| [v0.2](versions/v0.2/README.md) | The first browser UI: game screen, home, briefing, result, alert rules, glossary |
| [v0.3](versions/v0.3/README.md) | Offers, several segments, contract accounts, signals, cash timing; its specimens still at the root for the owner's review |
| [v0.4](versions/v0.4/README.md) | Sites and hardware: sites on the map, the Site tab, a site box's hardware, the Suppliers drawer, repairs; with the specimens the owner approved |
| [v0.5](versions/v0.5/README.md) | More boxes and durability: the map by call depth, lanes, disk and data, object storage, backups, the policy editor, restores; with the specimens the owner approved |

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
| `versions/` | Approved versions' designs, frozen, each with a README of its decisions worth keeping: [v0.2](versions/v0.2/README.md) (with the specimens the owner reviewed), [v0.3](versions/v0.3/README.md), [v0.4](versions/v0.4/README.md) (with its approved specimens), [v0.5](versions/v0.5/README.md) (with its approved specimens) |
| [explorations/](explorations/README.md) | The three style directions mocked up before the choice; A is the one taken |
| [archive/](archive/README.md) | Closed milestones' working records, kept verbatim |

The flows and screens are listed, with links, in the strategy's
[Flow Index](strategy.md#flow-index). Screens are specified once, in
`screens/`, and flows refer to them by name.

Builders read the tier documents a piece at a time: `doc-get toc --ui
screens/game` lists a document's sections and labelled items, and
`doc-get ui game "States: Held"` prints one.
