# v0.5: data durability — policies, backup and restore

Status: **settled v7** (2026-12-14; v7: §11's shock sized per restore,
D535). Every rule is the owner's ruling
(D433–D435, D438–D440, D445–D452) or a call logged for the owner's
review (D436, D437, D441–D444, D453–D470); no question is open. How it
got here is in the decisions. §16 is ux-writer's input for this part.
v0.5's second part, built on the first
([topology-and-call-trees.md](topology-and-call-trees.md) v7: data
named apart from its box, writes growing it, disk I/O and throughput,
line rates, workloads, object storage, the data-loss events D437).
Feeds the v0.5 master spec.

Grounding: the [roadmap](../docs/roadmap.md) v0.5; research
[data-durability.md](../docs/research/data-durability.md) (its §7
numbers; labels [S] sourced, [D] derived, [A] assumption);
`sre-ha-fundamentals.md` §5, §3.2, §4.1; incidents INC-21 (GitLab
2017), INC-22 (OVHcloud 2021), INC-23 (Atlassian 2022), Salesforce
NA14 2016 (five hours of data not restorable, research §5.3);
`costs-and-hosting.md` §2.2, §2.3, §2.5. The engine as built at v0.4:
`internal/sim/rebuild.go` (the rebuild and the reinstall),
`internal/sim/encode.go` (the save's sections),
`internal/customers/satisfaction.go` (the satisfaction models). Every
figure below says whether it is sourced or a **tuning default** (an
assumption a scenario may change).

## 1. What this part teaches

- What people want is restores; a backup is worth what its restore
  gives back, and how fast.
- An untested backup is a hope (GitLab 2017).
- A copy next to the original dies with it (OVHcloud 2021); a copy an
  attacker can reach dies too (ransomware); a mirror copies the
  mistake (RAID).
- RPO and RTO are outcomes before they are targets.
- **Protection is a policy with a price:** what, when, where, how long,
  for how much money, disk and line (D439). Over-protecting a tier that
  does not need it is waste (P2).

## 2. What a backup holds, by box kind (D438, D441, D455)

Backups apply to every box kind. What a copy holds, and what restoring
it buys:

| Kind | A copy holds | Restoring it |
|---|---|---|
| `database` | its data (`data.<id>`, D407): full, incremental or its change log; and its **image** (`image.<box>`): its installed state without the data | the data back as at the copy's point (writes since are lost); the image brings a lost or encrypted box back up, empty of its data |
| `object_storage` | its data (static files, `data.<id>`), and/or the copies it holds (a second copy of other backups) | the files back; or the held copies available again from elsewhere |
| `server` | its **image** (`image.<box>`): its installed state | a lost or encrypted server back up |

- **The image's size** is `image_gb` on a server or database box
  (default 20 GB, *tuning default*). Object storage has no image: a
  NAS lost with its array is reinstalled as v0.4's site boxes are.
- **A server's image is read and written at its system disk's rate**
  (D456): on a site, its array's `mb_s`; in the cloud, its size's
  `mb_s` (default 125 MB/s, the cloud volume's). A server has no I/O
  queue (topology §9.1): the image's reads and writes are a rate cap,
  not queued, and slow no request. A database's image goes through
  its I/O queue as its data does.
- **Data and its box are separate:** a database whose array is lost
  needs its box back (its image restored, or a reinstall) and then its
  data restored (§5.4).
- **Why the image pays** (D441): v0.4's reinstall takes the box's
  `reinstall_time` (default 4 h, v0.4 MS §8.3). A 20 GB image over a
  1 Gbit/s line transfers in about 160 s; its restore takes the fixed
  start (§5.2, 30 min, 45 min untested) plus that, then the boot as
  after a reinstall: well under 4 h, which is the point.

## 3. The policy (D439, D442)

The policy is the centre of this part. It says **what, when, how
often, where, for how long**, and the game shows **what it costs**
before the player saves it.

```yaml
policies:
  - id: nightly-main
    what: data.main-data       # a data, a box's image (image.<box>), or copies.<policy>
    kind: incremental          # full | incremental | continuous
    full_every: 7d             # incremental: a full copy every 7 days
    every: 1d                  # full, incremental: 1h–7d
    at: "02:00"                # UTC
    where: [backups-1, removable.db-1]   # 1 to 3 targets; the first written, the others copied from it
    retention: 14d             # copies older are deleted, whole chains, locks permitting
    object_lock: 30d           # optional; object storage targets only
    throttle_mb_s: 50          # optional; how fast it reads at the source
    test_every: 7d             # optional; a restore test of the latest copy (§6)
    test_into: db-test-1       # the box the test restores into
    carry_to: home             # optional; a site id; removable targets only (§4.3)
```

### 3.1 The settings

- **What.** A data (`data.<id>`), a box's image (`image.<box>`, a
  server or a database), or the copies another policy made
  (`copies.<policy>`: a second copy elsewhere, the 3-2-1 rule's other
  medium or off-site copy).
- **Kind.** `full` reads and stores everything; `incremental` stores
  what was written since the previous copy, and a restore needs its
  full and every link after it (research §4.1); `continuous` is
  point-in-time recovery (§4.2). An image is always `full`.
- **Method, for a database's data** (D442): `dump` (logical: read at
  100 GB/h, *tuning default* [A]; restored at 15 GB/h single stream,
  research §7.2 [S/D]) or `image` (physical: at the disk's and line's
  rates, both ways). Default `image`. The lesson: a dump is cheap to
  take and slow to restore (research §2.2).
