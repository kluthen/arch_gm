# Open question Q67, as it stood when closed

> **Archived 2026-12-11.** Raised by the build in wave 5 (chunk 22b); answered by spec D393 (master spec v0.4 §12.3 item 20, §15.1: the objective carries the push's segment); ux D207 records it. Relative mentions were written from `ui_ux/`.

## Q67 — a marketing push has no name the player can read

For spec-writer. The player view names a marketing push only by its
id (the objective's `push` parameter); no label, and nothing links it
to its segment, so a launch's objective shows the raw id in `.data`
("Lose at most 10 of `launch`'s prospects to poor service"), as the
action labels leaked ids (ux D198). A push `label` in the scenario, or
the push's segment on the objective, would let the words read as the
notices do ("the marketing push for Bakeries"). Not blocking: the id
works. See screens/briefing/handoff.md, Objective Wording: Push
prospects lost; ux D205.
