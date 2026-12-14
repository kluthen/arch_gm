---
id: specification_ui_v05_store_slices
status: REVIEW
parents:
  - [[entity_ui_game_store]]
  - [[req_more_boxes]]
  - [[rule_lanes_exist_without_monitoring]]
  - [[rule_on_screen_definitions_from_lexicon]]
  - [[rule_resize_offer_shows_disk_usage]]
  - [[rule_ui_holds_no_rule]]
  - [[rule_ui_reads_player_view_only]]
  - [[rule_ui_shows_refusals_in_words]]
  - [[specification_v05_view_documents]]
type: SPECIFICATION
human_name: The game store's v0.5 slices
dependents:
  - [[specification_ui_map_layout_inputs]]
layer: ARCHITECTURE
version: 0.5
priority: 2
tags: [v0.5,architecture,ui,stream,more-boxes]
---

# The game store's v0.5 slices

## INTENT
Every v0.5 screen reads the lanes, the third parties, the data names, the disk gauge and the resize offer's marks from one model of the game that holds only what the server sent, and every v0.5 refusal and term reads in words from one place.

## THE RULE / LOGIC
- Slices: the store holds the state's lanes (on every map, an earlier one's included), third_parties, and per box its capacity_gb and its data (id, name, label), as sent from the opening read and every state re-read, and the listing's resize entry with its disk_in_use and each size's disk and too_small, as sent. Nothing is derived: a lane's route, a data's label, a disk percent or a mark is the server's; a null stays null and shows as not known, never as zero; no size of a data is ever held.
- Read from one place: web/src/lanes.ts holds the selectors the screens read (the lanes, a lane by its source and journey or workload, the lanes of a box or a line, a lane's route steps in call order, the third parties and a third party by id, a box's data by name, a box's disk reading, the resize offer's marks for a box). A third party, a box and a data are named by their labels in the view, looked up by id, nothing copies a label. A game without lanes, third parties or data holds empty slices and every screen reads as in v0.4.
- The lanes' monitored flag is false while the dots are decorative, and the store derives nothing from a lane's number, since none exists.
- The glossary (web/src/glossary.json) gains the terms of the lexicon this part shows (lanes view, object storage, NAS, third party, log segment and the rest), each defined as the lexicon words it; messages.ts holds every new sentence; refusals.ts words the refusal code disk_too_small, naming the box, the size and its disk from the refusal's path params.size.
- The notices of the first part are worded by notices.ts's one table from their fields, as for earlier kinds.

## TECHNICAL INTERFACE
web/src/stores/game.ts (the slices and their reads), web/src/lanes.ts (the selectors), web/src/messages.ts, web/src/glossary.json, web/src/refusals.ts and web/src/notices.ts (the words), web/src/api/types.gen.ts (the types, generated, read and never edited). web/tests/lanes-store.test.ts and web/tests/game-store.test.ts, on ui-more-boxes's state.

## EXPECTATION
- The store on ui-more-boxes's view holds its lanes, third parties, data names and disk readings as sent, and the resize offer's marks.
- A game without these holds none and reads as before.
- A refused resize reads in words naming the box, the size and its disk.
- A box with no data reading shows not known, never zero.
