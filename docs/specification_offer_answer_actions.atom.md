---
id: specification_offer_answer_actions
status: REVIEW
human_name: Actions on an offer
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.3
priority: 2
tags: [v0.3, offers, actions, availability]
parents:
  - [[rule_listing_target_kind]]
  - [[rule_offer_answer_actions]]
  - [[rule_preconditions_depend_on_visible_state]]
dependents: []
---

# Actions on an offer

## INTENT
Answering an offer goes through the same registry, listing, submission check and action log as acting on a box, with the target's kind said once, by the action's entry.

## THE RULE / LOGIC
- registry.Action keeps its methods. An action that targets an offer also implements registry.OfferAction, whose Accepts() says whether it accepts (accept_offer) or declines (decline_offer); its Available is always true and its Apply on a box is never called. An entry's target kind is offer when it implements OfferAction, else box; nothing else names it.
- The listing (internal/avail): the box entries first, boxes in scenario order and on each the box kinds in the game's availability order (specification_availability_state); then one entry per open offer and per answer kind the availability lists, offers in opening order, on each the kinds in the availability's order; target is the offer's id, target_kind offer, params {}, label the action's words from its registry entry ("Accept offer:", "Decline offer:"), a space, then the offer's title. Box entries carry target_kind box. The precondition of an answer is that the offer is open, read from the offer list, which the player sees. The answer kinds never make more_locked true: a scenario that can open an offer lists both (stage 3, offer_answers_not_available), and one that cannot has nothing to answer.
- sim.Action's Target names a box id or an offer id, by the kind's target kind. The session's submission check (internal/session/act.go) finds the action in the listing (Listing.Find(kind, target)), so an answer to an offer not open is refused with action_unavailable; at most one answer per offer per tick, a second refused with already_pending and not logged, counted apart from the one action per box and the one alert action per rule. An accepted answer enters the action log as any action.
- Applying an answer to an offer open at that point runs the offer's answer (specification_offer_state); an answer that finds the offer closed when applied cannot occur, the lapse running after the player actions.

## TECHNICAL INTERFACE
internal/registry/engine.go: OfferAction {Accepts() bool}; internal/content/accept_offer.go, decline_offer.go: the two entries; internal/avail/avail.go: the listing's offer entries, each entry's target_kind (TargetBox, TargetOffer) and more_locked; internal/session/act.go: the per-offer already_pending; sim.Action.Target.

## EXPECTATION
- The listing offers accept_offer and decline_offer on each open offer, with target_kind offer, and none on a closed one; restart and resize carry target_kind box.
- Two answers to one offer stamped with one tick: the second is refused already_pending; an answer and a restart on the same tick are both accepted.
