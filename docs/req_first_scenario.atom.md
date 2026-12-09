---
id: req_first_scenario
status: REVIEW
type: REQUIREMENT
version: 0.1
priority: 1
human_name: The first scenario: ten customers, one server
tags: [v0.1, first-scenario]
parents:
  - [[req_scenario_authoring]]
dependents:
  - [[specification_scenario_folder]]
layer: BUSINESS
---

# The first scenario: ten customers, one server

## INTENT
Prove the whole chain on the simplest possible game: a scenario written by the game master is validated, played live and blind by the playtester through the API, and replayed identically from its save.

## THE RULE / LOGIC
The game master writes scenarios/first-server/ from this brief: "A small software business: ten paying customers, all small businesses in one time zone, using the service in office hours on weekdays. One server, one database, on a cloud provider. The player has a modest cash cushion and a healthy margin. Over about six weeks, two crashes of the server happen: one at night, which no customer notices, and one during business hours, which customers notice unless the player reacts. The player can restart a box and resize it, and set alert rules on the free basic metrics. The player wins by surviving to the end with at least eight customers. The lesson: crashes happen; only those customers perceive count; a crash nobody fixes costs customers, and customers are the cash; an alert on missing metrics is what lets you play fast and still react in time."
The result must show: validation passes with the night crash unnoticed and the day crash felt; the idle run is lost (the day crash, never fixed, costs enough customers to fail the customer objective); a player with an alert on no data wins; the scenario is viable; the night crash leaves satisfaction, customers and cash bit-identical to a run without it; the day crash is windowed (a seeded draw inside business hours).
What it knowingly does not teach: cash cannot run out (it teaches customers, not cash); growth never outgrows the server; the win is wide, since only a crash never fixed loses.

## TECHNICAL INTERFACE
scenarios/first-server/; archgm validate; bin/playtest first-server.

## EXPECTATION
The validator passes with the night crash unnoticed, the day crash felt and the idle run lost; the playtester wins one of its allowed games; the reference solution replays with verification.
