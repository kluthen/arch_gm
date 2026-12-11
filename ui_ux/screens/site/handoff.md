# Site: handoff

> **New in v0.4.**

The rail's first tab panel in `rail-tabs`
([screens/game](../game/handoff.md#tab-switching)) when a site is
selected on the map: the tab then reads "Site" (the game screen owns the
tab bar, the selection and the switch). The panel shows the selected
site: where the player is and going on site, the help the site has, its
power, its network gear, its boxes and their parts, its spares and
orders, its repair tickets, and the shop. The steps around it (going on
site, swapping, ordering, opening a repair ticket, installing, and their
notices) are in [flows/repair-hardware](../../flows/repair-hardware/handoff.md).
The [Part Row](#part-row) and [Repair Form](#repair-form) sections are
the one specification of a part's row and its repair form, used here and
by the Box tab's hardware part ([screens/box-details](../box-details/handoff.md)).
Reasoning: [intent.md](intent.md).

Example data throughout: the office `office`, "The office", offset
+01:00, business hours 09:00 to 18:00, travel 40 min and $6.00, no
remote hands, a contractor at $180.00; its switch `sw1` and internet
line `line1`; the box `app`, "App server", a RAID 1 of the disks `d1`
and `d2` (4 TB NAS hard drives) and the power supply `p1`; one 4 TB NAS
hard drive on the shelf.

## Layout Tree

```
tabpanel "Site"                     (rail-tabs; scrolls in .layout-rail-scroll)
└─ site-details                     (section, aria-labelledby site-title)
   ├─ site-status                   (div role="status", .visually-hidden: this tab's answers)
   ├─ site-head                     (.site-head .panel)
   │  ├─ .spread
   │  │  ├─ .cluster
   │  │  │  ├─ kind-tag             (.kind-tag "OFFICE" | "SHARED PREMISES")
   │  │  │  ├─ site-title           (h2, .panel-figure)
   │  │  │  └─ site-id              (.data .ink-2)
   │  │  └─ deselect                (.btn .btn-quiet .btn-sm)
   │  ├─ site-clock                 (p .site-head-time: local time, offset, business hours)
   │  └─ attended                   (.cluster: .chip .chip-neutral "◉ ATTENDED" + span .text-sm
   │                                 .ink-2 reason; only when attended)
   ├─ site-listing-error            (.load-error; only while the listing's read has failed)
   ├─ site-where                    (.panel .stack)
   │  ├─ .panel-head h3 "Where you are" (on site, a term, in its accessible description)
   │  ├─ where-line                 (p .data, tabindex -1)
   │  ├─ go-on-site                 (.btn; only when the listing offers it) + .field-hint
   │  ├─ reconnect-hint             (.field-hint; while reconnecting, unreachable or connecting)
   │  └─ where-refusal              (div aria-live="polite": p.field-error when refused)
   ├─ site-help                     (.panel .stack)
   │  ├─ .panel-head h3 "Help on this site"
   │  ├─ dl.facts                   (Remote hands | Contractor)
   │  └─ landlord-line              (p .text-sm; shared premises only)
   ├─ site-power                    (.panel .stack)
   │  ├─ .panel-head               (div: h3 "Power", then .panel-head-state: quiet text or a chip)
   │  ├─ battery-line               (p .data; on battery: battery_ends)
   │  ├─ .part-row                  (the UPS; see Part Row) | no-ups (p .text-sm)
   │  └─ free place row             (.part-row; when the listing offers only UPS models to install)
   ├─ site-network                  (.panel .stack)
   │  ├─ .panel-head h3 "Network"
   │  ├─ .part-row ×switch, ×line   (see Part Row; "LANDLORD'S" tag on shared premises)
   │  ├─ free place row             (.part-row; when the listing offers an install on the site)
   │  └─ network-none               (.empty-state; no switch, no line)
   ├─ site-boxes                    (.panel .stack-lg; absent when no box stands on the site)
   │  ├─ .panel-head h3 "Boxes on this site"
   │  └─ section.stack ×box         (aria-labelledby its h4)
   │     ├─ .spread: h4.block-head box label | open-box (.link "Open box")
   │     ├─ .array-summary          (level, disk count, state chip from `state`; a rebuild's or reinstall's .progress and end from the box's `action`)
   │     ├─ .part-row ×disk, ×psu   (see Part Row)
   │     └─ free place row          (.part-row; a free PSU bay the listing offers)
   ├─ site-stock                    (.panel .stack)
   │  ├─ .panel-head h3 "Spares and orders"
   │  ├─ h4.group-head "On the shelf"  + ul: .stock-row ×model | .empty-state
   │  └─ h4.group-head "Orders in transit" + ul: .stock-row ×order | .empty-state
   ├─ site-tickets                  (.panel .stack)
   │  ├─ .panel-head h3 "Repair tickets"
   │  ├─ ul: .repair-ticket ×open ticket | .empty-state
   │  │  ├─ .repair-ticket-head     (.kind-tag "REPAIR TICKET", .repair-ticket-title: part + span.ink-2
   │  │  │                           supplier, span.chip.ticket-status)
   │  │  ├─ p.repair-ticket-due     (the wait)
   │  │  └─ .btn .btn-quiet .btn-sm "Open in Suppliers" (last in the row, start-aligned;
   │  │                              opens the Suppliers drawer at this ticket)
   │  └─ tickets-open-all           (.btn .btn-quiet .btn-sm .tickets-open-all "Open in Suppliers":
   │                                 the drawer's top; start-aligned, content-width;
   │                                 only when the view lists a supplier)
   ├─ action-locked                 (.panel holding p .ink-2; only when more_locked)
   └─ site-shop                     (.panel .stack-lg; see Shop)
      ├─ .panel-head h3 "Buy parts for The office"
      ├─ section.stack ×kind        (h4.group-head: Disks | Power supplies | Switches | UPS | Internet lines;
      │                              the shop's models whose sites include this site)
      │  └─ .shop-item ×model       (label, .shop-item-figures, price, lead time, .failure-curve, Order…)
      │     └─ .order-form          (only while ordering, under Order…)
      ├─ .shop-more-toggle          (aria-expanded; absent when no model is marked more)
      └─ .shop-more-list            (hidden until expanded: .shop-item[data-mark="more"] ×model)
```

- **Order.** Fixed: which site and its time, where the player is and
  the way there, who can help and at what cost, then the site's parts
  from the outside in (power, network, boxes), then what is on the
  shelf and on its way, what suppliers are fixing, and the shop last.
  At an incident the player reads down to the failed row and acts
  there; the shop is for planning and for a missing spare.
- **One scroll.** The whole panel scrolls inside `.layout-rail-scroll`;
  no part scrolls on its own. A repair form or an order form opens in
  place and pushes what follows down; nothing overlays the rail.
- **One form at a time.** At most one `.repair-form` or `.order-form`
  is open in the panel; opening another closes the open one as its
  Cancel does.

## Components and Content

- **Data sources.** The site, the player's location, the asset
  inventory (parts, arrays, power, spares, orders), the repair tickets
  from the view's `tickets` (those whose part stands on this site) with
  their supplier's label from the view's `suppliers`, and the shop from
  the player view (`GET /v1/games/{id}` and the stream);
  the actions from the listing (`GET /v1/games/{id}/actions`), its
  entries whose `target_kind` is `site` and whose `target` is this
  site, whose `target_kind` is `part` and whose part stands on this
  site, and the install entries targeting a box on this site. Every
  delay, cost, price, lead time, date and status is the server's;
  amounts per [screens/game](../game/handoff.md#formats) (Formats:
  Amount). The panel holds no figure the server did not send, and
  computes no total, no status and no judgement of a date.
- **Instants and waits.** An instant the player waits for (a trip's
  arrival, a rebuild's end, an order's arrival, a repair ticket's
  expected time, the battery's end) is written in the rail's form of
  [screens/game](../game/handoff.md#formats) (Formats: Wait): its verb,
  the instant (a Short time on the clock's game day, a Minute instant
  otherwise), " · " and the time left, recomputed from the instant and
  the clock as the offers' time left is (display only): "arrives
  11:22:00 UTC · 40 min left". The " · " and the time left sit in one
  `span.wait-left`, kept on one line, so a narrow line breaks before
  it, never inside it. Once the instant is past, the time
  left goes and the instant stays; "overdue" shows only when the
  server says so. The examples below are at that format's clock, Mon
  2027-02-08 10:42:00 UTC.
- **Terms.** Each game term is a `.term` with its lexicon definition,
  marked once in the panel, on its first heading or label (on site in
  the accessible description of the "Where you are" heading, as the
  shop on its heading): office,
  shared premises, attended, on site, remote hands, contractor,
  landlord, UPS, runtime, power cut, switch, internet line, array,
  rebuild, spare, lead time, repair ticket, install date, expected
  retirement date, failure curve, shop.
- **Locked entry.** When the listing's `more_locked` is true:
  `action-locked`, a `.panel` holding `p .ink-2` "⋯ More actions
  locked", so it has the panels' inset, as in the Box
  tab ([screens/box-details](../box-details/handoff.md#components-and-content):
  Locked entry), after the repair tickets and before the shop.

### Head

- **Kind tag.** `.kind-tag` from the site's kind: `office` "office",
  `shared` "shared premises" (the uppercase is the class's); any other
  kind shows its id. Marked as a term in the tag's accessible
  description.
- **Title.** `h2` in `.panel-figure`: the site's label ("The office").
- **Site id.** `.data .ink-2`: the site's id ("office"), as alert rules
  name it.
- **Deselect.** `.btn .btn-quiet .btn-sm` "Deselect", `aria-label`
  "Deselect The office". Clears the selection (the game screen's
  deselection).
- **Local time.** `site-clock`, `p.site-head-time`: the site's local time per
  [screens/game](../game/handoff.md#formats) (Formats: Local time), the
  word "local", the offset, then its business hours from the view:
  "11:42 local (UTC+01:00) · business hours 09:00–18:00, Mon–Fri".
  "business hours" is a term. It follows the clock.
- **Attended.** Only when the view says the site is attended:
  `.chip .chip-neutral` "◉ ATTENDED" (a term), then `.text-sm .ink-2`
  its reason in words: "You are here" when the player is on this site,
  "Remote hands on site" otherwise. No chip when not attended: the
  part rows' "? NOT KNOWN" says it.

### Where You Are

- **Where line.** `where-line`, `.data`, from the player's location in
  the view: "You are here" (on this site; "on site" is marked on the
  panel's heading, [Components and Content](#components-and-content):
  Terms); "Travelling
  here · arrives 11:22:00 UTC · 40 min left" (travelling to this
  site); "Travelling to The coworking space · arrives 11:22:00 UTC · 40
  min left" (travelling to another); "You are at The coworking
  space" (on another site); "You are elsewhere" (on no site, only
  before the first trip of a game that starts the player on none: once
  on a site, the player stays there until going to another). The
  instant is the one the map's location chip shows as "arrives 11:22",
  here in the rail's form of the same wait ([Components and Content](#components-and-content): Instants and waits).
- **Go on site.** For the listing's `go_on_site` entry targeting this
  site: one `.btn` "Go on site", accessible name "Go on site: The
  office", and under it `.field-hint` (its `aria-describedby`) the
  site's travel time and cost from the view: "40 min · $6.00 travel".
  Pressing it sends `POST /v1/games/{id}/actions` `{kind:
  "go_on_site", target: "office", params: {}}` at once, with no
  confirmation; the button is `aria-busy` until the answer, and
  `site-status` then says "On your way to The office." The re-read
  view turns the where line to "Travelling here", and the button
  leaves with the re-read listing. Absent whenever the listing does not
  offer it (already here, or travelling).
- **Where refusal.** A refused trip shows its words in `where-refusal`
  under the button, worded from its code per
  [flows/connection](../../flows/connection/handoff.md#refusals-in-words)
  (Refusals in Words) as for a box action, with the site's label for
  `{box label}`. Never retried.

### Help on This Site

- **Remote hands.** `dl.facts` row "Remote hands" (a term): the view's
  cost per intervention, "$40.00 a swap or install", or "None".
- **Contractor.** Row "Contractor" (a term): "$180.00 a repair", or
  "None".
- **Landlord line.** On shared premises only, `p .text-sm` under the
  facts: "The landlord repairs their network on a repair ticket." with
  "landlord" and "repair ticket" as terms.

### Power

- **Power state.** In `.panel-head-state`, after the `h3` "Power" in
  the `.panel-head` and outside the heading (the heading's name stays
  "Power"; the class drops the head's caps), from the view's `power`:
  `on` as quiet text "● Power on"; `battery`
  `.chip .chip-warn` "△ ON BATTERY"; `off` `.chip .chip-crit` "◆ POWER
  OFF"; null `.chip .chip-unknown` "? NOT KNOWN". Never "Power on" for
  null.
- **Battery end.** On battery: `battery-line` from the site's
  `battery_ends`, "Battery runs out at 11:32:00 UTC · 50 min left"
  ([Components and Content](#components-and-content): Instants and
  waits). The UI never derives it from the runtime.
- **UPS.** The site's UPS as a [Part Row](#part-row), its model's
  runtime in the row's figures ("50 min runtime",
  [Part Row](#part-row): Model).
- **No UPS.** When the site lists no UPS: `p .text-sm` "No UPS: a power
  cut stops the site at once." ("UPS" and "power cut" terms).
- **UPS place.** When the listing offers an install on this site whose
  models are all UPS: the free place row ([Part Row](#part-row):
  Install a part) sits here, after the no-UPS sentence.

### Network

- **Network rows.** The site's switches, then its internet lines, as
  [Part Row](#part-row)s in the view's order.
- **Landlord's gear.** On shared premises each switch and line carries
  a second `.kind-tag` "LANDLORD'S" (a term, landlord) after its name;
  its actions are exactly the listing's, in practice "Open repair
  ticket" only.
- **Line fee.** A line's row shows its model's monthly fee, from the
  part's `monthly`, "$70.00 a month", in its figures
  ([Part Row](#part-row): Model), as the server gives it; a null,
  missing or zero `monthly` shows no fee, and nothing in its place
  (no "$0.00", no dash). The tab never drops a fee by reading a tag.
- **Landlord's line.** On shared premises the rent covers the
  landlord's line, as it covers its repair tickets: the server sends
  its `monthly` null, so its row shows no fee, and it has no row in
  the Costs tab's service fees or in the next 30 days. Where a word
  is needed for it, it is "not billed".
- **Free place.** When the listing offers an install on this site with
  any switch or line model: the free place row ([Part Row](#part-row):
  Install a part) after the rows.
- **No network gear.** `network-none`, `.empty-state`, when the site
  lists no switch and no line: "No switch or internet line on this
  site."

### Boxes on This Site

- **Box head.** Per box standing on the site, in the view's order, a
  `section` headed by `h4.block-head`, the box's label ("App server"), and at the
  row's end, `.link` "Open box", accessible name "Open box: App
  server", which selects the box (the first tab then reads "Box").
- **Array.** `.array-summary` from the box's array in the view: the
  level in words ("RAID 1", "RAID 5", "Single disk"; "array" a term),
  the disk count ("2 disks"), and the state chip: `ok` "● OK"
  `.chip-ok`, `degraded` "△ DEGRADED" `.chip-warn`, `rebuilding` "○
  REBUILDING" `.chip-info`, `lost` "◆ LOST" `.chip-crit`, null "? NOT
  KNOWN" `.chip-unknown`. The chip reads the inventory's array `state`
  alone.
- **Array work.** Under the chip, the work on the box, read from the
  box's `action`: for `rebuild`, `.progress` (its `aria-valuenow` from
  the action's start to its `up_at`) and under it "Rebuilding · ends
  18:20:00 UTC · 7 h 38 min left"; for `reinstall`, the same with
  "Reinstalling · ends 22:40:00 UTC · 11 h 58 min left"
  ([Components and Content](#components-and-content): Instants and
  waits), as the Box tab writes them. The player's own rebuild shows
  even when the chip says "? NOT KNOWN". With no such action and a
  `rebuilding` state, the array's own progress and end when the
  inventory gives them, "Rebuilding · ends …". When the chip says "◆ LOST"
  the rebuild line goes: a known loss outranks the rebuild's scheduled
  end. Starting a rebuild is the Box tab's; the summary carries no
  control.
- **Box parts.** The box's disks, then its power supplies, as
  [Part Row](#part-row)s, the same rows as the Box tab's.
- **PSU bay.** When the listing offers an install targeting this box:
  the free place row ([Part Row](#part-row): Install a part) after its
  power supplies.

### Spares and Orders

- **On the shelf.** `h4.group-head` "On the shelf" ("spare" as the term on the
  section's heading), then one `.stock-row` per model in the view's
  spares: "1 × 4 TB NAS hard drive"; a model the view lists at 0 has
  no row. Empty (no model above 0): `.empty-state` "No spare on
  the shelf. Parts you order arrive here."
- **Orders in transit.** `h4.group-head` "Orders in transit", then one
  `.stock-row` per order: "2 × 4 TB NAS hard drive · arrives Thu
  2027-02-11 10:00 UTC · 2 d 23 h 18 min left" ([Components and Content](#components-and-content): Instants and waits).
  Empty: `.empty-state` "No order
  in transit. Order parts in the shop below."

### Repair Tickets

- **Repair ticket row.** One `.repair-ticket` per open repair ticket on
  a part of this site: the view's `tickets` whose `part` stands on this
  site (in a box here or on the site itself) and whose `closed` is
  null, newest `opened` first, as the Suppliers drawer's open list
  ([screens/suppliers](../suppliers/handoff.md#supplier-card): Open
  repair tickets). Closed repair tickets are the drawer's alone. Its
  `.repair-ticket-head`: `.kind-tag` "REPAIR TICKET"; the
  `.repair-ticket-title`, the part by its [Part Row](#part-row) name
  ("Internet line line1"), then `span.ink-2` " · Fibrelink", the
  supplier's `label` from the view's `suppliers` (the supplier's id as
  sent when `suppliers` no longer lists it), never a word the UI
  derives from its kind; the status chip. Then `p.repair-ticket-due`
  "expected by Wed 2027-02-10 17:00 UTC · 2 d 6 h 18 min left"
  ([Components and Content](#components-and-content): Instants and
  waits). The time left is clock time, never business hours. Here the
  title is not a focus target.
- **Status chip.** `span.chip.ticket-status` from the ticket's
  `status`, as the drawer's ([screens/suppliers](../suppliers/handoff.md#repair-ticket):
  Status): `open` `.chip-info` "○ OPEN", `known_incident` `.chip-warn`
  "△ KNOWN INCIDENT", any other open status `.chip-neutral` as sent in
  capitals. The glyph is `aria-hidden`; the word carries the state.
- **Open in Suppliers.** Last in each row, after the wait,
  start-aligned at its content's width (ui_common.css 4.31), `.btn
  .btn-quiet .btn-sm` "Open in Suppliers", accessible name "Open in Suppliers: repair
  ticket on Internet line line1": it opens the Suppliers drawer at
  that repair ticket
  ([screens/suppliers](../suppliers/handoff.md#opening-the-drawer):
  From a repair ticket row).
- **Open all in Suppliers.** `tickets-open-all`, after the list (or
  the empty sentence), `.btn .btn-quiet .btn-sm .tickets-open-all`
  "Open in Suppliers", start-aligned at its content's width, never
  stretched across the panel (ui_common.css 4.31),
  accessible name "Open in Suppliers: every repair ticket": it opens
  the Suppliers drawer at its top, as the top bar's Suppliers button
  does ([screens/suppliers](../suppliers/handoff.md#opening-the-drawer):
  Suppliers button). Present only when the view's `suppliers` lists at
  least one supplier.
- **Never a bare ticket.** Every visible and accessible string says
  "repair ticket", never "ticket" alone.
- **No repair ticket.** `.empty-state` "No repair ticket open on this
  site. A supplier's repair shows here, with when it is expected."

## Part Row

One `.part-row` per installed part, here and in the Box tab's hardware
part. Example: the disk `d1`, a 4 TB NAS hard drive with a five-year
service life, installed on Tue 2022-03-01. In order: `.part-row-head`
(`.part-row-title`, holding the name, the model and a "LANDLORD'S" tag
when there is one, then the status chip at the row's end), the repair
ticket line, the pending swap line, `.part-row-actions` and the refusal under them, the More
info toggle and its body, then the repair form when it is open.

- **Name.** `.part-row-name`, `tabindex="-1"`, first in
  `.part-row-title`: the kind word and the
  id: `disk` "Disk d1", `psu` "Power supply p1", `switch` "Switch sw1",
  `isp_line` "Internet line line1", `ups` "UPS ups1"; an unknown kind
  shows its id. The kind word is the row's kind; it is a term on the
  panel's first row of each kind.
- **Model.** `.part-row-model`, after the name in `.part-row-title`:
  the part's model label from its model facts ("4 TB NAS hard
  drive"), whatever the model's shop mark. Then `.text-sm .ink-2` its
  figures from the same facts, by kind: a disk its capacity and medium,
  "4,000 GB · HDD"; a UPS its runtime, "50 min runtime"; an internet
  line its class, its provider and its monthly fee (`monthly`), "Pro ·
  Fibrelink · $70.00 a month" ([Network](#network): Line fee; none
  when `monthly` is null, as on a landlord's line); a power
  supply and a switch none. On a line tagged "LANDLORD'S" the provider
  is left out: the landlord repairs it, and the Suppliers drawer names
  their clock. A line's repair clock is in its More info (Repair
  clock).
- **Status.** The status chip in `.part-row-head`, from the part's
  `status`: `working` `.chip .chip-ok` "● WORKING"; `failed` `.chip
  .chip-crit` "◆ FAILED"; null `.chip .chip-unknown` "? NOT KNOWN",
  never working, never blank. A failed row has no other emphasis: the
  chip says it.
- **Repair ticket line.** When an open repair ticket in the view's
  `tickets` (its `closed` null) names this part:
  `.field-hint` "Repair ticket open · expected by Wed 2027-02-10 17:00
  UTC · 2 d 6 h 18 min left", the wait as its repair ticket row writes
  it.
- **More info.** `.part-more-toggle` "More info", `aria-expanded`,
  `aria-controls` its body, accessible name "More info: Disk d1". Its
  words stay "More info" open or closed (the accessible name keeps the
  visible words); its "▸" turns "▾" while open, with `aria-expanded`.
  Closed by default, and closed again whenever
  the selection changes (not remembered). It reveals `.part-more-body`,
  `dl.facts`:
  - **Installed.** "Installed" (install date, a term): the part's
    `installed` per [screens/game](../game/handoff.md#formats)
    (Formats: Date), then its distance from the clock in words: "Tue
    2022-03-01 · 4 years ago"; on the clock's game day, "Mon
    2027-02-08 · today".
  - **Distance.** Counted between game days (the UTC dates of the
    instant and the clock), never between instants: "today" on the
    clock's game day, "in 1 day" on the next, whatever the hour.
  - **Repair clock.** An internet line not tagged "LANDLORD'S" only:
    "Repair clock", the model's repair clock in the server's words,
    "within 9 business hours".
  - **Expected retirement.** "Expected retirement" (a term, glossary key "service life, expected retirement date"): the
    part's `retires`, then its distance: "Mon 2027-03-01 · in 21 days"
    for `d1`, "in 3 years", "2 months ago", "today"; absent when
    `retires` is null (a line). Distance in whole years, else whole
    months, else days ("1 day", "21 days"), "today" on the clock's
    game day (Distance), from the server's instant and the clock: no
    "past retirement" mark, chip or colour.
- **Disclosed data.** In `.part-more-body`, after the dates, only what
  the view discloses for this part's model:
  - **Failure curve.** For the `failure_curve` key: `dt` "Failure
    curve" (a term), `dd` a `.failure-curve` table of the preset's
    bands, one row per band: "Age 0–8 years: 1.3% a year", "Age 8–10
    years: 2.5% a year", "Age 10 years and over: 4.25% a year". A
    curve of one band from age 0 shows its rate alone, with no age:
    "1.3% a year"; for an internet line, "1 outage a year".
  - **Later disclosures.** The view discloses the failure curve only
    (`disclose` holds `failure_curve` alone); a field a later version
    discloses gets its own row here, designed with it.
- **Actions.** `.part-row-actions`, the listing's entries targeting
  this part, in the listing's order; an action the listing does not
  offer is absent, never disabled. Absent in Watching, Ended and Game
  left.
- **Swap.** For a `swap_part` entry: `.btn` "Swap…", accessible name
  "Swap Disk d1…". Opens the [Repair Form](#repair-form) as the row's
  last part, under its More info; the button stays, `aria-expanded`
  while the form is open.
- **Open repair ticket.** For an `open_ticket` entry: `.btn` "Open
  repair ticket", accessible name "Open repair ticket: Internet line
  line1", `aria-controls` `drawer-suppliers`, and under it
  `.field-hint` (its `aria-describedby`): the supplier the entry names,
  by its `label` from the view's `suppliers`, and the entry's
  expected-by instant in the rail's wait form ([Components and
  Content](#components-and-content): Instants and waits): "Fibrelink
  repairs it · expected by Wed 2027-02-10 17:00 UTC · 2 d 6 h 18 min
  left". The UI computes no expected-by instant of its own. The
  entry's cost, `0.00` noted `included`, is not repeated here: a
  repair ticket costs nothing.
  - **No expected-by.** When the entry gives no expected-by instant,
    the hint is the supplier's label and its clock in the server's
    words from the view's `suppliers`: "Fibrelink repairs it within 9
    business hours".
  - **Opens the form.** Pressing it sends nothing: it opens the
    Suppliers drawer with its New Repair Ticket form open on the
    entry's supplier's card, this part chosen
    ([screens/suppliers](../suppliers/handoff.md#opening-the-drawer):
    From a part row). The repair ticket is sent from there, by the
    form's Send ([screens/suppliers](../suppliers/handoff.md#new-repair-ticket):
    Send), and its refusal shows there; once accepted, the re-read view
    adds the row to [Repair Tickets](#repair-tickets) and the re-read
    listing removes this button.
- **Install a part.** A free place is a `.part-row` of its own, its
  name "Free place on The office" (or "Free power supply bay in App
  server"), no model, no chip, no More info; its action, for an
  `install_part` entry targeting the site or the box, is `.btn`
  "Install a part…", `aria-expanded` while its form is open, which
  opens the [Repair Form](#repair-form) in its install shape, as the
  row's last part. The Box tab shows the same row for its box. Absent
  when the listing offers no install there.
- **Pending swap.** A swap waiting for the player's arrival, the
  part's `pending` instant (the same instant as the trip's arrival,
  whose `then` names this swap): `.field-hint` under the row's head,
  "Swap on arrival · arrives 11:22:00 UTC · 40 min left"
  ([Components and Content](#components-and-content): Instants and
  waits). The listing then offers no second swap of this part, so the
  row shows no "Swap…".
- **Row refusal.** A refused swap or install shows its
  words in a `.field-error` under the row's `.part-row-actions` (the
  refused button's `aria-describedby`), in a container with
  `aria-live="polite"`, worded per
  [flows/connection](../../flows/connection/handoff.md#refusals-in-words)
  (Refusals in Words) as for a box action, with the part's name for
  `{box label}`. When the re-read listing no longer offers the action,
  the words stay under the row's head. Never retried.

## Repair Form

`.repair-form`, inline under its part row, for a swap or an install:
what goes in, who does it, when, at what cost, then one confirm. No
second confirmation: the form is the review. The doers and their
figures are the listing's for that entry; the form computes nothing.

- **Heading.** `h4.block-head`, `tabindex="-1"`: "Swap Disk d1"; for an
  install, "Install a part on The office" (a site's free place) or
  "Install a part in App server" (a box's free bay).
- **Replacement.** A `.field` with a `select`, labelled "Replacement"
  for a swap and "Part to install" for an install, its options the
  entry's `model` values in the listing's order, each the model's
  label and figures from its model facts (the shop's `models` entry;
  a disk its capacity alone, the medium being the row's), then its
  spares: "4 TB NAS hard drive · 4,000 GB · 1 spare" ("· 2
  spares", "· no spare"; the count from the view's spares, per
  [screens/game](../game/handoff.md#formats), Formats: Counts); a UPS
  "1,500 VA UPS · 50 min runtime · 1 spare"; a line its monthly fee
  from the listing, "Pro internet line · $70.00 a month". The select
  takes the form's full width. The first
  is chosen by default. With one option,
  the select shows it all the same.
- **Doers.** `.doer-list`, a `fieldset` with `legend` "Who does it",
  one `.doer-option` radio per `by` value in the listing's order, the
  listing's default checked and placed first. Each option is three
  parts:
  - **Who.** `self` "You, on site" when the player is on this site,
    "You, after travelling" otherwise; `remote_hands` "Remote hands";
    `contractor` "Contractor"; an unknown value as sent. The radios'
    own labels carry no term (the glossary's marking rules); "Remote
    hands" and "Contractor" are marked in Help on This Site.
  - **When.** The server's delay: 0 "now", otherwise "in 40 min" (days,
    hours and minutes, as the panel's waits write them).
  - **Cost.** The server's cost: "no cost" for 0, otherwise "$40.00".
- **Summary.** `.repair-summary`, `aria-live="polite"`, one sentence
  restating the choice, rewritten on every change: "Remote hands swap
  Disk d1 for a 4 TB NAS hard drive now, for $40.00."; "You swap Disk
  d1 for a 4 TB NAS hard drive now, at no cost."; "You travel to The
  office and swap Disk d1 for a 4 TB NAS hard drive on arrival, in 40
  min, for $6.00."; "The contractor swaps Disk d1 for a 4 TB NAS hard
  drive in 6 h 18 min, for $180.00."; "The contractor installs a 550 W
  power supply in App server now, for $180.00." The delay is the
  doer's When, worded the same.
  - **Article.** The model's label takes "an" when it starts with a
    vowel letter, or with 8, 11 or 18 as a number ("an 8 TB NAS hard
    drive", "an 18 TB …"; "a 180 W …"), else "a". The labels are the
    scenario's; one the rule reads wrongly ("a SSD") is worded by the
    game master, not patched in the UI.
  - **After a disk swap.** For a disk, a second sentence: "After the
    swap, the array stays degraded, or lost, until you start a rebuild
    of App server."
- **Confirm.** `.btn-primary`, "Swap Disk d1", or "Install" with the
  chosen model's label ("Install 550 W power supply"). Sends `POST
  /v1/games/{id}/actions` `{kind: "swap_part", target: "d1", params:
  {model, by}}` (or `install_part` on the site or the box).
- **Cancel.** `.btn` "Cancel", or Escape inside the form: closes it,
  sends nothing.
- **Sending.** While the request is out, the confirm is `aria-busy`
  and `aria-disabled`, with `.spinner`; Cancel, the select and the
  radios are `aria-disabled`. On acceptance the form closes and
  `site-status` says "Swap of Disk d1 sent." (or "Install sent."); the
  outcome is the notice ([screens/game](../game/handoff.md#notice-wording),
  Notice Wording).
- **Refused.** The form stays open with the choice kept; the words
  show in a `.field-error` under the confirm and Cancel (the confirm's
  `aria-describedby`), worded as the row's refusal. Never retried. When
  the re-read listing no longer offers the action, the form closes and
  the words stay under the row's head.
- **Listing re-read.** While the form is open, a re-read listing
  redraws its options and doers in the listing's order; the player's
  model and doer stay chosen while offered, otherwise the default is
  checked, and the summary follows. Focus stays where it was, or moves
  to the form's heading when its control left.
- **Line subscription.** Installing an internet line: no Doers
  fieldset (a line has no doer); under the select, `p .data` its
  monthly fee and lead time from the listing, "$70.00 a month ·
  installed in 10 days" (a lead time of whole days in days, else as
  the panel's waits write a span), and `.repair-summary`
  "The ISP installs it in 10 days; billed monthly from the next 1st.";
  the confirm reads "Subscribe to Pro internet line" and sends
  `install_part` with `{model}` only.

## Shop

`site-shop`, the shop for this site: what the player can buy now,
grouped by kind, then the "More" disclosure. The shop is the view's;
each order control is the listing's `order_part` entry for this site.

- **Heading.** `.panel-head h3` "Buy parts for The office", "parts" not
  a term, "shop" marked in its accessible description.
- **This site's models.** The game has one shop; the panel lists the
  shop's `models` whose `sites` include this site, and no other. The
  panel never reads the site's kind to leave a model out: network gear
  is absent on shared premises because the server does not list those
  sites for it.
- **Shown models.** Of those, the `shown` models, grouped by kind in this
  order under `h4`: Disks, Power supplies, Switches, UPS, Internet
  lines; a group with no model is absent. Support contracts are never
  listed. Each `.shop-item`:
  - **Label.** The model's label, at the head of the item.
  - **Figures.** `.shop-item-figures` from the kind's fields in the
    view: a disk "4,000 GB · HDD", a UPS "50 min runtime", an internet
    line its class ("Pro"); none for the rest.
  - **Price.** "$110.00" (a part), "$70.00 a month" (a line).
  - **Lead time.** "Arrives in about 3 days" (a part), "Installed in
    about 10 days" (a line), from the view's lead time.
  - **Failure curve.** A `.failure-curve` as the part row's
    ([Part Row](#part-row): Disclosed data), only when disclosed.
- **Order.** On a part model the listing's `order_part` entry offers:
  `.btn .btn-sm` "Order…", accessible name "Order 4 TB NAS hard
  drive…", `aria-expanded` while its form is open. No order control on
  a line (a line is installed, from Network's free place) nor on a
  model the listing does not offer (its shelf full, say).
- **Order form.** `.order-form` inside the item, under "Order…":
  - **Count.** `input type="number"`, label "How many", `min` 1 and
    `max` the listing's `max_count` for the model (10 at most: the
    room left under the site's limit), default 1. The UI checks no
    count: the server does (Refused).
  - **Each.** `p.order-line`, one line: "2 × $110.00 each · arrives in about 3 days",
    the price and lead time the listing gives for the model. No total:
    the UI multiplies nothing; the ledger shows the charge.
  - **Place.** `.btn-primary` "Order": sends `{kind: "order_part",
    target: "office", params: {model, count}}`; `aria-busy` while out;
    on acceptance the form closes, `site-status` says "Order sent: 2 ×
    4 TB NAS hard drive.", and the re-read view adds it to Orders in
    transit.
  - **Cancel.** `.btn` "Cancel", or Escape: closes, sends nothing.
  - **Refused.** Words in a `.field-error` under "Order" and "Cancel",
    as the row's refusal; the form stays open; a count out of the
    bounds is `invalid_params` (On an action's settings), worded the
    same way, with no mark on the field.
- **More.** When this site's models include `more` ones: `.shop-more-toggle`
  "More: 2 not available now", its words and its "▸"/"▾" as More info's
  ([Part Row](#part-row): More info),
  `aria-expanded`, closed by default and on every selection change.
  It reveals `.shop-more-list`, one `.shop-item[data-mark="more"]` per
  model with its label, figures, price and lead time, and the GM's
  reason in `.shop-reason` ("Out of stock at your supplier"); no order
  control. Absent when no model is marked `more`. A `hidden` model is
  never hinted: not counted, not named.
- **Price change.** The shop shows the current price and lead time
  only, never the old ones, a strike-through or a trend. A shortage
  reads through the GM's reason on a `more` model and through the new
  price where it shows; orders in transit keep theirs and show none.
- **Shop empty.** No `shown` and no `more` model for this site: `.empty-state` "Nothing
  to buy here now. Offers can open the shop."

## Focus and Keyboard

- **Opening the tab.** Selecting a site keeps focus where the player
  selected it (the site's head on the map); the game screen announces
  the selection and shows the tab.
- **Deselect.** Moves focus to the site's head on the map.
- **Escape.** Escape closes, in this order, an open term tip, an open
  select, an open repair or order form; with none open, the game
  screen's deselection, and focus moves to the site's head on the map,
  as Deselect.
- **More info toggle.** Toggling keeps focus on the toggle; the body
  follows it in the tab order.
- **Repair form opens.** Focus moves to its first control, the
  Replacement select.
- **Repair form closes.** On Cancel or Escape, focus returns to the
  button that opened it ("Swap…" or "Install a part…"); on an accepted
  swap or install, to that button, or, when the re-read listing
  removed it, to the row's name.
- **Repair refused.** Focus moves to the refusal's words; when the form
  closed with them, to the words under the row's head.
- **Go on site.** On acceptance focus moves to `where-line`, since the
  button leaves; on a refusal it stays on the button.
- **Open repair ticket.** Pressing it moves focus to the Suppliers
  drawer's Part select, this part already chosen; when the drawer
  closes, focus returns here, or, when the re-read listing removed the
  button, as the drawer says
  ([screens/suppliers](../suppliers/handoff.md#focus-and-keyboard):
  Opened at the form; Drawer closes).
- **Open in Suppliers.** A repair ticket row's moves focus to that
  repair ticket's title in the drawer; the part's, to the drawer's
  heading ([screens/suppliers](../suppliers/handoff.md#focus-and-keyboard):
  Opened at a ticket; Opened plainly). When the drawer closes, focus
  returns to the button that opened it.
- **Order form.** "Order…" moves focus to the count; Cancel, Escape or
  an accepted order returns it to "Order…".
- **Shop more.** The toggle keeps focus; the revealed items hold no
  control except their terms.
- **Open box.** "Open box" selects the box; the Box tab fills the
  panel, and focus moves to the rail's tab panel (`tabindex="0"`,
  named by its tab, "Box"), at the panel's top, so the box's title is
  what reads next.
- **Updates.** A clock tick, a re-read or a changed status never moves
  focus, and an open form or disclosure stays open across them.

## Responsive Behavior

- **Compact.** `--rail-w` narrows: a part row's head wraps the chip
  under the name and model; `.part-row-actions` wrap; each
  `.doer-option` stacks who, when and cost on two lines (who on the
  first, when and cost on the second); a
  `.shop-item`'s price and lead time wrap under its label; a failure
  curve row's age band may wrap, its rate stays on one line; a repair
  ticket's head wraps its status chip under the title; a wait breaks
  before its `span.wait-left`.
- **Standard.** As designed.
- **Wide.** `--rail-w` widens; nothing reflows.
- **Short.** Nothing changes; the panel scrolls, and an opened form is
  scrolled into view.
- **Projection mode.** Tokens only: type, the chips and the focus ring
  grow; `.chip-unknown`'s dashed outline keeps its weight token, so it
  stays distinct from a working chip on a projector.

## States

- **Empty.** Each list's own sentence: no network gear (Network: No
  network gear), no spare and no order (Spares and Orders), no repair
  ticket (Repair Tickets: No repair ticket), nothing in the shop (Shop:
  Shop empty). A site with no box has no Boxes on This Site part.
- **Loading.** The site, its parts, stock, repair tickets and shop come
  with the view the game screen holds and show at once. Until the
  listing's first read, the Go on site slot holds one `.skeleton` line
  of a button's height and the rows show no actions; `p.loading-line`
  "Loading…" appears in that slot after `--skeleton-label-after`.
- **Error.** The listing's read fails: `site-listing-error`, a
  `.load-error` "Could not load the actions for this site." with `.btn
  .btn-sm` "Try again", under the head; the rest shows without actions.
  Its "Try again" per
  [screens/game](../game/handoff.md#a-failed-parts-try-again) (A
  Failed Part's Try Again).
- **Refused.** Words next to the control that caused it: Where You Are
  (Where refusal), [Part Row](#part-row) (Row refusal),
  [Repair Form](#repair-form) (Refused), [Shop](#shop) (Order form). A
  refused repair ticket is the Suppliers drawer's
  ([screens/suppliers](../suppliers/handoff.md#new-repair-ticket):
  Refused); the tab shows none.
- **Not known.** A part's status, an array's state or the power the
  view gives as null: "? NOT KNOWN" in `.chip-unknown`; never working,
  never a "no data" hatch. The rest of the row reads as usual.
- **Waiting on a supplier.** An order in transit, an open repair
  ticket and a trip to the site each show what is awaited and its
  instant with the time left ([Components and Content](#components-and-content):
  Instants and waits); past the instant, the instant alone, "overdue"
  only from the server.
- **Held.** Nothing changes: holding concerns the speed.
- **Watching.** Every action and form is absent (Go on site, Swap…,
  Open repair ticket, Install a part…, Order…); the rest is complete
  and read-only. More info, the shop's More and the "Open in Suppliers"
  buttons work (the drawer opens read-only).
- **Ended.** As Watching; an open form closes without sending.
- **Game left.** As Watching, until the game is joined again; an open
  form closes without sending.
- **Reconnecting.** Every control that changes the game stays in place
  with `aria-disabled="true"`, described by "Reconnecting…": in Where
  You Are by `reconnect-hint`; elsewhere, a control with a hint of its
  own (Open repair ticket, which would open a form that cannot send)
  has that hint start with "Reconnecting…";
  a control with none (Swap…, Install a part…, Order…, a form's
  confirm) gets a `span.visually-hidden` "Reconnecting…" as its
  description, nothing shown. An open form keeps its choice. Local
  time and the time left stop with the clock.
- **Server unreachable.** As Reconnecting.
- **Connecting.** A failed listing's "Try again" per
  [screens/game](../game/handoff.md#a-failed-parts-try-again)
  (Connecting).
- **Site not in the view any more.** When a re-read view no longer holds the selected site,
  the selection clears (the game screen's deselection) and focus moves
  to the map, as Deselect.
