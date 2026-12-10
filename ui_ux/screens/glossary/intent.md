# Glossary: intent

How the interface explains its own words: a tip on each game term, and a
drawer that lists them all. The buildable structure is in
[handoff.md](handoff.md).

> **Changes since v0.3**
> - *New:* the sites and hardware words, the supplier interface's among them ([The Hardware Words](#the-hardware-words))
> - *Removed:* nothing

## Whom It Serves

- **U1, the Learner, first.** The interface uses the trade's real words
  (alert rule, acknowledge, utilisation, MRR, overdraft) because they
  are the words U1 will meet at work, and the lesson of U1.G1 (see why a
  service fails) is partly a vocabulary: "no data" is not zero, an
  acknowledged alert is still firing. U1 does not know these words yet;
  each must be one action from its meaning, at the moment it matters,
  without leaving the game.
- **U3, the Curious Player.** U3.G1 (a game that explains itself as it
  goes) is the goal this screen carries most. U3 has no teacher and
  leaves when lost: a word nobody defines is where they leave. The
  glossary drawer is also U3's way in from cold: everything the game
  will say, in one list.
- **U2, the Teacher-Author.** U2.G3 (show a game to a group): the drawer
  lets a teacher put a definition on the projector while the game runs,
  without covering the alert strip.

The tip also says, for a word the game made up ("box", "held", "not
monitored"), that it is the game's word and not the trade's. U1 leaves
knowing which words to use at work.

## One Action, Not Every Word

Every definition trigger is a tab stop. Marking every occurrence of
every term would put dozens of stops between a keyboard user and
Acknowledge, and would underline half the screen, which reads as noise
and stops meaning "this word has a definition". So a term is marked once
per panel, on the heading or label where the player first meets it in
that panel: the "MRR" label in the summary, not each MRR figure in the
ledger. The cost is completeness, paid by the drawer: anything not
marked where the player is looking is in the list behind "Terms".

The marks stay off three places on purpose:

- **Controls.** A button's label cannot hold a second button, and a
  click on "Acknowledge" must acknowledge, not open a tip. Its term is
  defined beside it (the Alerts tab's states key defines
  "acknowledged") and in the drawer.
- **The alert strip, beyond one word.** It is the one place that claims
  attention; every extra tab stop there is between the player and
  Acknowledge. Only "Holds", which explains why the speed is stuck, is
  marked.
- **Server text and the map.** Notices, the briefing and other text the
  server words are not scanned for terms: a mark in the middle of a
  sentence, on every repeat, is what the rule is there to avoid, and the
  UI does not own those words. The map's SVG has no triggers (one per
  box and line would multiply tab stops); a one-line map key carries its
  four marks.

## Why a Tip That Can Be Pinned

The tip opens on hover after a short delay, so passing the pointer over
the screen does not spray tips, and at once on keyboard focus, so a
keyboard user loses no time. WCAG 1.4.13 asks that content shown on
hover or focus can be dismissed (Escape), can be hovered (the pointer
can move onto it to read it), and stays until the user moves away; the
tip does all three. A click, tap or Enter pins it, because a trackpad
user reading two lines of definition while the game runs should not
have to hold still, and a touch screen has no hover at all.

The definition is also each term's accessible description, so a screen
reader user hears it on focus without the visual tip.

## Why the Glossary Drawer Is Not Modal

The game runs while the player reads. The drawer opens over the left of
the map, below the top bar and the alert strip, which it never covers:
an alert that fires while the player reads a definition is seen at once,
and Acknowledge is one click away without closing anything. The drawer
filters by term, not by definition, because the player who opens it is
looking for a word they just saw.

## One Source, Tied to the Lexicon

The definitions live in one file in the UI's source, written from the
lexicon's meanings and tested against it: a glossary term that is not a
lexicon term fails the build. The lexicon is the project's one list of
words; the glossary is its player-facing edition, in plain words and
addressed to the player, and nothing a player cannot see (scheduled
events, satisfaction) leaks into a definition. A new on-screen word goes
into the lexicon first.

## The Business Words

v0.3 is where the game's vocabulary turns from the
machine room to the business: account, contract value, renewal,
invoice, payment terms, receivable, support ticket, social mentions,
marketing push, prospect, offer. These are the words U1, the Learner,
will hear in a first meeting with a sales or finance team, and the
game uses them as the trade does, each one a hover away where it first
appears. A player who never heard "net 60" learns it on the account
that pays at net 60, and learns in the same tip why the cash has not
arrived yet. Two of them, offer and signal, are the game's own framing
of a real thing, and their tips say so.

The rule that the lexicon comes first holds here too: a word the
screens want to explain that the lexicon does not define yet waits
for the lexicon, rather than being defined in the UI alone.

## The Hardware Words

**[v0.4 new]** v0.4 takes the game from the cloud into a room with
hardware in it, and its vocabulary comes with it: site, office, shared
premises, landlord, remote hands, contractor, part, spare, lead time,
array, degraded, rebuild, unrecoverable read error, repair ticket,
supplier, support contract, next business day, no fault found, known
incident. These are the words of a
technician and of the supplier on the phone, and U1, the Learner,
meets them in the order a failure brings them: a disk's status, the
array's state, the repair's doers and their cost. Each is defined in
the tip where it first appears in a panel, from the lexicon's own
meaning.

Two pairs are kept apart on purpose. A support ticket is a customer's,
a repair ticket is the company's request to a supplier, and each
definition says which it is not; neither is ever a bare "ticket" on
screen, and the filter no longer lists "ticket" as a form of either.
Unreachable is not down: the definition says a running box nobody can
reach looks the same as a crashed one from afar, which is all the
player is told, since the screen never hints at which it is.

Some words sit only on chips and controls (degraded, lost array, the
doers on the repair form's radios), where a tip cannot go. The drawer
lists them, which is what it is for. A repair ticket's outcomes are
the exception made visible: "no fault found" and "known incident" are
chips, but the Suppliers drawer's thread also writes them as lines, and
the tip sits there, because an outcome the player does not understand
("no fault found" after a day's wait) is exactly the moment to explain
that the cause lies elsewhere.

## What Was Left Out

- **Definitions inside the map's boxes and lines.** See One Action, Not
  Every Word.
- **Links inside a tip.** A tip with a link becomes something to tab
  into, and the pattern stops being a tip. The drawer is the "more".
- **The whole lexicon in the drawer.** Terms marked for later versions
  (SLO, replica, load balancer) would promise what the game does not
  have yet; the drawer lists the words this version shows.
