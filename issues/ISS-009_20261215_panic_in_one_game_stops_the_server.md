# Issue: A panic in one game stops the whole server

**ID:** `ISS-009_20261215_panic_in_one_game_stops_the_server`
**Ref:** `ISS-009`
**Date:** 2026-12-15
**Severity:** Medium
**Status:** Resolved (v0.5.1 chunk 3, 83a9f6fd)
**Component:** `internal/live/driver.go`
**Affects:** `archgm serve` (every game on it, their progress since the last daily checkpoint), the validator's parallel workers, the HTTP handlers
**Seen on:** not seen yet
**Reported by:** found by the v0.5 global review (engine part), checked by the driver

---

## Summary

The engine uses `panic` for broken invariants (116 calls in non-test
code) and nothing recovers: there is no `recover()` in the repository.
Each live game runs in its own goroutine (`go g.loop()`,
`internal/live/driver.go:216`), so a panic in one game ends the server
process, and every game on it loses what it played since its last daily
checkpoint. On the public VPS (ISS-004) any visitor reaching such a
path takes every game down.

---

## Cause

**Confirmed**: no `recover` (`grep -rn 'recover()' internal cmd`
returns nothing outside tests); the goroutine at
`internal/live/driver.go:216`.

**Lead** on a path a valid scenario may reach: the ledger panics on an
int64 overflow of the balance (`internal/ledger/journal.go:53-57`),
which its comment says the ranges of MS §9.1 keep far away; the review
estimates the registry's bounds allow it (10⁷ customers × 100,000 a
month in micro-units). Not reproduced.

### Where this pattern exists today

ISS-008 is one such panic; the validator's workers
(`internal/validate`) and the request handlers (`internal/httpapi`)
have the same exposure.

---

## Spec and intent

- `rule_server_reloads_unfinished_games`, `rule_daily_state_checkpoints`,
  `req_live_play`.
- Verdict: **code bug** (robustness): a game's failure should end that
  game, not the server.

---

## Recommended fix

**Short term:** recover in the live game loop (mark that game failed,
keep its save, log the panic), in each validator worker (a finding, not
a crash) and in the HTTP layer (500 with a stable code).
**Medium term:** turn panics that input can reach (money overflow on
legal bounds) into validation findings or the game's error.
**Test:** a live-driver test with an injected panicking game: the other
games keep running and the server answers.

---

## References

- `internal/live/driver.go:216`, `internal/ledger/journal.go:50-62`
- ISS-004, ISS-008; global review, bug 4 and engine 1

---

## Change log

- **2026-12-15**: filed.
- **2026-12-15**: closed by the commit "v0.5.1 chunk 3: a panic ends its game, not the server; a Boolean in the view" (v0.5.1, wave 1): a game's panic is recovered in its loop (`live.ErrFailed`, no status), a validator run's panic is its `engine_error` finding, and `Server.ServeHTTP` answers `500 internal_error` for a handler's panic.
- **2026-12-22**: status set to Resolved (it said Closed; the index still said Open).
