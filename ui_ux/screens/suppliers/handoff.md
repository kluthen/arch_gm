# Suppliers: handoff

> **Changes since v0.5**
> - *Changed:* the drawer sits beside a rail of four tabs ([Suppliers: handoff](#suppliers-handoff))
> - *Removed:* nothing

**[v0.6 changed]** `drawer-suppliers`: a non-modal drawer on the game screen, over the map
column, where the player sends repair tickets to the company's suppliers
and follows them. One card per supplier: the landlord of shared
premises, the ISP of an internet line model, a hardware vendor under a
support contract; later kinds (a cloud provider's support desk) are one
more card. The reasoning is in [intent.md](intent.md); the behaviour is
the v0.4 master spec's supplier interface
([specs/versions/v0.4/master-spec.md](../../../specs/versions/v0.4/master-spec.md),
sections 10 and 12.2). The flow around it is
[flows/repair-hardware](../../flows/repair-hardware/handoff.md).

Every visual value below is a token or class of
[ui_common.css](../../ui_common.css). Every string is given verbatim;
`{braces}` are filled by the UI. The examples are at the clock Mon
2027-02-08 10:42:00 UTC, as in [screens/game](../game/handoff.md#formats)
(Formats: Wait).

## Layout Tree

```
div.drawer  drawer-suppliers                  (inside .layout-game-body, over the map column;
                                               role=dialog, aria-modal=false, aria-labelledby its h2)
  .drawer-head
    h2.section-title  "Suppliers"             (.term: supplier; tabindex -1)
    button.btn.btn-quiet.btn-sm  "Close"
  div.stack-lg.drawer-body  drawer-body
    p.ink-2  lead                             (.term: repair ticket)
    div  suppliers-status                     (role=status, .visually-hidden: the drawer's answers)
    section.supplier-card  (one per supplier, in the view's order; aria-labelledby its h3)
      header.stack
        span.kind-tag  kind                   ("LANDLORD", "ISP", "VENDOR", or the kind as sent)
        h3.section-title  name                (the supplier's label; tabindex -1)
        p.ink-2  covers                       (what it repairs; .term: support contract on a vendor's)
        dl.facts  terms                       (Response; Business hours; each only when given)
      button.btn.btn-sm  "New repair ticket"  (only when the listing offers open_ticket on a part it covers;
                                               aria-expanded, aria-controls its form)
      form.ticket-form  new-ticket            (only while open; inline, under the button)
        div.field  part                       (label "Part"; select.select, the listing's entries)
        div.field  about                      (only when the entry offers `about`; label "What is wrong";
                                               select.select)
        dl.facts.data  figures                (Expected by; Cost, only when given)
        p.repair-summary  summary
        div.cluster
          button.btn.btn-primary  "Send repair ticket"
          button.btn  "Cancel"
        div  (aria-live=polite)
          p.field-error  refusal              (only when refused)
      h4.caps.ink-3  "Open repair tickets"    (only when it has one)
      ul.stack  open-list
        li.repair-ticket                      (one per open ticket, newest opened first)
          div.repair-ticket-head
            span.kind-tag  "REPAIR TICKET"
            span.repair-ticket-title  part    (tabindex -1)
            span.chip.ticket-status  status
          p.repair-ticket-due  wait           (open tickets only: "expected by … · … left")
          ol.ticket-thread  events            (Opened; Expected by; Known incident; Closed)
      h4.caps.ink-3  "Closed repair tickets"  (only when it has one)
      ul.stack  closed-list                   (newest closed first; three shown, the rest behind the toggle)
        li.repair-ticket                      (as above, without the wait)
      button.btn.btn-quiet.btn-sm  "Show all {n} closed repair tickets"
                                              (only past three; aria-expanded, aria-controls closed-list)
      p.empty-state  no ticket                (only when the supplier has no repair ticket
                                               and no form is open in the card)
```

- **Drawer place.** `drawer-suppliers` is a `.drawer`, anchored in
  `.layout-game-body` at `--z-drawer`, exactly as `drawer-briefing`
  ([screens/briefing](../briefing/handoff.md#layout-tree): Drawer
  place): it covers the left part of the map column, never the top bar,
  the banners or the alert strip, which stay above it and usable. It is
  `--drawer-w` wide and scrolls on its own under its sticky
  `.drawer-head`.
- **Non-modal.** The game runs while the drawer is open: the clock, the
  map, the rail, the top bar and the alert strip keep working, and
  notices keep arriving.
- **One drawer at a time.** Opening this drawer closes the briefing or
  the glossary drawer, and opening either of them closes this one; the
  opener of the one that closed gets no focus.
- **Data sources.** The player view's `suppliers` and `tickets`, the
  asset inventory (to name a ticket's part and its site or box), and
  the action listing's `open_ticket` entries. The drawer reads them as
  the game screen holds them, and re-reads nothing of its own.
- **Kept all game.** Every supplier and every repair ticket of the game
  stays in the view to its end: a supplier is never removed, and a
  closed repair ticket stays with its outcome. A supplier can be added
  during play (an internet line subscribed):
  its card then appears in the view's order, in one step, without
  motion.

## Components and Content

### Drawer

- **Heading.** `h2.section-title` "Suppliers", "Suppliers" marked as a
  `.term` (supplier).
- **Close.** `button.btn.btn-quiet.btn-sm` "Close", accessible name
  "Close suppliers".
- **Lead.** `p.ink-2` "The companies you buy a service from. When
  something of theirs breaks, send them a repair ticket; a notice says
  when it closes." "repair ticket" marked as a `.term`.
- **Status region.** `suppliers-status`, a `div` with `role="status"`,
  `.visually-hidden`: it carries the drawer's answers ("Repair ticket
  sent to Fibrelink for Internet line line1.").
- **Card order.** One `.supplier-card` per supplier in the view's
  `suppliers`, in the view's order. The order is the server's; the UI
  does not sort suppliers.
- **Terms.** Marked once in the drawer, on the first place each
  appears: supplier (heading), repair ticket (lead), support contract
  (the first vendor card's covers line), business hours (the first
  card's Business hours label), no fault found (on "no fault found" in
  the first thread line "Closed: no fault found"), known incident (on
  "Known incident" in the first Known incident thread line). The
  status chips carry none: the thread lines and the drawer define
  their words. The kind words are values: not marked here; the
  glossary drawer lists landlord and ISP.

### Supplier Card

`.supplier-card`, a `section` labelled by its `h3`. Example: the ISP
`fibrelink`, label "Fibrelink", covering the line `line1` at The office.

- **Kind tag.** `.kind-tag` from the supplier's `kind`: `landlord`
  "LANDLORD", `isp` "ISP", `vendor` "VENDOR". Any other kind shows as
  sent, underscores as spaces ("cloud_provider" reads "CLOUD
  PROVIDER"), with the card otherwise unchanged: a later kind needs no
  design of its own.
- **Name.** `h3.section-title`, `tabindex="-1"`: the supplier's
  `label` ("Fibrelink", "Hartley Properties", "Serverline").
- **Covers.** `p.ink-2`, what the supplier repairs, from the sites and
  parts the view says it covers, by kind:
  - **Landlord's.** "Repairs the network at Hartley incubator": the
    covered sites' labels, joined with ", " and a final " and ".
  - **ISP's.** "Repairs Internet line line1 at The office": each
    covered part by its Part Row name
    ([screens/site](../site/handoff.md#part-row): Name) and its site's
    label, joined with ", ".
  - **Vendor's.** "Replaces failed parts of App server, under a support
    contract": the boxes of the covered parts, by label, joined with ",
    " and " and "; "support contract" a `.term` on the first vendor
    card.
  - **Other kinds.** "Covers {parts}": the covered parts by Part Row
    name, or the covered sites' labels when it gives no part.
- **Response.** `dl.facts` row "Response": the supplier's clock in the
  server's words, as sent ("within 9 business hours", "best effort, 3
  business days"). Absent when the view gives none. The UI never words
  a clock of its own.
- **Business hours.** `dl.facts` row "Business hours" ("business
  hours" a `.term` on the first card): the supplier's business hours as
  the Site tab's head writes a site's ("09:00–18:00, Mon–Fri", then "
  (UTC+01:00)"), when the view gives them: it does when the supplier's
  clock counts business hours, and gives none otherwise. A supplier
  covering several sites gives each site's hours: each is named before
  its own, joined with "; ": "The office: 09:00–18:00, Mon–Fri
  (UTC+01:00); The colo: 08:00–17:00, Mon–Fri (UTC+00:00)".
- **New repair ticket.** `button.btn.btn-sm` "New repair ticket",
  accessible name "New repair ticket to Fibrelink", `aria-expanded`
  and `aria-controls` its form. Present only when the action listing
  offers `open_ticket` on at least one part whose entry names this
  supplier; absent, never disabled, otherwise. It opens the
  [New Repair Ticket](#new-repair-ticket) form under it, and closes it
  when pressed again.
- **Open repair tickets.** `h4.caps.ink-3` "Open repair tickets", then
  a `ul.stack` of [Repair Ticket](#repair-ticket) rows: the card's
  tickets whose `closed` is null (status `open`, `known_incident`, or a
  status this version does not know), newest `opened` first. Shown only
  when there is one.
- **Closed repair tickets.** `h4.caps.ink-3` "Closed repair tickets",
  then a `ul.stack` of rows: the card's tickets with a `closed`
  instant, newest `closed` first. Shown only when there is one.
- **Show all.** Past three closed tickets, only the newest three show,
  then `button.btn.btn-quiet.btn-sm` "Show all 7 closed repair
  tickets", `aria-expanded`, `aria-controls` the closed list; pressed,
  it shows them all and reads "Show fewer". Not remembered: the list
  folds again when the drawer closes.
- **No repair ticket.** `p.empty-state` when the card has no ticket:
  "No repair ticket with Fibrelink yet. When something it repairs
  breaks, send one here; it stays listed with its outcome." Not shown
  while the card's New Repair Ticket form is open: the form already
  says what to do, and the sentence returns if it is cancelled.

### Repair Ticket

`.repair-ticket`, the Site tab's repair ticket row
([screens/site](../site/handoff.md#repair-tickets): Repair ticket row)
in the drawer's fuller form: its head, its wait, and its thread.
Example: a repair ticket on `line1`, opened Mon 2027-02-08 10:02,
expected Wed 2027-02-10 17:00.

- **Head.** `.repair-ticket-head`, one line, wrapping when narrow:
  `.kind-tag` "REPAIR TICKET", the part, the status chip.
- **Part.** `.repair-ticket-title`, `tabindex="-1"` (the target of the
  openers that point at a ticket): the ticket's `part` by its Part Row
  name ([screens/site](../site/handoff.md#part-row): Name), then
  `span.ink-2` " · The office" (the part's site) or " · App server"
  (its box). A part the inventory no longer lists shows its id as sent.
- **Status.** `span.chip.ticket-status`, from the ticket's `status`:
  - **Open.** `open`: `.chip-info` "○ OPEN".
  - **Fixed.** `resolved`: `.chip-ok` "● FIXED".
  - **No fault found.** `no_fault_found`: `.chip-neutral` "● NO FAULT
    FOUND". Never `.chip-crit`: nothing was broken.
  - **Known incident.** `known_incident` on a ticket whose `closed` is
    null: `.chip-warn` "△ KNOWN INCIDENT": a network outage is running
    at the part's site, and the ticket closes when that outage ends.
  - **Known incident closed.** `known_incident` on a ticket with a
    `closed` instant (the outage over): `.chip-neutral` "● KNOWN
    INCIDENT". Never `.chip-ok`: nothing was fixed at the company's
    end; never warn any more: nothing is running.
  - **Other status.** Any other value: `.chip-neutral`, the status as
    sent in capitals, underscores as spaces, no glyph.
- **Wait.** `p.repair-ticket-due`, on a ticket whose `closed` is null
  only: "expected by Wed 2027-02-10 17:00 UTC · 2 d 6 h 18 min left",
  per [screens/game](../game/handoff.md#formats) (Formats: Wait): on
  the clock's game day the instant is a Short time, to the second
  ("expected by 17:00:00 UTC · 6 h 18 min left"), as in the Site tab. The
  time left is clock time, never business hours. Once the instant is
  past, the time left goes and the instant stays; "overdue" shows only
  when the server says so.
- **Thread.** `ol.ticket-thread`, the ticket's dated events in time
  order, each an `li` with a `time` (`datetime` the instant) in `.data`
  and its words, carrying `data-event` (`opened`, `expected`,
  `known_incident`, `closed`), and `data-future="true"` on an Expected
  by still ahead of the clock (ui_common.css 4.39); instants per [screens/game](../game/handoff.md#formats)
  (Formats: Minute instant):
  - **Opened.** "Mon 2027-02-08 10:02 UTC · Opened". When the ticket
    carries an `about`: " · reported down", " · reported slow", "
    · reported as something else" (an unknown value as sent).
  - **Expected by.** "Wed 2027-02-10 17:00 UTC · Expected by". Shown on
    every ticket, closed ones included, so a closed ticket says how its
    close compared with its clock.
  - **Known incident.** On a ticket that carries `known_incident_at`,
    open or closed: "Wed 2027-02-10 17:00 UTC · Known incident: a
    network outage at The office; the repair ticket closes when the
    outage ends.", the instant the ticket's `known_incident_at`, the
    part's site named by its label. In time order, it falls at or
    after Expected by (the status is set at the supplier's clock's
    end).
  - **Closed.** On a ticket with a `closed` instant, by its status:
    - **Closed fixed.** `resolved`: "Wed 2027-02-10 14:31 UTC ·
      Closed: fixed".
    - **Closed no fault.** `no_fault_found`: "· Closed: no fault
      found".
    - **Closed known incident.** `known_incident`: "Wed 2027-02-11
      08:15 UTC · Closed: known incident, the outage is over". The
      instant is the ticket's `closed`, the outage's end.
    - **Closed other.** Any other status: "· Closed: " then the status
      as sent, underscores as spaces ("Closed: replaced under
      warranty").
- **Thread is the extension point.** Each event is one `li` of the same
  shape; a later version's messages, replies, escalations or severity
  changes are more events in the same list, in time order.
- **Never a bare ticket.** Every visible and accessible string says
  "repair ticket", never "ticket" alone.
- **Accessible name.** The `li` has none of its own; the title, chip,
  wait and thread read in order. The status chip's glyph is
  `aria-hidden`; its word carries the state.

### New Repair Ticket

`.ticket-form`, inline in the card under its "New repair ticket"
button: the part, what is wrong if the listing asks, when it is
expected, then one confirm. No second confirmation: the form is the
review. Its figures are the listing's; it computes nothing. Example:
Fibrelink, the entry `open_ticket` on `line1`.

- **Fresh read.** Each time the form opens (New repair ticket pressed,
  or the drawer opened at the form from a part row), it reads the
  listing again (`GET /v1/games/{id}/actions`): an entry's expected-by
  instant is computed from the time of asking, and a listing read on
  an earlier notice can be minutes old on a running game. Until a
  read begun at the opening has answered, the form is Reading;
  changing the part does not read again. Any later read of the listing
  that answers while the form is open shows its figures in the same
  way.

- **Form frame.** `form.ticket-form`, the info tint and info left edge
  of the Site tab's repair form, `aria-label` "New repair ticket to
  Fibrelink".
- **Part.** `.field`, `label` "Part", a `select.select` whose options
  are exactly the listing's `open_ticket` entries naming this supplier,
  in the listing's order, each worded as the ticket's Part ("Internet
  line line1 · The office"). With one entry the select still shows, its
  one option chosen. Opened from a part row, that part is chosen.
  Otherwise the first entry is.
- **What is wrong.** `.field`, `label` "What is wrong", `.field-hint`
  "Optional. The supplier reads it; it does not change the repair.", a
  `select.select`: "Not said" (the default; sends no `about`), then the
  values of the entry's optional `about` enum in the listing's order:
  `down` "Down", `slow` "Slow", `other` "Something else" (a value this
  version does not know shows as sent, underscores as spaces). Shown
  whenever the chosen entry declares `about`, which every `open_ticket`
  entry does.
- **Figures.** `dl.facts.data` for the chosen entry:
  - **Expected by.** "Expected by": the entry's expected-by instant in
    the Wait form: "Wed 2027-02-10 17:00 UTC · 2 d 6 h 18 min left",
    from the opening's read once it has answered. Absent when the
    entry gives none.
    - **Reading.** While the opening's read is under way, the row
      stays ("Expected by" in its `dt`) but its `dd`, with
      `aria-busy="true"`, shows no instant: never the instant of the
      listing held before the form opened. It is empty until
      `--skeleton-label-after`, then holds `span.ink-3` "Loading…".
      The row is shown when the held entry has an expected-by instant.
    - **Read failed.** The opening's read gets an error or no answer:
      the `dd` holds `span.ink-2` "Could not load it. The repair
      ticket will show it once sent." and still no instant. The form
      stays usable; its next opening, or any later read of the listing,
      reads it again. The game screen shows the listing's failure as
      its own (the Box and Site tabs' actions).
  - **Cost.** "Cost": the entry's `cost`, an amount per
    [screens/game](../game/handoff.md#formats) (Formats: Amount), then
    " · " and the entry's note as sent: "$0.00 · included" (a repair
    ticket costs nothing: the line's fee, the support contract's fee or
    the landlord's rent covers it). The UI adds no word of its own
    beyond the note; an entry with no note shows the amount alone.
- **Summary.** `p.repair-summary`, restating the choice: "Fibrelink
  will look at Internet line line1 at The office, expected by Wed
  2027-02-10 17:00 UTC. A notice says when the repair ticket closes."
  Without an expected-by instant, the clause from ", expected by" to
  the full stop goes, as it does while the form is Reading and after a
  failed read: "Fibrelink will look at Internet line line1 at The
  office. A notice says when the repair ticket closes." It follows the
  chosen part. A part in a box is
  placed by its box, as the ticket's Part is: "Serverline will look at
  Disk d1 in App server, expected by …". The instant here is always a
  Minute instant, with no time left (Expected by gives it).
- **Send.** `button.btn.btn-primary` "Send repair ticket", accessible
  name "Send repair ticket to Fibrelink". It sends `POST
  /v1/games/{id}/actions` `{kind: "open_ticket", target: "line1",
  params: {}}`, or `params: {about: "slow"}` when a value is chosen.
  While the answer is awaited the form has `aria-busy="true"` and Send
  is `aria-disabled`.
  - **While reading.** While the form is Reading, Send is
    `aria-disabled="true"`, described by a `span.visually-hidden`
    "Loading…" (its own id); pressing it, or Enter in the form, sends
    nothing: the form is the review, and its instant is not yet shown.
    After a failed read Send works again, without the instant.
- **Cancel.** `button.btn` "Cancel": closes the form, nothing sent.
- **Accepted.** The form closes; `suppliers-status` says "Repair ticket
  sent to Fibrelink for Internet line line1."; the re-read view adds
  the ticket at the top of the card's open repair tickets, in one step,
  without motion; the re-read listing drops the part from the form's
  choices and, with no part left, the card's "New repair ticket"
  button. The `ticket_opened` notice arrives in the alert strip as for
  any action.
- **Refused.** The refusal's words in `p.field-error` under the
  buttons, in a container with `aria-live="polite"`, worded per
  [flows/connection](../../flows/connection/handoff.md#refusals-in-words)
  (Refusals in Words) with the part's name for `{box label}`. The form
  stays open with the player's choices. Never retried.
- **Part gone.** When the re-read listing no longer offers the chosen
  part, the select drops it and chooses the first remaining entry; with
  none left the form closes, `suppliers-status` says "Fibrelink has
  no part to take a repair ticket on now.", and focus, if it was in the
  form, moves to the card's name (`h3`, `tabindex="-1"`).
- **One form at a time.** At most one `.ticket-form` is open in the
  drawer: opening another closes the first, its choices dropped.
- **Later slots.** No free text and no severity in v0.4. A later
  version's description, severity or support plan priority is one more
  `.field` above the figures, under the same summary and the same
  single confirm.

## Opening the Drawer

- **Suppliers button.** In the game screen's top bar
  ([screens/game](../game/handoff.md#top-bar)): `button.btn.btn-sm`
  "Suppliers", `aria-expanded` reflecting the drawer, `aria-controls`
  `drawer-suppliers`. Present only in a game whose view gives at least
  one supplier. Pressing it opens the drawer at its top, or closes it
  when open. While the top bar is folded it is the "Suppliers" item of
  the top bar's View menu, which does the same.
- **From a repair ticket row.** The Site tab's repair ticket rows and
  its Repair Tickets part carry `.btn .btn-quiet .btn-sm` "Open in
  Suppliers", accessible name "Open in Suppliers: repair ticket on
  Internet line line1". It opens the drawer at that ticket: its card
  scrolled into view, the closed list unfolded if the ticket sits
  behind Show all.
- **From a part row.** The part row's "Open repair ticket" (for an
  `open_ticket` entry) opens the drawer with the New Repair Ticket form
  open on that entry's supplier's card, the part chosen. It sends
  nothing: Send does.
- **From a notice.** The `ticket_opened`, `ticket_updated` and
  `ticket_resolved` notices carry the link "Open in Suppliers", which
  opens the drawer at the notice's `ticket` (its id): its card scrolled
  into view, the closed list unfolded if the ticket sits behind Show
  all.
- **Already open.** When the drawer is open, each opener above moves it
  to its target rather than closing it; only the Suppliers button
  closes it.

## Focus and Keyboard

- **Opened plainly.** From the Suppliers button, focus moves to the
  drawer's heading (`tabindex="-1"`), so a screen reader starts at
  "Suppliers".
- **Opened at a ticket.** From a repair ticket row or a notice, focus
  moves to the ticket's `.repair-ticket-title`.
- **Opened at the form.** From a part row, focus moves to the form's
  Part select, the part already chosen.
- **New repair ticket.** Pressing it moves focus to the Part select.
- **After sending.** On acceptance, focus moves to the new ticket's
  `.repair-ticket-title` once the re-read view shows it (the only open
  ticket on that part); until then it rests on the card's `h3`.
- **After refusal.** Focus stays on Send; the refusal is announced.
- **After cancel.** Focus returns to the card's "New repair ticket"
  button, or to the card's `h3` when the form was opened from a part
  row and that button is absent.
- **Escape order.** Escape inside an open form closes the form (as
  Cancel); the next Escape, or Escape elsewhere in the drawer, closes
  the drawer. An open term tip closes first of all.
- **Drawer closes.** Escape, Close, or the Suppliers button: the drawer
  closes and focus returns to the control that opened it. If that
  control is gone (a notice scrolled out of the strip, a part row no
  longer offering its action), focus goes to the Suppliers button ("View"
  while the top bar is folded).
- **Not a trap.** Non-modal: the drawer is a child of
  `.layout-game-body` before the map, so Tab past its last control
  reaches the map and Shift+Tab before its first reaches the alert
  strip or the top bar; the drawer stays open.
- **Tab order in a card.** The name is not a tab stop; then New repair
  ticket, the form's controls when open, each ticket's terms, Show all.
  Tickets are read, not focused, except as an opener's target.

## Responsive Behavior

- **Compact.** From `--bp-min` to below `--bp-standard`: the drawer at
  its compact `--drawer-w`, never wider than the map column. A ticket's
  head wraps its chip under the title; the form's buttons wrap in their
  `.cluster`.
- **Standard.** From `--bp-standard` to below `--bp-wide`: the drawer
  at `--drawer-w`. The design size.
- **Wide.** From `--bp-wide`: as standard; it covers less of the map.
- **Short.** Below `--bp-short` in height: unchanged; the cards scroll
  under the sticky `.drawer-head`.
- **Projection mode.** Tokens only: larger type, heavier strokes and
  Projection's inks; the drawer keeps its width, so its lines wrap
  more. The Suppliers button folds into the View menu with the top bar.

## States

- **Empty.** A supplier with no repair ticket: its card's No repair
  ticket sentence. The drawer itself is never empty: the Suppliers
  button exists only once the view gives a supplier, and a supplier is
  never removed.
- **Loading.** Until the game's view is first read: two `.skeleton`
  card blocks (a kind line, a name line, two text lines) in the drawer
  body, and a `p.loading-line` "Loading…" after
  `--skeleton-label-after`. A re-read keeps what is shown, but for the
  form's expected-by instant (Reading, below).
- **Reading.** The form's read of the listing as it opens, per [New
  Repair Ticket](#new-repair-ticket): Fresh read; Figures: Expected by
  (Reading; Read failed); Send (While reading). Under Reconnecting the
  read waits for the connection, whose own read of the listing ends
  it.
- **Error.** None of its own: the drawer reads the view and the listing
  the game screen holds, and their read errors are the game screen's;
  the form's own read of the listing, failed, words its expected-by
  instant as Read failed.
  A send that gets no answer from the server says "The server cannot
  be reached right now." in the form's `p.field-error`, and the form
  stays with the player's choices.
- **Refused.** A refused repair ticket, per [New Repair
  Ticket](#new-repair-ticket): Refused.
- **Sending.** The form `aria-busy`, Send `aria-disabled`, per [New
  Repair Ticket](#new-repair-ticket): Send.
- **Waiting on a supplier.** An open repair ticket shows its expected
  instant with the time left, per [Repair Ticket](#repair-ticket):
  Wait; past the instant the time left goes and the instant stays;
  "overdue" only when the server says so.
- **Watching.** Read-only: the cards, tickets and threads as in play;
  no New repair ticket button and no form. The Suppliers button, the
  repair ticket rows' and the notices' openers work as in play.
- **Ended.** As Watching: read-only, the whole record kept.
- **Reconnecting.** As the Site tab and the map, under the game
  screen's Reconnecting banner ([screens/game](../game/handoff.md#states):
  Reconnecting):
  - **Controls.** New repair ticket and Send stay in place with
    `aria-disabled="true"`, described by "Reconnecting…" (the game
    screen's wording), each through its own `span.visually-hidden`
    "Reconnecting…"; pressing either does nothing. An open form keeps the player's
    choices. Both work again once the connection is back. Close, Show
    all and the openers keep working.
  - **Time left.** Each wait's time left stops with the clock.
  - **Not current.** After `--stale-after` without a frame, as the
    map's frame heads: each repair ticket's status chip carries
    `data-stale="true"` and opens with a `.visually-hidden` "Last
    known: " inside the chip, before its glyph and word, which read as
    shown: "Last known: OPEN". The content otherwise stays as last
    read.
- **Server unreachable.** As Reconnecting, under the game screen's own
  Unreachable banner.
- **Game left.** As Ended: read-only, no form; an open form closes.
- **Known incident set.** When a `ticket_updated` notice arrives
  (`known_incident`), the re-read view moves the ticket's chip to
  "△ KNOWN INCIDENT" and adds the Known incident line to its thread, in
  one step, without motion; the ticket stays in the open list.
- **Known incident closed.** When the outage ends, the
  `ticket_resolved` notice arrives and the re-read view gives the
  ticket its `closed` instant: it moves to the top of the closed list,
  its chip neutral, its thread ending "Closed: known incident, the
  outage is over".
- **Other edge cases.** No data, Not monitored, Not yet known, Not
  known, Action in progress, Held, Limit reached, Estimate and Open
  offer do not arise here.
