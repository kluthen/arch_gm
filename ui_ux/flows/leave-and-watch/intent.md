# Leave and watch: intent

Why leaving, closing the tab, and watching work as they do. The steps
and routing are in [handoff.md](handoff.md).

## Whom It Serves

U1, the Learner, first. A game spans several class sessions with
interruptions (U1's context of use), so leaving must be safe, one
click, and resumable: the student who has to go when the bell rings
presses "Leave game" and finds the game where they left it next week,
from the games list. This serves U1.G2 (practise trade-offs): time
stops only when the student chooses to stop playing, never because they
looked away.

U2, the Teacher-Author, for U2.G3 (show a game to a group): a teacher
projects a game a student, or an agent, plays in another window, and
watches it read-only. When the player leaves, the teacher can take the
game over from the projector without a trip to the command line.

## Leaving Is the Stop

The player cannot pause, by the owner's rule, and leaving is the only
way to stop the clock. So "Leave game" sits on the top bar, always
visible while playing, and its description says what it does: it stops
the clock, and the game resumes from the games list. It asks for no
confirmation because nothing is lost: the server writes the save, and
joining again resumes at x1 exactly where it stopped. A confirmation
would cost the student a click at the moment they are in a hurry, for
no protection.

Any move inside the app away from the game also leaves it. A student
who clicks the product mark to get back to the list means to stop
playing; leaving the clock running behind a page they no longer see
would let the game run on unattended, which is what closing the tab
already risks and what the design avoids wherever it can tell.

## Closing the Tab, and Why the Game Runs On

The UI cannot tell a reload from a closed tab when the page unloads, and
a reload must keep playing (a student who presses F5 by reflex should
not lose their seat). So the UI sends nothing on unload, and the
server's lease does the work: once no stream has held it for 30
seconds, the server leaves the game. During those 30 seconds the game
runs on at its speed. That is the spec's accepted trade-off: slowing
the game when a stream closes would change the speed without the
player asking, and the drop to x1 on a firing alert still guards the
student who set rules. No "leave this page?" prompt is shown either;
browsers allow only generic wording there, and the 30-second release
already does what the prompt would protect.

## Which Tab Plays

A tab knows it plays a game by the lease it holds, kept in the tab's
session storage, and by nothing else: not by the games list's "leased"
flag, which says that some lease holds the game, not that this tab
does. A reload keeps the session storage and so keeps playing; a second
tab opened on the same game holds no lease and watches. That makes "the
player" a property of a tab, the same rule the server applies, and
there is no state in which two tabs both believe they play unless the
browser itself copies the session (a duplicated tab), which v0.2
accepts.

## Watching Is Reading, Fully

A watched game shows everything the player sees (the map, the gauges,
the history, the rules and the log, the costs, the notices) and nothing
that changes the game. The controls are absent rather than greyed out,
and a banner names the situation: a teacher projecting a game played in
another window (an agent, or the teacher's own command line) should
show a clean screen, not a page of disabled buttons that invite
the class to ask why.

When the game's player leaves, the watcher is offered to join, right in
the banner. A teacher who watched an agent's game can carry on with it
in front of the class. While someone plays, nothing is offered: the
server would accept a leave from any local client (the lease is an
identifier, not a credential), but taking a game from another player
is not something the UI should make easy, and v0.2 has no way to ask
the player first.
