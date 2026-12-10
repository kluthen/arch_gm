---
id: rule_playtester_answers_offers
status: STABLE
layer: BUSINESS
version: 0.3
priority: 2
tags: [v0.3, playtest, offers]
dependents: []
human_name: The playtester answers offers as a player
parents:
  - [[req_offers]]
  - [[req_playtest]]
type: RULE
---

# The playtester answers offers as a player

## INTENT
The playtester stays a blind player in games that carry offers: an offer is one more decision a player makes, not a change to how a playtest runs.

## THE RULE / LOGIC
The playtester's procedure is the same in a game with offers: it plays blind, from the briefing and the player's commands. Answering an offer (accepting it, declining it, or letting it lapse) is one of its decisions, taken as a player takes it, from what the player sees of the offer, and noted in its report like any other decision.

## TECHNICAL INTERFACE
The playtest and player-cli skills read by the playtester agent; the player's offer actions accept_offer and decline_offer; bin/playtest.

## EXPECTATION
In a playtest of a scenario with offers, the report shows each offer the playtester met and what it decided, and the playtester used no information beyond the player view.
