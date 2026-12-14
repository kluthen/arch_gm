---
id: specification_ui_map_layout_inputs
status: REVIEW
parents:
  - [[rule_disk_gauge_host_metric]]
  - [[rule_dots_decorative_until_monitored]]
  - [[rule_lanes_exist_without_monitoring]]
  - [[rule_map_laid_out_from_architecture]]
  - [[rule_map_nodes_and_lines]]
  - [[specification_ui_v05_store_slices]]
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
tags: [v0.5,architecture,ui,map,layout]
dependents: []
version: 0.5
human_name: What the map's layout reads
---

# What the map's layout reads

## INTENT
The same game always draws the same map, for any number of boxes, because the layout is a pure function of a few named inputs from the store, never of what the player did to the map or of a figure.

## THE RULE / LOGIC
- The layout reads from the store only: the segments, the third parties, the boxes (id, kind, label, site), the state's lines (from, to), the only source of the segments', the third parties' and the plain lines, the sites and the cloud, and the lanes' routes for the call direction (each route step's box and its from, as calls), the lines and the calls taken once each. It reads no gauge, no state of a box, no selection and no scroll position, so a box going down or a selection never moves a node.
- Columns: the segments and the third parties are the first column; a box's column is its call depth, forward calls only, (forward calls only, read from the lanes' routes); a call back is found by a depth-first search from the segments, then the third parties, then the boxes in the state's order, never by a box's index, and does not count for depth; a line whose calls only run back is drawn as an arc marked as calling back, which never crosses a box: it leaves the caller's right side below the middle and enters the callee's left. The same rule serves trees, several entry boxes and cycles.
- Sites: a site, and the cloud last, is a frame around its boxes, the frames packed in band rows; a site with no box is a frame of its own. The boxes of a frame keep the journey's order. There is no zoom: a map larger than its area is laid out in a compact box form and scrolled and dragged.
- The map key lists what the map shows (the new kinds' tags, the DISK gauge on a box that has one, third-party nodes and back lines) and nothing else.
- The layout is deterministic: the same inputs give the same coordinates, an input listed in the same order as the view lists it.

## TECHNICAL INTERFACE
web/src/components/map/layout.ts (the pure layout), MapView.vue (scrolling, dragging, the fit), Box.vue (the compact form, the kind tag, the DISK gauge), ThirdParty.vue, Line.vue (back lines and waypoints), SiteFrame.vue (the band rows) and MapKey.vue, reading web/src/lanes.ts and web/src/stores/game.ts. web/tests/layout-v05.test.ts and web/tests/e2e/map-v05.spec.ts; map.spec.ts and sites.spec.ts pass unchanged.

## EXPECTATION
- The six-box map lays out as its specimen.
- Every v0.4 map looks as before.
- The same inputs give the same coordinates.
- A box going down, a selection or a scroll moves no node.
