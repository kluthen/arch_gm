# v0.5.1 — Wave log

The wave driver's record of v0.5.1's build: one entry per wave (start,
preflight verdicts, chunks and their figures, the gate, the sync, the
merge). Plan: [build-plan.md](build-plan.md). Authoritative for what
happened; the plan holds what is to be built.

Each gated wave merges into `main` on the owner's word (G3); nothing is
pushed. κ = 2. Extraction chunks record here their subsystem's owned
state and ports, for chunk 22b's architecture document.

## Wave 1 — chunks 1, 2, 3, 4, 5, 6

- **Start (2026-12-15):** the owner approved the plan and said to start
  (D563: G1 done; G2 done, `v0.5.1-prep` merged into `main` as
  8cac60f, not pushed). Branch `v0.5.1-w1` from `main` 8cac60f,
  worktree `/home/bastien/work/arch_gm-wt/v0.5.1-w1`. `chunk-cost
  plan`: wave 1 peaks 185k–207k; no split.
- **Preflight** (documentalist, nothing recorded): chunks 1, 2, 4, 5, 6
  PROCEED; chunk 3 PROCEED on its recover, 500 and Boolean parts, its
  "game marked failed" under-specified against `entity_state_document`
  (status "running or ended") and `rule_server_reloads_unfinished_games`.
  No captures. Revisions for the sync: chunk 2
  (`specification_determinism_rules_test`, for what passes), chunk 6
  (`module_internal_packages`); to check there:
  `specification_package_dependencies` (chunks 1, 6),
  `api_registry_entry_interfaces` (chunk 5).
- **Sent:** spec-writer to settle chunk 3's failed-game shape and the
  reload, preferring no schema change and the rule unchanged; chunk 3
  waits for it.
