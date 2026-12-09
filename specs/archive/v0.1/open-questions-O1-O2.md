# Open questions — O1 and O2 (v0.1, closed)

> **Archived 2026-12-09.** Both questions were settled during v0.1 (O2 then made moot by spec D74); v0.1 is released. Where each now lives: [README.md](README.md). Relative links were written from `specs/`.

- ~~**O1 (2026-12-07) — personas: who comes first, and in what context.**~~
  **Settled 2026-12-08:** students first, CS teachers second, players
  at large third; no grading (personas.md §1).
  Proposed: U1 the Learner primary, U2 the Teacher-Author and U3 the
  Curious Player secondary; U1 on a laptop, alone or in a class, 30–90
  minutes. Needed settled before v0.2's UI design (ux Q2). For the owner.
- ~~**O2 (2026-12-07) — arm64 in CI: native runner or QEMU.**~~
  **Settled 2026-12-08 (D65):** QEMU on the amd64 runner by default, a
  native runner when the repository variable `ARM64_RUNNER` names one.
  Moot since D74: arm64 is not a supported platform, and nothing runs on
  it.
