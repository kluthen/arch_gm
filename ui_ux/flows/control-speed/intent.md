# Control the speed: intent

> **Changes since v0.5**
> - *Changed:* only a critical alert holds the speed or stops a run ([Held, Not Disabled](#held-not-disabled); [Run Until](#run-until))
> - *New:* a data loss drops the speed once ([The Reason Line](#the-reason-line))
> - *Changed:* words that follow from the above ([Run Until](#run-until))
> - *Removed:* nothing

Why the speed control is shaped as it is. The steps and routing are in
[handoff.md](handoff.md); the control sits on `screens/game`'s top bar.

## Whom It Serves

U1, the Learner, first, for U1.G2 (practise trade-offs under money,
time and incomplete information): speed is the time pressure. A student
who runs at x10,000 to get through a quiet week is making the same bet
an on-call engineer makes when they stop watching a dashboard, and the
drop to x1 on a firing alert is the safety net they set for
themselves. U1.G1 (see why a service fails) is served by the reason
line: when the game drops to x1, the student reads which of their rules
caught what.

U2, the Teacher-Author, uses it for U2.G3 (show a game to a group): a
teacher runs the class's game at x100 while talking, and the readout
shows the class how fast it goes; a watcher sees the same readout and
reason line without the control.

## Speed Is a Decision With a Safety Net

The owner's rule is that the player cannot pause: the game is about
running a service, and a service does not stop while its engineer
thinks. So the ladder starts at x1 and there is no pause button; the
only stop is leaving the game, and the leave button says so. A control
that looked like a media player (with a pause) would teach the wrong
thing.

The ladder is a segmented control rather than a slider because its
values are discrete and few, each is one press away, and the pressed
option is readable at a glance from the back of a classroom. "Run
until" sits at its end as the fastest choice, because it is: as fast
as the machine allows, until something happens.

## Target and Achieved

The control says what the player asked for and the readout says what
the machine delivered. A slow laptop at x10,000 may deliver x3,000; if
the UI showed only the target, a student would believe a game day
passes in nine seconds when it takes thirty, and misjudge how long they
looked away. The "behind" mark appears only when the gap is real and
lasting (under 90% for two seconds), so the ordinary jitter of a busy
machine does not flicker it; it is a display rule, not a game rule, and
nothing in the game depends on it.

## Held, Not Disabled

**[v0.6 changed]** While a critical alert holds the speed (a warning
never does, or the player would be stopped for what they only wanted to
know), the faster
options are shown held rather than greyed out. A greyed option says
"not now" and nothing else; a held option, when pressed, says what
holds it, names the alerts, and offers Acknowledge right there. The
student learns the rule ("my alert holds the speed until I say I've
seen it") from the control itself, at the moment they hit it.

This mirrors the server's refusal before it is sent: the UI never
offers a speed the API would refuse as if it would work. If the state
changed between the read and the press (an alert fired an instant
before), the refusal opens the same explanation, so the student sees
one behaviour, not two.

Acknowledging releases the speed but does not restore it. The UI does
not press the previous speed for the player either: after an incident
the player should choose, deliberately, how fast to go on. The reason
line says "Choose a speed" and focus lands on the control.

## The Reason Line

Every forced change of speed (the drop on an alert, the return at a
run-until bound, the resume at x1 on join) writes one line under the
readout, and it stays until the player's next change. It exists for
the student who looked away: they come back, find x1, and read
"Dropped to x1: alert app-nodata fired" without searching the notices
or the alert log. A change the player made needs no line, so it clears
it.

An offer's arrival is a forced change too: the server
drops the speed to x1 once, and the line says "Dropped to x1: an offer
arrived." It carries no ‖ glyph, because nothing holds the speed: the
spec rejected a hold until the offer is answered, as a hold the player
did not ask for. The student may go straight back to x10,000 with the
offer unread; the Offers tab's badge stays as the reminder. Where an
alert fires in the same tick, the server gives the alert's reason and
the line is the alert's: the hold is what the student must act on.

**[v0.6 new]** A data loss the team is told of does the same: one drop,
one line, no hold. It is the kind of news nobody should learn an hour of
game time later, and the player may not have thought to set an alert for
it.

## Run Until

**[v0.6 changed]** Run until is offered with the end of the month as the default bound,
because a month is the game's natural accounting period (bills go out
on the 1st) and a student fast-forwarding "to see what happens" rarely
has an instant in mind. A chosen instant is one radio away for the
player who wants to stop before Monday's business hours. The popover
says, before anything is sent, that the run stops when a critical alert
fires: the student who has set no rule learns there that nothing will stop it
but the bound. An instant past the game's end is not refused: the run
stops at the end, which ends the game, so the fields' hint names the
end instead of the form forbidding it.

## What Was Left Out

- **A pause.** By the owner's rule.
- **Speeds below x1.** The engine has none, and inventing a "slow"
  that is not real time would muddle what x1 means.
- **Keyboard shortcuts for speeds.** Single-key shortcuts would need a
  way to turn them off, and the rule form takes typing; the control is
  one Tab stop with arrow keys instead.
- **Animation on the drop.** The alert strip carries the attention; a
  second moving thing in the top bar would split it.
