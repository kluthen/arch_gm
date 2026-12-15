---
id: entity_notice
status: STABLE
tags: [v0.1, architecture, notices]
parents:
  - [[rule_box_changes_unannounced]]
  - [[rule_notice_kinds]]
type: ENTITY
layer: ARCHITECTURE
priority: 2
human_name: A notice and its hand-out
dependents: []
version: 0.4
---

# A notice and its hand-out

## INTENT
The game speaks to the player through notices of one shape, handed to the caller in the order they happened, so every client shows the same messages in the same order.

## THE RULE / LOGIC
- A notice holds: Tick, the tick being processed when it was emitted (game_started has tick 0); Kind, its notice kind's registry name; Severity, one of info, warning, critical; Text, the sentence the player reads, in English; Fields, an ordered list of name and value pairs, each value as text in its canonical form (integers in decimal, money exact with at least two decimals, instants in RFC 3339 UTC).
- Each kind's fields, in order: game_started: briefing. customers_lost: segment, unhappy, other. customers_won: segment, count. billing: revenue, then invoice_payments only when the scenario has day-level cash, then charges, expenses (the last two as what they cost; expenses the recurring expenses, payroll included, and the service fees), balance. action_started: kind, target, then size for a resize, then up_at, the instant the box is due up. action_completed: kind, target. objective_met and objective_failed: index, kind. game_ended: outcome, reason (end, bankrupt or objective_failed:<index>). The hardware kinds (rule_hardware_notice_kinds): arrived_on_site: site. parts_delivered: site, model, model_label, count. part_swapped and part_installed: part, part_label, model, model_label, by, then site or box, the part's place. line_installed: part, part_label, model, model_label, site. rebuild_started: box, ends. rebuild_finished and reinstall_finished: box. rebuild_failed: box, cause. action_failed: kind, target, reason. ticket_opened: ticket, supplier, supplier_kind, supplier_label, part, part_label, status, expected_by. ticket_updated and ticket_resolved: ticket, supplier, supplier_kind, supplier_label, part, part_label, status.
- A kind's severity is fixed (rule_notice_kinds), except game_ended's: critical if the game is lost, info if it is won.
- objective_met is emitted only for an objective met before the end: one met at the end-of-game evaluation is announced by game_ended alone. objective_failed is emitted for every failed objective, the end included.
- Within a tick, notices follow the tick's steps: the queue (billing; action_completed, for the player's completions; action_started, for each player action applied), the minute layer (per segment in scenario order, customers_lost then customers_won), the game checks (objective_met and objective_failed, in file order), then game_ended.
- Nothing that happens to a box unprompted emits a notice: no crash, out-of-memory restart or recovery.
- The notice kinds and each kind's field names above form a closed list in the generated API and stream schemas, which grows only by addition; Text stays the sentence the command line and the agents read, and Fields keeps its list form.
- Hand-out: each notice is appended to the game's outbox as it is emitted; the caller takes them in order (TakeNotices, module_simulation) and journals them. Notices are not game state: they are not encoded and change no hash. The journal, and reading it since a tick, are the session's.

## TECHNICAL INTERFACE
internal/sim/notices.go: Notice{Tick int64; Kind NoticeKind; Severity Severity; Text string; Fields []Field}, Field{Name, Value string}, Severity with Info, Warning and Critical, NoticeKind, a string type, its constants (NoticeGameStarted … NoticeGameEnded), equal to their registry names, and NoticeKinds, a []NoticeKind, their list in the order of the catalogue.

## EXPECTATION
- A seeded run emits each notice kind at its moment with its severity: game_ended critical when lost, info when won.
- A crash, an out-of-memory restart and an auto-recovery emit no notice.
- Notices taken after a run come in emission order, with the same ticks, texts and fields on every run.
- The generated schemas list every notice kind with its field names as a closed list, and every notice of the golden streams validates against it.
