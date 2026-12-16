---
id: specification_sim_site_api
status: DRAFT
human_name: site package: exported API and Reacher
tags: [v0.5.2]
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
priority: 2
parents:
  - [[req_sites_and_hardware]]
---

# site package: exported API and Reacher

## INTENT
The equipment on the company's sites and where the player stands live in one package that imports nothing above it, so the sites' physics is changed without touching the box's life or the disks, and what lies above is asked only through a one-method interface.

## THE RULE / LOGIC
- A site package under internal/sim holds the site hardware, whole as one type (its inner types are split later): the parts, arrays, power, network, shop, orders, tickets, work, trip and the known state, with the hardware section of the save. It imports the leaves, the clock (seconds lives there, exported, one copy), rng, hardware, boxes and scenario; never sim, boxlife or disks.
- Its one question to what lies above is Reacher: PlayerReaches(box) bool, answered by boxlife (a cloud region's outage first, then the site's say), asked once a minute. Nothing else is imported upward.
- What the site records, it returns as facts of its own vocabulary, exported (the fact, its kind, the notice fact and the seven kinds the site records); the coordinator's table that hands them on stays in sim. Facts for a restoring box changed and a swap that booted the box are boxlife's result, not the site's.
- The site's reads used outside it are exported read methods: the place, the player's place, the box on a site, whether a site or box is powered, the array's rates and capacity, and the rest boxlife and disks call; the joins that need several subsystems (answers, console answers, the box's cause) stay in sim and read through them. thenAction is exported for the arrival's hand-on.
- The order of an arrival's facts is kept: the arrival fact is the last one recorded, because a receiver's nested command hands facts on in the middle of its loop.

## TECHNICAL INTERFACE
internal/sim/site/ (the moved hardware files and their tests): the hardware type, Reacher, the fact vocabulary, the read methods above, Encode and Decode of the hardware section. internal/sim/site_joins.go holds the moved files' Game methods and the joins. PartFailure, PartStatus, ShopModel and OwnAction stay reachable in sim. Called by sim, boxlife, disks and durability downward through the reads.

## EXPECTATION
- The hardware section keeps its bytes; the golden replays pass unchanged.
- site compiles importing nothing above it; no package outside sim imports site.
- No function outside site touches its fields; the ownership check passes with site marked split and done.
- The 252 field accesses of the tests go through read methods with the same expected values.
