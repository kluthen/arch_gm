# Glossary: handoff

> **Changes since v0.2**
> - *New:* the v0.3 terms: account, acquisition, billing date, contract segment, contract value, estimate, invoice, marketing push, offer, outlook, payment terms, payroll, prospect, receivable, refund, renewal, self-serve, signal, social mentions, support ticket, term, user ([Glossary Entries](#glossary-entries); [Glossary Entries](#glossary-entries): Other forms)
> - *Changed:* the definitions of customer, customers not won, customers won, objective and result ([Glossary Entries](#glossary-entries))
> - *Changed:* billing, local time, recurring expense, subscription and subscription revenue, for v0.3's daily batch, billing dates and payroll ([Glossary Entries](#glossary-entries))
> - *New:* the terms marked in the Offers tab ([Per Screen and Region](#per-screen-and-region): Offers)
> - *Changed:* the terms marked in the Customers tab, the briefing and the result ([Per Screen and Region](#per-screen-and-region): Customers and cash; Briefing; Result)
> - *Removed:* nothing

Two parts that share one source: the **term tip**, which every game term
the UI shows opens in one hover, focus or tap; and the **glossary
drawer** (`drawer-glossary`) on the game screen, opened from the top
bar's "Terms" button, which lists them all. Why it is shaped this way:
[intent.md](intent.md).

Every visual value below is a token or class of
[ui_common.css](../../ui_common.css). Every string is given verbatim;
`{braces}` are filled by the UI.

## Layout Tree

```
term (button.term, inline; type=button; data-term="{glossary key}"; aria-describedby → its definition)
  the term's words as the screen writes them

glossary-defs (.visually-hidden; one per page, rendered once)
  span#glossary-def-{key}, one per glossary entry, {key} with each space as "-": "{definition}"

tip (.tip, aria-hidden=true; rendered at the end of body, at --z-tip; one at a time)
  tip-term (.tip-term) "{term as the glossary writes it}"
  tip-text "{definition}"
  tip-note (.tip-note; for a game term only) "This game's word, not the trade's."

drawer-glossary (div.drawer; role=dialog, aria-modal=false, aria-labelledby its h2; in .layout-game-body)
  drawer-head (.drawer-head)
    h2.section-title "Terms"
    close (.btn .btn-quiet .btn-sm) "Close"
  drawer-body (.stack-lg .drawer-body)
    lead (.ink-2) "Every game term on screen, with its meaning."
    filter (.field)
      label "Filter terms"
      .input (type=text, autocomplete=off)
    filter-count (.field-hint, aria-live=polite) "{n} terms" | "{m} of {n} terms"
    term-list (dl.term-list)
      dt "{term}", then span.ink-2 "(this game's word)" for a game term
      dd "{definition}"
    filter-empty (.empty-state; when nothing matches)
```

- **One definition source.** The tip, the hidden definitions and the
  drawer all read the glossary file; no screen writes a definition of
  its own.
- **Portal.** The tip is rendered outside the panel that holds its term,
  so a panel's scrolling or clipping never cuts it.
- **The drawer's place.** Inside `.layout-game-body`, over the left of
  the map column, below the top bar, the banners and the alert strip,
  never over them and never over the rail (`.drawer`).

## Components and Content

### Term Tip

- **Term trigger.** `button.term` around the term's words as the screen
  writes them ("Alert rules", "acknowledged", "MRR"), with
  `data-term` set to its glossary key ("alert rule", "acknowledge",
  "MRR"). Its accessible name is its words; its description is the
  definition (`aria-describedby="glossary-def-{key}"`, spaces in the
  key as "-": `glossary-def-alert-rule`), so a screen
  reader reads both on focus without the visual tip.
- **Opening on hover.** The pointer resting on the term for
  `--tip-delay` opens the tip. Moving the pointer onto the tip keeps it
  open; leaving both the term and the tip for `--tip-close-delay` closes
  it.
- **Opening on focus.** Keyboard focus on the term (`:focus-visible`)
  opens the tip at once.
- **Pinning.** A click, a tap, Enter or Space pins the tip open
  (`aria-expanded="true"`): it then stays when the pointer leaves. The
  same action again unpins and closes it.
- **Closing.** Escape closes the tip, open or pinned, and leaves focus
  on the term; the tip stays closed until the pointer leaves and comes
  back or focus leaves and comes back. Blur closes it. A click anywhere
  outside the term and the tip closes a pinned tip. Opening another tip
  closes the first: one tip at a time.
- **Expanded state.** `aria-expanded` is "true" while the tip is shown,
  opened or pinned, and "false" otherwise.
- **Tip content.** `.tip-term`: the term as the glossary writes it, with
  a capital first letter ("Alert rule", "MRR"; see
  [The Glossary File](#the-glossary-file): Capital First Letter); then the definition;
  then, for a term the lexicon marks as the game's own, `tip-note`:
  "This game's word, not the trade's."
- **Tip placement.** Below the term, its left edge on the term's left
  edge, `--space-1` away; above the term when there is not room below;
  moved left as needed to stay `--space-2` inside the window. It never
  covers the term itself.
- **Tip size.** `.tip`'s own maximum width; the text wraps, the tip
  grows downwards.
- **Tip motion.** None: it appears and goes without a transition. It is
  small and next to its trigger, so the eye needs no entrance to find
  it ([motion.md](../../motion.md) gives entrances to drawers, popovers
  and the dialog only).

### Glossary Drawer

- **Terms button.** In the game screen's top bar
  ([screens/game](../game/handoff.md), region `topbar`): "Terms",
  `aria-expanded` reflecting the drawer, `aria-controls` the drawer.
  Pressing it opens the drawer, or closes it when open. While the top
  bar is folded (at compact, and in Projection mode below wide) it is
  the "Terms" item of the top bar's View menu
  ([screens/game](../game/handoff.md#top-bar), Top Bar: View menu),
  which does the same.
- **Drawer frame.** `div.drawer` with `role="dialog"`,
  `aria-modal="false"` and `aria-labelledby` its `h2`, as the briefing
  drawer. `.drawer-head`: `h2` "Terms" and "Close" (`.btn .btn-quiet
  .btn-sm`). Non-modal: the map behind its
  right part, the rail, the top bar and the alert strip keep working
  while it is open. Enters as `.drawer` does (`--ease-out-base`).
- **Drawer lead.** `.ink-2`: "Every game term on screen, with its
  meaning."
- **Filter.** `.field`, label "Filter terms", an `.input` of type text
  (not search, so Escape reaches the drawer). It narrows the list as
  the player types: an entry stays when the filter text, case ignored,
  is found in its term or in one of its other forms (The Glossary File:
  Entry shape). The definitions are not searched.
- **Filter count.** `.field-hint`, polite live region: "{n} terms" with
  no filter; "{m} of {n} terms" while filtering.
- **Term list.** A `dl.term-list`, every glossary entry, in alphabetical order of
  the term, case ignored. Each `dt` holds the term as the glossary
  writes it, with a capital first letter (see [The Glossary File](#the-glossary-file): Capital First Letter), in
  `--weight-bold`; for a
  game term, a `span.ink-2` follows it on the same line:
  "(this game's word)". Each `dd` holds the definition in ink-2. No
  `.term` triggers inside the drawer: it is the definitions already.
- **Filter empty text.** `.empty-state`: "No term matches
  “{filter}”."
- **Only one drawer.** Opening the briefing drawer (`drawer-briefing`,
  [screens/briefing](../briefing/handoff.md)) closes this one, and
  opening this one closes the briefing drawer.
- **Filter not kept.** Closing the drawer clears the filter; it reopens
  on the full list, scrolled to the top.

## The Glossary File

- **Where.** `web/src/glossary.json`, in the UI's source, read by the
  tip, the hidden definitions and the drawer. Every string in it is UI
  text and goes through the same review as `messages.ts`.
- **Entry shape.** An array of entries, each:
  - `key`: the lexicon term, as the matching rule below reads it ("alert
    rule", "held", "MRR");
  - `term`: how the tip and the drawer write it (usually the key);
  - `forms`: other words the UI shows for it ("acknowledged",
    "firing", "customers"), used by the filter;
  - `definition`: plain words, from the lexicon's meaning;
  - `game`: true when the lexicon marks the term **(game)**.
- **Lexicon test.** A test fails when a `key` is not a lexicon term.
  A key matches a lexicon Term cell when it equals the cell with its
  bold marks removed, or one of the cell's forms separated by " / ",
  with a trailing parenthesised qualifier removed or kept: "held"
  matches "held (speed) **(game)**", "resize" matches "resize / scale
  up (vertical scaling)", "delete" matches "delete (an alert rule)". A
  term marked **(later)** in the lexicon is never a key.
- **Marking test.** A test fails when a `data-term` in the UI's source
  names no glossary `key`: it is what keeps a marked term from opening
  an empty tip.
- **Definitions from the lexicon.** Each definition is the lexicon's
  meaning made plain for a player: addressed to "you", without
  references to concept notes, spec sections or later versions, and
  without anything the player view hides. When a lexicon meaning
  changes, its definition is rewritten in the same change.
- **Capital First Letter.** The tip and the drawer raise a term's first
  letter to a capital only when it is lower case and the term's second
  character is not an upper-case letter: "alert rule" shows "Alert
  rule", "vCPU" stays "vCPU", "MRR" stays "MRR". The rest of the term
  is never changed.

## Glossary Entries

The glossary holds every term marked anywhere (see
[Where Terms Are Marked](#where-terms-are-marked)), and the terms the UI
shows only on a control or a chip, which the drawer is there to reach.
The definitions, verbatim:

| Key | Definition | Game |
|---|---|---|
| **[v0.3 new]** account | A business customer under contract: one customer, with many users. It pays a yearly contract value and decides only at its renewal whether to stay. | |
| acknowledge | Your "seen it" on a firing alert. The alert keeps firing, but it no longer holds the speed at x1, sends no more notifications, and cannot fire again until it has resolved. | |
| **[v0.3 new]** acquisition | New customers arriving. Organic: on their own, by word of mouth and the service's reputation; inorganic: bought, such as a marketing push. | |
| action | Something you do to the game: restart a box, resize it, set an alert rule. | |
| alert | The state of one of your alert rules: resolved, firing, or firing and acknowledged. | |
| alert log | The record of every alert change: each firing, resolution, acknowledgement and deleted rule, with its time and observed value. | |
| alert rule | A condition you set on a metric or a business figure, such as "database CPU above 80%", "no data from the app server" or "fewer than 9 customers". When it holds, its alert fires. | |
| bankruptcy | The loss: cash below the allowed overdraft. | |
| base churn | Customers who leave for reasons unrelated to the service's quality, such as their budget. A small, steady rate. | |
| behind | Shown beside the achieved speed once it has stayed under 90% of the target speed for 2 seconds: this computer cannot keep up. | yes |
| **[v0.3 changed]** billing | The daily settlement at 00:00 UTC of what falls due that day: on the 1st, the subscriptions billed then, the previous month's hosting and the recurring expenses for the month starting; subscriptions on their billing dates; invoice payments when due; payroll on the month's last working day. A notice sums each day that booked anything. | |
| **[v0.3 new]** billing date | The day a customer pays each period: in the game, the day after they signed up (for customers there from the start, a day spread over the month), then the same day each month or year; or the 1st. | |
| bound | Where run until stops if no alert fires first: the end of the month, or an instant you choose. Never past the game's end. | yes |
| box | One component on the map: a server, a database. | yes |
| briefing | The scenario's opening text: the company, its situation and what is expected of you. | |
| cash | Money in the bank now. | |
| churn | Customers leaving. | |
| **[v0.3 new]** contract segment | A segment of business customers under contract: each account pays a yearly value and decides only at its renewal. | |
| **[v0.3 new]** contract value | What an account pays per year (annual contract value, ACV). | |
| CPU | A box's processor, counted in vCPUs. On a gauge or in an alert rule, CPU is its utilisation: the share of its vCPUs in use. | |
| **[v0.3 changed]** customer | Someone who pays for the service: a self-serve customer, or a business account under contract. | |
| **[v0.3 changed]** customers not won | The sign-ups lost to poor service: prospects turned away because customers were unhappy and did not recommend the service, and a marketing push's prospects who tried it while it was failing. What an outage costs in growth, often more than in customers who leave. | yes |
| **[v0.3 changed]** customers won | Customers who joined during the game: on their own (organic acquisition), from a marketing push, or through an offer. Not the same as customers not won. | |
| database | A box that stores the service's data and answers the server's queries. A slow or stopped database makes the whole service slow or stopped. | |
| delete | Removing an alert rule. Its alert resolves; setting the rule again is up to you. | |
| disk | A box's storage, part of its size. This version shows its capacity, not its use. | |
| **[v0.3 new]** estimate | A figure the game projects rather than knows, such as next month's subscription revenue in the next 30 days: it changes if customers come or go. | |
| firing | An alert whose condition holds. Firing drops the speed to x1 and holds it there until you acknowledge it, delete its rule, or it resolves. | |
| game status | Where a game stands: waiting for its player (nobody is playing it, so its clock is stopped), being played, or ended. | yes |
| game time | The date and time inside the game, in UTC, as opposed to real time. At x100, a minute of real time is 100 minutes of game time. | yes |
| gap | A period with no data from a metric: drawn as a break in its chart, never as zero. | |
| gauge | A box's readout of one metric on the map: its last value, and a whisker over the range since the previous update. | |
| held | The speed kept at x1 by a firing alert nobody has acknowledged. Faster speeds and run until come back once it is acknowledged, its rule deleted, or it resolves. | yes |
| hosting | What the provider charges for the boxes: each box's size at its monthly price. | |
| hosting charge | The ledger entry for one box's hosting, billed on the 1st for the month before. | |
| instant | One point in time: a date and a time of day, to the second, in UTC unless said otherwise. | |
| **[v0.3 new]** invoice | A bill the company sends an account. It is paid later, by the account's payment terms. | |
| last known | A figure kept from the last update received while the connection to the server is down. The game may have moved on since. | |
| lease | This browser's claim on a game, kept alive by its connection. Once the connection has been gone for 30 seconds, the lease expires and the game is left. | |
| leaving the game | The only way to stop the clock. Nobody plays, nothing happens, and the game resumes where it was left. | |
| ledger | The record of every money movement. | |
| **[v0.3 changed]** local time | The time of day where a segment's customers are, from its UTC offset: it sets their busy hours. Game time stays in UTC. | |
| locked action | An action that exists in the game but is not available in this scenario, or not yet. | yes |
| **[v0.3 new]** marketing push | A campaign, a conference talk, a forum post: a burst of prospects who try the service. They sign up according to how it held up while they tried it. | |
| memory | A box's working memory, which holds the requests in flight; part of its size. A box that runs out restarts by itself. | |
| metric | A measured quantity over time, such as CPU or memory. | |
| monthly cost | What the service costs per month at its current setup: the hosting of every box plus the recurring expenses. | |
| MRR | Monthly recurring revenue: what all customers pay per month. | |
| no data | A metric that stopped arriving, for example because its box crashed. Not the same as zero. | |
| not monitored | Something no sensor lets you see, shown as such and never as zero. In this version no line is monitored: the dots moving along the lines are decoration. | yes |
| notice | A message from the game itself, with a severity: customers lost or won, a bill, an action finished. Not an alert: you do not set notices, and they never change the speed. | yes |
| **[v0.3 changed]** objective | A condition the scenario sets for winning, such as "at least 8 customers on 2027-03-01". Some are judged at an instant, others must hold over a period. Accepting an offer can add one. | |
| objective status | Where an objective stands: pending during play, then met or failed, or unresolved when the game ended before it could be judged. | |
| **[v0.3 new]** offer | A deal or a proposal put to you, with its terms, its requirements and a deadline to answer: accept or decline. Accepting can bring an account, a segment, a marketing push, an objective, or unlock actions and sizes. Unanswered, it lapses. | yes |
| **[v0.3 new]** outlook | The account manager's read of an account's coming renewal, given 30 days before it: on track or at risk. | yes |
| overdraft | How far below zero cash may go before bankruptcy. | |
| **[v0.3 new]** payment terms | How many days an account has to pay an invoice: net 60 means 60 days. | |
| **[v0.3 new]** payroll | Salaries. In the game, a recurring expense paid on the last working day of the month. | |
| **[v0.3 new]** prospect | Someone who might become a customer, reached by a marketing push or by word of mouth, not yet signed up. | |
| **[v0.3 new]** receivable | Money invoiced and not paid yet: owed to you, not cash. | |
| **[v0.3 changed]** recurring expense | A fixed monthly cost other than hosting, such as tools, rent or a salary: paid on the 1st for the month starting, or, for payroll, on the last working day of the month. | |
| **[v0.3 new]** refund | Money paid back to a self-serve customer who left unhappy: one month's price. | |
| released | The end of a hold on the speed: the alert acknowledged, its rule deleted, or the alert resolved. The speed stays at x1 until you choose another. | yes |
| **[v0.3 new]** renewal | The date a contract ends and the account decides whether to sign again. An account that does not renew leaves. | |
| resize | Moving a box to a bigger or smaller size. The box is down while it restarts. | |
| resolved | An alert whose condition no longer holds. It can fire again. | |
| restart | Turning a box off and on again. It serves nothing while it boots and loses the requests in flight; it clears a crashed or stuck box, not the cause. | |
| **[v0.3 changed]** result | What the game reports when it ends: won or lost and why, the objectives' status; per segment the customers won (on their own, from a marketing push or through an offer), lost by cause and not won, and MRR; per contract segment the accounts renewed, lost and pending; cash. | |
| review | Opening an ended game's result and its final game screen, read-only. | yes |
| run until | The fastest speed: as fast as the machine allows, until an alert fires or its bound is reached (the end of the month, or an instant you choose); then back to x1. | |
| scenario | One game's setup: the company, its customers, its starting architecture, its budget and its objectives. | |
| segment | A group of customers sharing a price, a usage pattern and expectations. | |
| **[v0.3 new]** self-serve | A segment whose customers sign up and pay by card on their own, without a sales contract, and can cancel any time. | |
| server | A box that runs the service's code and answers the customers' requests. | |
| severity | How serious a notice is: info, warning or critical. | |
| **[v0.3 new]** signal | What a business hears of its service without monitoring: support tickets, social mentions, refund requests. Each arrives some time after the trouble. | yes |
| size | A box's hardware: vCPUs, memory, disk, and its monthly price. | |
| **[v0.3 new]** social mentions, social spike | What people post publicly about the company. A spike is a burst well above the usual level, minutes after an outage people notice. | |
| speed | How many game seconds pass per real second, from x1 to x10,000. The target speed is the one you set; the achieved speed is what the machine delivered. | |
| **[v0.3 changed]** subscription | A self-serve customer's paid plan, monthly or, as an annual plan, yearly. Cancelling it is churn. | |
| **[v0.3 changed]** subscription revenue | The ledger entry for what a segment's customers pay at a billing: on the 1st, the customers present times the monthly price; with billing dates, the customers whose day it is and those who joined since the previous billing, each paying a period up front. | |
| **[v0.3 new]** support ticket | A customer's request for help, such as "I can't save my invoice". Tickets arrive some time after customers suffer: a signal you get without monitoring. | |
| **[v0.3 new]** term | The length of a contract, such as 12 months, from its start to its renewal. | |
| unbilled hosting | Hosting used this month and not billed yet. It is billed on the 1st. | |
| **[v0.3 new]** user | One person using the service. A self-serve customer is one user; an account has many. | |
| utilisation | The share of a box's capacity in use, such as CPU at 88%. | |
| vCPU | A virtual CPU: one share of a physical processor that a cloud provider rents out. A size's processing power is counted in vCPUs. | |
| watching | Opening, read-only, a game another client is playing on this machine. | yes |

- **[v0.3 changed]** **Other forms.** The `forms` of the entries
  above: acknowledge: "acknowledged", "acknowledgement"; alert rule:
  "alert rules", "rule", "rules"; box: "boxes"; customer: "customers";
  customers won: "won"; firing: "fired", "fires"; game status:
  "status"; held: "holds", "holding"; objective: "objectives";
  recurring expense: "recurring expenses"; resolved: "resolves";
  review: "reviewing"; segment: "segments"; vCPU: "vCPUs"; database:
  "databases"; gap: "gaps"; gauge: "gauges"; memory: "MEM", "RAM";
  restart: "restarts", "restarting"; server: "servers", "app server";
  subscription: "subscriptions". From v0.3:
  account: "accounts"; billing date: "billing day"; contract segment:
  "contract"; estimate: "estimates"; invoice: "invoices", "invoicing";
  marketing push: "marketing pushes", "push", "pushes"; offer:
  "offers"; outlook: "on track", "at risk"; payment terms: "net";
  prospect: "prospects"; receivable: "receivables",
  "accounts receivable"; refund: "refunds"; renewal: "renewed",
  "renews"; signal: "signals"; social mentions, social spike: "social",
  "mentions", "social mentions", "social spike"; support ticket:
  "support tickets", "ticket", "tickets"; user: "users".


## Where Terms Are Marked

### The Marking Rules

- **Once per panel.** In each region listed below, a term is marked
  once: on its first heading or label in reading order. A term may be
  marked again in another region.
- **Headings and labels only.** A term is marked on a heading, a
  field or figure label, a key or an explanatory line the UI writes:
  never on a value, a figure, a table cell, a notice's text, the
  briefing's text, or any other text the server words.
- **Never on a control's own label.** A button, tab, option, link or
  speed option is never wrapped in a `.term` (a button inside a button
  is invalid, and its click would be ambiguous). Its term is marked on
  the nearest heading, label or note of the same region, and the
  glossary drawer always lists it.
- **Never on a chip or a tag.** Chips and the alert strip's tag are
  state marks; their words are defined where the region's key or
  heading uses them.
- **Not inside the map's SVG.** A trigger on each box and line would add
  tab stops per box; the map's words are marked in the map key.
- **Where the words differ.** The labels quoted below are those the
  screen's own handoff writes; when a screen words its label otherwise,
  the term moves with it, and the term set per region stays.

### Per Screen and Region

- **Game screen** ([screens/game](../game/handoff.md)):
  - **Top bar.** "speed" on "achieved" in the speed readout; "held" on
    "Held" in the held reason line. The speed control's options carry
    none (controls), and its group label "Speed" is not shown. The
    clock, the title button (which opens the briefing), "Terms",
    "Projection", the View menu (while the bar is folded) and its items, and "Leave
    game" carry none ("leaving the game" is in the drawer).
  - **Speed popovers.** Each popover is its own panel: "run until" on
    the run-until popover's heading "Run until"; "held" on "held" in
    the held explanation's heading "Speed held at x1".
  - **Banners.** "watching" on "Watching", the Watching banner's lead
    word.
  - **Alert strip.** "held" on "Holds" in the first row's "Holds speed
    at x1". Nothing else: the strip claims attention, and each trigger
    would be a tab stop between the player and Acknowledge.
  - **Map.** Only in the map key, the line under the map's SVG
    ([screens/game](../game/handoff.md#map), Map: Map key): "no data",
    "not monitored", "firing", and "acknowledge" on "acknowledged".
    Nothing inside the SVG.
  - **Notices strip.** "notice" on the strip's heading "Notices".
  - **Rail summary.** Its four labels: "customer" on "Customers", "MRR"
    on "MRR", "cash" on "Cash", "monthly cost" on "Monthly cost"; and
    "overdraft" on the word "overdraft" in the cash stat's sub-line.
  - **Rail objectives.** "objective" on the heading "Objectives".
- **Box details** ([screens/box-details](../box-details/handoff.md)):
  - **Box tab.** "box" on "box" in the empty text "No box selected.";
    "utilisation" on the gauges' heading "Utilisation"; "action" on the
    actions heading "Actions"; "locked action" on the inert "More
    actions locked" entry (it is not a control); "alert rule" on "alert
    rules" in the no-rule line "No alert rules on this box." (with
    rules, that line is a link and carries none); "size" on the "Size"
    heading; "vCPU" on the specs' "vCPU" label. The history charts'
    captions carry none ("utilisation" is marked above).
  - **Resize dialog.** None: its title is the action's label as the
    server words it ("resize" is in the drawer).
- **Costs** ([screens/costs](../costs/handoff.md)):
  - **Costs tab.** "monthly cost" on the heading "Monthly cost";
    "hosting" on the hosting table's caption "Hosting"; "recurring
    expense" on the expenses table's caption "Recurring expenses";
    "unbilled hosting" on its heading "Unbilled hosting"; "ledger" on
    the ledger's heading "Ledger".
- **Customers and cash**
  ([screens/customers-and-cash](../customers-and-cash/handoff.md)):
  - **[v0.3 changed]** **Customers tab.** "customer" on its heading
    "Customers"; "segment" on the heading "Segments"; "MRR" and "cash"
    on their headings; "overdraft" on the "Overdraft" label;
    "bankruptcy" on "Bankruptcy" in the bankruptcy sentence. From
    v0.3: "account" on a contract segment's "Accounts" heading; on the
    panel's first account only, "user" on "Users", "contract value"
    on "Contract value", "term" on "Term", "invoice" on "Invoicing"
    and "payment terms" on the "net …" words; "support ticket" on
    "Tickets" in "Tickets, last hour"; "social mentions, social spike"
    on the heading "Social mentions"; "receivable" on the heading
    "Receivables"; in the first contract segment's accounts hint,
    "outlook" on "outlook"; in the next 30 days' hint, "estimate" on
    "estimates". The segment's MRR row, the local time row, the next
    30 days' heading, the kind tags ("SELF-SERVE": self-serve is
    marked on the result page and listed in the drawer), the outlook
    chips and the estimate marks carry none.
- **[v0.3 new]** **Offers** ([screens/offers](../offers/handoff.md)):
  - **Offers tab.** "offer" on "offers" in the heading "Open offers",
    once for the panel. The cards' text, effects and chips carry none:
    they are the server's words or state marks.
- **Alert rules** ([screens/alert-rules](../alert-rules/handoff.md)):
  - **Alerts tab.** "alert rule" on the heading "Alert rules"; "alert",
    "resolved", "firing" and "acknowledge" in the states key; "held" on
    "Holds" in the first rule's hold line; "alert log" on the Log view's
    heading "Alert log".
- **Briefing** ([screens/briefing](../briefing/handoff.md)):
  - **[v0.3 changed]** **Briefing page and drawer.** "briefing" on the
    "Briefing" heading; "customer" on the "Customers" heading;
    "segment" and "local time" in the Customers lead "Each segment
    keeps its own local time."; "objective" on the "Objectives"
    heading; on the page only, "scenario" on the eyebrow "Scenario".
    The briefing's own text and the segment lines carry none.
- **Home** ([screens/home](../home/handoff.md)):
  - **Games list.** "game status" on the column head "Status"; "game
    time" on the column head "Game time". The status chips and lines
    carry none, and "Watch" and "Review" are controls ("lease",
    "watching" and "review" are in the drawer).
  - **Scenarios.** "scenario" on the heading "Scenarios".
- **Result** ([screens/result](../result/handoff.md)):
  - **[v0.3 changed]** **Result page.** "result" on the eyebrow
    "Result"; "objective" on the heading "Objectives"; "self-serve" on
    "self-serve" in the first self-serve segment's column head;
    "contract segment" on "contract" in the first contract segment's
    column head; "customers won" on the row label "Won"; "acquisition"
    on "acquisition" in "Won by organic acquisition"; "marketing push" on
    "marketing pushes" in "Won from marketing pushes"; "offer" on
    "offers" in "Won through offers"; "customers not won" on the row
    label "Not won"; "account" on "Accounts" and "renewal" on
    "renewed" in "Accounts renewed"; "MRR" on the row label "MRR at
    the start"; "cash" on the label "Cash at the end"; "unbilled
    hosting" on the label "Unbilled hosting at the end". The outcome's
    reason sentence, the accounts lists and their chips carry none.
- **Glossary drawer.** None: it is the definitions.

## Focus and Keyboard

- **Term in the tab order.** Every `.term` is a tab stop where it
  stands in its region's reading order.
- **Term keys.** Focus opens the tip; Enter or Space pins or unpins it;
  Escape closes it with focus kept on the term.
- **Opening the drawer.** "Terms" opens it and moves focus to the
  filter input.
- **Closing the drawer.** "Close", Escape anywhere in the drawer, or
  "Terms" again closes it and returns focus to "Terms" ("View" while
  the top bar is folded).
- **Leaving the drawer by Tab.** Non-modal: the drawer is the first
  child of `.layout-game-body`, so Tab past its last control reaches the
  map, and Shift+Tab before its first reaches the alert strip or the top
  bar. The drawer stays open.
- **Drawer list.** The `dl` is not focusable item by item; screen
  reader users read it with their reading keys, and keyboard users
  scroll it with the drawer (`tabindex="0"` on the drawer body, labelled
  "Terms list").

## Responsive Behavior

- **Compact.** The drawer at its compact `--drawer-w`, still never wider
  than the map column. Tips unchanged.
- **Standard.** Drawer at `--drawer-w`.
- **Wide.** As standard.
- **Short.** The drawer's head stays at the top (`.drawer-head` is
  sticky); the list scrolls under it. A tip with no room below opens
  above its term.
- **Projection mode.** Tokens only: tips and the drawer take
  Projection's larger type and inks; the tip's width limit stays, so
  its text wraps onto more lines.

## States

- **Empty.** The filter matches nothing: `filter-empty` replaces the
  list, and the count reads "0 of {n} terms".
- **Loading.** None: the glossary file is part of the UI's bundle.
- **Watching.** Unchanged: terms, tips and the drawer work as in play.
- **Ended.** Unchanged.
- **Reconnecting.** Unchanged: nothing here changes the game.
- **Tip open.** Shown, not pinned: `aria-expanded="true"`; closes when
  the pointer leaves or focus moves.
- **Tip pinned.** Shown until Escape, the same term pressed again, a
  click outside, or blur.
- **Other edge cases.** Error, Refused, No data, Not monitored, Action
  in progress, Held, Server unreachable, Game left and Limit reached do
  not arise here.
