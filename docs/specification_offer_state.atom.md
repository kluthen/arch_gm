---
id: specification_offer_state
status: DRAFT
layer: ARCHITECTURE
human_name: An offer's state
type: SPECIFICATION
version: 0.3
priority: 2
tags: [v0.3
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
- An opportunity event, or an occurrence of a background one, opens an offer in the event class at its tick (internal/sim/offers.go); the offer is appended to the game's offer list, in opening order, ties by event index then occurrence.
- Each entry holds its origin (the event's index and the occurrence n, 0 for an event that is not background), its status (open, accepted, declined, lapsed), its opening tick, its answering tick (-1 while open) and, once accepted, its acceptance rank (0 for the first offer the game accepted, 1 for the next, and so on). Its id is derived: the event's id, or <event-id>:<n> for occurrence n counted from 1. Its parameters, deadline (opening tick plus answer_within) and effects are read from the scenario, never copied into the encoding.
- Answers are player actions stamped with a tick and applied in the player-action phase of that tick, after the tick's events, in stamping order. Delegated (spec silent on the deadline tick): an offer is answerable at every tick before its deadline tick and at the deadline tick itself; the lapse runs at the end of the deadline tick's queue phase, after its player actions, and lapses an offer still open then, with offer_lapsed. So an offer the player sees open can always be answered, and an answer stamped with the deadline tick counts.
- Accepting runs the offer's effects in list order inside the action's application (specification_offer_effects_registry), then emits offer_accepted; the offer's acceptance rank is the number of offers accepted before it. Declining and lapsing apply nothing.
- What an accepted offer brings is derived from the list and the scenario: the objectives it added, the expense lines, the accounts' origins, the availability it widened (specification_availability_state), a delayed push still pending. Objectives an offer adds take indexes after the scenario's, in acceptance order then effect order.
- Encoding: an optional section offers, present when the scenario has an opportunity event, registered at the end of the list: the offer list's length, then each entry's event index, occurrence, status, opening tick, answering tick and acceptance rank; then the status of each objective added by an offer, in index order. Section 8 keeps the scenario's objectives only, so a game without offers encodes byte for byte as before; section 9's failures may name an added objective's index.
- Decoding reads the section, then a final consistency pass, run after every optional section is read, checks what other sections derive from the offers: the accounts offers added (origin, list order, term start), the activated segments (specification_segment_activation), the availability, the pending and running pushes started by offers, and the added objectives' count; a mismatch is refused as any other out-of-range value.

## TECHNICAL INTERFACE
internal/sim/offers.go: the offer list, opening, answering, lapse, the acceptance rank, the offers optional section and the final consistency pass hook; internal/sim/encode.go and decode.go: the section's registration and the pass after the optional sections; internal/content/opportunity.go: the event kind's entry and parameters; Game.Offers() for the view.

## EXPECTATION
- An offer of a background event's second occurrence has the id <event-id>:2.
- An offer unanswered at its deadline tick lapses at that tick, after an answer stamped with that tick would have applied; an answer at the tick after is refused with action_unavailable.
- A game with an accepted offer restores, directly and through a snapshot, to a state that re-encodes to the same bytes.
- A scenario without an opportunity event encodes byte for byte as before.
