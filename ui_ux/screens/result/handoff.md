# Result: handoff

Route `/games/{id}/result`: the end-of-game result. It replaces the game
screen when the game ends, and opens from home's "Review". The reasoning
is in [intent.md](intent.md); the flow is
[flows/game-end](../../flows/game-end/handoff.md).

> **Changes since v0.3**
> - *New:* the totals spent on hardware purchases, travel, remote hands and contractors, and service fees, when the result gives them ([Money](#money): Owned hardware totals)
> - *New:* where those totals are read ([What the Result Reads](#what-the-result-reads): Owned hardware totals read)
> - *Changed:* the money's term tips in the tab order ([Focus and Keyboard](#focus-and-keyboard): Tab order)
> - *Changed:* the failed objective's example words, as the briefing now words objectives ([Outcome Wording](#outcome-wording): Objective failed)
> - *Removed:* nothing

## Layout Tree

```
div  banner slot                              (Server unreachable only: the connection flow's banner;
                                               full page width, before main; role=region,
                                               aria-label "Connection"; present only with a banner)
main.layout-page                              (route /games/{id}/result)
  header.stack  result-context
    p.caps.ink-3  "Result"                    (.term: result)
    p.ink-2  scenario title · game id · ended instant   (game id and instant in .data)
  section.stack  outcome                      (aria-labelledby the outcome heading)
    h1  outcome word                          (.hero-title; .text-ok or .text-crit; tabindex -1)
    p.text-lg  reason sentence
  section.stack  result-objectives
    h2.caps.ink-3  "Objectives"               (.term: objective)
    ol.stack.list-numbered  objective rows
      li > div.spread
        div.stack  objective words / p.ink-2.text-sm unresolved note (unresolved only)
        status chip
  section.stack  result-customers
    h2.caps.ink-3  "Customers"
    div.table-scroll  customers-scroll        (role=region, aria-labelledby the heading;
                                               tabindex 0 only while the table overflows)
      table.data-table  customers-table       (one column per segment)
    div.stack  result-accounts                (one per contract segment with at least
                                               one account in the result, in the table's order)
      h3.caps.ink-3  "Accounts in Accounting firms"
      ul.account-list
        li.account-item > div.spread
          span  account-name label (span.account-name), then the lost cause (span.ink-2; lost only)
          outcome chip
  section.stack  result-money
    h2.caps.ink-3  "Money"
    div.cluster  money stats                  (.stat.stat-lg each; v0.4 new: then the
                                               owned hardware totals the result gives)
  (later sections of the post-mortem go here, before the actions)
  div.cluster  result-actions
    a.btn.btn-primary  "See the final game screen"   (href /games/{id})
    a.btn  "Back to games"                    (href /)
```

- **Page title.** The document title is "Lost · first-server-2 ·
  arch_gm" (the outcome word first, so a background tab says it).
- **Sections are independent.** Each section is a `section` with its
  own `h2`, stacked in `.layout-page`'s column with no section depending
  on another's layout, so later versions can add sections between the
  money and the actions without moving these.

## Components and Content

### Context and Outcome

- **Eyebrow.** `p.caps.ink-3` "Result", marked as a `.term`.
- **Context line.** `p.ink-2`: the scenario's title, " · ", the game id
  in `.data`, " · ", "ended Mon 2027-02-15 00:00 UTC" with the instant in
  `.data` (the result's end instant: weekday, date, hours and minutes,
  UTC).
- **Outcome.** `h1.hero-title` "Won" or "Lost" (`--text-hero`, bold):
  "Won" with `.text-ok` preceded by "●", "Lost" with `.text-crit`
  preceded by "◆" (glyph `aria-hidden`; the word carries it).
- **Reason sentence.** `p` at `--text-lg`, `--color-ink-1`, worded from
  the result's reason per [Outcome Wording](#outcome-wording), long
  form.

### Objectives

- **Objectives heading.** `h2.caps.ink-3` "Objectives", marked as a
  `.term` (objective).
- **Objective row.** An `li`, one per objective, in
  the game's order: the scenario's, then those accepted offers added,
  in acceptance order; numbered by the list as on the briefing
  (`ol.list-numbered`);
  inside it a `div.spread`: first a `div.stack` holding the objective's
  words (per the briefing screen's
  [Objective Wording](../briefing/handoff.md#objective-wording)) at
  `--text-md` and, for an unresolved one, its note under them; then
  its status chip at the right.
- **Status chips.** `met`: `.chip-ok` "● Met"; `failed`: `.chip-crit`
  "◆ Failed"; `unresolved`: `.chip-neutral` "– Unresolved". (Chips
  render in capitals.)
- **Unresolved note.** Under an unresolved objective's words, in the
  same `div.stack`, `p.ink-2.text-sm`: "The game ended before this
  could be judged."

### Customers

- **Customers heading.** `h2.caps.ink-3` "Customers".
- **Customers table.** A `.data-table` with a first
  column of row labels (`th scope="row"`, drawn as body text,
  ui_common.css 4.10; the first column's head is an empty `td`) and
  one column per segment of the result, in its order (a segment never
  activated is not in it), headed per Column head, right over its
  figures; values in `td.num`, each the named field of the result's
  segment as given. Rows, in this order:

  | Row label | Field | Value |
  |---|---|---|
  | "At the start" | `customers_start` | customers at the start (a contract segment's accounts) |
  | "At the end" | `customers_end` | customers at the end (a contract segment's accounts) |
  | "Won" | `won` | every customer who joined, whatever brought them: the total of the three rows under it |
  | "Won by organic acquisition" | `won_acquisition` | customers who came on their own, by word of mouth and reputation |
  | "Won from marketing pushes" | `won_push` | customers won from marketing pushes |
  | "Won through offers" | `won_offer` | customers won through accepted offers |
  | "Lost, unhappy with the service" | `lost_unhappy` | customers lost for that cause (a contract segment's: accounts not renewed for it) |
  | "Lost for other reasons" | `lost_other` | customers lost for other reasons (a contract segment's: accounts not renewed for other reasons) |
  | "Not won" | `not_won` | customers not won, prospects turned away by bad word of mouth and a push's prospects who did not sign up included (one decimal: "2.4") |
  | "Accounts renewed" | `renewed` | accounts that renewed |
  | "Accounts lost" | `lost_accounts` | accounts that did not renew |
  | "Accounts pending" | `pending` | accounts whose renewal falls at or after the end, not decided |
  | "MRR at the start" | `mrr_start` | the segment's MRR at the start |
  | "MRR at the end" | `mrr_end` | the segment's MRR at the end |

  - **Terms.** "Won" is marked as a `.term`
    (customers won), "acquisition" in "Won by organic acquisition" as a `.term`
    (acquisition), "marketing pushes" in "Won from marketing pushes"
    as a `.term` (marketing push), "offers" in "Won through offers" as
    a `.term` (offer), "Not won" as a `.term` (customers not won),
    "Accounts" in "Accounts renewed" as a `.term` (account) and
    "renewed" in it as a `.term` (renewal), "MRR at the start" as a
    `.term` (MRR); each once.
  - **Column head.** `th.num scope="col"`: the
    segment's label ("Bakeries"), then a `br` and a `span` with its
    kind: "self-serve" for a self-serve segment, "contract, in
    accounts" for a contract segment (its counts are accounts); in the
    table head's capitals. The first self-serve column's "self-serve"
    is marked as a `.term` (self-serve), and the first contract
    column's "contract" as a `.term` (contract segment). The head's
    accessible name reads both: "Accounting firms, contract, in
    accounts".
  - **Segment names.** Each segment's kind from the
    result's segment `kind`, its label from the game's state by the
    result's segment `id`.
  - **Not applicable.** A field the result's segment
    does not carry shows "–" (`aria-hidden`) in `.ink-3`, followed by
    a `.visually-hidden` "not applicable". As the result is shaped,
    that is the accounts rows (`renewed`, `lost_accounts`, `pending`)
    for a self-serve segment; the UI goes by the fields given, never by
    the kind. A figure given as 0 shows "0", a contract segment's
    `won_push` included.
  - **Table scroll.** The table sits in a
    `div.table-scroll` (ui_common.css 4.22), `role="region"`,
    `aria-labelledby` the Customers heading. When the segments' columns
    no longer fit `--page-w` at their narrowest, the table scrolls
    sideways inside it and the row labels stay in place. While (and
    only while) the table is wider than the wrapper, the wrapper has
    `tabindex="0"`, so the arrow keys scroll it, and shows the focus
    ring on `:focus-visible`; the UI checks this on render and when
    the window is resized.
  - **No totals.** The UI adds nothing up: a total column or row appears
    only if the result gives one. With v0.2's one segment there is one
    value column.
  - **MRR placement.** The two MRR rows hold each segment's MRR; the
    game's total MRR, which the result also gives, is in the money
    section ([Money](#money): MRR), so no MRR is added up here.
- **Caption.** The table's `caption` is
  `.visually-hidden`: "Customers, accounts and MRR by segment".
- **Accounts lists.** After the table, one `div.stack`
  per contract segment whose `accounts` in the result hold at least
  one account, in the table's segment order: an `h3.caps.ink-3`
  "Accounts in Accounting firms" (no term: the table's row label marks
  "account"), then a `ul.account-list`, one `li.account-item` per
  account in the result's order, holding a `div.spread`: the account's
  `label` in `span.account-name`, for a lost account its cause after
  it, then its outcome chip. A contract segment with no account has
  no list: its table rows say 0.
  - **Outcome chips.** By `outcome`: `renewed` `.chip.chip-ok` "●
    Renewed"; `lost` `.chip.chip-crit` "◆ Lost"; `pending`
    `.chip.chip-neutral` "– Pending" (a renewal at or after the end);
    `in_term` `.chip.chip-neutral` "– In term" (no renewal was due; the
    word, not the glyph, tells it from Pending).
    Chips render in capitals; the glyph is `aria-hidden`. An outcome
    this version does not know shows as sent, in `.data`, with no
    chip.
  - **Lost cause.** A lost account's `cause` after its name,
    `span.ink-2`: `unhappy` " · unhappy with the service", `other` " ·
    for other reasons", the table's row words.
  - **All shown.** Every account the result lists is shown, with no
    "Show all": the page scrolls.

### Money

- **Money heading.** `h2.caps.ink-3` "Money".
- **Money stats.** A `.cluster` of `.stat .stat-lg` (static, not
  buttons), each `.stat-label` over `.stat-value`:
  - **Cash at the end.** Label "Cash at the end" (`.term`: cash), the
    result's cash.
  - **Lowest cash.** Label "Lowest cash reached", the result's lowest
    balance. A negative amount is written with a minus sign ("−$42.10"),
    never by colour alone.
  - **Unbilled hosting.** Label "Unbilled hosting at the end" (`.term`:
    unbilled hosting), the result's unbilled hosting.
  - **MRR.** "MRR at the end", the result's total MRR; before it, "MRR
    at the start" when the result gives a total for the start too. With
    one segment they repeat the table's MRR rows; the money section
    still shows them, beside the cash.
  - **[v0.4 new]** **Owned hardware totals.** After the MRR, one stat
    per total the result gives, in this order, each absent when the
    result does not carry it (a game with no site carries none, and
    the section reads as in v0.3). Each is the ledger's total for its
    kinds over the game, as the result gives it, written as an amount
    without a sign ("$220.00"): the label says it was spent.
    - **Hardware purchases.** Label "Hardware purchases" (`.term`:
      hardware purchase), the result's `hardware_purchases`
      (proposed field name).
    - **Travel.** Label "Travel" (`.term`: travel cost), the result's
      `travel` (proposed field name).
    - **Interventions.** Label "Remote hands and contractor fees"
      (`.term`: remote hands on "Remote hands", contractor on
      "contractor"), the result's `interventions` (proposed field
      name): the remote hands fees and the contractor fees together,
      as the spec's result totals give them.
    - **Service fees.** Label "Service fees" (`.term`: service fee),
      the result's `service_fees` (proposed field name), only if the
      server's result gives it.
- **Money format.** Amounts in the scenario's currency, formatted as
  everywhere in the UI ("$1,234.50").

### Actions

- **See the final game screen.** `a.btn.btn-primary` "See the final
  game screen" → `/games/{id}`, which opens read-only in its Ended
  state.
- **Back to games.** `a.btn` "Back to games" → `/`.

## Outcome Wording

The reason, from the result's reason code, in a long form for this
screen and a short form for home's status line (the games listing's
`outcome` reason is worded with the same table).

- **Won at the end.** Reason `end`, won. Long: "Every objective was met
  at the end of the scenario." Short: "All objectives met."
- **Bankrupt.** Reason `bankrupt`. Long: "Bankrupt on Wed 2027-01-27
  14:05 UTC: cash fell below the overdraft." (the instant is the
  result's end instant). Short: "Bankrupt: cash fell below the
  overdraft."
- **Objective failed.** Reason `objective_failed:<index>`. Long:
  "Objective 2 failed on Mon 2027-02-15 00:00 UTC: Keep at least 8 customers
  on Mon 2027-02-15." Short: "Objective 2 failed: Keep at least 8 customers
  on Mon 2027-02-15." The code names the objective by its index in the
  scenario's order, from 0; the number shown is the index plus 1, as
  the objectives are numbered on every screen. When the objective's
  words cannot be found, the text ends before the colon: long "Objective
  2 failed on Mon 2027-02-15 00:00 UTC.", short "Objective 2 failed."
  - **An offer's objective.** An objective an accepted
    offer added has its index after the scenario's, in acceptance
    order, and is numbered on from them the same way; its words come
    from the game's state, which holds it: "Objective 4 failed on Tue
    2027-05-04 00:00 UTC: Keep Hartley Group (Accounting firms) at its renewal."
- **Lost at the end.** Reason `end`, lost (should not happen: a failure
  at the end names its objective). Long and short: "Not every objective
  was met at the end."
- **Other failures on the same tick.** The result lists every failure
  of the final tick as codes, the reason's first. When it lists more
  than one, the long form adds a second sentence: "On the same tick:
  objective 1 failed." Each further failure is named by its number
  only, without its words or instant ("objective 1 failed; objective 3
  failed"),
  joined by "; ": the objective chips under it show their words.
- **Unknown reason.** A code this version does not know: "Won." or
  "Lost.", then the code in `.data`.

## What the Result Reads

- **The result.** From the stream's `end` message when the result
  replaces a live game screen (no extra read); otherwise
  `GET /v1/games/{id}/result`.
- **The game's state.** `GET /v1/games/{id}` for
  the scenario's title, the objectives' kinds and parameters (those an
  offer added included), the segments' and the accounts' labels (an
  account lost during the game is named from the result's `accounts`)
  and the currency. Read first: a game whose status is not `ended` shows the
  [Not ended](#states) state and the result is not read.
- **No figure of its own.** Every number on the page is the result's;
  the UI formats, never computes.
- **[v0.4 new]** **Owned hardware totals read.** The totals for
  hardware purchases, travel, interventions and service fees come from
  the result, under the proposed names `hardware_purchases`, `travel`,
  `interventions` and `service_fees`; the UI never sums the ledger to
  make one. A total the result does not carry is not shown.
- **Omniscient figures.** What the result adds for an
  author (each segment's remembered satisfaction, the reputation, the
  hidden figures) is never shown: the player view leaves it out, and
  revealing hidden states is the post-mortem's.

## Focus and Keyboard

- **On entering.** Focus goes to the outcome `h1` (`tabindex="-1"`), so
  a screen reader announces "Won" or "Lost" first, then the reason, and
  a sighted keyboard user starts at the top. This holds both when the
  result replaces the game screen and when it opens from home.
- **[v0.4 changed]** **Tab order.** The term tips in reading order
  (Result, Objectives), the table's scroll region while it overflows,
  the table's term tips (the column heads' "self-serve" and
  "contract", Won, acquisition, marketing pushes, offers, Not won,
  Accounts, renewed, MRR), the
  money's (Cash, Unbilled hosting, then, when shown, Hardware
  purchases, Travel, Remote hands, contractor, Service fees), then See
  the final game screen, then Back to games.
- **Announcement on a live end.** When the result replaces a game
  screen this tab was showing, the move to the outcome heading is the
  announcement; no separate live region.

## Responsive Behavior

- **Compact.** As standard (the column keeps
  `--page-w`, which fits at `bp-min` with its padding); the money
  stats wrap onto a second line if needed; the customers table scrolls
  sideways when its segments do not fit
  ([Customers](#customers): Customers table: Table scroll).
- **Standard.** The column is `--page-w` wide, centred. The design size.
- **Wide.** As standard; extra width is margin.
- **Short.** The page scrolls as a whole. The outcome and the reason
  are always in the first screen; the actions sit at the end.
- **Projection mode.** Tokens only: `--text-hero` and the other sizes
  grow, strokes thicken. The customers table keeps one column per
  segment, and scrolls sideways with fewer segments than at standard.

## States

- **Loading:** The header with a `.skeleton` context line, a
  `.skeleton` block in the outcome's place, then skeleton rows in each
  section; a `p.loading-line` "Loading…" after `--skeleton-label-after`,
  once, above the outcome's skeleton. When the result
  replaces a live game screen at its `end` message, it comes with that
  message, so there is no loading. A result that replaces a game screen
  without one (found ended on reconnection or on reopening the game's
  address) is read and shows this state.
- **Error:** When the result cannot be read, the header stays, from the
  game's state read first: the eyebrow and the context line without its
  "ended …" part (the end instant is the result's); in place of the
  sections, a `.load-error`, "Could not load the result." with a `.btn`
  "Try again"; under it the actions' `.cluster` holds only "Back to
  games". When the game's state itself cannot be read (an error that is
  not a refusal), the same without the header; Try again reads the
  state, then the result.
- **Not ended:** No header. The game exists and has not ended:
  `.empty-state` "This game has not ended yet, so it has no result."
  and, in the actions' `.cluster`, `a.btn` "Open the game" →
  `/games/{id}` and "Back to games".
- **Game not found:** No header. `.empty-state` with the words for a
  game not found from the connection flow's
  [Refusals in Words](../../flows/connection/handoff.md#refusals-in-words),
  and "Back to games" in the actions' `.cluster`.
- **Server unreachable:** The connection flow's banner above the
  column. A result already shown stays: it no longer changes. A result
  not yet loaded shows the banner and the loading frame until the
  server answers.
