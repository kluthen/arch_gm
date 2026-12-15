# Decisions log — D415 to D481 (v0.5's preparation, ruled or confirmed by the owner)

> **Archived 2026-12-15.** v0.5 is built (six waves merged into `main`, 08a8184), its release gate passed and merged (51d5012). These entries are closed: D415, D416, D419–D429, D433–D435, D438–D440, D445–D452, D472–D475, D477–D481 are the owner's rulings or direction, D430–D432, D436, D437, D441–D444, D453–D471 and D476 calls the owner confirmed (D472; D476 superseded by D480), D417 and D418 the lexicon's terms, spec-writer's by the lexicon rule. Each is stated as fact in a live document, or is history. Where each now lives: [README.md](README.md). Relative links were written from `specs/`. "MS v0.5" is the [v0.5 master spec](../../versions/v0.5/master-spec.md).

- **D415 (2026-12-12): D202's deferral revised: more boxes move into
  v0.5,** on the hardware layer only, as its own part of v0.5 and the
  first built (backups to "another box" need it): any map of boxes and
  lines, journeys as call trees. v0.8 keeps the software side (modules,
  placement, splitting the app, the network hop's delay per D412,
  message queues) and loses the plain topology widening; its partial
  failure narrows to a module's failure. v0.9 keeps load balancers and
  instances. Owner's ruling. Now in: [roadmap](../docs/roadmap.md) v0.5,
  v0.8; [topology-and-call-trees.md](topology-and-call-trees.md);
  [extension-points.md](extension-points.md) v0.5, v0.8, v0.9 rows.
- **D416 (2026-12-12): box naming (`api-gateway-1`, `db-auth-1`) is
  guidance for the game master, not a rule** the engine or the
  validator enforces; the `-1` suffix anticipates v0.9's instances.
  Owner's ruling. Lands in the `scenario-writing` skill at v0.5's
  build. Now in: [topology-and-call-trees.md](topology-and-call-trees.md) §3.
- **D417 (2026-12-12): v0.5's map terms** in the lexicon: *API
  gateway*, *topology*, *call tree*, *single point of failure*; the
  owner's "service A" is a `server` box at v0.5, a module from v0.8.
  Spec-writer's, by the lexicon rule. Now in:
  [lexicon](../docs/lexicon.md).
- **D418 (2026-12-14): more boxes' draft v2 terms** in the lexicon:
  *critical user journey*, *criticality*, *hard* and *soft
  dependency*, *circular dependency*, *start-up order*, *internal
  traffic*, *per-customer workload*, *traffic source*, *lane*,
  *prerequisite journey*, *blocked request*, *webhook / inbound
  integration*; the owner's "call scenario" is a *journey*, the
  "grumble" journey a *non-critical journey*; *scheduled job*, *batch
  job*, *workload* and *third party* reworded for v0.5's proposals
  (O58–O62). Spec-writer's, by the lexicon rule. Now in:
  [lexicon](../docs/lexicon.md); [topology-and-call-trees.md](topology-and-call-trees.md).
- **D419 (2026-12-14): a box used twice is its load twice.** In
  A → B → A → C both of A's appearances count on A: CPU, queue and
  memory, and A's host metrics show the sum. The back-edge lag stays
  proposed (O60). Owner's ruling. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §5.2.
- **D420 (2026-12-14): without monitoring a lane shows existence
  only:** its source, name and route; no latency, volume, priority or
  criticality, so `requires` and `weight` are hidden. Spec-writer's
  reading: a workload's driver and schedule hidden too, labels shown.
  Which sensor reveals what is v0.6's (O64). Owner's ruling. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §9.1.
- **D421 (2026-12-14): the caps are performance limits, not design
  limits,** measured by `make bench` against the per-tick budget; the
  lane view scales by aggregation, with no lane ceiling in the spec.
  The targets themselves stay proposed (O56). Owner's ruling. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §3, §9.4, §9.5.