- **When.** `every` and `at`. A run that would start while the
  previous one of the policy still runs is skipped and reported.
- **Where.** One to three targets, written in order (the first from
  the source, the others copied from the first): an object storage box
  (cloud or a NAS), another database box, **the source's own box** (a
  local copy: fast, lost with it), or a site box's removable disks,
  written `removable.<box>` (§4.3).
- **Retention.** How long copies are kept; a chain goes when its last
  link expires; a lock outlives retention.
- **Object lock.** Copies on an object storage target cannot be
  deleted, by retention, an operator or ransomware, before the lock
  expires (D436, D437).
- **Throttle.** The rate the run asks of the source, default the
  source disk's `mb_s`: fast holds the disk at peak, slow lasts
  longer. A dump asks the lower of the throttle and 100 GB/h.
- **Testing** (`test_every`, `test_into`): §6.
- **Carrying** (`carry_to`, a site id): §4.3.

### 3.2 What the player sees when setting it: the estimate (D439)

Saving a policy shows its **estimate** (a figure the game projects,
the lexicon's *estimate*), from what the player can see (the data's
size behind `<box>.disk`, the copies' past sizes, the sizes and line
rates of the boxes involved):

| Line | How it is estimated |
|---|---|
| Space at each target | copies kept under retention × their size (a full: the data's size now; an incremental: the mean of its past runs, or 5% of the data a day until it has some, *tuning default*) |
| Storage money | that space × the target's price per GB-month (cloud object storage); none on owned disks |
| Egress | what leaves the cloud for a site, per run, at the egress price (§12) |
| Disk load at the source | the throttle against the source disk's `mb_s`, and the run's duration |
| Line load | the transfer's rate against the slowest line on the way, and its duration |
| Restore time | the restore's duration from the latest copy (§5.2), as the rates give it now, no other transfer running |
| Worst-case RPO | the interval between copies (`every`), or the segment for `continuous` |

The estimate is a projection; the reports (§7) say what actually
happened. It reveals nothing hidden: no write rate, no copy's
usability, no other transfer's share of a line.

## 4. Runs

### 4.1 A backup run (D453)

A run moves a copy from its source to its first target, then from the
first target to each further one (each a transfer of its own, started
when the one before it completes).

- **At the source:** a workload class (D427) of 1 MB reads in the
  source's I/O queue, plus 2,000 ms of CPU per GB read on a database or
  server (compression, checksums; *tuning default*). A server's image
  is read at its system disk's rate, not queued (D456).
- **On the way:** a **bulk transfer** over the lines between source
  and target (none for a copy on the source's own box).
- **At the target:** a workload class of 1 MB writes in the target's
  I/O queue (object storage, a database); a removable disk writes at
  its `mb_s`, not queued.
- **Space:** a run reserves its expected size at the target when it
  starts (the data's size for a full, the writes since the last copy
  for an incremental, `image_gb` for an image); with less free space
  there it fails "target full". On a database box the reservation and
  the kept copies use the box's capacity, count in `<box>.disk`, and
  can make the database's own writes fail (D461).

**Progress is tick by tick** (D453), not fixed at the start: each
tick, a transfer asks the source and the target for its **asked
rate**, the lowest of the throttle, its **line share** and the
target's `mb_s`; it moves the lower of what the two queues admitted of
it that tick. A backup at peak, competing with the customers' I/O,
takes longer; one at night does not. Its state is the KB still to
move.

- **Line share,** deterministic: a line's rate (`mbps`, topology
  §9.3) is split **equally** among the transfers crossing it that
  tick; a transfer's line share is the **lowest** of its shares on
  every line it crosses, multi-hop alike. A share one transfer cannot
  use is not handed to the others. Transfers are visited in a fixed
  order: by start tick, then policy id, then target order, then the
  transfer's **sequence number** (a counter of transfers created in
  the game, saved), which no two share (D466).
