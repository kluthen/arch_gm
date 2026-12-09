# v0.1 — global review

> **Archived 2026-12-09.** v0.1 is released: its release gate passed and the owner's end review (G6) cleared every call (spec D171). Live summary: [the v0.1 master spec](../../versions/v0.1/master-spec.md). Relative links were written from `specs/versions/v0.1/`.

Status: for the owner and the spec-writer, 2026-12-08; applied in the
spec revision of 2026-12-08 ([review.md](review.md) §7); the second
pass (§8) applied the same day ([review.md](review.md) §8, L4–L13)

An independent reviewer read the whole v0.1 spec (master spec, access
model, first scenario, topic drafts, decisions), against the owner's
rulings ([review.md](review.md) §6), the business mechanics review
([mechanics-review.md](mechanics-review.md)), the concept notes, the
roadmap and the [lexicon](../../../docs/lexicon.md).

**Verdict: not ready for a build plan yet; no design flaw.** The engine,
the models, the scenario contract and the validator (§6–§12) are sound
and buildable. The owner's rulings removed the stateless CLI and the
playtest design that v0.1's proof chain ran on, and the spec does not
yet say what replaces them. Once the revision settles the four blocking
points below, the reviewer would pass it.

**Text integrity:** every sentence of the topic drafts was compared with
the master spec, and every internal section reference resolves. Nothing
else is missing beyond the three passages already restored.

## 1. Decisions for the owner

Both agreed by the owner ([review.md](review.md) §6).

| # | Question | Recommendation |
|---|---|---|
| G1 | **Does "run until" (C22) survive?** It is a speed: as fast as possible until the next alert, a date, or the end of the month. It is not a clock that waits for the player, so the ruling "no agent-driven clock" does not forbid it, and the roadmap's v0.2 relies on it. | **Keep it** as the fastest speed setting, for humans and the playtester alike. |
| G2 | **Tests and the game master need a deterministic way to play.** Under a live clock, actions land on ticks that depend on real time, so a test cannot reproduce a game by playing it live, and the GM cannot tune a scenario by stepping through it. | **Keep stepping (`advance`, `run until`) for authors only:** the GM, the validator and the tests, never the player view. Tests also replay hand-written action logs. |

## 2. Blocking: what the spec revision must define

1. **The live-play API.** The operations that replace `advance`, `run`
   and the file-backed `game` commands:
   - how the command-line client finds the server and the game
     (address, game id);
   - the speed command;
   - the blocking wait, and what makes it return: an alert fires, the
     game ends, or a real-time timeout. The timeout is required because
     the agent's shell gives up after 2–10 minutes, and six game weeks
     at x10,000 already take about 6 real minutes.
2. **Alert rules.**
   - Their syntax: reuse the metric, no-data, customer and cash
     conditions; the time and notice conditions go.
   - Where they are evaluated in the tick order: a new step after the
     cash checks, on minute samples and after cash batches.
   - Alert state is engine state, included in the state hash.
   - The actions (set a rule, delete a rule, acknowledge an alert) are
     always available: if a scenario left them out, nobody could play
     at speed.
   - A new `alert` message in the stream. The live loop stops its batch
     of ticks at the firing tick.
   - The error a speed change returns while an unacknowledged alert
     holds the speed at x1.
3. **Joining and leaving a game.** These are explicit operations, not an
   inactivity timeout: a timeout would let the agent's thinking time
   stop the clock, the very thing the ruling bans. The playtest skill
   forbids leaving mid-game, or the report records it. The server writes
   the save after every accepted action and on leave.
4. **A deterministic path for tests and the GM** (G2).

## 3. Should fix

- **A restart's availability gives away an out-of-memory restart.**
  Restart is offered only when the box is up or down, so it disappears
  while the box restarts after running out of memory, which reveals
  hidden state. The condition becomes "no player restart or resize in
  progress".
- **The arithmetic rules for determinism must also cover** the code that
  computes what the player sees (the view, the stream, the session):
  the CPU percentage formula is exactly what the arm64 compiler fuses.
  Converting an out-of-range float to an integer also differs between
  amd64 and arm64.
- **Apply the mechanics review** (M1–M6 and its corrections). M6 and the
  3–5-games ruling become one rule: only a win in the first, blind game
  proves a scenario can be won.
- **Reference solutions break on every model change.** When the model
  changes, re-record their checkpoints and require that the game is
  still won; otherwise, playtest again.
- **Local server security**, now that all play goes through it:
  - check the Host and Origin headers, otherwise any web page can send
    requests to it (cross-site request forgery) or read its answers
    (DNS rebinding);
  - accept scenario documents, or paths under `scenarios/` only, not
    any file path;
  - downloading a save is for authors only: a save embeds the
    scenario, events included;
  - the playtest launcher starts its own server without omniscient
    access, and the player-only client cannot be pointed at another
    server.
- **The Go version.** The spec pins Go 1.24, which is out of support.
  Pin a current release, check again that arm64 still fuses multiply
  and add, and run the dependency check at the first build.
