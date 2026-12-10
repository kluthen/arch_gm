# Offers: intent

> **New in v0.3.**

Why the Offers tab is shaped as it is. The layout and the states are in
[handoff.md](handoff.md); the steps around it are in
[flows/offers](../../flows/offers/intent.md).

## The Focal Point

The open offer's card, and on it the two things a student must weigh:
what accepting does, and how long is left to decide. U1, the Learner,
meets an offer for U1.G2 (practise trade-offs under money, time and
incomplete information): a pilot of 400 users is revenue and a renewal
to earn, but also load on a server that may not hold it. The card puts
the offer's own words first (title, offer, requirements), then "If you
accept:" and each effect as the server words it, then the deadline,
then the answer. The order follows the decision: what is proposed,
what they expect, what it changes, how long I have, my answer.

U3, the Curious Player, meets the same card for U3.G1 (a game with
stakes that explains itself): an offer is the most game-like moment in
v0.3, and the card has to explain itself without the teacher. That is
why the effects are a list in plain words, not a summary, and why
"Requirements" is labelled apart from the offer: the requirements are
what the player will be judged on afterwards, through the objective the
offer adds.

## The Deadline, Shown Twice

The deadline is an instant ("Answer by Thu 2027-02-04 09:00 UTC") and
a time left ("2 d 23 h 14 min left"). Each answers a different
question. The instant is what a student plans against: they set a
run-until to just before it, or note it before leaving for the day.
The time left is what they feel at speed, where three game days pass in
under half a minute at x10,000 and an instant alone would not say how
close it is. Both follow the game clock, never the wall clock.

The time left stays neutral to the end. Turning it amber near the
deadline would mean choosing a threshold, and a threshold is a rule the
game would be deciding for the player, against the strategy's
neutral-gauge rule. The numbers getting small is the warning.

## Two Answers, Both Confirmed

Accepting can book money, add an account, an objective or a push, and
cannot be undone; declining closes the offer for good. Both answers
ask once more, inline, in the card, as deleting a rule does, with
"Keep deciding" as the way out and focus placed on it. The question is
neutral (the info tint, not the deletion's red): neither answer is a
danger, and the game takes no side. For the same reason Accept and
Decline carry the same weight; making Accept the primary button would
nudge the student toward the deal the lesson may want them to refuse.

## Exactly the Listing's Answers

Accept and Decline appear only as the listing offers them, as a box's
actions do. The UI holds no rule about when an offer may be answered:
the server's listing says so, and the end-to-end tests check that the
UI offers exactly what the listing offers. An answer refused because
the offer closed meanwhile is worded under the buttons, and the card
then follows the server into the answered list, its words with it, so
the student sees both what happened and why.

## What Was Demoted

The answered offers. They stay as a record, because a student who
accepted a pilot two months ago needs to reread what was promised when
the renewal comes up, but they sit below the open ones, newest first,
with their terms behind "Show terms". An answered card's status and
instant are enough to scan the record; its full terms are one press
away.

## What Was Left Out

- **A pulse or a colour on arrival.** An offer is the game's, like a
  notice. The attention pulse and the amber fill are the player's own
  alerts'; giving them to an offer would blur the one distinction the
  console keeps loudest.
- **A summary of effects written by the UI.** The effects are the
  server's words; the UI holds no rule and would drift from the
  engine's meaning.
- **Amounts in effects reformatted to the screen's money format.** An
  effect's amount reads "36000.00 a year", where the Customers tab
  writes the same account's value "$36,000.00 a year". Finding the
  amounts inside a server sentence and rewriting them would make the UI
  parse the engine's English, the first rule it would hold about a
  sentence it does not own, and would break silently when the sentence
  changes. The two forms are the same figure, and the offer's own text,
  written by the scenario's author, already gives it in prose. A
  sentence in the screen's money format is the server's to send.
- **Sorting answered offers by status.** Newest first reads as a
  history, which is what the list is for.
