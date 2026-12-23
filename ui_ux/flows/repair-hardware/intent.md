# Repair hardware: intent

> **Changes since v0.5**
> - *Changed:* a stopped box's word ([Whose Flow It Is](#whose-flow-it-is): U1.G1, see why a service fails)
> - *Removed:* nothing

The player sees a cause (a firing alert on a hardware observable, a box
with no data, a notice), selects the site or the box, reads what is
known, goes on site if they must, gets a part from the shelf, an order
or a supplier, swaps it with the doer they choose, rebuilds a disk's
array, and reads each outcome in the notices. The steps and routing are
in [handoff.md](handoff.md); the screens it crosses are
[screens/game](../../screens/game/intent.md) (the map's site frames and
the location chip), [screens/site](../../screens/site/intent.md) (the
Site tab), [screens/box-details](../../screens/box-details/intent.md) (a
site box's Hardware part),
[screens/suppliers](../../screens/suppliers/intent.md) (the Suppliers
drawer, where repair tickets are sent and followed) and
[screens/alert-rules](../../screens/alert-rules/intent.md) (the hardware
observables). Restart and resize stay in
[flows/act-on-a-box](../act-on-a-box/intent.md).

## Whose Flow It Is

**U1, the Learner** first. v0.4 gives the lesson a place and a body:
a box is in a building, made of parts that wear out, and someone has
to go and change them.

- **[v0.6 changed]** **U1.G1, see why a service fails.** The cause is often not the box:
  a dead switch makes every box in its site's frame read "stopped"; a
  failed disk leaves the box serving until the second one goes. The
  flow starts from what the player sees (their alert, the gap in the
  gauges, a notice) and leads to the part, so the student learns to
  ask "where is it, and what is it made of".
- **U1.G2, practise trade-offs under money, time and incomplete
  information.** Every step has a price and a delay: a trip, a spare
  bought in advance or an order waited for, remote hands or the
  contractor, a rebuild's risk now or a degraded array for longer. The
  flow shows each before the player commits and decides nothing for
  them.

**U3, the Curious Player** (U3.G1, play without the trade's words):
every doer is named in plain words with when and how much, every
status says "working", "failed" or "not known" in words as well as
glyphs, and every game term opens its definition.

**U2, the Teacher-Author**, watching or projecting a game, reads the
same parts, trips, orders and repair tickets; the actions are absent.

## The Doer Is Chosen at the Moment of Repair

Who does a swap (the player on site, remote hands, the player after
travelling, the contractor) is the trade-off itself, so it sits where
the decision is made: in the repair form under the part, with the
server's delay and cost beside each doer, in the listing's order and
its default checked. A player who accepts the default has made the
owner's-order choice; a player who picks the contractor sees what it
costs before confirming. The doer is not a setting chosen once for the
game: what is cheapest depends on where the player is at that moment,
and the same contractor is worth paying when the player is hours away
and not when they are already standing in the room. The form restates the choice in one
sentence, so the confirm button needs no second dialog.

## The Rebuild Is a Separate Press

A swapped-in disk does not start its rebuild by itself: in the game it
waits for the player's "Rebuild array". The rebuild reads the
other disks and may hit an unreadable sector and lose the array; when
to take that risk (now, or after a second spare is on the shelf) is the
player's decision, and the window between
the swap and the rebuild is where the lesson about degraded arrays
lives. So "Rebuild array" is its own button in the box's Hardware part,
one press like restart, with what it risks in the hint under it, and
never folded into the swap.

## Travel Is Not Confirmed

Going on site is one press, its time and cost written under the button,
as restart is. A trip books its own cost and changes nothing else, it
is often the response to an incident running at x1, and its cost is shown before the press and
recorded in the ledger after it. A dialog would add a game second of
outage for no new information. The location chip then answers "where
am I" at every moment, so a player who looked away never has to wonder
whether the trip started.

## Every Wait Shows Its End

An order, a trip, a rebuild and a repair ticket are all waits on
somebody else's clock, and at x1,000 a next-business-day repair passes
in seconds while at x1 it takes a real day. Each wait shows its end as
a game instant from the server, with the time left beside it. A repair
ticket's end matters most: the supplier works on business hours, so a
ticket opened on Friday evening ends on Monday, and seeing that instant
is how the player learns why the spare on the shelf was worth its price.
The UI never computes an end: a row with no end from the server shows
none, and "overdue" appears only when the server says so.

## A Repair Ticket Goes to a Supplier

"Open repair ticket" on a part's row does not send anything: it opens
the Suppliers drawer with the form on that part's supplier, because a
repair ticket is a conversation with someone outside the company, and
the player sends it and follows it in one place, the supplier's card,
to its outcome: fixed, no fault found, or a known incident on the
supplier's side. "No fault found" is not a failure of the player's: it
is the supplier saying the part works, and the cause is elsewhere. This
supplier interface is the first form of what later versions build on,
a cloud provider's support cases and support plans among them, so the
flow already treats a repair ticket as a request to a supplier with a
thread of dated events rather than as a button on a part.

## Not Known Is Not Working

Without someone on site or a hardware sensor, the player does not know
the state of a part, and the flow says so: "? NOT KNOWN" in a dashed
neutral chip, never "working", never blank. A box with no data looks the
same whether it is dead or merely unreachable, and nothing hints which:
going there is how the player finds out, as a sysadmin would.

## Branches Considered

- **A modal repair form.** Rejected: the game runs while the player
  decides, and the alert strip, the notices and the map must stay in
  view.
- **A confirmation for a rebuild.** Rejected: it books no money, it is
  the incident response, and the hint under the button says what it
  does.
- **A second confirmation for a repair ticket.** Rejected: the drawer's
  short form is the review, its Send the one confirm.
- **A default doer applied without a form.** Rejected: the doer's cost
  and delay are the lesson; hiding them behind a default teaches nothing.
- **A dedicated "repairs" screen.** Rejected: repairs start from the
  part, in the Site tab or the box's Hardware part, where the status is
  read; a separate place would part the cause from the fix.
- **Showing a swap waiting for the player's arrival, or a reinstall in
  progress, from the UI's own reckoning.** Rejected: the UI holds no
  rule. The player view gives both, the swap as the trip's `then` and
  the part's `pending`, the reinstall as the box's `action`, and the
  screens show exactly what it gives.
