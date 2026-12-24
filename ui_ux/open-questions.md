# Open Questions

Only questions that are truly open appear here. IDs are stable; new
numbers come from `doc-ids next ux Q`. Cross-tree references use `spec`
or `ux` prefixes. Closed questions are archived: Q1 to Q5 in
[archive/2026-12-08-style-choice/](archive/2026-12-08-style-choice/README.md),
Q8 to Q17 in
[archive/2026-12-08-spec-answers/](archive/2026-12-08-spec-answers/README.md),
Q19 to Q22 in
[archive/2026-12-08-specimen-review/](archive/2026-12-08-specimen-review/README.md),
Q18 in [archive/v0.2/](archive/v0.2/open-questions-Q18.md), Q26 to
Q45 in [archive/v0.3/](archive/v0.3/open-questions-Q26-Q45.md)
(Q23 to Q25 and Q43 were never issued). The decisions that closed
Q26 to Q45 stay live in [decisions.md](decisions.md).

v0.3 left no question open. v0.4's questions for spec-writer, Q47 to
Q62, are closed (Q49 by D176, the rest by spec D310 to spec D312, ux D179)
and archived in
[archive/2026-12-10-v0.4-spec-answers/](archive/2026-12-10-v0.4-spec-answers/README.md),
as are Q63 to Q65 (spec D313, ux D183), Q66 (spec D349, ux D186) and
Q67 (spec D393, ux D207).

v0.5's first questions, Q68 to Q72, are closed by the owner's rulings
(D474 to D477) and archived in
[archive/2026-12-14-v0.5-more-boxes-review/](archive/2026-12-14-v0.5-more-boxes-review/README.md).
Five numbers after Q72 were reserved and never issued.

v0.5's durability questions, Q78 to Q82, are closed by spec-writer's
and the owner's answers (spec D482 to spec D487, applied by D491) and
archived in
[archive/2026-12-14-v0.5-durability-answers/](archive/2026-12-14-v0.5-durability-answers/README.md).

Q83, closed by spec D539 and applied by D520, is archived in
[archive/v0.5/](archive/v0.5/open-questions-Q83.md).

v0.6's Q87 to Q89 and Q91 to Q95 are closed (D563 to D566, D571) and archived in
[archive/2026-12-23-v0.6-spec-answers/](archive/2026-12-23-v0.6-spec-answers/README.md).

## v0.5's keyboard-only pass (H1)

Three focus points the release gate's keyboard-only pass found
(recorded in
[specs/versions/v0.5/release-notes.md](../specs/versions/v0.5/release-notes.md),
"H1"). They are for the owner's end review of v0.5; each has a
recommended answer, not yet applied. A change made at the root is a
correction to `versions/v0.5/` too, since v0.5 shipped without it.

- **Q84 — the policy editor's prefilled Name is not selected on
  focus** (found 2026-12-15, H1). A new policy opens with focus on
  Name, prefilled "orders-incremental"; a keyboard user's typing
  appends to the prefill instead of replacing it. **Recommended:** a
  prefilled Name that still follows What and Kind has its text
  selected when it takes focus, so typing replaces it and an arrow key
  keeps it; once the player has typed in it, focus leaves the text as
  it is. See
  [screens/backup-policy](screens/backup-policy/handoff.md#focus-and-keyboard)
  (On open) and
  [Components and Content](screens/backup-policy/handoff.md#components-and-content)
  (Name).
- **Q85 — "focus stays in the dialog" means two things** (found
  2026-12-15, H1). The policy editor and the restore dialog say only
  that; built as native modals, Tab past the last control passes
  through the browser's own controls before coming back (the page
  behind stays unreachable), while the resize dialog and the delete
  confirmation cycle. **Recommended:** focus cycles: Tab from the last
  control goes to the first and Shift+Tab from the first to the last,
  in every modal dialog alike, as the resize dialog does and the
  modal-dialog pattern expects; stated once for all dialogs, and each
  dialog's line points to it. See
  [screens/backup-policy](screens/backup-policy/handoff.md#focus-and-keyboard)
  (On open),
  [screens/restore](screens/restore/handoff.md#focus-and-keyboard) and
  [screens/box-details](screens/box-details/handoff.md#focus-and-keyboard)
  (Dialog opens).
- **Q86 — "Back up now" pulls focus back after the player moved on**
  (found 2026-12-15, H1). Accepted, focus moves to the row's policy
  name when the re-read removes the button (about 200 ms later), even
  if the player has tabbed on. **Recommended:** the condition "Refused
  control gone" already uses: the move happens only while focus is
  still on the button; if the player has moved focus elsewhere, it
  stays there. See
  [screens/box-details](screens/box-details/handoff.md#focus-and-keyboard)
  (Back up now; Refused control gone).

## v0.6, observability and alerting

- **Q90 — the figures' short names, units and groups.** All that is left
  of the names other programs will read in v0.6; the others are ruled
  (spec D694, D573). The list comes from chunk 7's description of the
  figures, shown to the owner before it is built. Then check it against
  [Figure Words](screens/observability/handoff.md#figure-words) and
  [Composing the Condition](screens/alert-rules/handoff.md#composing-the-condition).
- **Q98 — is monitoring refused when the cash does not cover it?** (found
  2026-12-24) Spec D694 has it "refused as for a hardware order", but a
  hardware order is never refused for cash: it is booked and the cash
  checks follow, down to bankruptcy (`order_part`; the master spec §7.1
  says "judged as for a hardware order"). **Recommended:** the same here,
  no refusal: "Too little cash" then leaves
  [flows/connection](flows/connection/handoff.md#refusals-in-words)
  (Monitoring not bought). Otherwise the refusal needs a name and §7.1 a
  correction. For the owner, before chunk 13.
