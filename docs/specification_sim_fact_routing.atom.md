---
id: specification_sim_fact_routing
status: DRAFT
priority: 2
human_name: The coordinator's fixed table of facts
tags: [v0.5.2]
dependents:
  - [[specification_sim_fact_hand_on]]
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
parents:
  - [[specification_sim_site_facts]]
---

# The coordinator's fixed table of facts

## INTENT
Where a fact goes is decided by the fact alone, so the order of effects is read from one table and no handler can choose a route by looking at the game.

## THE RULE / LOGIC
- The routing function, routeFact in internal/sim/facts.go, takes only the fact (the site package's Fact) and returns its row of routes, a fixed table indexed by the site's seven fact kinds. A row names the fact's receiver and the hand-over that gives it the fact and returns what the receiver returns (a value of the type settled, nothing for most). routeFact has no access to the game or to any subsystem's state, and reads nothing to choose.
- The table: a box's equipment changed goes to boxlife, always; power back for a box goes to boxlife, which skips an encrypted box; an array's data lost goes to durability; a reinstall ended goes to boxlife, which boots the box if it can run and tells the site when the boot ends, a downward call; a notice goes to the outbox; the player arrived goes to the coordinator, which applies the waiting actions one by one (applyOnArrival); a part's failure goes to the coordinator's part that holds the validator's reads (Game.recordFailure). There is no row for the entry an action resolves to.
- What a receiver returns is routed by a second fixed table, returns, indexed by the settled values: boxlife (its settle, which receives a box's equipment change) returns that a restoring box changed, which goes to durability (it aborts the restore or reinstall as before), and that the swap booted the box, which goes to the site hardware; a row hands the box's index on and returns nothing.

## TECHNICAL INTERFACE
internal/sim/facts.go: routeFact, the tables routes and returns and the type settled; its callers in internal/sim/tick.go and the coordinator's command paths.

## EXPECTATION
- Each row of the table has a test.
- routeFact compiles without the game or any subsystem in its signature.
- The order tests and the golden replays pass unchanged.
