---
id: rule_stream_cadence
status: DRAFT
tags: [v0.1, api, stream, determinism]
parents:
  - [[req_state_stream]]
dependents:
  - [[specification_state_stream]]
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
human_name: Stream cadence: headless and live alike
---

# Stream cadence: headless and live alike

## INTENT
A live stream can be checked against the deterministic one, and a replay viewer sees what a live viewer saw.

## THE RULE / LOGIC
A headless stream (replay --stream) sends a frame every cadence of game time (1 minute by default); it is a pure function of the save, the view and the cadence, with no speed messages. A live stream sends a frame about every 100 ms of real time while the game runs, unless its subscriber asks for a cadence: then its frames are cut at the same game-time boundaries as a headless stream's, by the same code, and the two streams carry the same messages apart from the live-only speed messages and the frames' speed field.

## TECHNICAL INTERFACE
cadence parameter on the live stream; --cadence on replay --stream.

## EXPECTATION
A live stream opened with a game-time cadence carries the same messages as the headless stream of its save at that cadence, apart from speed messages and the frames' speed field.
