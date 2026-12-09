# Home: handoff

Route `/`. One page (`.layout-page`): the games on this server first,
when there are any, then the scenarios. The reasoning is in
[intent.md](intent.md); the flows through it are
[flows/home-to-game](../../flows/home-to-game/handoff.md) and
[flows/game-end](../../flows/game-end/handoff.md).

## Layout Tree

```
div  banner slot                              (Server unreachable only: the connection flow's banner;
                                               full page width, before main; role=region,
                                               aria-label "Connection"; present only with a banner)
main.layout-page                              (route /)
  header.stack
    h1.page-title  "arch_gm"                  (tabindex -1)
    p.ink-2  tagline
  section.stack-lg  games                     (absent when the server has no game, unless the games message holds a message)
    h2.caps.ink-3  "Games"
    p  games-message                          (role=status, polite; one line: the kept message, then Refresh failed's
                                               sentence, then a .visually-hidden span with a row error's words;
                                               empty unless a message is shown)
    table.data-table  games-table
      thead  Scenario | Game | Status | Game time | Actions (visually hidden)   (.term: game status, game time;
                                               Game time in th.num, over its figures)
      tbody
        tr  game-row                          (one per game, in the games order)
          td  scenario title
          td.data.nowrap  game id
          td  .stack: status chip, status line (p.ink-2.text-sm)
          td.num.nowrap  game time
          td  .stack: .cluster of row actions, row error (.field-error, when refused or unreachable)
  section.stack-lg  scenarios
    h2.caps.ink-3  "Scenarios"                (.term: scenario)
    p.ink-2  first-game sentence              (only when the server has no game)
    ul.stack  scenario-list
      li > article.panel  scenario-row        (one per scenario, in the listing's order)
        h3.section-title  title
        p.ink-2  dates                        (in .data)
        p.line-clamp-3.pre-line  briefing's first lines
        a.btn  "Read the briefing"            (href /scenarios/{id})
dialog.dialog  delete-dialog                  (modal; one at a time)
  .dialog-head  title
  .dialog-body  body, dialog error (.field-error)
  .dialog-foot  Cancel (.btn), Delete (.btn.btn-danger)
```

- **Page title.** The document title is "arch_gm" while home is shown.
- **One column.** Everything sits in `.layout-page`, at most `--page-w`
  wide, centred; sections are separated by the column's own gap. Nothing
  on home is fixed or sticky: the page scrolls as a whole.
- **No game, no section.** When the games listing is empty, the games
  section is not rendered at all (no heading, no empty table); the
  scenarios section comes first, with its first-game sentence.
- **Last game gone.** When the listing empties while the games message
  holds a message (the last game deleted, or found gone), the section
  stays with its heading and message only, no table, so the message is
  read and announced; the first-game sentence shows as with no game.
  With no game, a failed refresh shows the section the same way,
  heading and Refresh failed's sentence only. The section goes when
  the games message is empty.

## Components and Content

### Header

- **Product name.** `h1.page-title` "arch_gm".
- **Tagline.** `p.ink-2` "A teaching game about service architecture
  and SRE: run a service, keep its customers, watch the money."

### Games

