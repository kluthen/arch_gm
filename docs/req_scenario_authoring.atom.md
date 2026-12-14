---
id: req_scenario_authoring
status: STABLE
layer: BUSINESS
priority: 1
dependents:
  - [[req_customer_scenarios]]
  - [[req_first_scenario]]
  - [[req_generated_references]]
  - [[req_hardware_scenarios]]
  - [[req_playtest]]
  - [[rule_data_growth_guidance]]
  - [[rule_game_master_never_edits_engine]]
  - [[rule_guidance_customer_count_is_a_floor]]
  - [[rule_guidance_mrr_at_least_floor_unless_offer]]
  - [[rule_guidance_offers_say_who_brings_them]]
  - [[rule_guidance_pushes_are_marketings]]
  - [[rule_loss_rates_guidance]]
  - [[user_story_game_master_adds_a_hardware_model]]
  - [[user_story_game_master_writes_a_scenario]]
type: REQUIREMENT
version: 0.1
human_name: Scenario authoring and trust
tags: [v0.1, authoring]
parents: []
---

# Scenario authoring and trust

## INTENT
A teacher gets a scenario for a stated lesson by describing it, not by programming it, and can trust it before students see it: well-formed, its events land as intended, and it can be won.

## THE RULE / LOGIC
- An LLM game master writes each scenario from a brief; the validator gates it; an LLM playtester plays it live and blind to check that it can be won.
- Both agents live in the repository: an agent definition holds each one's stance, skills hold each workflow.
- Neither takes part while a game is played: the game master acts only at creation, and the engine runs the scenario it was given and nothing else; the playtester takes only the player's seat.
- The agents' references are generated from the engine's registries, so their skills cannot drift from the engine.
- The agents and skills are written as plain procedures; the current tooling is Claude Code, and the playtest launcher is the only piece specific to it.

## TECHNICAL INTERFACE
The agent definitions game-master.md and playtester.md under .claude/agents, with their skills; archgm validate; the playtest launcher.

## EXPECTATION
A scenario reaches students only after it passes validation and a playtest finds it viable.
