# Result: intent

Why the result is shaped as it is. The buildable structure is in
[handoff.md](handoff.md).

> **Changes since v0.3**
> - *New:* what owned hardware cost, in the money part ([What Owned Hardware Cost](#what-owned-hardware-cost))
> - *Removed:* nothing

## The Focal Point

The result answers one question first: won or lost, and why. It serves
U1, the Learner, and U1.G3 (learn from a finished game) in the part v0.2
can: the outcome, the reason, what each objective came to, and what
happened to the customers and the money. The outcome word is the
largest type in the whole interface (`--text-hero`), the only place
that size is used, and the reason sits directly under it in words a
student can repeat: "Bankrupt on Wed 2027-01-27 14:05 UTC: cash fell
below the overdraft", "Objective 2 failed: Keep at least 8 customers on Mon
2027-02-15". A code such as `objective_failed:1` would be the engine
speaking to itself.

## Why It Replaces the Game Screen

When the game ends, the game screen has nothing left to act on, and
its most recent picture (a map of gauges at the last tick) does not say
why the game ended. So the result takes the screen at once, for the
player and for a watcher alike, and the final game screen stays one
button away, read-only, for the student who wants to look at the map as
it was. The primary button is "See the final game screen" rather than
"Back to games", because looking again at what happened is the
learning move; leaving is the secondary one.

## What Customers Felt, in the Result's Own Terms

The customers section is the lesson of v0.1's scenario made concrete:
a crash nobody fixed cost customers, and customers are the cash. It
separates customers lost because they were unhappy with the service
from those lost for other reasons, because only the first are the
player's doing, and it shows the customers not won, the growth an
outage costs and nobody sees as it happens. It lays segments out as
columns so that a later scenario with several segments shows which one
was hurt, and it adds nothing up: a total is a figure, and the UI
computes no figure the server did not give.

The money section shows the cash at the end beside the lowest cash
reached, because a game survived with a hair's breadth of overdraft is
a different lesson from one survived comfortably, and the end balance
alone hides it. The game's total MRR at the end sits there too: the
server gives it beside the per-segment figures, and
next to the cash it shows what late churn costs even when the game
ends before the next bill.

## Two Kinds of Segment

v0.3 puts self-serve customers and contract accounts in
one game, and the result has to show both without the UI deciding
anything about either. The table keeps v0.2's shape (one column per
segment, one row per figure) and grows by rows: customers won by
organic acquisition, from marketing pushes and through offers, which separate
the growth the service earned on its reputation, the growth the player
earned by holding up under a push, and the growth that came with a
deal; and accounts renewed, lost and pending, the only way a
contract segment's customers come and go. Where a figure means
nothing for a segment, the cell says "–", and a screen reader hears
"not applicable" rather than a dash. The UI writes it where the result
gives no figure, not where it believes a kind has none: the rule which
figures a kind has stays the server's.

A contract segment's "At the start" and "At the end" are accounts, not
users and not some other count. That is said once, in the column head
("contract, in accounts"), rather than in the row labels: the rows are
shared by every column, so a row label would have to hedge for two
kinds on two rows, while the column is exactly where the kind
changes. The head also gives a self-serve segment its kind, so a
student reading across the table sees why one column has renewals and
the other none.

With up to eight segments, the table can be wider than the page's
column. It scrolls sideways inside its own frame with the row labels
kept in place, so every figure stays next to what it is; the page
itself never scrolls sideways, and the outcome and objectives above
keep their reading width.

Each contract segment's accounts are listed by name with their
outcome (renewed, lost, pending, in term), and a lost one with its
cause, because for U1, the Learner, "Hartley Group did not renew,
unhappy with the service" is the lesson, and "1 account lost" only its
count. A pending account is the honest third case: its renewal falls
after the end, so the game cannot say; an account in term had no
renewal due at all, and says so rather than vanishing from the list.

## Objectives an Offer Added

An accepted offer may add an objective, and a game can
be lost by it. Such objectives follow the scenario's on the result in
the order they were accepted, numbered on from them, exactly as the
rail numbers them during play, so "Objective 4 failed" points at the
same line on both screens. Their words come from the game's state,
like every objective's.

## Ready for the Post-mortem

The result is the raw material of the post-mortem v1.0 will compute
(the lexicon's "result"). The page is built so that the post-mortem
extends it: every part is a self-contained section in one column, in
the order a post-mortem reads (what happened, what it cost), and a
later section (a timeline, the causes, the hidden states revealed) can
be inserted before the actions without moving anything. Nothing on
screen promises it: no greyed-out "post-mortem coming" panel, no
placeholder. A student is told what the game knows, and no more.

## What Owned Hardware Cost

**[v0.4 new]** A game with sites asks a question a cloud game does
not: was owning the hardware worth it? The money part answers it in
the ledger's own totals, beside the cash: what the parts cost, what
the trips cost, what remote hands and contractors were paid, and the
service fees: the result's four money totals. A player who chose a
contractor at night for every swap sees that choice's sum next to the
cash it drained, and a teacher can set it against the hosting a cloud
box would have charged. Each total is the result's, never a sum the UI
made from the ledger, and a game with no site shows none of them, so a
v0.3 scenario's result reads as before.

## Watchers and Teachers

U2, the Teacher-Author, showing a game to a group (U2.G3), reaches the
same page when a projected game ends, or from home's "Review"
afterwards. The page has no "you": "Won", "Lost", "Objective 2 failed"
read the same whether the reader played the game or watched it. Its
type scales in Projection mode with the rest of the interface.

## What Was Left Out

- **A score.** The lexicon's word is result, and a game is won or lost
  by its objectives; a number out of a hundred would invent a rule.
- **Charts of the game.** History charts belong to the game screen,
  which stays reachable; the result is the summary, and the timeline is
  the post-mortem's.
- **Play again.** Not asked for in v0.2; a student finds the scenario
  on home.
- **Remembered satisfaction and reputation.** The
  result gives them to an author; showing them to a player is
  revealing hidden states, which is the post-mortem's job.
