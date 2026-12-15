# v0.5.2: the engine reorganized

Brief for the design session. It starts after v0.5.1 wave 6 merges (it
reads chunk 22b's `specs/architecture.md`). Run it as the top-level
session: `claude --model claude-fable-5-2`.

You lead the design of arch_gm v0.5.2. The goal is to reorganize the engine
(`internal/sim` first, and the packages around it where the cut demands it)
into objects with one clear responsibility each, explicit interfaces between
them, and dependencies that point one way. Behaviour does not change.

Your work ends with an approved design. The master spec, the build plan and
the build are done afterwards by the usual team, from your documents.

## Why this release exists

v0.5.1 tried to split `sim.Game` into seven subsystems and only partly
succeeded. Read its record before anything else, and don't repeat its plan:

- Durability (258 of `Game`'s ~485 methods, plus `continuous.go`) stayed
  embedded: 22 ports and a cycle with the site hardware (spec D572, chunk
  19's port list in the v0.5.1 wave log).
- The extractions moved methods without splitting responsibilities:
  `siteHardware` has 132 methods and `market` 118.
- The ratchet measured total method excess, so every gate passed while the
  aim drifted.
- The riskiest subsystem was planned last, and its stop condition fired in
  wave 5, when the only option left was to give up on it.
- Every structural call was made under the owner's delegation, without
  asking.

## What "correct" means here

Size follows from these properties; it doesn't define them:

1. Each type has one responsibility you can state in a sentence. Its
   methods all serve that sentence.
2. Each subsystem owns its state, and it alone mutates that state and
   encodes and decodes its save sections.
3. Subsystems talk through small, named interfaces. No subsystem holds the
   game. No dependency cycles: draw the graph and show it is acyclic.
4. The coordinator only decides order: the phases of a tick, and the
   hand-offs between subsystems. It holds no domain logic.
5. Package boundaries reflect the design, and the Go compiler and
   `deps_test.go` enforce it where they can.
6. The coding rules in `CLAUDE.md` hold per type: no type over 40 methods or
   20 fields unless you justify it, and no total-excess figure that lets one
   large type pay for another.
7. More systems will join the engine in later versions, beyond those the
   roadmap names. Adding one is a known, local change: it implements the
   interfaces the design defines, owns its own state and save sections,
   and takes its place in the tick through the coordinator, without
   reopening the existing subsystems. Keep this to the seams the current
   systems already need; build no registry or plugin mechanism for systems
   that don't exist yet.

## Fixed constraints

- The goldens, `check-reports` and the snapshot/resume sweep stay
  byte-identical. The order of side effects within a tick is an invariant:
  show, for each cut, why it is preserved.
- The determinism rules, seeded random streams, and 0 allocations per tick.
  Bench within 5 % of `main`.
- No new behaviour, no API or schema change, no UI work.

## Open again, for you to recommend and the owner to rule

- Sub-packages vs one `sim` package (D550 chose one package because of
  durability's writes into the flow's input; re-examine that with the real
  coupling in hand).
- The ~900 test reads of private fields (D551): move again, rewrite
  through interfaces, or a mix.
- The measure the gates will use for "split done".
- `siteHardware` and `market`: split along their method groups, or
  reshaped by the durability cut.

## Read

- `specs/architecture.md` (written by chunk 22b from the code as built) and
  `specs/repository-and-build.md`.
- `CLAUDE.md` "Coding rules"; `docs/quality.md`.
- v0.5.1: master spec §7 and §15, `review.md`, the wave log's port and
  owned-state lists per chunk, decisions D550–D574 in `specs/decisions.md`.
- `docs/roadmap.md` for v0.6.1 (tick cost), v0.7.1 (moving boxes), v0.7.2
  (expandability) and v0.8. The design must make these easier; say how
  for each.
- The atoms `module_simulation` and `module_internal_packages`, and the
  `rule_*_order*` atoms that pin ordering.

## Method

**Phase 1, map (no design yet).** Measure the coupling; don't guess it.
For each current type: its responsibilities (grouped methods), the state it
owns, who reads and writes that state, and its calls in each direction.
Build the dependency graph and mark every cycle. Write
`specs/versions/v0.5.2/map.md`. **Stop and present it to the owner.**

**Phase 2, design.** Give the target set of types and packages, each with
its responsibility sentence, owned state and interfaces. Show how the
hardware/durability cycle is broken, and the tick order before and after.
Walk one hypothetical new system through the design: what it implements,
what it is handed, where it enters the tick and the save, and which
existing files change.
For each reopened question, give options with tradeoffs and your
recommendation. Propose the order of the cuts, riskiest first (durability
and its cycle), with a probe that moves no code if the design needs one
checked. Write `specs/versions/v0.5.2/design.md`. **Stop and present it to
the owner. Every call that would be expensive to reverse gets the owner's
answer, not a log entry.**

Once the owner approves `design.md`, log the rulings in `specs/decisions.md`
and stop. The master spec and build plan are spec-writer's, from your
documents.

## Working rules

- Ask the owner whenever a choice is theirs. Logging a choice is not the
  same as asking.
- Use `codebase-explorer` for the inventory sweeps (`internal/sim` is about
  35k lines in 104 files); keep the conclusions and the design in your own
  context. No other team agent is needed before the design is approved.
- If your context or quota gets heavy, write where you are into the phase
  document before stopping, so a fresh session can resume from it.
- Phases 1 and 2 change no code. Commit your documents on `main`.
