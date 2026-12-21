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
- The package internal/sim/durability holds durability's types (policies, copies, estimates, transfers, media, shipping, the restore choices, restores, losses and recovery), the front and the view, and imports only the packages below it in the simulation's layering, never sim.
- Its exported surface is what sim's coordinator calls: Front, built once by Build(Lower, SiteAsks) from the concrete pointers of Lower and the coordinator's two site asks; the front's phase entries (Move, Phase), the actions and events it routes (BackupNow, Resave, StartRestore, DeleteData, BreakBackup, ArrayLost, Ransomware, RegionOutage), the flow's reads and hand-ons (AskTransfers, ExpireCopies, CloseShippingSegments, TakeRelayout, SettleRecovery, BuildLosses, ClearShocks), the save parts the encoder and decoder call (EncodeParts, DecodeParts, and the section's presence, Present and PolicyActionReachable), and View, reached by Front.Reads, with the reads the view and the exported one-line reads of the game need and the plain-data types they return (Estimate, PolicyInfo, PolicyRefusal, CopyInfo, DiskInfo, RunInfo, RestoreOutcome, RestoreView, RestoreChoices, LossRecord, DataInfo and the like).
- The tests reach each type through the front's one test seam, Front.Seam(), whose accessors give the types and their own seams (TransferSeam, RestoreSeam, LossSeam and each type's read and force methods); the front declares no accessor of its own. They see the records through exported mirrors (PolicyRec, CopyRec, TransferRec, FlowRec, ShipRec, LogDayRec, RestoreRec, LossStateRec, ShockRec); the forces are plain writes only test files call.
- Estimate, policy information, restore outcome and the free egress amount (EgressFreeGB) stay reachable in sim under their names, as aliases and a function declared again in sim's durability_aliases.go.
- The game holds durability in one field, front, holding nothing of durability's beside it; the disks' and boxlife's fields sit with it in one embedded struct of the game.

## TECHNICAL INTERFACE
internal/sim/durability (front.go, coordinator.go, durability_view.go, parts.go, presence.go, the seams *_seam.go and the types' files); internal/sim durability.go, durability_aliases.go, durability_reads.go, subsystems.go, state.go, encode.go, decode.go; internal/deps_test.go.

## EXPECTATION
- sim names of durability only the game's field, the front's calls, the save parts and the one-line reads.
- The package imports nothing of sim; the dependency test lists its imports.
- The goldens are unchanged.
