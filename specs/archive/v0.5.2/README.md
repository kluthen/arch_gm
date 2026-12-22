# Archive: v0.5.2 (released)

Status: archived 2026-12-22. v0.5.2 ("The engine reorganized") is
released: twelve waves merged into `main` (c0c31583), a short review in
place of the full release gate (spec D657), engine 0.5.2
([release notes](../../versions/v0.5.2/release-notes.md)).

This pass archives what is closed. The decisions log is archived in two
ranges, because the calls between and after them have no record of the
owner's end review and stay live:

- **D611–D618:** D611–D614, D616 and D618 are marked for the owner's end
  review. The review the owner delegated on 2026-12-21 covered
  D619–D641 only. D615, the owner's own ruling, sits among them.
- **From D642:** D642 and D643 hold calls made in the owner's stead
  after that review; D647 and D650 (the lease on `sim.Game`) apply until
  v0.8; D656 holds a reading the owner has not confirmed (O94).

v0.5.1's record (D548–D576, O87, O88) is not part of this pass: it
closed on the same day (D654, D655) and has no archive yet; D564–D567
are marked for the owner's review.

## Archived files

| File | What it was |
|---|---|
| [decisions-D577-D610.md](decisions-D577-D610.md) | The decisions log's entries D577 to D610, verbatim. |
| [decisions-D619-D641.md](decisions-D619-D641.md) | The decisions log's entries D619 to D641, verbatim. |
| [open-questions-O89.md](open-questions-O89.md) | O89, the closed question's lines as the live register kept them. |
| [open-questions-O92-O93.md](open-questions-O92-O93.md) | O92 and O93, likewise. |

Relative links in the two decisions files were written from `specs/`.

## Left in place

Nothing was moved out of `versions/`:

| Document | Role | Why it stays |
|---|---|---|
| [README.md](../../versions/v0.5.2/README.md) | v0.5.2's page | The version's index and what it carries forward. |
| [master-spec.md](../../versions/v0.5.2/master-spec.md), [design.md](../../versions/v0.5.2/design.md) | The structure's specification and design | Cited by [architecture.md](../../architecture.md) and `tools/quality/type-exceptions.txt`; the live home of many rows below. |
| [build-plan.md](../../versions/v0.5.2/build-plan.md), [wave-log.md](../../versions/v0.5.2/wave-log.md) | The plan as built, and what happened | The wave log holds the end-review lists still open. |
| [release-notes.md](../../versions/v0.5.2/release-notes.md) | What changed, the figures, what was not run | The release's own page. |
| [methodology-review.md](../../versions/v0.5.2/methodology-review.md) | How the version was run, nine recommendations | The owner has not ruled on them. |
| [fable-brief.md](../../versions/v0.5.2/fable-brief.md), [map.md](../../versions/v0.5.2/map.md), [probe-flow.md](../../versions/v0.5.2/probe-flow.md) | The brief, the coupling as measured, the probe | The master spec and the design link to them. |

## Where it now lives

"Fact" is a ruling stated in a live document; "history" one that
governed only how v0.5.2 was built. "MS" is the
[v0.5.2 master spec](../../versions/v0.5.2/master-spec.md), "plan" its
[build plan](../../versions/v0.5.2/build-plan.md), "arch"
[architecture.md](../../architecture.md).

