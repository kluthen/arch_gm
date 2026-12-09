---
id: domain_what_the_player_learns
status: STABLE
dependents: []
type: DOMAIN
layer: BUSINESS
human_name: What the player learns
tags: [v0.1, core-loop, teaching]
version: 0.1
priority: 2
parents:
  - [[req_run_an_online_service]]
---

# What the player learns

## INTENT
Why the current mechanics exist: the lessons the simplest game is built to teach, by consequence rather than by lecture.

## THE RULE / LOGIC
The player learns that a server has limits; that crashes happen; that only the failures customers perceive count; that customers who suffer leave and take the cash with them; and that seeing a problem in time takes an alert. Along the way: repeated incidents and peaks matter more than averages; customers are a lagging indicator, so the leading ones (metrics going blank, CPU climbing) must be watched too; a short outage costs more in customers not won than in churn. Information is hidden from the player by default, because seeing costs money in the trade; a hidden cause is explained after the game, never during it.

## TECHNICAL INTERFACE
Context for the game master's tuning and the player reference's advice. No direct interface.

## EXPECTATION
Every game mechanic can be traced to one of these lessons, and none contradicts them.
