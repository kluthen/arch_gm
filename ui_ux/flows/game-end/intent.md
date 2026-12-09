# Game end: intent

Why the end of a game is handled as it is. The steps and routing are in
[handoff.md](handoff.md).

## Whose Flow This Is

The end of a game serves U1, the Learner, and U1.G3 (learn from a
finished game) most of all: the moment the game ends is the moment the
student most wants to know why. It serves U1.G1 (see why a service
fails, and what customers felt) through the result's customers section,
which separates customers lost to bad service from the rest. It serves
U2, the Teacher-Author, showing a game to a group (U2.G3): the class
watching a projected game sees the result when the game ends, and the
teacher can open an ended game's result later from home to discuss it.

## The Result Takes the Screen

When the game ends, nothing on the game screen can be acted on, and the
screen's own picture (the last tick's gauges and a notice reading "game
ended") does not answer "why". So the result replaces the game screen
at once: won or lost, the reason in words, each objective's status, the
customers and the money. A modal over the game screen was considered
and rejected: it would sit over a map that no longer means anything,
and closing it would leave the student on a dead console with no clear
next step.

The replacement is the same for a watcher. A class watching a game
played by an agent or a student sees the same end at the same moment;
the result has no "you" in it.

## The Final Screen Stays

The final game screen remains reachable, read-only, because the map as
it ended is part of the story: the server with no data, the alert the
student never set, the notices of customers leaving. It opens from the
result's primary button, and its Ended banner links back to the
result, so the two are one step apart in both directions. History
replaces rather than stacks the live game screen with the result
(proposed), so the browser's Back does not return to a game screen that
has just been superseded.

## Ended While Away

A game can end without its player watching: closing a tab at x10,000
lets the game run on for up to 30 seconds, several game days. The
student who comes back should land on the result, not on an error or a
frozen map. So every way back leads there: home's row says the game
ended and offers Review; resuming a stale row opens the result instead
of reporting a refusal; and reopening the game's address from the tab
that played it opens the result as a live end would have (proposed).
Opening an ended game's address without being its player (a teacher's
link, a watcher's reload) shows the final screen with its banner,
because that is what such a link is usually for.

## What Was Left Out

- **A celebration or a commiseration.** No animation, no sound: motion
  is reserved for the firing alert, and the outcome word is already the
  largest type in the interface.
- **The post-mortem.** v1.0 computes it; the result page is built to be
  extended by it, and says nothing about it.
