---
id: specification_v05_durability_view
status: REVIEW
layer: ARCHITECTURE
version: 0.5
human_name: The player view's durability fields
parents:
  - [[req_data_durability]]
  - [[req_player_view]]
  - [[req_state_stream]]
  - [[rule_backup_notices]]
  - [[rule_backup_reports_granted]]
  - [[rule_encrypted_box_cannot_run]]
  - [[rule_estimate_reveals_nothing_hidden]]
  - [[rule_policy_estimate]]
  - [[rule_restore_outcomes]]
  - [[rule_two_views]]
type: SPECIFICATION
priority: 2
tags: [v0.5,architecture,durability,visibility,api,stream]
dependents:
  - [[specification_ui_v05_durability_slices]]
---

# The player view's durability fields

## INTENT
Everything the player may know of durability reaches the API, the stream, the command line and the result under names fixed before the UI is built, so the UI and the golden streams read them and never derive, nothing hidden leaks, and a game without durability is untouched.

## THE RULE / LOGIC
- The view builds each field from the game's reads and the scenario alone; api stays 1; every addition is a new key or a new array element, never a renamed or retyped one, left out when the scenario has nothing it shows, so a game without a durability section keeps its state, listing, result and frames byte for byte. The names are fixed by the view's tests and the golden streams: the player view's `durability` block holds `policies`, `copies`, `restores`, `restore_outcomes`, `disks` and `egress`, and the omniscient view's own `durability` block holds `data`, `copies` and `transfers`.
- State, player view: each policy with its estimate (labelled a projection) and next run; each run's report (start, end, size, succeeded or failed with its reason) and, while a run runs, its progress share; each copy (what, point in time, size, target, locked until, proved, failed test or untested, and on a carried disk its site), never whether an untested copy is usable; each continuous policy's restorable window, shown in place of a progress share; each removable disk's copy and site; each restore's and test's phase, progress and, once ended, outcome; each data's tier targets; the bill's storage, egress and courier lines; a box's encrypted mark (encrypted: true from the tick the ransom note is given until an image restore or a reinstall clears it), the box's cause staying omniscient.
- Omniscient view: the same keys plus each data's lost share, each copy's usability and each transfer's rate and share of a line; the player view never reads them.
- Notices: each new notice kind of rule_backup_notices carries its fields in the schema (a run failed with its reason; shipping stopped and caught up; a test's finding; a restore's start, pause with its reason, resume, finish with its achieved RPO and RTO and failure with its reason; a box encrypted; a data lost).
- The result: the restores' and tests' outcomes (the last 64, oldest first, the player's own restores) are listed as `restore_outcomes` in the simulation's result and the result's document, in the player's and the omniscient result alike.
- The listing's restore entry (`ListedAction.restore`), for each box holding data and each box down for a lost array or encryption, carries as its parameters' choices: per what on the box its copies (policy, at, from, size, locked until, proved or failed test or untested, on a carried disk and its site), each continuous policy's window, the modes that apply (partial only for a told loss, none for a silent corruption), the boxes that can take a test; on a box down for a lost array or encryption its image copies when a usable-looking one exists, and the reinstall.
- The estimate of an unsaved policy is a read-only request, POST /v1/games/{id}/policies/estimate, taking set_policy's parameters and answering the estimate's lines; no time moves and nothing is saved; invalid parameters are refused as set_policy refuses them.

## TECHNICAL INTERFACE
internal/view/durability.go (the durability fields), view.go and notices.go; internal/sim/result.go (the result's restores' outcomes, read from RestoreOutcomes); internal/avail/avail.go (the restore offer's choices); internal/stream/frames.go and schema.go; internal/httpapi/routes.go and schema.go (the estimate request and the API schema); internal/session/session.go; internal/cli/game.go (the text); schema/api-v1.schema.json, schema/stream-v1.schema.json and web/src/api/types.gen.ts regenerated, and the player's command reference with them.

## EXPECTATION
- The player view of ui-backups shows the estimate, run reports with a running run's share, copies with usability hidden until tested, a restore's phase and outcome, and an encrypted box's mark.
- The estimate request answers without moving time or saving.
- The restore offer lists a database's copies and windows, and on a box down for a lost array its image copies and the reinstall.
- A finished game's result lists its restores' outcomes.
- Nothing hidden reaches the player view; a game without durability gives the same state, listing, result and frames as before.
