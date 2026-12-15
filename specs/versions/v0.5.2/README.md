# v0.5.2: the engine reorganized

A refactor before v0.6 (spec D577): the engine split into one package
per subsystem, the hardware/durability cycle broken, the flow's values
held by `traffic`, durability as nine types, the size limits held per
type. No behaviour, output, API or schema changes.

Status: **approved by the owner, ready to build** (2026-12-15, spec
D591): the design (spec D578–D582), the master spec, `specs/growth.md`
(spec D588) and the build plan v4 (spec D585–D587, D589, D590). The
exceptions list's opening content ruled (spec D589, O89 closed).

- [fable-brief.md](fable-brief.md): the owner's brief, the goal and
  the fixed constraints.
- [map.md](map.md): the engine's coupling as measured (phase 1).
- [design.md](design.md): the approved design (phase 2); amended by
  the master spec where the owner's conditions say so.
- [master-spec.md](master-spec.md): what v0.5.2 builds and how done is
  judged.
- [build-plan.md](build-plan.md): 27 chunks in eleven waves; the stop
  after cut 3 is gate G6.