- **D422 (2026-12-14): a box's resources come from its kind, a call's
  costs from its step.** The component kind (a registry) declares the
  resources a box has and their capacities; each journey or workload
  step carries its cost per call on each of them, as `cpu_ms` does, so
  an infrequent journey can be a heavy hitter. Reopens draft v3's "no
  I/O resource"; the details stay proposed (O63). Owner's direction.
  Now in: [topology-and-call-trees.md](topology-and-call-trees.md) §10.2.
- **D423 (2026-12-14): O56 ruled: how a call tree is written and its
  rules,** as spec-writer recommended: flat `steps` with `id` and
  `from`; children in sequence; a box more than once; calls along
  lines usable either way; unused boxes and lines warned of; the cap
  targets. Closes O56. Owner's ruling. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §3, §4.
- **D424 (2026-12-14): O58 ruled: prerequisite journeys.** `requires`,
  no criticality class; blocked requests out of the flow and counted
  failed; the gate's previous tick; no sessions; soft dependencies to
  v0.8. Closes O58. Owner's ruling. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §7.
- **D425 (2026-12-14): O59 ruled: the lane data** in the omniscient
  view and stream, keyed by source, journey, step and line, and the
  v0.5 reference scenario's budget. Closes O59. Owner's ruling. Now
  in: [topology-and-call-trees.md](topology-and-call-trees.md) §10.2, §12.
- **D426 (2026-12-14): O60 ruled: circular dependencies allowed,** a
  back edge read from the previous tick, the validator warning of
  each; start-up order to v0.10. Closes O60. Owner's ruling. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §5;
  [roadmap](../docs/roadmap.md) v0.10.
- **D427 (2026-12-14): O61 ruled: internal traffic as workloads,**
  drivers `scheduled`, `per_active_customer`, `steady`; no player
  action on the game master's workloads; modules and `fed_by` v0.8's.
  Closes O61. Owner's ruling. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §8.
- **D428 (2026-12-14): O62 ruled: third parties' inbound traffic,**
  lost events counted, no retry, no business effect at v0.5; inbound
  integrations under v0.14. Closes O62. Owner's ruling. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §3, §8;
  [roadmap](../docs/roadmap.md) v0.14.
- **D429 (2026-12-14): O63 ruled: how traffic loads a box's
  resources,** spec-writer's six recommendations: per-step `mem_mb`
  and `io_ops`; an I/O queue after the CPU's; IOPS from sizes and disk
  models; a rebuild lending half its I/O; `<box>.io` v0.6's; the
  heavy-hitter warning; with data growth, disk full failing writes,
  line rates for bulk transfers and `<box>.disk`. Closes O63. Owner's
  ruling. Now in: [topology-and-call-trees.md](topology-and-call-trees.md) §9, §10.1.
- **D430 (2026-12-14): a per-box class index, the cap scenario's
  honest cost, and quality.md §4 read for it.** `layoutFlow` indexes
  each box's classes in journey-then-step order (bit for bit), as
  `eachClass`'s full scans would cost ~1M visits a tick at the caps;
  the estimate at the caps is 100–150 µs, so caps come down until the
  budget holds; the x10,000 row applies within 95 µs a tick, and the
  macro-step's trigger is read on the reference scenarios only, the
  macro-step unbuilt in v0.5. Rejected: building the macro-step now
  (a large change for scenarios that rarely sit quiet). From the
  independent review of draft v4. Call for the owner's review. Now
  in: [topology-and-call-trees.md](topology-and-call-trees.md) §4.4,
  §12; [quality.md](quality.md) §4, §7.
- **D431 (2026-12-14): a throughput limit beside IOPS.** An I/O
  operation costs `max(1/IOPS, io_kb/MBps)`, a step's `io_kb`
  defaulting to 16; sizes and disk models gain `mb_s` (cloud default
  125). Without it, 1 MB reads at 3,000 IOPS model ~3 GB/s and the
  backup-at-peak lesson barely shows. From the review. Call for the
  owner's review. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §9.2, §9.3.
- **D432 (2026-12-14): the review's precision fixes:** rejection and
  `p_admit` per call class; reachability per call; the boxes' order
  covering workloads; workloads created in play add no call edge; a
  back edge from a caller now down; data named `data` plus an id
  (D407); where trees start; v0.4's rebuild duration unchanged; the
  new state sections; disk usage capped at 1 and a resize below the
  data refused; switch models' `mbps` for lines within a site; a
  backup's duration the longer of read and transfer. Off-site targets
  left as O65. Call for the owner's review. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §3–§5, §9,
  §11, §15.
