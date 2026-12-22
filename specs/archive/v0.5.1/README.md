# Archive: v0.5.1 (closed)

Status: archived 2026-12-22. v0.5.1 ("Code quality") is closed: six
waves merged into `main` (1dcb6ea3, 2026-12-15), its release gate waived
by the owner with no record of a run (spec D654), O87 closed on v0.5.2's
result (spec D655). It has no release notes, and the engine never
reported 0.5.1. The owner ordered this archive ("archive v0.5.1 as
well").

**Archived without a recorded review:** D564–D567 are marked for the
owner's review, and no review of them is recorded; the owner ordered the
archive with them in it. The rules they carry that still apply are
stated in the declared intent and held by tests (table below), so none
stays live. The owner's approval of D550–D559 and D561 is D563.

D654 and D655, the rulings that closed v0.5.1, stay in the live
[decisions log](../../decisions.md), among v0.5.2's entries.

## Archived files

| File | What it was |
|---|---|
| [decisions-D548-D576.md](decisions-D548-D576.md) | The decisions log's entries D548 to D576, verbatim. |
| [open-questions-O87-O88.md](open-questions-O87-O88.md) | O87 and O88, the closed questions' lines as the live register kept them. |

Relative links in the decisions file were written from `specs/`.

## Left in place

Nothing was moved out of `versions/`:

| Document | Role | Why it stays |
|---|---|---|
| [README.md](../../versions/v0.5.1/README.md) | v0.5.1's page | The version's index. |
| [master-spec.md](../../versions/v0.5.1/master-spec.md) | What v0.5.1 built and how it was judged | Cited by [architecture.md](../../architecture.md), [docs/quality.md](../../../docs/quality.md) and code comments; the live home of rows below. |
| [build-plan.md](../../versions/v0.5.1/build-plan.md), [wave-log.md](../../versions/v0.5.1/wave-log.md) | The plan as built, and what happened | Cited by the decisions and by v0.5.2's documents. |
| [review.md](../../versions/v0.5.1/review.md) | The register of calls made in the owner's stead | The record of what the owner approved with D563, and of D564–D567. |

## Where it now lives

"Fact" is a ruling stated in a live document; "history" one that
governed only how v0.5.1 was built, or that a later ruling replaced.
"MS" is the [v0.5.1 master spec](../../versions/v0.5.1/master-spec.md),
"plan" its [build plan](../../versions/v0.5.1/build-plan.md), "arch"
[architecture.md](../../architecture.md).

| ID | Ruling | Now lives in | |
|---|---|---|---|
| O87 | definition of done item 11 with durability embedded | live D655; plan G5 | closed |
| O88 | chunk 22a's fate | D576 (below) | closed |
| D548 | four point releases before v0.6 | [roadmap](../../../docs/roadmap.md) "v0.5.1" | fact; renumbered by D573, D574 |
| D549 | ISS-006 folded into v0.5.1 | MS §5; plan chunk 4 | history: fixed |
| D550 | the game split into types inside `sim`, not sub-packages | MS §7 | history: v0.5.2 made them packages (arch §2, §3) |
| D551 | the tests' private-field reads moved mechanically | MS §7.4 | history |
| D552 | the coding rules adopted | `CLAUDE.md` "Coding rules"; arch §8 | fact |
| D553 | the quality baseline moved to v0.5.0's figures | MS §12 | history |
| D554 | closed vocabularies are enums, registry names stay identities | `CLAUDE.md` "Kinds"; MS §9 | fact |
| D555 | v0.5.1's edges | MS §2 | history |
| D556 | new guards for "behaviour unchanged" | [docs/quality.md](../../../docs/quality.md) "Behaviour unchanged" | fact; the bench limit was v0.5.1's |
| D557 | a panic recovered at three boundaries, invariant checks stay panics | MS §6 | fact |
| D558 | durability's stop condition | MS §7.2; plan G4 | history: met, D572 |
| D559 | the build plan | plan | history |
| D560 | every build plan starts from `architecture.md` | [specs/README.md](../../README.md) "How build plans use the architecture document" | fact |
| D561 | the old `architecture.md` renamed | [repository-and-build.md](../../repository-and-build.md) | fact |
| D563 | v0.5.1 approved | plan header, G1, G2 | history |
| D564 | a live game that panics is held as failed, with no new status | [module_live_driver](../../../docs/module_live_driver.atom.md) | fact; not reviewed |
| D565 | a restart reloads a failed game's save | [module_live_driver](../../../docs/module_live_driver.atom.md) | fact; not reviewed |
| D566 | `save` may import `jsonschema` | [module_save](../../../docs/module_save.atom.md); arch §2; `internal/deps_test.go` | fact; not reviewed |
| D567 | `jsonschema` owns no domain type | [specification_package_dependencies](../../../docs/specification_package_dependencies.atom.md) | fact; not reviewed |
| D568 | v0.5.1's wave gate lightened | MS §4 items 7, 8; plan, workflow deltas | history |
| D569 | the subsystem is named `monitoring` | [lexicon](../../../docs/lexicon.md) "monitoring"; arch §3.7 | fact |
| D571 | the guards tightened; reports compared byte for byte, the version's commit rewrites their `engine` field | [docs/quality.md](../../../docs/quality.md) "Behaviour unchanged" | fact |
| D572 | durability stays embedded in v0.5.1 | plan G4, G5 | history: extracted in v0.5.2 (arch §3.3) |
| D573 | the point releases renumbered | [roadmap](../../../docs/roadmap.md) "Renumbered after v0.5.1" | fact |
| D574 | expandability is v0.7.2 | [roadmap](../../../docs/roadmap.md) "v0.7.2" | fact |
| D575 | chunk 22a stopped | plan chunk 22a | history |
| D576 | chunk 22a dropped, v0.5.1 done with 22b | plan chunk 22a, G6 | history: the flow plan extracted in v0.5.2 (arch §3.6) |
