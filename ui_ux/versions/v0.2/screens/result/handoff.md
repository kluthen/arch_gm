# Result: handoff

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
    table.data-table  customers-table         (one column per segment)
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
- **Objective row.** An `li`, one per objective, in the scenario's
  order, numbered by the list as on the briefing (`ol.list-numbered`);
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
- **Customers table.** A `.data-table` with a first column of row
  labels (`th scope="row"`, drawn as body text, ui_common.css 4.10;
  the first column's head is an empty `td`) and one column per segment, headed by the segment's name
  in `th.num` ("Bakeries"), right over its figures; values in `td.num`.
  Rows, in this order:

  | Row label | Value |
  |---|---|
  | "At the start" | customers at the start |
  | "At the end" | customers at the end |
  | "Won" | customers won |
  | "Lost, unhappy with the service" | customers lost for that cause |
  | "Lost for other reasons" | customers lost for other reasons |
  | "Not won" | customers not won, as given (one decimal: "2.4") |
  | "MRR at the start" | the segment's MRR at the start |
  | "MRR at the end" | the segment's MRR at the end |

  - **Terms.** "Won" is marked as a `.term` (customers won), "Not won"
    as a `.term` (customers not won), "MRR at the start" as a `.term`
    (MRR); each once.
  - **No totals.** The UI adds nothing up: a total column or row appears
    only if the result gives one. With v0.2's one segment there is one
    value column.
  - **MRR placement.** The two MRR rows hold each segment's MRR; the
    game's total MRR, which the result also gives, is in the money
    section ([Money](#money): MRR), so no MRR is added up here.
- **Caption.** The table's `caption` is `.visually-hidden`: "Customers
  and MRR by segment".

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
- **The game's state.** `GET /v1/games/{id}` for the scenario's title,
  the objectives' kinds and parameters, the segments' names and the
  currency. Read first: a game whose status is not `ended` shows the
  [Not ended](#states) state and the result is not read.
- **No figure of its own.** Every number on the page is the result's;
  the UI formats, never computes.

## Focus and Keyboard

- **On entering.** Focus goes to the outcome `h1` (`tabindex="-1"`), so
  a screen reader announces "Won" or "Lost" first, then the reason, and
  a sighted keyboard user starts at the top. This holds both when the
  result replaces the game screen and when it opens from home.
- **Tab order.** The term tips in reading order (Result, Objectives,
  Won, Not won, MRR, Cash, Unbilled hosting), then See the final game screen,
  then Back to games.
- **Announcement on a live end.** When the result replaces a game
  screen this tab was showing, the move to the outcome heading is the
  announcement; no separate live region.

## Responsive Behavior

- **Compact.** As standard (the column keeps `--page-w`, which fits at
  `bp-min` with its padding); the money stats wrap onto a second line
  if needed.
- **Standard.** The column is `--page-w` wide, centred. The design size.
- **Wide.** As standard; extra width is margin.
- **Short.** The page scrolls as a whole. The outcome and the reason
  are always in the first screen; the actions sit at the end.
- **Projection mode.** Tokens only: `--text-hero` and the other sizes
  grow, strokes thicken. The customers table keeps one column per
  segment.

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
