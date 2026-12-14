---
id: specification_v05_view_documents
status: DRAFT
human_name: The player view's v0.5 fields
layer: ARCHITECTURE
version: 0.5
tags: [v0.5,visibility,api,stream,more-boxes]
parents:
  - [[req_more_boxes]]
  - [[req_player_view]]
  - [[req_state_stream]]
  - [[rule_cloud_storage_billing]]
  - [[rule_data_named_apart_from_box]]
  - [[rule_disk_gauge_host_metric]]
  - [[rule_dots_decorative_until_monitored]]
  - [[rule_lanes_exist_without_monitoring]]
  - [[rule_player_view_costs_block]]
  - [[rule_resize_offer_shows_disk_usage]]
  - [[rule_two_views]]
dependents: []
type: SPECIFICATION
priority: 2
---

# The player view's v0.5 fields

## INTENT
Everything the player may know of more boxes reaches the API, the stream and the command line under names fixed before the UI is built, so the UI and the golden streams read them and never derive, and a game without more boxes is untouched.

## THE RULE / LOGIC
- The view (internal/view) builds each v0.5 field from the game's reads and the scenario alone; api stays 1; every addition is a new key or a new array element, never a renamed or retyped one. The new keys are optional: present when the scenario has what they show, left out otherwise, so a game without them keeps its state, listing, result and frames byte for byte.
- State, player view: lanes[], one per lane (a traffic source's traffic along its call tree), each its source (its kind: segment, internal or third party, and its id), its name (the segment, journey, workload or third party label) and its route (the boxes and lines it crosses, in call order), and no number; the lanes' dots are marked not monitored. Third parties[] with their labels and ids and none of their lost events. Each box that holds data lists it by name: data.<id> and its label, with no size.
- The host metric <box>.disk joins the box's observables: a whole percent, at most 100, on a box that declares data, on a NAS, and on every database when a backup can run; no data when the box is down or unreachable. It is granted by host_metrics_basic.
- The resize offer's options show, beside each size, that size's disk and whether it can hold the box's disk in use as the <box>.disk reading last gave it (copies kept on the box included); a size whose disk cannot hold it carries a mark, and none is marked while the reading is no data. Processor and memory are not annotated.
- The costs block carries, before the 1st, cloud object storage's charge so far as a month-to-date estimate marked as an estimate, beside its price per GB-month.
- The refusals schema gains disk_too_small, its path params.size (the message naming the box, the size and its disk).
- Omniscient view: the same keys plus omniscient figures: per journey .blocked; per workload workload.<id>.rate and .success; per third party third_party.<id>.lost; per I/O box its busy share and backlog; the lanes block (specification_omniscient_lanes_block). The player view never reads them.
- The command line prints the lanes, the third parties, a box's data names, the disk gauge and the resize offer's marks from these documents; its --json gives them as they are.
- A scenario's own box data sizes stay omniscient.

## TECHNICAL INTERFACE
internal/view/lanes.go (the lanes and their routes), view.go, scenario.go (the other fields); internal/stream/messages.go, frames.go, schema.go (hello's names and the omniscient frames); internal/httpapi/schema.go (the API schema); internal/cli/game.go (the text); schema/api-v1.schema.json, schema/stream-v1.schema.json and web/src/api/types.gen.ts regenerated, and the player's command reference with them. Chunk 8's owner chooses the JSON key names, which its tests and the golden streams then fix.

## EXPECTATION
- The player view of ui-more-boxes shows lanes with their source, name and route and no number, data names with no size, <box>.disk on its databases and NAS, and the resize offer's marks.
- A scenario with none of these gives the same state, listing, result and frames as before, byte for byte.
- A box down marks no size in the resize offer, and a too-small size sent is refused disk_too_small on params.size.
- The API and stream schemas validate every field above.
