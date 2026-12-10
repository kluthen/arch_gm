---
id: rule_every_offer_binds_the_player
status: DRAFT
version: 0.4
priority: 2
tags: [v0.4, player-character, offers]
parents:
  - [[req_offers]]
  - [[req_player_character]]
human_name: Every offer binds the player's answer
type: RULE
dependents: []
layer: BUSINESS
---

# Every offer binds the player's answer

## INTENT
On every offer the player is the approver: their answer decides, and nobody overrules it.

## THE RULE / LOGIC
Every offer expects the player's approval or refusal, and the answer binds the company: accepting applies the offer, declining refuses it. There is no offer on which the player is only consulted and may be overruled.

## TECHNICAL INTERFACE
The actions accept_offer and decline_offer.

## EXPECTATION
- No offer's outcome is left to anyone but the player: an accepted offer applies its effects, a declined one applies none.
- No offer is put to the player as advice sought, with the decision taken elsewhere.
