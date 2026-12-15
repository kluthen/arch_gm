# Growth: the rules every system follows

Status: draft, for the owner's sign-off (2026-12-15). Owned by the
architect, changed only with the owner's sign-off (D582). Every
structural design is checked against these rules. Names of today's
packages appear only as examples.

## 1. What grows

- **More simulation systems of the same kind** (a new thing the site
  runs, stores, charges or alerts on): the main direction, sure.
- **More kinds of equipment and player actions**, entering as content:
  sure.
- **More cost per tick** as the site and its call trees grow: sure; the
  rules keep the per-tick paths free of indirection.
- **New reasons for an existing decision** (a new way a box stops
  serving): expected, and not absorbed (§7).

## 2. The unit: a system is a package

- A system is one package. It has one responsibility, owns the state
  that responsibility needs, alone changes it, and alone writes and
  reads its part of the save. Its tests live with it.
- It never holds the whole game, another system's state, or a pointer
  into another system's storage. Where it needs to name another's
  record, it holds an index the owner gives it.
- Each package owns one read-only view of itself, which the coordinator
  embeds so readers keep one entry point. A view has no exported field
  and no method that changes anything. The package writes it; the
  coordinator cannot reach state through it. Two views cannot share a
  method name.
- The compiler refuses import cycles between packages; that, not
  review, holds the order of §3.

## 3. How systems talk

- **Calls go down.** The systems form one order; a system may call
  those below it, never one above. Downward, it holds concrete pointers.
- **Upward, a system reports.** A command changes the system's own state
  first, then notes what happened as **facts**, in order. A fact says
  what happened; it decides nothing for its receiver.
- **The coordinator routes facts by a fixed table and reads no state.**
  Each kind of fact has one receiver. A fact that concerns a system
  higher than its receiver is returned upward by that receiver, and the
  coordinator hands it on. A new kind of fact adds one row to the table.
- **What a receiver returns is handed on before the next fact is taken,**
  so effects keep the order of their causes.
- **Upward, a system may only ask.** Where a lower system needs an answer
  from above, it declares a small interface (one method is the norm),
  none of whose methods changes the game, and is handed an
  implementation at build. Example: a disk asking who stores bytes on it.
- **No interface on a per-tick hot path** (per box or per call class):
  an interface call cannot be inlined and can allocate. An upward
  question asked per tick is a sign the order is wrong.
- **Content changes the game only through named ports**, each a small
  adapter that calls one command of one system and hands on its facts.
  A content entry asks for the port it needs, never the whole game.
- **Load on the network goes through the flow's owner.** A source
  describes its call trees once and gets a handle per tree; each tick it
  asks with the handle and, after the run, reads its result. The flow's
  working values live with the flow's owner, never with the source.

## 4. How they run together

- The coordinator orders the tick's steps, runs the queue, routes the
  facts and holds the save's list. It decides nothing: a condition on
  game state inside it is a rule that belongs lower.
- After each queue entry, its facts are handed on, then derived state
  (reach, layout) is recomputed once, at one known place.
- Derived work is recomputed only when what it depends on changed; a
  system signals change by a revision number others compare.
- A system takes its place in the tick by the coordinator's list of
  calls: the phases it needs (the flow's ask and take-result steps, the
  minute), after the systems already there.
- Where an order of sums shows in the result (decimals added in another
  order can change the last digit), that order is a list fixed at build,
  and a newcomer is added last.

## 5. Saved state

- The save is a list of **parts**, each with one owner, written and read
  by that owner. A part writes no header, only its values, so a section
  may be written by several owners in turn without changing a byte.
- A new part is appended last; no existing part's bytes change.
- Derived values (totals, layout, next instants) are not rebuilt while
  decoding: they are recomputed once, after the last part is read.

## 6. Joining

A new system fits without opening another when everything it adds is
load, storage, cost, notices, figures or state of its own. It:

- has its own package, state, tests and save part;
- is handed at build its block of the scenario and pointers to the
  systems below it that it uses, never the game;
- loads the network through the flow's owner: the coordinator registers
  the flow's source groups at build, in order, and the flow's owner
  holds no list of sources, so a new source changes no existing package;
- takes disk space, shows figures or answers another upward question by
  implementing the interface the asking system declares;
- reaches the player through one new port of its own.

What changes when it joins is wiring, never logic: the coordinator's
build (one field, one constructor), its tick's list of calls, its save
list (one part, last), its source registrations, the adapter for its
port; the dependency guard's lists; outside the engine, the scenario's
block, the content entry and the screen. Worked example: log collection
(boxes send logs to a collector that keeps them some days, charged per
GB, dropping logs with a notice when full) joins this way.

## 7. What does not fit

A **new reason for an existing decision** opens that decision's owner.
Example: a new reason for a box not to run or serve (an expired
certificate) is added to the system that decides a box's state, because
that is its one job. The rules prefer one known place over a mechanism
that lets any system veto another's decision.

## 8. Open, for the owner

- **A new transition of an owned state** (a new way a box's state
  changes): does it add one row to the owner's table of transitions,
  behind its one guarded route, and nothing else? The design states it
  for today's transitions; no ruling makes it the rule for new ones.
