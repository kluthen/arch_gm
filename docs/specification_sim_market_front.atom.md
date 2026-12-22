---
id: specification_sim_market_front
status: DRAFT
human_name: The market: five types and a front
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
tags: [v0.5.2]
parents:
  - [[req_marketing_pushes]]
  - [[req_offers]]
  - [[req_signals_without_monitoring]]
  - [[rule_segment_minute_order]]
version: 0.5
---

# The market: five types and a front

## INTENT
The market's mechanics (signals, segments, accounts, pushes, offers) are types that each hold their own state and logic, run in one fixed order by a front, so a change to one never reaches the others and the minute's order is written in one place.

## THE RULE / LOGIC
- The market is five types in the market package: signals (the delay lines, the tickets and mentions windows, the support tickets and refund requests), segments (each segment's state, its activity, and its minute's satisfaction, churn and acquisition), accounts (a contract's accounts, terms, invoices and receivables), pushes (a marketing push's visitors, conversion and prospects lost) and offers (an offer's state, its answer and its effects on the market). Each holds its state and its logic on its own receivers, and is handed concrete pointers to what it reads (the traffic, the books, the clock, the outbox, the validator's reads), never the game.
- Inside the market a type reads and commands its siblings through concrete pointers handed at build, and changes another's state only through that type's methods: segments is at the bottom and holds no pointer to another market type; signals, accounts and offers hold segments, and pushes hold segments and offers; a pair that would point at each other goes through the front.
- The market front (the type Market) owns the five types and the minute's order of their stages. Per minute it first recovers the company's reputation, then for each active segment in scenario order runs the stages satisfaction, signals, churn, acquisition and conversion of a push's visitors, the segment's whole minute before the next segment's, so what one segment's stage does to the reputation reaches the later segments the same minute; the contract step and the pushes' arrivals and the offers' due pushes run where the tick had them run. The order is written once, in the front's stage table.
- The market's code that the gates held (a request's demand, a journey's minute, the blocked requests' and pushes' counts and their save) belongs to the type whose state it is; the gates section stays the coordinator's and calls the types. Each type's save part (segments, accounts, pushes, offers) is in its own codec file, and the front's sections file lists the parts in their order.
- The coordinator's methods found in the market's files (the flow's layout, the objectives', the availability's, the two entry adapters) are the coordinator's, in its files, and unchanged in what they do.
- The front's five types are unexported fields; how the coordinator meets the market (the front's commands, the views' reads, the save parts, the seam) is the market's exported API, specification_sim_market_api. The front holds the commands and no view getter: its reads are market.View's, which the game embeds among the packages' views.
- The save keeps the market's sections in their order with their bytes; a game restored from a save continues the same minutes.

## TECHNICAL INTERFACE
internal/sim/market/: market.go (the front's type and commands), market_front.go (the stage order), market_save.go (the save parts), market_views.go; the five types: signals.go, segments.go with segments_minute.go (a segment's minute) and segments_codec.go, accounts.go with accounts_step.go (the contract step) and accounts_codec.go, push.go with push_objective.go and push_codec.go, offers.go with offers_codec.go. internal/sim: views.go (market.View embedded), market_sections.go (the save's parts in their order), market_calls.go (the coordinator's calls into the front); gates.go and flow_layout.go (the coordinator's, calling the market); tools/quality/ownership table (the five types marked split with their files).

## EXPECTATION
- A game of several segments gives the same notices in the same order, and the goldens pass unchanged.
- No market type holds or receives a Game; no method of Game, entryGame or effectGame sits in the market owners' files; no type holds a pointer to a sibling that holds one to it.
- No market type is over the size limits and the ownership check passes.
