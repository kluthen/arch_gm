# Briefing: intent

Why the briefing is shaped as it is, on its page and in its in-game
drawer. The buildable structure is in [handoff.md](handoff.md).

> **Changes since v0.3**
> - *New:* the scenario's sites, before the objectives ([Where the Hardware Stands](#where-the-hardware-stands))
> - *New:* a customer count above the start reads "Reach at least" ([Objectives in Words](#objectives-in-words))
> - *New:* a launch's objective is dated only once marketing has announced the push, and names the push by its segment ([Objectives in Words](#objectives-in-words))
> - *Removed:* nothing

## The Focal Point

The briefing is read once, carefully, before a clock that never stops
starts running. It serves U1, the Learner, first: U1.G2 (practise
trade-offs under money, time and incomplete information) begins here,
because the briefing is where the company, its customers and its money
are introduced, and the objectives say what "doing well" means. It also
serves U3, the Curious Player, whose goal U3.G1 is a game that explains
itself: the briefing is the game's first explanation.

So the page is text, in reading order: the scenario's title and dates,
the briefing (which says who the company is: a scenario carries no
company name of its own), the objectives, and only then the start. Nothing competes
with the text. The one primary button sits at the end, where the reader
arrives having read; putting it at the top would invite starting before
reading, and the first minutes at x1 are not a place to catch up.

## The Start Sentence

The sentence above the button, "The clock starts at x1 as soon as you
start. There is no pause: leaving the game stops the clock, and you can
resume it later from your games", is the game's no-pause rule said
before it bites. A student who has played other games expects a pause
button; here the stop is leaving, and the reassurance that a left game
resumes is what makes "no pause" acceptable in a class with
interruptions (the personas document's tension between fast play and
a class's interruptions).

## Start Is Create and Join

Starting creates the game and joins it in one step, so a player who
reads a briefing and goes back leaves nothing behind; the games list
holds only games someone actually started. While the two requests run,
Back is unavailable: leaving between them is the one way to
strand a created, never-joined game. If the join is refused, the UI
deletes the game it just made and says why, unless another client
joined it first: then the game is theirs, and the message says where to
watch it. Only when even that cannot
be done (the server stopped answering in between) does a game wait in
the list, and the message says so plainly and says where to find it,
rather than pretending nothing happened.

## Objectives in Words

Objectives arrive as a kind and parameters, and the UI words
them: "Keep at least 8 customers on Mon 2027-02-15", never `customer_count
at_least=8`. They are numbered, because the result names a failed
objective by its number and the student should find the same number
here. The same words are used on every screen that names an objective,
so a student reading "Objective 2 failed" on the result recognises the
line they read before starting.

**[v0.4 new]** A customer count is a floor the player keeps, "Keep at
least 8 of your 10 customers", because most lessons are about not
losing what the company has. When a deal brings growth, the count sits
above the start, and "keep" would ask the player to hold customers
they never had: those read "Reach at least 12 customers", without the
start. The server says which case it is; the UI does not compare the
two figures, so a count and its verb can never disagree with the
judging.

**[v0.4 new]** A launch's objective, "Lose at most 10 of the Bakeries
marketing push's prospects to poor service", judges how the service met marketing's
visitors, so it is judged over the push, and the push's dates are not
the player's to know before marketing announces them. Until then it
reads " over the launch", and the briefing page always does; once the
push is announced, the server's start and end take that place,
" from … to …", so the push is named once and the player learns its
dates from the same announcement as the notice. A push has no label
of its own, so it is named by the segment it targets, as its notices
name it ("A marketing push for Bakeries"): the player meets the same
push under the same name in the objective and in the strip, and no
objective shows an id. An account's renewal reads the same way, by
the account's label even before the account is the company's: an
objective an offer will bring names "Northwind Books", not the
scenario's id for it.

From v0.3 an objective is judged either at an instant
or over a period, and the difference is the lesson: "MRR of at least
$1,000.00 on Mon 2027-02-15" is met by a strong finish, while "At most
2 customers lost, unhappy with the service, throughout the game" is
lost by one bad week, whatever comes after. So every objective ends
with when it is judged, an instant as " on …", a period as " from …
to …", the whole game as " throughout the game", and the default is
written out too, so a student never has to know that a kind has one.
A count in a contract segment says "accounts", the word the Customers
tab and the result use for that segment's customers. An objective an
offer adds is worded the same way, appended after the scenario's,
because the student meets it in the rail and the result with the same
numbering. No progress is shown towards any objective: the server
gives none, and the UI computes no figure of its own.

## Who the Customers Are

A v0.3 scenario may have several segments: self-serve
customers in one country, businesses under contract in another. Who
they are shapes every decision the student will make (when the busy
hours fall, what a bad hour costs, who decides only at renewal), so
the briefing names them before the objectives, which are often about
them. Each segment gets one line: its label, its kind and its local
time. The kind tells U1, the Learner, which customers churn along the
way and which decide at a renewal (U1.G2); the local time tells them
that an outage at 23:00 UTC may hit one segment's working day and the
other's night. The lead line, "Each segment keeps its own local time",
carries the two terms a student is least likely to know, each one
hover away.

A segment the scenario keeps inactive is left out: it arrives with an
offer, and listing it would give the offer away. In game, the drawer
reads the game's state, so a segment activated by an accepted offer
joins the list there.

## Where the Hardware Stands

**[v0.4 new]** A v0.4 scenario may put boxes on sites: the company's
office, or shared premises run by a landlord. Before the first failure
the student needs three things the map will not tell them at a glance:
how far each site is (travel time and cost), who can act there when
they are not (remote hands, a contractor, or nobody), and where they
start. Those set the cost of every repair they will choose: a disk
failing at night at a site with no remote hands means a trip or a
contractor. So the briefing names the sites after the customers and
before the objectives, on the page before a game and in the game's
briefing drawer alike: one line and three facts per site, and where
the player starts, so the cost of a repair is known before the game
begins. The two terms a student is least likely to know, remote hands and
contractor, one hover away. Nothing live is shown (power, part statuses, the
local clock): the briefing has no "now", and the Site tab shows those
as they are. A scenario with no site shows no part, so a v0.3
scenario's briefing reads as before.

## Plain Text, Read Safely

The briefing is plain text: paragraphs separated by blank
lines, nothing else rendered. Scenario text is written by an LLM game
master and is untrusted, so it is shown by interpolation only; plain
paragraphs also keep the briefing readable when projected, with no
author-chosen emphasis fighting the console's type scale.

## The In-game Drawer

Mid-game, a student wants to re-read what is expected without losing
the game. The game screen cannot pause, so the briefing opens as a
non-modal drawer over the map column, below the top bar and the alert
strip: the clock, the speed control and any firing alert stay visible
and usable while the student reads. The drawer says "The game keeps
running while you read." because the opposite expectation (an overlay
means the game waits) is natural and costly here.

It carries the same content as the page except the start, and no
objective status, since the rail already shows each objective's status
beside the business figures. For U2, the Teacher-Author, projecting a
game (U2.G3), the drawer lets the teacher show the class the briefing
without leaving the game screen.

## What Was Left Out

- **Rich text in the briefing.** Headings, lists and emphasis would need
  a markup parser on untrusted text, and the briefings are short.
- **A preview of the map.** The architecture is the game's to show once
  it starts; describing it is the briefing's job.
- **Difficulty or duration estimates.** The scenario gives none, and the
  UI computes no figure of its own.
- **Customer figures per segment.** Counts, prices and
  MRR in the Customers part would repeat the rail, which shows them
  from the first minute; the part says who the customers are, and the
  briefing text says what they mean to the company.
