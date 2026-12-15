# v0.5: more boxes, and data durability

Any map of boxes and lines, journeys as call trees, gates, workloads
and third parties, each box loaded on CPU, memory, disk I/O and space,
object storage; then data that grows and can be lost, backup policies
at the centre with their cost shown, two buttons (backup and restore),
restore tests, carried media, service tiers. Prepared 2026-12-14 on
branch `v0.5-prep` from the owner's rulings (spec D415–D429,
D433–D435, D438–D440, D445–D452) and calls taken in the owner's stead
(D430–D432, D436, D437, D441–D444, D453–D471).

Status: **built; release gate passed and merged into `main`
2026-12-15 (51d5012), not pushed; the owner's end review open** (the
[wave log](wave-log.md)'s owner end-review lists, the held atom
texts, the [global review](global-review.md)'s proposals, the
[release notes](release-notes.md)' "Not done"). The record of its
preparation (spec D415–D481 and its closed questions) is archived
in [../../archive/v0.5-built/](../../archive/v0.5-built/README.md)
(spec D547). Master spec approved by the owner 2026-12-14 (every call
confirmed, D472; ux-writer's more-boxes design accepted, D473; the UI
questions ruled, D474, D475, D477–D480). ux-writer's more-boxes design
is merged (b2e5fe3); its backups design is in progress in its own
worktree.

| Document | What |
|---|---|
| [master-spec.md](master-spec.md) | The v0.5 master spec, approved (adds to v0.1's–v0.4's) |
| [review.md](review.md) | Every call made in the owner's stead, mapped to the master spec's section 30; all confirmed (D472) |
| [build-plan.md](build-plan.md) | The build plan: 23 chunks in six waves, gates G1–G7; v1, approved by the owner (spec D481) |
| [release-notes.md](release-notes.md) | What v0.5 does, its figures, what is not done (the release gate, 2026-12-15) |
| [gm-brief-api-gateway.md](gm-brief-api-gateway.md) | Gate G6: the game master's brief for the reference scenario `api-gateway` (chunk 17); its calls in spec D538 |

**Topic drafts** feeding it, both settled:
[../../topology-and-call-trees.md](../../topology-and-call-trees.md)
(more boxes; its §17 is ux-writer's input) and
[../../data-durability.md](../../data-durability.md) (durability; its
§16 is ux-writer's input).

**Declared intent:** not yet ingested; the coordinator arranges the
hand-off to documentalist.

**Access model:** none for v0.5; v0.2's
[access-model.md](../v0.2/access-model.md) stands (master spec §27).
The personas are the standing [../../personas.md](../../personas.md)
(checked for v0.5: unchanged, no new tension).
