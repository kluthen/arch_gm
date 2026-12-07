# arch_gm v0.1 — access model

Companion to the [v0.1 master spec](master-spec.md).

## 1. Purpose and scope

Who can see and do what in arch_gm v0.1: a local, single-player,
headless game with no accounts. Access here is mostly a **game rule**
(the player sees only what the game lets a player see) rather than a
security boundary: everything runs on the owner's machine, and anyone
with a shell there can read every file. It covers the engine's views and
actions through the CLI and the local HTTP server, and the test agent's
sandbox. Operating-system and repository permissions are out of scope.

## 2. Actors

There is no authentication in v0.1. The actor is decided by the interface
used and how it was started.

| Actor | Definition | How acquired | Stacks? |
|---|---|---|---|
| `player` | Anyone playing through the player view: a person at the CLI or (from v0.2) the UI, or any local process calling the HTTP server. Unauthenticated. | The default for every CLI `game` command and every HTTP call | No; exclusive with `author` for a given call |
| `playtester` | The test agent: a non-human `player` confined to a sandbox | Started by the playtest launcher, with `ARCHGM_PLAYER_ONLY=1` set and a restricted Claude Code settings file | No; it can never act as `author` |
| `author` | The owner or the game master agent: writes scenarios, validates them, inspects games in the omniscient view | A CLI call with `--view omniscient` (and without `ARCHGM_PLAYER_ONLY`), or an HTTP call to a server started with `--allow-omniscient` | Yes: an author may also play (as `player`) |

## 3. Role assignment and lifecycle

- Nobody grants roles: the actor follows from how the process was
  started. `ARCHGM_PLAYER_ONLY=1` removes `author` for that process and
  every process it starts; it cannot be lifted from inside.
- A server started with `--allow-omniscient` serves both views for its
  whole life; restarting it without the flag removes `author` for new
  requests. Open streams keep the view they were opened with until they
  close.

## 4. Resources and operations

| Resource | Operations |
|---|---|
| Game, player view (state, history, notices, ledger, result) | `view` |
| Game, omniscient view (hidden quantities, event schedule) | `view` |
| Actions on a game | `list`, `act` |
| Time on a game | `advance` (advance, run, speed) |
| Save file | `create` (new game), `view`, `replay` |
| Stream | `subscribe` (per view) |
| Scenario file | `create`, `edit`, `view`, `validate` |
| GM catalogue reference | `view` |
| Player reference | `view` |

## 5. Permission matrix

**Game, player view; actions; time**

| Operation | `player` | `playtester` | `author` |
|---|---|---|---|
| `view` player view | allow | allow | allow |
| `list` actions | allow | allow | allow |
| `act` | `game-running` | `game-running` | `game-running` |
| `advance` | `game-running` | `game-running` | `game-running` |
| `subscribe` player stream | allow | allow | allow |

**Game, omniscient view**

| Operation | `player` | `playtester` | `author` |
|---|---|---|---|
| `view` | deny | deny | allow |
| `subscribe` omniscient stream | deny | deny | allow |

**Save file**

| Operation | `player` | `playtester` | `author` |
|---|---|---|---|
| `create` | allow | `in-sandbox` | allow |
| `view` (through `archgm`, player view) | allow | `in-sandbox` | allow |
| `replay` with verification | allow | `in-sandbox` | allow |
| `replay` to an omniscient stream | deny | deny | allow |

**Scenario file**

| Operation | `player` | `playtester` | `author` |
|---|---|---|---|
| `create`, `edit` | n/a (an author activity) | deny | allow |
| `view` | not prevented (local files) | deny | allow |
| `validate` | not prevented | deny | allow |

**References**

| Operation | `player` | `playtester` | `author` |
|---|---|---|---|
| `view` GM catalogue | not prevented | deny | allow |
| `view` player reference | allow | allow | allow |

"Not prevented" means: v0.1 has no means to stop a person at the
machine from reading a local file, and does not try; a human player who
reads the scenario spoils their own game.

## 6. Conditions

| Condition | Holds when |
|---|---|
| `game-running` | the game's status is `running` (not `ended`) |
| `in-sandbox` | the file lies inside the playtest sandbox directory the session was started in |

## 7. Denial behaviour

| Denial | Behaviour |
|---|---|
| Omniscient view asked by a `player` or `playtester` | Error `view_forbidden`, naming the reason (`ARCHGM_PLAYER_ONLY` is set, or the server lacks `--allow-omniscient`); exit status 1; nothing else changes |
| `validate` or the GM catalogue under `ARCHGM_PLAYER_ONLY` | Error `forbidden_for_player`; exit status 1 |
| An action not in the current listing (unavailable in the scenario, in the game state, or unknown) | Error `action_unavailable`; not logged; the listing is the only place a player learns what exists (unavailable actions are hidden, with one "more options locked" flag) |
| `act` or `advance` on an ended game | Error `game_ended`, with the result |
| The playtester reading outside its sandbox | Refused by its Claude Code settings; the launcher's report notes any refusal seen in the session |

Denials are not logged beyond the command's own output; there is no
lockout.

## 8. Elevation, delegation, and non-human actors

- **Non-human actors:** the `playtester` (above) and the game master,
  which acts as `author`. The validator is a tool the author runs, not an
  actor.
- **No elevation:** a `playtester` has no path to `author`.
- **The honest-agent limit:** the playtester's sandbox holds a save that
  embeds the scenario, events included. Its instructions, its settings
  and the CLI keep it on the player view; a test agent determined to
  decode the save could. Accepted for v0.1; sealing the save is the
  upgrade if a playtest is ever found to have used hidden knowledge.

## 9. Audited and step-up operations

None. Every game action is recorded in the save's action log as part of
the game, not as an audit trail.

## 10. Out of scope

Accounts, login, observers attached to a live game, publishing scenarios
to a website, an online game master: the online stage after v1.0. The
HTTP server binds to the loopback address and is not meant to be exposed.

## 11. Known gaps

- A person at the machine can read any scenario file and so learn its
  events; v0.1 does not protect against a human player spoiling their own
  game. Whether scenarios given to students as files need a separate
  game-only distribution is undecided, at the latest for v1.0.
- The playtester's blindness rests on instructions, settings and the CLI,
  not on cryptography.
