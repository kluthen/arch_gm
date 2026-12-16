---
id: specification_sim_boxlife_api
status: DRAFT
human_name: boxlife package: exported API
dependents: []
tags: [v0.5.2]
parents:
  - [[req_box_states]]
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
priority: 2
---

# boxlife package: exported API

## INTENT
A box's state is decided by one package that holds no pointer to the game and is called only from above, so the coordinator, the flow and durability change or ask about a box's state through its named commands and questions.

## THE RULE / LOGIC
- A boxlife package under internal/sim holds the boxlife type (Boxlife), exported: the recovery records and the cloud region's outage, with the recovery record's kinds (RecoveryKind, exported, and its constants RecoveryNone, RecoveryImage and RecoveryReinstall). It imports the leaves, boxes, site and disks, the registry and the clock, never sim, traffic or anything above; nothing below it calls it.
- Commands, exported, one per row of the box-state table: Change, Complete, StartRecovery, EndRecovery and EndDataRestore, each giving the box a new generation and panicking on a transition its row does not allow. The facts it receives from the coordinator are Settle, PowerBack and ReinstallEnded; Settle returns what happened to a restoring box or to the player's swap, as Settled, a result type of the package, exported with its kinds.
- Questions, exported: Runs, Serves, FlowServes, ReachedByCallers, RegionBlocks, HasPower (the box side), Encrypted, Restoring(i) (whether box i is restoring, the flow's mark) and PlayerReaches (the site's Reacher, answered by it); a revision, Rev(), that moves on every change of a box's state, of a recovery record or of the region's outage, so a reader that marks from what boxlife answers marks again only once it moved; the recovery reads Recovery (which reads without creating the box's record), Reinstalling, AnyReinstall, ReinstallDue and ReinstallSpan, and the region's read RegionUntil; the recovery commands Encrypt, BeginReinstall, BeginImage, Recovered and Abandon; the region's StartRegionOutage and EndRegionOutage.
- The two saved parts it owns (the region's outage and the recovery records) are encoded and decoded by boxlife through the codec; decoding a recovery record takes, as a function given at load, whether a box has an image to restore: DecodeRecovery(d, hasImage).
- Test-only forces, in force.go, that no game code calls: ForceRegionUntil, ForceEncrypted and ForceReinstall.

## TECHNICAL INTERFACE
internal/sim/boxlife/: Boxlife, the recovery record and its kinds, Settled, the commands, facts received and questions above, EncodeRegion, DecodeRegion, EncodeRecovery and DecodeRecovery(d, hasImage), and force.go. Called by sim (the coordinator's fact table, tick, hardware joins, the views), durability (the restore's and the recovery's calls and the ransomware), traffic and the flow's reach marks through the questions. deps_test.go allows boxlife to import the leaves, calendar, detmath, money, registry, boxes, books, site and disks.

## EXPECTATION
- A game's determinism holds and a save resumes to the same run; the golden replays and reports move only by the golden procedure, each difference with its cause, no outcome, loss or charge changed.
- The order tests of a box's change, of the restores and of a region's outage pass unchanged.
- No package outside boxlife touches its fields; the ownership check passes with boxlife marked split and done.
- boxlife imports nothing above it; deps_test.go passes.
