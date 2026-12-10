---
id: user_story_game_master_writes_a_scenario
status: STABLE
layer: BUSINESS
version: 0.4
priority: 1
tags: [v0.1, authoring, game-master]
dependents:
  - [[rule_game_master_writes_for_the_player_character]]
type: USER_STORY
human_name: The game master writes a scenario from a brief
parents:
  - [[req_scenario_authoring]]
---

# The game master writes a scenario from a brief

## INTENT
As a teacher-author, I describe the lesson I want in a brief, and the game master hands me back a scenario that teaches it and passes validation, without my writing engine code.

## THE RULE / LOGIC
The game master's procedure (its scenario-writing skill):
1. Read the brief; choose the lesson and the events that teach it.
2. Write brief.md: the brief and the design intent.
3. Write scenario.yaml from the template scenario.
4. Validate; read the report; iterate until it passes and its warnings are understood.
5. Tune on the author path: step games with the author commands in the omniscient view, and read the replay stream.
6. Stop, and hand the scenario over only once validation passes.
Tuning guidance the skill carries for any scenario: how many customers saturate a size, from the journeys' CPU demand and the activity table; what outages cost with the customer models, and where satisfaction settles under a repeated pattern; an Apdex threshold at least five times the healthy response time; a reference P&L worked out before the economy is written (revenue at the starting customers, hosting, recurring expenses, runway at zero customers), with a recurring expense such as a founder's salary when the scenario is meant to teach cost; when a lost customer costs cash, by billing model: with billing on the 1st, a scenario that ends after a 1st (past 00:00 on it, since a game ending at 00:00 on a 1st does not bill it), or places its events early, since customers lost after the last 1st cost no cash within the game; with anniversary billing, a month after the felt events; with contract billing, a renewal well inside the game, after the events that should weigh on it, since a lost account shows in its status and the MRR, not in cash; and when cash moves on other days than the 1st (the daily batch, invoices at their net terms, payroll, refunds). For a scenario with sites and hardware: the hardware block, with an example; how to choose the failure-rate preset; and how to tune travel times and repair delays (spares, orders and their lead times, suppliers' clocks).
The game master may read anything and use the omniscient view: it is an author.

## TECHNICAL INTERFACE
The game master agent definition (game-master.md under .claude/agents); skills scenario-writing (procedure, template, tuning notes) and scenario-catalog (the generated registry reference).

## EXPECTATION
Given a brief, the game master writes scenarios/<id>/scenario.yaml and brief.md, and archgm validate passes on them.
