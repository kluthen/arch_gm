---
id: specification_join_lease
status: STABLE
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
version: 0.2
tags: [v0.2, architecture, live, http]
human_name: The join lease in the live driver and the HTTP server
parents:
  - [[rule_closing_the_browser_leaves_the_game]]
  - [[rule_join_lease]]
  - [[rule_lease_is_not_game_state]]
dependents: []
---

# The join lease in the live driver and the HTTP server

## INTENT
A game joined by a browser tab is left by the server once no tab holds it, without the lease ever touching the game's state, its save or its replay.

## THE RULE / LOGIC
- The lease lives in the live driver (internal/live), beside the game it is for, never in the session or the simulation: a game holds at most one current lease, its id 128 random bits written in hexadecimal, drawn from the operating system's randomness and never from the game's seeded streams.
- POST /v1/games/{id}/join with the body {"lease": true} joins as v0.1's join does and starts a lease; its answer is the join's v0.1 answer with the lease id added as lease. A join without the body, or with lease false, is v0.1's join and starts no lease.
- GET /v1/games/{id}/stream?lease=<id> opens a stream that holds the lease while it is open; several streams may hold it at once. A lease id that is not the game's current lease is refused with no_such_lease before the stream opens, and the game is unchanged. A stream without the parameter holds nothing.
- The expiry runs on real time, from a clock the driver is given (a fake one in the tests): 30 seconds after the join that started the lease, and 30 seconds after the last holding stream closed, unless a holding stream is open by then. On expiry the driver leaves the game through the same path as a leave (status stopped, speed forgotten, save written), records lease_expired in the live log as that leave's reason, and the speed message that leave sends carries the reason lease_expired.
- A leave, by any client, ends the lease; a later join starts a new one. A server restart forgets every lease.
- The games listing gives leased, true while a game has a current lease.
- Nothing of the lease reaches the session: not the save, the state hash, the action log or the replay.

## TECHNICAL INTERFACE
internal/live: lease.go (the lease, its expiry timer on the driver's clock), game.go (Join with a lease, the stream's hold and release, the expiry's leave); internal/httpapi: the join body {lease}, the join answer's lease, the stream's lease query parameter, the code no_such_lease, the games listing's leased; the live log's reason lease_expired; the speed message's reason lease_expired; schema/api-v1.schema.json.

## EXPECTATION
- With a fake clock: a leased game whose only stream closes is left at 30 s and not before; a new holding stream at 29 s keeps it; a lease never held by a stream expires 30 s after the join; a leave ends the lease and no expiry follows.
- A stream with another lease id is refused no_such_lease and the game is unchanged.
- A join without a lease is never left by the server.
- An expiry writes the save and logs lease_expired; the golden replays and the state hash are unchanged by a lease.
