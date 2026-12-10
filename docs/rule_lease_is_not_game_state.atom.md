---
id: rule_lease_is_not_game_state
status: STABLE
priority: 2
tags: [v0.2, live-play, lease, determinism]
parents:
  - [[req_live_play]]
dependents:
  - [[specification_join_lease]]
type: RULE
layer: BUSINESS
version: 0.2
human_name: A lease is not game state
---

# A lease is not game state

## INTENT
Leasing changes how a game is left, never how it plays: determinism and replays are untouched.

## THE RULE / LOGIC
A lease, and its expiry, are not game state: a lease is not in the save, the state hash or the replay, and a server restart forgets it (a restart leaves every game anyway). A lease's expiry is an ordinary leave.

## TECHNICAL INTERFACE
None beyond the join lease; the save and the state hash are unchanged.

## EXPECTATION
The golden replays pass unchanged; a save written after a lease expired holds no trace of the lease.