- **Its cost** is one or two classes and a few line entries per
  transfer. The transfers at once are bounded: **policies are capped**
  (target 16, the real figure from `make bench`, a performance limit
  as D421's caps are), each with at most three targets, plus one
  restore or test per box at a time. `make bench` measures that worst
  case against D430's per-tick budget (D466).

A run **fails and says so** when its source or a target does not
serve or cannot be reached, a target is full, or a line on the way is
down: no copy is made at that target, the reservation is freed. A run
**fails silently** under the event `backup_broken` (§8): it reports
success with the size a good copy would have had, keeps that space,
and its copy is unusable.

### 4.2 Continuous: point-in-time recovery (D445)

`kind: continuous` ships the data's writes to the target as they
happen, closing a **segment** every minute (default; with
`archive_timeout = 60 s`, an RPO of about 1–2 minutes, research §4.4
[S/D]). It is one standing transfer whose KB to move grow by the
data's writes each tick and shrink as §4.1 moves them. It needs a full
copy before it (a `full` or `incremental` policy on the same data).
Storage: every write within the retention (research: WAL per day about
5% of the database's size, [A]).

- **The restorable window** runs from the oldest full copy within
  retention to the end of the last segment shipped whole; a broken
  segment (made under `backup_broken`) ends a window at it.
- **When the target is unreachable** (D462): segments pile up at the
  source, on its disk, counted in `<box>.disk`, until they can be
  shipped; a notice when shipping stops and one when it has caught up.
  A long outage can fill the database's disk, as an archive that
  cannot ship does in the trade.

### 4.3 Removable media (D451, D462)

A site box may hold **removable disks** (a part kind, with `mb_s` and
capacity, bought for the box as v0.4's parts are); a policy names them
as a target `removable.<box>`. One copy per disk; the policy rotates
as many disks as were bought. With `carry_to: <site>`, each written
disk is carried to that site by a **courier**, at the site's `travel`
(its time and cost, v0.4 MS §6.2, `contractor` not needed), and is then
**offline**: it survives ransomware and the first site's loss.

To restore from one, the disk is first brought **back to its box's
site** by the courier, at that site's `travel`; then it is read at its
`mb_s` in the box and the copy goes on over the lines as any other
(D435). A disk with no `carry_to` stays in its box and is **online**:
ransomware takes its copy as any other's. Only a carried disk is
offline (D467).

### 4.4 The backup button (D440)

**Backup** runs a policy now, outside its schedule, with all its
settings: before a risky change, or to try a new policy.

## 5. The restore button (D440, D443, D446)

### 5.1 What it restores, and where (D454)

**Restore** takes a copy (or, for `continuous`, a point in time) and
restores it **into the box it came from**: v0.5 has no placement
(v0.8's), and call trees name boxes, so data cannot move to another
box. A restore into **another box** of the same kind, with room for
it, is a **restore test** (§6), never a recovery.

| Mode | What it does | While it runs |
|---|---|---|
| `full` | replaces the whole data (or image) with the copy; what was written since is lost | the box is `restoring`: it serves nothing |
| `partial` | restores only the share an event lost (`data_deleted` with a `share`) | the box serves; the lost share stays lost until the end |
| `point_in_time` | a full restore to a chosen time inside the restorable window: a full copy plus the log after it | `restoring` |

The destination must be up to restore data into it; a box that is
down for a lost array or encryption comes back first by its image or
a reinstall (§5.4). A restore the box cannot take is refused with the
reason, as v0.4's actions are.

### 5.2 Its phases and its time (D443, D453, D462)

1. **Start:** a fixed 30 min (research §7.2 [A] 15–60 min), as an end
   tick.
2. **Fetch** (removable media only): the courier's trip back (§4.3),
   as an end tick.
3. **Copy,** tick by tick as §4.1, from the copy's target into the
   box: its asked rate is also capped at 15 GB/h for a `dump`. From an
   incremental, the whole chain; for a point-in-time restore, the full
   copy from its target and then the log's segments from theirs, one
   after the other.
4. **Replay** (point-in-time only): the log between the copy and the
   chosen time, at 100 MB/s ([A]) asked of the box's I/O, tick by
   tick.

- **An untested copy takes 50% longer** (research §7.2 [A]: surprises,
  missing credentials, version mismatch): the start is 45 min and
  every asked rate is divided by 1.5. A copy proved by a test (§6)
  restores at the nominal pace.
- **A partial restore** moves only its share of the copy's size; the
  start is not scaled.
- **An unusable copy fails the restore at its end,** its whole time
  spent, the data still lost; the player picks another copy.
- Its state: the phase, the phase's end tick or the KB still to move.

### 5.3 Outcomes (D458)

- **Achieved RPO:** for a `full` or `point_in_time` restore, the time
  from the copy's point (or the chosen time) to the restore's start,
  over the whole data; for a `partial` one, the time from the copy's
  point to the loss, over its share. Shown in hours and GB.
- **Achieved RTO:** from the loss to the restore's end.
- Both in a notice, the result and the validator's report; they settle
  the loss for customers (§11) and the tier's objectives (§9).

### 5.4 Bringing a box back (D455)

`restoring` is a box state (D446): the box serves nothing, as any box
down, billed as up; its progress and expected end show.

- **An image restore** (`restore` on an `image.<box>` copy) brings a
  server or database box back whose array is lost or which ransomware
  encrypted. The box is `restoring` while it runs, then boots as after
  v0.4's reinstall, then is up (a database empty of its data, §11).
- **With no usable image,** the same button offers **reinstall** as
  the source: the box's `reinstall_time` (cloud boxes gain the field,
  default 4 h, D441), then the boot. The player's surface stays the two
  buttons (D440).
- **On a site box whose array is lost,** an image restore or a
  reinstall needs no failed member left, as v0.4's reinstall does:
  failed disks are swapped first. v0.4's `rebuild_array` on such a box
  stays as built (its reinstall, its `hwWork`), unchanged, so every
  v0.4 scenario plays as before; the image restore is the faster way.
- **An encrypted box** (ransomware) is `down` until an image restore
  or a reinstall ends; its array is not lost, so v0.4's
  `rebuild_array` does not apply. Its record (encrypted, the work in
  progress) lives in this part's state section, for site and cloud
  boxes alike, never in v0.4's `hwWork`.
- An image restore or a reinstall by the restore button is offered
  only on a server or database box that is down for a lost array or
  encryption.

### 5.5 How it fits the engine's box states (D463)

- **Encrypted means it cannot run.** `runs(i)` (`hardware.go`) is
  false for an encrypted box, site or cloud, checked before its "a box
  with no site always can"; and an encrypted box does not answer. So a
  restart is not offered, a power return does not boot it (`settleBox`),
  and nothing but the end of an image restore or a reinstall clears
  it.
- **Restart and resize are not offered** on an encrypted or
  `restoring` box. One already queued when the box became so fails
  with the reason `encrypted` or `restoring` (new action-failed
  reasons) (D470).
- **`rebuild_array` and the restore button exclude each other** on a
  box: `rebuild_array` is refused while an image restore or a reinstall
  of the restore button runs there, and the restore button refused
  while `OwnWorkInProgress` (`rebuild.go`) is true.
- **A `restoring` box is judged by its power only.** `settleBox` leaves
  a `restoring` box as it is unless it loses its power (its site off,
  or every power supply failed); its array being lost does not stop an
  image restore, which remakes it.
- **What events do to a restore in progress:**
  - **power lost** at the destination: the restore **fails** (a
    notice, the copy untouched), the box back in the state it had
    before the restore; the player starts it again once the power is
    back;
  - **a `region_outage` reaching a cloud destination:** treated as
    power lost, the restore fails (D468). The outage changes the
    box's reach, not its state, so it never overwrites `restoring`;
  - **the destination's array lost** during a data restore: it fails
    likewise; during an image restore, it carries on;
  - **a line down, or the copy's target down or unreachable:** the
    restore **pauses**, moving nothing, and carries on when the way is
    back; the courier's trip, the start and the replay are not paused
    by lines;
  - **a disk failing** without losing the array: it carries on.
- **An image restore's end applies v0.4's `endReinstall` effects** to
  a site box's array: every member in sync, `lost` recomputed. If a
  member failed beyond the array's tolerance meanwhile, the array is
  lost again and the restore fails. Then the encryption is cleared and
  the box boots when it can run, as after a reinstall.
- **While `restoring`,** the box's queues serve the restore's own
  classes at the box's full capacity, and reject everything else:
  every call and every other workload fails there as at a box down.
  So a restore into a `restoring` box progresses; a data restore into
  a `down` box is refused (§5.1).

## 6. Testing (D444, D447)

A restore test is the restore button aimed at another box of the
source's kind, or the policy's `test_every` and `test_into`. It runs as
a restore (§5.2), into that box, which keeps serving its own data;
the test's copy uses its space while it runs and is discarded at the
end; the source is not touched. An image test needs a spare box: it
is `restoring` during the test and comes back as it was. It tells the
player:

- whether the copy is **usable** (until then hidden, §7), and marks it
  proved, or failed;
- its **measured duration**: the RTO the player can expect.

A test or restore that finds an unusable copy **reveals** the
`backup_broken` event that made it (§8). Whether a backup is broken is
the game master's event, never a random draw.

## 7. What the player sees, and what is hidden

**Seen** (the backup tool's own reports, granted by the game, as the
player's actions' progress is):

- each policy, its estimate (§3.2) and its next run;
- each run's report: start, end, size, "succeeded" or "failed" with
  its reason. An incremental run's size shows what was written since
  the last copy: the tool's own report, accepted as such, though it
  hints at the write rate (D462);
- each copy: what, point in time, size, where, locked until, proved,
  failed test or untested;
- each restore's or test's progress and outcome;
- a data's tier targets (§9); `<box>.disk` on data-holding boxes
  (D429); the storage, egress and courier lines on the bill.

**Hidden without monitoring:** whether an untested copy is usable; the
backup's load on the disk (`<box>.io`, v0.6's, D429); the data's write
rate as such; a transfer's share of a line; how far a slow corruption
has spread. A lost share does not shrink the data's size (D462), so a
silent loss does not show on `<box>.disk`. The estimate uses none of
these.

**The player's actions:** the policy editor (`set_policy`: create,
change, delete; re-saving is the fix of §8) and the two buttons,
**backup** and **restore** (D440). Nothing else is new in this part;
v0.4's hardware actions buy disks, removable disks and a NAS.

**The API's details** (D483–D487, calls for the owner's review; the
master spec §21.1, §21.3 and §21.4 state them in full): the estimate
of an unsaved policy is a read-only `POST
/v1/games/{id}/policies/estimate` with `set_policy`'s parameters
(D483); the restore offer lists the box's copies, windows, the modes
that apply, the test boxes and the image or reinstall (D484); the
notice kinds and their fields, and a deleted policy's copies kept to
their retention (D485); an encrypted box's mark (`encrypted`) from the
ransom note, and a run's progress share, both the tool's own (D486);
the refusal codes `policy_exists`, `too_many_policies`, `box_down`,
`no_room`, `restore_running`, `hardware_work` (D487). An overview of
every policy is v0.6's (D482).

