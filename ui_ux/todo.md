# UI/UX work: where it stands

Read this first. Then [open-questions.md](open-questions.md).

## Status (2026-12-09)

- **v0.2: released and frozen as built** in
  [versions/v0.2/](versions/v0.2/README.md). The root now carries
  v0.3's work, marked against that copy.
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
- **v0.3's design: in progress, under the owner's delegation**
  (2026-12-09, branch `v0.3-prep`). Strategy, tokens and motion done;
  the delegated calls are D110 to D124 (questions Q26 to Q40, closed by
  delegation, and D125); Tier 3 written and the specimens drawn;
  ux-critic ALIGNED in round 3 save two spec-side dependencies, Q41
  and Q42, since closed against spec D225 and D226 (D126, D127). The
  build plan's G4: the handoffs aligned with MS v0.3 §11.1's field
  names (D128, D129). Spec D233 keeps lost accounts in the state: Q44
  closed and D130's stopgap retired (D131); the Customers tab lists
  lost accounts apart (D132; v0.3 wave 1, built in wave 5). Spec D234:
  the billing notice reads `charges` and an optional
  `invoice_payments` (D133; v0.3 wave 1). Before wave 5 (the UI
  build): an effect's amounts read as the server writes them (spec
  D247; D134); the Watch field leaves out a segment not yet active
  (spec D246; D135); spec D249's shapes confirmed, two wordings made
  explicit (D136). Wave 5 preflight: a signal not yet known (D137),
  re-reads coalesced (D138), the frame's `segments` counts only and
  spec D252's objective sentence (D139; Q45 closed). After chunk 16:
  the glossary handoff matches v0.2's shipped glossary (D140, a
  recorded correction to `versions/v0.2/`), and six rows take v0.3's
  money timing, lexicon included (D141); `web/src/glossary.json`'s
  rows to apply in chunk 20 or a follow-up. ux-critic: ALIGNED after
  fixing its finding (a sign-up pays at the next batch). Wave 5 gate:
  the clock's "+n" name confirmed (D142); the now line keeps its unit,
  code to follow (D143).

## Complete

- v0.2, the UI's first version: style choice, the three tiers, the
  specimens, the owner's approval, the build's corrections and the
  freeze as built. Record in [archive/v0.2/todo.md](archive/v0.2/todo.md).

## Next Unit of Work

1. When G11 closes: apply any call the owner changes, then archive
   D83 to D108 (`archive/`, skill milestone-archive).
2. v0.3: finish the Tier 3 units below, the specimens, and ux-critic's
   validation until ALIGNED; then the owner's end review of D110 to D124
   and of the specimens. When v0.3's design is approved, freeze it in
   `versions/v0.3/`.
3. Before v0.6 / v0.7: the strategy's Growth Ahead section.

## Tier 3 Progress

v0.2's units are as frozen; v0.3's rows say where each unit stands.

| Unit | State |
|---|---|
| screens/game, flows/control-speed, flows/leave-and-watch, flows/connection | written, validated |
| screens/box-details, screens/costs, screens/customers-and-cash, flows/act-on-a-box | written, validated |
| screens/alert-rules, screens/glossary, flows/alerts | written, validated |
| screens/home, screens/briefing, screens/result, flows/home-to-game, flows/game-end | written, validated |
| **v0.3:** flows/offers, screens/offers, flows/control-speed (offer reason) | written, validated (ALIGNED) |
| **v0.3:** screens/customers-and-cash, screens/costs, screens/alert-rules | written, validated (ALIGNED) |
| **v0.3:** screens/game, screens/box-details | written, validated (ALIGNED) |
| **v0.3:** screens/briefing, screens/result, screens/glossary | written, validated (ALIGNED) |
| **v0.3:** specimens/ | drawn, for the owner's review (predate a few corrections, listed in their index) |
| **v0.3, G4:** field alignment with MS §11.1 (customers-and-cash, game, offers, result, briefing, glossary, costs, alert-rules, flows/offers, flows/control-speed) | written, validated (ALIGNED, round 3) |
| **v0.3, wave 1:** lost accounts kept (spec D233): customers-and-cash (Lost part), briefing (Names), ui_common.css 4.20, specimen case | written, validated (ALIGNED) |
| **v0.3, before wave 5:** offers (effect amounts; specimens offers, rail-v03), alert-rules (segments not yet active), customers-and-cash (upcoming date, segment MRR) | written, validated (ALIGNED) |
| **v0.3, wave 5 preflight:** strategy (Not yet known), ui_common.css 4.5, customers-and-cash (Not yet known), alert-rules (now line), game (Frame; Segment count), flows/connection (Re-reads), offers (objective sentence; specimens) | written, validated (ALIGNED after fixing round 1's two findings) |
