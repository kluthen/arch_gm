---
id: api_http_server
status: REVIEW
type: API
priority: 2
tags: [v0.1, architecture, api, http]
dependents: []
layer: ARCHITECTURE
version: 0.1
human_name: httpapi: the HTTP API and archgm serve
parents:
  - [[req_http_api]]
  - [[req_state_stream]]
  - [[rule_api_errors_have_stable_codes]]
  - [[rule_author_mode_server]]
  - [[rule_host_and_origin_checked]]
  - [[rule_playtest_mode_server]]
  - [[rule_request_inputs_bounded]]
  - [[rule_scenarios_by_id_only]]
  - [[rule_server_loopback_by_default]]
---

# httpapi: the HTTP API and archgm serve

## INTENT
Every client of a live game (the player commands, the playtester, a later UI) drives it through one versioned HTTP/JSON surface whose routes, documents, refusals and statuses are fixed before any client is built, and whose guards and limits hold on every request.

## THE RULE / LOGIC
- internal/httpapi is the HTTP transport of the live driver (module_live_driver): it sits above live, session and stream and below cli, never imports sim (specification_package_dependencies), and computes no game quantity. archgm serve (internal/cli/serve.go, class headless) opens the driver with live.Open(Options{Set, Scenarios, Data, Clock: nil, Logf: the server's log}), serves it, and on an interrupt or terminate signal stops accepting new connections, calls Driver.Shutdown() (every running game left and saved with the reason shutdown; each open stream sends that speed message and closes), lets the requests in flight finish, and exits 0.
- Flags: --addr (default 127.0.0.1:8765; a non-loopback address prints a warning), --public-addr (else ARCHGM_PUBLIC_ADDR, else the bound address), --data (default .archgm), --scenarios (default scenarios), --author, --playtest <scenario-id> with --max-games <n> (n at least 1, required with --playtest, refused without it); --author with --playtest, or a --playtest id that names no scenario, is a usage error, exit status 2, before anything is bound.
- Every route is under /v1, and every response body is a JSON document carrying "api": 1, except the stream and a result not yet given. The documents: POST /v1/games, whose body names exactly one source, {scenario: <id>}, or for an author {scenario_document} or {save}, a playtest server also reading a body naming none, {}, as its own scenario (any other server refuses {}, and every server a body naming several sources, invalid_request), {api, id}, status 201; GET /v1/games, {api, games: [{id, scenario: {id, title}, status, tick, time, outcome, reason}]}, in creation order, outcome and reason null until the game ends, then the result's; GET /v1/games/{id}, the state document in ?view= (entity_state_document); join, leave and PUT speed, the game as it then stands, {api, id, status, tick, time, speed: {target, achieved}}; wait, {api, reason, since, tick, time, status, speed: {target, achieved}, alerts, alert_changes, notices}; GET actions, the action listing; POST actions and the alert actions (set, delete, ack), {api, tick}, the stamped tick; the list routes, {api, tick, notices|ledger|alert_log|alerts: [...]}, tick where the game stands when read, so it is the next read's since; history, {api, observable, unit, samples}; result, the end-of-game result in the view as author result --json prints it, and null while the game runs (status 200); save, the save document; DELETE /v1/games/{id}, {api, id}. Each is the same Go type the author commands print with --json (api_author_commands), and archgm schema api describes them all (schema/api-v1.schema.json, generated).
- Query parameters: view is player (default) or omniscient; since and the ticks are non-negative integers; timeout and cadence are durations written as a scenario's are (registry.ParseDuration), cadence at least 1 s and at most a day; from and to are RFC 3339 instants; PUT speed's body is {speed, until?}, read by live.ParseSpeed. A parameter that does not parse or is out of its range (a cadence under 1 s or over a day, path cadence; a wait timeout over 300 s; a run-until bound at or before the game's time, path until) is refused invalid_params with its path; nothing is defaulted in its place.
- Refusals are the session's error document, {api, code, message, path?, result?}, with an HTTP status by code: 400 invalid_request, invalid_params, invalid_speed, invalid_condition, unknown_observable; 403 forbidden_origin, author_only, view_forbidden, playtest_limit; 404 no_such_game (a game id the server does not hold, or a deleted one), no_such_rule, and a path no route matches (invalid_request); 405 a method the route does not take (invalid_request); 409 action_unavailable, already_pending, not_joined, already_joined, speed_held, game_ended, rule_exists, too_many_rules, not_firing; 413 too_large; 415 a body that is not application/json (invalid_request); 503 shutting_down, a request that reaches the driver after its shutdown began; 500 internal_error, a failure that is no refusal, logged by the server. forbidden_for_player is in no server response: it is the command line's own code. A refused creation: a scenario id the server does not hold is invalid_params, path scenario (on a playtest server, any id but its own); an invalid scenario document or save is invalid_params, path scenario_document or save; a scenario document over 1 MiB, or a save over its 16 MiB limit, is too_large with that path; a scenario under --scenarios that fails to load is internal_error, logged. A scenario value that is not a scenario id (a path separator, a dot segment, an absolute path) or names no scenario under --scenarios is refused invalid_params, path scenario, and no file named by a client is ever opened.
- Guards, before any handler runs and in this order: Host and Origin against the public address (forbidden_origin); the body's media type on routes with a body (415); the mode: an author-only operation (the omniscient view, the save, a game from a scenario document or a save) without --author is refused author_only, or view_forbidden for the view, naming the reason; on a playtest server every author operation is refused the same way, a game beyond --max-games created and any DELETE /v1/games/{id} are refused playtest_limit, and a scenario other than the playtest's is refused invalid_params.
- Limits: bodies read through http.MaxBytesReader at 64 KiB, 16 MiB for POST /v1/games on an author server; JSON decoded with unknown fields refused and trailing data rejected (invalid_request); the server's read-header (5 s), read (30 s), write (30 s) and idle (120 s) timeouts and its 64 KiB header limit; wait extends its read and its write deadlines to its timeout plus 30 s and the stream clears both, through http.ResponseController: the read deadline moves too, since once it passes the server cancels the request's context, which would end a wait or a stream at 30 s.
- The stream: GET /v1/games/{id}/stream?view=&cadence= answers text/event-stream with a stream.NewLive(gameID, view, cadence, subscriber) observer attached through Game.Observe and removed through Game.Unobserve when the client goes; every connection starts afresh at hello, seq 1, Last-Event-ID ignored; each message is one SSE event whose id is its seq; a deleted game's stream closes without end; a subscriber too slow for the stream is dropped as the stream decides (rule_slow_subscriber_dropped).
- Deletion: DELETE /v1/games/{id} calls Driver.Delete(id), which stops the game at the end of its batch, closes its observers without end, removes it from the listing and removes its save, snapshot and live log, writing nothing; the id is not given again while the server runs.

## TECHNICAL INTERFACE
archgm serve [--addr 127.0.0.1:8765] [--public-addr <host:port>] [--data .archgm] [--scenarios scenarios] [--author] [--playtest <scenario-id> --max-games <n>] (internal/cli/serve.go); ARCHGM_PUBLIC_ADDR; archgm schema api, schema/api-v1.schema.json. internal/httpapi: server.go (the server, its timeouts and shutdown), routes.go (the routes and their documents), guards.go (Host, Origin, media type, modes), limits.go (body caps, strict JSON, deadlines), sse.go (the stream). Uses live.Open, Driver.Create, CreateScenario, CreateSave, Game, Games, Delete, Shutdown; Game.Info, Join, Leave, SetSpeed, live.ParseSpeed, Act, AlertSet, AlertDelete, AlertAck, Wait, Read, Observe, Unobserve; stream.NewLive. New error codes: no_such_game, shutting_down, internal_error.

## EXPECTATION
- A foreign Host or Origin is refused forbidden_origin (403); bound to 0.0.0.0 with --public-addr 127.0.0.1:<port>, a Host naming the public address is served and one naming the bound address is refused.
- A file path as scenario is refused invalid_params; each author operation without --author, and on a playtest server, is refused with its code; a game beyond --max-games and a deletion on a playtest server are refused playtest_limit.
- A body over its cap is refused too_large (413); unknown JSON fields and trailing data are refused invalid_request (400); an unknown game id is refused no_such_game (404).
- A wait of 300 s and a stream of an hour outlive the 30 s write timeout.
- GET /v1/games gives each game's id, scenario, status, tick, time, outcome and reason in creation order; a stream reopened with Last-Event-ID starts at hello, seq 1.
- The list routes and the author commands' --json give the same {api, tick, <name>} documents, and a journal read again with since set to the returned tick repeats no entry.
- DELETE of a running game closes its stream without end, removes its three files and its listing entry, and the next game created gets a new id.
- An interrupt leaves every running game with its save written and shutdown in its live log.
- POST /v1/games {} creates a game of the playtest's scenario on a playtest server and is refused invalid_request on any other; speed max with an until at the game's time is refused invalid_params, path until.
