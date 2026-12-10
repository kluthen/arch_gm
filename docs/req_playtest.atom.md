---
id: req_playtest
status: STABLE
tags: [v0.1, playtest]
dependents:
  - [[req_playtest_launcher]]
  - [[rule_dodged_event_flagged]]
  - [[rule_playtest_never_in_ci]]
  - [[rule_playtest_summary_from_saves]]
  - [[rule_playtest_verdict]]
  - [[rule_playtester_answers_offers]]
  - [[rule_playtester_plays_blind]]
  - [[rule_reference_solution_choice]]
  - [[rule_reference_solutions_follow_model_changes]]
  - [[user_story_playtester_plays_a_scenario]]
type: REQUIREMENT
layer: BUSINESS
version: 0.1
priority: 1
human_name: The playtest: can a player resolve this scenario?
parents:
  - [[req_scenario_authoring]]
---

# The playtest: can a player resolve this scenario?

## INTENT
Before a scenario is published, an agent plays it as a player would, live and blind, to show it can be won: a scenario must be solvable, not solved perfectly on the first try.

## THE RULE / LOGIC
- The playtester plays one scenario live through the player's commands, in the player view, tries to win it, and writes a report.
- Its job is viability only: can a player resolve this scenario? Not difficulty, not teaching value, not the interface.
- It plays like a human: nothing waits for it, and an event it misses is a player's failure, not a scenario defect.
- The verdict, the dodged events and the reference solution are decided by the launcher's summary, computed from the saves, not taken from the agent's word.
- Playtests run per scenario, at publication, by the owner or by the game master through the launcher after validation.

## TECHNICAL INTERFACE
bin/playtest <scenario-id>; the playtester agent definition (playtester.md under .claude/agents) with skills playtest and player-cli; the scenario folder's playtest/ subfolder.

## EXPECTATION
A playtest leaves in the scenario folder the report, every game's save, the summary and, when a game was won, the reference solution.
