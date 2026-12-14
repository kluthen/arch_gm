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
dependents:
  - [[specification_ui_v05_store_slices]]
type: SPECIFICATION
priority: 2
---

# The player view's v0.5 fields

## INTENT
Everything the player may know of more boxes reaches the API, the stream and the command line under names fixed before the UI is built, so the UI and the golden streams read them and never derive, and a game without more boxes is untouched.

## THE RULE / LOGIC
- The view (internal/view) builds each v0.5 field from the game's reads and the scenario alone; api stays 1; every addition is a new key or a new array element, never a renamed or retyped one. The new keys are optional: present when the scenario has what they show, left out otherwise, so a game without them keeps its state, listing, result and frames byte for byte, the player view's lanes excepted.
- State, player view, on every map, an earlier one's included: lanes[], one per lane (a traffic source's traffic along its call tree), each {source: {kind, id, label}, journey, workload, label, route: [{step, box, from, depth}], monitored}. The source's kind is segment, internal (a workload with no source) or third_party (a workload sourced by that third party); journey, workload, label and from are left out where they do not apply, and a segment's single journey, having no id, gives its lane neither journey nor label. The route lists the lane's calls in call order, each its step's id, the box it calls, from (the calling box, for a tree's first call the segment or third party it comes from, left out for internal traffic's first step) and its depth in the tree, 0 for the first; there is no number, and monitored is false while the lanes' dots are decorative. third_parties[] holds {id, label} and none of their lost events. A box has capacity_gb, and each box that holds data lists it as data[] {id, name, label}: name is data.<id>, with no size. The data's label is the id until the scenario can give one (the data's optional label, default the id, is not yet built).
- The host metric <box>.disk joins the box's observables, in the box's metrics as metrics.disk: a whole percent, at most 100, on a box that declares data, on a NAS, and on every database when a backup can run; no data when the box is down or unreachable. It is granted by host_metrics_basic.
- The listing's resize offer carries, on the action, disk_in_use {percent, used_gb, disk_gb} (the percent and the GB it stands for null for no data), and on each size its disk and too_small, set when that size's disk cannot hold the box's disk in use as the <box>.disk reading last gave it (copies kept on the box included); none is marked while the reading is no data. Processor and memory are not annotated.
- The costs block carries, per cloud object storage box, price_gb_month and, before the 1st, month_to_date: the charge so far as an estimate, marked estimate, beside the price.
- The refusals schema gains disk_too_small, its path params.size (the message naming the box, the size and its disk).
- Omniscient view: the same keys plus omniscient figures: per journey that requires another .blocked; per workload workload.<id>.rate and .success; per third party third_party.<id>.lost; per I/O box its busy share and backlog; and each box's calls, admitted_calls and response over every class it serves, a workload's included; the lanes block, omniscient.lanes (specification_omniscient_lanes_block), only on a map with something of v0.5's first part. The player view never reads them.
- The command line prints the lanes, the third parties, a box's data names, the disk gauge and the resize offer's marks from these documents; its --json gives them as they are.
- A scenario's own box data sizes stay omniscient.

## TECHNICAL INTERFACE
internal/view/lanes.go (the lanes and their routes), view.go, scenario.go (the other fields); internal/stream/messages.go, frames.go, schema.go (hello's names and the omniscient frames); internal/httpapi/schema.go (the API schema); internal/cli/game.go (the text); schema/api-v1.schema.json, schema/stream-v1.schema.json and web/src/api/types.gen.ts regenerated, and the player's command reference with them. Chunk 8's owner chooses the JSON key names, which its tests and the golden streams then fix.

## EXPECTATION
- The player view of ui-more-boxes shows lanes with their source, name and route and no number, data names with no size, <box>.disk on its databases and NAS, and the resize offer's marks.
- A scenario with none of these gives the same state, listing, result and frames as before, byte for byte, the player view's lanes excepted.
- A box down marks no size in the resize offer, and a too-small size sent is refused disk_too_small on params.size.
- The API and stream schemas validate every field above.
- The player view of any map, an earlier one's included, carries its lanes.
