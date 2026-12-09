# UI/UX work: where it stands

Read this first. Then [open-questions.md](open-questions.md).

## Status (2026-12-09)

- **v0.2: released and frozen as built** in
  [versions/v0.2/](versions/v0.2/README.md). The root is identical to
  the frozen copy (only relative link depths differ) and carries no
  change marks.
- **v0.2's working record: archived** in
  [archive/v0.2/](archive/v0.2/README.md): decisions D1 to D82 and this
  file's v0.2 status record.
- **Pending: the owner's end review of v0.2's delegated calls** (G11,
  [specs/versions/v0.2/review.md](../specs/versions/v0.2/review.md),
  calls X16 to X18). D83 to D108 stay live in
  [decisions.md](decisions.md) until it closes. A call the owner
  changes becomes a new decision: applied at the root, and to
  `versions/v0.2/` only as a recorded correction if v0.2 itself ships
  the change.
- **v0.3's design: not started.** v0.3 is "Customers and business, in
  depth" ([docs/roadmap.md](../docs/roadmap.md)): segments, journeys,
  contracts, delayed signals, opportunities, marketing pushes. It waits
  on its spec.

## Complete

- v0.2, the UI's first version: style choice, the three tiers, the
  specimens, the owner's approval, the build's corrections and the
  freeze as built. Record in [archive/v0.2/todo.md](archive/v0.2/todo.md).

## Next Unit of Work

1. When G11 closes: apply any call the owner changes, then archive
   D83 to D108 (`archive/`, skill milestone-archive).
2. v0.3's design work, at the root, once its spec settles behaviour and
   personas: marked against `versions/v0.2/` (change blocks,
   `[v0.3 new]` / `[v0.3 changed]` tags) from the first edit. A design
   fix v0.2 itself still needs goes to the root and, as a recorded
   correction, to `versions/v0.2/`.
3. Before v0.6 / v0.7: the strategy's Growth Ahead section.

## Tier 3 Progress

All units are v0.2's, as frozen; v0.3 adds rows as its flows and
screens are designed.

| Unit | State |
|---|---|
| screens/game, flows/control-speed, flows/leave-and-watch, flows/connection | written, validated |
| screens/box-details, screens/costs, screens/customers-and-cash, flows/act-on-a-box | written, validated |
| screens/alert-rules, screens/glossary, flows/alerts | written, validated |
| screens/home, screens/briefing, screens/result, flows/home-to-game, flows/game-end | written, validated |
