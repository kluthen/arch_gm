# Personas

Status: settled v2 (2026-12-08); checked for v0.3 on 2026-12-09 (spec
D217) and for v0.4 on 2026-12-10 (spec D287): who it is for and their
goals unchanged, one tension added each time; checked for v0.6 on
2026-12-23 (its master spec §3): the same. The order of the personas was settled by
the owner on 2026-12-08 (O1); their contexts of use were settled for v0.2
under the owner's delegation of v0.2's preparation (D94), listed for the
owner's end review in [versions/v0.2/review.md](versions/v0.2/review.md).

Who arch_gm is for, what each of them is trying to get done, and the
circumstances they use it in. Standing document, never archived. Persona
IDs use `U` (`U1`, goal `U1.G1`), because `P#` already names the
proposals of [docs/concept-notes.md](../docs/concept-notes.md) (D1).
Names are working names.

## 1. Summary

| ID | Persona | Priority | Core want | Acts as | Served mainly by |
|---|---|---|---|---|---|
| U1 | The Learner (a student) | First (primary) | Understand why services fail and what it costs, by running one | `player` | v0.2 onward (v0.1: headless only) |
| U2 | The Teacher-Author (a CS teacher) | Second | Get a scenario that teaches a chosen lesson, trust it works, and show it to a class | `author`, sometimes `player` | v0.1 (scenarios), v0.2 (showing a game) |
| U3 | The Curious Player | Third | A game with real stakes, without needing a course first | `player` | v0.2, v1.0 |

Students first, CS teachers second, players at large third; when their
needs conflict, the student's win. Teachers do not grade with the game:
it is a learning tool, not an assessment tool, so nothing needs to make
scores comparable between students.

## 2. Basis and bias

Assumption-based proto-personas, from the owner's statements of
2026-12-07 and 2026-12-08 (audience: "the owner, students, and possibly
the public"; a teaching environment; possibly put online later) and from
db_audit_gm, the sibling, which serves a teacher and students. No user
research.

**Bias: the owner is U2,** and the one who plays first. U1 is the
counterweight: what only an author would accept (reading the command
line, decoding a validator report, SRE vocabulary unexplained) must not
reach what U1 meets in the UI. The owner's chosen visual direction (a
dark operations console) is also the one the style explorations judged
to serve SRE-minded people first; U1 and U3 are the check on it.

## 3. Personas

### U1 — The Learner (first)

**Who.** A computing student or a junior developer. Can write and deploy
a small web application; has not run one in production, has not been on
call, knows "SLO" as a word at most. Comfortable with a laptop and a
browser; not necessarily with a terminal. No age target.

**Goals.**
- **U1.G1** See why a service fails: the cause, and what customers felt.
- **U1.G2** Practise trade-offs under real constraints: money, time,
  incomplete information.
- **U1.G3** Learn from a finished game: what happened, when, and what
  would have helped.

**Context of use.** On their own laptop, in a browser, from a 1366×768
screen up; with a mouse or a trackpad, and the keyboard. Alone, or in a
class session led by a teacher, often both in one course: the teacher
projects a game, then students play their own. Sessions of 30 to 90
minutes, with interruptions in class (the teacher talks, a neighbour
asks); a game may span several sessions, so a returning student starts
from where they left. Attention on the screen while the game runs fast,
elsewhere while it runs at x1.

**Current alternative.** Lectures and post-mortems read as text;
system-design sandboxes with no stakes (no money, no customers who
leave); for the lucky, an internship's on-call rota. None shows the cost
of an outage as it happens.

**Boundaries.** Being graded on a game they did not understand;
randomness that feels unfair; jargon that is never explained.

### U2 — The Teacher-Author (second)

**Who.** The owner, and teachers like them: knows SRE and architecture
well, wants to teach it, comfortable with Claude Code and a terminal. Not
willing to write engine code for each lesson.

**Goals.**
- **U2.G1** Get a scenario for a stated lesson by describing it, not by
  programming it.
- **U2.G2** Trust a scenario before students see it: well-formed, its
  events land as intended, and it can be won.
- **U2.G3** Show a game to a group, live or afterwards.

**Context of use.** For U2.G1 and U2.G2: at their desk, in a terminal
and an editor, between classes; hours per scenario at most. For U2.G3:
in a classroom, a laptop driving a projector (often 1280×720 or
1920×1080, washed out by room light), the class reading from the back of
the room, the teacher talking over the game, sometimes standing away
from the keyboard.

