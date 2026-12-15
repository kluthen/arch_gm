# v0.5: more boxes and durability

Status: archived 2026-12-15

v0.5's working record, archived at v0.5's milestone archive (branch
`v0.5-archive`, after the release gate merged as 51d5012). The design
itself is not here: it is frozen in
[versions/v0.5/](../../versions/v0.5/README.md), with the specimens the
owner approved (ux D492), and the root's tier documents still state it.

**No decision is archived in this pass.** Every decision after D82
still waits on an owner review, and a log is archived only as a closed,
contiguous range:

- D83 to D108 wait for v0.2's end review, D110 to D143 for v0.3's,
  D144 to D213 for v0.4's (see [archive/v0.4/](../v0.4/README.md)).
- D215 to D535, v0.5's design, the build's calls and the release
  gate's, are mostly delegated calls waiting for the owner's end review
  of v0.5 (the "Not done" table of
  [v0.5's release notes](../../../specs/versions/v0.5/release-notes.md);
  the calls listed for it in
  [v0.5's wave log](../../../specs/versions/v0.5/wave-log.md), among
  them D520, a paused restore showing no end, and D529, off-preset
  values shown). The owner's rulings (D474 to D477, D492) and the
  closures against the spec (D491, D520, D529) sit between them and
  stay with them.

They stay live in [decisions.md](../../decisions.md); archive them once
those reviews close.

**One question is archived:** Q83, closed by spec D539 and applied by
D520 (gate G9). v0.5's other questions were archived as they closed:
Q68 to Q72 in
[archive/2026-12-14-v0.5-more-boxes-review/](../2026-12-14-v0.5-more-boxes-review/README.md),
Q78 to Q82 in
[archive/2026-12-14-v0.5-durability-answers/](../2026-12-14-v0.5-durability-answers/README.md).

| Document | What |
|---|---|
| [open-questions-Q83.md](open-questions-Q83.md) | Q83 (the durability notices as built fall short of the design), verbatim as it stood when closed |
| [todo.md](todo.md) | `todo.md`'s v0.5 status record and its next-unit item 0 (the specimens' move at the freeze; the map-columns atom), verbatim |

## Where It Now Lives

| ID or record | Now in |
|---|---|
| Q83 (a), the severities of an unusable test and a failed restore | [screens/game](../../screens/game/handoff.md#notice-wording) (Durability notices) |
| Q83 (b), a test's start told from a restore's | [screens/game](../../screens/game/handoff.md#notice-wording) (Durability notices) |
| Q83 (c), a restore's expected end read from the state and the frame | [screens/game](../../screens/game/handoff.md#stream-to-screen) (Durability re-read: Expected end); [screens/box-details](../../screens/box-details/handoff.md#restore-progress) |
| v0.5's design, unit by unit | [versions/v0.5/](../../versions/v0.5/README.md) (frozen) and the root's tier documents |
| The specimens' approval and their move | [versions/v0.5/specimens/](../../versions/v0.5/specimens/index.html), [versions/v0.5/README.md](../../versions/v0.5/README.md) |
| Item 0's atom (`rule_map_laid_out_from_architecture` reads columns as call depth) | Done: the atom states it at version 0.5; history |
| The wave 6 calls not yet through `ux-critic`, the owner's end review, H1's three focus points (Q84 to Q86), the global review's UI findings, ISS-007 | Carried forward: [todo.md](../../todo.md), [open-questions.md](../../open-questions.md) |

## Left in Place

| What | Role | Why it stays |
|---|---|---|
| [specimens/](../../specimens/index.html) | v0.3's specimens, with the shared `specimens.css` and `specimens.js` | The owner's review of them (v0.3's G7) is open. v0.5's pages, `map-v05.js` and the index's v0.5 part left it for `versions/v0.5/specimens/`, with copies of the two shared files |
| [explorations/](../../explorations/README.md) | v0.2's style mock-ups | Not v0.5's record; unchanged by this pass |
| Decisions D83 to D535 | [decisions.md](../../decisions.md) | Waiting on the owner's end reviews, as above |

**Mentions not repaired.** The spec tree's v0.5 records name the moved
pages by their old path, in code spans, not links:
`specs/versions/v0.5/build-plan.md` (lines 1746, 1747, 1831, 1910),
`master-spec.md` (1703), `release-notes.md` (249) and `wave-log.md`
(358, 369, 649, 788). They record where the pages were at the time;
the pages are now in `ui_ux/versions/v0.5/specimens/`.