- **Games heading.** `h2.caps.ink-3` "Games".
- **Games message.** A `p` with `role="status"` under the heading,
  empty by default. It carries the messages that outlive a row: a
  deletion ("Game first-server-2 deleted."), and a game that vanished
  from the list after a refusal ("Game first-server-2 is no longer on
  this server."). It clears on the next action the player takes on
  home (Resume, Delete, either section's Try again; the banner's Retry
  now is the connection's and does not count); a refresh does not
  clear these two (Refresh failed, under
  States, has its own clearing). Leaving home clears it: home always
  opens with the games message empty. Text in `--text-sm`,
  `--color-ink-2`.
- **Nothing left to act on.** With no game left, home may have none of
  the actions that clear a kept message (no row, and no Try again
  unless a listing failed to load), so the message stays until home
  is left: it is still true, and it is one line under the heading. No
  dismiss control and no time-out: a dismiss button would be the
  section's only control, there for a line that harms nothing, and a
  time-out takes the message from a slow reader.
- **Kept message and Refresh failed.** Both can show at once, on the
  games message's one line: the kept message first, then Refresh
  failed's sentence, a space between ("Game first-server-2 deleted.
  Could not refresh the games; the list may be out of date."). Each
  part clears by its own rule: the player's next action on home clears
  the kept message and leaves Refresh failed's sentence; the next good
  refresh clears Refresh failed's sentence and leaves the kept message.
  A new kept message replaces the one shown.
- **Row error in the region.** Every row error's words (a refusal, or
  "The server cannot be reached right now." under Server unreachable)
  go in a `.visually-hidden` span at the end of the games message,
  after the visible parts, so a screen reader hears what the row
  shows. The span clears with the row error it repeats: on the
  player's next action on home, when a refresh removes its row, or,
  for the unreachable words, when the server answers again.
- **What is announced.** A `role="status"` region is atomic: each
  change to any part reads the whole line again, what remains of it.
  So a failed refresh re-reads the kept message (and a row error)
  with its sentence, and the next good refresh re-reads them alone; a
  refresh that keeps failing and recovering re-reads them at each
  change. Accepted: the line is short, a failing refresh is rare, and
  splitting the region would let the two parts be announced out of
  order.
- **Column heads.** `th` "Scenario", "Game", "Status", "Game time", and
  an "Actions" head that is `.visually-hidden`. "Status" is marked as a
  `.term` (game status) and "Game time" as a `.term` (game time).
- **Scenario cell.** The scenario's title from the games listing
  (`scenario.title`), in `--color-ink-1`.
- **Game cell.** The game id (`first-server-2`) in `.data`, on one line
  (`.nowrap`): it never breaks at its hyphen.
- **Status cell.** A status chip (`.chip`), then a status line in
  `.ink-2` at `--text-sm` (`p.ink-2.text-sm`). The chip keeps its own
  width in the cell's `.stack`. Chips, by status:
  - `stopped`: `.chip-neutral` "○ Waiting for its player"
  - `running`: `.chip-info` "● Being played"
  - `ended`, outcome `won`: `.chip-ok` "● Ended · won"
  - `ended`, outcome `lost`: `.chip-crit` "◆ Ended · lost"
- **Status line.** One sentence under the chip:
  - waiting: "The clock is stopped. It resumes at x1."
  - being played, `leased: true`, and this tab does not hold the lease:
    "Being played in a browser. A closed tab frees it within 30
    seconds."
  - being played, `leased: true`, and this tab holds the lease
    (proposed): "Being played from this tab. Unless you return, it is
    left within 30 seconds."
  - being played, `leased: false`: "Being played from the command line
    or by an agent."
  - ended: the outcome's reason, worded as in the result screen's
    [Outcome Wording](../result/handoff.md#outcome-wording), short form.
- **Game time cell.** The game time the game has reached (`time`), as
  "Wed 2027-01-20 14:32 UTC" (game screen Formats: Minute instant): weekday, date, hours and minutes, in
  `.data`, on one line (`.nowrap`). A game never joined shows its start ("Mon 2027-01-04 00:00
  UTC"); an ended game, the instant it ended.
- **Row actions.** A `.cluster` of `.btn.btn-sm` controls; at most two
  per row: the row's one main action, then Delete where it applies.

  | Game | Main action | Delete |
  |---|---|---|
  | waiting | `button` "Resume" | yes |
  | being played, this tab holds its lease (proposed) | `a` "Return to the game" → `/games/{id}` | no |
  | being played, otherwise | `a` "Watch" → `/games/{id}` | no |
  | ended | `a` "Review" → `/games/{id}/result` | yes |

  - **Links and buttons.** Watch, Review and Return to the game are
    links styled `.btn.btn-sm`, so they open in a new tab like any link;
    Resume and Delete are buttons, since they send a request.
  - **Accessible names.** Each action's accessible name adds the game
    id: "Resume first-server-2", "Watch first-server-2", "Review
    first-server-2", "Delete first-server-2" (`aria-label`), since the
    visible words repeat on every row.
  - **Delete.** `.btn.btn-sm.btn-danger` "Delete". Never rendered on a
    game being played, whoever plays it.
- **Row error.** When an action on a row is refused, or activated while
  the server cannot be reached, a `.field-error` under the row's
  actions, in the same cell, with the refusal's words (see
  [Refused](#states)) or "The server cannot be reached right now."
  (Server unreachable, under States). It stays until the player's next
  action on home or until a refresh removes the row; the unreachable
  one also goes when the server answers again.
- **Games order.** Being played first, then waiting, then ended; within
  each group, the newest game first, by the listing's `created` (the
  real time the game was created), latest first, then by game id.

### Scenarios

- **Scenarios heading.** `h2.caps.ink-3` "Scenarios", the word marked as
  a `.term` (scenario).
- **First-game sentence.** Only when the server has no game: `p.ink-2`
  "Pick a scenario and read its briefing. Your game starts when you
  start it, and you can leave and resume it later."
- **Scenario row.** An `article.panel` per scenario, in the listing's
  order:
  - **Title.** `h3.section-title`, the scenario's `title`.
  - **Dates.** `p.ink-2` holding the dates in `.data`: "Mon 2027-01-04
    → Mon 2027-02-15" (weekday and date of `start` and `end`, UTC). The
    arrow is `aria-hidden`, followed by a `.visually-hidden` " to ".
    No company name: a scenario has none, and its briefing names the
    company.
  - **Opening.** The briefing's first lines: its text as plain text in a
    `p.line-clamp-3.pre-line`, in `--color-ink-1`, which shows the first three
    lines and cuts the rest (the briefing is plain text; see the
    briefing screen's
    [Briefing Text](../briefing/handoff.md#briefing-text)). Its
    paragraphs are read as there (Paragraphs); each paragraph break
    becomes one line break, so a short first paragraph is followed by
    the start of the next on a line of its own. The whole text is one
    action away, on the briefing page.
  - **Read the briefing.** `a.btn` "Read the briefing" → `/scenarios/{id}`,
    accessible name "Read the briefing: Ten customers, one server".

### Delete Dialog

- **Delete dialog.** A `.dialog` (modal), opened by a row's Delete:
  - **Title.** `.dialog-head` "Delete game first-server-2?"
  - **Body.** "Its save is deleted. This cannot be undone."
  - **Buttons.** `.dialog-foot`: `.btn` "Cancel", then
    `.btn.btn-danger` "Delete".
  - **Sending.** Delete takes `aria-busy="true"` while the request runs;
    Cancel stays usable but does not undo a sent request.
  - **Still deletable check.** Before sending `DELETE /v1/games/{id}`,
    the UI reads the games listing (`GET /v1/games`), the one read that
    tells a waiting game from one being played (the game's state has
    no waiting status). If the game's entry is `running`, nothing is
    sent and the dialog says "first-server-2 is now being played. A
    game being played cannot be deleted." in its `.field-error`, with
    Delete `aria-disabled`. If the game is not in the listing, it is
    Game gone (below). The server itself deletes a game being played,
    so this read is what keeps the UI from offering it.
  - **Deleted.** On success the dialog closes, the row goes, and the
    games message says "Game first-server-2 deleted."
  - **Refused.** A refusal shows in the dialog's `.field-error`, from its
    code, worded per the connection flow's
    [Refusals in Words](../../flows/connection/handoff.md#refusals-in-words);
    the dialog stays open and the UI does not resend.
  - **Game gone.** A game missing from the check's listing, or a
    refusal for a game not found, is the exception:
    there is nothing left to delete, so the dialog closes and home's
    Refused: Game gone applies (the list is read again, the row goes,
    the games message says so); focus goes as when a focused row
    disappears.

## What Home Reads

- **Games listing.** `GET /v1/games` on entering home, then every 5
  seconds while the page is visible (`document.visibilityState` is
  "visible"), and at once when it becomes visible again. No reading
  while hidden. The delete dialog's Still deletable check reads it
  too.
- **Scenarios listing.** `GET /v1/scenarios` once on entering home, and
  on its section's Try again. It is not refreshed on the 5-second cycle.
- **Objectives for ended games.** An ended game's reason names an
  objective by its index; the words come from that game's own state
  (`GET /v1/games/{id}`), read once per ended game whose reason names
  an objective and kept for the page's life, since an ended game never
  changes. Until it is read, or when the read fails, the short form
  goes without the objective's words ("Objective 2 failed."). The
  scenarios listing is never used for it.
- **This tab's lease.** The lease the tab holds, kept for the tab's
  session (the leave-and-watch flow says where), decides between
  "Return to the game" and "Watch".
- **Refresh keeps the page still.** A refresh replaces rows in place by
  game id: it never clears the table, never moves the page's scroll,
  and keeps focus on the same game's control (see
  [Focus and Keyboard](#focus-and-keyboard)).

## Focus and Keyboard

- **On entering.** After an in-app move to home, focus goes to the `h1`
  (`tabindex="-1"`), so the page change is announced. On a first load,
  the browser's default.
- **Tab order.** Header, the games table's two column-head terms, its
  row actions row by row (main action, then Delete), then the
  "Scenarios" term and each scenario's Read the briefing. The
  table's rows and cells are not tab stops; only their controls are.
- **Focus across a refresh.** When a refresh changes a focused row's
  main action (Resume becomes Watch), focus moves to the new action in
  the same row. When the focused row disappears, focus goes to the next
  row's main action, else the previous row's, else the "Games" heading
  (`tabindex="-1"`), else the "Scenarios" heading (`tabindex="-1"`).
- **Resume refused.** Focus stays on the row's main action; the row
  error is announced through the games message's live region as well.
- **Dialog opens.** Focus goes to Cancel.
- **Dialog keys.** Escape is Cancel; Tab cycles between Cancel and
  Delete; the page behind is inert.
- **Dialog closes.** On Cancel or Escape, focus returns to the row's
  Delete. After a deletion, focus goes as when a focused row disappears
  (above).

## Responsive Behavior

- **Compact.** The column keeps `--page-w`: at `bp-min` it fits with
  its padding, so compact is laid out as standard. The games table
  keeps its five columns; the scenario title and the status line wrap
  inside their cells; the game id and the game time never wrap.
  Scenario rows are unchanged.
- **Standard.** The column is `--page-w` wide, centred. The design
  size.
- **Wide.** As standard: the column stays `--page-w`, centred; the
  extra width is margin.
- **Short.** No change: the page scrolls as a whole.
- **Projection mode.** Set on the game screen and remembered by the
  browser, so it applies here too through the tokens alone (larger
  type, heavier strokes, no tertiary grey). The game id and the game
  time stay on one line; the scenario title and the status line take
  the wrapping. Nothing else changes.

## States

- **Loading:** On first entry, both sections show their frames: the
  "Games" heading and the table head with three `.skeleton` rows, the
  "Scenarios" heading with two `.skeleton` scenario rows. After
  `--skeleton-label-after` without data, each frame adds a `p.loading-line` "Loading…"
  line. If the games listing comes back empty, the games section is
  removed and the first-game sentence appears. A refresh marks nothing.
- **Empty:** Three cases:
  - **No games.** The games section is absent (but for Last game gone,
    above); the scenarios section opens with its first-game sentence.
  - **No scenarios.** The scenarios section shows `.empty-state` "No
    scenarios found. The server lists the scenarios in its scenarios
    folder that load." and under it, in `.ink-2` at `--text-sm`, the
    hint "Authors: put a scenario in the server's scenarios folder
    (`scenarios/` unless the server was started with `--scenarios`) and
    check it with `archgm validate`. A scenario that does not load is
    reported on the server's console." (the folder and the command in
    `.data`).
  - **Neither.** No games section and no first-game sentence: only the
    "No scenarios found" message and its hint.
- **Error:** Each section fails on its own:
  - **Games not loaded.** In the games section, a `.load-error`, "Could
    not load the games." with a `.btn` "Try again".
  - **Scenarios not loaded.** In the scenarios section, a
    `.load-error`, "Could not load the scenarios." with a `.btn` "Try
    again".
  - **Refresh failed.** When a 5-second refresh fails with an answer
    from the server, the list stays as it was, and the games message
    says "Could not refresh the games; the list may be out of date.",
    after any kept message ([Games](#games): Kept message and Refresh
    failed). With no game, the section shows for it ([Layout
    Tree](#layout-tree): Last game gone). The cycle carries on; the
    sentence clears on the next good refresh.
- **Refused:** A refused Resume or Delete shows its words next to the
  control, from the code, per the connection flow's
  [Refusals in Words](../../flows/connection/handoff.md#refusals-in-words)
  (`already_joined`, a game not found, `game_ended`, any other); an
  unknown code shows the server's own message. Then:
  - **Someone joined first.** `already_joined` on Resume: the row error
    shows, and the games listing is read again at once, so the row turns
    to "Being played" with Watch.
  - **Game gone.** A game not found: the listing is read again; the row
    disappears and the games message says "Game first-server-2 is no
    longer on this server."
  - **Ended meanwhile.** `game_ended` on Resume is not shown as an
    error: the UI opens the result (`/games/{id}/result`).
- **Server unreachable:** The connection flow's banner, full width above
  the column, with the address, the next retry and "Retry now". The
  last games and scenarios stay on screen; Resume and Delete are
  `aria-disabled` and, when activated, say "The server cannot be reached
  right now." in the row error. Links stay as they are. The 5-second
  refresh pauses; attempts follow the connection flow's schedule
  ([Reconnecting](../../flows/connection/handoff.md#reconnecting): the
  failed read is the first; then after 1, 2, 4 and 8 seconds, then
  every 10 seconds), each attempt a read of the games listing, and
  "Retry now" runs one at once. When the server answers again, the banner goes, the listing is
  read at once and the refresh resumes.
