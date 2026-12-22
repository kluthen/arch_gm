# v0.5.2: the engine reorganized

A refactor before v0.6 (spec D577): the engine split into one package
per subsystem, the hardware/durability cycle broken, the flow's values
held by `traffic`, durability as nine types, the size limits held per
type. No behaviour, output, API or schema changes.

Status: **released** (2026-12-22, engine 0.5.2): twelve waves built and
merged; a short review replaced the full release gate (spec D657).
`sim.Game` is over the limits under a temporary lease until v0.8 (spec
D647, D650). Approved by the owner on 2026-12-15 (spec D591);
`specs/growth.md` stable (spec D648). Its closed decisions and
questions are archived in
[../../archive/v0.5.2/](../../archive/v0.5.2/README.md) (spec D658).

**Carried forward, open:**

- ISS-018, a disk swapped while a rebuild runs counts as rebuilt.
- spec O94, which failures halt a rebuild when the array survives.
- The [methodology review](methodology-review.md)'s nine
  recommendations: the owner has not ruled on them.
- The owner's review of the calls in spec D611–D614, D616, D618, D642
  and D643.
- To v0.6, code: `EventBook`'s comment
  (`internal/sim/market/names.go`) states what chunk 31 relies on:
  events are only appended after the hand-over, and an event's announce
  mode and conditions are fixed.

- [fable-brief.md](fable-brief.md): the owner's brief, the goal and
  the fixed constraints.
- [map.md](map.md): the engine's coupling as measured (phase 1).
- [design.md](design.md): the approved design (phase 2); amended by
  the master spec where the owner's conditions say so.
- [master-spec.md](master-spec.md): what v0.5.2 builds and how done is
  judged.
- [build-plan.md](build-plan.md): 32 chunks in twelve waves; the stop
  after cut 3 is gate G6.
- [wave-log.md](wave-log.md): what happened, wave by wave.
- [release-notes.md](release-notes.md): what changed, the figures, what
  was not run.
- [methodology-review.md](methodology-review.md): how the version was
  run, and what to change.
