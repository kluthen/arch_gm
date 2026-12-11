# Site: intent

> **New in v0.4.**

The rail's first tab when a site is selected on the map: everything
about one site, the place where the player's boxes physically stand.
The buildable structure is in [handoff.md](handoff.md); this page says
why it is shaped this way. The tab sits in the game screen's rail
([screens/game](../game/intent.md)); the flow that moves through it is
[flows/repair-hardware](../../flows/repair-hardware/intent.md).

## Whose Screen It Is

**U1, the Learner**, first. v0.4 makes the cause of an outage physical
and local, and this tab is where U1.G1 (see why a service fails) meets
the hardware: a failed disk, a dead switch, a line down, a site on
battery. It also carries U1.G2 (practise trade-offs under money, time
and incomplete information) more than any other tab: every repair here
shows who can do it, when and for how much before the player commits,
and the shelf, the orders and the shop are the decisions made before
an incident, spares and redundancy bought now against time and
customers lost later.

**U3, the Curious Player** (U3.G1, stakes that explain themselves)
meets most of v0.4's new words here: remote hands, contractor, repair
ticket, lead time, expected retirement, failure curve. Each is marked
where it first appears, so the tab explains itself without the
teacher. **U2, the Teacher-Author**, projecting a game, uses the
failure curve and the dates behind "More info" to show a class why an
aging disk was the one that failed; the tab gives them that without
showing the dates to every player all the time.

## The Focal Point

At an incident, the player comes here to answer four questions, in
this order: **where am I, what is failed, what can I do about it, and
what does it cost.** So the tab opens on the site's head (which site,
its local time and business hours, since most suppliers work on them),
then where the player is and the way there with its time and cost, then
who else can help on this site, and only then the parts, from the
outside in: power, network, boxes. The failed row is found by its
chip, and its actions sit on the row itself.

The shelf, the orders and the repair tickets come next, because they
answer the question that follows a failure ("do I have a spare; is one
on its way; is someone already fixing this"). The shop comes last: it
is planning, or the step after "no spare on the shelf", never the first
thing an incident needs.

## What Was Demoted

- **Dates behind "More info".** A part's install date and expected
  retirement are one press away, closed by default, by the owner's
  ruling: shown on every row they would turn the inventory into a
  countdown and teach the player to replace parts by the calendar
  rather than by what they observe. The disclosure is not remembered
  across selections, so the tab opens the same way each time.
- **Working parts stay quiet.** A working row has its chip and nothing
  else: no tint, no badge. A failed row is not tinted either; its chip,
  glyph and word, says it. Rows keep the view's order rather than
  sorting failures first, so a row never moves under the player's
  pointer while the game runs.
- **No "past retirement" judgement.** The retirement date is shown as a
  date and a distance ("2 months ago"), never as a warning: whether an
  old part should go is the lesson, not the interface's verdict.
- **The array has no control here.** A box's array state and rebuild
  show with its parts, but starting a rebuild is the Box tab's, one
  "Open box" away: the rebuild belongs to the box it brings back, and a
  second rebuild button would be a second place to keep in step.

## Not Known Is Not Working

The view gives a part's status, an array's state or the power only
when someone can see them: the player on site, remote hands, or a
hardware sensor that reaches the site. Everywhere else they are not
known, and the tab says "? NOT KNOWN" in a dashed neutral chip, never
"working" and never a blank. The "◉ ATTENDED" chip in the head, with
its reason in words, is the other half of the same lesson: it says why
the statuses on this site are known. Going on site is one press for the
same reason: looking is the player's first tool.

## Repairs Inline

A swap or an install opens a form under the part's row rather than a
dialog. The game keeps running while the player decides, and the alert
strip and the map must stay in view: a modal would hide the very thing
that tells the player the decision is urgent. The form lists the doers
the server offers in its own order, the default checked and first, each
with the server's delay and cost, and restates the choice in one
sentence before the one confirm. The sentence is the review: a second
confirmation would add a step without adding information. For a disk,
the sentence also says the array stays degraded until a rebuild,
because a swap that "fixed" nothing visible is the most likely surprise
of the version.

Going on site is one press, as restart is: what it costs is under the
button, and it needs no choice the player could get wrong. Opening a
repair ticket is not sent from here: the button, with the supplier and
its expected time under it, opens the Suppliers drawer's form on that
part, so a repair ticket is sent in the one place where it is then
followed, with its outcome.

## Repair Tickets Apart

A repair ticket (the company asking the ISP, the landlord or a vendor
to fix something) and a support ticket (a customer complaining) are
different things in the trade, and a learner who mixes them up mixes up
which side of the business is waiting. So repair tickets never sit
with anything customers raise: this tab lists the open ones on its
site's parts, each tagged "REPAIR TICKET" and naming its part, its
supplier by name and when it is expected, and the word "ticket" never
appears alone. Their whole record, closed ones included, is the
Suppliers drawer's, which each row opens at that repair ticket: the
tab answers "what is being fixed here", the drawer "what have I asked
of whom". The expected time shows as an instant and plain clock time;
the tab never counts business hours itself, which is the server's
arithmetic.

## The Shop and Its "More" List

The shop lists what the player can buy now, with price, lead time and
the figures that matter for each kind. A short "More: n not available
now" disclosure holds the models the game master marked as not
buyable yet, each with the reason in the game master's words ("Out of
stock at your supplier"). The list explains itself so that a parts
shortage reads as a fact of the world, not a missing button: the
player learns that a spare not bought last month may not be buyable
today. Hidden models are never hinted, not even counted, so the shop
never spoils an offer that will unlock them.

The game has one shop, and each model says where it may go; the tab
lists the models meant for this site. So a shared premises' shop holds
no switch and no line because the server says so, not because the
interface reads the site's kind and draws a conclusion of its own.
The same holds for what the landlord's line costs: the rent covers it,
as it covers its repair tickets, so the server sends no monthly fee
for it, and its row shows none while the bill has no row for it. The
interface leaves the fee out because none was sent, never because the
line is tagged the landlord's.

An order states "2 × $110.00 each" and its lead time, and no total: the
interface multiplies nothing, and the ledger shows what was charged.
Prices show as they are now, with no trace of the old one: a shortage
is read through the reason and the price itself.

## If the Owner Answers Otherwise

Three of the owner's questions are still open, and each answer cuts
the screen in one place only. If the owner drops the shop's "more"
mark, the "More" disclosure and its items go, and the shop is the shown
models alone. If the owner rules that the player may not install parts
during play, the free place rows and the line subscription go, and the
repair form keeps its swap shape. If the owner brings shared premises'
address options into this version (a carrier-grade NAT, a static IP), they
arrive as one more row in Network, without reworking the landlord's
rows.

## What Was Left Out

- **A table of every part in the game.** The rail cannot hold its
  columns; the inventory is read site by site, grouped by where each
  part is installed.
- **Why a box does not serve.** Unreachable and down look the same
  from afar, and nothing in this tab hints at which.
- **Working out the battery's end, a model's figures or a repair
  ticket's promise.** The server gives each (the battery's end, every
  installed part's model facts, the expected-by instant on the offer to
  open a repair ticket, or else the supplier's clock in words); the tab
  never derives them from the runtime, the shop or the clock.
- **Distances between sites.** The site's one travel time and cost is
  all the view gives.
