# Suppliers: intent

> **Changes since v0.5**
> - *Changed:* why a drawer, now the rail has four tabs ([A Drawer, Not a Tab](#a-drawer-not-a-tab))
> - *Changed:* words that follow from the above ([Suppliers: intent](#suppliers-intent); [Whose Screen](#whose-screen))
> - *Removed:* nothing

**[v0.6 changed]** The Suppliers drawer is where the company's dealings with the people it
buys a service from live: the landlord of shared premises, the ISP of an
internet line, a hardware vendor under a support contract. The player
sends them repair tickets and follows each one until it closes. The
buildable structure is in [handoff.md](handoff.md); the behaviour it
shows is the v0.4 master spec's supplier interface
([specs/versions/v0.4/master-spec.md](../../../specs/versions/v0.4/master-spec.md),
section 12.2) and its `open_ticket` action (section 10).

## Whose Screen

U1, the Learner, first: the student learning what running hardware
means, who meets a failed internet line or a dead switch on shared
premises and has to learn that some repairs are not theirs to make. It
serves U1.G2 (practise trade-offs under real constraints: a repair
ticket is cheap and slow, a swap fast and paid) and U1.G1 (see why a
service fails: a ticket closed "no fault found" points at an outage
that was never the part's). The drawer teaches that lesson by its
existence: there is a place where "someone else fixes this" is written
down, with who, by when, and what came of it. U2, the Teacher-Author,
showing a game to a class (U2.G3), reads the same record afterwards.

**[v0.6 changed]** The player character is the company's technical co-founder, who holds
the purse for what the platform costs, support contracts and
interventions included ([specs/player-character.md](../../../specs/player-character.md),
sections 1 and 2). A supplier, in that character's terms, is someone
the company buys a service from. The drawer is the co-founder's desk for
those services: not an IT helpdesk, not a customer queue, but the
company acting as a customer of others. Its words follow from that:
"repair ticket", "supplier", "support contract", never the customers'
"support ticket".

## Why a Supplier Desk

Repair tickets could have stayed on the parts they name, one line under
each part row, as v0.4's first draft had them. Three things argued for
one place instead.

- **A repair ticket is followed, not just sent.** Sending is one press;
  what matters afterwards is when it is expected, whether it is late,
  and how it closed. Spread over part rows in several sites and boxes,
  that history has no home: a closed ticket's part row shows nothing,
  and "the ISP found no fault last Tuesday" is exactly what a learner
  needs to see next to the outage that followed.
- **A supplier is not a place.** The landlord belongs to a site, but an
  ISP covers every line of its model on every site, a vendor covers
  boxes, and the cloud provider's support desk, later, covers no site
  at all. A desk organised by supplier fits all of them; a list
  organised by site fits only the first.
- **Sending and following happen in one place.** "Open repair ticket"
  on a part row opens this drawer's form on that part, so the player
  sees the ticket land in the list where it will be followed, next to
  the supplier's earlier tickets and its response time.

The Site tab keeps its site's open repair tickets as rows, because the
site is where the player looks when the site is in trouble; each row
opens the drawer at its ticket. The drawer is the record; the rows are
pointers into it.

## Apart From Support Tickets

Customers' support tickets live in the Customers tab: they are a signal,
what customers say when the service hurts them. Repair tickets are the
company's own requests, to a supplier, about a part. Mixing them would
teach the wrong model (that a support ticket is something the player
opens) and would bury the learner's own actions among the customers'
complaints. So: a different place (a drawer, not the Customers tab), a
different kind tag ("REPAIR TICKET"), and every string saying "repair
ticket", never "ticket" alone, so the two words never blur on screen or
in a screen reader. The notices' link and the Site tab's rows read
"Open in Suppliers", never "Open ticket", for the same reason: a bare
"ticket" would be the customers' word.

## A Drawer, Not a Tab

**[v0.6 changed]** A tab beside the others would crowd the compact rail for something opened
now and then. A drawer is how the game already shows content that is
consulted rather than watched (the briefing, the terms), and it is
non-modal: the clock runs, the map and the alert strip stay visible, and
a ticket's notice can arrive while the drawer is open. Only one drawer
is open at a time.

## No Fault Found Is Neutral

A ticket that closes "no fault found" says the supplier looked and found
nothing broken: the line was working, the outage was elsewhere, or the
part had not failed. It is not a failure of the ticket and not an alarm:
nothing was broken. So it gets the neutral chip, never the critical
one, and never the ok one either, since nothing was fixed. A learner who
sends a ticket on a line during a network outage learns from that chip
that the ticket was the wrong tool, without being told off in red.

"Known incident" is the other honest status: at the end of the
supplier's clock, a network outage is running at the part's site, and
the ticket stays open until that outage ends. While it runs it shows as
a warning: something is wrong, and it is the supplier's to end. The
thread dates the moment the supplier called it a known incident, so the
learner can set it beside the outage on the charts. Once the outage is
over the ticket closes still saying "known incident", now on the
neutral chip, like "no fault found": nothing was fixed at the
company's end, and nothing is running any more.

## The Server's Clock, Shown

Repairs run on business hours, and business hours make "expected by"
hard to work out in one's head (a Friday 17:00 ticket on next business
day is expected Monday). The UI never works it out: it shows the
server's instant, and the time left to it in clock time, as every wait
in the game does. The supplier's response time is shown in the server's
own words ("within 9 business hours"), so the card says what the
contract says.

## How It Grows

The drawer is the first form of the game's supplier interface, which
later versions extend to a cloud provider's support cases and support
plans, a colocation's remote hands, third parties' status pages, and
SLA credit claims. Three choices keep that growth a matter of adding,
not redesigning:

- **A supplier is a kind.** The kind tag shows whatever kind the server
  sends, so a cloud provider's card needs no new design: it is one more
  card, with its own kind word.
- **A repair ticket is a thread of dated events.** Today a thread holds
  at most four events: opened, expected by, a known incident, closed.
  A support case's replies, a message the player writes, an escalation
  or a severity change are more events in the same thread.
- **The form has slots.** Today it asks for the part and, optionally,
  what is wrong (down, slow, something else). A severity, a free-text
  description, or a support plan's priority are more fields in the same
  form, under the same summary and the same single confirm.

## What Was Left Out

- **Free text and severity.** v0.4's repair ticket carries no message
  and no priority; the form has none, and says nothing about them.
- **Cancelling, escalating, chasing.** The spec has none in v0.4; a
  ticket runs to its clock.
- **A count on the Suppliers button.** The Site tab's rows and the
  ticket notices already say when a ticket opens and closes; a badge
  would compete with the alert strip for no new information.
- **Costs of the drawer's own.** A repair ticket costs nothing: the
  line's fee, the support contract's fee or the landlord's rent covers
  it. The form shows the listing's cost and its note ("$0.00 ·
  included") rather than saying it in words of its own, so the form
  stays the listing's, and a later supplier that charges per ticket
  needs no new design.
- **A supplier leaving.** Suppliers and their repair tickets stay in
  the view for the whole game, so the drawer has no "former supplier"
  card: a learner's record of who was asked what is never cut short.
- **Computed lateness.** "Overdue" shows only when the server says so.
