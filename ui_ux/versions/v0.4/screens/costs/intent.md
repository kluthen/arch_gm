# Costs: intent

The rail's "Costs" tab: what the company pays each month, what it has
used and not paid yet, and every money movement so far. The buildable
structure is in [handoff.md](handoff.md). It sits in the game screen's
rail ([screens/game](../game/intent.md)), opened by its tab.

> **Changes since v0.3**
> - *New:* owned hardware, its one-off costs and its service fees on the bill and in the ledger ([Owned Hardware on the Bill](#owned-hardware-on-the-bill))
> - *Changed:* nothing
> - *Removed:* nothing

## Whose Screen It Is

**U1, the Learner** first, for U1.G2 (practise trade-offs under money):
the tab answers "what does this architecture cost me, and what would a
bigger box add" in the form a hosting bill takes, hosting line by line,
then the fixed expenses, then the total. It also serves U1.G1 from the
money side: when customers leave, the ledger's next subscription revenue
is smaller, and the tab is where the player sees the bill that did not
shrink with it. **U2, the Teacher-Author** (U2.G3), projecting, can show
the bill and the ledger as they are, without a slide. **U3, the Curious
Player**, finds "hosting", "recurring expense", "unbilled hosting" and
"ledger" defined where they are used.

## The Focal Point

The total monthly cost, at the top, as the panel's figure: it is the
number the player sets against MRR in the rail's summary, and the one a
resize changes. Under it, the bill's lines in the order a bill reads:
hosting per box, its total, the recurring expenses, their total, then
the total again as the bill's last line, so the table reads as a whole
bill without the eye going back up.

## Every Figure From the Server

Every amount here, totals included, comes from the costs block of the
state. The UI adds nothing up, even where the sum is plain arithmetic,
so the UI can never disagree with the engine about money, and a future
mechanic (a discount, a tax, a reserved price) changes the server only.
The share bar under the hosting rows draws each box's amount against the
others: its lengths are presentation drawn from the server's amounts,
never a figure of their own.

## Selection Joins the Map and the Bill

The selected box's hosting row carries the same mark as the selected box
on the map: a raised row with the selection bar at its left, and its
segment of the share bar in the selection colour. A player who selects
the App server and opens this tab sees at once which line of the bill
is that box. The rows themselves are not buttons: selecting is the
map's job, and a row that switched to the Box tab would pull the player
out of the bill they were reading.

## Unbilled Hosting and Its History

Hosting is billed on the 1st for the month before, so between two bills
the cost grows unseen in cash. The unbilled hosting figure and its
history chart make that growth visible: a resize mid-month shows as a
steeper slope from the resize's minute. This is the one cost that moves
during the month, and the one that surprises a player on the 1st.

## The Ledger

Newest first, like the notices: the player looks for the last billing
day, not the first. Each entry's kind is in words (subscription revenue,
hosting charge, recurring expense), never the code, and its amount is
signed, so money in and money out read apart without colour. No
running balance is shown: it would be a figure the UI computed; the
cash and its history are in the Customers tab.

In v0.3 money moves on any day, not only on the 1st:
subscription revenue on each customer's billing day, an account's
invoice when it is paid, a refund when an unhappy customer asks for
one, an offer's payment when the player accepts it. The ledger takes
them as they come, each kind in words, and its empty text no longer
promises a billing day. The Costs tab stays what has moved and what
the service costs; what will move in the next 30 days, and what is
owed and not paid yet, sit with the cash in the Customers tab, because
the question they answer is "will the cash hold", not "what does the
service cost".

## Payroll Is Paid Later

Payroll is a recurring expense paid on the last working
day of the month, not on the 1st. When a scenario has such a line, each
expense row says when it is paid, so the player who sees cash dip at
the end of the month finds why on the bill. When every line is paid on
the 1st, as in v0.2's scenarios, the rows stay as they were: a "paid on
the 1st" under every line would be noise.

## Owned Hardware on the Bill

**[v0.4 new]** A box on a site is the company's own: it pays no
hosting. Its hosting row stays, reading "Owned, no hosting charge",
because the bill is where the player compares what each box costs, and
a box missing from it would read as a box forgotten, not a box owned.
What owned hardware costs instead arrives as one-off ledger entries:
the parts bought, each trip, each intervention by remote hands or a
contractor. The ledger names each kind in words, so a player who
paid for a contractor to swap a disk at 3 a.m. finds that choice's
price on the line that booked it, beside the hosting a cloud box would
have cost. Internet lines and support contracts are monthly service
fees: the server's costs block gives each as a monthly cost row, and
the bill shows them as their own table, apart from the GM's recurring
expenses, because they are what the player's own hardware choices
cost every month. The UI reads each row as sent and never derives a
monthly figure from the asset inventory; nor does it total them, the
total monthly cost already counting them. The landlord's line on
shared premises is no service fee: the rent covers it, as it covers
its repair tickets, so the server sends no row for it and the bill
shows none.

## What Was Left Out

- **A percentage per box, a projected next bill, a runway.** A
  percentage would only restate the amounts beside it; a projected bill
  and a runway are figures the UI would compute, and runway belongs to
  a later version's business panel if the engine gives it.
- **A per-box price history.** The ledger's hosting charges and the
  unbilled hosting chart carry it.
- **Colour for money in and money out.** The sign carries it; red and
  green are out of the palette.
