---
id: rule_slow_machine_never_catches_up
status: STABLE
layer: BUSINESS
version: 0.1
human_name: A slow machine never catches up in a burst
tags: [v0.1, live-play, speed]
parents:
  - [[req_live_play]]
dependents:
  - [[module_live_driver]]
type: RULE
priority: 2
---

# A slow machine never catches up in a burst

## INTENT
The speed shown is honest, and the game stays responsive at every speed.

## THE RULE / LOGIC
The live game runs its ticks in batches; every batch stops after 10 ms of real time, at any speed. At max it runs as many ticks as fit; at a ladder speed the machine cannot hold, the ticks it owed and could not run are dropped from what it owes, never caught up later in a burst. The game then runs slower than its target, and the achieved speed shows it. A player's request is applied or answered within 50 ms at any speed.

## TECHNICAL INTERFACE
The achieved speed in the state, the stream's frames and speed messages.

## EXPECTATION
With an injected clock, a batch lasts at most 10 ms of real time and no owed ticks are run later; on the reference machine x10,000 achieves at least 95% of its target.
