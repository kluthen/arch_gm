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
The market's mechanics live in one package under internal/sim that imports nothing of sim, so a change to the customers, accounts, pushes or offers never reaches the coordinator's code, and the coordinator asks the market only through its front's commands and its read-only value views.

## THE RULE / LOGIC
- A market package under internal/sim holds the five types (signals, segments, accounts, pushes, offers), their save parts and the front (the type Market) that owns them and runs the minute's order. The five types stay unexported, so the front, its views, its save parts and its seam are the package's exported surface. The package imports the packages below it in the simulation's layering, the leaves and rng, the model and scenario packages its work needs, never sim.
- The front's five fields are unexported, and no method of the front, of a view or of the seam gives out a pointer to an inner type, by any route (an index lookup, a callback, a wrapper or a hand-over included), and no view method writes state. Three methods break this and are corrected by a later change: the segments' view settles the anniversary segments' groups when it reads their bills (it writes state), a segment's view returns the segment's *ledger.Groups (a pointer result), and a journey's view returns its own path slice.
- The coordinator calls the front, never a method of an inner type. The front has commands that run the market's per-tick work in its order: ask (the pushes' arrivals, then the segments' demands), add the minute (the pushes', then the segments'), and end the minute (the minute is recorded, then the two minute integrals are reset); and one save-parts entry, which the coordinator lists in the save's section order, the market's parts of the gates and back_edges sections included (the running pushes' count and the blocked requests).
- Each read goes through one read-only value view per inner type, which the front returns (Signals(), Segments(), Accounts(), Pushes(), Offers(); the segments' view gives a view of one segment, which gives views of its journeys): Accounts() returns a value hiding its pointer, with reads such as Receivables(); a view has no pointer result and no writing method. Each read the coordinator needs is a one-line exported method in sim's market_reads.go calling a view (for example g.market.Accounts().Receivables()), so the front holds no method per read and stays at 40 methods at most. SegmentStatus and RenewalDraw stay reachable in sim.
- No exported market method returns an unexported type or an untyped kind: a journey's minute and a push origin's kind are named exported types.
- The tests' handles on the inner types leave the front: one entry, market.SeamOf(*Market), on the model of site.ForcesOf, returns the seam (MarketSeam), and no non-test file calls it, held by a test beside the guard that no game code calls a Force. A seam's handle returns values, not its pointer.
- A test writes a market state only through a named Force method on the seam (customers, satisfaction, the social signal, the pipeline trace), never through an embedded field of an inner type; the pipeline trace rewrites a table every game shares, so the tests that use it do not run in parallel.
- The market names two ports of its own, defined by it as its consumer and implemented by the coordinator over the game's state (market_events.go), so it never imports sim: EventBook, the scenario's events in file order, each read as a value (Event: its id, whether it is background or conditional, its target and tick, its push and offer, its outcome) with the outcome of a background event's occurrences, handed to the market once the game's events are built; and Reads, what the market writes for the validator (a renewal as it was decided, the customers a push won), handed when the market is opened.
- The added-account callback (AddedAccountOf) is declared and exported by the market: a func taking a segment's ID (a string), the event's index and the effect's index, and returning the registry's Account and whether there is one. It is keyed by the segment's ID, not its index, so the game's added-account method reads nothing of the market's, and the accounts' decoding is handed it.
- The market's tests drive it through its front, views and methods, with forced states set by hand through the seam, not through private reads of its fields.

## TECHNICAL INTERFACE
internal/sim/market/ (the moved market files and their tests): the front (market.go, market_front.go), the per-type value views (market_views.go), the seam and its entry SeamOf (market_seam.go and the per-type *_seam.go), the five types, the save-parts entry (market_save.go), the ports EventBook and Reads and the names the market shares (names.go), the added-account callback type (accounts_codec.go). internal/sim: market_reads.go (the one-line reads through the views), market_sections.go (the save's parts in their order), market_calls.go (the coordinator's calls), market_events.go (EventBook and Reads implemented over the game's events and the validator's reads), market_aliases.go (the names sim keeps for the market's types), effects.go (the added-account method of Game). Called by sim downward only; imports traffic, books, boxes and the leaves below it.

## EXPECTATION
- The save keeps its bytes and the golden replays pass unchanged.
- market compiles without importing sim; no exported field on the front; the coordinator calls no method of an inner type.
- No function outside market touches its fields; the ownership check passes with the market's owners marked done.
- No market type is over the size limits.