- **D433 (2026-12-14): O65 ruled: object storage is a new box kind in
  v0.5, doing both jobs:** it holds backups and serves journeys (a
  static-file step). Owner's ruling. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §9.5.
- **D434 (2026-12-14): O65 ruled: what makes an off-site copy pay
  off:** mainly data lost to an operator's error or ransomware-style
  deletion, more rarely a cloud region lost; site loss stays v0.11's
  (D260). Owner's ruling. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §15.
- **D435 (2026-12-14): O65 ruled: a physical-media restore costs the
  site's travel time plus the disk's read rate,** nothing more in
  v0.5. With D433 and D434. Closes O65. Owner's ruling. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §15.
- **D436 (2026-12-14): object storage's details.** No CPU or memory:
  only an I/O queue plus a fixed first-byte latency per call
  (`latency_ms`); steps there take `io_ops`, `io_kb`, `writes_kb`,
  `cpu_ms` refused; cloud defaults 5,500 IOPS, 1,000 MB/s, 20 ms,
  unbounded capacity, billed per GB-month (0.023) on the month's mean
  stored size, no request fees or egress in v0.5; a NAS on a site is
  owned hardware with an array; a leaf, and a journey may start at it
  (static files); the box named by its id, what it holds by each
  data's id (D407); an `object_lock` retention. Rejected: a CPU queue
  (nothing worth modelling). Call for the owner's review. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §3, §9.5.
- **D437 (2026-12-14): the data-loss events:** `data_deleted` (one
  data, copies untouched), `ransomware` (every data and copy except
  those under an object lock and media carried off), `region_outage`
  (every cloud box down, optionally its data lost). A lost data leaves
  its database serving empty until a restore. Restores, RTO and RPO
  stay the durability part's. Call for the owner's review. Now in:
  [topology-and-call-trees.md](topology-and-call-trees.md) §15.
- **D438 (2026-12-14): backups apply to every box kind,** databases,
  object storage and servers, not only databases. Owner's ruling. Now
  in: [data-durability.md](data-durability.md) §2.
- **D439 (2026-12-14): the policy is the centre of the game:** what,
  when, how often, where, retention, and its cost in money, disk and
  line, shown to the player when setting it; kinds, PITR, locks,
  carried media and testing as policy settings. Closes O67. Owner's
  ruling. Now in: [data-durability.md](data-durability.md) §3.
- **D440 (2026-12-14): the player's surface is policies and two
  buttons, backup and restore.** Closes O75. Owner's ruling. Now in:
  [data-durability.md](data-durability.md) §4.4, §5, §7.
- **D441 (2026-12-14): a server's copy is its image** (`image_gb`,
  default 20 GB); restoring it replaces v0.4's `reinstall_time` after
  a lost array or ransomware; cloud boxes gain `reinstall_time` for
  ransomware; without an image v0.4's rules stand unchanged. Object
  storage backs up its data or the copies it holds. Call for the
  owner's review. Now in: [data-durability.md](data-durability.md) §2.
- **D442 (2026-12-14): the policy's shape:** `what` (a data, an image,
  another policy's copies), `kind`, `every`/`at`, one to three
  targets (the first written, the others copied from it), retention,
  lock, throttle, test and carry settings; a `dump` or `image` method
  for a database; the estimate's lines. Call for the owner's review.
  Now in: [data-durability.md](data-durability.md) §3.
- **D443 (2026-12-14): the research's numbers replace draft v1's
  defaults:** restore start 30 min, log replay 100 MB/s, a one-minute
  log segment, an untested copy 50% slower, a dump read at 100 GB/h
  and restored at 15 GB/h, egress after 100 GB free, NAS and HDD
  prices; [A] figures stay tuning defaults. Call for the owner's
  review. Now in: [data-durability.md](data-durability.md) §3–§5, §12.
