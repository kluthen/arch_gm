---
id: specification_state_stream
status: STABLE
layer: ARCHITECTURE
version: 0.1
priority: 2
tags: [v0.1, architecture, stream]
dependents: []
type: SPECIFICATION
human_name: stream: messages, frame cutter and subscribers
parents:
  - [[req_state_stream]]
  - [[rule_frames_carry_span_aggregates]]
  - [[rule_slow_subscriber_dropped]]
  - [[rule_stream_cadence]]
---

# stream: messages, frame cutter and subscribers

## INTENT
A game is followed through one message stream built one way, so a headless stream of a save, a live stream and the golden streams carry the same messages for the same game, and a slow reader never touches the game.

## THE RULE / LOGIC
- internal/stream is a presentation package (in the determinism rules' presentation set). It imports session, view, save, money, registry and live, and never sim: the session's reads (Observables, Read, ActionLog, GrantGame) give it what it samples. It sits above live (specification_package_dependencies): live never imports stream, and the live stream is assembled in stream from what the live driver offers its observers (module_live_driver).
- Messages: hello, frame, notice, action, alert, ledger, speed, end, one Go type each, every one carrying seq (from 1, per stream) and tick, with the content of the state stream: hello first (api version, game id, scenario id and title, start, end, view, the view's observables); notice, action (alert actions included), alert (fired, resolved, acknowledged, rule deleted) and ledger, each as the session journals it; end once, with the result in the stream's view; speed only on a live stream. An action message carries kind, target (absent for a game-wide action) and params; one for a box action that started the player's own action in progress (a rebuild_array's: the rebuild or the reinstall it started) adds that action as the state document has it, size (a resize's new size), up_at, started_tick and done_tick, which other action messages leave out. A speed message carries status, target (the target speed), until (the run-until bound in force, null when none), held_by (the ids of the alert rules holding the speed, [] when none) and reason. Within a tick the messages come in this order: the actions applied, the cash entries, the notices, the alert changes, each in journal order, then the frame the tick closes, then the end; an action accepted for the tick the game is at goes with the next tick, when it applies.
- A frame carries its span (from_tick, to_tick), its time, the game's status, per box and observable {min, max, mean, last, samples, nodata_minutes}, and the business figures customers, mrr, cash, unbilled, segments ({<id>: <count>}, the customers per segment) and objectives ([{index, status}], each objective's status in file order) as they stand at the span's end; a live frame adds speed {target, achieved}. A box's readings are aggregated over the minute samples taken in the span: samples counts them and the four values aggregate them, each null for no data. A span that closes no minute has samples 0 and repeats the latest minute sample: null there means that sample was no data, never that no minute ended; before the game's first minute ends there is no sample yet, and the aggregates are null. nodata_minutes counts the minutes in the span whose sample was no data, so a short gap inside a valued span shows at any cadence. In the omniscient view a frame adds the flow quantities, aggregated over every tick of the span, and the boxes' states at the span's end. A box's readings are the player's reading (Game.Value) in the player view's frames, and the real value (Game.OmniscientValue) in the omniscient view's frames (specification_known_hardware_projection). A frame of a game with a hardware block carries hardware_rev, the same in both views (Session.HardwareRev); a game without one carries none.
- One frame cutter, the only code that cuts frames: built for a view and a cadence of game time (a whole number of seconds, or none), started on a session and fed the session after every tick, which it must be or minute samples are missed; it emits each journaled event as its message and closes a frame at every cadence boundary of game time (every tick that is a multiple of the cadence, counted from tick 0), and once the game has ended the last span and the end. It can also be asked to close the current span at the tick the game is at (a live stream's frames by real time). A headless stream and a live stream with a game-time cadence therefore cut the same frames at the same boundaries.
- The headless stream: the save replayed once through the session's one replay with ReplayOptions.Observer feeding the cutter (never a second replay), in a view, at a cadence (default one minute). It is a pure function of the save, the view and the cadence, with no speed message. archgm replay --stream writes it as NDJSON (api_replay_command).
- The live stream (stream/live.go): a live.Observer built for a game, a view, a cadence and a subscriber, on the same cutter. It feeds the cutter after every tick the driver runs and sends a speed message at every change of status or speed; it adds the game's id to the hello and the speed {target, achieved} to every frame, and reads no clock. With a cadence its frames are cut by game time, as the headless stream's; without one, a frame is closed at the end of a batch that comes 100 ms or more of the driver's real time after the last frame, ticks having run since, and before a speed message that stops the game. The stream ends after the end message, or when its subscriber is closed or dropped.
- The speed reasons form a closed list: join, leave, player, alert (an alert fired), until_reached, ended, shutdown, alert_released (sent only when an acknowledgement or a rule's deletion releases the last alert holding the speed, the speed unchanged; held_by is then []) and lease_expired (emitted by the join lease, specification_join_lease). The list grows only by addition.
- Two encoders of the same message value: NDJSON, one JSON message per line; server-sent events, event: <type>, id: <seq>, data: <the same JSON>.
- A subscriber holds a bounded buffer of messages. A message for a full buffer is never waited on: the subscriber is dropped (closed, its reader told it fell behind) and must reconnect, to a stream that starts afresh; the game goes on at its speed. The live stream and the HTTP server's stream responses use this subscriber.
- The golden streams: every golden case holds stream.ndjson, the headless stream of its game.save.json at a one-hour cadence in the omniscient view (specification_golden_layout); make golden writes them, a recorded case through the re-record path, and the harness requires each byte for byte. A change that adds message fields re-records them, and a test shows that with the added fields removed they equal the files before. The whole-game set uses the same file in the same layout.
- The stream schema: generated from the message types, with the notice kinds (each with its field names) and the speed reasons as closed lists, printed by archgm schema stream, committed as schema/stream-v1.schema.json and regenerated by make generate with the other schemas.

## TECHNICAL INTERFACE
internal/stream: messages.go (the message types), frames.go (the frame cutter, Cutter, NewCutter, DefaultCadence), encode.go (NDJSON and SSE encoders), subscribe.go (Subscriber, NewSubscriber, ErrFellBehind), live.go (the live stream, NewLive(game string, v view.View, cadence time.Duration, sub *Subscriber) *Live, LiveFrameInterval), schema.go (the schema's generator); internal/session/observe.go (Observables, Read, ActionLog, GrantGame); archgm replay --stream <out> [--cadence <duration>] [--view player|omniscient] (internal/cli/replay.go); archgm schema stream; schema/stream-v1.schema.json; testdata/golden/<name>/stream.ndjson.

## EXPECTATION
- At a 10-second cadence, a frame whose span closes no minute has samples 0 and repeats the latest sample: a value for a box that is up, never null.
- A headless stream is a pure function of the save, the view and the cadence; each golden case's stream matches its stream.ndjson byte for byte.
- A 20-second outage between two frames shows in the frame's minimum; a 3-minute crash inside a 1-hour frame shows nodata_minutes 3, samples and the repeated latest sample unchanged.
- Acknowledging the last alert holding the speed sends a speed message with the reason alert_released and an empty list of holding rules.
- Every notice and speed message of the golden streams validates against the closed lists of the stream schema; the golden streams, re-recorded with the added fields, equal the earlier files once those fields are removed.
- The NDJSON and server-sent-event encodings of a stream carry the same messages; every message validates against schema/stream-v1.schema.json.
- A subscriber that stops reading is dropped while the producer never blocks.
- A live stream at a game-time cadence carries the same messages as the headless stream of the game's save, but for the speed messages and the frames' speed field.
