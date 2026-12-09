# arch_gm v0.2 — access model

Companion to the [v0.2 master spec](master-spec.md). Written 2026-12-08
from the [v0.1 access model](../v0.1/access-model.md), which it
replaces from v0.2 on: v0.2 adds the browser UI, served by the local
server, the scenarios listing, the join lease and watching. The actors
do not change.

## 1. Purpose and scope

Who can see and do what in arch_gm v0.2: a local, single-player game
with no accounts, played through the browser UI or the command line. Access here is mostly a **game rule**
(the player sees only what the game lets a player see) rather than a
security boundary: everything runs on the owner's machine, and anyone
with a shell there can read every file. It covers the engine's views and
operations through the local server, the browser UI and the player's
command-line client, the author's commands, and the playtester's
sandbox. Operating-system and
repository permissions are out of scope; the server's own guards against
other web pages are in section 10.

## 2. Actors

There is no authentication in v0.2. The actor is decided by the interface
used and how it was started.

| Actor | Definition | How acquired | Stacks? |
|---|---|---|---|
| `player` | Anyone playing or watching a live game through the player view: a person in the browser UI or at the command line, or any local process calling the server. Unauthenticated. Watching a game is a `player` reading it; it is not a separate actor. | The default for the UI, every `archgm game` command and every call to the server | No; exclusive with `author` for a given call |
| `playtester` | The playtest agent: a non-human `player` confined to a sandbox, playing on a server of its own | Started by the playtest launcher, with `ARCHGM_PLAYER_ONLY=1` set, its server address fixed by the launcher, a server in playtest mode, and a restricted Claude Code settings file | No; it can never act as `author` |
| `author` | The owner or the game master agent: writes scenarios, validates them, steps games on save files, inspects games in the omniscient view, runs playtests | An `archgm author`, `validate`, `replay` or `catalog` command (without `ARCHGM_PLAYER_ONLY`), a `--view omniscient` request, or a call to a server started with `--author` | Yes: an author may also play (as `player`) |

## 3. Role assignment and lifecycle

- Nobody grants roles: the actor follows from how the process was
  started. `ARCHGM_PLAYER_ONLY=1` removes `author` for that process and
  every process it starts; it cannot be lifted from inside.
- A server started with `--author` serves author operations for its
  whole life; restarted without the flag, it refuses them to new
  requests. Open streams keep the view they were opened with until they
  close. A server started in playtest mode can never serve them.
- **One player per game.** A player holds a game from `join` to `leave`;
  while a game has a player, nobody else can join it.
- **The lease.** A player who joins with a lease (the UI does) holds the
  game while a stream opened with that lease is connected; 30 seconds
  after the last one closed, the server leaves the game for them. A join
  without a lease (the command line) holds the game until `leave`, as in
  v0.1. The lease id is an identifier, not a credential.
- **Watching.** A UI that opens a game it holds no lease on, while
  another client plays it, shows it read-only: it offers no operation
  that changes the game. This is the UI's behaviour, not a server rule:
  the server, as in v0.1, does not know which client joined.

## 4. Resources and operations