- **D444 (2026-12-14): the other actions folded into D440's surface:**
  a test is a restore into another box or a policy setting; carrying
  media a policy setting; repairing a broken backup is re-saving its
  policy; removing a policy is editing it. Call for the owner's
  review. Now in: [data-durability.md](data-durability.md) §4.3, §6, §7.
- **D445 (2026-12-14): continuous backup is `kind: continuous`,** a
  steady stream of the data's writes in one-minute segments, needing a
  full copy before it; it gives point-in-time recovery. Closes O68.
  Owner's ruling. Now in: [data-durability.md](data-durability.md) §4.2.
- **D446 (2026-12-14): the restore button:** modes `full`, `partial`,
  `point_in_time`, into the source or another box of its kind; its
  duration; an unusable copy fails at the end; the `restoring` state;
  achieved RPO and RTO; a lost array loses its data; `noticed: false`.
  Closes O69. Owner's ruling. Now in:
  [data-durability.md](data-durability.md) §5, §8.
- **D447 (2026-12-14): a test is a restore into another box;**
  `backup_broken` is the game master's event, revealed by a test or a
  restore, fixed by re-saving the policy; no random draw. Closes O70.
  Owner's ruling. Now in: [data-durability.md](data-durability.md) §6, §8.
- **D448 (2026-12-14): a data loss is a shock** `b = min(1, hours_lost
  / 24 × share)` to the worst episode, one grievance and tickets; a
  lost share fails that share of the calls. Closes O71. Owner's
  ruling. Now in: [data-durability.md](data-durability.md) §11.
- **D449 (2026-12-14): no database replicas in v0.5;** RAID is the
  mirror that copies the deletion. Closes O72. Owner's ruling. Now in:
  [data-durability.md](data-durability.md) §10.
- **D450 (2026-12-14): a data's tier is `targets: {rpo, rto}`,**
  judged by objective kinds `rpo_met` and `rto_met`. Closes O73.
  Owner's ruling. Now in: [data-durability.md](data-durability.md) §9.
- **D451 (2026-12-14): a removable disk may be a target,** carried
  offline to another site by courier with `carry_to`. Closes O74.
  Owner's ruling. Now in: [data-durability.md](data-durability.md) §4.3.
- **D452 (2026-12-14): the money of backups:** object storage per
  GB-month, egress after 100 GB free, NAS and disks as hardware, a
  courier for carried media; no retrieval fees or minimum retention.
  Closes O76. Owner's ruling. Now in:
  [data-durability.md](data-durability.md) §12.
- **D453 (2026-12-14): a transfer progresses tick by tick:** each tick
  it asks the lowest of the throttle, its line share and the target's
  rate, and moves what the source's and target's queues admit; a
  line's rate splits equally among the transfers on it, a transfer
  taking its lowest share over every line, unused shares not handed
  on; saved as KB still to move. Teaches "a backup at peak takes
  longer"; a few classes per transfer fit D430's budget. Supersedes
  D432's "longer of read and transfer". Call for the owner's review.
  Now in: [data-durability.md](data-durability.md) §4.1, §5.2.
- **D454 (2026-12-14): a restore goes into the box the copy came
  from;** into another box it is a test only. v0.5 has no placement
  and call trees name boxes; data rebinding waits for v0.8. Call for
  the owner's review. Now in: [data-durability.md](data-durability.md) §5.1.
- **D455 (2026-12-14): bringing a box back is the restore button:** an
  image restore (`restoring`, then the boot) or, with no usable image,
  a reinstall; failed disks swapped first on a lost array; v0.4's
  `rebuild_array` unchanged; an encrypted box `down`, its record in
  the durability section for site and cloud boxes; a database box has
  an image too, coming back empty of its data. Call for the owner's
  review. Now in: [data-durability.md](data-durability.md) §2, §5.4, §8.
- **D456 (2026-12-14): a server's image moves at its system disk's
  `mb_s`** (the site array's, or the cloud size's, default 125),
  unqueued: a server has no I/O queue. Call for the owner's review.
  Now in: [data-durability.md](data-durability.md) §2;
  [topology-and-call-trees.md](topology-and-call-trees.md) §4.4, §9.1.
