# Tuning notes: data and backups

How much data a scenario holds, how fast it grows, what loses it and what
the player's copies cost. One of the tuning notes: `tuning.md` is their
index. The figures are `example-v05.yaml`'s; the formulas are master spec
v0.5's (sections 11, 13 to 20). Every figure is an estimate to aim with:
the validation report and the author path give the real ones.

## Naming boxes

A box's id is the trade's name for it plus its number: `api-gateway-1`,
`service-a-1`, `db-main-1`, `db-auth-1`, `backups-1`. The number leaves
room for a second box of a kind. This is guidance only: the engine reads
no meaning in an id (ids are lowercase letters, digits and dashes, and
share one namespace with sites, parts and segments). The `label` is what
the player reads; make it a plain name ("Main database"), the id the
trade's.

## Data growth

A database declares its data, `data: {id, label, gb, targets}`: the size
at the start, named `data.<id>` everywhere. It grows by the `writes_kb`
of each admitted call on the box's steps, summed per minute (1 GB =
1,048,576 KB).

- **Aim for about 100 MB per active user per year**, index overhead
  included (the range a real service meets is 12 to 1,200 MB; below it
  nothing is worth backing up, above it a small disk is full within
  the game). Set the start size from the business's age and `writes_kb`
  from the arithmetic below, never the reverse.
- **The arithmetic.** A user's calls a year at a step =
  `requests_per_customer_per_second × the segment's active seconds in a
  year` (a business-hours table of 8.3 h on weekdays and 7.5 h weekends
  gives about 3.2 million seconds an active year; a 24/7 service 31.5
  million). `writes_kb = 102,400 KB ÷ calls a year`. The example's cafes:
  0.3 request/s × 11.4 million active seconds = 3.4 million calls a user
  a year, so `writes_kb: 0.03`. It reads as an average over all calls:
  most calls read, a few write a kilobyte or more.
- **Or write the rare writing call itself:** a journey `issue-invoice`
  at 0.002 request/s with `writes_kb: 16` is the same growth with a
  figure a reader can recognise. Prefer it when the lesson is the write
  path.
- **The disk must outlive the game.** `size's disk_gb` holds the data
  plus the copies kept on the same box. A disk full at the minute's end
  rejects every write class at the box until room comes back: use it
  on purpose (a lesson about capacity), not by accident. The validator's
  `estimate_over_free_space` and the report's disk figures say which.
- **A backup's read is a workload:** it holds the disk. At 250 MB/s,
  reading 50 GB takes about 3.4 minutes of full I/O (the size's
  `mb_s`), and every query's I/O waits behind it; `throttle_mb_s` on the
  policy trades the run's length for the queries' wait.

## Tiers: RPO and RTO

`targets: {rpo: 24h, rto: 4h}` on a data is the business's requirement,
shown to the player, judged by the objectives `rpo_met` and `rto_met`
(both judge the whole game, with an optional `data`). Match the tier to
what the data is to the business, and to what the starting policies can
deliver:

| Data | A fair tier | The copy that meets it |
|---|---|---|
| A ledger of invoices | RPO 24 h, RTO 4 h | a nightly full copy |
| Customer accounts and logins | RPO 1 h, RTO 1 h | continuous shipping (point in time) |
| A cache or derived data | no target | none: rebuilt from the rest |

A nightly copy gives an RPO of 24 h; log shipping 1 to 2 minutes; a
managed database's point-in-time 5 minutes. A tier the starting policies
already meet teaches nothing; one no policy can meet is unwinnable
(`tier_unmet` warns). Say in `gm_notes` which line of play meets it.
An RPO is the age of the copy at the loss, an RTO the time from the loss
to the restore's end: a loss at 10:00 with the nightly copy at 01:00 is
an RPO of 9 h before the restore's own time, so the nightly copy meets 24 h
with room and fails 4 h.

## Loss rates

The data-loss events are the game master's, never a random draw: place
each where its lesson needs it. Rates to aim at when a scenario has
several years of play, or when choosing which events to include:

| Event | About | Lesson |
|---|---|---|
| `data_deleted`, an operator's deletion | once in 3 years | a mirror copies the deletion; only an older copy returns it |
| `data_deleted` with `noticed: false`, a slow corruption | a rare, quiet case | tickets are its only sign; retention long enough to reach back saves it |
| `ransomware` reaching the backups | 2% a year for a small SaaS | only locked copies (`object_lock`) and carried disks survive |
| `region_outage` of several hours | 0.3 a year | a cloud region takes its boxes and, with `data_lost`, its copies |
| `backup_broken` | the scenario's event | a copy that reports success and restores nothing, found only by a test |

A short scenario puts one of them in, so its lesson is met within the
game, and says in `gm_notes` that its frequency is a teaching choice.

## What a backup costs

Money comes from three lines in the economy (the ledger kinds `storage`,
`egress` and `courier`); a policy itself is free.

- **Storage:** `price_gb_month` of the object storage size ($0.023 for a
  big cloud's hot tier; a specialist $0.008, infrequent access $0.0125)
  on the month's mean stored GB, charged with the hosting on the 1st.
  The example's nightly copy of 50 GB kept 14 days stores about 700 GB:
  $16 a month, more than the six boxes' main database in a small
  scenario. Retention is the lever: halve it and the bill halves.
- **Egress:** data leaving the cloud for a site, $0.09 a GB after 100 GB
  free each calendar month. A weekly restore test into a site box
  fetching 50 GB is free; a daily one is not.
- **Courier:** a removable disk carried to another site costs that site's
  `travel` cost per trip, and a restore from it waits for the trip back.
- **Check** the first month's lowest balance in the validation report as
  for any recurring cost ("The reference P&L" in `tuning-money.md`): a
  scenario where backups bring the company to bankruptcy is a lesson on
  cost, say so or loosen it.

## Policies, tests and the policy editor

- Start the player with the policies the lesson needs them to find
  already running or missing: a missing policy is a lesson only if the
  loss event follows it (`data_no_policy` warns of a data with none,
  `data_lost_in_idle_run` of a loss in the idle run, which is the
  expected shape when the player does nothing).
- `copies` on a policy lists the copies existing at the start: give a
  nightly policy yesterday's copy, or the first restore has nothing to
  read.
- `test_every` and `test_into` prove the copies: an untested copy
  restores 1.5 times slower and starts 45 minutes later than a proved
  one (30 minutes). Leave the test out when the lesson is that nobody
  tested.
- `availability.actions` lists `backup`, `set_policy` and `restore` for a
  scenario about durability; without them the player's backups are the
  starting policies alone.
