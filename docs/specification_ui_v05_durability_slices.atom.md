---
id: specification_ui_v05_durability_slices
status: REVIEW
version: 0.5
priority: 2
human_name: The game store's durability slices
tags: [v0.5,architecture,ui,durability,backups]
parents:
  - [[entity_ui_game_store]]
  - [[req_data_durability]]
  - [[rule_backup_notices]]
  - [[rule_backup_policy]]
  - [[rule_estimate_reveals_nothing_hidden]]
  - [[rule_on_screen_definitions_from_lexicon]]
  - [[rule_policy_estimate]]
  - [[rule_ui_holds_no_rule]]
  - [[rule_ui_offers_exactly_the_listing]]
  - [[rule_ui_reads_player_view_only]]
  - [[rule_ui_shows_refusals_in_words]]
  - [[rule_unavailable_actions_absent]]
  - [[specification_v05_durability_view]]
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
---

# The game store's durability slices

## INTENT
Every backups screen (the backups place, the policy editor, the two buttons, the restore dialog, copies, run reports, the box's marks and the bill's new lines) reads policies, copies, restores and the estimate from one model of the game that holds only what the server sent, so the UI computes no protection figure and shows nothing the player could not know.

## THE RULE / LOGIC
- Slices: in a game whose state carries a durability block, the store holds its policies (each with its estimate, next run and run reports, a running run's share), copies, restores (phase, progress, and once ended the outcome), restore outcomes, removable disks and egress as sent, from the opening read and every state re-read; per box its encrypted mark and its restore progress; the costs block's storage, egress and courier lines as sent; and, from the actions listing, the entries of set_policy, backup and restore with their choices (the copies and windows, the modes that apply, the boxes that can take a test, an image restore's copies and the reinstall). A game without a durability block holds empty slices and every screen reads as in v0.4 and the first part of v0.5.
- Nothing is derived: the estimate's lines, an RPO or RTO, an achieved figure, a progress share, a window, a proved mark, a tier verdict and a bill line are the server's; a null stays null and shows as not known, never as zero; a copy's usability is held only when the server sent it, which it does only after a test.
- The estimate of a draft policy is read from the server's read-only estimate request, never computed: the draft is sent after its settings have rested, a newer draft supersedes an answer still awaited so only the latest draft's answer is held, no request goes while a setting is invalid or refused, a refusal for invalid parameters is held with the path of the setting it names, and a failed request leaves the policy savable. The answer is held labelled a projection; no game time moves and nothing is saved by it.
- Offered, not decided: a setting, a button or a mode appears only where the listing offers it, and one that cannot apply is absent, never disabled; the UI refuses nothing itself, and a refusal of set_policy, backup or restore is held with its code and path and read in words naming what the player sees.
- Read from one place: one selectors module beside web/src/lanes.ts holds what the screens read (a box's policies, copies and restores, a policy's runs, a copy's marks, a restore's phase and outcome, the box's backups place, the listing's restore choices for a box). A box, a data, a policy, a copy's source and a target are named by their labels in the view, looked up by id; nothing copies a label.
- Words: web/src/glossary.json gains the lexicon's durability terms, each defined as the lexicon words it; web/src/messages.ts holds every new sentence; web/src/refusals.ts words the refusal codes the three actions raise; web/src/notices.ts words the durability notice kinds of rule_backup_notices from their fields, in its one table, and decides no re-read and no tab.

- The policy editor's one source: its whats, kinds, methods, destinations, test boxes and sites are the listing's policy offer (ListedAction.policy); its number fields' bounds and units and its Every, Full every and test-every choices are set_policy's params' min, max, unit, max_items and presets; the throttle's default is the chosen what's source_mb_s. The UI holds no choice, bound, preset or default figure of its own and derives no choice from the state. New policy... reads as at its limit from the offer's limit_reached, naming the offer's max_policies, shown inert with its reason, never absent.
- The policy rows' marks are read from the view's policy: a continuous policy's shipping state (its chip and its stopped line) from shipping, and a revealed broken backup's mark, on the row and in the editor, from broken; the UI infers neither from a notice nor from a copy.
- The restore dialog reads its choices from the listing's restore entry: a copy is named by its policy, from and at, a box brought back shows the reinstall's duration from reinstall_seconds, and a restore's origin is read from the restore's own policy, from and at, never inferred from a notice. A restore's expected end is shown as the server sent it and is absent when none was sent; the unusable copy's time is worded, never computed. The encrypted box's mark and line are read from the box's encrypted flag.

## TECHNICAL INTERFACE
web/src/stores/game.ts (the slices and the estimate read), web/src/durability.ts (the selectors) and web/src/durability/ (words.ts, editor.ts, estimate.ts, restores.ts and requests.ts: the words, the policy editor's reads, the estimate, the restores and the requests), web/src/lanes.ts beside it, web/src/messages.ts, web/src/glossary.json, web/src/refusals.ts and web/src/notices.ts (the words), web/src/api/types.gen.ts (the types, generated, read and never edited). The policy editor: web/src/components/BackupPolicyDialog.vue, PolicyEstimate.vue and DialogAlerts.vue; the restore dialog: web/src/components/RestoreDialog.vue and CopyChip.vue; the backups place and policy rows: web/src/components/rail/BackupsPart.vue, BackupTables.vue and PolicyRow.vue (chunks 22 to 24).

## EXPECTATION
- The store on a game with backups holds its policies with their estimates, copies, restores and outcomes, removable disks, egress, marks and the listing's choices as sent.
- A game without durability holds none and reads as before.
- A draft policy's estimate shown is always the latest draft's, and the UI never computes it.
- An untested copy's usability is never held or shown; a missing value shows as not known, never zero.
- A refused set_policy, backup or restore reads in words naming what the player sees.
- The policy editor's options equal the listing's policy offer in each tested state (one policy; the policy limit reached), and no choice, bound, preset or default figure of it is held in web/src.
- A policy row shows its shipping state and its broken mark from the view's policy; New policy... at the limit is inert and says why.
- The restore dialog's choices equal the listing's restore entry; a restore with no expected end from the server shows none.
