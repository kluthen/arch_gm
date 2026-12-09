---
id: req_run_an_online_service
status: STABLE
version: 0.1
human_name: Run an online service
tags: [v0.1, core-loop]
dependents:
  - [[domain_what_the_player_learns]]
  - [[req_box_states]]
  - [[req_customer_model]]
  - [[req_economy]]
  - [[req_flow_model]]
  - [[req_marketing_pushes]]
  - [[req_offers]]
  - [[req_segments_and_journeys]]
  - [[req_simplest_catalogue]]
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
- The service is a map of boxes joined by lines; a customer segment's requests flow along the lines through the boxes.
- Customers pay a monthly subscription while they are served well, leave when they are not, and bring more customers when they are happy.
- Every box costs money every month. The player's levers are the actions on boxes (restart, resize) and the alert rules that tell them when to act.
- An LLM game master writes each scenario (the company, its customers, the budget, the objectives, the events to come); a deterministic engine plays it out, live, at the speed the player sets. No LLM takes part in running the game.
- The game is won when every objective of the scenario is met at its end, and lost at bankruptcy or at the first failed objective.
- The current game is the simplest one: one self-serve customer segment, one server and one database.

## TECHNICAL INTERFACE
Played through the local server's player interface (the player commands and the HTTP API). The atoms below this one (flow model, box states, customer model, economy, catalogue, winning and losing, visibility and availability) define its rules.

## EXPECTATION
- A scenario in which a crash is never fixed loses customers, and with them revenue; a player who reacts in time keeps them.
- Every game-mechanic atom traces back to this one.
