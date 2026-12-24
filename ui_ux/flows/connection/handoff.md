# Connection: handoff

> **Changes since v0.5**
> - *Changed:* warnings that fired meanwhile are counted too ([Reconnecting](#reconnecting): Back)
> - *New:* the refusals of buying monitoring ([Refusals in Words](#refusals-in-words): Monitoring not bought; not_monitored)
> - *Changed:* what holds the speed is a critical alert; the rules' limit ([Refusals in Words](#refusals-in-words): speed_held; too_many_rules; invalid_condition; On an action's settings)
> - *Removed:* nothing

How the game screen connects to a game and stays connected: what it
reads on every connection, what it shows when the stream drops, when
the server cannot be reached, and when the game was left without the
player asking. Then how every refusal the UI can meet is worded
([Refusals in Words](#refusals-in-words)), which every screen cites.
The screen is `screens/game`. Why it is shaped this way:
[intent.md](intent.md).

## Flow

```mermaid
flowchart TD
  C[Connecting: open stream, read state and journals] -->|stream accepted, reads answered| OK[screens/game: connected, in its mode]
  OK -->|stream ends or errors| RC[screens/game: Reconnecting]
  RC --> AT[attempt: Connecting]
  AT -->|stream accepted, reads answered| OK
  AT -->|no answer from the server| SU[screens/game: Server unreachable]
  SU -->|next try or Retry now| AT
  AT -->|other error answer| RC
  AT -->|no_such_lease, game not ended| GL[screens/game: Game left]
  AT -->|no_such_lease, state read finds it ended| GE
  AT -->|game not found| NF[screens/game: Game not found]
  AT -->|status ended| GE[flows/game-end]
  OK -->|status stopped while playing| GL
  GL -->|Join again| J[flows/leave-and-watch: Joining With a Lease]
  GL -->|Back to games| H[screens/home]
```

## Connecting

Every connection, the first included, runs the same steps, so nothing
is missed whatever the stream itself resumes.

- **Stream first.** Open `GET /v1/games/{id}/stream`, with
  `?lease=<id>` when the tab holds a lease for the game
  (`flows/leave-and-watch`, The Lease in This Tab). Its messages are
  buffered until the reads below are applied.
- **Read through fetch.** The stream is read with `fetch` and a reader
  of the response body, not `EventSource`, so a refused stream's error
  document (its `code`, such as `no_such_lease`) can be read.
- **Then the reads.** Once the stream is accepted (so every message
  from then on reaches the screen), in parallel: the state (`GET /v1/games/{id}`),
  the alert rules (`GET /alerts`), the actions listing (`GET /actions`),
  and the journals: `GET /notices`, `/alert-log` and `/ledger`. Each
  journal keeps the tick it is complete to: one tick before the latest
  tick the screen received a message for on the last connection where
  that journal's read (first or Try again) succeeded, since that last
  tick may have been only partly received. A journal is read with
  `since` that tick, `since` being inclusive (the entries at or after
  it); without `since` on the first connection, while its read has never
  succeeded, or when that tick is 0 or less. A failed read leaves the
  tick where it was, so the next connection reads the journal from
  before its failure.
- **Apply.** The reads replace the screen's state, rules and listing.
  Each journal's read is the truth from the first tick it covers (the
  tick `since` itself; every tick when it is read without `since`): the rows
  held for those ticks are replaced by the read's entries, in the
  read's order (`n`), so a partly received tick is neither repeated nor
  missed, whether the rows held came from a read or from the stream
  (the stream's `alert` messages, which feed the alert log, carry no
  journal index). The server answers requests between batches of whole
  ticks (v0.1's live loop), so a read never holds part of a tick, and a
  read at tick n holds what ticks before n produced, nothing of tick n
  (an action sent at tick n is stamped n). An open history chart
  re-reads its range (`screens/box-details`, History Chart).
- **Cut-offs.** Each read sets a cut-off that holds for every stream
  message of this connection, buffered or arriving after Apply (the
  stream and the reads travel apart, so a message can come after the
  read that already holds it):
  - **Frames, `speed` and `action`.** Applied when their tick is at or
    after the state's tick; re-applying one at the boundary does no
    harm, since each carries whole values.
  - **`alert`, for its rule.** Applied when its tick is later than that
    rule's `since` as the rules read gave it, compared as ticks (a
    game-time `since` converts at one tick per game second from the
    scenario's start); a rule the read did not list: always. An older
    one would undo a newer state.
  - **Journal messages.** A `notice`, a `ledger` entry, and an `alert`
    as an alert-log row: applied when their tick is later than the last
    tick that journal's read returned, or than `since` when it returned
    none; when the read had no `since` and returned nothing, all are
    applied.
  - **Dropped.** A message that fails its cut-off is dropped. `hello`
    and `end` have no cut-off: they always apply.
- **Connected.** The connection banner goes, the controls are enabled
  per the screen's mode (`screens/game`, Controls by Mode), and data is
  no longer marked not current.
- **A read fails.** A journal or listing that fails while the stream is
  accepted shows its own Error state in its part of the screen, with
  "Try again"; the connection counts as made. A failed journal or rules
  read has no cut-off yet: its stream messages are applied as they come.
  Its Try again runs as the first reads do: from the press, that part's
  messages are buffered while the read is in flight; the read replaces
  as Apply does (the journal from the same `since`), sets the part's
  cut-off, and the buffered messages are then applied or dropped by it.
  A Try again still in flight when the stream drops is abandoned: its
  answer is ignored, and the reconnection reads the part as above.
  While a connection is on its way (Connecting, Reconnecting, Server
  unreachable), a failed part's Try again is `aria-disabled="true"`,
  described by "Connecting…" or "Reconnecting…": a part that failed
  before the connection is read by it anyway, and one that failed in
  its reads waits until the connection is made, once all its reads have
  answered, when Try again is enabled. With
  none to come (Game left, Ended), it reads the
  part once, with no stream to buffer against
  (`screens/game`, A Failed Part's Try Again).
- **Re-reads.** A part read again because a message
  calls for it, wherever the message is named (among others
  [screens/game](../../screens/game/handoff.md#stream-to-screen),
  Stream to Screen: Action message; Listing re-read; State re-read;
  the listing on an action's notices,
  [flows/act-on-a-box](../act-on-a-box/handoff.md); the alert rules,
  [flows/alerts](../alerts/handoff.md)), runs as a Try again does: that part's messages are held while the
  read is in flight, then it replaces as Apply does and sets the
  part's cut-off. Meanwhile the data on screen stays as it is, with no
  mark.
- **Re-reads coalesced.** A message that calls for a
  part while a read of that part is in flight neither restarts nor
  abandons it: once it lands, the part is read once more, however many
  messages called for it meanwhile. So each part has at most one read
  in flight and one waiting, and a read always lands, even at x10,000,
  where `customers_won` comes every game minute. A re-read in flight
  or waiting when the stream drops is abandoned, as a Try again is:
  the reconnection reads the part.

## Stream Drop

- **Detected.** The stream is dropped when its response ends, when it
  errors, or when no message has arrived for 5 seconds of
  real time while the game's status is running (frames come about every
  100 ms then). A stream the server cut because this tab fell behind
  ends like any other.
- **At once.** The Reconnecting banner shows as soon as the drop is
  detected; there is no grace delay.
- **What stays.** The last data stays on screen. Controls that change
  the game become `aria-disabled` with the description "Reconnecting…";
  an open run-until popover or held explanation closes. The dots stop.
- **Not current.** After `--stale-after` without a frame, shown data
  is marked not current (`screens/game`, States: Reconnecting).

## Reconnecting

- **Schedule.** The first attempt runs at once; then after 1, 2, 4 and
  8 seconds; then every 10 seconds, without end. An attempt is the
  [Connecting](#connecting) steps.
- **In the background.** Attempts continue while the tab is hidden;
  a playing tab has 30 seconds to reopen its stream before the server
  leaves the game.
- **Other error answers.** An attempt answered with an error that is
  not listed under [Routing Rules](#routing-rules) (a server error), or
  refused `shutting_down`, counts as failed; the banner stays Reconnecting and the schedule goes
  on.
- **[v0.6 changed]** **Back.** When an attempt's stream is accepted and its reads applied,
  the banners region announces "Connected again." When alerts fired
  while the connection was down, it adds, once: "Alert app-nodata fired
  while the connection was down." (or "2 alerts fired while the
  connection was down."), warnings included. Their strip rows appear steady, without the
  attention animation.

## Server Unreachable

- **When.** An attempt gets no answer from the server at all (a network
  error): the Unreachable banner replaces Reconnecting.
- **Banner.** "Cannot reach the server at 127.0.0.1:8765. Is the game
  server still running? Next try in 8 s." (`screens/game`, Banners:
  Unreachable banner), counting down each second to the next scheduled
  attempt; "Trying again…" during an attempt.
- **Retry now.** Runs an attempt at once; if it fails, the countdown
  restarts at the schedule's current step. While an attempt runs, the
  button has `aria-busy="true"`.
- **Server back.** An attempt answered by the server (accepted or not)
  leaves this state for whatever the answer routes to.

## Game Left

The game was left without this tab's player asking.

- **Causes.** On an attempt, the stream with this tab's lease is
  refused `no_such_lease`: the server restarted (a restart leaves every
  game and forgets every lease), or the connection was down for more
  than 30 seconds and the lease expired. While connected, a `speed`
  message or a read reports status `stopped`: another client left the
  game.
- **What shows.** The lease key is removed; the Game left banner, with
  "Join again" and "Back to games" (`screens/game`, Banners: Game left
  banner); the screen read-only as when waiting for its player; the
  dots still. The state is read once more so the screen shows where the
  game stopped. That read comes first: if it finds the game ended (it
  ended during the outage), the result opens (`flows/game-end`) and the
  Game left banner never shows. If that read fails (refused
  `shutting_down`, or no answer), Game left shows as it is, over the
  last state held.
- **Join again.** `flows/leave-and-watch`, Joining With a Lease.
- **A watching tab.** It holds no lease, so it never shows Game left: a
  stopped status turns it to Waiting for its player
  (`flows/leave-and-watch`, Joining a Watched Game).

## Refusals in Words

Every refusal the UI can meet, by its code: the words shown, and where.
A refusal is a `.field-error` (◆ glyph from the class) next to the
control that caused it, inside a container with `aria-live="polite"`,
and stays until that control is used again. The UI never retries a
refused operation. `{rule}`, `{box}`, `{message}` and the like are
filled from the request or the error document, by interpolation, never
as markup.

- **action_unavailable:** two wordings, by what was
  sent; the actions listing is then re-read, which is a read, not a
  retry:
  - **On a box action.** "This action is not available now." Under the
    action's button in the Box tab (`screens/box-details`).
  - **On an offer's answer.** `accept_offer` or
    `decline_offer` on an offer that is no longer open: "This offer is
    closed: it was answered or it lapsed." Under the offer card's
    buttons, then with the card in Answered offers once the state is
    re-read (`screens/offers`, Open Offers: Answer refused).
- **invalid_params:** by the refusal's `path`:
  - **On the run-until instant.** `path` `until` (an instant at or
    before the game's current time, as the game moved on meanwhile):
    "The game is already past this instant. Choose a later one." Under
    the run-until popover's date and time fields (`flows/control-speed`,
    Run Until).
  - **On the rule id.** `path` `rule` (a malformed id): "The server did
    not accept this rule id: {message}" Under the rule form's Rule id
    (`screens/alert-rules`).
  - **On the scenario.** `path` `scenario` (no scenario with this id
    on the server any more): "This scenario is no longer on the
    server." In the briefing's start error (`screens/briefing`,
    Starting a Game: Create refused).
  - **[v0.6 changed]** **On an action's settings.** Any other `path`: "The server did not
    accept these settings: {message}" Under the action's button or in
    the resize dialog (`screens/box-details`). The box or site chosen for
    monitoring has its own words (Monitoring not bought, below).
- **[v0.6 new]** **Monitoring not bought.** Under the install form's
  summary (`screens/monitoring`, Refused):
  - **[v0.6 new]** **not_sold:** the game does not sell this product:
    "This game does not sell it."
  - **[v0.6 new]** **already_installed:** it is there already: "It
    already runs on this box."; a hardware sensor, "This site already has
    one."
  - **[v0.6 new]** **already_watched:** a box the service watches
    already: "It already watches Service A."
  - **[v0.6 new]** **too_many_installations:** sixteen installed: "16 of
    16 installed: cancel one to add another."
  - **[v0.6 new]** **price_changed:** the price moved since the listing:
    "The price is now $200.00. Nothing was bought."
  - **[v0.6 new]** **A box that cannot run it.** `invalid_params` whose
    `path` is the box chosen: "This box cannot run it."; the site chosen
    for a hardware sensor: "This site cannot have one."
  - **[v0.6 new]** **Too little cash.** (proposed) "Not enough cash: it
    costs $180.00.", only if the server refuses such a purchase. A
    hardware order is never refused for cash: it is booked, and the
    game's cash checks follow.
- **[v0.6 new]** **not_monitored:** "Nothing monitors this figure any
  more." Under the alert form's Watch, or in its `form-error` on a graph.
- **already_pending:** one wording per kind of
  request sent:
  - **On a box action.** "Another action on {box label} was accepted in
    this same game second. Wait for it to show, then try again if you
    still need to." Under the action's button.
  - **On an alert action.** "Another change to rule {rule} was accepted
    in this same game second. Wait for it to show, then try again if
    you still need to." Under the rule's Acknowledge or Delete
    (`screens/alert-rules`), or in the alert strip's row.
  - **On an offer's answer.** "Another answer to this
    offer was accepted in this same game second. Wait for it to show."
    Under the offer card's buttons (`screens/offers`, Open Offers:
    Answer refused).
- **too_large:** "The request was too large for the server to read."
  Next to the control that sent it (in practice the rule form,
  `screens/alert-rules`).
- **invalid_request:** "The server could not read the request. This is
  a fault in the interface; please report it with this message:
  {message}" Next to the control that sent it.
- **[v0.6 changed]** **speed_held:** no line of its own: the held explanation opens, listing
  the alerts the refusal names (`flows/control-speed`, Held). When the
  refusal names none, under the speed group: "The speed is held at x1
  by a critical alert."
- **invalid_speed:** "The server did not accept this speed: {message}"
  Under the speed group, or inside the run-until popover above its
  buttons (`flows/control-speed`). A run-until instant the server
  refuses is `invalid_params`, above.
- **not_joined:** "Nobody is playing this game now, so it cannot be
  changed." Next to the control; the screen then reads the state and
  shows Game left or Waiting for its player.
- **already_joined:** "Someone else is already playing this game." In
  the game screen's banner, with ". You are watching it." appended
  after a Join game ("Someone else joined this game first. You are
  watching it."); next to Resume on home (`screens/home`). On the
  briefing, after a start, the start error's own words
  (`screens/briefing`, Starting a Game: Joined first by another).
- **game_ended:** "This game has ended." Next to the control, briefly;
  the result then replaces the game screen (`flows/game-end`).
- **forbidden_origin:** "The server refused this page's address. Open
  the game at the address the server printed when it started." The
  whole page: every request would be refused, so the app shows this
  sentence alone, in a `.layout-page` column under an `h1` "Wrong
  address", with no retry. The document title is "Wrong address ·
  arch_gm".
- **no_such_lease:** not shown as a refusal: it routes to
  [Game Left](#game-left) (or, on opening, per `flows/leave-and-watch`,
  Opening a Game).
- **[v0.6 changed]** **invalid_condition:** "The server could not read this condition:
  {message}" Under that level's value, or under Condition for "has no data"
  (`screens/alert-rules`).
  A malformed rule id is `invalid_params`, above.
- **unknown_observable:** "This game does not show {observable}, so a
  rule cannot watch it." Under the rule form's observable.
- **rule_exists:** "A rule called {rule} already exists. Choose another
  id, or delete that rule first." Under the rule form's id field.
- **[v0.6 changed]** **too_many_rules:** "This game already has {limit} rules, the most it
  can hold. Delete one to set another." (`{limit}` the rules endpoint's
  `limit`, 128 from v0.6.) Under the rule form's submit
  button; the form then shows its Limit reached state
  (`screens/alert-rules`).
- **no_such_rule:** "Rule {rule} no longer exists." Next to the rule's
  Acknowledge or Delete; the rules are then re-read.
- **not_firing:** "This alert is no longer firing, or was already
  acknowledged." Next to the Acknowledge that sent it (the rule's, the
  alert strip row's, or the held explanation's); the rules are then
  re-read.
- **Game not found:** the code `no_such_game`, the server's answer to a
  game id it does not know: "There is no game {game id} on this
  server. It may have been deleted." On the game screen as its Game not
  found state; next to the row's action on home (`screens/home`); on
  the result page (`screens/result`).
- **internal_error:** on creating a game, the scenario exists but does
  not load: "This scenario could not be loaded on the server. Its error
  is on the server's console." In the briefing's start error
  (`screens/briefing`, Starting a Game: Create refused). Elsewhere, as
  an unknown code.
- **shutting_down:** the server has begun to shut down and refuses
  every request that reaches a game: "The server is shutting down. Start
  it again, then reload this page." Next to the control that caused it,
  on any screen. A connection attempt refused `shutting_down` is not
  shown as a refusal: it counts as failed, as a server error does
  ([Reconnecting](#reconnecting): Other error answers), since the next
  attempt finds the server gone (Server unreachable) or back.
- **Data larger than the disk:** a resize whose size's
  disk is smaller than the box's data (`disk_too_small`, `path`
  `params.size`), the backstop behind the resize offer's marks: "The data on
  {box label} does not fit on {size}'s {disk} disk. Choose a size with
  a larger disk." (`{disk}` the size's disk, "20 GB", from the specs).
  Under the resize action in the Box tab, after the dialog closes
  (`screens/box-details`, Resize Confirmation: Refused). It is met
  only when the data grew past a size between the listing and the
  send, or when the offer marked nothing ("no data"). The listing is
  re-read as after any refusal.
- **Durability refusals:** worded where they are met,
  each code with the path the spec gives it: `policy_exists` and
  `too_many_policies` in the policy editor
  ([screens/backup-policy](../../screens/backup-policy/handoff.md):
  Field refusal); `box_down`, `no_room`, `restore_running` and
  `hardware_work` in the restore dialog
  ([screens/restore](../../screens/restore/handoff.md): Refused); a
  queued restart or resize failing `restoring` or `encrypted` is the
  notices' ([screens/game](../../screens/game/handoff.md#notice-wording)).
- **Codes the UI never meets:** `view_forbidden` (the omniscient view,
  which the UI never asks for), `author_only` (saves and games from a
  document, which the UI never sends) and `playtest_limit` (a playtest
  server, which does not serve the UI) answer requests the UI does not
  make or a server it is not served by. Should one reach it, it shows
  as an unknown code.
- **Unknown code:** any other code, or an error with no code: "The
  server refused this: {message}" followed by the code in `.data`
  ("(code: {code})"), next to the control that caused it.

## Routing Rules

- **Stream accepted.** The mode the state and the lease give applies
  at once (`flows/leave-and-watch`, Opening a Game); the screen is
  Connected once the connection's reads have answered (Connecting:
  Connected).
- **Stream drop.** Reconnecting, at once.
- **Attempt with no answer.** Server unreachable.
- **Attempt answered with a server error, or refused shutting_down.**
  Stays Reconnecting; the schedule goes on.
- **Attempt refused no_such_lease.** Game left, unless the state read
  that follows finds the game ended: then `flows/game-end`.
- **Attempt finds the game gone.** Game not found; attempts stop.
- **Attempt finds status ended.** `flows/game-end`; attempts stop.
- **Attempt refused forbidden_origin.** The Wrong address page;
  attempts stop.
- **Status stopped while this tab plays.** Game left.
- **Status stopped while watching.** Waiting for its player
  (`flows/leave-and-watch`).
- **Join again.** `flows/leave-and-watch`, Joining With a Lease.
- **Back to games.** `/` (`screens/home`); nothing is sent, since the
  tab no longer plays the game.
