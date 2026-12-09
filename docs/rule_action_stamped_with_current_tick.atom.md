---
id: rule_action_stamped_with_current_tick
status: REVIEW
version: 0.1
human_name: An action is stamped with the tick it applies at
parents:
  - [[req_deterministic_simulation]]
dependents:
  - [[api_session]]
type: RULE
layer: BUSINESS
priority: 2
tags: [v0.1, determinism, actions]
---

# An action is stamped with the tick it applies at

## INTENT
A game played live still replays exactly: every player action records the tick it applied at.

## THE RULE / LOGIC
A player action submitted while the game is at tick n applies in the queue phase of tick n and is stamped n; the action log stores that stamp, and replaying the log at the same stamps reproduces the game. In a live game the clock does not wait for the player: an action applies at the tick the game has reached when it arrives. Alert actions (setting or deleting a rule, acknowledging an alert) are player actions stamped the same way. Accepting an action answers "accepted, stamped tick n"; the action's notice follows when it applies.

## TECHNICAL INTERFACE
The act and alert operations return the stamp; the save's actions list records it.

## EXPECTATION
An action submitted at tick n is applied at tick n and logged with that stamp; replaying the log reproduces the game.
