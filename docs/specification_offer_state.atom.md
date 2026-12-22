---
id: specification_offer_state
status: REVIEW
layer: ARCHITECTURE
human_name: An offer's state
type: SPECIFICATION
version: 0.3
priority: 2
tags: [v0.3, offers, state-encoding]
parents:
  - [[req_offers]]
  - [[rule_objectives_added_by_offers]]
  - [[rule_offer_accept_decline_lapse]]
  - [[rule_state_encoded_only_when_present]]
dependents: []
---

# An offer's state

## INTENT
An offer lives in the state as one list entry from its opening to the end, so its status, its instants and what accepting it brought are read, hashed and replayed from one place.

## THE RULE / LOGIC
- An opportunity event, or an occurrence of a background one, opens an offer in the event class at its tick (internal/sim/market/offers.go), with offer_received; the offer is appended to the game's offer list, in opening order, ties by event index then occurrence.
- Each entry holds its origin (the event's index and the occurrence n, counted from 1 for a background event, 0 for any other), its status (open, accepted, declined, lapsed), its opening tick, its answering tick (-1 while open) and its acceptance rank (-1 unless accepted; 0 for the first offer the game accepted, 1 for the next, and so on). Its id is derived: the event's id, or <event-id>:<n> for occurrence n. Its terms, deadline (opening tick plus answer_within) and effects are read from the scenario, never copied into the encoding.
- Answers are player actions stamped with a tick and applied in the player-action phase of that tick, after the tick's events, in stamping order. An offer is answerable at every tick from its opening to its deadline tick included; the lapse runs at the end of the deadline tick's queue phase, after its player actions, and lapses every offer still open whose deadline is that tick, in opening order, with offer_lapsed. So an offer the player sees open can always be answered, and an answer stamped with the deadline tick counts.
- Accepting runs the offer's effects in list order inside the answer's application (specification_offer_effects_registry), then emits offer_accepted; the offer's acceptance rank is the number of offers accepted before it. Declining emits offer_declined and applies nothing; lapsing applies nothing.
- What an accepted offer brings is derived from the list and the scenario: the objectives it added, the expense lines, the accounts' origins, the availability it widened (specification_availability_state), a delayed push still pending. Objectives an offer adds take indexes after the scenario's, in acceptance order then effect order.
- Encoding: an optional section offers, present when the scenario has an opportunity event, registered after every section before it: the offer list's length, then each entry's event index, occurrence, status, opening tick, answering tick and acceptance rank; then, for each objective added by an offer in index order, its status and, for a counting objective, its count at its period's start. Section 8 keeps the scenario's objectives only, so a game without offers encodes byte for byte as before; section 9's failures may name an added objective's index, checked once the offers are read.
- Decoding the section refuses: an offer from an event that opens none, or whose occurrence did not fire with effect at its opening tick; offers out of opening order; a count other than the opportunities fired; an open offer answered or past its deadline; a closed one answered outside [opening, deadline] or at or after the game's tick; a lapsed one answered other than at its deadline; acceptance ranks that are not 0 to n-1 over the accepted offers, in the order of their answering ticks; more objectives than a game holds. It then rebuilds, in acceptance order then effect order, what no other section holds: the added expense lines, the availability and the added objectives.
- A final consistency pass, run after every optional section is read, checks what other sections hold that the offers derive: the segments' active flags and the accounts offers brought (specification_segment_activation), a failure's objective index, and each push an offer started (an accepted offer's start_push, on its segment, started at its answering tick plus the delay, still running at the game's tick); a mismatch is refused as any other out-of-range value.

## TECHNICAL INTERFACE
internal/sim/market/offers.go: the offer list, opening, answering, lapse and the acceptance rank; internal/sim/market/offers_codec.go and internal/sim/market_sections.go: the offers optional section; internal/sim/effects.go: applying and rebuilding the effects; internal/sim/encode.go: the section's registration; internal/sim/decode.go: the final consistency pass, after the optional sections; internal/content/opportunity.go: the event kind's entry and parameters (registry.OfferKind); Game.Offers() and Game.OfferOpenedSince(since) for the view, the session and the wait.

## EXPECTATION
- An offer of a background event's second occurrence has the id <event-id>:2.
- An offer unanswered at its deadline tick lapses at that tick, after an answer stamped with that tick would have applied; an answer at the tick after is refused with action_unavailable.
- A game with an accepted offer restores, directly and through a snapshot, to a state that re-encodes to the same bytes.
- A scenario without an opportunity event encodes byte for byte as before.