| ID | Ruling | Now lives in | |
|---|---|---|---|
| O89 | the exceptions list's opening content | D589 (below) | closed |
| O92 | an order test's expectation | D603 (below) | closed |
| O93 | D600's narrowing for chunk 4 | D602 (below) | closed |
| D577 | v0.5.2 is the engine reorganized, before v0.6 | [roadmap](../../../docs/roadmap.md) v0.5.2 | fact |
| D578 | the design approved, its recommendations | MS §5–§13; arch §2, §3 | fact |
| D579 | facts routed by a fixed table | MS §5.1, §6.1; arch §4 | fact |
| D580 | the flow's values probed before their cut | [probe-flow.md](../../versions/v0.5.2/probe-flow.md) | history |
| D581 | the stop after cut 3 | plan G6 | history: answered by D625 |
| D582 | `growth.md`, changed only with the owner's sign-off | [growth.md](../../growth.md) | fact |
| D583 | what a receiver returns is handed on before the next fact | MS §6.1 | fact |
| D585 | the routing function takes only the fact | arch §4 (`routeFact`) | fact |
| D586 | every owner bound by the ownership table | `CLAUDE.md` "Ownership" | fact |
| D587 | a new source changes no existing package | [growth.md](../../growth.md) §6; arch §3.6 | fact |
| D588 | `growth.md` signed off, a rule on transitions | [growth.md](../../growth.md) | fact; its latest sign-off is live D648 |
| D589 | the exceptions list opens with every type over a limit | MS §13.1; `CLAUDE.md` "Size" | fact; the close's re-evaluation: live D657 |
| D590 | the ownership line on five more chunks | plan | history |
| D591 | v0.5.2 approved | MS header; plan G1 | history |
| D592 | an order proven to commute counts as met | MS §14.1 | history: a rule of the build |
| D593 | a stop holds only its chunk and its dependents | plan, workflow deltas | history |
| D594 | ISS-014 is a bug | [release notes](../../versions/v0.5.2/release-notes.md) | history: fixed in v0.5.2 |
| D595 | `Game`'s method count is the per-type check's | MS §13.1 | fact |
| D597 | goldens may change, a rule of the game may not | MS §4 | history: a rule of the build |
| D598 | a package may be written fresh | MS §12 | history: a rule of the build |
| D599 | each wave's results table | plan, workflow deltas | history |
| D600 | chunk 5 narrowed | MS §14.1; [map.md](../../versions/v0.5.2/map.md) §6 | history |
| D601 | the architect's wave 1 findings | arch §2 (only `sim` imports its nested packages) | fact |
| D602 | D600's narrowing reaches chunk 4 | MS §14.1; [map.md](../../versions/v0.5.2/map.md) §6 | history |
| D603 | a changed order test stays a stop | MS §4, §18 | history: a rule of the build |
| D604 | a box's completion allowed from down, restarting, resizing | MS §6.2 | fact |
| D605 | `boxlife`'s field inside an embedded struct | arch §3 | fact |
| D606 | trees follow their source's order | MS §7.2; arch §3.3 | fact |
| D607 | the Go tick benchmarks recorded at every gate | plan M1 | history |
| D608 | no `Game` ceiling raised for the moves | arch §3 | fact |
| D609 | no fact kind for an action's entry | MS §6.1 | fact |
| D610 | `boxlife.settle` returns its own result type | arch §3.2 | fact |
| D619 | the layout's place in the tick | MS §7.1, §7.2, §7.4, §11.1; arch §3.6 | fact |
| D620 | `traffic` fills the boxes' input through concrete pointers | [design.md](../../versions/v0.5.2/design.md) §4.3; arch §3.6 | fact |
| D621 | durability's types get their logic in three thirds; M1 interleaved | plan M1; MS §4 item 9 | history |
| D622 | "split" is the code's end state, held by the check | `CLAUDE.md` "Ownership" | fact |
| D623 | the coordinator may answer durability's declared asks | arch §3.3 | fact |
| D624 | wave 8's re-keyed baseline entries | `quality-baseline.json` | history |
| D625 | cuts 4–6 built in v0.5.2 | plan G6 | history |
| D626 | the architect's wave 8 findings fixed | plan, chunks 25, 28 | history |
| D627 | wave 9's preflight corrections | plan | history |
| D628 | the market's types may call each other | arch §3.4 | fact |
| D629 | the market's front exports no field | arch §3.4 | fact |
| D630 | the site's reads through one value view per inner type | arch §3, §3.2 | fact |
| D631 | the site's inner types are its API | arch §3.2 | fact |
| D632 | `Parts` stays at 40 methods | plan, chunks 24–27 | history: the limit itself is `CLAUDE.md` "Size" |
| D633 | wave 10's preflight corrections | plan | history |
| D634 | `monitoring.Source` names no model or subsystem type | arch §3.7 | fact |
| D636 | the market's reads through one value view per inner type | arch §3.4 | fact |
| D637 | the market's move is chunk 29 | plan | history |
| D638 | the market's views change no state, leak no pointer | arch §3, §3.4 | fact |
| D639 | `Game.Offers()` a coordinator read | MS §10.4 | fact; re-worded by live D644 |
| D640 | the direction table narrowed | `internal/deps_test.go`; arch §2 | fact |
| D641 | the schedule is the market's `EventBook` by pointer | arch §2, §3 | fact |
