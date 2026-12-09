---
id: rule_reference_solution_choice
status: REVIEW
layer: BUSINESS
priority: 2
tags: [v0.1, playtest]
type: RULE
version: 0.1
human_name: How the reference solution is chosen
parents:
  - [[req_playtest]]
dependents:
  - [[entity_playtest_summary]]
---

# How the reference solution is chosen

## INTENT
The baseline game anyone can replay is an honest win.

## THE RULE / LOGIC
The reference solution is the first won game in which no event was dodged; if every win dodged one, it is the first won game, flagged. Its save is anyone's to replay, and its result is the baseline later scoring would come from, so a dodge never sets it unflagged.

## TECHNICAL INTERFACE
scenarios/<id>/playtest/solution.save.json.

## EXPECTATION
With a dodging win in game 2 and a clean win in game 4, game 4 is the reference solution.
