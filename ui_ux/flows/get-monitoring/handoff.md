# Get monitoring: handoff

> **New in v0.6.**

From a figure nobody reads to its first reading, and to cancelling what
reads it. Screens: [screens/monitoring](../../screens/monitoring/handoff.md)
and [screens/observability](../../screens/observability/handoff.md).
Reasoning: [intent.md](intent.md).

## Flow

```mermaid
flowchart TD
  line["observability: 'Not monitored here: …'"] -->|"See monitoring"| offers["monitoring: Add monitoring"]
  sw["observability: section switch, Monitoring"] --> have["monitoring: Your monitoring"]
  have --> offers
  offers -->|"Install…"| host["form: choose the box"]
  offers -->|"Subscribe…"| boxes["form: choose the boxes to watch"]
  offers -->|"Install…, hardware sensor"| site["form: choose the site"]
  host -->|"box chosen"| cover["the boxes it would watch, its load, the price"]
  cover -->|"another box"| host
  cover & boxes & site -->|"confirm"| sent{"accepted?"}
  sent -->|no| refused["words above the buttons; the form stays"]
  sent -->|yes| setup["SETTING UP; its figures: no reading yet"]
  setup -->|"ready, its box up: one minute"| running["RUNNING: graphs, pins and alerts work"]
  setup -->|"ready, nothing read"| unread["NO READING YET"] -->|"a first minute read"| running
  running -->|"its box down, no path, or an outage"| dark["FIGURES STOPPED: never why"]
  dark -->|"read again"| running
  setup & unread & running & dark -->|"Cancel…, confirmed"| off["Cancelled: figures 'not monitored', readings kept"]
```

## Buying

- **Listing.** Offers, prices, eligible boxes and each box's coverage are
  the server's; the form re-reads them when the network plan or the
  price changes.
- **Sent.** One action: the product, then the box it runs on, the boxes
  it watches or the site. The money leaves when it is accepted: the price,
  or a service's share of the month left, then its fee on each 1st.
- **During setup.** The game runs on, a day for software. Its figures
  already have cards, empty: "No reading yet". They can be pinned and
  given alerts. Its load on the box begins when the setup ends.
- **Ready.** No notice is asked for by this design: the first readings
  are seen where they are read.

## Losing It

- **Figures stop.** Everywhere at once, each for itself
  ([flows/alerts](../alerts/handoff.md#the-figure-stops): Many at once).
  The basic metrics of boxes still up keep arriving.
- **Back.** When its box is up and reaches the others, reading resumes by
  itself, after a restore too; nothing is installed again.

## Cancelling

- **Any time.** In setup, running or stopped.
- **At once.** The figures read "⊘ not monitored" from the next minute;
  what becomes of readings, pins and rules is
  [screens/monitoring](../../screens/monitoring/handoff.md#what-follows-a-cancellation).
- **Firing alerts.** An alert firing on a cancelled figure keeps its
  state, as a stopped one's: a critical one holds the speed until
  acknowledged or deleted; its strip row reads "⊘ not monitored".

## Routing Rules

- **See monitoring.** From any not-monitored line of the window: Add
  monitoring, focused. Absent when the game sells none.
- **Runs on.** The box's name selects it; the section stays.
- **Costs.** A tool's fee and price are in the Costs tab's bill and
  ledger, as every expense.
- **Watching, Ended, Game left.** The section reads; nothing is sold or
  cancelled.
