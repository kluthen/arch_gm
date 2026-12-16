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
- A site package under internal/sim holds the site hardware, whole as one type (Hardware; its inner types are split later): the parts, arrays, power, network, shop, orders, tickets, work, trip and the known state, with the hardware section of the save. It imports the leaves (codec, notice), the clock (Seconds lives there, exported, one copy), rng, hardware, boxes, books, money, registry and scenario; never sim, boxlife or disks.
- Its one question to what lies above is Reacher: PlayerReaches(box) bool, answered by boxlife (a cloud region's outage first, then the site's say), asked once a minute. Nothing else is imported upward.
- What the site records, it returns as facts of its own vocabulary, exported (Fact, FactKind, NoticeFact and the seven kinds the site records); the coordinator's table that hands them on stays in sim. Facts for a restoring box changed and a swap that booted the box are boxlife's result, not the site's.
- The site's reads used outside it are exported, on three surfaces. Methods of Hardware: the place, the box on a site, whether a site or box is powered (Place, PlayerReaches and the like). Reads, a value holding the hardware (Hardware.Reads()), with one read per private fact a test or subsystem asks: Next, Rev (the reach's revision, which moves at each Replan that sets the boxes' reach flags, so the flow's marks are made again only once it moved), the parts' ids, flags and ticks, the models' curves, the spares, the sites' power and cut ends, the work (WorkState), the removable disks, the lines, the arrays' lost and failed-disk flags, the known state's unseen flag and the hardware observables. Views, reached from Reads (Reads.Views()), with the reads the game's views and preconditions make: a part's place and model, a site's power, the shelf, the failure curve and its disclosure, the hardware revision, the rebuild's hit, the player's place, trip and waiting actions, the shop's label and price, and whether a part has a supplier.
- Writes that the game's code makes from outside, other than the commands, are the free functions ArrayRates and ArrayCapacityGB (an array's rates and capacity), ChangeModel and UnlockModels (the shop's changes), taking the hardware.
- The joins that need several subsystems (answers, console answers, the box's cause) stay in sim and read through these; ThenAction is exported for the arrival's hand-on.
- Test-only forces live on Forces (Hardware reached through ForcesOf, in force.go): plain writes of what the hardware keeps private, held by the guard that no game code calls a Force.
- Replan follows a hardware change once its facts are handed on and returns nothing: it sets the boxes' reach flags and moves the reach's revision, which is how what lies above learns the reach changed.
- The order of an arrival's facts is kept: the arrival fact is the last one recorded, because a receiver's nested command hands facts on in the middle of its loop.

## TECHNICAL INTERFACE
internal/sim/site/ (the moved hardware files and their tests): Hardware, Reacher, the fact vocabulary (facts.go), Reads (reads.go, reads_game.go), Views (views.go), Forces and ForcesOf (force.go), ArrayRates and ArrayCapacityGB (rebuild.go), ChangeModel and UnlockModels (views.go), Encode and Decode of the hardware section (hardware_codec.go). internal/sim/site_joins.go, site_joins_orders.go and site_joins_view.go hold the Game methods and the joins; internal/sim/site_aliases.go the names sim keeps for the package's types. PartFailure, PartStatus, ShopModel and OwnAction stay reachable in sim. Called by sim, boxlife, disks and durability downward through the reads.

## EXPECTATION
- The hardware section keeps its bytes; the golden replays pass unchanged.
- site compiles importing nothing above it; no package outside sim imports site.
- No function outside site touches its fields; the ownership check passes with site marked split and done.
- The 252 field accesses of the tests go through read methods with the same expected values.
