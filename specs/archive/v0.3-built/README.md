# Archive: v0.3 built (release gate passed under the delegation)

Status: archived 2026-12-10. A partial pass: v0.3 ("Customers and
business, in depth") is built, all six waves merged, and its release
gate passed on branch `v0.3-rg` under the owner's delegation
([release notes](../../versions/v0.3/release-notes.md), spec D258). The
owner's items are still open: G6 (the end review of every delegated
call, and the atoms' STABLE promotions), G7 (the specimen review), G8
(v0.2's owner items), G9 (CI on GitHub) and H2 (the projected check).
This pass archives only what is already closed: O5, closed by D216 on
`v0.3-prep`, whose calibration record the release gate wrote (G10).
v0.3's working record (its review register and its rulings D200–D258)
waits for G6 and goes to a later `v0.3` archive; v0.2's (D84–D199)
still waits for v0.2's G11.

## Archived files

| File | What it was |
|---|---|
| [open-questions-O5.md](open-questions-O5.md) | O5 (calibration of the v0.1 customer defaults), closed by D216. |

O5 is not part of a contiguous closed range (O6 and O7 are still open),
so it has its own file. Relative links in it were written from `specs/`
(it has none).

## Left in place

Nothing was moved out of `versions/`. Every document of v0.3 stays
where it is:

| Document | Role | Why it stays |
|---|---|---|
| [versions/v0.3/review.md](../../versions/v0.3/review.md) | The owner's review register: every call made in the owner's stead (V1–V50, B1–B3) | Still open: G6 is the owner's review of it. |
| [versions/v0.3/master-spec.md](../../versions/v0.3/master-spec.md) | v0.3's specification, authoritative for what it adds to v0.1 and v0.2 | The contract for the running code. |
| [versions/v0.3/build-plan.md](../../versions/v0.3/build-plan.md) | The build plan, 22 chunks in 6 waves | G6–G9 and H2 are open in it. |
| [versions/v0.3/wave-log.md](../../versions/v0.3/wave-log.md) | The wave driver's record | The driver's record; cited by the release notes. |
| [versions/v0.3/release-notes.md](../../versions/v0.3/release-notes.md) | What v0.3 does, its figures, what is not done | A release deliverable. |

## Where it now lives

| ID | Ruling | Now lives in | |
|---|---|---|---|
| O5 | calibration of the v0.1 customer defaults | live D216; [MS v0.3](../../versions/v0.3/master-spec.md) §18 item 9; [release notes](../../versions/v0.3/release-notes.md) "G10, the calibration record"; [customer-model.md](../../customer-model.md) | closed |
