---
id: specification_sim_notice_outbox
status: REVIEW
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
- Nothing in the package knows a kind's wording or fields: the kinds' texts stay with the subsystem that raises them.
- The ownership table lists the outbox's owner as notice, marked done.

## TECHNICAL INTERFACE
internal/sim/notice/notice.go: Kind, Severity (Info, Warning, Critical), Field, Notice and Outbox with Notify, Take, Len and Pending. internal/sim/notices.go keeps the names session reads (aliases of the package's types and constants for the severities, noticeOutbox for the outbox), the kinds' constants and the notices' wording. Game.TakeNotices stays the caller's hand-out.

## EXPECTATION
- Notices emitted in one tick come out in the order emitted, and a second hand-out is empty.
- session and the views compile and read the same notice kinds, severities and fields as before; the golden notices are unchanged.
- The package imports nothing of the engine above it.
