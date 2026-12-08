# Home to game: intent

Why the way into a game is shaped as it is. The steps and routing are
in [handoff.md](handoff.md).

## Whose Flow This Is

The flow serves U1, the Learner, first, and two of U1's moments in
particular. The first visit: a student who has never played opens the
UI, picks a scenario, reads its briefing and starts (U1.G2, practise
trade-offs, begins with knowing what is at stake). The return: a game
spans several class sessions, so the student comes back to a game they
left, finds it in the list with its status and game time, and resumes
it at x1. The second moment is the commoner one over a course, which is
why home puts the games first when there are any.

U2, the Teacher-Author, uses the same entry for U2.G3 (show a game to a
group): open the UI on the projector's machine, find the game being
played, watch it; or review an ended game with the class afterwards.
U3, the Curious Player, takes the first-visit path alone, and the
briefing is their first explanation of the game (U3.G1).

## Read Before the Clock Starts

The only way to start a game is through its briefing. There is no
"Start" on home's scenario rows: the clock starts at x1 the moment a
game is started and there is no pause, so the briefing, the objectives
and the sentence saying that leaving is the stop all come before the
button. A student who skims past them pays in game time, at once.

## No Game Left Behind

Starting is create and join in one step, so a player who reads a
briefing and goes back, or reads three to choose one, leaves nothing in
the games list. Every game in the list is one somebody actually
started; a list cluttered by abandoned creations would make "find my
game" harder for exactly the returning student the list is for. The
one case where a game does stay (the server stopped answering between
the two requests) is said plainly, with where the game now waits.

## One Action Per Game, Chosen by Its Status

Each game in the list offers what can be done with it now: resume a
waiting game, watch one being played, review one that ended. The
player never has to work out which action applies, and never sees an
action the server would refuse: a game being played offers no Resume
(it would be refused as already joined) and no Delete (the UI never
deletes a game someone plays). When the list is a few seconds stale and
the server refuses anyway, the refusal says why in words beside the
button, and the list is read again so the row shows the truth.

A game that ended while the player was away does not greet them with
an error when they try to resume it: it opens the result, which is what
they would want to see.

## Watching Is a Door, Not a Takeover

Opening a game someone else plays shows it read-only. There is no
"take over": the access model gives a game one player, and a teacher
opening a student's game on the projector must not be able to snatch
it by a misplaced click. Joining a watched game after its player leaves
is offered on the game screen, by the leave-and-watch flow.

## An Unreachable Server

The server runs on the student's own machine or the class's; when it
stops answering, every page says so in the same banner, keeps what it
showed, and makes the actions that would send a request unavailable
with a reason, rather than letting a press fail silently.
