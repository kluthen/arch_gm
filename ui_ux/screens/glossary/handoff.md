# Glossary: handoff

> **Changes since v0.5**
> - *New:* the words of observability ([Glossary Entries](#glossary-entries): Observability entries; Observability forms)
> - *Changed:* definitions of alert, alert log, firing, held, bound, run until, no data, not monitored, notice, gauge, response time ([Glossary Entries](#glossary-entries))
> - *Changed:* where terms are marked ([Per Screen and Region](#per-screen-and-region): Alert strip; Map; Box tab; Box tab pins; Alerts section; Observability window; Backup overview)
> - *Changed:* words that follow from the above ([Per Screen and Region](#per-screen-and-region): Notices strip)
> - *Removed:* the marks of the [gauges, disk chart and Alerts tab](../../versions/v0.5/screens/glossary/handoff.md#per-screen-and-region)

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
  [screens/briefing](../briefing/handoff.md)) or the Suppliers drawer
  (`drawer-suppliers`,
  [screens/suppliers](../suppliers/handoff.md#layout-tree): One drawer
  at a time) closes this one, and opening this one closes either.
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
| account | A business customer under contract: one customer, with many users. It pays a yearly contract value and decides only at its renewal whether to stay. | |
| acknowledge | Your "seen it" on a firing alert. The alert keeps firing, but it no longer holds the speed at x1, sends no more notifications, and cannot fire again until it has resolved. | |
| acquisition | New customers arriving. Organic: on their own, by word of mouth and the service's reputation; inorganic: bought, such as a marketing push. | |
| action | Something you do to the game: restart a box, resize it, set an alert rule. | |
| **[v0.6 changed]** alert | The state of one of your alert rules: resolved, firing, or firing and acknowledged. While its figure has stopped, nobody can tell. | |
| **[v0.6 changed]** alert log | The record of every alert change: each firing, resolution, acknowledgement and deleted rule, and each time a rule's figure stops or is read again, with its time and observed value. | |
| alert rule | A condition you set on a metric or a business figure, such as "database CPU above 80%", "no data from the app server" or "fewer than 9 customers". When it holds, its alert fires. | |
| bankruptcy | The loss: cash below the allowed overdraft. | |
| base churn | Customers who leave for reasons unrelated to the service's quality, such as their budget. A small, steady rate. | |
| behind | Shown beside the achieved speed once it has stayed under 90% of the target speed for 2 seconds: this computer cannot keep up. | yes |
| billing | The daily settlement at 00:00 UTC of what falls due that day: on the 1st, the subscriptions billed then, the previous month's hosting and the recurring expenses for the month starting; subscriptions on their billing dates; invoice payments when due; payroll on the month's last working day. A notice sums each day that booked anything. | |
| billing date | The day a customer pays each period: in the game, the day after they signed up (for customers there from the start, a day spread over the month), then the same day each month or year; or the 1st. | |
| **[v0.6 changed]** bound | Where run until stops if nothing stops it first (a critical alert, an offer, a reported data loss): the end of the month, or an instant you choose. Never past the game's end. | yes |
| box | One component on the map: a server, a database. | yes |
| briefing | The scenario's opening text: the company, its situation and what is expected of you. | |
| cash | Money in the bank now. | |
| churn | Customers leaving. | |
| contract segment | A segment of business customers under contract: each account pays a yearly value and decides only at its renewal. | |
| contract value | What an account pays per year (annual contract value, ACV). | |
| CPU | A box's processor, counted in vCPUs. On a gauge or in an alert rule, CPU is its utilisation: the share of its vCPUs in use. | |
| customer | Someone who pays for the service: a self-serve customer, or a business account under contract. | |
| customers not won | The sign-ups lost to poor service: prospects turned away because customers were unhappy and did not recommend the service, and a marketing push's prospects who tried it while it was failing. What an outage costs in growth, often more than in customers who leave. | yes |
| customers won | Customers who joined during the game: on their own (organic acquisition), from a marketing push, or through an offer. Not the same as customers not won. | |
| database | A box that stores the service's data and answers the server's queries. A slow or stopped database makes the whole service slow or stopped. | |
| delete | Removing an alert rule. Its alert resolves; setting the rule again is up to you. | |
| disk | A box's storage, part of its size. On a box that holds data, its use shows as DISK; when it is full, writes fail. On a site, also a part: a drive that can fail, alone or in an array. | |
| estimate | A figure the game projects rather than knows, such as next month's subscription revenue in the next 30 days: it changes if customers come or go. | |
| **[v0.6 changed]** firing | An alert whose condition holds. A critical one drops the speed to x1 and holds it there until you acknowledge it, delete its rule, or it resolves; a warning only tells you. | |
| game status | Where a game stands: waiting for its player (nobody is playing it, so its clock is stopped), being played, or ended. | yes |
| game time | The date and time inside the game, in UTC, as opposed to real time. At x100, a minute of real time is 100 minutes of game time. | yes |
| gap | A period with no data from a metric: drawn as a break in its chart, never as zero. | |
| **[v0.6 changed]** gauge | A box's readout of one figure on the map, one of its pinned graphs: its last value, and for a share a bar with a whisker over the range since the previous update. | |
| **[v0.6 changed]** held | The speed kept at x1 by a critical alert nobody has acknowledged. Faster speeds and run until come back once it is acknowledged, its rule deleted, or it resolves. | yes |
| hosting | What the provider charges for the boxes: each box's size at its monthly price. | |
| hosting charge | The ledger entry for one box's hosting, billed on the 1st for the month before. | |
| instant | One point in time: a date and a time of day, to the second, in UTC unless said otherwise. | |
| invoice | A bill the company sends an account. It is paid later, by the account's payment terms. | |
| last known | A figure kept from the last update received while the connection to the server is down. The game may have moved on since. | |
| lease | This browser's claim on a game, kept alive by its connection. Once the connection has been gone for 30 seconds, the lease expires and the game is left. | |
| leaving the game | The only way to stop the clock. Nobody plays, nothing happens, and the game resumes where it was left. | |
| ledger | The record of every money movement. | |
| local time | The time of day where a segment's customers are, from its UTC offset: it sets their busy hours. Game time stays in UTC. | |
| locked action | An action that exists in the game but is not available in this scenario, or not yet. | yes |
| marketing push | A campaign, a conference talk, a forum post: a burst of prospects who try the service. They sign up according to how it held up while they tried it. | |
| memory | A box's working memory, which holds the requests in flight; part of its size. A box that runs out restarts by itself. | |
| metric | A measured quantity over time, such as CPU or memory. | |
| monthly cost | What the service costs per month at its current setup: the hosting of every box plus the recurring expenses. | |
| MRR | Monthly recurring revenue: what all customers pay per month. | |
| **[v0.6 changed]** no data | A figure that was read and stopped arriving, for example because its box crashed. Shown as "stopped", with its last reading: not the same as zero, and not a sign of what stopped it. | |
| **[v0.6 changed]** not monitored | Something nothing reads for you, shown as such and never as zero. No line is monitored: the dots moving along the lines are decoration. | yes |
| **[v0.6 changed]** notice | A message from the game itself, with a severity: customers lost or won, a bill, an action finished. Not an alert: you do not set notices. An offer or a reported data loss also drops the speed to x1 once. | yes |
| objective | A condition the scenario sets for winning, such as "at least 8 customers on 2027-03-01". Some are judged at an instant, others must hold over a period. Accepting an offer can add one. | |
| objective status | Where an objective stands: pending during play, then met or failed, or unresolved when the game ended before it could be judged. | |
| offer | A deal or a proposal put to you, with its terms, its requirements and a deadline to answer: accept or decline. Accepting can bring an account, a segment, a marketing push, an objective, or unlock actions and sizes. Unanswered, it lapses. | yes |
| outlook | The account manager's read of an account's coming renewal, given 30 days before it: on track or at risk. | yes |
| overdraft | How far below zero cash may go before bankruptcy. | |
| payment terms | How many days an account has to pay an invoice: net 60 means 60 days. | |
| payroll | Salaries. In the game, a recurring expense paid on the last working day of the month. | |
| prospect | Someone who might become a customer, reached by a marketing push or by word of mouth, not yet signed up. | |
| receivable | Money invoiced and not paid yet: owed to you, not cash. | |
| recurring expense | A fixed monthly cost other than hosting, such as tools, rent or a salary: paid on the 1st for the month starting, or, for payroll, on the last working day of the month. | |
| refund | Money paid back to a self-serve customer who left unhappy: one month's price. | |
| released | The end of a hold on the speed: the alert acknowledged, its rule deleted, or the alert resolved. The speed stays at x1 until you choose another. | yes |
| renewal | The date a contract ends and the account decides whether to sign again. An account that does not renew leaves. | |
| resize | Moving a box to a bigger or smaller size. The box is down while it restarts. | |
| resolved | An alert whose condition no longer holds. It can fire again. | |
| restart | Turning a box off and on again. It serves nothing while it boots and loses the requests in flight; it clears a crashed or stuck box, not the cause. | |
| result | What the game reports when it ends: won or lost and why, the objectives' status; per segment the customers won (on their own, from a marketing push or through an offer), lost by cause and not won, and MRR; per contract segment the accounts renewed, lost and pending; cash. | |
| review | Opening an ended game's result and its final game screen, read-only. | yes |
| **[v0.6 changed]** run until | The fastest speed: as fast as the machine allows, until a critical alert fires, an offer arrives, a data loss is reported or its bound is reached (the end of the month, or an instant you choose); then back to x1. | |
| scenario | One game's setup: the company, its customers, its starting architecture, its budget and its objectives. | |
| segment | A group of customers sharing a price, a usage pattern and expectations. | |
| self-serve | A segment whose customers sign up and pay by card on their own, without a sales contract, and can cancel any time. | |
| server | A box that runs the service's code and answers the customers' requests. | |
| severity | How serious a notice is: info, warning or critical. | |
| signal | What a business hears of its service without monitoring: support tickets, social mentions, refund requests. Each arrives some time after the trouble. | yes |
| size | A box's hardware: vCPUs, memory, disk, and its monthly price. | |
| social mentions, social spike | What people post publicly about the company. A spike is a burst well above the usual level, minutes after an outage people notice. | |
| speed | How many game seconds pass per real second, from x1 to x10,000. The target speed is the one you set; the achieved speed is what the machine delivered. | |
| subscription | A self-serve customer's paid plan, monthly or, as an annual plan, yearly. Cancelling it is churn. | |
| subscription revenue | The ledger entry for what a segment's customers pay at a billing: on the 1st, the customers present times the monthly price; with billing dates, the customers whose day it is and those who joined since the previous billing, each paying a period up front. | |
| support ticket | A customer's request for help, such as "I can't save my invoice". Support tickets arrive some time after customers suffer: a signal you get without monitoring. Not the same as a repair ticket, which your company opens with a supplier. | |
| term | The length of a contract, such as 12 months, from its start to its renewal. | |
| unbilled hosting | Hosting used this month and not billed yet. It is billed on the 1st. | |
| user | One person using the service. A self-serve customer is one user; an account has many. | |
| utilisation | The share of a box's capacity in use, such as CPU at 88%. | |
| vCPU | A virtual CPU: one share of a physical processor that a cloud provider rents out. A size's processing power is counted in vCPUs. | |
| watching | Opening, read-only, a game another client is playing on this machine. | yes |

- **Other forms.** The `forms` of the entries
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
  "support tickets"; user: "users".
- **Support ticket forms.** Support ticket's forms
  no longer hold the bare "ticket" and "tickets": the filter still
  finds it, and the repair ticket, by "ticket" in their terms.
- **Sites and hardware entries.** The terms of the
  lexicon's "Sites and hardware" section that a screen shows, "site"
  from its architecture words, and the money words they bring. Each
  key matches its lexicon cell by the Lexicon test (The Glossary File):
  "attended" matches "attended (site) **(game)**", "RAID, array" the
  cell as written, and "service life, expected retirement date" the
  cell as written, so a screen that marks "Expected retirement" names
  that key. The definitions, verbatim, in the same columns:

  | Key | Definition | Game |
  |---|---|---|
  | asset inventory | The parts your company owns, site by site, with their install dates. | |
  | attended | A site where someone can see the hardware: you are there, or it has remote hands. Part statuses are known there; elsewhere they are not, unless a sensor reports them. | yes |
  | business hours | A site's working hours, by default 09:00 to 18:00 local time, Monday to Friday: the clock most repairs run on. | |
  | contractor | A technician hired for one repair and paid per intervention. In the game, they act at once, at the site's contractor cost. | |
  | degraded | An array with a failed disk that still works, with no margin left: the next failure loses it. | |
  | failure curve | How a part model's failure rate changes with age, in age bands: often flat for years, then rising as it wears out. | |
  | failure rate | The annualised failure rate (AFR): the share of parts of a model that fail per year, such as 1.3% for hard drives. | |
  | failure-rate preset | The set of failure curves a scenario uses: modern (recent fleet data, the default) or harsh (older field studies). | yes |
  | hardware purchase | The ledger entry for parts ordered: the price times the count, booked when you place the order. | |
  | install date | When a part was installed. | |
  | internet line | A site's connection to the internet, rented from an internet service provider (ISP). When it fails, the site is offline: unreachable from outside, though it still works inside. | |
  | known incident | A repair ticket's outcome when the supplier has an incident on its side, such as a network outage: nothing to fix at your end. The repair ticket closes when the incident ends. | |
  | landlord | Whoever runs shared premises and their network. | |
  | lead time | How long an order takes to arrive. Longer in a parts shortage. | |
  | lost array | An array that has lost more disks than it tolerates: the server is down until the disks are replaced and the system reinstalled. | |
  | network outage | A site's internet connection not working though its own line is fine: the provider's or the landlord's network is down. | |
  | next business day | A response by the end of the next working day; in the game, 9 business hours. | |
  | no fault found | A repair ticket's outcome when the supplier finds its part working. | |
  | office | A site in your company's own office: its own switch, its own internet line, its own power, and you as the technician. | |
  | offline | A site nobody outside can reach: its internet line or its provider is down. | |
  | on site | Physically at a site. You are on one site, travelling to one, or elsewhere. | |
  | part | One piece of hardware actually installed: a disk, a power supply, a switch, an internet line, a UPS. | |
  | part model | One kind of part you can buy, such as "4 TB NAS hard drive", with its price and figures. | |
  | parts shortage, scarce parts | A period when some parts are hard to get: dearer, slower to arrive, or not for sale. | |
  | power cut | The utility's power stopping at a site, for minutes or hours. | |
  | power supply | The part that powers a server. A server with two keeps running when one fails. | |
  | RAID, array | Several disks working as one, so that one can fail without losing the data. RAID 1 mirrors the disks; RAID 5 spreads the data with parity and survives one failure. One disk alone is single. | |
  | rebuild | Copying the data onto a replacement disk to make an array whole again. It takes hours and reads every other disk. | |
  | remote hands | A technician at the site who acts for you when you are not there, paid per intervention. A site has them or not. | |
  | repair ticket | A request your company opens with a supplier to fix something: the ISP for a line, the landlord for their network, the vendor under a support contract. You open and follow it in the supplier interface: open, then fixed, no fault found, or known incident. Not the same as a support ticket, which is a customer's. | |
  | runtime | How long a UPS's battery holds the load. | |
  | service fee | The ledger entry for a monthly service: an internet line, a support contract. Billed on the 1st for the month starting. | |
  | service life, expected retirement date | How long a part is expected to serve, and the date it should be replaced by: its install date plus its service life. | |
  | shared premises | A site in somebody else's building, such as an incubator or a coworking space: the network belongs to the landlord, who repairs it on their own schedule. | |
  | shop | The part models you can buy now. More are listed under "More", with the reason they cannot be bought yet. | yes |
  | site | Where hardware physically stands: your office, or shared premises. A box with no site is rented from a provider (the cloud). | |
  | spare | A part kept on the shelf at a site, to swap in at once. It costs money while it waits. | |
  | supplier | Someone your company buys a service from and can open a repair ticket with: the landlord, an ISP, a hardware vendor. | |
  | supplier interface | Where you open repair tickets with your company's suppliers and follow them: the Suppliers drawer. | yes |
  | support contract | A paid service from a hardware vendor: failed parts of a covered server replaced, part and labour, within its response time, such as next business day. | |
  | switch | The network device that connects the machines at a site. When the only one fails, every box behind it is unreachable. | |
  | travel cost | What a trip to a site costs, booked when you set off. | |
  | unrecoverable read error | A sector a disk cannot read back (URE). During a rebuild, one can lose the whole array. | |
  | unreachable | A box that is running but that nobody can reach through the network. From afar it looks the same as a crashed box: no data. | |
  | UPS | Uninterruptible power supply: a battery that keeps a site running through a power cut, for its runtime. Its battery wears out in 3 to 5 years. | |
- **Sites and hardware forms.** The `forms` of the
  entries above: contractor: "contractors"; failure rate: "AFR";
  failure-rate preset: "preset", "modern", "harsh"; hardware purchase:
  "hardware purchases"; install date: "installed"; internet line:
  "internet lines", "ISP line", "line"; lead time: "lead times"; lost
  array: "lost"; next business day: "NBD"; on site: "on-site"; part:
  "parts"; part model: "model", "models"; parts shortage, scarce
  parts: "shortage", "parts shortage", "scarce parts"; power cut:
  "power cuts", "on battery", "power off"; power supply: "power
  supplies", "PSU"; RAID, array: "array", "arrays", "RAID 1", "RAID
  5", "single disk"; rebuild: "rebuilding", "rebuilds"; repair
  ticket: "repair tickets"; known incident: "known incidents";
  supplier: "suppliers"; supplier interface: "Suppliers drawer";
  service fee: "service fees"; service
  life, expected retirement date: "expected retirement",
  "retirement", "service life"; site: "sites"; spare: "spares",
  "spare part", "on the shelf"; support contract: "support
  contracts"; switch: "switches"; travel cost: "travel";
  unrecoverable read error: "URE", "unreadable sector".
- **More boxes entries.** The terms v0.5's map, lanes
  and Box tab mark. Their lexicon cells are marked **(later)** until
  v0.5 is built; the build's lexicon change removes the mark, which the
  Lexicon test needs. Keys as the lexicon writes them; definitions, in
  the same columns:

  | Key | Definition | Game |
  |---|---|---|
  | circular dependency | Two boxes that each depend on the other, directly or round a loop: one calls a box that calls back into it. Its load is counted twice on the box that appears twice. | |
  | data size | How much data a box holds. It grows with every write; when the disk is full, writes fail and reads go on. | |
  | disk usage | The share of a box's disk capacity its data fills, a basic host metric. | |
  | internal traffic | Load the service puts on itself rather than a customer's request: scheduled jobs, batch work, syncs. Customers feel it only through the boxes it slows. | |
  | lane | One traffic source's traffic along the lines of its call tree: a journey's, a segment's, an internal workload's or a third party's. Without monitoring you know it exists and its route, nothing about its volume. | yes |
  | lanes view | The map's view that draws each line as the lanes crossing it, with the list of lanes and their routes. | yes |
  | NAS | Network-attached storage: a box on a site holding disks and serving files over the local network; the on-site counterpart of object storage. | |
  | object storage | Storage for whole files reached over the network rather than as a disk, billed per GB stored per month. The usual home for backups and static files. | |
  | third party | A service run by someone else that your service depends on or that sends it events, such as a payment provider. Events it sends that your service cannot accept are lost. | |
- **More boxes forms.** circular dependency: "calls
  back"; data size: "data"; disk usage: "DISK", "disk"; internal
  traffic: "internal"; lane: "lanes"; lanes view: "Lanes"; third party:
  "third parties", "inbound events".
- **[v0.6 new]** **Observability entries.** The terms the observability
  window, the strip and the map mark. The lexicon cells marked
  **(later)** lose that mark when v0.6 is built, which the Lexicon test
  needs, and "logged error" and "logged warning" need their entries
  there. Definitions, in the same columns:

  | Key | Definition | Game |
  |---|---|---|
  | critical alert | An alert to act on now: it tells you, drops the speed to x1 and holds it there until you acknowledge it, delete its rule, or it resolves. | |
  | error rate | The share of requests that fail. | |
  | **[v0.6 changed]** latency / response time | How long a request takes to be answered. For customers, the whole wait; for one box, the time spent in it, without the boxes it calls. | |
  | logged error | A line the software wrote to its log to say that something failed. Only their number is shown. | |
  | logged warning | A line the software wrote to its log because it answered, but more slowly than it should. Only their number is shown. Not a warning alert, which you set. | |
  | monitoring | Collecting figures and raising alerts on conditions known in advance. | |
  | observability | Being able to understand what a system is doing from what it emits, including problems nobody expected. Wider than monitoring. | |
  | outside check | A test request sent to the service from outside, on a schedule: it sees what customers see, even when every box looks healthy. | |
  | pinned graph | A graph you keep at hand for a box, three at most. The default pinned graphs apply to every box you have not chosen for. | yes |
  | warning alert | An alert to look at soon: it tells you and leaves the speed alone. | |
- **[v0.6 new]** **Observability forms.** critical alert: "critical";
  error rate: "errors"; latency / response time: "response time",
  "latency"; logged error: "logged errors"; logged warning: "logged
  warnings"; monitoring: "monitored"; no data: "stopped", "figure
  stopped"; pinned graph: "pinned graphs", "pin", "pins", "default pins";
  warning alert: "warning".
- **Durability entries.** The terms the durability
  part's screens show: the Box tab's backups part, the policy editor,
  the restore dialog, the map's restore and encrypted rows, the
  durability notices and the ledger's new kinds. As for the more boxes
  entries, the lexicon cells marked **(later)** lose that mark when
  v0.5 is built, which the Lexicon test needs. Keys as the Lexicon test
  matches them ("server image" matches "server image (image backup)
  **(later)**", "full backup / incremental backup" and "logical backup
  (dump) / physical backup" the cells as written); definitions, in the
  same columns:

  | Key | Definition | Game |
  |---|---|---|
  | 3-2-1 rule | Keep 3 copies of your data, on 2 kinds of media, 1 of them off site. | |
  | backup | A copy of data taken at a point in time, kept so you can restore it after a loss. Off site when it is stored away from the main site. | |
  | backup destination | Where a backup policy writes its copies: object storage, another database, the box itself, or removable disks. A policy has one to three, in order. | |
  | backup run | One run of a backup policy. Its report says when it started and ended, its size, and whether it succeeded or failed and why. A broken backup reports success all the same. | |
  | courier | Someone paid to carry removable disks between sites, at the site's travel time and cost. | |
  | egress | Data leaving the cloud for a site, billed per GB once the month's free allowance is used. Data going into the cloud, or moving within it, is free. | |
  | encrypted | A box ransomware has encrypted: down, and only restoring its image or reinstalling it brings it back. A restart does not. | yes |
  | full backup / incremental backup | A full backup copies all the data; an incremental copies only what changed since the previous copy: smaller and faster, but restoring it needs the full copy and every incremental after it. | |
  | log segment | One piece of a database's change log, shipped every minute or so by a continuous backup; a point-in-time recovery replays them. | |
  | logical backup (dump) / physical backup | A logical backup exports the data as statements: cheap to take, slow to restore, since every index is rebuilt. A physical backup copies the database's files, restored at the speed of the disks and the network. | |
  | object lock | A setting on copies in object storage that stops anyone deleting or changing them until it expires: not a mistake, not an attacker using your company's credentials. | |
  | point-in-time recovery | Restoring data to a moment you choose, from a full copy plus the log of every change after it. | |
  | policy | A standing rule you set: a backup policy says what to copy, when, where, for how long, and shows what it will cost before you save it. | |
  | policy estimate | What a backup policy will cost and give, worked out before you save it: space at each destination, money per month, egress, the load on disks and lines, the restore time and the worst-case RPO. An estimate, from what you can see. | yes |
  | proved copy | A copy a restore test has restored successfully. A copy is proved, failed its test, or untested; an untested copy restores more slowly and may turn out unusable. | |
  | ransomware | An attack that encrypts or deletes a company's data and every copy it can reach, then asks for money. Only copies under an object lock, or on disks carried off site, survive it. | |
  | removable disk | A disk a backup writes and that can be taken out of its box. Carried to another site, it is offline, out of an attacker's reach and away from a fire; left in its box, it is online like any other copy. | |
  | restorable window | The span of times a continuous backup can restore to: from its oldest full copy to its last log segment shipped. | |
  | restore | Putting data back from a copy: everything as at the copy (losing what was written since), only what was lost, or as at a chosen moment. What backups are for. | |
  | restore test | Restoring a copy into another box, where it harms nothing, to prove it works and to learn how long a real restore takes. | |
  | restoring | A box a full, point-in-time or image restore is writing into: it serves nothing until the restore ends. A partial restore leaves the box serving. | yes |
  | retention | How long copies are kept before they are deleted: how far back you can restore, and how much storage the copies use. | |
  | RPO | Recovery point objective: how much recent data you can afford to lose, as time. The achieved RPO of a restore is the time, and the data, lost since the copy it used. | |
  | RTO | Recovery time objective: how long you can afford to be down. The achieved RTO of a restore is the time from the loss to the service back. | |
  | server image | A copy of a server's installed state, restored to bring back a lost or encrypted server faster than installing it again. A database's image holds no data. | |
  | service tier | The protection the business asks of a piece of data, as an RPO target and an RTO target. Matching each data to its tier is the skill; protecting it more is a cost. | |
- **Durability forms.** backup: "backups", "backed up",
  "back up"; backup destination: "destination", "destinations";
  backup run: "run", "runs", "last run", "next run"; courier:
  "couriers", "carried"; egress: "Egress"; encrypted: "ENCRYPTED",
  "encryption"; full backup / incremental backup: "full",
  "incremental"; log segment: "log segments"; logical backup (dump) /
  physical backup: "dump", "logical", "physical"; object lock:
  "locked", "locked until"; point-in-time recovery: "PITR", "point in
  time"; policy: "backup policy", "policies"; policy estimate:
  "estimate"; proved copy: "proved", "PROVED", "untested",
  "UNTESTED", "failed test", "FAILED TEST", "copy", "copies";
  ransomware: "ransom note"; removable disk: "removable disks",
  "carried disk"; restore: "restores", "full restore", "partial
  restore"; restore test: "test", "tests", "Testing a copy"; restoring:
  "Restoring"; retention: "kept for"; RPO: "achieved RPO", "worst-case
  RPO", "RPO target"; RTO: "achieved RTO", "restore time", "RTO
  target"; server image: "image", "image restore"; service tier:
  "tier", "targets".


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
    clock, the title button (which opens the briefing), "Suppliers"
    ("supplier" is marked in its drawer), "Terms",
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
    ([screens/game](../game/handoff.md#map), Map: Map key):
    **[v0.6 changed]** "no data" on "stopped", "not monitored", "critical alert"
    on "critical", "warning alert" on "warning", and "acknowledge" on
    "acknowledged".
    Nothing inside the SVG: a site frame's head (its kind, name, local
    time, "YOU ARE HERE", its gear and power marks) carries none. The
    location chip carries none either: when it names a site it is a
    button, and "You: elsewhere" is a state mark. Their words ("site",
    "office", "shared premises", "on site", "switch", "internet line",
    "UPS", "power cut") are marked in the Site tab and listed in the
    drawer.
  - **[v0.6 changed]** **Notices strip.** "notice" on the strip's
    heading "Notices"; "unreachable" on "Could not reach" in an
    action's failure notice, "Could not reach App server."
    ([screens/game](../game/handoff.md#notice-wording),
    Notice Wording: action_failed), on each such row, since rows come
    and go. Never next to a box's "stopped": a box the player cannot
    reach and a box that is down read the same, and a term there would
    hint at which.
  - **Rail summary.** Its four labels: "customer" on "Customers", "MRR"
    on "MRR", "cash" on "Cash", "monthly cost" on "Monthly cost"; and
    "overdraft" on the word "overdraft" in the cash stat's sub-line.
  - **Rail objectives.** "objective" on the heading "Objectives".
- **Box details** ([screens/box-details](../box-details/handoff.md)):
  - **[v0.6 changed]** **Box tab.** "box" on "box" in the empty text "No box selected.";
    "action" on the
    actions heading "Actions"; "locked action" on the inert "More
    actions locked" entry (it is not a control); "alert rule" on "alert
    rules" in the no-rule line "No alert rules on this box." (with
    rules, that line is a link and carries none); "size" on the "Size"
    heading; "vCPU" on the specs' "vCPU" label.
  - **[v0.6 new]** **Box tab pins.** "pinned graph" on the heading
    "Pinned graphs". The graphs' names carry none (they are buttons).
  - **Box tab hardware.** In the Hardware part, for a
    box on a site (the Box tab is one panel, so each term once, after
    the v0.3 marks above): "office" or "shared premises" on the kind in
    the site line; "RAID, array" on the array's level words ("RAID 1");
    on the first part row of each kind, its kind word ("disk" on
    "Disk", "power supply" on "Power supply"); on the first part row's
    More info, "install date" on "Installed", "service life, expected
    retirement date" on "Expected retirement", "failure curve" on
    "Failure curve"; in the Rebuild array hint, "rebuild" on "A
    rebuild" and "unrecoverable read error" on "unreadable sector".
    The status chips and the array's state chip carry none ("degraded",
    "rebuild", "lost array" are in the drawer); "Open site", "Rebuild
    array" and "Install a part" are controls.
  - **Resize dialog.** None: its title is the action's label as the
    server words it ("resize" is in the drawer).
  - **Backups part and its dialogs.** The Box tab's
    backups part, the policy editor
    ([screens/backup-policy](../backup-policy/handoff.md)) and the
    restore dialog ([screens/restore](../restore/handoff.md)) each
    mark the durability entries they show, once per panel (each dialog
    is a panel of its own), on the headings and field labels their
    handoffs place them on. A copy's state chip ("● PROVED", "○
    UNTESTED", "◆ FAILED TEST"), the box's "◆ ENCRYPTED" chip, a
    run's reported result, the estimate's figures and the restore
    dialog's summary sentence carry none: they are chips, values, or
    text rewritten on every choice. The map's restore and encrypted
    rows carry none either (not inside the map's SVG).
- **Site** ([screens/site](../site/handoff.md)):
  - **Site tab.** Each term once in the panel, on its first heading or
    label, as the Site tab places them (Components and Content: Terms):
    office or shared premises, attended, on site, remote hands,
    contractor, landlord, UPS, runtime, power cut, switch, internet
    line, RAID, array, rebuild, spare, lead time, repair ticket, install
    date, service life, expected retirement date (on "Expected
    retirement"), failure curve and shop; and on the first part row of
    each kind its kind word (disk, power supply, switch, internet line,
    UPS). The kind tag, the status, array, power and attended chips,
    the "LANDLORD'S" and "REPAIR TICKET" tags, and the shop's model
    names and figures carry none.
  - **Repair form.** In the Site tab and the Box tab alike: "part" on
    "Part" in the install form's label "Part to install". Nothing else:
    each doer option is a radio's label, a control ("remote hands" and
    "contractor" are marked in the Site tab's help part and on the
    briefing), and the summary sentence is rewritten on every choice,
    so a tip in it would vanish under the pointer.
- **Costs** ([screens/costs](../costs/handoff.md)):
  - **Costs tab.** "monthly cost" on the heading "Monthly cost";
    "hosting" on the hosting table's caption "Hosting"; "recurring
    expense" on the expenses table's caption "Recurring expenses";
    "unbilled hosting" on its heading "Unbilled hosting"; "ledger" on
    the ledger's heading "Ledger".
    - **Costs tab owned hardware.** "service fee" on the
      service fees table's caption "Service fees", when it shows. The
      ledger's kind cells ("Hardware purchase", "Travel", "Remote hands
      fee", "Contractor fee", "Service fee") are values and carry none:
      their terms are in the drawer.
    - **Costs tab durability.** The ledger's kind cells
      "Storage", "Egress" and "Courier" are values and carry none:
      "egress" and "courier" are in the drawer.
- **Customers and cash**
  ([screens/customers-and-cash](../customers-and-cash/handoff.md)):
  - **Customers tab.** "customer" on its heading
    "Customers"; "segment" on the heading "Segments"; "MRR" and "cash"
    on their headings; "overdraft" on the "Overdraft" label;
    "bankruptcy" on "Bankruptcy" in the bankruptcy sentence. From
    v0.3: "account" on a contract segment's "Accounts" heading; on the
    panel's first account only, "user" on "Users", "contract value"
    on "Contract value", "term" on "Term", "invoice" on "Invoicing"
    and "payment terms" on the "net …" words; "support ticket" on
    "Support tickets" in "Support tickets, last hour"; "social
    mentions, social spike"
    on the heading "Social mentions"; "receivable" on the heading
    "Receivables"; in the first contract segment's accounts hint,
    "outlook" on "outlook"; in the next 30 days' hint, "estimate" on
    "estimates". The segment's MRR row, the local time row, the next
    30 days' heading, the kind tags ("SELF-SERVE": self-serve is
    marked on the result page and listed in the drawer), the outlook
    chips and the estimate marks carry none.
- **Offers** ([screens/offers](../offers/handoff.md)):
  - **Offers tab.** "offer" on "offers" in the heading "Open offers",
    once for the panel. The cards' text, effects and chips carry none:
    they are the server's words or state marks.
- **Alert rules** ([screens/alert-rules](../alert-rules/handoff.md)):
  - **[v0.6 changed]** **Alerts section.** "alert rule" on the heading "Alert rules"; "alert",
    "resolved", "firing", "acknowledge", "critical alert" and "warning
    alert" in the states key; "held" on
    "Holds" in the first rule's hold line; "alert log" on the Log view's
    heading "Alert log".
- **[v0.6 new]** **Observability window** ([screens/observability](../observability/handoff.md)):
  - **Graphs section.** "observability" on the window's heading; on a
    box's cards, each figure's word once, on its graph's name: "CPU",
    "memory", "disk usage", "response time", "error rate", "logged
    error", "logged warning"; "outside check" on its own; "not monitored"
    on the not-monitored line. The All boxes table's heads carry none.
  - **Monitoring section.** "monitoring" on the heading "Your
    monitoring"; "outside check" in the first offer that has it. The
    figures' names in the lists carry none.
- **[v0.6 new]** **Backup overview** ([screens/backup-overview](../backup-overview/handoff.md)):
  - **Backups section.** "backup" on the heading "Backups"; "RPO" and
    "RTO" on the first tier line; "3-2-1 rule" on the first data's counts.
- **Briefing** ([screens/briefing](../briefing/handoff.md)):
  - **Briefing page and drawer.** "briefing" on the
    "Briefing" heading; "customer" on the "Customers" heading;
    "segment" and "local time" in the Customers lead "Each segment
    keeps its own local time."; "objective" on the "Objectives"
    heading; on the page only, "scenario" on the eyebrow "Scenario".
    The briefing's own text and the segment lines carry none.
    - **Briefing sites.** With sites: "site" on the
      "Sites" heading; "on site" in the Sites lead; on the page and in
      the drawer, on the first site's facts, "remote hands" on "Remote
      hands" and "contractor" on "Contractor". The site lines (the kind
      words included) carry none.
- **Home** ([screens/home](../home/handoff.md)):
  - **Games list.** "game status" on the column head "Status"; "game
    time" on the column head "Game time". The status chips and lines
    carry none, and "Watch" and "Review" are controls ("lease",
    "watching" and "review" are in the drawer).
  - **Scenarios.** "scenario" on the heading "Scenarios".
- **Result** ([screens/result](../result/handoff.md)):
  - **Result page.** "result" on the eyebrow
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
    - **Result owned hardware.** When the result gives
      them: "hardware purchase" on "Hardware purchases"; "travel cost"
      on "Travel"; "remote hands" on "Remote hands" and "contractor" on
      "contractor" in "Remote hands and contractor fees"; "service
      fee" on "Service fees".
- **Suppliers** ([screens/suppliers](../suppliers/handoff.md)):
  - **Suppliers drawer.** The drawer is one panel: each term once, on
    its first place in reading order. "supplier" on the heading
    "Suppliers"; "repair ticket" on "repair ticket" in the lead;
    "business hours" on the first card's "Business hours" label;
    "support contract" on "support contract" in the first vendor
    card's covers line; "no fault found" on "no fault found" in the
    first thread line "Closed: no fault found"; "known incident" on
    "Known incident" in the first known incident thread line. The kind
    tags, the "REPAIR TICKET" tags, the status chips (their words are
    defined by the thread lines and the drawer), the supplier names,
    the server's clock words, and the controls ("New repair ticket",
    "Send repair ticket", "Show all …") carry none.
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
