# Offers: intent

> **New in v0.3.**

Why an offer's life on screen is shaped as it is: how it arrives, how it
is answered, how it lapses, and how it meets a returning player. The
steps and routing are in [handoff.md](handoff.md); the card itself is
[screens/offers](../../screens/offers/intent.md).

## Whom It Serves

U1, the Learner, first, for U1.G2 (practise trade-offs under money,
time and incomplete information). An offer is the trade-off in its
purest form: a pilot of 400 users at $36,000 a year is revenue and an
account to renew, and it is load on a server, a requirement about UK
office hours, and an objective the student will be judged on months
later. The flow's job is to make sure the student meets the offer,
reads it whole, answers it deliberately, and can reread it when its
consequences arrive.

U3, the Curious Player, for U3.G1 (a game with stakes that explains
itself): an offer is a moment where the game asks something of the
player in plain words, with no teacher to say what it means. The flow
never hides an offer and never answers for the player.

## Arrival Claims No More Than the Drop

The server drops the speed to x1 once when an offer opens; the flow
adds nothing louder. The reason line says why the speed dropped, the
`offer_received` notice says what arrived and links to it, and the tab
badge says an answer is waited for. The shown tab does not switch, and
nothing pulses.

The tab stays because it is the player's: a student in the middle of
writing an alert rule must not lose the form to an offer, any more than
to a firing alert. Nothing pulses because the pulse is the player's
own alert's, the console's loudest signal; an offer is the game's, like
a notice, and has to look like one. The drop already does the work: at
x1 the student has time to read, and the reason line tells them why the
game slowed down.

The drop line carries no held glyph, because nothing holds the speed:
the student may go straight back to x10,000 with the offer unread, and
the badge stays as a reminder. That is the spec's choice, and a fair
lesson: a business that ignores its inbox at speed misses deals.

## Why the Deadline Is Shown Twice

On the card, the deadline is an instant and a time left. The instant
is what the student plans with (a run until up to just before it, a
note before the class ends). The time left is what they feel: at
x10,000, three game days pass in under half a minute, and only a
figure that counts down says how close it is. Both follow the game
clock. Neither changes colour: choosing when a deadline becomes
"urgent" would be a rule, and the UI holds none.

## Why Both Answers Confirm

Accepting applies the effects at once and cannot be undone: it may book
money, add an account, an objective that judges the rest of the game,
or a marketing push. Declining closes the offer for good. A student
clicking through a busy screen at speed can press the wrong button, and
nothing gives the offer back. So both answers ask once more, inline in
the card (as deleting a rule does), with "Keep deciding" focused. A
modal was rejected: the game keeps running behind it, and the screen
keeps its one modal for the resize, which also stops the box.

## Returning to an Open Offer

A class is interrupted; a game is played over several sessions. A
student who comes back to a game with an offer still open lands on the
Offers tab, the soonest deadline on top, its time left counted from the
clock they open on. The drop line is not replayed: it described a
moment that is over, and the entry's own line says the game resumed at
x1.

## What Was Left Out

- **A hold until answered.** Holding the speed at x1 until the offer is
  answered was rejected by the spec: it is a hold the player did not
  ask for, unlike an alert's, which the player set.
- **Run until the deadline.** A run-until bound at an offer's deadline
  is not in the spec. The student can choose that instant in the
  run-until popover; a dedicated bound would be a new rule.
- **Switching to the Offers tab on arrival.** It would override the
  player's choice of tab, which no event does.
- **An offer strip or a modal.** The strip would compete with the
  alert strip's loud treatment and cost map height on a 720-pixel
  screen; a modal would block a game that keeps running.
