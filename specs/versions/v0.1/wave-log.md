# v0.1 — Wave log

The execution record of [build-plan.md](build-plan.md): what each wave
preflight found, each gate's results and figures, what moved and why,
each report to the owner, and each chunk's and wave's cost figures.

**Standing authority (2026-12-08).** The owner cleared the wave driver to
work through v0.1 "without interruption". The driver reads it as the
owner's word for each gated wave's local merge into `main` as well (build
plan, workflow deltas), so waves follow one another without stopping.
Pushing `main` (G4) and the paid LLM runs (G5) stay the owner's.
Judgement calls go to [review.md](review.md) §8 for the end review.

## Wave 1 — chunks 1, 2, 4, 5

Started 2026-12-08. Branch `v0.1-w1`, worktree
`/home/bastien/work/arch_gm-wt/v0.1-w1`, cut from `main` at 5ad2c5a.
Gates G1, G2, G7 and G8 were done.

**Preflight** (documentalist, dc2d72b): every chunk can proceed, none is halted.

| Chunk | Verdict | Captures |
|---|---|---|
| 1 | proceed, with notes | W1-a: `module_internal_packages`, `specification_package_dependencies`, `specification_make_targets`, `specification_toolchain_pins`, `specification_development_container`, `specification_ci_jobs`, `module_cli_commands` |
| 2 | proceed, with notes | W1-b: `module_detmath`, `specification_determinism_rules_test`, `module_rng`, `module_money` |
| 4 | proceed, with notes | W1-d: `module_registry`, `entity_parameter_specification` |
| 5 | proceed | W1-e: `api_strict_yaml_reader` (the depth-32 mechanism is narrowed at the sync to the one chunk 5's Record names) |

Plan corrections went to spec-writer: plan v4 (0644e92), with chunk
Atoms lines, chunk 2's six rules-test fixtures, chunk 1's `CLAUDE.md`
sections kept and its Revisions set to none; call L42.

For the owner's end review (documentalist):
- the 14 captures are internal to the contract surface; `contract_arch_gm`
  should say so explicitly when they are promoted (a PATCH);
- tooling: `atd index` does not index atoms, and the bloat judge flags
  even two-sentence atoms.

**Chunk 1** merged 0fea2da (3d305b3). Every Done-when item passed on the
host and in the development container. Notes for the gate: `atd check`
does not scan `#` link tags in the Makefile, `check-env.sh`, the
Dockerfile or `ci.yml`; the two CI actions go to G3; `docker build` warns
`FromPlatformFlagConstDisallowed` on G8's `--platform` line (kept as
written); the container runs as root, so files it writes into the mount
are root-owned.
Figures: 1 agents, 37 tool calls, 2.8M tokens in / 36k out, max context 111k, $1.80 at API prices.