**Current alternative.** Slides and war stories; db_audit_gm for
databases; nothing that runs an incident live in front of the class.

### U3 — The Curious Player (third)

**Who.** Someone from the public who likes management games (Factorio,
tycoon games) and has some interest in how online services work; no
teacher.

**Goals.**
- **U3.G1** A game with stakes that explains itself as it goes.

**Context of use.** Home computer, a desktop browser, alone, sessions of
an evening; leaves when bored or lost.

**Current alternative.** Management games whose systems are not real
ones; system-design videos.

**Why they matter to the spec.** They stress-test what U1 does not: no
teacher to explain a mechanic, so every mechanic and every term must
explain itself on screen.

## 4. Non-target personas

- **Practising SREs seeking a realistic simulator:** the models are
  "wrong in the right ways" by design; fidelity beyond the lesson is not a
  goal.
- **Interview preparation for system design:** sandboxes without stakes
  already serve it.
- **Phone and tablet players:** the map and its panels need a desktop
  screen; no touch-first layout is planned before the online stage.

## 5. Actor mapping

Whoever plays, they play the same character in the fiction, the
*player character* (a technical co-founder), described apart in
[player-character.md](player-character.md): a persona is who plays,
the player character who they play.

U1 and U3 act as `player`. U2 acts as `author` (writes and validates
scenarios, uses the omniscient view, runs playtests) and as `player` when
trying or projecting a scenario. The playtester and the game master are
not personas; they are actors
([versions/v0.2/access-model.md](versions/v0.2/access-model.md)).

## 6. Tensions

| Tension | Personas | Resolution |
|---|---|---|
| Hidden information vs feeling of unfairness | U1.G2 (decide with incomplete information) vs U1's boundary (unfair randomness) | Hidden by default (the game is about seeing costing money); every hidden cause explained after the game (v1.0's post-mortem); during play, every term the UI shows is defined on screen |
| A terminal-first foundation | U2 (comfortable) vs U1, U3 (not necessarily) | v0.1 is headless and serves U2; from v0.2 everything a player does is in the UI |
| A dark console look vs a lit classroom's projector | The owner's choice (direction A) vs U2.G3 and U1 in a class | The owner chose the dark direction; the design keeps it and makes it legible when projected, rather than reopening the choice (D94) |
| A contract renewal decided by a draw vs randomness that feels unfair | U1.G2 (practise under uncertainty) vs U1's boundary (unfair randomness) | v0.3: the draw is fixed by the scenario's seed, so the player changes only the odds, by how the account was served; the account manager's outlook warns 30 days before; the game master's validator report shows the odds (D205, D217) |
| A disk failing by a draw vs randomness that feels unfair | U1.G2 (practise under uncertainty) vs U1's boundary (unfair randomness) | v0.4: failures are fixed by the scenario's seed and rise with age; every part shows its install date and expected retirement on demand, so old hardware is a risk the player can read; the GM chooses the preset and sees every drawn failure in the validator's report (D262, D264, D287) |
| Monitoring that goes dark in silence vs a game that feels unfair | U1.G2 (decide with incomplete information) vs U1's boundary (unfair) | v0.6: a figure that stopped says so, never why; what the monitoring runs on, and that it goes dark with it, is said when it is bought (D669, D672) |
| Fast play vs a class's interruptions | U1.G2 (time pressure) vs U1's context (attention elsewhere at x1) | No pause, by the owner's rule; the drop to x1 on a firing alert is the safety net, and closing the browser leaves the game |

## 7. Goal coverage

| Goal | v0.1 | v0.2 | v0.3+ | v1.0 |
|---|---|---|---|---|
| U1.G1 | partial (command line only) | full for v0.1's mechanics | grows per theme | full |
| U1.G2 | partial (command line only) | full for v0.1's mechanics | grows | full |
| U1.G3 | partial (exact replay; no post-mortem) | partial (the result on screen) | partial | full (engine-computed post-mortem) |
| U2.G1 | full (the GM) | full | full | full |
| U2.G2 | full (validator, playtest) | full | full | full |
| U2.G3 | not yet (the stream exists) | partial (a local game projected, or watched read-only) | partial | partial (replay; remote observers are the online stage) |
| U3.G1 | not yet | partial (on-screen terms and notices; no post-mortem) | partial | full |

## 8. Known gaps

- No user research: the contexts of use are the owner's and the
  sibling project's experience. The first classroom session with v0.2 is
  the first evidence; what it shows should revise this page.
