# Leave and watch: handoff

How a tab knows it plays a game, how it leaves it, what closing the tab
does, and how a game played elsewhere is watched and then joined. The
screens are `screens/game` and `screens/home`. Why it is shaped this
way: [intent.md](intent.md).

The API: `POST /v1/games/{id}/join` with `{"lease": true}`, answered
with a `lease` id; `POST /v1/games/{id}/leave`; the stream
`GET /v1/games/{id}/stream`, holding the lease when opened with
`?lease=<id>`; the state's `status` (`stopped`, `running`, `ended`).

## Flow

```mermaid
flowchart TD
  O[open /games/id] --> S{read state}
  S -->|not found| NF[screens/game: Game not found]
  S -->|ended| EN[flows/game-end]
  S --> L{lease for this game in sessionStorage?}
  L -->|yes| ST[open stream with lease]
  ST -->|accepted| PL[screens/game: Playing]
  ST -->|no_such_lease| DL[forget the lease] --> R{status}
  L -->|no| R
  R -->|running| W[screens/game: Watching]
  R -->|stopped, lease was forgotten| GL[screens/game: Game left]
  R -->|stopped, no lease| WA[screens/game: Waiting for its player]
  PL -->|Leave game or in-app navigation| LV[POST leave] --> H[screens/home]
  PL -->|tab closed| X[lease expires 30 s later; game runs on meanwhile]
  PL -->|reload| O
  W -->|its player leaves| WA
  WA -->|Join game| J[POST join with lease] -->|accepted| PL
  GL -->|Join again| J
  J -->|already_joined| W
```

## Joining With a Lease

The one join step, used by the briefing's start, home's resume, and
this flow's Join game and Join again.

- **Request.** `POST /v1/games/{id}/join` with `{"lease": true}`; the
  button that sent it has `aria-busy="true"` until the answer.
- **Accepted.** The answer's `lease` id is stored in `sessionStorage`
  under `archgm.lease.<game id>`, then the game screen opens (or, when
  already on it, opens its stream with the lease, per `flows/connection`,
  Connecting). The game runs at x1; the reason line reads "Game resumed
  at x1."
- **Refused.** The refusal shows next to the button that sent it,
  worded from `flows/connection` (Refusals in Words); nothing is stored.
- **Within 30 seconds.** The server starts the lease's 30 seconds at the
  join, so the stream is opened at once after it; nothing else is
  awaited in between.

## The Lease in This Tab

- **Key.** `sessionStorage` key `archgm.lease.<game id>`, value the
  lease id. It lives for the tab's session: a reload keeps it; closing
  the tab drops it; another tab never sees it.
- **Proof of playing.** A tab plays a game exactly when it holds a
  lease for it that the server accepts on the stream. The games
  listing's `leased` flag is not used to decide.
- **Forgotten.** The key is removed when the tab leaves the game, when
  the server refuses it (`no_such_lease`), and when the game ends.
- **Duplicated tab.** (proposed) A browser's "duplicate tab" copies the
  session's storage, so both tabs hold the lease and both play; nothing
  prevents it. Accepted for v0.2.

## Opening a Game

- **Read first.** The game screen reads the state before anything
  else. A missing game shows Game not found; an ended game goes to
  `flows/game-end`.
- **With a lease.** The stream is opened with `?lease=<id>`. Accepted:
  Playing. Refused `no_such_lease`: the key is removed and the status
  decides, as without a lease, except that a `stopped` game shows Game
  left (this tab was playing it and did not leave).
- **Without a lease.** Status `running`: Watching. Status `stopped`:
  Waiting for its player.
- **Reload.** A reload is an opening like any other: with the lease
  still stored and accepted, the tab keeps playing, at the speed the
  game has; alerts already firing appear steady, without attention.

## Leaving

- **Leave game.** The top bar's "Leave game" sends `POST leave` at once,
  without confirmation, with `aria-busy="true"` on the button. Whatever
  the answer (accepted, a refusal, or no answer), the lease key is
  removed and the app goes to `/` (`screens/home`); a refusal of
  `game_ended` goes to the result instead (`flows/game-end`).
- **No answer.** (proposed) When the server does not answer within 3
  seconds, the app goes to `/` anyway: the lease expires 30 seconds
  after this tab's stream closes, which leaves the game all the same.
- **In-app navigation.** Any move inside the app away from a game this
  tab plays sends the same leave first, then completes the move: the
  product mark, the browser's Back or Forward between the app's routes,
  and any in-app link. The move waits for the leave's answer, at most
  the same 3 seconds.
- **Not on unload.** Nothing is sent when the page unloads (reload,
  closing the tab, typing another address): a reload cannot be told
  from a close, and a reload must keep playing. No "leave this page?"
  prompt either.
- **Watching tabs.** A tab that does not play the game sends nothing
  when it navigates away.

## Closing the Tab

- **The lease expires.** When the tab closes, its stream closes; 30
  seconds of real time later, if no stream holding the lease has
  reopened, the server leaves the game exactly as a leave would.
- **The game runs on meanwhile.** For those 30 seconds the game runs at
  its speed: about three and a half game days at x10,000. The drop to x1
  on a firing alert still applies. Nothing in the UI changes the speed
  when a stream closes.
- **On home meanwhile.** The games list shows the game as being played
  until the lease expires, with the hint that a closed tab frees it
  within 30 seconds (`screens/home`).

## Watching

- **Read-only.** The game screen in its Watching mode
  (`screens/game`, Controls by Mode: Watching): every control that
  changes the game is absent, and the Watching banner says the game is
  played elsewhere. Every read is complete: map, gauges, history,
  costs, customers, rules, the alert log, notices.
- **Stream.** Opened without a lease. A watcher's stream and reads are
  the same as a player's (`flows/connection`).
- **Opened from.** Home's "Watch" on a game being played, or any
  `/games/{id}` address for a running game this tab holds no lease for.

## Joining a Watched Game

- **Its player leaves.** A `speed` message with status `stopped` (or a
  re-read status `stopped`) turns Watching into Waiting for its player,
  with the banner text "Its player left. The clock is stopped; you can
  join the game and play it from here." and "Join game". The dots stop.
- **Join game.** Runs [Joining With a Lease](#joining-with-a-lease); on
  acceptance the watching stream is closed and the stream is reopened
  with the lease (`flows/connection`, Connecting). The banner goes; the
  controls appear.
- **Someone else first.** A refusal `already_joined` shows in the
  banner ("Someone else joined this game first. You are watching it.")
  and the screen returns to Watching.

## No Taking Over

- **No join while played.** While another client plays the game, the
  UI offers no join, no leave and no other way to take it. The lease id
  is not a credential and the server would accept a leave; the UI
  still never sends one for a game it does not play.

## Routing Rules

- **Leave game.** Sends leave, forgets the lease, goes to `/`.
- **In-app navigation while playing.** Sends leave, forgets the lease,
  then completes the navigation.
- **Leave refused game_ended.** Goes to `/games/{id}/result`.
- **Reload while playing.** Reopens `/games/{id}` and keeps playing.
- **Tab closed while playing.** Nothing is sent; the server leaves the
  game 30 seconds later.
- **Open a running game without a lease.** Watching.
- **Open a stopped game without a lease.** Waiting for its player.
- **Lease refused on opening.** Forget it; Game left when stopped,
  Watching when another client now plays it.
- **Watched game's player leaves.** Waiting for its player, with Join
  game.
- **Join game or Join again accepted.** Playing, on the same screen.
- **Join refused already_joined.** Watching, with the refusal in the
  banner.
- **Watched game ends.** `flows/game-end`.
