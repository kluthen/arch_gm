# v0.1: foundation (headless)

Status: released 2026-12-09 (release gate passed; the owner's end review, G6, cleared: spec D171); merge into `main` the owner's. Its working record is archived in [../../archive/v0.1/](../../archive/v0.1/README.md).

The simplest possible game, proven end to end without a screen: a
scenario written by the GM is validated, played live by the playtester
through the API, and replayed identically from its save; built and run
on x86-64 Linux only, with a development container and a Dockerfile
that builds the whole game into an image.

| Document | Purpose | Status |
|---|---|---|
| [master-spec.md](master-spec.md) | The v0.1 specification: **authoritative**, what the code does | consolidated 2026-12-07, settled 2026-12-08, built |
| [access-model.md](access-model.md) | Who sees and does what: player, playtester, author | final with the master spec, revised 2026-12-08 |
| [first-scenario.md](first-scenario.md) | The brief for the simplest scenario and what its result must show | draft v2, feeds master §18; the scenario is built |
| [release-notes.md](release-notes.md) | What v0.1 does, how to build and run the image, the measured figures, the playtest's verdict and cost, the known limits | 2026-12-09 |
| [build-plan.md](build-plan.md) | The build plan: 31 chunks in 9 waves (chunk 3 dropped, chunk 32 added), the gates, the measurements | v26, every wave and the release gate done |
| [wave-log.md](wave-log.md) | The wave driver's execution record, wave by wave, through the release gate | closed with the release |

Archived 2026-12-09: the owner's review register (`review.md`) and the
two independent reviews (`mechanics-review.md`, `global-review.md`), in
[../../archive/v0.1/](../../archive/v0.1/README.md).

Next: v0.2 (the UI), prepared on branch `v0.2-prep`; what v0.1 leaves
to it is in [../../extension-points.md](../../extension-points.md) (the
v0.2 row), the [open questions](../../open-questions.md), D168 in the
[decisions log](../../decisions.md) (the launcher records the
playtest's cost) and the release notes' known limits.