- **D457 (2026-12-14): `backup_broken` names a `target`** (`data.<id>`
  or `image.<box>`): every policy on it, created before or during the
  event; states active, revealed, ended; it ends when a policy on the
  target is re-saved after the reveal. Policies are created in play,
  so a policy id cannot be named. Call for the owner's review. Now in:
  [data-durability.md](data-durability.md) §8.
- **D458 (2026-12-14): a data loss is settled** at the end of the
  restore covering it, or 72 h after it (`settle_after`) with
  `b = share`; achieved RPO from the copy's point to the restore's
  start (partial: to the loss); the shock a new minute input to every
  segment reaching the data's box, applied in loss order; `rpo_met`
  and `rto_met` judged at settling, an unsettled loss failing them at
  the end. Call for the owner's review. Now in:
  [data-durability.md](data-durability.md) §5.3, §9, §11.
- **D459 (2026-12-14): D452's egress supersedes D436's "no egress in
  v0.5";** the first part's text corrected. Call for the owner's
  review. Now in: [topology-and-call-trees.md](topology-and-call-trees.md)
  §9.5, §17.2; [data-durability.md](data-durability.md) §12.
- **D460 (2026-12-14): the durability save section** is present when
  the scenario makes its actions available or unlockable, or declares
  policies, images, targets, object storage or `backup_broken`; it
  holds every item of §14 an identical resume needs. `restoring` is
  box state code 4, after `resizing`; defaults stay out of the
  canonical form. Call for the owner's review. Now in:
  [data-durability.md](data-durability.md) §14.
- **D461 (2026-12-14): copies on a database box use its capacity,**
  count in `<box>.disk` and can make its writes fail; a run reserves
  its size at the start. Call for the owner's review. Now in:
  [data-durability.md](data-durability.md) §4.1.
- **D462 (2026-12-14): the review's precision fixes:** an untested
  copy scales the start too, a partial restore does not; a dump asks
  the lower of throttle and 100 GB/h; PITR reads full then log in
  turn; an unreachable continuous target piles segments on the source
  disk; a lost share does not shrink the data; incremental sizes are
  the tool's report; a broken copy has a good copy's size; copies
  after a slow corruption hold it; carried media named
  `removable.<box>`, couriered at `travel`, fetched back to the box's
  site. Call for the owner's review. Now in:
  [data-durability.md](data-durability.md) §3, §4, §5.2, §7, §8.
- **D463 (2026-12-14): encryption and `restoring` in the engine's box
  states:** an encrypted box cannot run (`runs` false, site or cloud)
  nor answer, so a restart or a power return leaves it down; restart
  and resize refused while encrypted or `restoring`; `rebuild_array`
  and the restore button exclude each other; a `restoring` box is
  judged by its power only; a restore fails on power lost, pauses on a
  line or target down; an image restore ends with `endReinstall`'s
  array effects; a `restoring` box serves its restore's classes at
  full capacity and rejects the rest. Call for the owner's review. Now
  in: [data-durability.md](data-durability.md) §5.4, §5.5.
- **D464 (2026-12-14): the durability section's presence** also
  follows D437's loss events, an explicit `image_gb` (never the
  default image) and `settle_after`. Call for the owner's review. Now
  in: [data-durability.md](data-durability.md) §14.
- **D465 (2026-12-14): the shock's edges:** `b = 0` changes nothing,
  so no grievance without a loss; the shock lands after the minute's
  fades and stock move; an RPO of 0 settles with `b = 0`; a covering
  restore running at 72 h holds the settling until it ends. Call for
  the owner's review. Now in: [data-durability.md](data-durability.md) §11.
