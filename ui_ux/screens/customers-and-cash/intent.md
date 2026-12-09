# Customers and cash: intent

> **Changes since v0.2**
> - *New:* why a segment shows its kind and MRR ([Segments Differ by Kind](#segments-differ-by-kind))
> - *New:* why accounts are a list, and lost ones stay apart ([Accounts as a List](#accounts-as-a-list))
> - *New:* why the outlook is the only hint ([The Outlook Is the One Hint](#the-outlook-is-the-one-hint))
> - *New:* why signals live here ([Signals Live Here, Not on the Map](#signals-live-here-not-on-the-map))
> - *New:* why cash timing sits beside cash ([Cash Timing Beside Cash](#cash-timing-beside-cash))
> - *Changed:* whom the tab serves in v0.3 ([Whose Screen It Is](#whose-screen-it-is))
> - *Changed:* what was left out, MRR per segment now shown ([What Was Left Out](#what-was-left-out))
> - *Removed:* "Revenue per customer, MRR per segment" left out ([v0.2](../../versions/v0.2/screens/customers-and-cash/intent.md#what-was-left-out)): the server now gives each segment's MRR

The rail's "Customers" tab: who pays, how much they pay each month, the
money in the bank, and how far it may fall before the game is lost, each
with its history. The buildable structure is in [handoff.md](handoff.md).
It sits in the game screen's rail ([screens/game](../game/intent.md)),
opened by its tab or by a segment on the map.

## Whose Screen It Is

**U1, the Learner** first. This is the "what customers felt" half of
U1.G1 (see why a service fails: the cause, and what customers felt):
the customers chart is where a crash on Tuesday night turns into two
customers fewer on Wednesday, and the segment's local time is what
tells the player that a crash at 03:00 UTC hit an empty office while one
at 10:00 hit a working day. For U1.G2 the cash, its history and the
overdraft are the stakes: the player sees the cliff before reaching it.

**U2, the Teacher-Author** (U2.G3) projects the customers chart after an
incident to show the lagging indicator: the outage was hours ago, the
cancellations arrive now. **U3, the Curious Player** finds MRR, segment,
overdraft and bankruptcy each defined where they appear.

**[v0.3 new]** In v0.3 the tab carries more of U1.G1 and U1.G2. For
U1.G1, a contract segment's accounts show the bill for an outage
arriving months later, at renewal, and the tickets and social mentions
show what customers felt the way a business hears it, late. For U1.G2,
the next 30 days and the receivables make the lesson "a profitable
company can run out of cash" visible before it happens. U3.G1 gains the
new words (account, contract value, term, payment terms, receivable,
support ticket, social mentions, estimate), each defined where it first
appears.

## The Focal Point

The total customers, first, with its chart: the objectives of v0.2's
scenarios are written in customers, and it is the figure that answers
"did my outage cost me anything". The summary block above the tabs
already shows the same figures; this tab is where they gain their
history and their parts (per segment), not a second copy to read first.

## The Segment Is Where Time Is Local

Each segment shows its customers, its monthly price per customer, and
its local time with the UTC offset. The game clock is UTC; the
customers' working hours are local. Showing "10:42 local (UTC+01:00)"
next to the segment's customers is what lets the player reason that a
night crash at 03:00 UTC cost nothing and a day crash cost customers,
without the UI saying so. A segment clicked on the map opens this tab at
that segment, because the map's segment is where the player's question
"who are these customers" starts.

## Satisfaction Is Hidden

Satisfaction is not shown, as in the API: the player learns what
customers felt from what they do (they leave, they do not sign up) and
from the notices' reasons, never from a hidden gauge. The tab has no
placeholder for it, so it does not hint that a number exists behind a
lock.

## Overdraft and Bankruptcy in Words

The overdraft is a figure ("$0.00"), and on its own it is opaque to U1
and U3. So it is followed by what it means, in the lexicon's words:
"Bankruptcy if cash falls below −$500.00: the game is lost." The
negative bound is the server's overdraft with a minus sign, not a figure
the UI computes; with an overdraft of $0.00 the sentence reads "below
$0.00", without a minus zero. The cash chart draws its zero line when
cash goes negative, so a player in overdraft sees where zero is.

## Segments Differ by Kind

**[v0.3 new]** With several segments, the player's first question about
one is what kind of customers it holds. The kind tag (SELF-SERVE,
CONTRACT) answers it in the same words as the map's node, so the click
from the map lands on a part that says the same thing. A self-serve
segment keeps its price per customer; a contract segment has none,
because each account has its own value, and its figure counts accounts
with the word ("3 accounts"), since three accounts can be three hundred
users and a bare "3" would read as small.

Each segment shows its own MRR, as the server gives it: with a bakery
paying $49 a month and a firm paying $12,000 a year, the count of
customers alone says nothing about which segment the company lives on.

## Accounts as a List

**[v0.3 new]** A contract segment's accounts are the unit a renewal
decides on, so each is shown, not summed. They are a list, each account
a small block with its label, its outlook and four facts, because a
table of five columns (name, users, value, term, invoicing) does not
fit the rail. Soonest renewal first: the account that decides next is
the one the player can still do something for. Five are shown, then
"Show all", so a segment of forty accounts does not push the charts and
the cash out of reach; the button names the full count, so nothing is
hidden without saying so.

An account lost at renewal stays on the tab, as it stays in the game's
state, but apart: after the active accounts, under a "Lost" heading,
newest loss first, each with its date and its cause in the result's
words. The player who reads the critical notice and comes here finds
the account, learns why it left, and links it to the drop in the MRR
chart beside it; at the end the result's accounts read the same. The
active list stays the one the player can act on, and its "Show all"
counts only those, as the segment's figure does, so "3 accounts" never
sits over "Show all 7 accounts". The Lost part has its own "Show all",
so a long game's losses do not push the charts down either. The move
happens without motion: the notice already said it, and a row that
animated away would compete with that notice.

Two other shapes were set aside. Lost accounts dimmed in place, in
renewal order, would mix the accounts the player can still save with
those already gone, in the list meant for deciding what to look after
next. Lost accounts behind a toggle would hide what the game counts
against the player, and a hidden loss is the kind of thing the tab is
there to show.

## The Outlook Is the One Hint

**[v0.3 new]** Whether an account renews is a draw against a probability
the player never sees, set by how the whole term went. The account
manager's read, ON TRACK or AT RISK, is the one hint of that hidden
figure, and it is realistic: a business hears it from its account
manager about a month before the renewal, not as a percentage. So the
chip shows exactly the server's outlook, and nothing before the term's
first renewal notice: an empty place, not a grey "unknown" chip, which
would hint that a figure exists and is being withheld. The chip uses
the notices' glyphs (○ info, △ warning) so at-risk reads the same here
as in the notice that announced it. One line under the accounts'
heading says when an outlook appears, so an account without a chip
reads as "not yet", and it carries the word's definition, since a chip
cannot.

## Signals Live Here, Not on the Map

**[v0.3 new]** Tickets and social mentions are what a business hears of
its service without monitoring. They are business figures, so they sit
in the business half of the screen, beside the customers they come
from; the map is the architecture, and a ticket count on a segment node
would read as a sensor. Each is a figure and a chart, because the
lesson is the lag: an outage at 10:00 shows in tickets at 10:30, and
the chart puts the two side by side with the customers chart of the
same segment. Tickets are per segment, since a contract segment's users
file them and a self-serve segment may not; social mentions are the
company's, so they get one panel after the segments rather than a copy
in each. A signal the game does not have (the stream does not list it)
is absent, not zero: zero is a value the game would have reported.

## Cash Timing Beside Cash

**[v0.3 new]** In v0.3 money moves on any day: subscription revenue on
each customer's billing day, invoices paid sixty days after they are
issued, payroll on the last working day. A company can be profitable
on paper and still go bankrupt on a Tuesday because an invoice is paid
next week (U1.G2). The cash panel says how much is in the bank and how
far it may fall; the next 30 days say what will move it, and the
receivables say what is owed and not yet cash. They sit right after the
bankruptcy sentence, so the player reads the cliff and what is coming
in one place. Estimates (subscription revenue from the customers now in
each billing group, the hosting not billed yet) are marked as such,
with the word, because a figure the server computes from today's state
is not a promise.

The Costs tab keeps the ledger, what has moved; this tab says what will
move. A sixth tab for cash would not fit the rail at compact width.

## What Was Left Out

- **Satisfaction, churn rate, customers not won.** Hidden or not
  computed by the engine for the player in v0.2.
- **Runway, projected cash.** Figures the UI would compute.
- **A bankruptcy line on the cash chart.** The dashed line style is the
  player's own alert thresholds; a game-drawn line in the same style
  would blur "mine" and "the game's". A player who wants the line sets a
  rule on cash, and the chart draws it.
- **[v0.3 changed]** **Revenue per customer.** The segment shows its
  price, its count and, from the server, its MRR; a revenue per customer
  would be a figure the UI computed.
- **[v0.3 new]** **Satisfaction per account.** The accounts share their
  segment's journeys and its satisfaction, which is hidden; an
  account-level gauge would be both hidden and false.
- **[v0.3 new]** **Renewal probabilities.** Hidden by the game; the
  outlook is the one hint.
- **[v0.3 new]** **Totals the UI would add up.** No sum of the next 30
  days, no total of the receivables unless the server gives one, no
  users per segment added from the accounts.
- **[v0.3 new]** **Runway, and cash projected beyond the list.** Figures
  the UI would compute; the next 30 days list movements, never a
  balance after them.
