---
id: specification_restore_expected_end
status: REVIEW
type: SPECIFICATION
layer: ARCHITECTURE
parents:
  - [[rule_backup_notices]]
  - [[rule_restore_phases_and_time]]
  - [[rule_restore_test]]
  - [[rule_restoring_box_state]]
dependents: []
version: 0.5
priority: 2
human_name: A restore's test mark and expected end
tags: [v0.5,architecture,durability,restore,notices]
---

# A restore's test mark and expected end

## INTENT
A restore tells the player when it will end and whether it is a test, from the engine's own reads, so the screens, the stream and the command line show the same expected end and the UI computes none.

## THE RULE / LOGIC
- restore_started carries test: true for a test, false for a restore. The frame's durability.restores[] carries test and expected_end; the state's durability.restores[] carries expected_end (its test is already told by its into).
- expected_end is an instant worked out on every read, never saved: from where the restore stands, the current phase's remaining transfer (or its fixed end tick) and the phases after it at nominal rates from now, a carried disk's travel back added while it is not yet fetched. A paused restore's is worked out as if the way came back now; a reinstall's is its fixed end. On the first tick after its start it equals the start notice's end. It is left out, never zero or a guess, when a phase still to run has no rate (a rate of zero): the screens, the stream and the command line then show no expected end.
- test_finished is critical when its copy is unusable and info when usable; restore_failed is critical for every reason. The notice kinds' descriptions say so.
- The CLI's restore line names the expected end, and says nothing of one when it is left out. A game without a restore changes nothing, and no golden replay changes.

## TECHNICAL INTERFACE
internal/sim/durability/restore.go and restore_choices.go (the severities, test, expectedEnd on RestoreView, -1 when not known), internal/sim/durability/recovery.go (reinstallView's end), internal/sim/notices.go and internal/content/notice_kinds.go, internal/view/durability.go, internal/stream/frames.go, internal/cli/durability.go; schema/api-v1.schema.json, schema/stream-v1.schema.json and web/src/api/types.gen.ts regenerated. Read by the restore dialog and the notices (web/src/durability.ts, web/src/notices.ts).

## EXPECTATION
- A test finding an unusable copy raises a critical test_finished; a usable one, an info one; every restore_failed is critical.
- A test's restore_started reads test true, a restore's false.
- A restore's expected_end on the state and the frame moves later after a pause and equals the start notice's on its first tick.
- A restore with a phase still to run at a rate of zero has no expected_end on the state, the frame or the command line.
- Every golden replay is unchanged.
