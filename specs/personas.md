# Personas

Status: draft v1 (proposed; not yet confirmed by the owner)

Who arch_gm is for, what each of them is trying to get done, and the
circumstances they use it in. Standing document, never archived. Persona
IDs use `U` (`U1`, goal `U1.G1`), because `P#` already names the
proposals of [docs/concept-notes.md](../docs/concept-notes.md) (D1).
Names are working names.

## 1. Summary

| ID | Persona | Priority | Core want | Acts as | Served mainly by |
|---|---|---|---|---|---|
| U1 | The Learner (a student) | First | Understand why services fail and what it costs, by running one | `player` | v0.2 onward (v0.1: headless only) |
| U2 | The Teacher-Author (a CS teacher) | Second | Get a scenario that teaches a chosen lesson, and trust it works | `author`, sometimes `player` | v0.1 |
| U3 | The Curious Player | Third | A game with real stakes, without needing a course first | `player` | v0.2, v1.0 |

**Settled by the owner, 2026-12-08:** students first, CS teachers
second, players at large third; when their needs conflict, the
student's win. Teachers do not grade with the game: it is a learning
tool, not an assessment tool, so nothing needs to make scores
comparable between students.

## 2. Basis and bias

Assumption-based proto-personas, from the owner's statements of
2026-12-07 (audience: "the owner, students, and possibly the public";
a teaching environment; possibly put online) and from db_audit_gm, the
sibling, which serves a teacher and students. No user research.

**Bias: the owner is U2,** and the one who will play v0.1 first. U1 is
the counterweight: v0.1's design choices that only an author would
accept (reading the CLI, decoding a validator report) must not leak into
what U1 meets from v0.2 on.

## 3. Personas

### U1 — The Learner (first)

**Who.** A computing student or a junior developer. Can write and deploy
a small web application; has not run one in production, has not been on
call, knows "SLO" as a word at most. Comfortable with a laptop and a
browser; not necessarily with a terminal.

**Goals.**
- **U1.G1** See why a service fails: the cause, and what customers felt.
- **U1.G2** Practise trade-offs under real constraints: money, time,
  incomplete information.
- **U1.G3** Learn from a finished game: what happened, when, and what
  would have helped.

**Context of use** (proposed, O1): on a laptop, alone or in a class
session led by a teacher, for 30 to 90 minutes at a time; attention on
the screen, but in a class with interruptions; a game may span more than
one session.

**Boundaries.** Being graded on a game they did not understand;
randomness that feels unfair.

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

**Context of use.** At their desk, in a terminal and an editor, between
classes; hours per scenario at most. For U2.G3, a projector in a
classroom (later versions).

### U3 — The Curious Player (third)

**Who.** Someone from the public who likes management games (Factorio,
tycoon games) and has some interest in how online services work; no
teacher.

**Goals.**
- **U3.G1** A game with stakes that explains itself as it goes.

**Context of use.** Home computer, alone, sessions of an evening;
leaves when bored.

**Why they matter to the spec.** They stress-test what U1 does not: no
teacher to explain a mechanic, so every mechanic must explain itself (the
roadmap's teaching layer).

## 4. Non-target personas

- **Practising SREs seeking a realistic simulator:** the models are
  "wrong in the right ways" by design; fidelity beyond the lesson is not a
  goal.
- **Interview preparation for system design:** sandboxes without stakes
  already serve it.

## 5. Actor mapping

U1 and U3 act as `player`. U2 acts as `author` (writes and validates
scenarios, uses the omniscient view, runs playtests) and as `player` when
trying a scenario. The playtester and the game master are not personas;
they are actors ([versions/v0.1/access-model.md](versions/v0.1/access-model.md)).

## 6. Tensions

| Tension | Personas | Resolution |
|---|---|---|
| Hidden information vs feeling of unfairness | U1.G2 (decide with incomplete information) vs U1's boundary (unfair randomness) | Hidden by default (the game is about seeing costing money), with every hidden cause explained after the game (U1.G3, v1.0 debrief) (proposed) |
| A terminal-first foundation | U2 (comfortable) vs U1, U3 (not necessarily) | v0.1 is headless and serves U2; nothing in v0.1 is offered to U1 before the v0.2 UI (proposed) |

## 7. Goal coverage

| Goal | v0.1 | v0.2 | v0.3+ | v1.0 |
|---|---|---|---|---|
| U1.G1 | partial (the mechanics exist; visible only through the CLI) | full for v0.1's mechanics | grows per theme | full |
| U1.G2 | partial (cash, crashes, resize; CLI only) | full for v0.1's mechanics | grows | full |
| U1.G3 | partial (exact replay; no debrief) | partial | partial | full (engine-computed debrief) |
| U2.G1 | full (the GM) | full | full | full |
| U2.G2 | full (validator, playtest) | full | full | full |
| U2.G3 | not yet (the stream exists) | partial (local UI, projected) | partial | partial (replay; remote observers are the online stage) |
| U3.G1 | not yet | partial | partial | full |

## 8. Open questions

- O1: confirm the primary persona and U1's context of use (classroom vs
  alone; session length; projector).
