# v0.3: customers and business, in depth

Several segments and journeys, the full customer model, contract
accounts and renewals, signals without monitoring, offers, marketing
pushes, cash at realistic times, objectives over a period. Prepared
2026-12-09 on branch `v0.3-prep` under the owner's delegation, the
owner unavailable for the whole run.

Status: **being prepared under delegation.** The master spec is
consolidated and amended; the design set is validated (ux-critic
ALIGNED); the build plan v2 (the review's REJECT applied) waits for its re-check (G1).

| Document | What |
|---|---|
| [master-spec.md](master-spec.md) | The v0.3 master spec (adds to v0.1's and v0.2's) |
| [review.md](review.md) | Every call made in the owner's stead, for the owner's end review |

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
deltas say so.

The personas are the standing [../../personas.md](../../personas.md)
(checked for v0.3: unchanged, one tension added); the design is
[../../../ui_ux/](../../../ui_ux/README.md).
