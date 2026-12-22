# v0.5.2: the engine reorganized

A refactor before v0.6 (spec D577): the engine split into one package
per subsystem, the hardware/durability cycle broken, the flow's values
held by `traffic`, durability as nine types, the size limits held per
type. No behaviour, output, API or schema changes.

Status: **built, not released** (2026-12-22): all eleven waves built,
wave 11 gated and not merged yet, G8 granted for `sim.Game` (spec D647), a temporary lease until v0.8
(spec D650).
Next: the owner's overall code review and measurements, a fix wave if
need be, then the release gate with G9. Approved by the owner on
2026-12-15 (spec D591); `specs/growth.md` stable (spec D648).

- [fable-brief.md](fable-brief.md): the owner's brief, the goal and
  the fixed constraints.
- [map.md](map.md): the engine's coupling as measured (phase 1).
- [design.md](design.md): the approved design (phase 2); amended by
  the master spec where the owner's conditions say so.
- [master-spec.md](master-spec.md): what v0.5.2 builds and how done is
  judged.
- [build-plan.md](build-plan.md): 30 chunks in eleven waves; the stop
  after cut 3 is gate G6.
- [wave-log.md](wave-log.md): what happened, wave by wave.
