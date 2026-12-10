---
id: rule_offer_answer_actions
status: DRAFT
type: RULE
human_name: Accepting or declining an offer
dependents:
  - [[specification_offer_answer_actions]]
layer: BUSINESS
version: 0.3
priority: 2
tags: [v0.3, offers, actions, availability]
parents:
  - [[req_offers]]
  - [[req_visibility_and_availability]]
---

# Accepting or declining an offer

## INTENT
Answering an offer is a player action like any other, offered only when it can apply, and checked on what the player sees.

## THE RULE / LOGIC
Two actions, accept_offer and decline_offer, target an open offer. A scenario with an opportunity event lists both in availability.actions. Each is offered once per open offer; its precondition is that the offer is open, which the player sees, so availability stays free of hidden state. At most one answer per offer per tick: a second is refused with already_pending. An answer to an offer that is not open is refused with action_unavailable. The player's command line answers an offer as it acts on a box, naming the offer as the target. Answering is allowed to the player who joined, and refused to a watcher and on an ended game with the usual codes.

## TECHNICAL INTERFACE
Actions accept_offer and decline_offer with an offer id as target; archgm game act accept_offer <offer-id>; errors already_pending, action_unavailable.

## EXPECTATION
- The listing offers accept_offer and decline_offer for each open offer, and neither for a closed one.
- A scenario with an opportunity event whose availability lacks either action is refused.
- Two answers to one offer in one tick: the second is refused with already_pending.
