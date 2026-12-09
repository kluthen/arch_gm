# Customers and cash: handoff

The rail's "Customers" tab panel in `rail-tabs`
([screens/game](../game/handoff.md)): customers in total and per
segment, MRR, cash and the overdraft, each with its history chart.
Satisfaction is hidden and has no place here. Reasoning:
[intent.md](intent.md).

## Layout Tree

```
tabpanel "Customers"             (rail-tabs; scrolls in .layout-rail-scroll)
├─ cc-customers                  (.panel .stack)
│  ├─ .panel-head "Customers" + .panel-figure (total)
│  └─ history chart: customers   (screens/box-details, History Chart)
├─ cc-segments                   (.panel .stack-lg)
│  ├─ .panel-head "Segments"
│  └─ segment ×n                 (section id "segment-<id>", aria-labelledby its h3)
│     ├─ segment-head            (.spread)
│     │  ├─ h3.section-title     (segment label, tabindex -1)
│     │  └─ .panel-figure        (the segment's customers)
│     ├─ segment-facts           (dl.facts.data: Price, Local time)
│     └─ history chart: <segment>.customers
├─ cc-mrr                        (.panel .stack)
│  ├─ .panel-head "MRR" + .panel-figure
│  └─ history chart: mrr
└─ cc-cash                       (.panel .stack)
   ├─ .panel-head "Cash" + .panel-figure
   ├─ overdraft                  (dl.facts.data: Overdraft)
   ├─ bankruptcy sentence        (p .field-hint)
   └─ history chart: cash
```

- **Order.** Fixed as above; segments in the state's order, which is the
  map's top-to-bottom order.

## Components and Content

- **Data sources.** Customers in total, MRR and cash from the stream's
  frames (business figures) and the state; each segment's label, price
  and UTC offset from the state's segments, and its customers from the
  frames' `segments` (the state's until the first frame); the overdraft
  from the state's costs block; histories from
  `GET /v1/games/{id}/history/{observable}`. The panel computes no
  figure.
- **Customers.** `.panel-head` "Customers" ("Customers" marked as a
  term), `.panel-figure` the total ("10").
- **Customers chart.** History chart, caption "Customers", observable
  `customers`, count.
- **Segments heading.** `.panel-head` "Segments", "Segments" marked as a
  term (segment).
- **Segment.** One `section` per segment, `id` "segment-" + its id:
  - **Segment head.** `h3.section-title` the segment's label ("Bakeries");
    `.panel-figure` its customers ("10"), `aria-label` "10 customers".
    The count is the latest frame's `segments` entry, as the map
    segment's is ([screens/game](../game/handoff.md#stream-to-screen),
    Stream to Screen: Frame), so it agrees with the map and the total.
  - **Price.** `dl` row "Price", "$49.00 a month per customer": the
    segment's price as sent.
  - **Local time.** `dl` row "Local time", "10:42 (UTC+01:00)": the game
    time shifted by the segment's `utc_offset`, written per
    [screens/game](../game/handoff.md#formats) (Formats: Local time). It
    follows the game clock.
  - **Segment chart.** History chart, caption "Customers in
    Bakeries", observable `<segment>.customers`, count.
- **MRR.** `.panel-head` "MRR" ("MRR" marked as a term), `.panel-figure`
  "$490.00".
- **MRR chart.** History chart, caption "MRR", observable `mrr`, money.
- **Cash.** `.panel-head` "Cash" ("Cash" marked as a term),
  `.panel-figure` "$800.00"; a negative balance "−$120.00".
- **Overdraft.** `dl` row "Overdraft" ("Overdraft" marked as a term),
  the costs block's overdraft: "$500.00".
- **Bankruptcy sentence.** `.field-hint`, "Bankruptcy" marked as a term:
  "Bankruptcy if cash falls below −$500.00: the game is lost." The bound
  is the overdraft as sent with a minus sign; with an overdraft of
  "0.00": "Bankruptcy if cash falls below $0.00: the game is lost."
- **Cash chart.** History chart, caption "Cash", observable `cash`,
  money: its zero line shows when cash in the range goes below $0.
- **Figures.** Per [screens/game](../game/handoff.md#formats) (Formats:
  Amount; Counts): money "−$120.00", counts as whole numbers.

## Opening at a Segment

- **From the map.** When the game screen opens this tab for a segment
  activated on the map, the panel scrolls that segment's `section` to
  the top of the scroll area, at once (no smooth scroll). Focus then
  depends on how the segment was activated:
  - **Pointer.** A `click` event on the segment (a mouse or a touch)
    moves focus to the segment's `h3`.
  - **Keys.** Enter or Space handled by the map's keys leaves focus on
    the map, on that segment, so the player can keep moving across it
    ([screens/game](../game/handoff.md#focus-and-keyboard): Map keys).
- **From the tab.** The panel opens at its top and focus stays where
  the game screen leaves it.
- **Unknown segment.** An id the panel does not have opens at the top.

## Focus and Keyboard

- **Segment heading.** Focusable by script only (`tabindex -1`), so
  "Opening at a Segment" can place focus; never a tab stop.
- **Tab stops.** The terms, then each chart's range toolbar and plot, in
  document order: two per chart.
- **Updates.** A figure that changes never moves focus and is not
  announced; the game screen's summary announces what it announces.

## Responsive Behavior

- **Compact.** `--rail-w` narrows; a long segment label wraps above its
  figure; the `dl` rows keep label and value on one line.
- **Standard.** As designed.
- **Wide.** `--rail-w` widens; nothing reflows.
- **Short.** `--chart-h` shrinks; with several segments the panel
  scrolls, and the total customers stays first.
- **Projection mode.** Tokens only.

## States

- **Empty.** A segment, or the whole service, with no customer shows "0",
  never an empty state: zero customers is a value. Each chart per
  [History Chart](../box-details/handoff.md#history-chart): Empty.
- **Loading.** The figures come with the state the game screen already
  holds and show at once; each chart per its Loading.
- **Error.** Each chart per its Error; the figures are not read
  separately and cannot fail here.
- **Watching.** Unchanged: the panel has no control that changes the
  game.
- **Ended.** Unchanged; the charts stop following, and the local time
  stops with the game clock.
- **Game left.** Unchanged; the local time stops with the game clock.
  The charts read as in Ended
  ([screens/box-details](../box-details/handoff.md#states): Game left).
- **Reconnecting.** After `--stale-after`, the figures get
  `data-stale="true"` (`.panel-figure[data-stale="true"]`: ink-2) and
  their panel heads gain " · last known"; the charts per their Not
  current (`screens/box-details`, History Chart: Not current).
- **Server unreachable.** As Reconnecting.
