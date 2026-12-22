# Issues

Tracked problems in arch_gm. Filed and kept with the
`issue_management` skill. List them with `issues`.

## Index

| Ref | File | Severity | Status | Summary |
|---|---|---|---|---|
| ISS-019 | [ISS-019_20261222_big_deal_snapshot_refused_in_whole_game_check.md](ISS-019_20261222_big_deal_snapshot_refused_in_whole_game_check.md) | High | In Progress | The whole-game check of big-deal-solution fails on main: its snapshot at tick 2937600 is refused, an alert rule on a segment an offer activated |
| ISS-018 | [ISS-018_20261222_disk_swapped_mid_rebuild_counts_as_rebuilt.md](ISS-018_20261222_disk_swapped_mid_rebuild_counts_as_rebuilt.md) | Medium | Open | A disk swapped in while a rebuild runs is in sync at its scheduled end, however late it came |
| ISS-017 | [ISS-017_20261222_rebuild_finishes_onto_a_failed_disk.md](ISS-017_20261222_rebuild_finishes_onto_a_failed_disk.md) | Medium | Resolved | A rebuild whose replacement disk fails runs on and is announced finished, the array still degraded |
| ISS-016 | removed, resolved in 9a69f02d | Medium | Resolved | A rebuild ran on to its scheduled end after a disk failure lost the array, `rebuild_failed` hours late |
| ISS-015 | removed, resolved in c3fe7ab0 | Low | Resolved | A policy editor test counted two estimate requests once on a loaded host (expected 1), then passed: timing-sensitive |
| ISS-014 | removed, resolved in f5c0a3f7 | Medium | Resolved | A rebuild lost to an unreadable sector marks the array lost without `arrayLostData`: no `data_lost`, unlike a part's failure |
| ISS-013 | removed, resolved in 5d27fb93 | Medium | Resolved | `hardware_rev` does not move when an image restore ends on a site the player knows: clients show the array lost until the boot ends |
| ISS-012 | removed, resolved in fa4e5857 | Medium | Resolved | The snapshot sweep misses three planted decode losses (box backlog, `errE`, I/O backlog); only the older restore tests catch them |
| ISS-011 | removed, resolved in fa4e5857 | Medium | Resolved | The same-tick order test puts no two hardware kinds on one tick: a ticket/delivery rank swap passes every test |
| ISS-010 | removed, resolved in fa4e5857 | Medium | Resolved | `make check-reports` compares the reports' `engine` field, so the release gate's bump to 0.5.1 fails it on every scenario |
| ISS-009 | removed, resolved in e2a43d36 | Medium | Resolved | A panic in one game ends the server process: nothing recovers, and every game loses its progress since its last daily checkpoint |
| ISS-008 | removed, resolved in e2a43d36 | Low | Resolved | The state view's parameter writer has no Boolean case and panics; latent until an objective or offer effect takes a Boolean |
| ISS-007 | [ISS-007_20261215_shop_cannot_order_removable_disk_or_nas.md](ISS-007_20261215_shop_cannot_order_removable_disk_or_nas.md) | Medium | Open | The shop lists five kinds by hand: removable disks and NAS enclosures cannot be ordered in the browser (waits for v0.7.2) |
| ISS-006 | removed, resolved in e2a43d36 | High | Resolved | The player's alerts listing reads observables as the omniscient view holds them, showing readings the player's sensors should hide |
| ISS-005 | [ISS-005_20261210_https_origin_refused_behind_tls.md](ISS-005_20261210_https_origin_refused_behind_tls.md) | Medium | Open | Behind a TLS proxy the browser's https origin is refused; worked around in the Caddy site file (dormant until the owner reopens deployment) |
| ISS-004 | [ISS-004_20261210_public_server_has_no_access_control.md](ISS-004_20261210_public_server_has_no_access_control.md) | High | Open | A server exposed beyond loopback has no access control and no limits: any visitor sees, drives or deletes every game (dormant until the owner reopens deployment) |
| ISS-003 | removed, resolved in 0b990e5 | Low | Resolved | Validator's healthy-run overall Apdex and response time print "none" for multi-segment or journey_mix scenarios |
| ISS-002 | removed, resolved in e573231 | Medium | Resolved | Validator's felt ablation misreads customers lost on a renewal at the game's last tick |
| ISS-001 | removed, resolved in 6ce3a400 | Medium | Resolved | Firefox 159's page crashes when axe and Playwright both read ARIA element references; harness workaround in place |
