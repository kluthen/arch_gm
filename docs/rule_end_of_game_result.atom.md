---
id: rule_end_of_game_result
status: DRAFT
version: 0.1
priority: 2
tags: [v0.1, winning-losing, result]
type: RULE
layer: BUSINESS
human_name: The end-of-game result
parents:
  - [[req_winning_and_losing]]
dependents:
  - [[entity_state_document]]
---

# The end-of-game result

## INTENT
A finished game tells the player what happened in business terms, including what late churn and lost growth cost.

## THE RULE / LOGIC
The result exists only once the game has ended. In the player view it gives: outcome (won or lost), its reason and every failure of the final tick, as codes; end instant, cash and the lowest balance reached, unbilled hosting, each objective's status, objectives named by their index in the scenario's file order from 0; MRR in total; per segment, customers at the start and at the end, customers won, customers lost by cause (unhappy with the service, other reasons), customers not won (one decimal), and MRR at the start and at the end (which shows what late churn costs even when the game ends before the next bill). The omniscient result adds final satisfaction and the customer-minutes of bad service (minutes whose Apdex was below the segment's adequacy, times the customers active).

## TECHNICAL INTERFACE
The result operation and command; the stream's end message; the game_ended notice.

## EXPECTATION
The result is available only once the game has ended, and is identical whether the game was played live or stepped.
