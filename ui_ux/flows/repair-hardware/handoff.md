# Repair hardware: handoff

> **Changes since v0.5**
> - *Changed:* a disk failure can halt a rebuild before its end ([Rebuilding](#rebuilding): Runs to its end; Failed)
> - *New:* a rebuild halted by its replacement disk's failure, the array not lost ([Rebuilding](#rebuilding): Replacement failed)
> - *Changed:* the way back after a failed rebuild, by cause ([Routing Rules](#routing-rules): Rebuild failed)
> - *Removed:* nothing

From a cause seen to a box serving again: select the site or the box,
read what is known, go on site, get a part, swap it with a doer, rebuild
a disk's array, open a repair ticket, install a part, and read each
outcome in the notices. Screens:
[screens/game](../../screens/game/handoff.md) (the map's site frames and
location chip, the rail's first tab, the notices strip),
[screens/site](../../screens/site/handoff.md) (the Site tab: where you
are, the parts, the repair form, spares and orders, repair tickets, the
shop), [screens/box-details](../../screens/box-details/handoff.md) (a
site box's Hardware part),
[screens/suppliers](../../screens/suppliers/handoff.md) (the Suppliers
drawer: repair tickets sent and followed) and
[screens/alert-rules](../../screens/alert-rules/handoff.md) (the
hardware observables). Restart and resize stay in
[flows/act-on-a-box](../act-on-a-box/handoff.md). Reasoning:
[intent.md](intent.md).

The API: the player view's sites (travel time and cost, remote hands
and contractor with their cost, attended), the player's location
(`site` or null, travelling to whom and arriving when, and the trip's
`then` for a swap applying at arrival), the asset inventory per site
(parts with their model facts, `status` `working`, `failed` or null,
and `pending` for a swap awaiting the player; each site box's array;
the site's `power` and, on battery, `battery_ends`; spares; orders),
each box's `action` (`rebuild`, `reinstall` and `boot` beside v0.2's,
each with its `up_at`), the frame's `hardware_rev`, and the game's one
shop (`models` with the `sites` each may go to, `sizes`); the player view's `suppliers` (kind, label, what each covers,
its clock in words, its business hours) and `tickets` (supplier, part,
`about`, opened, status, expected by, closed); the listing's entries with `target_kind` `site`, `part` and
`box` for `go_on_site`, `order_part`, `swap_part`, `install_part`,
`rebuild_array` and `open_ticket`, each option carrying, per `by`
value, the server's `delay` and `cost`, and per `model` its price and
lead time; actions sent as `POST /v1/games/{id}/actions` `{kind,
target, params}` (`model`, `count`, `by`, `about` as the action takes them), as
a box action is ([flows/act-on-a-box](../act-on-a-box/handoff.md#restarting),
Restarting: Send); the notices `arrived_on_site`, `parts_delivered`,
`part_swapped`, `part_installed`, `line_installed`, `rebuild_started`,
`rebuild_finished`, `rebuild_failed` (with its `cause`),
`reinstall_finished`, `ticket_opened`, `ticket_updated`,
`ticket_resolved` (each with `ticket`, the supplier's label, the
part's label and `status`) and `action_failed`. The UI computes no
delay, cost, total, status or end: it shows the server's.

## Flow

```mermaid
flowchart TD
  cause["a cause seen: a firing alert on a hardware observable,<br/>a box with 'no data', a notice, a known failure on the map"]
  sel["select the site (frame head, location chip, 'Open site')<br/>or the box (map box, 'Open box')"]
  read["site: part rows ● WORKING / ◆ FAILED / ? NOT KNOWN<br/>box-details: Hardware part"]
  go["site: Go on site (one press)"]
  trip["location chip: travelling · arrives …"]
  here["arrived_on_site notice; chip 'You: at The office';<br/>site attended: statuses known on re-read"]
  spare{"a spare of the kind on the shelf?"}
  order["site: Shop: Order form (count, lead time)"]
  transit["site: order in transit · arriving …"]
  deliv["parts_delivered notice; spare on the shelf"]
  ticket["site: part row 'Open repair ticket'<br/>(opens the Suppliers drawer, sends nothing)"]
  tform["suppliers: New Repair Ticket form on the part's supplier's card,<br/>the part chosen; optional 'What is wrong'"]
  tsend["suppliers: Send repair ticket (one confirm)"]
  topen["the repair ticket ○ OPEN in its supplier's card<br/>· expected by …; ticket_opened notice"]
  tres["ticket_resolved: ● FIXED / ● NO FAULT FOUND / △ KNOWN INCIDENT"]
  tcancel["Cancel or Escape: the form closes, nothing sent"]
  form["site: Repair Form<br/>(replacement, doers, summary, confirm)"]
  now["part_swapped (at once: on site, remote hands, contractor)"]
  wait["you, after travelling: trip, then the swap on arrival"]
  kind{"part swapped"}
  psu["power supply: Booting · up at …, then up"]
  rebuild["box-details: Rebuild array (one press, from afar too)"]
  rbing["Rebuilding · ends … (the box's action)"]
  rok["rebuild_finished: array ● OK"]
  rlost["rebuild_failed (unreadable sector / another disk failed):<br/>array ◆ LOST, box down"]
  %% v0.5.2 new: rrepl and its edges
  rrepl["rebuild_failed (the replacement disk failed):<br/>array △ DEGRADED, box still up"]
  reinst["every failed member swapped; Rebuild array<br/>starts the reinstall: Reinstalling · ends …"]
  rdone["reinstall_finished: Booting · up at …, then up"]
  tupd["ticket_updated: △ KNOWN INCIDENT, open until the outage ends"]
  unreach["action_failed: Could not reach App server"]
  install["site / box-details: Install a part → Repair Form"]
  inst["part_installed, or line_installed after the ISP's lead time"]
  refused["refused: words under the control; listing re-read"]

  cause --> sel --> read
  read -->|"not known, or hands needed and none at the site"| go
  go --> trip --> here --> read
  read -->|"Swap offered on a part's row"| spare
  spare -->|yes| form
  spare -->|"no: Order offered"| order --> transit --> deliv --> form
  spare -->|"no: Open repair ticket offered"| ticket
  read -->|"line, landlord's gear, part under a support contract"| ticket
  ticket --> tform --> tsend --> topen --> tres --> read
  topen --> tupd --> tres
  tform --> tcancel
  form -->|"doer on site, remote hands or contractor"| now --> kind
  form -->|"you, after travelling"| wait --> here
  wait -->|"on arrival"| now
  kind -->|disk| rebuild
  kind -->|"power supply"| psu
  rebuild --> rbing
  rebuild -->|"from afar: box unreachable or unpowered"| unreach
  rbing --> rok
  rbing --> rlost --> reinst --> rdone
  rbing --> rrepl -->|"swap the failed replacement, then Rebuild array"| read
  read -->|"free place, Install a part offered"| install --> form
  form -->|"line: no doer"| inst
  form --> refused
  go --> refused
  rebuild --> refused
  tsend --> refused
```

## Seeing the Cause

- **A firing alert.** A rule on a hardware observable (a part's
  status, a box's array, a site's power: the rule form's Hardware
  group, [screens/alert-rules](../../screens/alert-rules/handoff.md))
  fires like any rule: the alert strip, the drop to x1 the player's
  rule asks for, Acknowledge. The rule's row names its part, box or
  site; the player selects it on the map.
- **No data.** A site box with "no data" gauges is down or unreachable,
  and nothing on screen says which: no glyph, tint or word differs. The
  player reads the box's Hardware part and its site, or goes there.
- **A notice.** Each v0.4 notice names its site or box and carries
  "Open site" or "Open box" ([screens/game](../../screens/game/handoff.md#notice-wording),
  Notice Wording); the link selects it.
- **A known failure on the map.** A failed switch, line or UPS colours
  its gear chip in the site frame's head; a degraded, rebuilding or lost
  array and a site on battery (with its battery's end) or off show on
  the map only when known
  ([screens/game](../../screens/game/handoff.md#map), Map: Frame
  head). Working and not known stay in the rail.
- **Select the site.** A click, Enter or Space on the site frame's head
  (`.map-site-hit`), the location chip when it names a site, or "Open
  site" selects the site; the rail's first tab shows it, labelled
  "Site" ([screens/game](../../screens/game/handoff.md#tab-switching),
  Tab Switching). One thing is selected at a time, a box or a site.
- **Select the box.** As in [flows/act-on-a-box](../act-on-a-box/handoff.md#selecting-a-box)
  (Selecting a Box); a site box's Box tab adds its Hardware part: its
  array and its own part rows, the same rows and actions as in the Site
  tab ([screens/box-details](../../screens/box-details/handoff.md)), so
  a repair starts from either.
- **Read the status.** Each part row shows "● WORKING", "◆ FAILED" or
  "? NOT KNOWN" ([screens/site](../../screens/site/handoff.md#part-row),
  Part Row); a null status is never filled. Not known means the site is
  not attended and no hardware sensor reaches it: going on site, or
  remote hands, makes it known.
- **Speed.** Nothing in this flow changes the speed; only the player's
  own alert rules drop it.

## Going on Site

- **Go on site.** In the Site tab's Where You Are group
  ([screens/site](../../screens/site/handoff.md#components-and-content),
  Components and Content: Where You Are), "Go on site" sends
  `go_on_site` for the site at once, with no confirmation; its travel
  time and cost, the site's own fields, are written under the button.
  The button shows only when the listing offers it (not travelling, not
  on that site); busy until the answer.
- **Accepted.** The state and the listing are re-read; the travel cost
  is in the ledger; the location chip reads "You: travelling to The
  office · arrives 11:22" ([screens/game](../../screens/game/handoff.md#map),
  Map: Location chip); Where You Are's line gives the same arrival in
  the rail's form, with the time left
  ([screens/game](../../screens/game/handoff.md#formats), Formats:
  Wait).
  Focus moves to Where You Are's line.
- **Travelling.** No "Go on site" is offered anywhere while the trip
  runs; the statuses stay as known before it, since the player is not
  there yet.
- **Arrival.** The `arrived_on_site` notice (`○ INFO`, "Open site")
  enters the strip; the state and the listing are re-read; the chip
  reads "You: at The office", the frame's head shows "◉ YOU ARE HERE",
  the site's head shows "◉ ATTENDED", and the part statuses become known
  as the state gives them. The doers offered now include the player on
  site.
- **Staying.** The player stays on the site until they go to another:
  no action sends them back elsewhere, and being on a site costs
  nothing. "You: elsewhere" shows only before the first trip of a game
  that starts the player on no site.

## Getting a Part

- **A spare on the shelf.** The Site tab's Spares and Orders group
  lists the site's spares by model
  ([screens/site](../../screens/site/handoff.md#components-and-content),
  Components and Content: Spares and Orders); a swap offers the spares
  the listing names for that part.
- **Order.** In the Site tab's shop, which lists the game's models
  whose `sites` include this site, "Order" on a shown model opens its order form
  ([screens/site](../../screens/site/handoff.md#shop), Shop: Order;
  Order form): a count from 1 to 10, the server's price per part ("2 ×
  $110.00 each"), the lead time, Order and Cancel. Order sends
  `order_part` with `model` and `count`, once; busy until the answer.
- **Ordered.** The state and the listing are re-read; the order is a
  row in Spares and Orders with its model, count and arriving instant
  and time left; the price is in the ledger.
- **Delivered.** The `parts_delivered` notice (`○ INFO`, "Open site");
  the order row leaves and the spares grow, on the re-read.
- **Not available now.** Models the shop lists under "More: n not
  available now" show their reason and no order control
  ([screens/site](../../screens/site/handoff.md#shop), Shop: More).
- **Prices move.** A parts shortage changes a shown model's price or
  lead time from the re-read on; an order already placed keeps its own.
- **Order limit.** Order shows only while the listing offers
  `order_part` for that model.

## Swapping

- **Open the form.** "Swap" on a part's row
  ([screens/site](../../screens/site/handoff.md#part-row), Part Row:
  Swap), in the Site tab or the box's Hardware part, opens the repair
  form under the row ([screens/site](../../screens/site/handoff.md#repair-form),
  Repair Form). Swap shows only when the listing offers it for that
  part, whatever the part's status: the listing decides, the row's
  status chip does not.
- **Replacement.** The spares the listing names for the part, its
  first preselected (Repair Form: Replacement).
- **Doers.** The doers the listing gives, in its order, its default
  checked, each with the server's delay and cost (Repair Form: Doers):
  the player on site, remote hands, the player after travelling, the
  contractor. A doer the listing does not give is absent.
- **Summary.** One sentence restating the replacement, the doer, when
  and what it costs (Repair Form: Summary).
- **Confirm.** Sends `swap_part` with `model` and `by`, once (Repair
  Form: Confirm; Sending). Cancel or Escape closes the form and sends
  nothing; focus returns to Swap (Repair Form: Cancel).
- **At once.** By the player on site, remote hands or the contractor,
  the swap applies at the tick it lands on: the `part_swapped` notice
  (`○ INFO`), the state and the listing re-read, the row "● WORKING"
  with its new install date, the doer's cost in the ledger.
- **After travelling.** By the player while away from the site, the trip starts
  as Going on Site does (chip, travel cost) and the swap applies on
  arrival: `arrived_on_site`, then `part_swapped`. Until then the
  trip carries the swap as its `then` and the part its `pending`, the
  same instant: the part's row reads "Swap on arrival · arrives
  11:22:00 UTC · 40 min left"
  ([screens/site](../../screens/site/handoff.md#part-row), Part Row:
  Pending swap) and offers no second swap; the location chip says the
  trip.
- **A disk.** The swapped-in disk leaves the array degraded (or lost)
  until the player rebuilds: see [Rebuilding](#rebuilding).
- **A power supply.** A power supply swapped into a box that was down
  for want of one boots it: the box's `action` is a `boot`, "Booting"
  on the map and "Booting · up at 22:44:00 UTC" in the Box tab
  ([screens/box-details](../../screens/box-details/handoff.md#components-and-content),
  Components and Content: Progress line), always shown since the player
  made the swap; then it serves, its gauges showing data again from
  the first sample.

## Rebuilding

- **Rebuild array.** In the box's Hardware part, "Rebuild array" sends
  `rebuild_array` for the box at once, with no confirmation and a hint
  under it ([screens/box-details](../../screens/box-details/handoff.md),
  Hardware: Rebuild array). It shows only when the listing offers it;
  no hands are needed.
- **From afar.** The listing never depends on whether the box can be
  reached: from afar the rebuild needs the box reachable from the
  player and powered (its console, not its system). When it is not,
  the action is accepted and fails with `action_failed` `unreachable`,
  "Could not reach App server." (`△ WARNING`, "Open box"), which says
  no why. A lost array is reinstalled the same way.
- **Started.** The `rebuild_started` notice (`○ INFO`, "Open box"); the
  box's `action` is the `rebuild`, always shown as the player's own:
  the Box tab's array summary and the Site tab's read "Rebuilding ·
  ends 18:20:00 UTC · 7 h 38 min left" with its bar, and the map box
  "○ Rebuilding · ends 18:20"
  ([screens/game](../../screens/game/handoff.md#formats), Formats:
  Wait). The array's chip reads "○ REBUILDING" when the state is known,
  "? NOT KNOWN" otherwise.
- **[v0.5.2 changed]** **Runs to its end.** A rebuild cannot be stopped, and counts as in
  progress until its scheduled end unless a disk failure halts it at
  once: one that loses its array, or that of the replacement disk it
  copies onto.
- **Finished.** The `rebuild_finished` notice (`○ INFO`); the array
  reads "● OK" on the re-read.
- **[v0.5.2 changed]** **Failed.** The `rebuild_failed` notice (`◆ CRITICAL`) is worded by
  its `cause`: `unreadable_sector` (a disk could not read a sector
  back), `member_failed` (another disk of the array failed during the
  rebuild) or `replacement_failed` (the disk the rebuild copies onto
  failed) ([screens/game](../../screens/game/handoff.md#notice-wording),
  Notice Wording: rebuild_failed), sent at the scheduled end for
  `unreadable_sector` and at the failure for the other two. The
  rebuild's line goes. For the first two the array reads "◆ LOST" and
  the box is down.
- **[v0.5.2 new]** **Replacement failed.** For `replacement_failed` the array is not
  lost: it reads "△ DEGRADED" where known, the box serves on, and
  "Rebuild array" is listed again. The player swaps the failed
  replacement (through Swapping), then presses "Rebuild array".
- **Lost array.** The player swaps every failed member (each through
  Swapping), then presses "Rebuild array" again, which starts the
  reinstall: the box's `action` `reinstall`, "Reinstalling · ends
  22:40:00 UTC · 11 h 58 min left" at the Box tab's top and in the
  Site tab, "○ Reinstalling · ends 22:40" on the map. The
  `reinstall_finished` notice (`○ INFO`); the box's `action` is then a
  `boot`, "Booting", and the box serves once up.
- **Nothing to rebuild.** A rebuild with no replaced member, or on an
  array that is fine, ends with the `action_failed` notice (`△
  WARNING`, worded from its reason: no replacement, array ok).

## Repair Tickets

A repair ticket goes through the Suppliers drawer
([screens/suppliers](../../screens/suppliers/handoff.md)): sent there,
followed there to its outcome.

- **Open repair ticket.** On a line, a part of the landlord's, or a
  part of a box under a support contract, "Open repair ticket"
  ([screens/site](../../screens/site/handoff.md#part-row), Part Row:
  Open repair ticket) opens the Suppliers drawer with the New Repair
  Ticket form open on the card of the part's supplier, the part chosen
  ([screens/suppliers](../../screens/suppliers/handoff.md#opening-the-drawer),
  Opening the Drawer: From a part row). Its hint names the supplier by
  its label and the expected-by instant the entry gives, or, when the
  entry gives none, the supplier's clock in words ("Fibrelink repairs
  it within 9 business hours"). It sends nothing. It shows only
  while the listing offers `open_ticket` on the part, so never while a
  repair ticket is open on it. The drawer's own "New repair ticket"
  button on a supplier's card opens the same form, its first part
  chosen ([screens/suppliers](../../screens/suppliers/handoff.md#supplier-card),
  Supplier Card: New repair ticket).
- **The form.** The part, from the listing's `open_ticket` entries
  naming that supplier; "What is wrong", optional, only when the entry
  offers `about` (`down`, `slow`, `other`; "Not said" by default,
  sending none); the expected-by instant as the entry gives it in a
  read of the listing made as the form opens, shown only once that
  read has answered; and its
  cost, always `0.00` noted `included` (a repair ticket costs nothing);
  one sentence
  restating the choice
  ([screens/suppliers](../../screens/suppliers/handoff.md#new-repair-ticket),
  New Repair Ticket: Fresh read; Part; What is wrong; Figures; Summary). No second
  confirmation: the form is the review.
- **Send.** "Send repair ticket" sends `open_ticket` on the part, with
  `about` when one is chosen, once; busy until the answer (New Repair
  Ticket: Send). Cancel or Escape closes the form and sends nothing
  (New Repair Ticket: Cancel).
- **Opened.** On acceptance the form closes and the re-read view puts
  the repair ticket, "○ OPEN", at the top of its supplier's card's
  open repair tickets, with the expected instant and the time left
  ([screens/suppliers](../../screens/suppliers/handoff.md#new-repair-ticket),
  New Repair Ticket: Accepted); focus moves to it. The
  `ticket_opened` notice (`○ INFO`, "Open in Suppliers", opening the
  drawer at the notice's `ticket`) follows, and
  the Site tab's Repair Tickets group shows the same repair ticket
  ([screens/site](../../screens/site/handoff.md#repair-tickets),
  Repair Tickets: Repair ticket row).
- **Waiting.** The repair ticket keeps its instant; once it is past,
  the time left goes; it reads overdue only if the server says so
  ([screens/suppliers](../../screens/suppliers/handoff.md#repair-ticket),
  Repair Ticket: Wait).
- **Closed.** The `ticket_resolved` notice (`○ INFO`, "Open in
  Suppliers"), worded by status
  ([screens/game](../../screens/game/handoff.md#notice-wording),
  Notice Wording: ticket_resolved); on the re-read, the repair ticket
  moves to its card's closed repair tickets with its status: "● FIXED",
  "● NO FAULT FOUND" (the supplier found the part working; nothing was
  broken), or another status as sent
  ([screens/suppliers](../../screens/suppliers/handoff.md#repair-ticket),
  Repair Ticket: Status). The part's row follows the state. A disk the
  vendor replaced leaves its array degraded until Rebuild array.
- **Known incident.** When a network outage is running at the part's
  site at the clock's end, the `ticket_updated` notice (`○ INFO`, "Open
  in Suppliers") says so
  ([screens/game](../../screens/game/handoff.md#notice-wording),
  Notice Wording: ticket_updated); the repair ticket reads "△ KNOWN
  INCIDENT" and stays among the open ones; it closes when the outage
  ends, with `ticket_resolved` and nothing to fix at the company's end
  (Repair Ticket: Status; Thread).

## Installing

Installing during play is proposed, the owner to confirm; its items
stand apart, so a "no" removes this section and the "Install a part"
controls alone.

- **Install a part.** "Install a part" in the box's Hardware part (a
  power supply into a free bay) or in the Site tab (a switch, a UPS, a
  line) ([screens/site](../../screens/site/handoff.md#part-row), Part
  Row: Install a part) opens the repair form with the models the
  listing offers as its Replacement. It shows only when the listing
  offers `install_part`.
- **With a doer.** A power supply, a switch or a UPS takes a doer, as
  Swapping does; on confirm, `install_part` with `model` and `by`; the
  `part_installed` notice (`○ INFO`) and a new part row.
- **A line.** A line has no doer: the form shows its monthly fee and
  the ISP's lead time instead (Repair Form: Line subscription); on
  confirm, `install_part` with `model`; the service fee joins the next
  30 days from the next 1st; the `line_installed` notice (`○ INFO`)
  when the ISP has installed it.

## Routing Rules

- **Cause notice.** "Open site" or "Open box" in a notice row selects
  that site or box and shows the rail's first tab on it.
- **Site head or location chip activated.** Select the site; the
  first tab reads "Site"; a box selection is replaced.
- **Not known.** A part, an array or the power the player cannot see
  reads "? NOT KNOWN"; the way to know is Go on site, or the site's
  remote hands, or a hardware sensor the scenario grants.
- **Go on site pressed.** Send `go_on_site`; on acceptance, re-read
  the state and the listing; the chip reads travelling.
- **Arrived.** On `arrived_on_site`, re-read the state and the
  listing; switch no tab.
- **No spare.** Swap is absent; the player orders (Order), or opens a
  repair ticket where the listing offers one.
- **Not on site and no remote hands.** The doers are the player after
  travelling and, when the site has one, the contractor; the default
  is the listing's.
- **Shared premises.** The landlord's switch and line carry
  "LANDLORD'S" and only the "Open repair ticket" the listing gives:
  never Swap or Install.
- **Swap or install confirmed.** Send the action with the form's
  choices; on acceptance, close the form, re-read the state and the
  listing; focus to the part's row.
- **Disk swapped.** The array stays degraded (or lost) until "Rebuild
  array".
- **Rebuild pressed.** Send `rebuild_array`; on acceptance, re-read;
  focus to the array's state.
- **[v0.5.2 changed]** **Rebuild failed.** On `rebuild_failed`, re-read. For
  `replacement_failed` the array is still degraded: the way back is a
  swap of the failed replacement, then "Rebuild array". Otherwise the
  array is lost: a swap of every failed member, then "Rebuild array".
- **Open repair ticket pressed.** Open the Suppliers drawer (closing
  the briefing or glossary drawer) with the New Repair Ticket form on
  the part's supplier's card, the part chosen; focus to the form's
  Part select. Nothing is sent.
- **Repair ticket sent.** Send `open_ticket` with the form's part and
  `about`; on acceptance, close the form, re-read the state and the
  listing; focus to the new repair ticket; on refusal, the form stays
  open with its words (New Repair Ticket: Refused).
- **Repair ticket opened or resolved.** On `ticket_opened` or
  `ticket_resolved`, re-read the state and the listing; the drawer, if
  open, follows the view.
- **Open in Suppliers.** On a repair ticket's notice or row, open the
  Suppliers drawer at that repair ticket; switch no tab.
- **Order placed or delivered.** On acceptance and on
  `parts_delivered`, re-read the state and the listing.
- **Action failed.** On `action_failed`, re-read the state and the
  listing; the notice is the outcome, nothing is shown under a control.
- **Action refused.** Its words under the control that sent it, per
  [flows/connection](../connection/handoff.md#refusals-in-words)
  (Refusals in Words); the listing is re-read and nothing is resent; a
  repair form stays open with its words (Repair Form: Refused).
- **Site becomes unreachable mid-repair.** A rebuild, an order, a trip
  or a repair ticket runs on: the server's instants stay shown; a
  status, array or power the player can no longer see turns "? NOT
  KNOWN" on the re-read, and the progress shows only while known; the
  outcome notices arrive as scheduled.
- **Watching or ended.** No Go on site, Swap, Order, Rebuild array,
  Open repair ticket, Install a part, repair form, New repair ticket or
  its form; the location, the
  parts, the spares, the orders, the suppliers and the repair tickets
  read as for the player, "Open in Suppliers" included.
- **Reconnecting or server unreachable.** Every control that changes
  the game is `aria-disabled` with "Reconnecting…"; reading works on
  the last data.
- **Game ends.** An open repair, order or repair ticket form closes
  without sending.
