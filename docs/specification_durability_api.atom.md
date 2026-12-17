---
id: specification_durability_api
status: DRAFT
priority: 2
version: 0.5
tags: [v0.5.2]
parents:
  - [[req_data_durability]]
  - [[rule_backup_run]]
type: SPECIFICATION
layer: ARCHITECTURE
human_name: durability package: exported API
dependents: []
---

# durability package: exported API

## INTENT
Durability is a package of its own, so the engine's coordinator reaches it only through a small exported surface.

## THE RULE / LOGIC
- The package internal/sim/durability holds the nine durability types, the front and the view, and imports only the packages below it in the simulation's layering, never sim.
- Its exported surface is what sim's coordinator calls: the front's tick entry, the build, the save parts the encoder and decoder call, and the reads the view and the exported one-line reads of the game need.
- Estimate, policy information, restore outcome and the free egress amount stay reachable in sim under their names.
- The game holds durability in one field, holding nothing of durability's beside it; the disks' and boxlife's fields sit in one embedded struct of the game.

## TECHNICAL INTERFACE
internal/sim/durability (new package); internal/sim durability_reads.go, subsystems.go, encode.go, decode.go; internal/deps_test.go.

## EXPECTATION
- sim names of durability only the game's field, the front's calls, the save parts and the one-line reads.
- The package imports nothing of sim; the dependency test lists its imports.
- The goldens are unchanged.