## 8. Events

| Event | Effect |
|---|---|
| `data_deleted` | an operator's error: one data lost, whole or a `share`; copies elsewhere untouched; every disk of an array alike (D437) |
| `ransomware` | every data and copy lost, except copies under an object lock and carried removable disks; every server and database box encrypted, down until its image is restored or it is reinstalled (§5.4; D437, D441, D455) |
| `region_outage` | every cloud box stops serving and cannot be reached for a duration, its state unchanged (topology §15); with `data_lost`, their data and copies gone (D437, D468) |
| `backup_broken` (D447, D457) | names a `target`, `data.<id>` or `image.<box>`: every policy on it, including any created while the event is active, makes unusable copies that report success |
| disk failure | v0.4's part failures; a lost array loses the data on it where data is declared (D446; v0.4's D261 unchanged otherwise) |

**`backup_broken`'s states** (D457): **active** from its time;
**revealed** when a test or a restore meets a copy it made (a notice);
**ended** when the player re-saves any policy on its target after it
was revealed (D444: the fix is the policy's, as GitLab's was its
tool's configuration); runs after that are good. Re-saving before the
reveal changes nothing.

**A slow corruption** (`data_deleted` with `noticed: false`, D446)
raises no notice; customers' tickets are its only sign. **Copies taken
after it hold the corruption** (D462): restoring them gives back none
of the lost share; only a copy from before the loss does, so
retention long enough to reach back is what saves it.

Unreachable or full targets are not events: they follow from sites,
lines and capacity. **Rates for the game master's tuning notes**
(research §7.5): an operator deletion about once in 3 years [A];
ransomware reaching the backups about 2% a year for a small SaaS
[A]; a multi-hour outage of a cloud region about 0.3 a year [D].

**How the player learns of a loss:** a notice for `data_deleted` (the
team knows what it ran), `ransomware` (a ransom note) and
`region_outage` (the provider).

## 9. RPO, RTO and service tiers (D450, D458)

A data may carry its tier, `targets: {rpo: 1h, rto: 4h}`, the
business's requirement, shown to the player. The objective kinds
`rpo_met` and `rto_met` (on one data, or by default every data with
targets) judge each loss when it is settled (§11): `rpo_met` fails if
the achieved RPO exceeds the target, `rto_met` if the achieved RTO
does; a loss settled without a restore fails both. Each passes at the
game's end if no settled loss failed it and no loss is still
unsettled. The research's anchors (§7.4): a nightly copy gives an RPO
of 24 h [S]; log archiving 1–2 min [S/D]; a managed database's
point-in-time 5 min [S].

## 10. Replication (D449)

No database replicas in v0.5 (v0.9's, with the standby and the
delayed replica). A RAID mirror is the replica v0.5 has, and it copies
the deletion (§8).

## 11. What customers feel (D448, D458)

- **While restoring,** the box serves nothing (downtime, as any box
  down). **A lost share** fails that share of the calls at the data's
  box (its classes' admitted share × `1 − share`); a database brought
  back empty by its image has lost its whole data until restored.
- **The data lost is a shock,** given once per loss, at the minute the
  loss is **settled**: the end of the restore that covers it, or, with
  no restore, 72 h after the loss (`settle_after`, *tuning default*).
  A restore covers every loss of the data since its copy's point;
  their shares add up, capped at 1, as the share it puts back.
- **At 72 h** (D465): a covering restore already running holds the
  settling until its end: if it succeeds, the loss settles with its
  RPO; if it fails, the loss settles then without a restore. A restore
  started after the loss settled settles nothing more: it puts the
  data back for the calls only, and reports its achieved RPO and RTO.
- **Its size (D535):** a restore gives one shock for the losses it
  settles, `b = min(1, hours_lost / 24 × share)`, with `hours_lost`
  and `share` its achieved RPO's (§5.3): share 1 for a `full` or
  `point_in_time` restore, for a `partial` one the shares of the
  losses it settles, added, capped at 1; losses settled already add
  nothing, and a restore settling no new loss gives no shock (D537).
  Each loss settled without a
  restore gives its own, `b = share`. **A loss with an achieved RPO of
  0** (a point-in-time restore to the loss's very minute) has `b = 0`:
  settled, judged by the tier's objectives, and felt by no one.
- **`b = 0` changes nothing** in any model: no stock move, no worst
  episode, no grievance. With no loss, the field is 0 every minute and
  every v0.3–v0.4 golden replay stays as it is (D465).
- **Who:** every active segment with a journey whose call tree has a
  step at the data's box.
- **Its input to `internal/customers`:** a new field of the minute's
  inputs, the minute's loss `b`, read whether or not the minute has
  traffic, and applied **after** the minute's fades and stock move
  (so it is not faded in the minute it lands). When `b > 0`:
  `asymmetric_stock` sets `S ← S · (1 − b/2)`; `peak_end` does the
  same to its stock, raises its worst episode to `max(P, b)` (not
  scaled by who was there: everyone's data) and adds one grievance.
  Tickets: `n × b × tickets_per_hour`, arriving one ticket delay
  later, no mentions (*tuning default*). Several shocks in one minute
  apply one after the other, in loss order (a restore's at its
  earliest loss).
  Salesforce NA14 (five hours lost) is the shape.

## 12. Money (D452)

- **Cloud object storage:** per GB-month, $0.023 by default (big cloud
  hot tier, [S] research §7.3); a game master may offer a specialist
  at $0.008 ([S], prices rising in 2026) or an infrequent-access tier
  at $0.0125 [S].
- **Egress:** data leaving the cloud for a site, $0.09 per GB after
  100 GB free each calendar month ([S] COST-01), charged as it moves;
  into and within the cloud, free. D452 supersedes the first part's
  "no egress in v0.5" (D436, D459).
- **On a site:** a NAS $300 (2-bay) to $600 (4-bay) without disks, HDD
  about $45 per TB (research §7.3, secondary sources, volatile), as
  v0.4's hardware catalogue models; removable disks as parts; a
  courier's trip at the destination site's `travel` cost.
- **Tests** cost their load and transfer; policies are free.
- Minimum-retention penalties and retrieval fees: not in v0.5.

## 13. Data growth: guidance for the game master

Data grows only by writes (D429): the game master sets the start size
and `writes_kb` so the yearly growth lands near the research's 100 MB
per active user per year (range 12–1,200 MB, [A] research §7.1), index
overhead included.

## 14. Blast radius on the engine and the format (D460, D463, D464)

- **Format 1 additions,** all optional: `policies` (and a starting
  state's existing copies), `image_gb` on servers and databases,
  `reinstall_time` on cloud boxes, `targets` on a data, `settle_after`,
  event kind `backup_broken` (with its `target`) and D437's three,
  objective kinds `rpo_met` and `rto_met`, actions `set_policy`,
  `backup`, `restore`, box state `restoring`, ledger kinds (`storage`,
  `egress`, `courier`), notices, a removable disk part kind.
- **Box state `restoring`** is appended to `registry.BoxState` after
  `resizing`: the save's codes (`boxStateCode`, in declared order) keep
  0–3 for v0.4's states and give it 4. D268's "open strings" holds in
  the format only; in the engine the enum is closed and positional.
- **The durability section of the save** is present when the scenario
  makes `set_policy`, `backup` or `restore` available or unlockable
  (`availability.actions`, unlock effects), or declares policies, an
  explicit `image_gb` on a box, data targets, `settle_after`, object
  storage, or an event of kind `backup_broken`, `data_deleted`,
  `ransomware` or `region_outage` with `data_lost` (a scenario with a
  loss and no backups still has losses to settle and boxes encrypted)
  (D464). A server's or database's default image does not make it
  present, so every v0.1–v0.4 scenario stays without it. Presence is
  read from the scenario alone, as for every optional section
  (`encode.go`); an absent section writes nothing. It holds what an
  identical resume needs:
  - policies, with when each was last saved;
  - copies: target, point, size, chain, lock end, usable (hidden),
    proved or failed;
  - the next transfer sequence number (§4.1);
  - transfers in progress (runs, second-target copies, tests,
    restores): phase, phase end tick or KB still to move, reservation;
  - per data: each unsettled loss (its tick, share, `noticed`), and
    the shares covered by a restore in progress;
  - continuous policies: the KB waiting at the source, the restorable
    window, the broken segment ranges within retention (as tick
    ranges, not one entry per segment);
  - removable disks: where each is, the copy it holds, and the courier
    trips in progress with their arrival tick;
  - each `backup_broken`: active, revealed or ended;
  - the month's free egress used;
  - per box: encrypted, and an image restore or reinstall in progress
    (site and cloud boxes alike; v0.4's `hwWork` untouched).
- **A decode check** after this section, matching v0.4's "up and
  unable to run" (`hardware.go`, checked before this section is read):
  a box decoded `up` while encrypted, or `restoring` with no restore in
  progress, refuses the save (D469).
- **Bit for bit:** a scenario with none of the above computes, saves
  and hashes as before; every v0.1–v0.4 golden replay stays.
  `image_gb` and a cloud box's `reinstall_time` are left out of the
  canonical form at their defaults (as `canonical.go` does for a site
  box's `reinstall_time`); the class index gains in-play classes only
  when one is laid out; v0.4 site boxes encode their `hwWork` as
  today.
- **Performance:** §4.1's cost; copies kept at the minute layer.
- **Validator:** warns of a data with no policy, of a tier no policy
  could meet, of a policy whose estimate exceeds its target's free
  space, of a `carry_to` that is not a site (a defence: stage 3
  refuses such a scenario first, D537).

## 15. Left to later

Database replicas, the standby and the delayed replica (v0.9);
restoring data into another box, with placement (v0.8); alerting on
backups (v0.6); site loss by fire or theft (v0.11, D260); cross-region
copies (v0.12); restore drills as maintenance (v0.10); a provider's
own backup product and its fine print, retrieval fees and minimum
retention (v0.14).

## 16. For ux-writer: what the player sees and does that is new

A self-contained input for the v0.5 design of this part, alongside
the first part's §17
([topology-and-call-trees.md](topology-and-call-trees.md)). It states
behaviour, not screens. Every item is settled (the decisions named);
the owner reviews through component specimens before integration.

### 16.1 The policy editor and its live estimate (D439, D442)

- **Policies are the centre of this part.** The player creates,
  changes and deletes them (`set_policy`); re-saving a policy is also
  how a revealed broken backup is fixed (§8).
- **A policy's settings:** what (a data, a box's image, another
  policy's copies); kind (`full`, `incremental` with `full_every`,
  `continuous`); method for a database's data (`image` or `dump`);
  when (`every`, `at`; none for `continuous`); where (one to three
  targets, in order, a site box's removable disks among them);
  retention; object lock (object storage targets only); throttle;
  testing (`test_every`, `test_into`); carrying (`carry_to`, a site,
  removable targets only).
- **The live estimate,** recomputed as settings change, before saving:
  space at each target (against its free space), storage money per
  month, egress per run, the load on the source disk and the run's
  duration, the line's load and the transfer's duration, the restore
  time from the latest copy, the worst-case RPO. It uses only what the
  player can see (§7) and is labelled an estimate.
- **Targets beside the policy:** the data's tier (`targets: {rpo,
  rto}`) shown next to the estimate's worst-case RPO and restore time,
  so the player sees at once whether the policy meets the tier, and
  what over-protection costs (D450).
- The settings that cannot apply are not offered (a lock on a target
  that is not object storage, `carry_to` without removable media, a
  method on an image).

### 16.2 The two buttons (D440, D454, D455)

- **Backup:** runs a policy now, with all its settings.
- **Restore:** on a copy (or, for `continuous`, a point in time
  within the restorable window), into the box it came from, in one of
  three modes (D446):
  - `full`: everything back as at the copy; what was written since is
    lost; the box is `restoring` and serves nothing;
  - `partial`: only the share an event lost; the box keeps serving;
  - `point_in_time`: a full restore to a chosen time; `restoring`.
- **Restore on a box's image** brings back a box whose array is lost
  or which ransomware encrypted; with no usable image the same button
  offers a **reinstall**, slower. A database comes back empty and needs
  its data restored after.
- **Restore into another box** is a **test** (§6): it proves the copy
  and measures the restore's time, and changes nothing in play.
- **Restoring** is a box state: the box serves nothing, its journeys
  fail; it shows its phase (start, courier, copy, replay), progress and
  expected end, like v0.4's rebuilds and reinstalls. A restore's pace
  changes with the load on the disks and lines it uses.
- **Restart and resize are not offered** on a `restoring` or
  encrypted box; a restart does not undo ransomware (D463, D470).
- **A restore pauses** while a line or the copy's target is down, and
  carries on after; it **fails** if its box loses power or its cloud
  region goes out (D463, D468).
- A restore the box cannot take (down, no room) is refused with its
  reason.

### 16.3 What comes back to the player

- **Run reports:** start, end, size, "succeeded" or "failed" with its
  reason (target full, unreachable, source down). A silently broken
  backup reports "succeeded", with a plausible size.
- **Copies:** what, point in time, size, where, locked until, and
  **proved** (tested good), **failed test**, or **untested**. An
  untested copy restores 50% slower than a proved one.
- **Test results:** usable or not, and the measured restore time.
- **Restore outcomes:** the **achieved RPO** (time and GB lost) and
  the **achieved RTO** (from the loss to service back), or "copy
  unusable" after the whole restore time spent.
- **Continuous policies:** the restorable window (from, to).
- **Carried media** (D451): which removable disk holds which copy and
  which site it is at; a carried disk is offline, one left in its box
  online; restoring from one
  costs the courier's trip back plus the read.

### 16.4 Notices

A run failed (with its reason); a continuous policy stopped shipping,
and caught up; a test found a copy unusable (and so a broken backup);
a restore started, paused, resumed, finished (with achieved RPO and
RTO) or failed; a box encrypted; data lost by an operator's error (`data_deleted`),
ransomware (a ransom note: data and unlocked copies gone, servers and
databases encrypted) or a cloud region's outage. A slow corruption
(`noticed: false`) raises none: customers' tickets are its only sign.

### 16.5 The bill

New ledger lines: storage (cloud object storage, per GB-month, on the
1st), egress (data leaving the cloud for a site, after 100 GB free a
month), courier (carried media's trips). NAS boxes, disks and
removable disks are bought as v0.4's hardware.

### 16.6 Hidden without monitoring

Whether an untested copy is usable; the backup's load on a disk (the
disk's busy share, `<box>.io`, v0.6's); the data's write rate as such;
a transfer's share of a line; how far a slow corruption has spread (a
lost share does not shrink `<box>.disk`). The player sees `<box>.disk`
(space used, copies kept on the box included) as a basic host metric,
and the reports, copies, estimates and notices above, which are the
tool's own. What monitoring reveals of the rest: the
[v0.6 master spec](versions/v0.6/master-spec.md) §5, §10 (D676, D680).
