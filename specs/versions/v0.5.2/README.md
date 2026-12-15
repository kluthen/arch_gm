# v0.5.2: the engine reorganized

A refactor before v0.6 (spec D577): the engine split into one package
per subsystem, the hardware/durability cycle broken, the flow's values
held by `traffic`, durability as nine types, the size limits held per
type. No behaviour, output, API or schema changes.

Status: **design approved by the owner (spec D578–D582); master spec
and build plan written 2026-12-15, awaiting the owner's approval.**
Open for the owner: O89 (the per-type exceptions list's opening
content, gate G2).

- [fable-brief.md](fable-brief.md): the owner's brief, the goal and
  the fixed constraints.
- [map.md](map.md): the engine's coupling as measured (phase 1).
- [design.md](design.md): the approved design (phase 2); amended by
  the master spec where the owner's conditions say so.
- [master-spec.md](master-spec.md): what v0.5.2 builds and how done is
  judged.
- [build-plan.md](build-plan.md): 27 chunks in eleven waves; the stop
  after cut 3 is gate G6.
