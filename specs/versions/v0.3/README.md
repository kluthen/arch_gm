# v0.3: customers and business, in depth

Several segments and journeys, the full customer model, contract
accounts and renewals, signals without monitoring, offers, marketing
pushes, cash at realistic times, objectives over a period. Prepared
2026-12-09 on branch `v0.3-prep` under the owner's delegation, the
owner unavailable for the whole run.

Status: **built; release gate passed under the delegation (2026-12-10,
spec D258); not released** until the owner's items close: G6 (the end
review of [review.md](review.md)), G7 (the specimen review), G8 (v0.2's
owner items), G9 (CI on GitHub), H2 (the projected check). What was
already closed is archived in
[../../archive/v0.3-built/](../../archive/v0.3-built/README.md).

| Document | What |
|---|---|
| [master-spec.md](master-spec.md) | The v0.3 master spec (adds to v0.1's and v0.2's) |
| [review.md](review.md) | Every call made in the owner's stead, for the owner's end review |
| [build-plan.md](build-plan.md) | The build plan, 22 chunks in 6 waves, and its gates |
| [wave-log.md](wave-log.md) | The wave driver's record, through the release gate |
| [release-notes.md](release-notes.md) | What v0.3 does, its figures, what is not done |

**Access model:** none for v0.3. The kinds of user and their
permissions do not change: answering an offer is a player action under
v0.2's rules, refused to a watcher and to an ended game with v0.2's
codes, so v0.2's [access-model.md](../v0.2/access-model.md) stands
(master spec §16; spec D217).

**For the build plan** (from the declared-intent ingestion, 2026-12-09):
25 STABLE business atoms need revisions that wait for the owner's
review of v0.2 (G11); each has a DRAFT rule carrying v0.3's behaviour.
Chunks linked to them will preflight as PROCEED-WITH-SIGNOFF-PENDING,
and their code will show as drift at the syncs until G11; the plan's
deltas say so. *Applied on the owner's sign-off on 2026-12-10: the
41 STABLE business revisions of the release gate's consolidated list,
under `contract_arch_gm` 0.1.3 (wave log, "Release gate").*

The personas are the standing [../../personas.md](../../personas.md)
(checked for v0.3: unchanged, one tension added); the design is
[../../../ui_ux/](../../../ui_ux/README.md).
