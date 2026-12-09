# v0.2: the UI's first version

Status: archived 2026-12-09

v0.2's working record, archived when v0.2 was released. The design
itself is not here: it is frozen as built in
[versions/v0.2/](../../versions/v0.2/README.md), and the root's tier
documents still state it. Decisions D83 to D108, v0.2's corrections
while it was built, are not archived: they wait for the owner's end
review of the delegated calls (G11) and stay live in
[decisions.md](../../decisions.md).

| Document | What |
|---|---|
| [decisions-D1-D82.md](decisions-D1-D82.md) | Decisions D1 to D82, verbatim: the style choice, v0.2's design calls (approved by the owner on 2026-12-08, ux D68), the specimens' fixes, the alignment with v0.1's names, the G6 freeze |
| [open-questions-Q18.md](open-questions-Q18.md) | Q18 (notices as the engine words them), as it stood when closed by ux D81 |
| [todo.md](todo.md) | `todo.md`'s status record for v0.2, every item done, with an archiving-pass addendum |

## Where It Now Lives

Each archived decision is stated as fact in the live design documents
below; rows marked **History** have no live home of their own. Later
revisions are named in the last column; "(live)" marks a revising
decision still in [decisions.md](../../decisions.md).

| ID | Decision | Now in | Revised |
|---|---|---|---|
| D1 | style direction A, Control Room | [strategy.md](../../strategy.md#mental-models), [ui_common.css](../../ui_common.css) |  |
| D2 | projection answered by a dark Projection display mode | [strategy.md](../../strategy.md#trade-off-analysis), [ui_common.css](../../ui_common.css) |  |
| D3 | ux Q2 to Q5 closed by the v0.2 spec | [strategy.md](../../strategy.md), [motion.md](../../motion.md#decorative-dots) |  |
| D4 | the game screen's layout | [strategy.md](../../strategy.md#trade-off-analysis), [screens/game/handoff.md](../../screens/game/handoff.md) |  |
| D5 | gauges are neutral | [ui_common.css](../../ui_common.css), [strategy.md](../../strategy.md#trade-off-analysis) |  |
| D6 | decorative dots | [motion.md](../../motion.md#decorative-dots) |  |
| D7 | alerts and notices never look alike | [ui_common.css](../../ui_common.css), [screens/game/handoff.md](../../screens/game/handoff.md) |  |
| D8 | the speed control | [flows/control-speed/handoff.md](../../flows/control-speed/handoff.md), [screens/game/handoff.md](../../screens/game/handoff.md) |  |
| D9 | resize is confirmed, restart is not | [screens/box-details/handoff.md](../../screens/box-details/handoff.md) |  |
| D10 | a box's share of the cost as two server figures | [screens/box-details/handoff.md](../../screens/box-details/handoff.md), [screens/costs/handoff.md](../../screens/costs/handoff.md) |  |
| D11 | overlays never cover the top bar and the alert strip | [ui_common.css](../../ui_common.css), [strategy.md](../../strategy.md#trade-off-analysis) |  |
| D12 | leaving | [flows/leave-and-watch/handoff.md](../../flows/leave-and-watch/handoff.md) |  |
| D13 | terms marked once per panel | [screens/glossary/handoff.md](../../screens/glossary/handoff.md) |  |
| D14 | no bundled web font | [ui_common.css](../../ui_common.css) |  |
| D15 | no single-key keyboard shortcuts in v0.2 | [strategy.md](../../strategy.md#trade-off-analysis) |  |
| D16 | connection states | [flows/connection/handoff.md](../../flows/connection/handoff.md) |  |
| D17 | home is one page | [screens/home/handoff.md](../../screens/home/handoff.md) |  |
| D18 | segments on the map open the Customers tab | [screens/game/handoff.md](../../screens/game/handoff.md) |  |
| D19 | history charts | [screens/box-details/handoff.md](../../screens/box-details/handoff.md) |  |
| D20 | no box selected on entry | [flows/act-on-a-box/handoff.md](../../flows/act-on-a-box/handoff.md) |  |
| D21 | the map's layout | [screens/game/handoff.md](../../screens/game/handoff.md) |  |
| D22 | the alert rule form | [screens/alert-rules/handoff.md](../../screens/alert-rules/handoff.md) |  |
| D23 | the clock | [screens/game/handoff.md](../../screens/game/handoff.md) |  |
| D24 | breakpoints | [ui_common.css](../../ui_common.css) |  |
| D25 | the notices strip | [screens/game/handoff.md](../../screens/game/handoff.md) |  |
| D26 | the end of a game | [flows/game-end/handoff.md](../../flows/game-end/handoff.md) |  |
| D27 | run until | [flows/control-speed/handoff.md](../../flows/control-speed/handoff.md) |  |
| D28 | the top bar fits 1280 by folding, not shrinking type | [screens/game/handoff.md](../../screens/game/handoff.md#top-bar) |  |
| D29 | the summary figures are not buttons | [screens/game/handoff.md](../../screens/game/handoff.md#rail) |  |
| D30 | the rail's first tab | [screens/game/handoff.md](../../screens/game/handoff.md#tab-switching) |  |
| D31 | a map key under the map | [screens/game/handoff.md](../../screens/game/handoff.md#map), [screens/glossary/handoff.md](../../screens/glossary/handoff.md) |  |
| D32 | the Box tab puts actions before reading | [screens/box-details/handoff.md](../../screens/box-details/handoff.md) |  |
| D33 | starting and reopening games | [flows/home-to-game/handoff.md](../../flows/home-to-game/handoff.md), [flows/game-end/handoff.md](../../flows/game-end/handoff.md) |  |
| D34 | the Alerts tab's details | [screens/alert-rules/handoff.md](../../screens/alert-rules/handoff.md), [screens/glossary/handoff.md](../../screens/glossary/handoff.md) |  |
| D35 | connection timings | [flows/connection/handoff.md](../../flows/connection/handoff.md), [flows/leave-and-watch/handoff.md](../../flows/leave-and-watch/handoff.md) |  |
| D36 | one drawer at a time | [screens/game/handoff.md](../../screens/game/handoff.md#layout-tree) |  |
| D37 | one source for formats and wording | [screens/game/handoff.md](../../screens/game/handoff.md#formats), [screens/briefing/handoff.md](../../screens/briefing/handoff.md#objective-wording) |  |
| D38 | the games list's statuses and order | [screens/home/handoff.md](../../screens/home/handoff.md) |  |
| D39 | the history chart's drawing rules | [screens/box-details/handoff.md](../../screens/box-details/handoff.md#history-chart) |  |
| D40 | segment counts refresh on customer notices | [screens/game/handoff.md](../../screens/game/handoff.md#stream-to-screen) | **History**: replaced by D51 (frames carry segment counts) |
| D41 | an in-page control stops the dots | [motion.md](../../motion.md#decorative-dots), [screens/game/handoff.md](../../screens/game/handoff.md#map) | Its default revised by D45 |
| D42 | a hold that ends by the alert resolving | [flows/control-speed/handoff.md](../../flows/control-speed/handoff.md) |  |
| D43 | the screens decide which terms are shown | [screens/glossary/handoff.md](../../screens/glossary/handoff.md), [flows/control-speed/handoff.md](../../flows/control-speed/handoff.md) |  |
| D44 | one drawer pattern | [screens/game/handoff.md](../../screens/game/handoff.md#layout-tree) |  |
| D45 | the system's reduced motion beats the dots toggle | [motion.md](../../motion.md#decorative-dots), [screens/game/handoff.md](../../screens/game/handoff.md#map), [ui_common.css](../../ui_common.css) |  |
| D46 | a frame with no new sample leaves the gauge as it was | [screens/game/handoff.md](../../screens/game/handoff.md#gauge-values) |  |
| D47 | the gap mark reads `nodata_minutes` | [screens/game/handoff.md](../../screens/game/handoff.md#gauge-values) |  |
| D48 | which texts come worded | [flows/control-speed/handoff.md](../../flows/control-speed/handoff.md#reason-lines) |  |
| D49 | progress from the action's own fields | [flows/act-on-a-box/handoff.md](../../flows/act-on-a-box/handoff.md#progress-and-completion), [screens/box-details/handoff.md](../../screens/box-details/handoff.md#components-and-content) |  |
| D50 | the rules as the endpoint gives them | [screens/alert-rules/handoff.md](../../screens/alert-rules/handoff.md), [flows/connection/handoff.md](../../flows/connection/handoff.md#refusals-in-words) |  |
| D51 | frames carry segments and objectives; journals re-read by index | [screens/game/handoff.md](../../screens/game/handoff.md#stream-to-screen), [flows/connection/handoff.md](../../flows/connection/handoff.md#connecting) | Its journal re-read revised by D56 (by tick) and D83 (`since` inclusive, live) |
| D52 | deleting, ordering, and a start someone else joined | [screens/home/handoff.md](../../screens/home/handoff.md), [screens/briefing/handoff.md](../../screens/briefing/handoff.md#starting-a-game) |  |
| D53 | the in-game briefing from the game's state | [screens/briefing/handoff.md](../../screens/briefing/handoff.md#briefing-text) |  |
| D54 | run until's bound is known to every tab | [flows/control-speed/handoff.md](../../flows/control-speed/handoff.md) |  |
| D55 | `no_such_game`, objectives from 0, total MRR | [screens/result/handoff.md](../../screens/result/handoff.md), [flows/connection/handoff.md](../../flows/connection/handoff.md#refusals-in-words) |  |
| D56 | journals re-read by tick, not by `n` | [flows/connection/handoff.md](../../flows/connection/handoff.md#connecting) |  |
| D57 | what follows the frames, and what re-reads | [screens/costs/handoff.md](../../screens/costs/handoff.md#components-and-content), [flows/act-on-a-box/handoff.md](../../flows/act-on-a-box/handoff.md#progress-and-completion) |  |
| D58 | home words an ended game's objective from its own state | [screens/home/handoff.md](../../screens/home/handoff.md), [flows/control-speed/handoff.md](../../flows/control-speed/handoff.md#reason-lines) |  |
| D59 | every stream message meets its read's cut-off | [flows/connection/handoff.md](../../flows/connection/handoff.md#connecting), [screens/costs/handoff.md](../../screens/costs/handoff.md#components-and-content), [screens/result/handoff.md](../../screens/result/handoff.md#money) |  |
| D60 | a retried read buffers like the first | [flows/connection/handoff.md](../../flows/connection/handoff.md#connecting) |  |
| D61 | each journal remembers where it is complete | [flows/connection/handoff.md](../../flows/connection/handoff.md#connecting), [flows/game-end/handoff.md](../../flows/game-end/handoff.md) |  |
| D62 | no Try again while disconnected | [flows/connection/handoff.md](../../flows/connection/handoff.md#connecting), [flows/game-end/handoff.md](../../flows/game-end/handoff.md#routing-rules) | Extended by D63; refined by D101 (live) |
| D63 | the screens disable a failed part's Try again too | [screens/game/handoff.md](../../screens/game/handoff.md#controls-by-mode), [screens/alert-rules/handoff.md](../../screens/alert-rules/handoff.md#states), [screens/box-details/handoff.md](../../screens/box-details/handoff.md#states), [screens/costs/handoff.md](../../screens/costs/handoff.md#states), [flows/game-end/handoff.md](../../flows/game-end/handoff.md) | Refined by D101 (live) |
| D64 | round 7's notes: charts too, and the result's Loading | [screens/box-details/handoff.md](../../screens/box-details/handoff.md#history-chart), [screens/result/handoff.md](../../screens/result/handoff.md#states), [flows/game-end/handoff.md](../../flows/game-end/handoff.md) |  |
| D65 | the handoffs' examples are the first scenario's | [screens/game/handoff.md](../../screens/game/handoff.md#alert-strip), [screens/box-details/handoff.md](../../screens/box-details/handoff.md#components-and-content), [screens/glossary/handoff.md](../../screens/glossary/handoff.md#layout-tree) |  |
| D66 | ui_common.css fixes found by the specimens | [ui_common.css](../../ui_common.css) |  |
| D67 | what the specimens' review found in the design | [screens/customers-and-cash/handoff.md](../../screens/customers-and-cash/handoff.md#components-and-content), [screens/box-details/handoff.md](../../screens/box-details/handoff.md#history-chart), [screens/game/handoff.md](../../screens/game/handoff.md#layout-tree), [ui_common.css](../../ui_common.css) |  |
| D68 | the owner approves v0.2's design calls | [todo.md](../../todo.md) |  |
| D69 | the line tag sits above the line; the box shows its action's word only | [screens/game/handoff.md](../../screens/game/handoff.md#map), [ui_common.css](../../ui_common.css), [motion.md](../../motion.md#decorative-dots) |  |
| D70 | Projection folds the top bar up to wide; an alert row is always one line | [screens/game/handoff.md](../../screens/game/handoff.md#top-bar), [ui_common.css](../../ui_common.css) |  |
| D71 | ui_common.css names what the handoffs describe | [ui_common.css](../../ui_common.css) |  |
| D72 | the game screen's small calls | [screens/game/handoff.md](../../screens/game/handoff.md#alert-strip), [flows/control-speed/handoff.md](../../flows/control-speed/handoff.md#held) |  |
| D73 | the rail tabs' small calls | [screens/alert-rules/handoff.md](../../screens/alert-rules/handoff.md#new-rule-form), [screens/box-details/handoff.md](../../screens/box-details/handoff.md#history-chart) |  |
| D74 | the pages' small calls | [screens/home/handoff.md](../../screens/home/handoff.md#layout-tree), [screens/result/handoff.md](../../screens/result/handoff.md#outcome-wording), [screens/briefing/handoff.md](../../screens/briefing/handoff.md#in-game-drawer) | Its kept line breaks superseded by D103 (live) |
| D75 | ux-critic round 9's drift fixed | [screens/game/handoff.md](../../screens/game/handoff.md#top-bar), [screens/result/handoff.md](../../screens/result/handoff.md#states), [flows/control-speed/handoff.md](../../flows/control-speed/handoff.md#held) |  |
| D76 | the View menu is "while the bar is folded" everywhere | [screens/glossary/handoff.md](../../screens/glossary/handoff.md#glossary-drawer), [screens/game/handoff.md](../../screens/game/handoff.md#layout-tree) |  |
| D77 | a game not found keeps the fold rule | [screens/game/handoff.md](../../screens/game/handoff.md#states) |  |
| D78 | what the specimens' update found | [ui_common.css](../../ui_common.css), [screens/glossary/handoff.md](../../screens/glossary/handoff.md#layout-tree), [screens/result/handoff.md](../../screens/result/handoff.md#states) |  |
| D79 | the design keeps v0.1's codes and names | [flows/connection/handoff.md](../../flows/connection/handoff.md#refusals-in-words), [flows/control-speed/handoff.md](../../flows/control-speed/handoff.md#run-until), [screens/briefing/handoff.md](../../screens/briefing/handoff.md#starting-a-game) |  |
| D80 | no company name on home or the briefing | [screens/home/handoff.md](../../screens/home/handoff.md#components-and-content), [screens/briefing/handoff.md](../../screens/briefing/handoff.md#page) |  |
| D81 | the UI words notices; `text` is the fallback | [screens/game/handoff.md](../../screens/game/handoff.md#notice-wording) |  |
| D82 | v0.2's design frozen | [versions/v0.2/README.md](../../versions/v0.2/README.md) |  |
| Q18 | Notices as the engine words them; closed by D81 | [screens/game/handoff.md](../../screens/game/handoff.md#notice-wording) | |

## Left in Place

| Document | Role | Why it stays | Referrers |
|---|---|---|---|
| [versions/v0.2/](../../versions/v0.2/README.md) | v0.2's design, frozen as built, with the specimens the owner reviewed | The design, not the working record; never archived | `ui_ux/README.md`, `todo.md`, `specs/versions/v0.2/` |
| [explorations/](../../explorations/README.md) | The three style directions mocked up before the choice (D1) | Referred to by path from documents this tree may not edit | `docs/concept-notes.md` (C29), `docs/roadmap.md`, `specs/versions/v0.2/review.md`, `ui_ux/README.md`, `archive/2026-12-08-style-choice/` |
| [decisions.md](../../decisions.md) D83 to D108 | v0.2's corrections while built, delegated calls | Pending the owner's end review (G11) | `specs/versions/v0.2/review.md` (X16 to X18), `specs/decisions.md` |
