# v0.2 — Build plan

Status: v1 (2026-12-08): first draft, written under the owner's
delegation of v0.2's preparation. Not yet approved (G1).
Written from: [master-spec.md](master-spec.md) as consolidated
2026-12-08, with its [access model](access-model.md), the standing
[personas](../../personas.md), and the UI/UX design set in
[`ui_ux/`](../../../ui_ux/README.md) as validated by ux-critic
(DESIGN-VERSION).

The model this plan follows is `~/.local/share/dev_team/references/build-plan-model.md`;
this page states only its deltas. "Items" in a chunk are those of the
master spec's [definition of done](master-spec.md#14-definition-of-done).
v0.1's plan ([../v0.1/build-plan.md](../v0.1/build-plan.md)) sets the
conventions this one keeps (branches, chunk checks, the reference
machine).

## Read first

- **v0.2 starts after v0.1's release gate** (G4): its first wave is cut
  from `main` once v0.1's release branch has merged. Nothing here may
  start earlier, and no chunk edits `specs/versions/v0.1/`.
- **The v0.1 master spec stays authoritative** for the engine, the
  models, the API, the saves and the agents; v0.2 changes none of their
  rules. v0.2's server additions are all additive (MS §8): the API stays
  `"api": 1`, and **the golden replays pass unchanged through every
  chunk** (a change to them is a defect, not a regeneration).
- **v0.2 was specified against v0.1's spec, not its code** (MS §5). Each
  chunk's **Files** line for a v0.1 package is the path v0.1's master
  spec (§5.1) gives it; the wave 1 preflight confirms them against the
  shipped code (G5), and where the code and this plan disagree on a v0.1
  point, the code wins and spec-writer corrects the plan.
- **The UI holds no rule** (MS §13): a chunk that finds itself computing
  a game figure, an availability or a condition in the browser stops and
  asks spec-writer for a server addition instead.
- **Design is cited, not restated.** A chunk that builds a screen builds
  what the design documents it names say; a gap in them goes to
  `ux-writer` (a design gate), never to a guess.
- **Where builds run:** on the host, in the chunk's worktree, as in
  v0.1; `make check-env` holds the host to the pins (Go and, from chunk 1,
  Node).
- **Tests stay to the point** (v0.1's rule): no chunk and no wave gate
  plays a whole scenario; the whole-game checks, with their new UI
  steps, run at the release gate.
