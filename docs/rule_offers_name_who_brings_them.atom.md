---
id: rule_offers_name_who_brings_them
status: DRAFT
dependents:
  - [[rule_guidance_offers_say_who_brings_them]]
human_name: Offers name who brings them
layer: BUSINESS
parents:
  - [[req_objective_wording]]
  - [[req_offers]]
  - [[req_player_character]]
type: RULE
version: 0.4
priority: 2
tags: [v0.4, player-character, offers]
---

# Offers name who brings them

## INTENT
The player approves offers and never negotiates them; each offer says who brought it.

## THE RULE / LOGIC
Every offer's text names who brings it, and that party is the one responsible for it:
- a business offer (a deal: an account, a segment) is brought by sales or by the customer; the player's agreement, as a founder and shareholder, is required;
- a tech offer (a tool, a discount, a commitment) is brought by a vendor, the cloud provider or the landlord; the player approves it and is the one who acts on it;
- a campaign request (an offer whose effect is a marketing push) is brought by marketing; the player approves the platform's readiness, never the campaign's design.
The player accepts or declines; they never negotiate an offer's terms.

## TECHNICAL INTERFACE
The opportunity event's title, offer and requirements texts, written by the game master.

## EXPECTATION
- Every offer in a shipped scenario names in its text who brings it.
- No offer asks the player to negotiate its terms or to design a campaign.
