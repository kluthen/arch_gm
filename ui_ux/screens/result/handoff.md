# Result: handoff

> **Changes since v0.2**
> - *New:* rows for customers won from marketing pushes and through offers, and for accounts renewed, lost and pending ([Customers](#customers): Customers table)
> - *New:* the column head names the segment's kind ([Customers](#customers): Customers table: Column head; Customers table: Segment names); "–" for a figure the result does not give ([Customers](#customers): Customers table: Not applicable)
> - *New:* the table scrolls sideways with its row labels kept ([Customers](#customers): Customers table: Table scroll)
> - *New:* each contract segment's accounts with their outcome, when the result names them ([Customers](#customers): Accounts lists)
> - *New:* an objective an offer added, failed ([Outcome Wording](#outcome-wording): Objective failed: An offer's objective); the omniscient figures stay hidden ([What the Result Reads](#what-the-result-reads): Omniscient figures)
> - *Changed:* the objectives an offer added are listed after the scenario's ([Objectives](#objectives): Objective row); the customers table's caption ([Customers](#customers): Caption); what is read from the game's state ([What the Result Reads](#what-the-result-reads): The game's state)
> - *Changed:* the tab order ([Focus and Keyboard](#focus-and-keyboard): Tab order); the table at compact and in Projection mode ([Responsive Behavior](#responsive-behavior): Compact; Projection mode)
> - *Removed:* nothing

Route `/games/{id}/result`: the end-of-game result. It replaces the game
screen when the game ends, and opens from home's "Review". The reasoning
is in [intent.md](intent.md); the flow is
[flows/game-end](../../flows/game-end/handoff.md).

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
    div.table-scroll  customers-scroll        (v0.3 new; role=region, aria-labelledby the heading;
                                               tabindex 0 only while the table overflows)
      table.data-table  customers-table       (one column per segment)
    div.stack  result-accounts                (v0.3 new; one per contract segment whose accounts
                                               the result names, in the table's order)
      h3.caps.ink-3  "Accounts in Accounting firms"
      ul.account-list
        li.account-item > div.spread
          span.account-name  account label
          outcome chip
  section.stack  result-money
    h2.caps.ink-3  "Money"
    div.cluster  money stats                  (.stat.stat-lg each)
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
- **[v0.3 changed]** **Objective row.** An `li`, one per objective, in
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
- **[v0.3 changed]** **Customers table.** A `.data-table` with a first
  column of row labels (`th scope="row"`, drawn as body text,
  ui_common.css 4.10; the first column's head is an empty `td`) and
  one column per segment of the result, in its order, headed per
  Column head, right over its figures; values in `td.num`, each as the
  result gives it. Rows, in this order:

  | Row label | Value |
  |---|---|
  | **[v0.3 changed]** "At the start" | customers at the start (a contract segment's accounts) |
  | **[v0.3 changed]** "At the end" | customers at the end (a contract segment's accounts) |
  | **[v0.3 changed]** "Won" | customers won, as given |
  | **[v0.3 new]** "Won from marketing pushes" | customers won from marketing pushes |
  | **[v0.3 new]** "Won through offers" | customers won through accepted offers |
  | **[v0.3 changed]** "Lost, unhappy with the service" | customers lost for that cause (a contract segment's: accounts not renewed for it) |
  | **[v0.3 changed]** "Lost for other reasons" | customers lost for other reasons (a contract segment's: accounts not renewed for other reasons) |
  | **[v0.3 changed]** "Not won" | customers not won, as given, prospects turned away by bad word of mouth and a push's prospects who did not sign up included (one decimal: "2.4") |
  | **[v0.3 new]** "Accounts renewed" | accounts that renewed |
  | **[v0.3 new]** "Accounts lost" | accounts that did not renew |
  | **[v0.3 new]** "Accounts pending" | accounts whose renewal falls at or after the end, not decided |
  | "MRR at the start" | the segment's MRR at the start |
  | "MRR at the end" | the segment's MRR at the end |

  - **[v0.3 changed]** **Terms.** "Won" is marked as a `.term`
    (customers won), "marketing pushes" in "Won from marketing pushes"
    as a `.term` (marketing push), "offers" in "Won through offers" as
    a `.term` (offer), "Not won" as a `.term` (customers not won),
    "Accounts" in "Accounts renewed" as a `.term` (account) and
    "renewed" in it as a `.term` (renewal), "MRR at the start" as a
    `.term` (MRR); each once.
  - **[v0.3 new]** **Column head.** `th.num scope="col"`: the
    segment's label ("Bakeries"), then a `br` and a `span` with its
    kind: "self-serve" for a self-serve segment, "contract, in
    accounts" for a contract segment (its counts are accounts); in the
    table head's capitals. The first contract column's "contract" is
    marked as a `.term` (contract segment). The head's accessible name
    reads both: "Accounting firms, contract, in accounts".
  - **[v0.3 new]** **Segment names.** Each segment's label and kind
    from the game's state, by the result's segment id; a segment the
    state does not name shows its id in `.data` and no kind line.
  - **[v0.3 new]** **Not applicable.** A figure the result does not
    give for a segment shows "–" (`aria-hidden`) in `.ink-3`, followed
    by a `.visually-hidden` "not applicable". As the result is shaped,
    that is the pushes row for a contract segment and the accounts
    rows for a self-serve one; the UI goes by the figures
    given, never by the kind. A figure given as 0 shows "0".
  - **[v0.3 new]** **Table scroll.** The table sits in a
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
- **[v0.3 changed]** **Caption.** The table's `caption` is
  `.visually-hidden`: "Customers, accounts and MRR by segment".
- **[v0.3 new]** **Accounts lists.** After the table, one `div.stack`
  per contract segment whose accounts the result names, in the
  table's segment order: an `h3.caps.ink-3` "Accounts in Accounting
  firms" (no term: the table's row label marks "account"), then a
  `ul.account-list`, one `li.account-item` per account
  in the result's order, holding a `div.spread`: `span.account-name`
  the account's label, then its outcome chip.
  - **Outcome chips.** Renewed: `.chip.chip-ok` "● Renewed"; lost:
    `.chip.chip-crit` "◆ Lost"; pending: `.chip.chip-neutral` "–
    Pending". Chips render in capitals; the glyph is `aria-hidden`.
  - **Account names.** The account's label as the result gives it,
    else from the game's state; else its id in `.data`.
  - **Counts only.** When the result gives a segment's accounts as
    counts only, there is no list for it: the table's accounts rows
    hold them.
  - **All shown.** Every account the result names is listed, with no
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
  "Objective 2 failed on Mon 2027-02-15 00:00 UTC: At least 8 customers
  on Mon 2027-02-15." Short: "Objective 2 failed: At least 8 customers
  on Mon 2027-02-15." The code names the objective by its index in the
  scenario's order, from 0; the number shown is the index plus 1, as
  the objectives are numbered on every screen. When the objective's
  words cannot be found, the text ends before the colon: long "Objective
  2 failed on Mon 2027-02-15 00:00 UTC.", short "Objective 2 failed."
  - **[v0.3 new]** **An offer's objective.** An objective an accepted
    offer added has its index after the scenario's, in acceptance
    order, and is numbered on from them the same way; its words come
    from the game's state, which holds it: "Objective 4 failed on Tue
    2027-05-04 00:00 UTC: Hartley Group in Accounting firms renews."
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
- **[v0.3 changed]** **The game's state.** `GET /v1/games/{id}` for
  the scenario's title, the objectives' kinds and parameters (those an
  offer added included), the segments' labels and kinds, the
  accounts' labels and the currency. Read first: a game whose status is not `ended` shows the
  [Not ended](#states) state and the result is not read.
- **No figure of its own.** Every number on the page is the result's;
  the UI formats, never computes.
- **[v0.3 new]** **Omniscient figures.** What the result adds for an
  author (each segment's remembered satisfaction, the reputation, the
  hidden figures) is never shown: the player view leaves it out, and
  revealing hidden states is the post-mortem's.

## Focus and Keyboard

- **On entering.** Focus goes to the outcome `h1` (`tabindex="-1"`), so
  a screen reader announces "Won" or "Lost" first, then the reason, and
  a sighted keyboard user starts at the top. This holds both when the
  result replaces the game screen and when it opens from home.
- **[v0.3 changed]** **Tab order.** The term tips in reading order
  (Result, Objectives), the table's scroll region while it overflows,
  the table's term tips (the contract column head's "contract", Won,
  marketing pushes, offers, Not won, Accounts, renewed, MRR), the
  money's (Cash, Unbilled hosting), then See the final game screen, then Back to games.
- **Announcement on a live end.** When the result replaces a game
  screen this tab was showing, the move to the outcome heading is the
  announcement; no separate live region.

## Responsive Behavior

- **[v0.3 changed]** **Compact.** As standard (the column keeps
  `--page-w`, which fits at `bp-min` with its padding); the money
  stats wrap onto a second line if needed; the customers table scrolls
  sideways when its segments do not fit
  ([Customers](#customers): Customers table: Table scroll).
- **Standard.** The column is `--page-w` wide, centred. The design size.
- **Wide.** As standard; extra width is margin.
- **Short.** The page scrolls as a whole. The outcome and the reason
  are always in the first screen; the actions sit at the end.
- **[v0.3 changed]** **Projection mode.** Tokens only: `--text-hero` and the other sizes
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
