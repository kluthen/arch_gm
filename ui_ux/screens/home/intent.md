# Home: intent

Why home is shaped as it is. The buildable structure is in
[handoff.md](handoff.md).

## Whose Page This Is

Home serves U1, the Learner, first, and U1's situation decides its order:
a student plays one game over several class sessions, so the commonest
arrival is a return, not a first visit. The games list comes first,
because "where was I" is the question a returning student opens the UI
with (U1.G2 needs the game to carry on where it was left; the personas
document's context of use says a returning student starts from where
they left). Scenarios come second, because a new game is the rarer
intent once a course is under way.

On a server with no game yet, the order inverts by subtraction: the
games section is not drawn at all, so a first-time player, U1 on day one
or U3, the Curious Player, lands on the scenarios with one sentence
saying what to do and that a game can be left and resumed. An empty
games table with an "empty" message would put a dead block above the
only thing they can act on.

The one exception is the moment the last game goes. Deleting it, or
finding it gone, leaves a message ("Game first-server-2 deleted.") that
the player needs to see and a screen reader needs to announce; removing
the section would take the message, its live region and the heading
focus falls back to with it. So the section stays, heading and message
only, until the player's next action clears the message, or the player
leaves home. With no game left there may be no action to take, and the
message, still true, simply stays: a dismiss button would add a control
for a line that harms nothing, and a time-out would take it from a slow
reader. A failed refresh with no game keeps the section for the same
reason: "the list may be out of date" matters most when the list shows
nothing.

U2, the Teacher-Author, uses home for U2.G3 (show a game to a group): a
teacher, on the laptop driving the projector, opens a game played in
another window of that machine (by the teacher at the command line, or
by an agent) and watches it, read-only.
The server is local to each machine, so a student's game is watched on
that student's own machine, not across the room. That is why "Watch" is a first-class
row action and why a game being played says who holds it, in so far as
the server knows.

## One Page, Not Two

Games and scenarios could have been two pages, or two tabs. They are
one page because the two lists are short (a class's games on one
machine, a handful of scenarios) and because the decision between them
("carry on, or start something new") is made by looking at both. A
second page would cost every returning student a click to learn there
was nothing to resume.

## Status in Words

Every game's status is a phrase, not a code: "Waiting for its player",
"Being played", "Ended · lost". Each chip pairs its word with a glyph
and a hue, so no status is told by colour alone, and the line under it
says what that status means for the person reading: a waiting game's
clock is stopped and resumes at x1, a game being played in a browser is
freed within 30 seconds of its tab closing, an ended game lost because
an objective failed names that objective.

The lease sentence exists because the case is otherwise baffling: a
student closes the laptop lid, opens home on another machine and finds
their game "being played", by nobody visible. Saying that a closed tab
frees it within 30 seconds, and refreshing every 5 seconds, turns the
wait into something they can see end.

A game whose lease this very tab still holds (it navigated home without
the leave going through) offers "Return to the game" rather than
"Watch" (proposed): watching your own game, unable to act on it while
its clock runs, would be a trap.

## Actions Per Row

Each row has exactly one main action, chosen by the game's status:
resume a waiting game, watch one being played, review an ended one. A
row never offers an action the server would refuse; the access model's
rule that a game being played is never deleted from the UI is applied
by not drawing the button, not by disabling it. Delete is the one
destructive action on home, and it is the only one confirmed: the
dialog names the game and says the save goes, with Cancel focused
first, because the commonest key press after a misclick is Enter.

Before sending a delete, the UI checks the game is still not being
played: the list can be up to five seconds old, and the server itself
does not refuse to delete a game someone plays (the API keeps v0.1's
rule; never offering it is the UI's part). The check reads the games
listing again rather than the game's own state, because only the
listing tells a waiting game from one being played: the state knows
running and ended, not waiting. A game joined in the instant
between the check and the delete is still deleted: a narrow race,
accepted rather than changing v0.1's API for a case the UI never
offers.

## Order and Freshness

Games being played come first because they are the ones changing; a
teacher looking for the game they are showing finds it at the top. Waiting
games come next, since they are the ones a student resumes, and ended
games last. Within each group the newest game comes first, by the
listing's creation time: the one a student just started is the one
they look for.

The list refreshes every 5 seconds while visible and never while the
tab is hidden. A refresh never reorders the page under a keyboard
user's focus without carrying the focus along, and never flashes the
table empty: data already shown stays until replaced, per the strategy's
loading policy.

## What Was Left Out

- **Scenario details beyond the briefing's opening.** Objectives,
  company size and the like are on the briefing screen; home shows
  only enough to choose which briefing to read.
- **Starting from home.** There is no "Start" on a scenario row: the
  briefing is the thing to read before the clock starts, and starting
  is where the game is created. One path in keeps "backing out leaves
  no game behind" true.
- **Sorting and filtering controls.** A class machine holds tens of
  games at most in v0.2; a fixed order serves it.
