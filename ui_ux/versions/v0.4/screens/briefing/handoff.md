# Briefing: handoff

Route `/scenarios/{id}`: a scenario's briefing and objectives, and the
start of a game. The same content opens in game as `drawer-briefing`, a
non-modal drawer over the map column. The reasoning is in
[intent.md](intent.md); the flow is
[flows/home-to-game](../../flows/home-to-game/handoff.md).

> **Changes since v0.3**
> - *New:* the Sites part, after the Customers part, when the scenario has sites ([The Sites Part](#the-sites-part))
> - *New:* its heading, lead, site list and start place on the page ([Page](#page): Sites heading; Sites lead; Site list; Start place)
> - *Changed:* the drawer's content gains the Sites part ([In-game Drawer](#in-game-drawer): Content)
> - *Changed:* a customer count and an account's renewal are worded as the player character's to keep, a count above the start as one to reach ([Objective Wording](#objective-wording): Customer count; Account renews)
> - *New:* a marketing push's prospects lost at most, before and once the push is announced ([Objective Wording](#objective-wording): Push prospects lost)
> - *Changed:* a push's objective judged over its push ([Objective Wording](#objective-wording): Instant or period)
> - *Changed:* a push named by its segment, an account by the objective's account label, never either's id ([Objective Wording](#objective-wording): Names)
> - *Changed:* the Suppliers drawer among the drawers one at a time ([In-game Drawer](#in-game-drawer): One drawer at a time)
> - *Removed:* nothing

## Layout Tree

```
div  banner slot                              (Server unreachable only: the connection flow's banner;
                                               full page width, before main; role=region,
                                               aria-label "Connection"; present only with a banner)
main.layout-page                              (route /scenarios/{id})
  header.stack
    p.caps.ink-3  "Scenario"                  (.term: scenario)
    h1.page-title  title                      (tabindex -1)
    p.ink-2  dates                            (in .data)
  section.stack  briefing-section
    h2.caps.ink-3  "Briefing"                 (.term: briefing)
    div.prose  briefing-text                  (one p per paragraph)
  section.stack  customers-section            (the Customers part)
    h2.caps.ink-3  "Customers"                (.term: customer)
    p.ink-2  customers lead                   (.term: segment; .term: local time)
    ul.stack  segment-list                    (one li per active segment)
  section.stack  sites-section                (v0.4 new; the Sites part; only when the
                                               scenario has sites)
    h2.caps.ink-3  "Sites"                    (.term: site)
    p.ink-2  sites lead                       (.term: on site)
    ul.stack  site-list                       (one li per site)
      li.stack
        p  site line                          (label, kind; local time in the drawer only)
        dl.facts.data  site-facts             (Travel, Remote hands, Contractor;
                                               .term: remote hands, contractor on the first site's)
    p  start place                            ("You start elsewhere" / "You start at The office")
  section.stack  objectives-section
    h2.caps.ink-3  "Objectives"               (.term: objective)
    ol.stack.list-numbered  objective-list    (numbered from 1, in the scenario's order)
  section.stack-lg  start-section
    p  start sentence
    div.cluster
      button.btn.btn-primary  "Start the game"
      a.btn  "Back"                           (href /)
    p.field-error  start error                (role=alert; only when the start failed)

div.drawer  drawer-briefing                   (in game: inside .layout-game-body, over the map column;
                                               role=dialog, aria-modal=false, aria-labelledby its h2)
  .drawer-head
    h2.section-title  "Briefing"              (.term: briefing; tabindex -1)
    button.btn.btn-quiet.btn-sm  "Close"
  div.stack-lg.drawer-body  drawer-body
    p.ink-2  running note                     (only while the game's status is running)
    div.stack
      h3.section-title  title
      p.ink-2  dates
    div.prose  briefing-text
    h3.caps.ink-3  "Customers"                (.term: customer)
    p.ink-2  customers lead
    ul.stack  segment-list                    (from the game's state)
    h3.caps.ink-3  "Sites"                    (v0.4 new; .term: site; only with sites)
    p.ink-2  sites lead
    ul.stack  site-list                       (from the game's state)
    p  start place                            (from the state's player.started_at)
    h3.caps.ink-3  "Objectives"               (.term: objective)
    ol.stack.list-numbered  objective-list    (an offer's objectives appended)
```

- **Page title.** The document title is "Ten customers, one server · Briefing ·
  arch_gm" (the scenario's title first).
- **No start in game.** The drawer has no start section: the game has
  started. Everything else is the page's content, in the page's order.
- **Drawer place.** `drawer-briefing` is a `.drawer`, anchored in
  `.layout-game-body` at `--z-drawer`: it covers the left part of the
  map column and never the top bar, the banners or the alert strip,
  which stay above it and usable. It is `--drawer-w` wide and scrolls
  on its own; its head stays at the top (`.drawer-head` is sticky).

## Components and Content

### Page

- **Eyebrow.** `p.caps.ink-3` "Scenario", marked as a `.term`
  (scenario).
- **Title.** `h1.page-title`, the scenario's `title` ("Ten customers, one server").
- **Dates.** `p.ink-2` holding "Mon 2027-01-04 → Mon 2027-02-15" in
  `.data` (weekday and date of `start` and `end`, UTC; the arrow
  `aria-hidden`, followed by a `.visually-hidden` " to "). No company
  name: a scenario has none, and its briefing names the company.
- **Briefing heading.** `h2.caps.ink-3` "Briefing", marked as a `.term`.
- **Briefing body.** The scenario's `briefing`, per
  [Briefing Text](#briefing-text).
- **Customers heading.** `h2.caps.ink-3` "Customers",
  marked as a `.term` (customer).
- **Customers lead.** `p.ink-2` "Each segment keeps its
  own local time.", "segment" marked as a `.term` (segment) and "local
  time" as a `.term` (local time).
- **Segment list.** A `ul.stack`, one `li` per active
  segment, each worded per [The Customers Part](#the-customers-part).
- **[v0.4 new]** **Sites heading.** `h2.caps.ink-3` "Sites", marked as
  a `.term` (site). Shown only when the scenario has sites
  ([The Sites Part](#the-sites-part): No sites).
- **[v0.4 new]** **Sites lead.** `p.ink-2` "Where your hardware
  stands. A repair needs someone on site.", "on site" marked as a
  `.term` (on site).
- **[v0.4 new]** **Site list.** A `ul.stack`, one `li` per site, each
  worded per [The Sites Part](#the-sites-part).
- **[v0.4 new]** **Start place.** A `p` after the site list, per
  [The Sites Part](#the-sites-part): Start place.
- **Objectives heading.** `h2.caps.ink-3` "Objectives", marked as a
  `.term` (objective).
- **Objective list.** An `ol.stack.list-numbered`, one `li` per
  objective in the scenario's order, each worded per [Objective
  Wording](#objective-wording), in `--color-ink-1`. The numbers are the
  list's own markers and match the result screen's "Objective 2" and
  the rail's numbered objectives.
- **Start sentence.** `p` "The clock starts at x1 as soon as you start.
  There is no pause: leaving the game stops the clock, and you can
  resume it later from your games."
- **Start button.** `button.btn.btn-primary` "Start the game", the
  page's one primary button. See [Starting a Game](#starting-a-game).
- **Back.** `a.btn` "Back" → `/`. While a start is in progress it is
  `aria-disabled`, so the player cannot leave between the
  create and the join.

### In-game Drawer

- **Opener.** Two openers, both on the game screen (its handoff places
  them): the top bar's title button (the scenario title, `screens/game`,
  Top Bar: Title button), which toggles the drawer and carries
  `aria-expanded` and `aria-controls="drawer-briefing"`; and the "Read
  the briefing" link of the `game_started` notice. There is no separate
  "Briefing" button.
- **Drawer role.** `role="dialog"` with `aria-modal="false"` and
  `aria-labelledby` its heading, as the glossary drawer: non-modal, so
  the map, the rail, the top bar and the alert strip stay usable while
  it is open.
- **Drawer heading.** `h2.section-title` "Briefing", marked as a `.term`.
- **Close.** `button.btn.btn-quiet.btn-sm` "Close", accessible name
  "Close the briefing".
- **Running note.** `p.ink-2` "The game keeps running while you read.",
  shown only while the game's status is running, whether this tab plays
  it or watches it; not while the drawer is loading (the status is not
  known yet).
- **[v0.4 changed]** **Content.** The title (`h3`), the dates, the
  briefing text, then "Customers" (`h3.caps.ink-3`, marked as a
  `.term`) with its lead and the segment list, then, when the game has
  sites, "Sites" (`h3.caps.ink-3`, marked as a `.term`) with its lead,
  the site list and the start place, then "Objectives"
  (`h3.caps.ink-3`, marked as a `.term`) and the objective list,
  exactly as on the page. No objective status: the rail's objectives
  show it. No site's power, parts or attendance: the Site tab shows
  them live.
- **Source.** The briefing of the game's own
  scenario, from the player view's state, which carries the scenario's
  text (see [Briefing Text](#briefing-text)), its active segments (see
  [The Customers Part](#the-customers-part): Source in game) and its
  objectives, those an accepted offer added included, after the
  scenario's own and numbered on from them.
- **Content follows the state.** The segment list and
  the objective list follow the game's state while the drawer is open:
  a segment an offer activates, or an objective an offer adds, appears
  at the end of its list in one step, without motion.
- **[v0.4 changed]** **One drawer at a time.** Opening the glossary
  drawer or the Suppliers drawer (`drawer-suppliers`,
  [screens/suppliers](../suppliers/handoff.md#layout-tree): One drawer
  at a time) closes this one, and opening this one closes either; the
  opener of the one that closed gets no focus.

## Briefing Text

- **Plain text.** The `briefing` is plain text and is shown by
  interpolation only, never parsed as markup (scenario text is
  untrusted, so no `v-html`). Characters such as `*` or `#` show as
  written.
- **Paragraphs.** One or more blank lines separate paragraphs; each
  paragraph is a `p`. A single line break inside a paragraph is a soft
  wrap from the author's editor: it and the spaces around it become one
  space, so the text wraps to its column, the drawer's included.
- **Prose.** The text is a `.prose` block, on the page and in the
  drawer: its paragraph spacing, type, leading and ink are `.prose`'s.
- **Line length.** The text runs at most `--prose-w` wide (`.prose`'s
  measure); in the drawer the narrower drawer bounds it.
- **Source in game.** The game's state: its `title`, `start`, `end`,
  `briefing` and objectives, so a game never depends on
  its scenario file still being there or still loading. The scenarios
  listing is read on the page only.

## The Customers Part

Who the scenario's customers are: its active segments,
each with its kind and its local time. The same part on the page and in
the drawer.

- **Segment line.** An `li` holding the segment's label in
  `span.ink-1`, then a `span.ink-2` with ": ", its kind and its local
  time: "Bakeries: self-serve, local time UTC+01:00", "Accounting
  firms: contract, local time UTC+10:00".
- **Kind words.** `self_serve` reads "self-serve", `contract` reads
  "contract", as the map's segment node names them (in capitals
  there). A kind this version does not know shows as given, in
  `.data`.
- **Offset.** "local time UTC" followed by the segment's UTC offset as
  the server gives it: "+01:00" reads "local time UTC+01:00", "+00:00"
  reads "local time UTC+00:00" (the offset as in the game screen's
  [Formats](../game/handoff.md#formats): Local time). No clock: the
  briefing has no "now".
- **Order.** The order the source gives, which is the scenario's.
- **Active only.** A segment the scenario declares inactive is not
  listed: it exists only once an offer activates it, and listing it
  would announce the offer.
- **Source on the page.** The scenarios listing's entry for this
  scenario: its `segments`, each segment active at the start with
  `id`, `label`, `kind` and `utc_offset`; and its `accounts`, each
  account present at the start with `segment`, `id` and `label`, for
  the objectives that name one.
- **Source in game.** The game's state, whose `segments` are the
  active ones (`id`, `label`, `kind`, `utc_offset`): a segment an offer
  activates joins the list at its end.
- **No segments.** When the source gives no segment, the part (its
  heading, lead and list) is not shown.
- **No figures.** No customer count, price or MRR: the rail shows them
  from the first minute, and the briefing text introduces the company.

## The Sites Part

**[v0.4 new]** Where the scenario's hardware stands, what it costs to get there and
who can act for the player there, and where the player starts. The
same part on the page and in the drawer, after the Customers part.
Every figure is the server's, written as sent.

- **Site line.** A `p` holding the site's label in `span.ink-1`, then
  a `span.ink-2` with ": " and its kind, then in the drawer ", " and
  its local time: on the page "The office: office", "Hive Coworking:
  shared premises"; in the drawer "The office: office, local time
  UTC+01:00".
- **Kind words.** `office` reads "office", `shared` reads "shared
  premises", as the Site tab's kind tag names them (in capitals
  there). A kind this version does not know shows as given, in
  `.data`. The kind is a value: its term is not marked here, and the
  glossary drawer lists it.
- **Offset.** In the drawer only, as the Customers part's Offset:
  "local time UTC" and the site's UTC offset as the server gives it.
  No clock. The page has no offset to show: the listing does not give
  one.
- **Site facts.** On the page and in the drawer, a `dl.facts.data`
  under the line, three rows:
  - **Travel.** "Travel": the site's travel time and cost, "40 min,
    $6.00": the time as a duration in the game screen's style, every
    unit shown once the largest is, as a time left writes it ("40
    min", "2 h 30 min", "2 h 0 min", "1 d 4 h 0 min"), the cost per
    [screens/game](../game/handoff.md#formats) (Formats: Amount).
    From wherever the player is, as the game has one travel time per
    site.
  - **Remote hands.** "Remote hands": "$30.00 per intervention", or
    "None" when its cost is null.
  - **Contractor.** "Contractor": "$120.00 per intervention", or
    "None" when its cost is null.
- **Facts terms.** On the first site's facts only, "Remote hands"
  marked as a `.term` (remote hands) and "Contractor" as a `.term`
  (contractor).
- **Page before a game.** The page shows each site's line (without
  its local time) and its three facts, and where the player starts, so
  a repair's cost is known before the game begins.
- **Order.** The order the source gives, which is the scenario's.
- **Start place.** A `p` after the list: "You start elsewhere." when
  the player starts on no site; "You start at The office." (the
  site's label in `span.ink-1`) when the player starts on one.
- **Source on the page.** The scenarios listing's entry for this
  scenario: its sites, each with `id`, `label`, `kind`, travel time
  and cost, and remote hands' and contractor's costs (null when the
  site has none), and where the player starts (a site, or elsewhere).
- **Source in game.** The game's state: its sites as the player view
  gives them (id, label, kind, offset, travel time and cost, remote
  hands and contractor with their cost or none), and the start place
  from `player.started_at` (a site id, or null for elsewhere); never
  the player's current place, which the map's location chip shows.
- **No sites.** When the source gives no site, the part (its heading,
  lead, list and start place) is not shown, and the page reads as in
  v0.3.
- **No live figures.** No power, part status, attended mark or
  current local time: the briefing has no "now", and the Site tab
  shows them as they are.

## Objective Wording

The UI words each objective from its kind and parameters, as the
scenarios listing and the game's state give it. The same words are
used wherever an objective is named: this screen, the drawer, the
result screen and the home list's reasons.

- **[v0.4 changed]** **Instant or period.** Every objective but
  `survive`, `account_renews` and `push_prospects_lost_at_most` ends
  with when it is judged, from its `on` (an
  instant) or its `during` (a period, `from` and `to`), as the source
  gives them, the kind's default already filled in by the server.
  - **On an instant.** `on`: " on Mon 2027-02-15" (game screen
    [Formats](../game/handoff.md#formats): Date). An instant that is
    not midnight UTC adds its time: " on Wed 2027-01-20 12:00 UTC"
    (Formats: Minute instant).
  - **Over a period.** `during`: " from Mon 2027-02-01 to Mon
    2027-02-15", each bound written as an instant above.
  - **The whole game.** A `during` from the game's start to its end:
    " throughout the game".
  - **[v0.4 changed]** **Judged.** `survive`, `account_renews` and
    `push_prospects_lost_at_most` carry `judged` instead:
    `whole_game`, `renewal` and `push`, which their own words below
    say. An
    objective with none of `on`, `during` and `judged` reads as an
    Unknown kind: the UI applies no default itself.
  - **An offer's instants.** An objective an offer added carries its
    instants resolved in the game's state (an offset such as "+30d"
    in the scenario arrives as an instant), and is worded as any
    other.
- **Survive.** `survive`: "Survive to the end without going bankrupt"
- **[v0.4 changed]** **Customer count.** `customer_count`, `at_least`
  n, `segment` optional, worded as a floor the player keeps (the
  player character's rule on objectives,
  [specs/player-character.md](../../../../../specs/player-character.md)
  §6): "Keep at least 8 customers on Mon 2027-02-15"; with a segment,
  "Keep at least 8 customers in Bakeries on Mon 2027-02-15"; over a
  period, "Keep at least 8 customers in Bakeries from Mon 2027-02-01
  to Mon 2027-02-15".
  - **Of your start.** The objective carries `of`, the figure at the
    start it counts against (customers, or accounts for a contract
    segment), and the count names it whenever `of` is given: "Keep at
    least 8 of your 10 customers in Bakeries on Mon
    2027-02-15", "Keep at least 3 of your 4 accounts in Accounting
    firms on Mon 2027-02-15". The UI never counts the start itself;
    an objective without `of` reads as above, and one to reach (Reach,
    below) never names it.
  - **Reach.** The objective carries `floor`, whether its count is at
    most the start (master spec v0.4 §12.3 item 19). With `floor`
    false, a count above the start (a deal's growth, the player
    character's rule OW3), "Reach at least" takes the place of "Keep
    at least", and the words never name the start: "Reach at least 12
    customers in Bakeries on Mon 2027-02-15", "Reach at least 5
    accounts in Accounting firms on Mon 2027-02-15". With `floor` true
    or absent, the words are "Keep at least" as above. The UI never
    compares the count with the start itself. An objective an offer
    added carries `floor` in the game's state and is worded the same
    way on the rail and the result.
  - **Singular.** n = 1: "Keep at least 1 customer on Mon 2027-02-15"
    ("Reach at least 1 customer …" with `floor` false).
  - **Accounts.** With a segment whose kind is contract,
    the noun is "account", since a contract segment's customers are
    its accounts: "Keep at least 3 accounts in Accounting firms on Mon
    2027-02-15".
- **Keep cash above.** `keep_cash_above`, `amount`:
  "Keep cash above $100.00 throughout the game" (its default); with an
  `on`, "Keep cash above $100.00 on Mon 2027-02-01". The amount in the
  scenario's currency, formatted as money is everywhere in the UI.
- **MRR at least.** `mrr_at_least`, `amount`, `segment`
  optional: "MRR of at least $1,000.00 on Mon 2027-02-15"; with a
  segment, "MRR of at least $1,000.00 in Bakeries on Mon 2027-02-15".
- **Customers lost at most.** `customers_lost_at_most`,
  `count`, `segment` optional, `cause`: "At most 2 customers lost,
  unhappy with the service, throughout the game".
  - **Segment.** After "lost": "At most 2 customers lost in Bakeries,
    unhappy with the service, throughout the game"; with a contract
    segment the noun is "account", as for a customer count ("At most
    1 account lost in Accounting firms, unhappy with the service,
    throughout the game").
  - **Cause.** `unhappy`, or no cause: ", unhappy with the service";
    `other`: ", for other reasons"; `any`: nothing.
  - **Singular and none.** `count` 1: "At most 1 customer lost,
    unhappy with the service, throughout the game";
    `count` 0: "No customer lost, unhappy with the service,
    throughout the game".
  - **By an instant.** With an `on`, " by Mon 2027-02-15" takes the
    place of " on …": the losses counted up to that instant.
- **[v0.4 changed]** **Account renews.** `account_renews`, `segment`,
  `account`, and the objective's `account_label`: "Keep Northwind
  Books (Accounting firms) at its renewal", as the briefings say it.
  The account is named by `account_label` in plain text, whether the
  source holds the account or not (one an offer adds later reads the
  same), and the segment as in Names. It is judged at the account's
  renewal, which the words do not date: the Customers tab's account
  list shows it.
  - **Not usable.** No `account_label`, or no `segment` parameter, or
    a `judged` other than `renewal`: Unknown kind. The account's id is
    never shown in its place.
- **[v0.4 new]** **Push prospects lost.** `push_prospects_lost_at_most`,
  `push`, `at_most`, `judged` `push`, and the objective's `segment`,
  the push's target: "Lose at most 10 of the Bakeries marketing
  push's prospects to poor service", followed by when, from `over`.
  The push is named once, as "the {segment} marketing push", the
  segment as in Names, all in plain text. The words are the same on
  this page, in the drawer, on the rail, in a notice and on the
  result; only the source's `over` changes them.
  - **Before the announcement.** No `over`: " over the launch".
    "Lose at most 10 of the Bakeries marketing push's prospects to
    poor service over the launch". This page always reads so (no push
    is announced before a game), as does a game until the push is
    announced, and throughout for a push marketing never announces.
  - **Announced.** With `over`, " from {over.from} to {over.to}" takes
    the place of " over the launch", each bound written as an instant
    (On an instant: a date, its time added when not midnight UTC):
    "Lose at most 10 of the Bakeries marketing push's prospects to
    poor service from Wed 2027-01-20 14:00 UTC to Sat 2027-01-23
    14:00 UTC". The push is not named a second time; the period is the
    server's, never one the UI computes, and never shortened to
    " throughout the game". In game the words turn with the state read
    the push's announcement notice calls for (its start notice, for a
    push announced as it starts), with no read of their own.
  - **Over.** Once the push has ended, the words stay those of
    Announced while the source gives `over`; the objective's status
    says whether it was met.
  - **None.** `at_most` 0: "Lose none of the Bakeries marketing push's
    prospects to poor service", then when as above.
  - **Singular.** `at_most` 1: "Lose at most 1 of the Bakeries
    marketing push's prospects to poor service …": "prospects" stays
    plural, the count being of the push's prospects.
  - **Two pushes on one segment.** Their objectives read alike until
    announced; their numbers ("Objective 2", "Objective 3") tell them
    apart, then their dates.
  - **Not usable.** A `push`, an `at_most` or the objective's `segment`
    missing, or a `judged` other than `push`: Unknown kind. The push's
    id is never shown.
- **[v0.4 changed]** **Names.** A segment is named by its `label`: on
  the page, from the scenarios listing's `segments`; in game and on
  the result, from the game's state. The noun "account" follows the
  segment's `kind`
  from the same source. A segment the source does not hold is named by
  its id in `.data`.
  - **[v0.4 new]** **An account.** An `account_renews` objective's
    account is named by the objective's own `account_label`, the
    account's label from the scenario, held or not yet: on the page
    the scenarios listing's objectives carry it, in game and on the
    result the game's state's. Never by its id.
  - **[v0.4 new]** **A push.** A marketing push has no label: it is
    named by its target segment, the objective's `segment`, as "the
    {segment} marketing push", as its notices name it ("A marketing
    push for Bakeries starts …"). Never by its id.
- **Unknown kind.** A kind this version does not
  know, or a known kind whose parameters the words cannot use (an
  amount missing, a period without its end): "Objective: " followed by
  the kind in `.data` ("Objective: `uptime_above`").

## Starting a Game

- **One step.** "Start the game" sends `POST /v1/games {scenario: id}`,
  then `POST /v1/games/{new id}/join {lease: true}`, keeps the lease for
  the tab's session (where: the leave-and-watch flow), and opens
  `/games/{new id}`. The game screen opens at x1.
- **Busy.** From the press until the game screen opens, the button has
  `aria-busy="true"` (its label gains "…") and sends nothing more; Back
  is `aria-disabled`.
- **Create refused.** The refusal's words show in the start error, from
  its code, per the connection flow's
  [Refusals in Words](../../flows/connection/handoff.md#refusals-in-words);
  nothing was created, the button returns to its default.
  - **Scenario gone or broken.** A refusal `invalid_params` with `path`
    `scenario` (the scenario was removed after the listing was read) or
    `internal_error` (it no longer loads): the page also re-reads the
    scenarios listing, a read and not a retry. When the listing no
    longer has the scenario, the page shows its Scenario not found
    state, with the start error's words kept as its first line; when
    it still has it, the page stays as it is, with the start error.
- **Join refused.** The UI deletes the game it has just created
  (`DELETE /v1/games/{new id}`), then shows the join's refusal in the
  start error. No game is left behind.
  - **Joined first by another.** A refusal `already_joined` is the one
    exception: another client joined the new game first, and the game is
    theirs, so nothing is deleted. The start error says: "Someone else
    joined the game first-server-3 before you could, so it is theirs.
    You can watch it from your games." The button returns to its
    default.
- **Left behind.** If the join fails without an answer (the server
  could not be reached), or the delete after a refused join fails, the
  start error says: "The game first-server-3 was created but could not
  be started. It waits in your games list, where you can resume or
  delete it." followed by the reason's words when there is one.

## Focus and Keyboard

- **On entering.** After an in-app move, focus goes to the `h1`.
- **Tab order.** The briefing's term tips (each `.term` is a tab stop),
  then Start the game, then Back.
- **Start failed.** Focus stays on Start the game; the start error has
  `role="alert"` and is announced.
- **Start failed, scenario gone.** When the page turns to Scenario not
  found after a refused start, focus goes to its "Back to games"; the
  start error's words, already announced, open the `.empty-state`.
- **Drawer opens.** Focus moves to the drawer's heading
  (`tabindex="-1"`), so a screen reader starts reading the briefing.
- **Drawer is not a trap.** Tab moves through the drawer's term tips
  and Close, then on into the rest of the game screen, in document
  order.
- **Drawer closes.** Escape (while focus is in the drawer), Close, or
  the opener pressed again: the drawer closes and focus returns to the
  control that opened it (the top bar's title button or the notice's
  link). If that control is gone (the notice scrolled out of the
  strip), focus goes to the top bar's title button.
- **Escape order.** Escape first closes an open term tip inside the
  drawer; the next Escape closes the drawer.

## Responsive Behavior

- **Compact.** Page: as standard (the column keeps `--page-w`, which
  fits at `bp-min` with its padding). Drawer: `--drawer-w` takes its
  compact value from the tokens.
- **Standard.** Page: the column is `--page-w` wide, centred. Drawer:
  `--drawer-w`. The design size.
- **Wide.** Page: as standard, extra width is margin. Drawer: as
  standard; it covers less of the map.
- **Short.** Page: scrolls as a whole; the start section may sit below
  the fold, after the objectives, by design. Drawer: unchanged; it
  scrolls under its sticky head.
- **Projection mode.** Tokens only: larger type and heavier strokes on
  the page and in the drawer; the drawer keeps its width, so its text
  wraps more.

## States

- **Loading:** Page: the header with a `.skeleton`
  title line, three `.skeleton` paragraph blocks, two `.skeleton`
  segment lines and two `.skeleton` objective lines;
  a `p.loading-line` "Loading…" after `--skeleton-label-after`; the start section is not
  shown until the scenario is loaded. Drawer: the same skeletons in the
  drawer body until the game's state is first read. When the page is
  reached from home, the scenario already read there is shown at once,
  with no skeleton.
- **Error:** Page only: a `.load-error`, "Could not load the briefing."
  with a `.btn` "Try again", in place of the content. The drawer has no error of its
  own: its content is the game's state, which the game screen already
  holds.
- **Scenario not found:** The listing loaded but has no scenario with
  this id: `.empty-state` "No scenario first-server here. It may have
  been removed, or it no longer loads." and an `a.btn` "Back to games"
  → `/`. Reached from a refused start, the `.empty-state` opens with
  the start error's words ("This scenario could not be loaded on the
  server. Its error is on the server's console.").
- **Refused:** A start refused shows its words in the start error, per
  [Starting a Game](#starting-a-game).
- **Starting:** Start the game busy, Back `aria-disabled`, per
  [Starting a Game](#starting-a-game).
- **Server unreachable:** Page: the connection flow's banner above the
  column; the briefing stays if it was loaded; Start the game is
  `aria-disabled` and, when activated, says "The server cannot be
  reached right now." in the start error. Attempts follow the connection
  flow's schedule
  ([Reconnecting](../../flows/connection/handoff.md#reconnecting): the
  failed read is the first; then after 1, 2, 4 and 8 seconds, then
  every 10 seconds), each attempt a read of the scenarios listing, and
  "Retry now" runs one at once; when the server answers, the banner
  goes. Drawer: the game screen's own connection banner applies; the
  drawer's content stays as last read, and follows the state again
  once it is read.
- **Watching:** Drawer only: the same content; the running note shows
  while the game runs, since it runs for its player.
- **Ended:** Drawer only: the running note is hidden; the content
  stays.
- **Reconnecting:** Drawer only: the content stays as it is; the
  running note follows the last known status.
- **Game left:** Drawer only: the running note is hidden (nobody plays,
  the clock is stopped).