| Resource | Operations |
|---|---|
| Scenario listing | `list` (the loadable scenarios, with their player-view text) |
| UI (the browser client's files) | `load` |
| Live game | `create`, `join` (with or without a lease), `leave`, `set speed`, `wait`, `delete` |
| Game, player view (state, history, notices, ledger, alerts, result) | `view` |
| Game, omniscient view (hidden quantities, event schedule) | `view` |
| Actions on a game, alert actions included | `list`, `act` |
| Save | `download`, `create a game from`, `replay`, `step` (the author path) |
| Stream | `subscribe` (per view; with a lease id, to hold the lease) |
| Scenario file | `create`, `edit`, `view`, `validate` |
| GM catalogue reference | `view` |
| Player reference | `view` |

## 5. Permission matrix

**Scenarios and the UI**

| Operation | `player` | `playtester` | `author` |
|---|---|---|---|
| `list` scenarios | allow | allow (its one scenario) | allow |
| `load` the UI | `not-playtest` | hidden: its server is a playtest server, which serves no UI (404) | `not-playtest` |

**Live game, player view, actions**

| Operation | `player` | `playtester` | `author` |
|---|---|---|---|
| `create` from a scenario id | allow | `playtest-budget` | allow |
| `join`, with or without a lease | `no-player` | `no-player` | `no-player` |
| `leave` | `joined` | `joined` | `joined` |
| `set speed` | `joined` and `speed-free` | `joined` and `speed-free` | `joined` and `speed-free` |
| `wait` | allow | allow | allow |
| `view` player view | allow | allow | allow |
| `list` actions | allow | allow | allow |
| `act`, alert actions included | `joined` | `joined` | `joined` |
| `subscribe` player stream | allow | allow | allow |
| `subscribe` with a lease id | `lease-matches` | `lease-matches` | `lease-matches` |
| `delete` a game | allow | deny | allow |

**Game, omniscient view**

| Operation | `player` | `playtester` | `author` |
|---|---|---|---|
| `view` | deny | deny | allow |
| `subscribe` omniscient stream | deny | deny | allow |

**Saves**

| Operation | `player` | `playtester` | `author` |
|---|---|---|---|
| `download` a live game's save | deny | deny | allow |
| `create a game from` a save or a scenario document | deny | deny | allow |
| `replay` with verification, `step` on a save file | deny | deny | allow |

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

"Not prevented" means: v0.2 has no means to stop a person at the
machine from reading a local file or running a local command, and does
not try; a human player who reads the scenario or its saves spoils their
own game.

## 6. Conditions

| Condition | Holds when |
|---|---|
| `joined` | the game has a player and has not ended |
| `no-player` | the game has no player and has not ended |
| `speed-free` | no alert of the game is firing and unacknowledged, or the speed asked is x1 |
| `playtest-budget` | the playtest server has created fewer games than its allowed number (3 to 5) |
| `not-playtest` | the server was not started in playtest mode |
| `lease-matches` | the lease id is the game's current lease (the game was joined with a lease that has neither expired nor been ended by a leave) |

## 7. Denial behaviour

Every denial is **visible but blocked**: the operation exists and is
refused with an error the caller can read. Two things are hidden
instead: actions, which are absent from the listing when unavailable,
and the UI on a playtest server, which is not found there (404), since
nothing on the playtester's server is meant for anyone else.

| Denial | Behaviour |
|---|---|
| Omniscient view asked by a `player` or `playtester` | Error `view_forbidden`, naming the reason (`ARCHGM_PLAYER_ONLY` is set, or the server lacks `--author`, or it is a playtest server); exit status 1; nothing else changes |
| An author operation (save download, a game from a save or a document) on a server without `--author` | Error `author_only`; nothing else changes |
| Under `ARCHGM_PLAYER_ONLY`: an author command, a headless command other than `version` (`validate`, `schema`, `catalog` for either audience, `replay`, `bench`, `serve`), or `--server` | Error `forbidden_for_player`; exit status 1. The playtester reads the player reference through its skill, generated ahead of time; it never runs `catalog` |
| An action not in the current listing (unavailable in the scenario, in the game state, or unknown) | Error `action_unavailable`; not logged; unavailable actions are hidden from the listing, with one "more options locked" flag |
| A second action on the same box, or a second alert action on the same rule, in the same tick | Error `already_pending`; not logged; the first one stands |
| A request body or file over its size cap, or a JSON body with unknown fields or data after the document | Error `too_large` or `invalid_request`; nothing changes |
| A speed other than x1 while an alert is firing and unacknowledged | Error `speed_held`, listing the alerts holding the speed; the speed stays at x1 |
| A speed off the ladder (including 0) | Error `invalid_speed` |
| `act`, an alert action or a speed change on a game nobody has joined | Error `not_joined`; reads are still answered |
| `join` on a game that has a player | Error `already_joined` |
| Anything that changes a game that has ended | Error `game_ended`, with the result |
| A game beyond the playtest server's budget, or a game deletion on it | Error `playtest_limit` |
| A request from a foreign web page (wrong `Host` or `Origin`) | Error `forbidden_origin`; nothing else changes |
| The UI opened at an address the server does not accept | Its page and files load (public, read-only); every API request is refused `forbidden_origin`, so the UI shows its Wrong address page and can do nothing |
| Another web page framing the UI | The browser refuses to show it (`frame-ancestors 'none'`, `X-Frame-Options: DENY`) |
| A stream opened with a lease id that is not the game's current lease | Error `no_such_lease`; no stream; the game is unchanged |
| The UI on a playtest server | Not found (404): the UI is hidden there, not refused |
| The playtester reading outside its sandbox | Refused by its Claude Code settings; the launcher's summary notes any refusal seen in the session |

Denials are not logged beyond the command's own output; there is no
lockout.

**In the UI,** the same rule holds on screen:

- **Unavailable actions are absent**, with the one inert "more options
  locked" entry when the listing says more exist.
- **Every other refusal is shown in words** near what caused it, from
  its code; the UI never retries a refused operation by itself.
- **Held speeds are shown as held**, naming the alerts holding them,
  and cannot be chosen; this mirrors `speed_held` before it is sent.
- **A game another client plays opens read-only:** the operations that
  change it (speed, actions, alert actions, leave, delete) are absent,
  with a banner saying the game is played elsewhere. Reads are complete.
- **An ended game is read-only:** the result and the final screen.

## 8. Elevation, delegation, and non-human actors

- **Non-human actors:** the `playtester` (above) and the game master,
  which acts as `author`. The validator is a tool the author runs, not an
  actor.
- **No elevation:** a `playtester` has no path to `author`: its server
  runs in playtest mode, its client refuses author and headless commands
  and any other server, and its settings deny reading outside its
  sandbox.
- **The honest-agent limit:** the playtest server keeps its saves, which
  embed the scenario and its events, in a data directory on the same
  machine, outside the sandbox. The playtester's settings deny reading
  it; an agent that ignored its permissions could. Accepted for v0.2.

## 9. Audited and step-up operations

None. Every game action is recorded in the save's action log as part of
the game, not as an audit trail. The server's live log of joins, leaves
and speed changes is a playtest record, not an audit trail.

## 10. Out of scope

Accounts, login, observers over a network (watching is local only),
publishing scenarios to a website, an online game master: the online
stage after v1.0. The omniscient view is not offered in the UI, even to
an author: an author reads it through the command line, as in v0.1. The
server binds to the loopback address and is not meant to be exposed; it
refuses API requests whose `Host` or `Origin` is not its own public
address (or `localhost` with its port), so that another web page in the
player's browser cannot drive it or read it, and its UI pages forbid
being framed by another page. Only the UI's own files, public and
read-only, are served at any address. Run from
the game image, it binds the container's interface
and is published on the host's loopback only, with the same checks;
the image starts without `--author`, so the actors and their rights are
the same as on the host.

## 11. Known gaps

- A person at the machine can read any scenario file or save and so
  learn its events; v0.2 does not protect against a human player
  spoiling their own game. Whether scenarios given to students as files
  need a separate game-only distribution is undecided, at the latest for
  v1.0.
- The playtester's blindness rests on its server, its instructions and
  its settings, not on cryptography.
- With no accounts, any local process can join a game that has no player,
  or leave one that has: "one player per game" holds between cooperating
  clients only. The lease does not change this: its id is an identifier,
  and a client that ignores the UI's read-only watching can still act on
  a game another client plays.