- **Definition of done:** compare queueing results against exact
  formula values, not rounded research tables (#2); define the
  benchmark machine and never gate CI on wall-clock speed (#14); state
  that #15 and #16 are one-off LLM acceptance runs.
- **One source of truth.** After the revision, the master spec is
  authoritative and the topic drafts are marked superseded.

## 4. What the rulings change, concretely

- **Master spec sections:**
  - §2: alert rules move into v0.1; v0.6 keeps alert policies,
    silences and bought sensors;
  - §4: the glossary;
  - §5.1: a CLI client package; no save lock files;
  - §6.3: an alert step, and how live actions are stamped;
  - §6.7: rewritten;
  - §11.3: the alert actions;
  - §11.7: how notices and alerts differ;
  - §13.1: the server enforces player-only access;
  - §14: rewritten;
  - §15: who writes the save, and when;
  - §16.2–16.3: GM tuning, the playtest procedure, the launcher, and
    blindness;
  - §17.1, §17.4: tests and budgets; the 5-second-per-command budget
    is replaced by a load-and-resume budget;
  - §19, §20, §22.
- **Decisions:**
  - replaced: D24, D35;
  - revised: D9, D25, D26, D27, D28, D29, D33, D39.
- **Open questions:**
  - O3 closed (no pause);
  - O4 closed, apart from how the UI notifies the player;
  - O6 becomes "do basic alerts stay free in v0.6?".
- **HTTP:**
  - removed: advance, run, speed 0 and `until`;
  - added: alert rules (create, list, delete), acknowledge, wait,
    join, leave;
  - the save download becomes author-only.
- **CLI:**
  - removed: `game new --save`, `advance` and `run --until` in the
    player's commands;
  - added: `speed`, `alert set|delete|ack|list`, `wait`, `join`,
    `leave`;
  - `validate`, `replay` and `bench` stay headless.
- **Skills:**
  - `playtest` is rewritten: set alerts first, then the speed, then
    wait;
  - `player-cli` is regenerated;
  - the GM's tuning procedure changes.
- **Definition of done:**
  - items #11–#14, #16 and #18 change;
  - new items: the alert lifecycle and the speed held at x1; a live
    game whose actions landed on arbitrary ticks replays identically;
    leaving and resuming a game; saves written to disk.
- **Access model and first scenario:**
  - the access model loses "advance" and gains the save-download
    rule;
  - "a vigilant player wins" becomes "a player with an alert on no
    data wins".

## 5. Terminology (against the lexicon)

- **`links`** in the scenario format becomes **`lines`**, before format
  version 1 is frozen.
- **"client segment"** becomes **customer segment**.
- **"pause", "paused" and speed 0** become **leaving the game**, with x1
  as the minimum.
- **"run condition" and "watch"** become **alert rule** and **alert**,
  with firing, resolved and acknowledge.
- **The §4 glossary** follows the lexicon.
- **"test agent"** becomes **playtester** throughout.

## 6. Top risks to the build

1. **The LLM playtest under a live clock** is slow, costly and may be
   flaky: turn latency, shell timeouts, about 1 hour per game at x1000,
   and 3–5 games per playtest.
2. **Keeping to the arithmetic rules:** one unrounded product breaks
   determinism on arm64.
3. **Measuring live speed on shared CI machines.**
4. **The unauthenticated local server.**
5. **Uncalibrated customer defaults** (O5).

## 7. Fine as is

- The engine, the models, the scenario contract and the validator.
- Using QEMU for arm64 in CI.
- Determinism under live play: actions are stamped with the tick they
  land on.
- The definition of done, once the fixes above are made: it proves
  v0.1's purpose (a GM-written scenario, validated, played blind
  through the API, replayed identically on both architectures).

## 8. Second pass, after the revision (2026-12-08)

**Verdict: OKAY, ready for a build plan.** The revision settles all four
blocking points and every should-fix item of the first pass. The two
deviations are accepted: viability is a win in any allowed game (the
owner's M6 ruling), and the topic drafts are marked as feeding the
authoritative master spec. Text integrity checked: every "section N"
reference resolves, no garbled passage.

Should-fix, for the spec-writer before the build plan:

1. **Two actions in one gap between batches.** An action is applied at
   the next tick's queue phase; until then, a second conflicting action
   (a second restart, the same alert rule set twice) passes validation.
   Validation at submission counts the actions already accepted for that
   tick (at most one per target or rule per tick), so the check at apply
   time cannot fail; `act` returns "accepted, stamped tick n", not a
   notice that does not exist yet.
2. **The performance budgets contradict each other.** Loading and
   resuming a 60-day save in 5 s needs under 1 µs per tick; the tick
   target is 2 µs (about 10 s). Every author command pays this too.
   Raise the budget, or put state snapshots, checked against the
   checkpoints, into the build plan now.
3. **Live and replay streams cannot be compared as written:** live frames
   are cut by real time, replay frames by game time. Define `cadence` on
   a live stream in game time, or compare only the non-frame messages.
4. **`wait` can miss an alert** that fired and resolved while the agent
   was thinking. Return the alerts fired since the last wait (or since a
   given tick).
5. §22's first open question (personas) is stale: O1 is settled.
6. Say that author stepping continues past a firing alert unless asked
   to stop on one.
7. Cap every batch at 10 ms of real time, not only at `max`; ticks the
   game falls behind on are dropped, and the achieved speed shows it.
8. Add a targeted test of the playtest launcher's verdict, dodge flag and
   reference solution on hand-written saves (C34).
9. Minor: a normal server shutdown writes every live game's save; replace
   "trigger" (§14.3) with the lexicon's words.

To watch: 5 playtest games by default may take hours (consider a
wall-time cap in the launcher); the churn rate of 0.30 puts a
next-morning reaction exactly on the first scenario's bar (accepted
under M4). For v0.2: the Origin check refuses a UI not served by
`archgm serve` unless an allowed origin can be configured.
