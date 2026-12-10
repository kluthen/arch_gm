---
id: rule_end_of_game_result
status: STABLE
version: 0.4
priority: 2
tags: [v0.1, v0.3, winning-losing, result]
type: RULE
layer: BUSINESS
human_name: The end-of-game result
parents:
  - [[req_winning_and_losing]]
dependents:
  - [[entity_state_document]]
  - [[specification_v03_view_documents]]
  - [[specification_v04_view_documents]]
---

# The end-of-game result

## INTENT
A finished game tells the player what happened in business terms, including what late churn and lost growth cost.

## THE RULE / LOGIC
The result exists only once the game has ended. In the player view it gives: outcome (won or lost), its reason and every failure of the final tick, as codes; end instant, cash and the lowest balance reached, unbilled hosting, each objective's status, objectives named by their index (the scenario's in file order from 0, then those offers added, in acceptance order); MRR in total; with a hardware block, what owned hardware cost over the game, four totals: the parts bought, the trips, the interventions (remote hands and contractors together) and the service fees (absent without a hardware block). Per segment ever active (a segment never activated is not listed), with its id and kind: customers at the start and at the end; customers won, the total of every customer who joined whatever brought them, and among them those won by acquisition, from marketing pushes and through offers; customers lost by cause (unhappy with the service, other reasons); customers not won (one decimal, the prospects bad word of mouth turned away and a push's visitors who did not sign up included); and MRR at the start and at the end (which shows what late churn costs even when the game ends before the next bill). Per contract segment, each account with its id, label and outcome: renewed (renewed during the game and not lost since), lost (with its cause), pending (its next renewal falls at or after the end and its renewal notice was given during the game) or in term (no renewal notice given yet); when several apply, the first of lost, renewed, pending and in term is the outcome; and the counts of accounts renewed, lost and pending. The omniscient result adds final satisfaction, each segment's final remembered satisfaction, the reputation, and the customer-minutes of bad service (minutes whose Apdex was below the segment's adequacy, times the customers active).

## TECHNICAL INTERFACE
The result operation and command; the stream's end message; the game_ended notice. With a hardware block: hardware_costs {purchases, travel, interventions, service_fees}, each an amount, absent without one. Per segment: customers_start, customers_end, won, lost_unhappy, lost_other, not_won, mrr_start, mrr_end, id, kind, won_acquisition, won_push, won_offer; per contract segment also accounts[] {id, label, outcome: renewed | lost | pending | in_term, cause (with lost)} and the counts renewed, lost_accounts, pending.

## EXPECTATION
- The result is available only once the game has ended, and is identical whether the game was played live or stepped.
- A segment's won counts every customer who joined, whatever brought them.
- A segment never activated is absent from the result; an account whose renewal falls at or after the end is pending when its renewal notice was given during the game, and in term when it was not; an account renewed during the game and lost later is lost.
