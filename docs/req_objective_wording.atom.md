---
id: req_objective_wording
status: DRAFT
priority: 1
parents:
  - [[req_player_character]]
  - [[req_winning_and_losing]]
dependents:
  - [[rule_briefing_never_makes_player_someone_else]]
  - [[rule_customer_count_objective_is_a_floor]]
  - [[rule_game_master_writes_for_the_player_character]]
  - [[rule_growth_objectives_need_a_held_lever]]
  - [[rule_objectives_judge_only_what_is_theirs]]
  - [[rule_objectives_use_the_players_verbs]]
  - [[rule_offer_added_objective_words]]
  - [[rule_offers_name_who_brings_them]]
  - [[rule_others_targets_attributed]]
  - [[rule_scenarios_worded_for_the_player_character]]
  - [[rule_ui_account_renews_words]]
  - [[rule_ui_customer_count_words]]
human_name: Objective wording (rule OW)
type: REQUIREMENT
layer: BUSINESS
version: 0.4
tags: [v0.4, player-character, objectives]
---

# Objective wording (rule OW)

## INTENT
Every objective put to the player judges, and is worded by, only what the player character owns (rule OW).

## THE RULE / LOGIC
Rule OW applies to every objective wherever it is worded: in the scenario's briefing, in the catalogue's guidance to the game master, and in the UI's words. Its parts:
- OW1, only what is theirs: an objective judges something the player character owns.
- OW2, a customer count is a floor, worded "keep N of your M".
- OW3, growth only through a lever they hold: an objective above the start only when an offer in the scenario can bring it.
- OW4, others' targets are attributed to whoever holds them, with the player's part stated.
- OW5, the player's verbs: keep, stay, hold, renew.
- OW6, the briefing never makes the player someone else, and offers name who brings them.
Each part is its own rule below this one.

## TECHNICAL INTERFACE
Scenario briefings and objectives; each objective kind's guidance in the game master's generated catalogue; the UI's objective words; the validator's warnings on objectives.

## EXPECTATION
Every objective in a shipped scenario, every objective kind's guidance in the game master's catalogue and the UI's words for every objective kind satisfy OW1 to OW6.
