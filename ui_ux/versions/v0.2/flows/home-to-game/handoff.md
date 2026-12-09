# Home to game: handoff

From opening the UI to a game: pick a scenario, read its briefing and
start; or resume, watch, review or delete a game from the list. The
reasoning is in [intent.md](intent.md). Screens:
[home](../../screens/home/handoff.md),
[briefing](../../screens/briefing/handoff.md),
[game](../../screens/game/handoff.md),
[result](../../screens/result/handoff.md).

## Flow

```mermaid
flowchart TD
  open([Open the UI at /]) --> home[home]
  home -->|Read the briefing| briefing[briefing]
  briefing -->|Back| home
  briefing -->|Start the game: create| createok{create accepted?}
  createok -->|refused| briefing
  createok -->|"invalid_params scenario, or internal_error: re-read the listing, gone"| notfound[briefing, Scenario not found] --> home
  createok -->|yes: join with a lease| startok{join accepted?}
  startok -->|yes| game[game, playing at x1]
  startok -->|refused| del[delete the new game] --> briefing
  startok -->|already_joined: the game is theirs, kept| briefing
  startok -->|no answer, or delete failed| briefing
  home -->|Resume: join with a lease| resume{join accepted?}
  resume -->|yes| game
  resume -->|already_joined| home
  resume -->|game not found| home
  resume -->|game_ended| result[result]
  home -->|Return to the game, this tab's lease| game
  home -->|Watch| watch[game, watching]
  home -->|Review| result
  home -->|Delete, confirmed| home
  game -->|Leave game| home
  result -->|Back to games| home
  other([Open a path that matches no route]) --> pnf[Page not found]
  pnf -->|Back to games| home
```

## Opening the UI

- **One entry.** The UI opens at `/`, on home. There is no separate
  first-run page: home draws the games section when the server has
  games and leaves it out when it has none, so a first visit lands on
  the scenarios.
- **Deep links.** Every route survives a reload and can be opened
  directly (the server answers any non-asset path with the UI's page):
  `/scenarios/{id}` opens that briefing, `/games/{id}` the game screen,
  `/games/{id}/result` the result.
- **Page not found.** Any other path (`/foo`, `/games`, `/games/{id}/x`)
  matches no route; the server still answers it with the UI's page,
  which shows Page not found and reads nothing from the server. The
  page is built as Wrong address is (`flows/connection`, Refusals in
  Words: forbidden_origin): a `.layout-page` column with no top bar, an
  `h1` "Page not found", a `p.ink-2` "There is no page at this address
  in arch_gm.", and `a.btn.btn-primary` "Back to games" → `/`. The
  document title is "Page not found · arch_gm". After an in-app move
  (the browser's Back or Forward), focus goes to the `h1`
  (`tabindex="-1"`), as on home; on a first load, the browser's default.
- **No server, no UI.** The UI's files come from the same server; if it
  cannot be reached at all, the browser shows its own error. Once the
  UI is loaded, a server that stops answering is the connection flow's
  Server unreachable state.

## Starting a Game

1. **Choose.** On home, "Read the briefing" on a scenario row opens
   `/scenarios/{id}`.
2. **Read.** The briefing page shows the scenario's title, dates,
   briefing and objectives. Back returns to home; nothing was
   created.
3. **Start.** "Start the game" creates the game, joins it with a lease
   and keeps the lease for the tab's session, then opens `/games/{id}`,
   where the clock runs at x1. The briefing screen's
   [Starting a Game](../../screens/briefing/handoff.md#starting-a-game)
   gives the requests and every failure's words.

- **Nothing left behind.** A refused join is followed by deleting the
  game just created, unless the refusal is `already_joined` (another
  client joined it first, and it is theirs to play; the message says it
  can be watched from the games list); only a server that stops
  answering between the two requests leaves a game of the player's, and
  the message says it waits in the games list.

## From the Games List

- **Resume.** A waiting game: `POST /v1/games/{id}/join {lease: true}`;
  on success the tab keeps the lease and opens `/games/{id}`, playing,
  at x1.
- **Return to the game.** A game being played whose lease this tab
  still holds (proposed): opens `/games/{id}`, whose stream reopens with
  the lease; no join is sent.
- **Watch.** A game being played by another client: opens `/games/{id}`
  without a lease; the game screen shows it read-only, in its Watching
  state. Joining it later, once its player leaves, is the
  [leave-and-watch flow](../leave-and-watch/handoff.md)'s.
- **Review.** An ended game: opens `/games/{id}/result`. From there,
  "See the final game screen" opens `/games/{id}` read-only (the
  [game-end flow](../game-end/handoff.md)).
- **Delete.** A waiting or ended game: the delete dialog, Cancel
  focused; Delete checks the game is still not being played, then sends
  `DELETE /v1/games/{id}`; the row goes and home says so. Never offered
  on a game being played.
- **Back to home.** From a game the tab plays, "Leave game" (or any
  in-app move away) sends leave first, then home
  ([leave-and-watch flow](../leave-and-watch/handoff.md)); from a
  watched game or a result, home opens directly.

## Refusals and an Unreachable Server

- **Words.** Every refusal in this flow is shown next to the control
  that caused it, worded from its code per the connection flow's
  [Refusals in Words](../connection/handoff.md#refusals-in-words); an
  unknown code shows the server's own message. Nothing is retried by
  itself.
- **Resume, someone joined first.** `already_joined`: the row error
  shows and home reads the games again at once; the row now offers
  Watch.
- **A game gone.** A game not found, on Resume or Delete: home reads
  the games again; the row disappears and the games message says the
  game is no longer on this server. On a deep link (`/games/{id}`,
  `/games/{id}/result`), the screen's own Game not found state, with
  "Back to games".
- **Ended while away.** `game_ended` on Resume: not an error; the
  result opens.
- **A scenario gone.** A briefing whose scenario is no longer listed:
  the briefing's Scenario not found state, with "Back to games".
- **A scenario gone or broken on start.** Creating the game is refused
  with `invalid_params` (`path` `scenario`) or `internal_error`: the
  start error says so, and the briefing re-reads the scenarios listing
  (`screens/briefing`, Starting a Game: Create refused).
- **Server unreachable.** On home, briefing and result: the connection
  flow's banner; what was shown stays; Resume, Delete and Start the game
  are unavailable and say why when activated. When the server answers
  again, the page reads its data at once.

## Routing Rules

- **Opening `/`.** Always home. Games section when the games listing
  has at least one game; scenarios only otherwise.
- **Read the briefing.** `/scenarios/{id}`.
- **Back from the briefing.** `/`.
- **Start accepted.** Create and join both succeed: `/games/{id}` as the
  player, at x1.
- **Start refused or left behind.** Stay on `/scenarios/{id}` with the
  start error; the button is usable again.
- **Resume accepted.** `/games/{id}` as the player.
- **Resume, already joined.** Stay on `/`; row error; list read again.
- **Resume, game ended.** `/games/{id}/result`.
- **Resume or Delete, game not found.** Stay on `/`; list read again;
  the games message names the game.
- **Return to the game.** `/games/{id}` as the player, with the tab's
  lease (proposed).
- **Watch.** `/games/{id}` read-only.
- **Review.** `/games/{id}/result`.
- **Delete confirmed.** Stay on `/`; the row is removed.
- **Delete, now being played.** Stay in the dialog; nothing is sent;
  the dialog says the game cannot be deleted.
- **Leave game.** `/` after the leave (leave-and-watch flow).
- **Any other path.** Page not found; nothing is read.
- **Back to games.** From the result, a not-found state, or Page not
  found: `/`.
