# v0.3: customers and business, in depth

Status: archived 2026-12-10

v0.3's working record, archived at v0.3's release gate (branch
`v0.3-rg`). The design itself is not here: it is frozen in
[versions/v0.3/](../../versions/v0.3/README.md), and the root's tier
documents still state it.

**No decision is archived in this pass.** Every decision after D82
still waits on an owner review, and a log is archived only as a closed,
contiguous range:

- D83 to D108, v0.2's corrections while it was built, wait for v0.2's
  end review (G11, [specs/versions/v0.2/review.md](../../../specs/versions/v0.2/review.md)).
- D110 to D143, v0.3's design, are almost all delegated calls waiting
  for v0.3's end review (G6, [specs/versions/v0.3/review.md](../../../specs/versions/v0.3/review.md)):
  D110 to D125 as G6 lists them, and the later delegated calls (among
  them D137, the "not yet known" state, and D142 and D143, confirmed
  against the build at this gate). The five that are not delegated
  (D126, D131, D136, D139, D140) sit between them and stay with them.

They stay live in [decisions.md](../../decisions.md); archive them once
those reviews close.

| Document | What |
|---|---|
| [open-questions-Q26-Q45.md](open-questions-Q26-Q45.md) | Questions Q26 to Q45, verbatim: Q26 to Q40 closed by delegation, Q41, Q42, Q44, Q45 closed against the spec. Q23 to Q25 and Q43 were never issued |
| [todo.md](todo.md) | `todo.md`'s status record and Tier 3 progress for v0.3, verbatim |

## Where It Now Lives

Each archived question was closed by a decision still live in
[decisions.md](../../decisions.md); the decision names where the design
states it.

| ID | Question | Closed by | Now in |
|---|---|---|---|
| Q26 | where offers live on the game screen | D110 (live) | [screens/offers/handoff.md](../../screens/offers/handoff.md), [screens/game/handoff.md](../../screens/game/handoff.md#rail) |
| Q27 | what an offer's arrival does beyond the drop | D111 (live) | [flows/offers/handoff.md](../../flows/offers/handoff.md#arrival) |
| Q28 | whether accepting and declining confirm | D112 (live) | [screens/offers/handoff.md](../../screens/offers/handoff.md#components-and-content) |
| Q29 | how the deadline counts down | D113 (live) | [screens/offers/handoff.md](../../screens/offers/handoff.md#time-left) |
| Q30 | an offer still open on returning to a game | D114 (live) | [flows/offers/handoff.md](../../flows/offers/handoff.md#returning-to-a-game) |
| Q31 | several segments on the map | D115 (live) | [screens/game/handoff.md](../../screens/game/handoff.md#map) |
| Q32 | an activated segment's appearance | D116 (live) | [motion.md](../../motion.md#never-animated), [screens/game/handoff.md](../../screens/game/handoff.md#map) |
| Q33 | a contract segment's accounts | D117 (live) | [screens/customers-and-cash/intent.md](../../screens/customers-and-cash/intent.md#accounts-as-a-list) |
| Q34 | where the signals show | D118 (live) | [screens/customers-and-cash/intent.md](../../screens/customers-and-cash/intent.md#signals-live-here-not-on-the-map) |
| Q35 | receivables and the next 30 days | D119 (live) | [screens/customers-and-cash/intent.md](../../screens/customers-and-cash/intent.md#cash-timing-beside-cash) |
| Q36 | objectives' instants, periods and progress | D120 (live) | [screens/briefing/handoff.md](../../screens/briefing/handoff.md#objective-wording) |
| Q37 | the result's per-segment additions | D121 (live) | [screens/result/handoff.md](../../screens/result/handoff.md) |
| Q38 | the briefing's several segments | D122 (live) | [screens/briefing/handoff.md](../../screens/briefing/handoff.md#the-customers-part) |
| Q39 | unlocked actions and sizes | D123 (live) | [screens/box-details/handoff.md](../../screens/box-details/handoff.md) |
| Q40 | whether the build waits for the specimen review | D124 (live) | [README.md](../../README.md), [todo.md](../../todo.md) |
| Q41 | the scenarios listing's segments | D126 (live; spec D225) | [screens/briefing/handoff.md](../../screens/briefing/handoff.md#the-customers-part) |
| Q42 | self-serve, outlook and estimate in the lexicon | D127 (live; spec D225) | [screens/glossary/handoff.md](../../screens/glossary/handoff.md) |
| Q44 | a lost account's label | D131 (live; spec D233) | [screens/customers-and-cash/handoff.md](../../screens/customers-and-cash/handoff.md#components-and-content) |
| Q45 | the added objective's effect sentence | D139 (live; spec D252) | [screens/offers/handoff.md](../../screens/offers/handoff.md#open-offers) |

## Left in Place

| What | Role | Why it stays |
|---|---|---|
| [specimens/](../../specimens/index.html) | v0.3's specimens | The owner's review of them (G7) is open; the build plan links them there. When it closes, a change it asks for becomes a correction, and the specimens move into `versions/v0.3/specimens/` as v0.2's did |
| [explorations/](../../explorations/README.md) | v0.2's style mock-ups | Not v0.3's record; unchanged by this pass |
