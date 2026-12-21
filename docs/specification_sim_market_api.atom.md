---
id: specification_sim_market_api
status: DRAFT
version: 0.5
tags: [v0.5.2]
human_name: market package: exported API
dependents: []
priority: 2
parents:
  - [[req_marketing_pushes]]
  - [[req_offers]]
  - [[req_signals_without_monitoring]]
  - [[rule_segment_minute_order]]
type: SPECIFICATION
layer: ARCHITECTURE
---

# market package: exported API

## INTENT
The market's mechanics live in one package under internal/sim that imports nothing of sim, so a change to the customers, accounts, pushes or offers never reaches the coordinator's code, and the coordinator asks the market only through its front's commands and one-line reads.

## THE RULE / LOGIC
- A market package under internal/sim holds the five types (signals, segments, accounts, pushes, offers), their save parts and the front that owns them and runs the minute's order. The five types stay unexported. The package imports the packages below it in the simulation's layering, the leaves and rng, the model and scenario packages its work needs, never sim.
- The front's five fields (Sig, Segs, Acc, Psh, Ofr) are unexported, and no accessor returns a pointer to an inner type. Until they are, they are temporary exported fields the coordinator reaches into.
- The coordinator calls the front, never a method of an inner type. The front has commands that run the market's per-tick work in its order: ask (the pushes' arrivals, then the segments' demands), add the minute (the pushes', then the segments'), and end the minute (the minute is recorded, then the two minute integrals are reset); and the save-part methods, which the coordinator lists in the save's section order, the market's parts of the gates and back_edges sections included (the running pushes' count and the blocked requests).
- Each read the coordinator or a view needs is a one-line exported method in sim's market_reads.go calling one front method. SegmentStatus and RenewalDraw stay reachable in sim.
- The added-account callback is declared and exported by the market: a func taking a segment's ID (a string), the event's index and the effect's index, and returning the registry's Account and whether there is one. It is keyed by the segment's ID, not its index, so the game's added-account method reads nothing of the market's, and the accounts' decoding is handed it.
- The market's tests drive it through its front and methods, with forced states set by hand, not through private reads of its fields.

## TECHNICAL INTERFACE
internal/sim/market/ (the moved market files and their tests): the front, the five types, the save parts, the added-account callback type. internal/sim market_reads.go (the one-line reads), market_sections.go (the save's parts in their order), market_calls.go (the coordinator's calls), effects.go (the added-account method of Game). Called by sim downward only; imports traffic, books, boxes and the leaves below it.

## EXPECTATION
- The save keeps its bytes and the golden replays pass unchanged.
- market compiles without importing sim; no exported field on the front; the coordinator calls no method of an inner type.
- No function outside market touches its fields; the ownership check passes with the market's owners marked done.
- No market type is over the size limits.
