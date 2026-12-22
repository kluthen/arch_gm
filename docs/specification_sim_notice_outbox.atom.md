---
id: specification_sim_notice_outbox
status: DRAFT
type: SPECIFICATION
version: 0.5
priority: 2
human_name: The notice package: the outbox in emission order
tags: [v0.5.2]
parents:
  - [[rule_notice_kinds]]
dependents: []
layer: ARCHITECTURE
---

# The notice package: the outbox in emission order

## INTENT
The game's notices are held in one outbox, in the order they were emitted, by a package any subsystem can send to and none can reorder, so every client shows the same messages in the same order.

## THE RULE / LOGIC
- Package internal/sim/notice owns the notice outbox, the one piece of state it holds, and the notice's own types: Notice, its kind, its severity and its field pair, the shape entity_notice gives.
- An emission appends a notice with the tick being processed, its kind, its severity, its text and its fields; the outbox keeps emission order and hands out what was emitted since the last hand-out, then empties.
- A subsystem below sim sends to the outbox directly; what it says upward it otherwise returns, and the coordinator sends it. sim keeps the notice types, the kinds' names and every notice kind constant reachable under their present names (aliases and constants declared in sim), so session and the views read them as before.
- sim's notice outbox is its own type, noticeOutbox, which embeds the package's outbox and holds the wording of the seven kinds of notice the coordinator raises (game started, billing, an action started and completed, an objective met and failed, game ended), the tick handed in with each call; the game declares none of that wording. The game holds the outbox in a named field, never embedded, and declares TakeNotices: a caller outside sim takes the notices from the game as before and can emit none through it.
- Nothing in the package knows a kind's wording or fields: the kinds' texts stay with whoever raises them.
- The ownership table lists the outbox's owner as notice, marked done.

## TECHNICAL INTERFACE
internal/sim/notice/notice.go: Kind, Severity (Info, Warning, Critical), Field, Notice and Outbox with Notify, Take, Len and Pending. internal/sim/notices.go: the names session reads (aliases of the package's types and constants for the severities), the kinds' constants, noticeOutbox and the notices' wording on it. Game.TakeNotices stays the caller's hand-out.

## EXPECTATION
- Notices emitted in one tick come out in the order emitted, and a second hand-out is empty.
- session and the views compile and read the same notice kinds, severities and fields as before; the golden notices are unchanged.
- The package imports nothing of the engine above it.
