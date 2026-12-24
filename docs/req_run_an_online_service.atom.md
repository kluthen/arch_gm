---
id: req_run_an_online_service
status: STABLE
version: 0.3
human_name: Run an online service
tags: [v0.1, core-loop]
dependents:
  - [[domain_what_the_player_learns]]
  - [[req_box_states]]
  - [[req_customer_model]]
  - [[req_data_durability]]
  - [[req_economy]]
  - [[req_flow_model]]
  - [[req_marketing_pushes]]
  - [[req_monitoring]]
  - [[req_more_boxes]]
  - [[req_offers]]
  - [[req_player_character]]
  - [[req_segments_and_journeys]]
  - [[req_simplest_catalogue]]
  - [[req_sites_and_hardware]]
  - [[req_visibility_and_availability]]
  - [[req_winning_and_losing]]
type: REQUIREMENT
layer: BUSINESS
priority: 1
parents: []
---

# Run an online service

## INTENT
The player runs an online service and has to keep it alive and growing: customers pay while the service serves them well and leave when it does not, and the game is lost when the cash runs out. This is the core loop every game mechanic serves.

## THE RULE / LOGIC
- The service is a map of boxes joined by lines; each customer segment's requests flow along the lines through the boxes.
- Self-serve customers pay a subscription while they are served well, leave when they are not, and bring more customers when they are happy; business accounts under contract pay their invoices and decide at renewal whether to stay.
- Every box costs money every month. The player's levers are the actions on boxes (restart, resize), the answers to the offers the scenario makes, and the alert rules that tell them when to act.
- An LLM game master writes each scenario (the company, its customers, the budget, the objectives, the events and offers to come); a deterministic engine plays it out, live, at the speed the player sets. No LLM takes part in running the game.
- The game is won when the scenario's end is reached with no objective failed, and lost at bankruptcy or at the first failed objective.
- The current game has one server and one database, shared by 1 to 8 customer segments, self-serve or under contract.

## TECHNICAL INTERFACE
Played through the local server's player interface (the player commands and the HTTP API). The atoms below this one (flow model, box states, customer model, economy, catalogue, winning and losing, visibility and availability) define its rules.

## EXPECTATION
- A scenario in which a crash is never fixed loses customers, and with them revenue; a player who reacts in time keeps them.
- Every game-mechanic atom traces back to this one.
