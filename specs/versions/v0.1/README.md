# v0.1: foundation (headless)

The simplest possible game, proven end to end without a screen: a
scenario written by the GM is validated, played live by the playtester
through the API, and replayed identically on amd64 and arm64.

| Document | Purpose | Status |
|---|---|---|
| [master-spec.md](master-spec.md) | The v0.1 specification, for the build: **authoritative** | consolidated 2026-12-07, revised and settled 2026-12-08 |
| [access-model.md](access-model.md) | Who sees and does what: player, playtester, author | final with the master spec, revised 2026-12-08 |
| [first-scenario.md](first-scenario.md) | The brief for the simplest scenario and what its result must show | draft v2, feeds master §18 |
| [review.md](review.md) | The owner's review register: every judgment call, the owner's rulings (§6), the revision's new calls (§7), the calls of the delegated preparation (§8) | §7 and §8 for the owner's end review |
| [build-plan.md](build-plan.md) | The build plan: 31 chunks in 9 waves, the gates, the measurements | v2, approved 2026-12-08 (spec D71) |
| [mechanics-review.md](mechanics-review.md) | Independent review of the business mechanics | applied 2026-12-08 |
| [global-review.md](global-review.md) | Independent review of the whole spec, two passes | both applied 2026-12-08 |

Next step: the host prerequisites (G7: `qemu-user-static`, network for
the go1.27.4 toolchain), then wave 1.
