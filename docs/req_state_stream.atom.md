---
id: req_state_stream
status: STABLE
layer: BUSINESS
version: 0.1
priority: 1
tags: [v0.1, api, stream]
parents:
  - [[req_engine_api]]
type: REQUIREMENT
human_name: The state stream
dependents:
  - [[api_http_server]]
  - [[rule_frames_carry_span_aggregates]]
  - [[rule_slow_subscriber_dropped]]
  - [[rule_stream_cadence]]
  - [[specification_state_stream]]
---

# The state stream

## INTENT
A client can follow a game as it happens, or a replay, without missing anything at high speed.

## THE RULE / LOGIC
The stream is a sequence of JSON messages, rendered through a view, identical over server-sent events (event: <type>, id: <seq>, data: <json>) and in an NDJSON file (one message per line). Every message has seq (from 1, per stream) and tick. Types:
- hello (first): api version, game id, scenario id and title, start, end, view, the observables in the view;
- frame (each cadence interval): the span (from_tick, to_tick), time, status; per box and observable {min, max, mean, last, samples}: samples counts the minute samples taken in the span and the four values aggregate them, each null for no data; a span that closes no minute has samples 0 and repeats the latest sample, so null there means that sample was no data, never that no minute ended; business figures (customers, MRR, cash, unbilled); live games add speed {target, achieved};
- notice (each notice); action (each applied action, alert actions included); alert (each alert change: firing, resolved, acknowledged, rule deleted, with the rule, the new state, the observed value and the tick); ledger (each cash entry);
- speed (live games only: each change of status or speed, with status, target speed and reason);
- end (once): the result.
The omniscient view's frames add the flow quantities aggregated over the span, per box state, satisfaction and the accumulators. The server keeps no past messages: a client that reconnects gets a stream that starts afresh at seq 1, Last-Event-ID is ignored, and the client catches up from the state and the journals.

## TECHNICAL INTERFACE
GET /v1/games/{id}/stream?view=&cadence= (text/event-stream); archgm replay <save> --stream <out.ndjson> [--cadence <duration>] [--view ...].

## EXPECTATION
The stream's messages validate against the committed stream schema; a headless stream of a golden save matches its golden file; a frame whose span closes no minute has samples 0 and repeats the latest sample, a value for a box that is up, never null.
