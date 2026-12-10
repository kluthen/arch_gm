---
id: rule_join_lease
status: STABLE
priority: 2
human_name: A join can hold the game through a lease
parents:
  - [[req_live_play]]
type: RULE
layer: BUSINESS
tags: [v0.2, api, live-play, lease]
dependents:
  - [[api_http_server]]
  - [[module_live_driver]]
  - [[specification_join_lease]]
version: 0.2
---

# A join can hold the game through a lease

## INTENT
A client that can disappear without warning, such as a browser tab, can join a game so that the game is left when the client is gone.

## THE RULE / LOGIC
- A join may ask for a lease; it is then answered with a lease id (random, 128 bits, hexadecimal). A join that does not ask has no lease and holds the game until a leave.
- A stream opened with the lease id holds the lease. A stream whose lease id is not the game's current lease is refused with no_such_lease, and the game is unchanged.
- When no stream has held the lease for 30 seconds of real time, the server leaves the game exactly as a leave would (status stopped, save written), and records it in the live log with the reason lease_expired. The 30 seconds run from the moment the last holding stream closed, and also from the join itself, so a client that joins and never opens its stream does not hold the game forever.
- A leave ends the lease; a later join starts a new one.
- The lease id is an identifier, not a credential: any local client can still leave the game.

## TECHNICAL INTERFACE
POST /v1/games/{id}/join {"lease": true} answering a lease id; GET /v1/games/{id}/stream?lease=<id>; error no_such_lease; live log reason lease_expired.

## EXPECTATION
A leased game with no stream for 30 seconds is left and its save written; a stream with a stale or unknown lease id is refused with no_such_lease; a join without a lease is never left through a lease's expiry.
