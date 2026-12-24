---
id: specification_sim_join_reads
status: DRAFT
parents:
  - [[req_quality]]
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
priority: 2
human_name: The join reads: two read-only types for what spans several owners
dependents: []
tags: [v0.5.2]
---

# The join reads: two read-only types for what spans several owners

## INTENT
A read that needs several owners, or the coordinator's own state, answers from one of two read-only types that cannot reach the game, so the coordinator stays the order of play and reading can never change a game.

## THE RULE / LOGIC
- sim has two read-only join types for the reads no one package's view can answer, or that need the coordinator's own state, each sorted by its callers and none made per tick. playerReads serves the player's side (view, session, avail, content): Upcoming, Doers, Spares, BoxCause, TicketTerms, Segments, CallCount, AddCallRates, StorageSoFar, InPlayerView, Reading, Value, OmniscientValue, PlayerSite, Trip, NextCashCheck, ExpenseLines, HasDurability, CheckCondition, CheckConditionIn, and Offers with its OfferInfo. resultReads serves the validator and the end's result: Result, CustomerStateHash, ServiceFees, ClassLoads, BoxLoads, DrawnFailures, RenewalDraws, PushWon, SegmentMinuteApdex, SegmentTickResponse. What a package's view already answers is that view's (specification_sim_package_views).
- A read both sides call is declared once, on the type of its first use.
- What a join type holds: pointers to the subsystems, to their views, or to the coordinator's own field it reads (the tick, the queued actions, the validator's records). It never holds the game, nor a value or a function that reaches it: the names an offer's effects are worded with come from the scenario and the market.
- What a join type may do: no method writes state or returns a pointer, down its call chain, the rule the package views keep, to which the "view" record of the ownership table holds both types. Filling a slice the caller hands in (ClassLoads, BoxLoads, AddCallRates) is no write of state. Recording a drawn failure is a write and is on neither type.
- The customers' state hash encodes with an encoder of its own, not the save's: each of the six customer sections is encoded by one function over the market's save parts, used by the save's list and by the hash, so the list of customer sections stays the only one.
- Both are embedded, with the struct of the package views, in one struct that the game embeds in its place: the joins sit one level above the views, so Segments and Offers hide the market's getters of those names, the game gains no field, and no caller outside sim changes.
- Each is an owner marked split in the ownership table, with its files, so the check refuses in it any reach to the game or to another owner's unexported field; each stays within 40 methods and 20 fields.
- The joins point into the game's own fields, which is safe because a game is never copied; a restored game's joins read its own state.

## TECHNICAL INTERFACE
internal/sim/player_reads.go (playerReads) and internal/sim/result_reads.go (resultReads); the embedding struct beside packageViews in internal/sim/views.go; the two owners and their files in tools/quality/ownership/owners.txt; the view rule in tools/quality/ownership/views.go.

## EXPECTATION
- No read that joins owners is declared by the game, and no caller outside sim changes.
- The ownership check fails on a join type that reaches the game, on one that reads another owner's unexported field and on a method that writes, each shown with a planted fault.
- The names the views and joins promote are listed by a test, which fails on a name promoted twice.
- The same reads on a game just restored give its own state.
- Reads, notices, reports and save bytes are unchanged.
