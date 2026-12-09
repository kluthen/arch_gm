# Archive: v0.2 built (release gate's automated items passed)

Status: archived 2026-12-09. A partial pass: v0.2 (the UI) is built, all
four waves merged, and its release gate's automated items have passed on
branch `v0.2-rg` ([release notes](../../versions/v0.2/release-notes.md),
the [wave log](../../versions/v0.2/wave-log.md)'s "Release gate"). The
owner's items are still open: G9 (CI on GitHub), G10 (a first-time
player), G11 (the owner's end review of every delegated call, and the
atoms' STABLE promotions), G13 (the Node security patch), H1 and H2 (the
hand checks). v0.2 is therefore not released, and this pass archives
only what is already closed and belonged to a milestone: v0.1's last
rulings, kept live until v0.2 was built, and the questions closed at
v0.2's wave 1. v0.2's own working record (its review register and its
rulings) waits for G11 and goes to a later `v0.2` archive.

## Archived files

| File | What it was |
|---|---|
| [decisions-D168-D175.md](decisions-D168-D175.md) | The decisions log's entries D168 to D175, verbatim: v0.1's last rulings (its release gate, G6, the archive of v0.1). |
| [open-questions-O11.md](open-questions-O11.md) | O11 (the v0.1 points the v0.2 UI relies on), closed by D180. |
| [open-questions-O18.md](open-questions-O18.md) | O18 (the launcher's cost record had no home in v0.2), closed by D179. |
| [open-questions-O19.md](open-questions-O19.md) | O19 (v0.2's "all additive" against what v0.1 shipped), closed by D177. |

O11, O18 and O19 are not a contiguous range (O12 and O13 are still
open), so each has its own file. D176 was never issued. Relative links in
`decisions-D168-D175.md` were written from `specs/`.

## Left in place

Nothing was moved out of `versions/`. Every document of v0.2 stays where
it is:

| Document | Role | Why it stays |
|---|---|---|
| [versions/v0.2/review.md](../../versions/v0.2/review.md) | The owner's review register: every call made in the owner's stead | Still open: G11 is the owner's review of it. |
| [versions/v0.2/master-spec.md](../../versions/v0.2/master-spec.md) | v0.2's specification, authoritative for what it adds to v0.1 | The contract for the running code. |
| [versions/v0.2/access-model.md](../../versions/v0.2/access-model.md) | Who may see and do what, with the UI | The master spec's companion. |
| [versions/v0.2/build-plan.md](../../versions/v0.2/build-plan.md) | The build plan, 17 chunks in 4 waves | G9, G10, G11 and G13 are open in its gates table. |
| [versions/v0.2/wave-log.md](../../versions/v0.2/wave-log.md) | The wave driver's record, through the release gate | The driver's record; still being written. |
| [versions/v0.2/release-notes.md](../../versions/v0.2/release-notes.md) | What v0.2 does, its figures, what is not done | A release deliverable. |

## Where it now lives

"History" marks a ruling that governed only how v0.1 was closed. "MS" is
the v0.1 master spec, "MS v0.2" the v0.2 master spec.

| ID | Ruling | Now lives in | |
|---|---|---|---|
| O11 | the v0.1 points the v0.2 UI relies on | live D180; [MS v0.2](../../versions/v0.2/master-spec.md) §8 | closed |
| O18 | the launcher's cost record has no home in v0.2 | live D179; [MS v0.2](../../versions/v0.2/master-spec.md) §11.5 | closed |
| O19 | v0.2's "all additive" against what v0.1 shipped | live D177; [MS v0.2](../../versions/v0.2/master-spec.md) §5, §8 | closed |
| D168 | the launcher records the session's cost in v0.2; v0.1's M5 cost an estimate | [MS](../../versions/v0.1/master-spec.md) §22; [MS v0.2](../../versions/v0.2/master-spec.md) §11.5 (built by chunk 18, D179) | fact |
| D169 | a player command after the game's end still needs `--game` | [MS](../../versions/v0.1/master-spec.md) §16.3 | fact |
| D170 | Go 1.27.5 | [MS](../../versions/v0.1/master-spec.md) §5.3, §5.5–§5.7 | fact |
| D171 | G6 cleared: the owner accepts v0.1's delegated calls | [archive/v0.1/review.md](../v0.1/review.md) §8 | history: v0.1's end review |
| D172 | the playtester's isolation is by construction and trust | [MS](../../versions/v0.1/master-spec.md) §16.3, §14.5 | fact |
| D173 | no ATD links in agent, skill, script and Dockerfile files | [quality.md](../../quality.md) §5 | fact |
| D174 | v0.1's atoms promoted to STABLE | — | history: the promotion, done |
| D175 | v0.1 is closed; its working record archived | [archive/v0.1/README.md](../v0.1/README.md) | history: v0.1's archive |
