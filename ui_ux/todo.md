# UI/UX work: where it stands

Read this first. Then [open-questions.md](open-questions.md).

## Status (2026-12-08)

v0.2's design, prepared under the owner's delegation (no owner dialogue;
every call logged in [decisions.md](decisions.md) for the owner's end
review).

- **Style direction: chosen** (A, Control Room; D1).
- **Tier 1 [strategy.md](strategy.md): written**, scoped to v0.2.
- **Tier 2 [ui_common.css](ui_common.css), [motion.md](motion.md):
  written.** Contrast verified for the default palette and Projection
  mode.
- **Tier 3: written** (four delegated ux-writer runs from D4 to D27),
  then consolidated across units (D28 to D39: top bar fit, summary,
  map key, one source for formats and objective wording). Product gaps
  logged as Q8 to Q17 were answered by the spec (spec D104) and closed
  in D46 to D55; the design now reads them as settled. No question is
  open.
- **Validation by ux-critic: ALIGNED** (round 3, commit 1730e95; rounds
  1 and 2 returned DRIFT, fixed in D40 to D45). Its residual
  non-blocking notes were applied.
- **Re-validation of the Q8 to Q17 closure: paused (owner's request).**
  Five rounds, each DRIFT, each fixed (D56 to D62). Round 5's one
  finding (a Try again pressed while reconnecting) is fixed in D62 but
  not yet re-validated.
- **Not yet: the owner's review.** Every call made in the owner's stead
  is in decisions.md (D2 to D55) and goes to the owner through
  spec-writer's review register. The design is not approved and not
  frozen in `versions/` until the owner says so.

## Next Unit of Work

0. Resume: run ux-critic (skill `ux-validate`) on D62's commit, round
   6, scoped to `flows/connection/handoff.md` and
   `flows/game-end/handoff.md`; repeat until ALIGNED.
1. The owner reviews the judgement calls; reversals land here as new
   decisions.
2. On the owner's approval: freeze the set into `versions/v0.2/`.
3. Before v0.6 / v0.7: the strategy's Growth Ahead section.

## Tier 3 Progress

| Unit | State |
|---|---|
| screens/game, flows/control-speed, flows/leave-and-watch, flows/connection | written, validated |
| screens/box-details, screens/costs, screens/customers-and-cash, flows/act-on-a-box | written, validated |
| screens/alert-rules, screens/glossary, flows/alerts | written, validated |
| screens/home, screens/briefing, screens/result, flows/home-to-game, flows/game-end | written, validated |
