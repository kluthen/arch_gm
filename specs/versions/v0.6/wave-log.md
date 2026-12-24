# v0.6 — Wave log

The execution record of [the build plan](build-plan.md): what each
preflight found, each gate's results, what moved and why, the figures.

## Wave 1 — chunks 1, 2, 3 (cut 0)

- **2026-12-24, start.** `v0.6-prep` merged into `main` at 898cdd1e and
  pushed on the owner's word (G2). The player sessions no longer block
  (spec D699). Branch `v0.6-w1` from 898cdd1e; κ = 1.
- **M0.** The comparison build is `main` at 898cdd1e, whose Go code and
  `web/` are those of 4ee5aff7: the binary is kept in
  `/home/bastien/work/arch_gm-wt/v0.6-m0/archgm`, and is rebuilt from that
  commit if lost. Its bench figures are taken when the machine is quiet
  (load 41 on 12 cores at the start), before chunk 1 merges.
- **Before the wave:** `make lint-web`, `make test-web` and
  `go test ./internal` passed on the merged content.
- **Wave preflight** (documentalist, 2026-12-24): chunks 1, 2, 3 all
  PROCEED, no captures, nothing for the owner. Governing: 1,
  `specification_quality_shared_lists`; 2, `entity_snapshot_file`,
  `rule_snapshot_is_a_load_cache`, `rule_server_writes_saves`; 3, none.
  Chunk 2's plan corrected through spec-writer: `internal/cli/author.go`
  also writes snapshots, and an oversized one is written and reported,
  never refused. At the sync: two older file-wide tags to report,
  `internal/live/store.go:3` and `internal/sim/flow_layout.go:6`.
- **ux-writer:** spec D699 and D697 written into `ui_ux/` (4e100db1).
