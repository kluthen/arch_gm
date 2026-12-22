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
- A site package under internal/sim holds the site hardware: the front, Hardware, and its inner types (the shop, parts, arrays, power, reach, work, orders, tickets, player and known state, and the stateless Inventory), with the hardware section of the save. The inner types are the package's API: a caller names the type that owns what it reads or commands and calls its methods, through the front's accessors. The package imports the leaves (codec, notice), the clock (Seconds lives there, exported, one copy), rng, hardware, boxes, books, money, registry and scenario; never sim, boxlife or disks.
- Its one question to what lies above is Reacher: PlayerReaches(box) bool, answered by boxlife (a cloud region's outage first, then the site's say), asked once a minute. Nothing else is imported upward.
- What the site records, it returns as facts of its own vocabulary, exported (Fact, FactKind, NoticeFact and the seven kinds the site records); the coordinator's table that hands them on stays in sim. Facts for a restoring box changed and a swap that booted the box are boxlife's result, not the site's.
- The site's reads used outside it are exported methods of the inner type that holds the state: the place of a part, a site's power and cut ends, the box on a site and whether a part is powered (Power, Parts), the shelf, the spares and the orders (Orders), the work's state (Work, WorkState), the removable disks and the lines (Inventory), the arrays' state, lost and failed-disk flags, rates and capacity (Arrays, Work), the reach's revision (Reach.Rev, which moves at each Replan that sets the boxes' reach flags, so the flow's marks are made again only once it moved), the known state's unseen flag (Known), the shop's label, price and models (Shop), and the player's place, trip and waiting actions (Player). The one view type, View, gives the hardware observable by value.
- Writes that the game's code makes from outside, other than the commands, are methods of the inner type that owns the state: the shop's ChangeModel and UnlockModels, and an array's ArrayCapacityGB and ArrayRates (on the arrays and the work).
- Whether a site box answers the player's restart and whether its console answers are methods of the front (Answers, ConsoleAnswers), handed the Reacher. A join that needs several subsystems, as the box's cause, stays in sim and reads through these; ThenAction is exported for the arrival's hand-on.
- Test-only forces live on Forces (the inner types reached through ForcesOf, in force.go): plain writes of what a type keeps private, held by the guard that no game code calls a Force.
- Replan follows a hardware change once its facts are handed on and returns nothing: it sets the boxes' reach flags and moves the reach's revision, which is how what lies above learns the reach changed.
- The order of an arrival's facts is kept: the arrival fact is the last one recorded, because a receiver's nested command hands facts on in the middle of its loop.

## TECHNICAL INTERFACE
internal/sim/site/ (the moved hardware files and their tests): Hardware and its inner types (front.go, shop.go, parts.go, arrays.go, inventory.go, power.go, reach.go, rebuild.go, orders.go, tickets.go, location.go, known.go), Reacher (reach.go), the fact vocabulary (facts.go), View and its value views (view.go), Forces and ForcesOf (force.go), Encode and Decode of the hardware section (front.go, parts_codec.go). internal/sim/site_joins.go and site_joins_view.go hold the coordinator's methods over the site, player_reads.go its joins; internal/sim/site_aliases.go the names sim keeps for the package's types. PartFailure, PartStatus, ShopModel and OwnAction stay reachable in sim. Called by sim, boxlife, disks and durability downward.

## EXPECTATION
- The hardware section keeps its bytes; the golden replays pass unchanged.
- site compiles importing nothing above it; no package outside sim imports site.
- No function outside site touches its fields; the ownership check passes with site marked split and done.
- The 252 field accesses of the tests go through read methods with the same expected values.
