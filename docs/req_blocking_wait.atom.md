---
id: req_blocking_wait
status: STABLE
dependents:
  - [[module_live_driver]]
  - [[rule_offer_wakes_the_wait]]
  - [[rule_wait_returns_on_arrival]]
human_name: The blocking wait
parents:
  - [[req_live_play]]
type: REQUIREMENT
layer: BUSINESS
version: 0.4
priority: 1
tags: [v0.1, live-play, alerting]
---

# The blocking wait

## INTENT
A client, human or agent, can wait for what matters instead of polling, and never misses an alert that fired while it was busy.

## THE RULE / LOGIC
wait(timeout, since) blocks until the first of:
- alert: an alert is firing and unacknowledged, or an alert fired since since, even one that has resolved since (at once if either already holds);
- offer: an offer opened since since (at once if one already did); on a tick where an alert also fires, the reason is alert, and the notices returned include the offer's;
- arrived: the player reached a site since since (at once if they already have);
- ended: the game has ended (at once if it already has);
- until_reached: a run-until bound was reached since since;
- stopped: the game is not running, because nobody joined or the player left (at once);
- timeout: the real-time timeout elapsed (60 s by default, at most 300 s).
since is a game tick; by default, the tick the game was at when the previous wait on this game returned (the server keeps it per game; before any wait, the tick of the last join). It returns the reason, the tick, the game time, the speed, the alerts firing, and every alert change (fired, resolved, acknowledged, rule deleted) and notice since since. A wait that times out changes nothing. Waiting never holds the clock.

## TECHNICAL INTERFACE
archgm game wait [--timeout <duration>] [--since <tick>]; GET /v1/games/{id}/wait?timeout=&since=.

## EXPECTATION
The wait returns for each of its reasons, the timeout included, returns at once for an alert that fired and resolved since the previous wait, returns at once for an offer that opened since its since tick, and returns at once for an arrival on a site since its since tick.
