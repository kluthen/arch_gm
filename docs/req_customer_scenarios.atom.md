---
id: req_customer_scenarios
status: STABLE
layer: BUSINESS
priority: 1
human_name: Scenarios of customers and business
tags: [v0.3, scenarios, playtest]
parents:
  - [[req_full_customer_model]]
  - [[req_scenario_authoring]]
dependents:
  - [[rule_scenarios_worded_for_the_player_character]]
type: REQUIREMENT
version: 0.3
---

# Scenarios of customers and business

## INTENT
Prove the customer model in depth on real lessons: each written by the game master from a brief, validated, and playtested, and each telling what outages and incidents cost in customers and cash.

## THE RULE / LOGIC
The game master writes three scenarios from briefs, each passing the validator and playtested (viable when any of the playtester's 3 to 5 games is won):
1. Two time zones and a renewal: a self-serve segment in Europe and a contract segment of three accounts in another time zone; a night-time crash for one is office hours for the other; tickets are the only signal; one account's renewal falls inside the game. Teaches segments, active hours, contracts deciding late, signals.
2. Launch week: a self-serve segment with a cheap journey and a heavy export journey; a marketing push, announced ahead, that is a flash crowd on a server sized for normal days; bass acquisition. Teaches the traffic mix, flash crowds, conversion by service quality, word of mouth.
3. The big deal: a small company offered a large account with quarterly invoices at net 60, while payroll falls on the last working day and hosting must grow for the new users; a tech offer of a discounted size. Teaches offers as trade-offs, cash timing, receivables versus cash.
The game master may adjust a brief's details to make its lesson land; a lesson that needs a missing mechanic comes back as a request. first-server is unchanged and keeps its playtest and reference solution. The playtests' reports say what outages and incidents cost in customers and cash.

## TECHNICAL INTERFACE
scenarios/<id>/ for each; archgm validate; the playtest launcher.

## EXPECTATION
Each of the three scenarios validates, is playtested viable, and has a reference solution in the whole-game set; each playtest report states the customers and cash its outages cost.
