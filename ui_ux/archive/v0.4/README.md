# v0.4: sites and hardware

Status: archived 2026-12-11

v0.4's working record, archived at v0.4's release gate (branch
`v0.4-rg`). The design itself is not here: it is frozen in
[versions/v0.4/](../../versions/v0.4/README.md), with the specimens the
owner approved, and the root's tier documents still state it.

**No decision is archived in this pass.** Every decision after D82
still waits on an owner review, and a log is archived only as a closed,
contiguous range:

- D83 to D108 wait for v0.2's end review, D110 to D143 for v0.3's (see
  [archive/v0.3/](../v0.3/README.md)).
- D144 to D209, v0.4's design and the build's calls, are almost all
  delegated calls waiting for v0.4's end review (gate G8 of
  [v0.4's build plan](../../../specs/versions/v0.4/build-plan.md),
  register [specs/versions/v0.4/review.md](../../../specs/versions/v0.4/review.md)).
  Those that are not delegated (among them the owner's rulings D167
  and D185, and closures against the spec such as D179, D183 and D186)
  sit between them and stay with them.

They stay live in [decisions.md](../../decisions.md); archive them once
those reviews close.

**No question is archived in this pass.** v0.4's questions, Q47 to Q67,
were archived as they closed, in
[archive/2026-12-10-v0.4-spec-answers/](../2026-12-10-v0.4-spec-answers/README.md);
none is open.

| Document | What |
|---|---|
| [todo.md](todo.md) | `todo.md`'s v0.4 status entry and v0.4 unit table, verbatim |

## Where It Now Lives

No decision or question moved in this pass, so no ID needs a new home.
The archived todo record's settled content lives in:

| Record | Now in |
|---|---|
| v0.4's design, unit by unit | [versions/v0.4/](../../versions/v0.4/README.md) (frozen) and the root's tier documents |
| The specimens' approval and their move | [versions/v0.4/specimens/](../../versions/v0.4/specimens/index.html), [versions/v0.4/README.md](../../versions/v0.4/README.md) |
| The owner's review still to come | [todo.md](../../todo.md) (Waiting on the owner) |

## Left in Place

| What | Role | Why it stays |
|---|---|---|
| [specimens/](../../specimens/index.html) | v0.3's specimens, with the shared `specimens.css` and `specimens.js` | The owner's review of them (v0.3's G7) is open. v0.4's pages and the index's v0.4 part left it for `versions/v0.4/specimens/`, with copies of the two shared files |
| [explorations/](../../explorations/README.md) | v0.2's style mock-ups | Not v0.4's record; unchanged by this pass |
| Decisions D83 to D209 | [decisions.md](../../decisions.md) | Waiting on the owner's end reviews, as above |
