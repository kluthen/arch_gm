# v0.5.2 — Wave log

The execution record of the [build plan](build-plan.md): each wave's
preflight, chunks, gate figures, reports to the owner and costs. Model:
`~/.local/share/dev_team/references/build-plan-model.md`.

## M0 — the bench before wave 1 (2026-12-15)

`make bench` three times on `main` at a227d13a (in the wave 1 worktree,
before any change), best of three. Machine: AMD Ryzen 5 PRO 8640HS w/
Radeon 760M Graphics, 12 threads, host (not a VM); go1.27.5 linux/amd64,
`GOAMD64=v1`; 2026-12-15 21:33 UTC. Never re-measured.

| Bench scenario | Mean tick, best of three |
|---|---|
| first-server | 343.9 ns |
| v03-reference | 1060.7 ns |
| v04-reference | 1076.9 ns |
| api-gateway | 1638.9 ns |
| caps | 74361.0 ns |

| Go benchmark (`./internal/sim`) | ns/op, best of three |
|---|---|
| BenchmarkTick | 346.8 |
| BenchmarkTickV03Reference | 1057 |
| BenchmarkTickV04Reference | 1079 |
| BenchmarkTickHardware | 350.8 |
| BenchmarkTickHardwareLeftOut | 351.6 |
| BenchmarkTickSixBoxes | 1592 |
| BenchmarkTickLayers | 517.1 |
| BenchmarkTickLayersV03Reference | 1219 |
| BenchmarkTickLayersV04Reference | 1225 |
| BenchmarkTickV05Reference | 1667 |
| BenchmarkTickCaps | 74134 |
| BenchmarkTickCapsRestoring | 66624 |
| BenchmarkTickLayersV05Reference | 1811 |
| BenchmarkTickLayersCaps | 73506 |

The owner's stop line (standing orders, 2026-12-15): the bench over
5 % of M0 stops the run for the owner.

## Wave 1 — chunks 1, 2, 3, 4, 5 (2026-12-15)

- **Driver:** the top-level session, under the owner's standing orders
  for the night of 2026-12-15 (merge each wave when its gate is green
  and the architect says ON COURSE; stop on DRIFT, an unmet Done when or
  cut condition, an owner gate, a costly-to-reverse call, a chunk
  blocked twice, the bench over 5 % of M0, a golden or check-reports
  difference; never narrow, drop or defer by a log entry).
- **κ = 1** (the plan's default; the owner set no other figure for this
  wave).
- Branch `v0.5.2-w1` in `/home/bastien/work/arch_gm-wt/v0.5.2-w1`, cut
  from `main` at a227d13a.
- `chunk-cost plan`: every chunk under the split threshold (chunk 1's
  projected peak 218k); no split.
- **Wave preflight** (documentalist, b81b4f05; `atd lint` passes):
  chunk 1 PROCEED (`req_quality`, nearest parent; the capture below);
  chunk 2 PROCEED, its Revisions pre-authorized by the plan
  (`specification_package_dependencies`,
  `specification_determinism_rules_test`, applied at the wave sync);
  chunk 3 PROCEED (`rule_failures_on_one_tick_ordered`,
  `rule_hardware_instants_order_in_a_tick`, `rule_order_part_action`);
  chunk 4 PROCEED (none; nearest `rule_tick_processing_order`,
  `req_deterministic_simulation`); chunk 5 PROCEED
  (`rule_tick_processing_order`, `rule_segment_minute_order`). No plan
  correction; nothing for the owner.
- **Capture:** `specification_quality_shared_lists` (ARCHITECTURE
  SPECIFICATION, DRAFT, parent `req_quality`): the exceptions list at
  `tools/quality/type-exceptions.txt` and the ownership table at
  `tools/quality/ownership/owners.txt`, both shared lists; their exact
  text format is chunk 1's owner's to fix, the atom completed after.
