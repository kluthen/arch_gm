# UI/UX work: where it stands

Read this first. Then [open-questions.md](open-questions.md).

## Status (2026-12-07)

- **Style exploration: done, awaiting the owner's choice.** Three
  directions with mockups and notes in [explorations/](explorations/README.md),
  all drawing [the same scene](explorations/reference-scene.md). The
  choice is open question Q1.
- **Tier 1 (`strategy.md`): not started.** Blocked on Q1 and, for
  problem alignment, on a personas document (Q2).
- **Tier 2 (`ui_common.css`, `motion.md`): not started.** Blocked on Q1.
  The chosen direction's draft tokens (in its mockup's `:root` and notes)
  are the starting point, not the design system.
- **Tier 3 (flows, screens): not started.** The first flow is v0.1's
  game screen (map, gauges, cost panel, speed control), per
  docs/roadmap.md.
- **No `decisions.md` yet.** Nothing is decided; create it with the
  first ruling (Q1).

## Next Unit of Work

1. The owner answers Q1 (and, if possible, which audience comes first).
2. Write `strategy.md` and the first `ui_common.css` with the owner, in
   direct dialogue, scoped to v0.1 to v0.2 and with v0.8's density rules
   noted (for Service Lines: the corridor line limit and segment focus).
3. Then the v0.1 game screen as the first flow and screen.

## Not Yet Covered by the Explorations

- Selecting a box and its actions panel (C3: actions start from a click
  on a box or a line).
- The scenario start and end screens, and the end-of-scenario summary
  (v1.0).
- Editing the architecture (adding, removing, connecting boxes).
- Observer and replay views (after v1.0).
