---
name: hardware-catalogue
description: Use whenever an arch_gm scenario needs a part model — a disk, a power supply, a switch, an internet line, a UPS, a support contract, a removable disk, a NAS enclosure — to choose one from the catalogue under hardware/, or to add one the catalogue lacks, or to correct a model's numbers. Holds the procedure, the template model, and two references generated from the engine: models.md (every model by kind, with its numbers) and kinds.md (every part kind's fields, units and ranges).
---

# Hardware catalogue

The parts a site's boxes and network are built from are **models**, one
YAML file each under `hardware/` at the repository root,
`hardware/<id>.yaml`. A model is data: you add one with a file, a check
and a regenerated reference, and no engine change. A **part kind** (what
a kind of part does: `disk`, `psu`, `switch`, `isp_line`, `ups`,
`support_contract`, `removable_disk`, `enclosure`) is engine code: you
never add one.

Beside this file:

| File | What it holds |
|---|---|
| `models.md` | every model of the catalogue, by kind: its label, price, lead time, life, its kind's fields, its two failure curves, and its notes |
| `kinds.md` | every part kind: what it does, where a part of it is installed, and every field a model of it takes, with its type, unit, range and meaning |
| `template.yaml` | a model to copy, every field explained |

`models.md` and `kinds.md` are generated from the catalogue and the
engine's registries by `archgm catalog --audience hardware`, which
`make generate` runs; never edit them by hand. A kind missing from
`kinds.md` does not exist in the engine.

## The procedure: from a need to a checked model

1. **Start from the need.** Say what the scenario needs the part for, in
   the lesson's terms: "a cheap disk whose RAID 5 rebuild may meet a read
   error", "a line repaired within four hours, any day". The need names
   the kind and the numbers that matter.

2. **Reuse a model if one fits.** Read the kind's section of `models.md`.
   A model whose numbers serve the lesson is the one to use: a scenario
   names it by its id (`use: <id>` in its `hardware.models`) and may
   override some of its numbers there, for that scenario alone
   (`scenario-catalog` and `scenario-writing` say how). Add a model only
   when none fits, or when an override would turn a model into a
   different part.

3. **Otherwise copy the template.** `cp
   .claude/skills/hardware-catalogue/template.yaml hardware/<id>.yaml`,
   the id lowercase kebab-case, at most 64 characters, naming the part
   (`hdd-8tb-pro`, `isp-fibre-pro`), never the scenario. Set `id` to the
   same id: the check refuses a file whose `id` is not its name.

4. **Fill every field** of its kind, as `kinds.md` gives them: the
   template is a disk; for another kind, take out the disk's own fields
   and put in the kind's, all of them required but a switch's `mbps`
   (1,000 when absent). A disk's `iops` and `mb_s` and a line's `mbps`
   are its rates, sourced like any number: a hard disk's IOPS, which no
   datasheet gives, is an assumption read from its rotation and seek.
   Durations in days (`3d`,
   `1825d`: a year is 365 days, a month 30), money as a string
   (`"90.00"`). The label is what the player sees, at most 80
   characters; `notes` say, for the next game master, what the model is
   for beside the others.

5. **Cite the research, or mark the assumption.** Every number comes
   from `docs/research/on-prem-hardware.md`: list its references in
   `sources` (`"HW-01: Backblaze Drive Stats for 2025 (lifetime AFR
   1.30%)"`). A number with no source is named in `assumption`, with what
   was assumed for it: "the price is a game price; the harsh curve's
   rates are tuning assumptions". The check refuses a model with neither;
   naming each unsourced number is yours.

6. **Run the check:** `bin/archgm hardware check`. It reads every file
   under `hardware/` against its kind, reports each fault with its file,
   line and field, and lists each valid model with the scenarios using
   it. Fix every fault: an invalid file is left out of the catalogue, and
   a scenario naming it is refused.

7. **Regenerate the references:** `make generate`. `models.md` then
   lists your model. Commit the model file and the regenerated
   references together.

8. **Revalidate the scenarios that use it.** For a corrected model, the
   check's list names them: run `bin/archgm validate
   scenarios/<scenario>/scenario.yaml --write` on each, and read its
   report again. A scenario's canonical form carries every model it uses
   in full, so its hash moves with a model's numbers.

## The rates v0.5 reads

A backup, a restore and a test move data at the model's rates, and a
query's disk I/O is queued behind them, so these fields set a
scenario's durability lessons (`kinds.md` gives each one's range):

- **A disk's `iops` and `mb_s`:** one disk's random operations a second
  and sustained throughput. An array's are its disks' that serve reads
  (those neither failed nor out of sync), so a mirror reads at twice a
  single disk and a degraded one at half; a rebuild lends half of them.
  Aim: a 7,200 rpm hard disk about 100 to 200 IOPS and 150 to 250 MB/s;
  a SATA solid-state disk tens of thousands of IOPS and about 500 MB/s.
  A hard disk's IOPS is an assumption (rotation and seek): name it in
  `assumption`.
- **A line's `mbps`** (an internet line's upload, a switch's between two
  boxes of the site, 1,000 by default) in megabits a second: a 50 GB copy
  over 100 Mbit/s takes about 66 minutes (50 × 8,192 ÷ 100 = 4,096 s at
  full rate). It is the limit a backup to the cloud meets first.
- **A removable disk's `mb_s`:** how fast a copy is written to it and
  read back in its box; it is carried by a courier, whose trip is the
  site's `travel` (`tuning-data.md`, "What a backup costs").
- **A NAS** (an `enclosure` with its disks) is the site's object storage:
  its array's rates, not the cloud's, and a latency of 1 ms.

## What a model is never changes

A model's id names one part. **What it is never changes:** its kind, and
what tells it from another part of its kind (a disk's capacity, medium
and URE class; a line's class). A different part is a new id, even one
step away: an 8 TB version of `hdd-4tb-pro` is `hdd-8tb-pro`. **Its
numbers may be corrected in place:** price, lead time, life, failure
rates, a repair or response clock, when the research or the tuning says
so; then revalidate the scenarios using it (step 8).

## What you may write

You write `hardware/<id>.yaml` files, as you write scenarios: data. You
never write engine code, its tests or a generated file by hand. **A part
that needs a kind the engine does not have** (a router, a fan, a cooling
unit, a cloud disk) is engine work: report it to the owner as a request,
saying what the part would do and what the scenario needs it for, and
never imitate it with a kind there is.