- **D466 (2026-12-14): a transfer sequence number** breaks the last
  tie in the visiting order; policies are capped (target 16, measured
  by `make bench`, a performance limit as D421's), one restore or test
  per box at a time. Call for the owner's review. Now in:
  [data-durability.md](data-durability.md) §4.1.
- **D467 (2026-12-14): a removable disk left in its box is online:**
  ransomware takes it; only a carried disk is offline. Call for the
  owner's review. Now in: [data-durability.md](data-durability.md)
  §4.3, §8.
- **D468 (2026-12-14): a `region_outage` changes a cloud box's reach,
  not its state;** a restore into a box it reaches fails, as on power
  lost, and the box keeps the state it had before the restore. Call
  for the owner's review. Now in: [data-durability.md](data-durability.md)
  §5.5, §8.
- **D469 (2026-12-14): a decode check after the durability section:**
  a box `up` while encrypted, or `restoring` with no restore, refuses
  the save, as v0.4's "up and unable to run" does before it. Call for
  the owner's review. Now in: [data-durability.md](data-durability.md) §14.
- **D470 (2026-12-14): restart and resize are not offered** on an
  encrypted or `restoring` box; the failure reasons are for one
  already queued. Call for the owner's review. Now in:
  [data-durability.md](data-durability.md) §5.5, §16.2.
- **D471 (2026-12-14): the v0.5 master spec drafted,** consolidating
  the two settled parts; its fill-ins at consolidation: the omniscient
  view's per-data lost share and copies' usability, per-transfer rates
  and line shares, the box cause `encrypted`; the validator's refusals
  spelled out from the call tree's rules; the reference scenario with
  data, a policy and a data-loss event. Every call awaiting review is
  listed in its §30. Call for the owner's review. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md),
  [versions/v0.5/review.md](versions/v0.5/review.md).
- **D472 (2026-12-14): the owner confirms every call of the v0.5
  master spec's review,** its §30 items 1–26: D430–D432, D436, D437,
  D441–D444, D453–D471, accepted as written. Owner's ruling. Now in:
  [versions/v0.5/review.md](versions/v0.5/review.md) (the record),
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §30.
- **D473 (2026-12-14): ux-writer's more-boxes design calls accepted**
  (ux D216–D230, the owner's ruling). Spec-relevant: the map's columns
  are call depth (ux D217); lanes take three hues, the rest "Other
  customers", and internal and third-party traffic are told apart by
  pattern in a neutral ink (ux D223), replacing "each kind in its own
  colours"; a box's data named in the Box tab (ux D225); a backups
  place on every box kind (ux D226). Owner's ruling. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21,
  §25; [topology-and-call-trees.md](topology-and-call-trees.md) §10.3,
  §17.1.
- **D474 (2026-12-14): the player view lists each data a box holds by
  name;** a data's size stays the omniscient view's, the DISK gauge
  giving the share. Closes ux Q68. Owner's ruling. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.1.
- **D475 (2026-12-14): the resize offer shows the box's current usage
  beside each size and marks the sizes that cannot hold it;** a size
  smaller than the data stays refused, with code `disk_too_small` on
  path `size` as the backstop. Closes ux Q69. Owner's ruling. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.3.
- **D476 (2026-12-14): "current load" covers CPU, memory and disk,**
  each from the basic host metric the player already sees (its last
  minute), never from a hidden figure; CPU and memory annotate and
  allow, disk annotates and refuses; a metric showing "no data"
  annotates nothing. The owner's words name load, and CPU and memory
  are the loads a smaller size fails first. Call for the owner's
  review. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.3.
- **D477 (2026-12-14): the costs block shows a month-to-date estimate
  of cloud object storage's charge before the 1st.** Closes ux Q70.
  Owner's ruling. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.1.
- **D478 (2026-12-14): no player choice of lane colours in v0.5;**
  showing a route is enough. Closes ux Q71. Owner's ruling. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §25.
- **D479 (2026-12-14): the omniscient view in the UI is not in v0.5;**
  O12 stays unscheduled, ux D229's readings designed but unbuilt.
  Closes ux Q72. Owner's ruling. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §25,
  §31.
- **D480 (2026-12-14): "current load" in the resize offer means disk
  only:** the offer shows the box's current disk usage and marks the
  sizes whose disk cannot hold it; CPU and memory are not annotated.
  Supersedes D476 (a call that also covered CPU and memory). Owner's
  ruling. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.3.
- **D481 (2026-12-14): the v0.5 build plan v1 approved** ("ok
  approved"): 23 chunks in six waves, gates G1–G7; G1 passed. Owner's
  ruling. Now in: [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md).
