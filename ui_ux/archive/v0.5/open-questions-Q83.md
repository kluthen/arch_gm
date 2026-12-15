# Open question Q83, as it stood when closed

> **Archived 2026-12-15.** Closed by spec D539, applied by ux D520 (gate G9 of v0.5's build plan); v0.5's milestone archive moved it here from the live register, verbatim. Live summary: [README.md](README.md#where-it-now-lives). Relative links were written from `ui_ux/`.

- **Q83 — for spec-writer: the durability notices as built fall short
  of the design** (found 2026-12-15, wave 6; handoffs aligned to the
  build by ux D519; closed by spec D539, applied by ux D520). (a) `test_finished` is always info and
  `restore_failed` a warning: the design wanted an unusable copy and
  a failed restore critical, so announced, as the moment a broken
  backup is revealed. (b) `restore_started` has no `test` field, so a
  test's start reads as a restore into another box; the row falls
  back to its text. (c) No read gives a restore's expected end: only
  the start notice's, which stops holding after a pause; the design
  meant an estimate that moves (a field on the state's and the
  frame's restore). See
  [screens/game](screens/game/handoff.md#notice-wording) (Durability
  notices) and [Stream to Screen](screens/game/handoff.md#stream-to-screen)
  (Durability re-read: Expected end).
