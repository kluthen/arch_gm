# arch_gm v0.5.2: release notes

v0.5.2 is the engine reorganized: the one type that held the game,
`sim.Game`, goes from 485 methods to 58, its subsystems each owning
their state in their own package. No rule of the game changes, beyond
the bug fixes below. The 58 methods and 25 fields are a ceiling that
only falls, and a temporary lease until v0.8 (D647, D650). The design is
in [design.md](design.md), what happened in the
[wave log](wave-log.md); [architecture.md](../../architecture.md)
describes the code and
[adding a subsystem](../../../docs/adding-a-subsystem.md) how to extend
it.

## Changes

- **Engine version 0.5.2.** v0.5.1 never moved it (D654), so it goes
  from 0.5.0. A game saved by 0.5.0 is replayed in full on load, its
  snapshot not used.
- **Tick cost** (D651): the two cheap fixes, to the queue layer and to
  the judging of objectives.
- **Bugs fixed:**
  - ISS-001: Firefox's page crash under the browser tests, gone with
    Playwright 1.66.0.
  - ISS-013: clients showed an array lost until the boot ended, after an
    image restore on a known site.
  - ISS-014: an array lost to an unreadable sector during a rebuild sent
    no `data_lost`.
  - ISS-016: a disk failure that loses a rebuilding array now halts the
    rebuild and says so at once (D652).
  - ISS-017: a rebuild halts when a disk it copies onto fails (D656).
  - ISS-019: a game with an alert rule on a segment an offer activated
    could not be restored from its snapshot (since v0.3).
- **Toolchain:** Node 26.15.1 (D653), Playwright 1.66.0.

## Measured figures

M1, the mean tick of each bench scenario against v0.5.0's build (limit
5 %), at wave 12's gate, host load 1–5:

| Scenario | Against M0 |
|---|---|
| `first-server` | **+7.9 %** on the plain build; −2.8 % over 8 randomized layouts |
| `v04-reference` | +0.6 % |
| `api-gateway` | +2.5 % |
| `v03-reference` | −0.4 % |
| the caps | +1.0 % |

The randomized layouts are a diagnostic, not M1's method: they suggest
`first-server`'s excess comes from where the code landed in the binary.

## Not run

The owner asked for a short review, then the tag (D657). The review
passed. These items of the
[release gate](build-plan.md#release-gate) were not run, waived:

- M1's re-measure on an idle host;
- M4, the architecture document against the code, statement by
  statement;
- `make whole-game` and `make image-check`;
- G9, the exceptions list, line by line.

## Known open issues

- [ISS-004](../../../issues/ISS-004_20261210_public_server_has_no_access_control.md):
  a server exposed beyond loopback has no access control (dormant until
  deployment reopens).
- [ISS-005](../../../issues/ISS-005_20261210_https_origin_refused_behind_tls.md):
  an https origin is refused behind a TLS proxy (dormant, likewise).
- [ISS-007](../../../issues/ISS-007_20261215_shop_cannot_order_removable_disk_or_nas.md):
  removable disks and NAS enclosures cannot be ordered in the browser
  (v0.7.2).
- [ISS-018](../../../issues/ISS-018_20261222_disk_swapped_mid_rebuild_counts_as_rebuilt.md):
  a disk swapped while a rebuild runs counts as rebuilt; on a mirror,
  swapping the good disk gives a state a snapshot cannot restore.
