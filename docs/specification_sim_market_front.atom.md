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
- The market is five types in sim: signals (the delay lines, the tickets and mentions windows, the support tickets and refund requests), segments (each segment's state, its activity, and its minute's satisfaction, churn and acquisition), accounts (a contract's accounts, terms, invoices and receivables), pushes (a marketing push's visitors, conversion and prospects lost) and offers (an offer's state, its answer and its effects on the market). Each holds its state and its logic on its own receivers, and is handed concrete pointers to what it reads (the traffic, the books, the clock, the outbox, the validator's reads), never the game.
- The market front owns the five types and the minute's order of their stages. Per minute it first recovers the company's reputation, then for each active segment in scenario order runs the stages satisfaction, signals, churn, acquisition and conversion of a push's visitors, the segment's whole minute before the next segment's, so what one segment's stage does to the reputation reaches the later segments the same minute; the contract step and the pushes' arrivals and the offers' due pushes run where the tick had them run. The order is written once, in the front. No type holds or calls another's logic: a type that needs another's answer is handed it by the front.
- The market's code that the gates held (a request's demand, a journey's minute, the blocked requests' and pushes' counts and their save) belongs to the type whose state it is; the gates section stays the coordinator's and calls the types.
- The coordinator's methods found in the market's files (the flow's layout, the objectives', the availability's, the two entry adapters) are the coordinator's, in its files, and unchanged in what they do.
- The market's exported reads are one line each, a call to a type's read, in market_reads.go.
- The save keeps the market's sections in their order with their bytes; a game restored from a save continues the same minutes.

## TECHNICAL INTERFACE
internal/sim/market_front.go (the front, the stage order), market_reads.go (the exported reads), market.go, accounts.go, segments.go, push.go, push_objective.go, offers.go, signals.go, gates.go; the coordinator's moved methods in objectives.go, boxes.go and the files the commit names; tools/quality/ownership table (the five types marked split with their files).

## EXPECTATION
- A game of several segments gives the same notices in the same order, and the goldens pass unchanged.
- No market type holds or receives a Game; no method of Game, entryGame or effectGame sits in the market owners' files.
- No market type is over the size limits and the ownership check passes.
