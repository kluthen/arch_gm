---
id: rule_scenarios_worded_for_the_player_character
status: DRAFT
parents:
  - [[req_customer_scenarios]]
  - [[req_objective_wording]]
version: 0.4
tags: [v0.4, player-character, scenarios]
dependents: []
human_name: Shipped scenarios are worded for the player character
type: RULE
layer: BUSINESS
priority: 2
---

# Shipped scenarios are worded for the player character

## INTENT
The shipped scenarios speak to the player character and word their objectives by rule OW.

## THE RULE / LOGIC
Every shipped scenario's briefing addresses the technical co-founder, says who brings its offers, attributes others' targets to whoever holds them, and words its objectives by rule OW; its offers' texts name who brings them and never cast the player as someone else. In particular, launch-week judges its launch by the prospects its service lost (push_prospects_lost_at_most) and the shops it loses unhappy (customers_lost_at_most), with marketing's national launch and its target of shops named as marketing's.

## TECHNICAL INTERFACE
scenarios/<id>/scenario.yaml (briefing, offers' texts, objectives) for first-server, launch-week, big-deal and two-time-zones.

## EXPECTATION
- first-server's briefing asks the player to keep at least eight of their ten practices.
- launch-week's objectives are a push_prospects_lost_at_most on marketing's launch and a customers_lost_at_most on its shops lost unhappy, and its briefing names the target of shops as marketing's.
- big-deal's briefing names the MRR target as the investors', says any deal is the player's to approve and the platform theirs to make carry it, and asks the player to keep at least 66 of their 70 shops.
- big-deal's requirement texts attribute the load estimate to the customer's IT team, not to "your engineer".
- two-time-zones keeps its account-keeping objective as it stands.
